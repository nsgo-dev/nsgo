//go:build windows

package windows

import (
	"bytes"
	"context"
	"encoding/pem"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/bgdownload"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var (
	winHTTPQueryOption           = winhttp.NewProc("WinHttpQueryOption")
	crypt32                      = syscall.NewLazyDLL("crypt32.dll")
	certCreateCertificateContext = crypt32.NewProc("CertCreateCertificateContext")
	certFreeCertificateContext   = crypt32.NewProc("CertFreeCertificateContext")
	certVerifyTimeValidity       = crypt32.NewProc("CertVerifyTimeValidity")
)

const (
	winHTTPOptSecurityFlags     = 31         // WINHTTP_OPTION_SECURITY_FLAGS
	winHTTPOptServerCertContext = 78         // WINHTTP_OPTION_SERVER_CERT_CONTEXT
	winHTTPSecurityFlagIgnoreCA = 0x00000100 // SECURITY_FLAG_IGNORE_UNKNOWN_CA
	x509AndPKCS7Encoding        = 0x00010001 // X509_ASN_ENCODING | PKCS_7_ASN_ENCODING
)

// certContext matches Windows' CERT_CONTEXT layout.
type certContext struct {
	encodingType uint32
	encoded      uintptr
	encodedLen   uint32
	certInfo     uintptr
	certStore    uintptr
}

// downloadSession is the shared WinHTTP session for system-trusted background
// downloads, with automatic proxies and decompression disabled so byte ranges
// match raw bytes on disk.
var downloadSession = sync.OnceValues(func() (uintptr, error) { return openDownloadSession() })

func openDownloadSession() (uintptr, error) {
	h, _, err := winHTTPOpen.Call(uintptr(unsafe.Pointer(wide("NSGo"))), winHTTPAutomaticProxy, 0, 0, 0)
	if h == 0 {
		return 0, err
	}
	const resolveTimeoutMS = 15_000
	connectMS := uintptr(imageload.HTTPConnectTimeout.Milliseconds())
	readMS := uintptr(imageload.HTTPReadTimeout.Milliseconds())
	winHTTPSetTimeouts.Call(h, resolveTimeoutMS, connectMS, readMS, readMS)
	return h, nil
}

