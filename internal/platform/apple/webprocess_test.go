//go:build darwin && !ios

package apple

import (
	"errors"
	"net/http"
	"net/http/httptest"
	neturl "net/url"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type webEventRecorder struct {
	mu     sync.Mutex
	events []driver.Event
	notify chan struct{}
}

func newWebEventRecorder() *webEventRecorder {
	return &webEventRecorder{notify: make(chan struct{}, 1)}
}

func (r *webEventRecorder) dispatch(ev driver.Event) {
	r.mu.Lock()
	r.events = append(r.events, ev)
	r.mu.Unlock()
	select {
	case r.notify <- struct{}{}:
	default:
	}
}

func (r *webEventRecorder) wait(t *testing.T, timeout time.Duration, desc string, pred func([]driver.Event) bool) []driver.Event {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		r.mu.Lock()
		if pred(r.events) {
			out := append([]driver.Event(nil), r.events...)
			r.mu.Unlock()
			return out
		}
		r.mu.Unlock()
		select {
		case <-r.notify:
		case <-deadline.C:
			r.mu.Lock()
			var summary []string
			for _, ev := range r.events {
				nav := ""
				if ev.Navigation != nil {
					nav = " url=" + ev.Navigation.URL + " title=" + ev.Navigation.Title
				}
				summary = append(summary, ev.Kind.String()+"("+ev.Text+nav+")")
			}
			r.mu.Unlock()
			t.Fatalf("timed out waiting for %s; events=[%s]", desc, strings.Join(summary, ", "))
		}
	}
}

func (r *webEventRecorder) take() []driver.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.events
	r.events = nil
	return out
}

func countProcessGone(events []driver.Event) int {
	n := 0
	for _, ev := range events {
		if ev.Kind == driver.EventError {
			if f, ok := ev.Data.(*driver.WebFailure); ok && f != nil && errors.Is(f.Err, driver.ErrWebProcessGone) {
				n++
			}
		}
	}
	return n
}

func hasMessage(events []driver.Event, want string) bool {
	for _, ev := range events {
		if ev.Kind == driver.EventMessage && ev.Text == want {
			return true
		}
	}
	return false
}

func hasLoad(events []driver.Event) bool {
	for _, ev := range events {
		if ev.Kind == driver.EventLoad {
			return true
		}
	}
	return false
}

