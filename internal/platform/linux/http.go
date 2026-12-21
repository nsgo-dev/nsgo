//go:build linux && !android

package linux

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var (
	linuxCacheDir string
	httpOnce      sync.Once
)

// enableHTTP installs libsoup 3 as imageload's HTTP transport and configures
// its disk cache on first use of images, audio, canvas images, custom cursors,
// menu icons, or updates.
func enableHTTP() {
	httpOnce.Do(func() {
		if imageload.HTTP == nil {
			imageload.HTTP = httpGet
		}
		if imageload.HTTPNoRedirect == nil {
			imageload.HTTPNoRedirect = httpGetNoRedirect
		}
		if imageload.HTTPToFile == nil {
			imageload.HTTPToFile = httpGetToFile
		}
		if imageload.HTTPToFileNoRedirect == nil {
			imageload.HTTPToFileNoRedirect = httpGetToFileNoRedirect
		}
		if linuxCacheDir != "" {
			imageload.UseDiskCache(linuxCacheDir)
		}
	})
}

const soupMessageNoRedirect = 1 << 1 // SOUP_MESSAGE_NO_REDIRECT

var soup struct {
	once sync.Once
	err  error
}

// loadSoup opens libsoup and the GLib calls downloads make, once.
func loadSoup() error {
	soup.once.Do(func() {
		open := func(names ...string) uintptr {
			for _, name := range names {
				if h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
					return h
				}
			}
			if soup.err == nil {
				soup.err = fmt.Errorf("linux: %s not found", names[0])
			}
			return 0
		}
		lib, gio, gobject, glib := open("libsoup-3.0.so.0", "libsoup-3.0.so"), open("libgio-2.0.so.0", "libgio-2.0.so"),
			open("libgobject-2.0.so.0", "libgobject-2.0.so"), open("libglib-2.0.so.0", "libglib-2.0.so")
		if soup.err != nil {
			return
		}
		bindSym(&ffi.Sym.SoupSessionNew, lib, "soup_session_new")
		bindSym(&ffi.Sym.SoupSessionSetTimeout, lib, "soup_session_set_timeout")
		bindSym(&ffi.Sym.SoupMessageNew, lib, "soup_message_new")
		bindSym(&ffi.Sym.SoupMessageSetFlags, lib, "soup_message_set_flags")
		bindSym(&ffi.Sym.SoupMessageGetRequestHeaders, lib, "soup_message_get_request_headers")
		bindSym(&ffi.Sym.SoupMessageGetResponseHeaders, lib, "soup_message_get_response_headers")
		bindSym(&ffi.Sym.SoupMessageHeadersAppend, lib, "soup_message_headers_append")
		bindSym(&ffi.Sym.SoupMessageHeadersIterInit, lib, "soup_message_headers_iter_init")
		bindSym(&ffi.Sym.SoupMessageHeadersIterNext, lib, "soup_message_headers_iter_next")
		bindSym(&ffi.Sym.SoupMessageGetStatus, lib, "soup_message_get_status")
		bindSym(&ffi.Sym.SoupSessionSend, lib, "soup_session_send")
		bindSym(&ffi.Sym.GInputStreamRead, gio, "g_input_stream_read")
		bindSym(&ffi.Sym.GInputStreamClose, gio, "g_input_stream_close")
		bindSym(&ffi.Sym.GCancellableNew, gio, "g_cancellable_new")
		bindSym(&ffi.Sym.GCancellableCancel, gio, "g_cancellable_cancel")
		bindSym(&ffi.Sym.GObjectUnref, gobject, "g_object_unref")
		bindSym(&ffi.Sym.GErrorFree, glib, "g_error_free")
	})
	return soup.err
}

