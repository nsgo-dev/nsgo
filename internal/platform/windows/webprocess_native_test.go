//go:build windows

package windows

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
)

// webGetBrowserProcessID is ICoreWebView2::get_BrowserProcessId.
const webGetBrowserProcessID = 37

func terminateProcess(t *testing.T, pid uint32) {
	t.Helper()
	if err := terminatePID(pid); err != nil {
		t.Fatalf("terminate process %d: %v", pid, err)
	}
}

// TestWebProcessGoneReloads kills the page's renderer, then WebView2's browser process: each reaches OnError as core.ErrWebProcessGone, and the view loads its page again, made anew after the browser's exit.
func TestWebProcessGoneReloads(t *testing.T) {
	if !inWebHistoryProcess(t) {
		return
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<p>alive</p>")
	}))
	defer server.Close()
	loads := make(chan string, 8)
	failures := make(chan error, 8)
	var ref core.Ref
	app := func(cx *core.Scope) core.Node {
		return core.WebView{Source: core.WebSrc(server.URL + "/"), Ref: &ref,
			Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			OnLoad: func(n core.WebNavigation) {
				ref.Evaluate("document.body.textContent", func(body string, err error) {
					if err != nil {
						failures <- err
						return
					}
					loads <- body
				})
			},
			OnError: func(err error) { failures <- err },
		}
	}
	title := "NSGo web process test"
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(done)
		Run(app, Options{Title: title, Width: 200, Height: 100})
	}()
	hwnd := waitForWindow(t, title, done)
	t.Cleanup(func() {
		postMessageW.Call(hwnd, wmClose, 0, 0)
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("the window did not close")
		}
	})
	loaded := func(step string) {
		t.Helper()
		select {
		case body := <-loads:
			if body != `"alive"` {
				t.Fatalf("%s: the page reads %s", step, body)
			}
			t.Logf("%s: loaded", step)
		case err := <-failures:
			t.Fatalf("%s: %v", step, err)
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: the page did not load", step)
		}
	}
	gone := func(step string, kind int) {
		t.Helper()
		select {
		case err := <-failures:
			var we *core.WebError
			if !errors.As(err, &we) || !errors.Is(err, core.ErrWebProcessGone) || we.Domain != webProcessFailedDomain || we.Code != kind {
				t.Fatalf("%s: OnError heard %#v, want ErrWebProcessGone of kind %d", step, err, kind)
			}
			t.Logf("%s: %s (url %s)", step, we.Message, we.URL)
		case body := <-loads:
			t.Fatalf("%s: the page loaded (%s) before the process was reported gone", step, body)
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: no ErrWebProcessGone", step)
		}
	}
	loaded("first load")

	var renderers []uint32
	onMain(t, hwnd, func(w *window) {
		for wv := range w.webs {
			renderers = webRendererPIDs(wv.env)
		}
	})
	if len(renderers) == 0 {
		t.Skip("WebView2 lists no renderer process (ICoreWebView2Environment8)")
	}
	for _, pid := range renderers {
		terminateProcess(t, pid)
	}
	gone("renderer killed", webProcessFailedRenderExited)
	loaded("reload after the renderer")

	var browser uint32
	onMain(t, hwnd, func(w *window) {
		for wv := range w.webs {
			wv.web.call(webGetBrowserProcessID, uintptr(unsafe.Pointer(&browser)))
		}
	})
	if browser == 0 {
		t.Fatal("WebView2 reports no browser process")
	}
	terminateProcess(t, browser)
	gone("browser killed", webProcessFailedBrowserExited)
	loaded("load after the browser")
}
