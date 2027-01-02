//go:build linux && !android

package linux

import (
	"context"
	"io"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/bgdownload"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

const (
	gTLSCertUnknownCA             uint32 = 1 << 0 // G_TLS_CERTIFICATE_UNKNOWN_CA
	gTLSDatabasePurposeAuthServer        = "1.3.6.1.5.5.7.3.1"
)

var soupDL struct {
	once sync.Once
	err  error

	removeFeatureByType func(session uintptr, gtype uintptr)
	contentDecoderType  func() uintptr
	setTLSDatabase      func(session, db uintptr)
	getTLSDatabase      func(session uintptr) uintptr
	getPeerCert         func(msg uintptr) uintptr
	getPeerCertErrors   func(msg uintptr) uint32
	certNewFromPEM      func(data *byte, length int, gerr *uintptr) uintptr
	certIsSame          func(a, b uintptr) bool
	certVerify          func(cert, identity, trustedCA uintptr) uint32
	dbVerifyChain       func(db, chain uintptr, purpose *byte, identity, interaction uintptr, flags uint32, cancellable uintptr, gerr *uintptr) uint32
	netAddrNew          func(host *byte, port uint16) uintptr
	tlsFileDBNew        func(anchors *byte, gerr *uintptr) uintptr
	signalConnect       func(instance uintptr, signal *byte, cb, data, destroy uintptr, flags uint32) uint64
	signalDisconnect    func(instance uintptr, id uint64)

	cbAcceptCert uintptr
}

var (
	pinnedCertsMu   sync.Mutex
	pinnedCertsNext uintptr
	pinnedCerts     = map[uintptr]uintptr{}
)

func acceptPinnedCertCallback(_ uintptr, peerCert uintptr, tlsErrors uint32, handle uintptr) int32 {
	pinnedCertsMu.Lock()
	expected := pinnedCerts[handle]
	pinnedCertsMu.Unlock()
	if expected == 0 || peerCert == 0 {
		return 0
	}
	if tlsErrors&^gTLSCertUnknownCA != 0 {
		return 0
	}
	if !soupDL.certIsSame(peerCert, expected) {
		return 0
	}
	return 1
}

func loadDownloadSoup() error {
	if err := loadSoup(); err != nil {
		return err
	}
	soupDL.once.Do(func() {
		open := func(names ...string) uintptr {
			for _, name := range names {
				if h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
					return h
				}
			}
			if soupDL.err == nil {
				soupDL.err = bgdownload.SafeError("libsoup TLS support is unavailable")
			}
			return 0
		}
		lib := open("libsoup-3.0.so.0", "libsoup-3.0.so")
		gio := open("libgio-2.0.so.0", "libgio-2.0.so")
		gobject := open("libgobject-2.0.so.0", "libgobject-2.0.so")
		if soupDL.err != nil {
			return
		}
		purego.RegisterLibFunc(&soupDL.removeFeatureByType, lib, "soup_session_remove_feature_by_type")
		purego.RegisterLibFunc(&soupDL.contentDecoderType, lib, "soup_content_decoder_get_type")
		purego.RegisterLibFunc(&soupDL.setTLSDatabase, lib, "soup_session_set_tls_database")
		purego.RegisterLibFunc(&soupDL.getTLSDatabase, lib, "soup_session_get_tls_database")
		purego.RegisterLibFunc(&soupDL.getPeerCert, lib, "soup_message_get_tls_peer_certificate")
		purego.RegisterLibFunc(&soupDL.getPeerCertErrors, lib, "soup_message_get_tls_peer_certificate_errors")
		purego.RegisterLibFunc(&soupDL.certNewFromPEM, gio, "g_tls_certificate_new_from_pem")
		purego.RegisterLibFunc(&soupDL.certIsSame, gio, "g_tls_certificate_is_same")
		purego.RegisterLibFunc(&soupDL.certVerify, gio, "g_tls_certificate_verify")
		purego.RegisterLibFunc(&soupDL.dbVerifyChain, gio, "g_tls_database_verify_chain")
		purego.RegisterLibFunc(&soupDL.netAddrNew, gio, "g_network_address_new")
		purego.RegisterLibFunc(&soupDL.tlsFileDBNew, gio, "g_tls_file_database_new")
		purego.RegisterLibFunc(&soupDL.signalConnect, gobject, "g_signal_connect_data")
		purego.RegisterLibFunc(&soupDL.signalDisconnect, gobject, "g_signal_handler_disconnect")
		soupDL.cbAcceptCert = purego.NewCallback(acceptPinnedCertCallback)
	})
	return soupDL.err
}