// httpDo runs a synchronous libsoup GET on one thread, with a session of its
// own, as a session is used from the thread that made it, and a GCancellable
// that ctx cancels. read consumes the response body stream before cleanup.
func httpDo(ctx context.Context, url string, header imageload.Header, noRedirect bool, read func(resp *imageload.Response, body io.Reader, length int64) error) (*imageload.Response, error) {
	if err := loadSoup(); err != nil {
		return nil, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	msg := ffi.SoupMessageNew(cstr("GET"), cstr(url))
	if msg == 0 {
		return nil, errors.New("linux: not a URL: " + url)
	}
	defer ffi.GObjectUnref(msg)
	if noRedirect {
		ffi.SoupMessageSetFlags(msg, soupMessageNoRedirect)
	}
	headers := ffi.SoupMessageGetRequestHeaders(msg)
	for k, vs := range header {
		for _, v := range vs {
			ffi.SoupMessageHeadersAppend(headers, cstr(k), cstr(v))
		}
	}
	session := ffi.SoupSessionNew()
	defer ffi.GObjectUnref(session)
	ffi.SoupSessionSetTimeout(session, uint32(imageload.HTTPReadTimeout/time.Second))
	// The cancellable outlives a cancel running as the request ends.
	cancellable := ffi.GCancellableNew()
	var mu sync.Mutex
	stop := context.AfterFunc(ctx, func() {
		mu.Lock()
		defer mu.Unlock()
		if cancellable != 0 {
			ffi.GCancellableCancel(cancellable)
		}
	})
	defer func() {
		stop()
		mu.Lock()
		defer mu.Unlock()
		ffi.GObjectUnref(cancellable)
		cancellable = 0
	}()

	var gerr uintptr
	stream := ffi.SoupSessionSend(session, msg, cancellable, &gerr)
	if stream == 0 {
		return nil, soupError(ctx, gerr)
	}
	defer ffi.GObjectUnref(stream)
	defer gInputStreamClose(stream, 0, nil)
	resp := &imageload.Response{Status: int(ffi.SoupMessageGetStatus(msg)), Header: imageload.Header{}}
	var iter [4]uintptr
	ffi.SoupMessageHeadersIterInit(&iter, ffi.SoupMessageGetResponseHeaders(msg))
	for {
		var name, value uintptr
		if ffi.SoupMessageHeadersIterNext(&iter, &name, &value) == 0 {
			break
		}
		resp.Header.Add(goString(name), goString(value))
	}
	length, _ := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err := read(resp, soupBody{ctx, stream, cancellable}, length); err != nil {
		return nil, err
	}
	return resp, nil
}

// httpGet is imageload.HTTP: reads the full body into memory up to
// imageload.DownloadLimit.
func httpGet(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	reqCtx, cancel := context.WithTimeout(ctx, imageload.HTTPResourceTimeout)
	defer cancel()
	return httpDo(reqCtx, url, header, false, func(resp *imageload.Response, body io.Reader, length int64) error {
		var err error
		resp.Body, err = imageload.ReadAll(body, length, progress)
		return err
	})
}

// httpGetNoRedirect is imageload.HTTPNoRedirect: returns 3xx responses without
// following redirects or buffering redirect bodies.
func httpGetNoRedirect(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	reqCtx, cancel := context.WithTimeout(ctx, imageload.HTTPResourceTimeout)
	defer cancel()
	return httpDo(reqCtx, url, header, true, func(resp *imageload.Response, body io.Reader, length int64) error {
		if imageload.IsRedirectStatus(resp.Status) {
			return nil
		}
		var err error
		resp.Body, err = imageload.ReadAll(body, length, progress)
		return err
	})
}

// httpGetToFile is imageload.HTTPToFile: streams a 200 response directly to dst.
func httpGetToFile(ctx context.Context, url string, header imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
	return httpDoToFile(ctx, url, header, dst, false, progress)
}

// httpGetToFileNoRedirect is imageload.HTTPToFileNoRedirect: streams a 200
// response directly to dst and returns 3xx responses without following
// redirects so callers can validate every redirect target.
func httpGetToFileNoRedirect(ctx context.Context, url string, header imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
	return httpDoToFile(ctx, url, header, dst, true, progress)
}

func httpDoToFile(ctx context.Context, url string, header imageload.Header, dst string, noRedirect bool, progress imageload.Progress) (*imageload.Response, error) {
	var partial *imageload.Response
	resp, err := httpDo(ctx, url, header, noRedirect, func(resp *imageload.Response, body io.Reader, length int64) error {
		if resp.Status != 200 && resp.Status != 206 {
			return nil
		}
		partial = resp
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		_, copyErr := imageload.Copy(f, body, length, progress)
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil && partial != nil {
		return partial, err
	}
	return resp, err
}

// soupBody reads a response's stream.
type soupBody struct {
	ctx                 context.Context
	stream, cancellable uintptr
}

func (b soupBody) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	var gerr uintptr
	n := ffi.GInputStreamRead(b.stream, unsafe.Pointer(&p[0]), uintptr(len(p)), b.cancellable, &gerr)
	switch {
	case n < 0:
		return 0, soupError(b.ctx, gerr)
	case n == 0:
		return 0, io.EOF
	}
	return n, nil
}

// soupError is ctx's error once it ended, else what gerr says, which it
// frees.
func soupError(ctx context.Context, gerr uintptr) error {
	msg := "linux: download failed"
	if gerr != 0 {
		msg = "linux: " + goString((*gError)(cPointer(gerr)).message)
		ffi.GErrorFree(gerr)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New(msg)
}

func gInputStreamClose(stream uintptr, cancellable uintptr, gerr *uintptr) bool {
	return ffi.GInputStreamClose(stream, cancellable, gerr) != 0
}
