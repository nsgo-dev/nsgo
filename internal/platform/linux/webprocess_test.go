//go:build linux && !android

package linux

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebProcessTerminatedReloadsThePage ends a web view's web process with webkit_web_view_terminate_web_process: OnError hears a *core.WebError wrapping core.ErrWebProcessGone for the page, and the view loads the page again. Ending it again while that load waits on the server reports the error but loads nothing more, so a page that ends its process as it loads is not loaded over and over. WebKit runs in a process of its own test run, as the other web tests do.
func TestWebProcessTerminatedReloadsThePage(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_WEBKIT_PROCESS") != t.Name() {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_WEBKIT_PROCESS="+t.Name())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		t.Logf("%s", out)
		return
	}
	if err := openWebKit(); err != nil {
		t.Skip(err)
	}
	var terminate func(uintptr)
	purego.RegisterLibFunc(&terminate, purego.RTLD_DEFAULT, "webkit_web_view_terminate_web_process")
	var requests atomic.Int32
	hold := make(chan struct{})
	var release sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/page" {
			http.NotFound(w, r)
			return
		}
		// The third request, a reload after the process ended again, waits so that the process can end while it loads.
		if requests.Add(1) == 3 {
			select {
			case <-hold:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "text/html")
		// Every load reaches the server, which counts them, rather than WebKit's cache.
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, "<!doctype html><p>Web process</p>")
	}))
	t.Cleanup(server.Close)
	// Release before server.Close runs (LIFO) so a failed test never deadlocks closing the server.
	t.Cleanup(func() { release.Do(func() { close(hold) }) })
	page := server.URL + "/page"
	loads := make(chan string, 8)
	errs := make(chan error, 8)
	app := func(*core.Scope) core.Node {
		return core.WebView{Source: core.WebSrc(page),
			Style:   core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			OnLoad:  func(nav core.WebNavigation) { loads <- nav.URL },
			OnError: func(err error) { errs <- err }}
	}
	w := startTestWindow(t, app, Options{Title: "Web process", Width: 200, Height: 100})
	waitLoad := func(what string) {
		t.Helper()
		select {
		case url := <-loads:
			if url != page {
				t.Fatalf("%s loaded %q, want %q", what, url, page)
			}
		case err := <-errs:
			t.Fatalf("%s: %v", what, err)
		case <-time.After(15 * time.Second):
			t.Fatalf("%s did not load", what)
		}
	}
	end := func() {
		t.Helper()
		w.onLoop(t, func() {
			for _, v := range w.views {
				if v != nil && v.web != nil && v.web.widget != 0 {
					terminate(v.web.widget)
					return
				}
			}
			t.Error("no WebKitGTK view")
		})
	}
	waitGone := func(what string) {
		t.Helper()
		timeout := time.After(15 * time.Second)
		for {
			select {
			case err := <-errs:
				// A load the process took with it may fail first.
				if !errors.Is(err, core.ErrWebProcessGone) {
					t.Logf("%s: OnError also heard %v", what, err)
					continue
				}
				var we *core.WebError
				if !errors.As(err, &we) || we.Domain != "WebKitWebProcessTerminationReason" || we.Code != 2 {
					t.Fatalf("%s: OnError heard %#v, want a *WebError with WebKitWebProcessTerminationReason 2", what, err)
				}
				t.Logf("%s: %v (%s %d, %s)", what, err, we.Domain, we.Code, we.URL)
				return
			case <-timeout:
				t.Fatalf("%s: OnError heard no ErrWebProcessGone", what)
			}
		}
	}
	waitLoad("the page")
	end()
	waitGone("the first end")
	waitLoad("the page loaded again")
	if n := requests.Load(); n != 2 {
		t.Fatalf("the server had %d requests after one reload, want 2", n)
	}
	// The page ends its process again once loaded: it loads again, and its reload waits on the server.
	end()
	waitGone("the second end")
	deadline := time.Now().Add(15 * time.Second)
	for requests.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatal("the page did not load again after the second end")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// The process ends again before that load finishes: no further reload.
	end()
	waitGone("an end before the reload loaded")
	release.Do(func() { close(hold) })
	time.Sleep(2 * time.Second)
	if n := requests.Load(); n != 3 {
		t.Fatalf("the server had %d requests, want 3: the view reloaded a page that had not loaded since its process last ended", n)
	}
}