// downloadTransport streams one HTTP GET hop through libsoup 3 without
// following redirects or transparent decompression, enforcing exact leaf TLS
// certificate pinning via GIO when req.CertificatePEM is set.
func downloadTransport(ctx context.Context, req bgdownload.Request, consume func(bgdownload.Response, io.Reader) error) error {
	if err := loadDownloadSoup(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	u, err := url.Parse(req.URL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return bgdownload.SafeError("invalid download URL")
	}

	var (
		expectedCert uintptr
		pinDB        uintptr
		pinHandle    uintptr
	)
	if req.CertificatePEM != "" {
		if u.Scheme != "https" {
			return bgdownload.SafeError("a pinned download requires HTTPS")
		}
		var gerr uintptr
		pemBytes := []byte(req.CertificatePEM)
		if len(pemBytes) == 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		expectedCert = soupDL.certNewFromPEM(&pemBytes[0], len(pemBytes), &gerr)
		if expectedCert == 0 {
			if gerr != 0 {
				soup.errFree(gerr)
			}
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		defer soup.objectUnref(expectedCert)

		identity := downloadNetAddress(u)
		if identity == 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		verifyFlags := soupDL.certVerify(expectedCert, identity, expectedCert)
		soup.objectUnref(identity)
		// Allow UNKNOWN_CA only for non-CA leaf certificates; reject hostname,
		// expiry, and activation errors before opening any connection.
		if verifyFlags&^gTLSCertUnknownCA != 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}

		// Load a TLS database containing only the pinned certificate so no
		// system-trusted certificate can bypass the pin check. Keep the temp
		// file alive until the session finishes because glib-networking reads
		// the anchor file lazily during the TLS handshake.
		pinFile, err := os.CreateTemp("", ".nsgo-pin-*.pem")
		if err != nil {
			return bgdownload.SafeError("cannot prepare the pinned certificate")
		}
		pinPath := pinFile.Name()
		defer os.Remove(pinPath)
		_, wErr := pinFile.Write(pemBytes)
		cErr := pinFile.Close()
		if wErr != nil || cErr != nil {
			return bgdownload.SafeError("cannot prepare the pinned certificate")
		}
		var dbErr uintptr
		pinDB = soupDL.tlsFileDBNew(cstr(pinPath), &dbErr)
		if pinDB == 0 {
			if dbErr != 0 {
				soup.errFree(dbErr)
			}
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		defer soup.objectUnref(pinDB)
	}

	msg := soup.messageNew(cstr("GET"), cstr(req.URL))
	if msg == 0 {
		return bgdownload.SafeError("invalid download URL")
	}
	defer soup.objectUnref(msg)
	soup.messageSetFlags(msg, soupMessageNoRedirect)

	headers := soup.requestHeaders(msg)
	for k, v := range req.Headers {
		soup.headersAppend(headers, cstr(k), cstr(v))
	}

	session := soup.sessionNew()
	defer soup.objectUnref(session)
	// Disable transparent content decoding so Content-Length and Range offsets
	// match raw bytes written to the partial file.
	soupDL.removeFeatureByType(session, soupDL.contentDecoderType())
	soup.sessionSetTimeout(session, uint32(imageload.HTTPReadTimeout/time.Second))

	if expectedCert != 0 {
		soupDL.setTLSDatabase(session, pinDB)
		pinnedCertsMu.Lock()
		pinnedCertsNext++
		pinHandle = pinnedCertsNext
		pinnedCerts[pinHandle] = expectedCert
		pinnedCertsMu.Unlock()
		sigID := soupDL.signalConnect(msg, cstr("accept-certificate"), soupDL.cbAcceptCert, pinHandle, 0, 0)
		defer func() {
			soupDL.signalDisconnect(msg, sigID)
			pinnedCertsMu.Lock()
			delete(pinnedCerts, pinHandle)
			pinnedCertsMu.Unlock()
		}()
	}

	cancellable := soup.cancellableNew()
	var cancelMu sync.Mutex
	stop := context.AfterFunc(ctx, func() {
		cancelMu.Lock()
		defer cancelMu.Unlock()
		if cancellable != 0 {
			soup.cancellableCancel(cancellable)
		}
	})
	defer func() {
		stop()
		cancelMu.Lock()
		defer cancelMu.Unlock()
		soup.objectUnref(cancellable)
		cancellable = 0
	}()

	var gerr uintptr
	stream := soup.send(session, msg, cancellable, &gerr)
	if stream == 0 {
		if gerr != 0 {
			soup.errFree(gerr)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if expectedCert != 0 {
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		return bgdownload.SafeError("the download connection failed")
	}
	defer soup.objectUnref(stream)
	defer soup.inputStreamClose(stream, 0, nil)

	if expectedCert != 0 {
		peer := soupDL.getPeerCert(msg)
		if peer == 0 || !soupDL.certIsSame(peer, expectedCert) {
			return bgdownload.SafeError("the server certificate differs from the pinned certificate")
		}
	} else if u.Scheme == "https" {
		// glib-networking caches TLS sessions per host:port across SoupSessions.
		// Verify the peer chain against the session's system TLS database so a
		// session previously accepted by a pinned download cannot satisfy a
		// system-trusted download to the same host.
		peer := soupDL.getPeerCert(msg)
		if peer == 0 || soupDL.getPeerCertErrors(msg) != 0 {
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		db := soupDL.getTLSDatabase(session)
		identity := downloadNetAddress(u)
		if db == 0 || identity == 0 {
			if identity != 0 {
				soup.objectUnref(identity)
			}
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		var verifyErr uintptr
		flags := soupDL.dbVerifyChain(db, peer, cstr(gTLSDatabasePurposeAuthServer), identity, 0, 0, cancellable, &verifyErr)
		soup.objectUnref(identity)
		if verifyErr != 0 {
			soup.errFree(verifyErr)
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		if flags != 0 {
			return bgdownload.SafeError("TLS certificate verification failed")
		}
	}

	resp := bgdownload.Response{
		Status:        int(soup.status(msg)),
		Headers:       map[string][]string{},
		ContentLength: -1,
	}
	var iter [3]uintptr
	soup.headersIterInit(&iter, soup.responseHeaders(msg))
	for {
		var name, value uintptr
		if !soup.headersIterNext(&iter, &name, &value) {
			break
		}
		k := driver.CanonicalHeaderKey(goString(name))
		resp.Headers[k] = append(resp.Headers[k], goString(value))
	}
	if cl := resp.Header("Content-Length"); cl != "" {
		if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n >= 0 {
			resp.ContentLength = n
		}
	}
	return consume(resp, downloadSoupBody{ctx: ctx, stream: stream, cancellable: cancellable})
}

func downloadNetAddress(u *url.URL) uintptr {
	port := uint16(443)
	if u.Scheme == "http" {
		port = 80
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n <= 65535 {
			port = uint16(n)
		}
	}
	return soupDL.netAddrNew(cstr(u.Hostname()), port)
}

type downloadSoupBody struct {
	ctx                 context.Context
	stream, cancellable uintptr
}

func (b downloadSoupBody) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	var gerr uintptr
	n := soup.inputStreamRead(b.stream, unsafe.Pointer(&p[0]), uintptr(len(p)), b.cancellable, &gerr)
	switch {
	case n < 0:
		if gerr != 0 {
			soup.errFree(gerr)
		}
		if b.ctx.Err() != nil {
			return 0, b.ctx.Err()
		}
		return 0, bgdownload.SafeError("the download stream failed")
	case n == 0:
		return 0, io.EOF
	}
	return n, nil
}