// TestWebProcessTerminationRecoveryAndPolicies exercises a live macOS WKWebView
// through renderer termination (both real OS content-process kill and delegate
// callback), verifying:
//   - Exactly one ErrWebProcessGone event is reported on termination.
//   - Auto-reload, explicit WebReload, WebLoad, and Configure source changes
//     all recover cleanly on the same Web instance (URL and HTML sources).
//   - Isolated storage (Incognito/DataStore), InjectedJavaScriptBeforeContent,
//     message bridge, and Restricted host policies stay intact after recovery.
//   - Double termination stops auto-reload, ignores stale delegate/script
//     callbacks while terminated, and still recovers on explicit commands.
//   - Refused navigation, StopLoading cancellation, and Close teardown never
//     report ErrWebProcessGone.
func TestWebProcessTerminationRecoveryAndPolicies(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a WebKit view")
	}

	slowRelease := make(chan struct{})
	defer close(slowRelease)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/doc":
			_, _ = w.Write([]byte(`<!doctype html><title>Doc</title><body>doc<script>
				const n = (parseInt(localStorage.getItem('visits') || '0', 10) || 0) + 1;
				localStorage.setItem('visits', String(n));
				window.nsgo.postMessage('loaded:' + n + ':' + (window.__injected || 'missing'));
			</script></body>`))
		case "/next":
			_, _ = w.Write([]byte(`<!doctype html><title>Next</title><body>next<script>
				window.nsgo.postMessage('next:' + (window.__injected || 'missing'));
			</script></body>`))
		case "/slow":
			select {
			case <-slowRelease:
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
			_, _ = w.Write([]byte(`<!doctype html><title>Slow</title><body>slow</body>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	parsedURL, err := neturl.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	host := parsedURL.Hostname()

	t.Cleanup(holdMainLoop())

	var window, holder objc.ID
	var web *Web
	rec := newWebEventRecorder()

	t.Cleanup(func() {
		onMain(func() {
			if web != nil {
				web.Close()
			}
			if holder != 0 {
				ffi.Send(holder, sel("release"))
			}
			if window != 0 {
				ffi.Send(window, sel("close"))
				ffi.Send(window, sel("release"))
			}
		})
	})

	cfg := driver.WebConfig{
		Source:                          driver.WebSource{Src: srv.URL + "/doc"},
		Incognito:                       true,
		InjectedJavaScriptBeforeContent: "window.__injected = 'ok';",
		Restricted:                      true,
		Hosts:                           host,
	}

	onMain(func() {
		loadWebKit()
		ffi.Send(objc.ID(Class("NSApplication")), sel("sharedApplication"))
		frame := Rect(0, 0, 240, 140)
		window = ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), frame, uint(1), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		holder = ffi.GetIDOfRect(ffi.GetID(objc.ID(Class("NSView")), sel("alloc")), sel("initWithFrame:"), frame)
		ffi.SendID(window, sel("setContentView:"), holder)
		ffi.Send(window, sel("orderFrontRegardless"))
		web = NewWeb(holder)
		web.Dispatch = rec.dispatch
		web.Configure(&cfg)
	})

	// 1. Initial load succeeds with injected script and isolated localStorage.
	events := rec.wait(t, 15*time.Second, "initial load and message", func(evs []driver.Event) bool {
		return hasLoad(evs) && hasMessage(evs, "loaded:1:ok")
	})
	if got := countProcessGone(events); got != 0 {
		t.Fatalf("initial load reported %d process-gone errors", got)
	}
	rec.take()

	// 2. Kill the real WebKit content process (falling back to the delegate
	// callback if the OS does not expose _webProcessIdentifier) and verify one
	// ErrWebProcessGone plus automatic recovery with isolated storage and
	// user scripts intact.
	onMain(func() {
		killed := false
		if ffi.GetBoolOfSel(web.web, sel("respondsToSelector:"), sel("_webProcessIdentifier")) {
			if pid := int32(ffi.GetInt(web.web, sel("_webProcessIdentifier"))); pid > 0 {
				if err := syscall.Kill(int(pid), syscall.SIGKILL); err == nil {
					killed = true
				}
			}
		}
		if !killed {
			ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		}
	})
	events = rec.wait(t, 15*time.Second, "post-termination reload", func(evs []driver.Event) bool {
		return countProcessGone(evs) >= 1 && hasLoad(evs) && hasMessage(evs, "loaded:2:ok")
	})
	if got := countProcessGone(events); got != 1 {
		t.Fatalf("single termination reported %d ErrWebProcessGone events, want 1", got)
	}
	rec.take()

	// 3. Restricted navigation policy remains enforced after recovery, and a
	// refused navigation does not report ErrWebProcessGone.
	onMain(func() {
		web.Command(driver.WebInjectJavaScript, `window.location.href = "https://blocked.invalid/escape";`, nil)
	})
	events = rec.wait(t, 10*time.Second, "refused navigation error", func(evs []driver.Event) bool {
		for _, ev := range evs {
			if ev.Kind == driver.EventError && strings.Contains(ev.Text, "blocked.invalid") {
				return true
			}
		}
		return false
	})
	if got := countProcessGone(events); got != 0 {
		t.Fatalf("refused navigation reported %d ErrWebProcessGone events, want 0", got)
	}
	rec.take()

	// 4. Double termination engages the loop guard (stopping auto-reload), drops
	// late delegate callbacks from the dead process, and recovers cleanly on
	// explicit WebReload.
	onMain(func() {
		// First termination triggers auto-reload (sets recovery.reloading=true).
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		// Second termination before the reload finishes trips the loop guard and
		// leaves web.terminated=true. Stop the synthetic reload so WebKit does
		// not finish it before we inspect stale-callback suppression.
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		ffi.Send(web.web, sel("stopLoading"))
	})
	events = rec.wait(t, 5*time.Second, "two ErrWebProcessGone events", func(evs []driver.Event) bool {
		return countProcessGone(evs) >= 2
	})
	if got := countProcessGone(events); got != 2 {
		t.Fatalf("double termination reported %d ErrWebProcessGone events, want 2", got)
	}
	rec.take()

	// While terminated, late finish, commit, failure, and queued KVO updates
	// must be ignored.
	onMain(func() {
		staleErr := ffi.GetIDOfIDIntID(objc.ID(Class("NSError")), sel("errorWithDomain:code:userInfo:"), NSString("NSURLErrorDomain"), -1009, objc.ID(0))
		ffi.SendIDID(web.handler, sel("webView:didCommitNavigation:"), web.web, objc.ID(0))
		ffi.SendIDID(web.handler, sel("webView:didFinishNavigation:"), web.web, objc.ID(0))
		ffi.SendIDIDID(web.handler, sel("webView:didFailNavigation:withError:"), web.web, objc.ID(0), staleErr)
		ffi.SendIDIDID(web.handler, sel("webView:didFailProvisionalNavigation:withError:"), web.web, objc.ID(0), staleErr)
		web.queueStateChange()
	})
	// Flush main queue once.
	onMain(func() {})
	if stale := rec.take(); len(stale) != 0 {
		t.Fatalf("late callbacks while terminated emitted events: %+v", stale)
	}

	// Explicit WebReload recovers the same Web instance and preserves storage.
	onMain(func() {
		web.Command(driver.WebReload, "", nil)
	})
	rec.wait(t, 15*time.Second, "explicit WebReload recovery", func(evs []driver.Event) bool {
		return hasLoad(evs) && hasMessage(evs, "loaded:3:ok")
	})
	rec.take()

	// 5. After double termination, explicit WebLoad recovers to a new URL.
	onMain(func() {
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		ffi.Send(web.web, sel("stopLoading"))
	})
	rec.wait(t, 5*time.Second, "double termination before WebLoad", func(evs []driver.Event) bool {
		return countProcessGone(evs) >= 2
	})
	rec.take()

	nextSrc := driver.WebSource{Src: srv.URL + "/next"}
	onMain(func() {
		web.Command(driver.WebLoad, "", &nextSrc)
	})
	rec.wait(t, 15*time.Second, "explicit WebLoad recovery", func(evs []driver.Event) bool {
		return hasLoad(evs) && hasMessage(evs, "next:ok")
	})
	rec.take()

	// 6. After double termination, Configure source change recovers to HTML, and
	// a subsequent termination reloads the HTML bytes cleanly.
	onMain(func() {
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
		ffi.Send(web.web, sel("stopLoading"))
	})
	rec.wait(t, 5*time.Second, "double termination before Configure", func(evs []driver.Event) bool {
		return countProcessGone(evs) >= 2
	})
	rec.take()

	cfg.Source = driver.WebSource{
		HTML:    `<!doctype html><title>HTML</title><body>html<script>window.nsgo.postMessage('html:' + (window.__injected || 'missing'));</script></body>`,
		BaseURL: srv.URL + "/",
	}
	onMain(func() {
		web.Configure(&cfg)
	})
	rec.wait(t, 15*time.Second, "Configure HTML recovery", func(evs []driver.Event) bool {
		return hasLoad(evs) && hasMessage(evs, "html:ok")
	})
	rec.take()

	// Single termination on HTML replays HTML bytes via loadHTMLString:baseURL:.
	onMain(func() {
		ffi.SendID(web.handler, sel("webViewWebContentProcessDidTerminate:"), web.web)
	})
	events = rec.wait(t, 15*time.Second, "HTML post-termination reload", func(evs []driver.Event) bool {
		return countProcessGone(evs) >= 1 && hasLoad(evs) && hasMessage(evs, "html:ok")
	})
	if got := countProcessGone(events); got != 1 {
		t.Fatalf("HTML termination reported %d ErrWebProcessGone events, want 1", got)
	}
	rec.take()

	// 7. Normal cancellation (StopLoading) reports no error.
	slowSrc := driver.WebSource{Src: srv.URL + "/slow"}
	onMain(func() {
		web.Command(driver.WebLoad, "", &slowSrc)
	})
	rec.wait(t, 10*time.Second, "slow load start", func(evs []driver.Event) bool {
		for _, ev := range evs {
			if ev.Kind == driver.EventLoadStart {
				return true
			}
		}
		return false
	})
	onMain(func() {
		web.Command(driver.WebStopLoading, "", nil)
	})
	time.Sleep(150 * time.Millisecond)
	onMain(func() {})
	if got := countProcessGone(rec.take()); got != 0 {
		t.Fatalf("StopLoading reported %d ErrWebProcessGone events, want 0", got)
	}

	// 8. Intentional Close teardown detaches delegate before stopLoading and
	// never emits ErrWebProcessGone even if a late delegate callback arrives.
	var detachedHandler objc.ID
	onMain(func() {
		detachedHandler = ffi.GetID(web.handler, sel("retain"))
		web.Close()
		ffi.SendID(detachedHandler, sel("webViewWebContentProcessDidTerminate:"), objc.ID(0))
		ffi.Send(detachedHandler, sel("release"))
	})
	onMain(func() {})
	if got := countProcessGone(rec.take()); got != 0 {
		t.Fatalf("Close teardown reported %d ErrWebProcessGone events, want 0", got)
	}
}

// TestWebReloadFallsBackToPageSourceWhenURLIsNil verifies that an explicit
// WebReload command recovers by loading pageSource when WKWebView has no
// committed URL (such as after termination before initial commit).
func TestWebReloadFallsBackToPageSourceWhenURLIsNil(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a WebKit view")
	}
	t.Cleanup(holdMainLoop())

	var window, holder objc.ID
	var web *Web
	rec := newWebEventRecorder()
	t.Cleanup(func() {
		onMain(func() {
			if web != nil {
				web.Close()
			}
			if holder != 0 {
				ffi.Send(holder, sel("release"))
			}
			if window != 0 {
				ffi.Send(window, sel("close"))
				ffi.Send(window, sel("release"))
			}
		})
	})

	onMain(func() {
		loadWebKit()
		ffi.Send(objc.ID(Class("NSApplication")), sel("sharedApplication"))
		frame := Rect(0, 0, 200, 100)
		window = ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), frame, uint(1), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		holder = ffi.GetIDOfRect(ffi.GetID(objc.ID(Class("NSView")), sel("alloc")), sel("initWithFrame:"), frame)
		ffi.SendID(window, sel("setContentView:"), holder)
		ffi.Send(window, sel("orderFrontRegardless"))
		web = NewWeb(holder)
		web.Dispatch = rec.dispatch
		// Make the WKWebView without committing any URL, then set pageSource
		// directly to simulate an uncommitted view whose process terminated.
		web.make()
		web.addScripts()
		web.pageSource = driver.WebSource{
			HTML: `<!doctype html><title>Recovered</title><body><script>window.nsgo.postMessage('reloaded-from-nil-url');</script></body>`,
		}
		if ffi.GetID(web.web, sel("URL")) != 0 {
			t.Errorf("fresh WKWebView unexpectedly has non-nil URL")
		}
		web.Command(driver.WebReload, "", nil)
	})

	rec.wait(t, 15*time.Second, "WebReload fallback from nil URL", func(evs []driver.Event) bool {
		return hasLoad(evs) && hasMessage(evs, "reloaded-from-nil-url")
	})
}