// downloadTransport streams one HTTP GET hop through WinHTTP without following
// redirects or transparent decompression. Pinned HTTPS requests use an isolated
// WinHTTP session and verify the server's exact leaf certificate DER alongside
// WinHTTP's native hostname and validity checks.
func downloadTransport(ctx context.Context, req bgdownload.Request, consume func(bgdownload.Response, io.Reader) error) error {
	u, err := url.Parse(req.URL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return bgdownload.SafeError("invalid download URL")
	}

	var expectedDER []byte
	if req.CertificatePEM != "" {
		if u.Scheme != "https" {
			return bgdownload.SafeError("a pinned download requires HTTPS")
		}
		block, _ := pem.Decode([]byte(req.CertificatePEM))
		if block == nil || block.Type != "CERTIFICATE" || len(block.Bytes) == 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		expectedDER = block.Bytes
		certPtr, _, _ := certCreateCertificateContext.Call(
			x509AndPKCS7Encoding,
			uintptr(unsafe.Pointer(&expectedDER[0])),
			uintptr(len(expectedDER)),
		)
		if certPtr == 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
		var cc certContext
		rtlMoveMemory.Call(uintptr(unsafe.Pointer(&cc)), certPtr, unsafe.Sizeof(cc))
		valid, _, _ := certVerifyTimeValidity.Call(0, cc.certInfo)
		certFreeCertificateContext.Call(certPtr)
		if int32(valid) != 0 {
			return bgdownload.SafeError("the pinned certificate is invalid for the download host")
		}
	}

	var sess uintptr
	if len(expectedDER) > 0 {
		// Isolate pinned connections in their own session so an authenticated
		// connection is never reused across trust policies.
		sess, err = openDownloadSession()
		if err != nil {
			return bgdownload.SafeError("the download connection failed")
		}
		defer winHTTPCloseHandle.Call(sess)
	} else {
		sess, err = downloadSession()
		if err != nil {
			return bgdownload.SafeError("the download connection failed")
		}
	}

	port, _ := strconv.Atoi(u.Port())
	conn, _, _ := winHTTPConnect.Call(sess, uintptr(unsafe.Pointer(wide(u.Hostname()))), uintptr(port), 0)
	if conn == 0 {
		return bgdownload.SafeError("the download connection failed")
	}
	defer winHTTPCloseHandle.Call(conn)

	var flags uintptr
	if u.Scheme == "https" {
		flags = winHTTPFlagSecure
	}
	hReq, _, _ := winHTTPOpenRequest.Call(conn, uintptr(unsafe.Pointer(wide("GET"))),
		uintptr(unsafe.Pointer(wide(u.RequestURI()))), 0, 0, 0, flags)
	if hReq == 0 {
		return bgdownload.SafeError("the download connection failed")
	}

	never := uint32(winHTTPRedirectPolicyNever)
	winHTTPSetOption.Call(hReq, winHTTPOptRedirectPolicy, uintptr(unsafe.Pointer(&never)), 4)

	if len(expectedDER) > 0 {
		// Ignore only unknown CA so WinHTTP continues enforcing hostname/IP SAN
		// and date validity checks during the TLS handshake.
		secFlags := uint32(winHTTPSecurityFlagIgnoreCA)
		winHTTPSetOption.Call(hReq, winHTTPOptSecurityFlags, uintptr(unsafe.Pointer(&secFlags)), 4)
	}

	var closeOnce sync.Once
	closeReq := func() { closeOnce.Do(func() { winHTTPCloseHandle.Call(hReq) }) }
	defer closeReq()
	defer context.AfterFunc(ctx, closeReq)()

	var lines strings.Builder
	for k, v := range req.Headers {
		lines.WriteString(k + ": " + v + "\r\n")
	}
	var hdrPtr, hdrLen uintptr
	if lines.Len() > 0 {
		hdrPtr, hdrLen = uintptr(unsafe.Pointer(wide(lines.String()))), winHTTPAllHeaders
	}

	if r, _, _ := winHTTPSendRequest.Call(hReq, hdrPtr, hdrLen, 0, 0, 0, 0); r == 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if len(expectedDER) > 0 {
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		return bgdownload.SafeError("the download connection failed")
	}

	if len(expectedDER) > 0 {
		var peerPtr uintptr
		size := uint32(unsafe.Sizeof(peerPtr))
		r, _, _ := winHTTPQueryOption.Call(hReq, winHTTPOptServerCertContext,
			uintptr(unsafe.Pointer(&peerPtr)), uintptr(unsafe.Pointer(&size)))
		if r == 0 || peerPtr == 0 {
			return bgdownload.SafeError("TLS certificate verification failed")
		}
		var peer certContext
		rtlMoveMemory.Call(uintptr(unsafe.Pointer(&peer)), peerPtr, unsafe.Sizeof(peer))
		var matched bool
		if peer.encoded != 0 && int(peer.encodedLen) == len(expectedDER) {
			gotDER := make([]byte, peer.encodedLen)
			rtlMoveMemory.Call(uintptr(unsafe.Pointer(&gotDER[0])), peer.encoded, uintptr(peer.encodedLen))
			matched = bytes.Equal(gotDER, expectedDER)
		}
		certFreeCertificateContext.Call(peerPtr)
		if !matched {
			return bgdownload.SafeError("the server certificate differs from the pinned certificate")
		}
	}

	if r, _, _ := winHTTPReceiveResponse.Call(hReq, 0); r == 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return bgdownload.SafeError("the download connection failed")
	}

	var status, statusSize uint32 = 0, 4
	if r, _, _ := winHTTPQueryHeaders.Call(hReq, winHTTPStatusCode|winHTTPQueryFlagNumber, 0,
		uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&statusSize)), 0); r == 0 {
		return bgdownload.SafeError("the download connection failed")
	}
	raw, err := rawHeaders(hReq)
	if err != nil {
		return bgdownload.SafeError("the download connection failed")
	}

	resp := bgdownload.Response{
		Status:        int(status),
		Headers:       map[string][]string{},
		ContentLength: -1,
	}
	for _, line := range strings.Split(raw, "\r\n")[1:] {
		if k, v, ok := strings.Cut(line, ":"); ok {
			ck := driver.CanonicalHeaderKey(strings.TrimSpace(k))
			resp.Headers[ck] = append(resp.Headers[ck], strings.TrimSpace(v))
		}
	}
	if cl := resp.Header("Content-Length"); cl != "" {
		if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n >= 0 {
			resp.ContentLength = n
		}
	}
	return consume(resp, downloadWinBody{ctx: ctx, req: hReq})
}

type downloadWinBody struct {
	ctx context.Context
	req uintptr
}

func (b downloadWinBody) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	var n uint32
	if r, _, _ := winHTTPReadData.Call(b.req, uintptr(unsafe.Pointer(&p[0])), uintptr(min(len(p), 1<<30)),
		uintptr(unsafe.Pointer(&n))); r == 0 {
		if b.ctx.Err() != nil {
			return 0, b.ctx.Err()
		}
		return 0, bgdownload.SafeError("the download stream failed")
	}
	if n == 0 {
		return 0, io.EOF
	}
	return int(n), nil
}
