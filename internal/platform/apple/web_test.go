//go:build darwin

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestFileURLPathAndScope(t *testing.T) {
	for raw, want := range map[string]string{
		"file:///tmp/opened/a%20b/index.html":    "/tmp/opened/a b/index.html",
		"FILE://localhost/tmp/opened/index.html": "/tmp/opened/index.html",
	} {
		if got, ok := fileURLPath(raw); !ok || got != want {
			t.Errorf("fileURLPath(%q) = %q, %v; want %q, true", raw, got, ok, want)
		}
	}
	for raw, want := range map[string]bool{
		"file:///tmp/opened/a/index.html":       true,
		"file:///tmp/opened/a/sub/asset.css":    true,
		"file:///tmp/opened/a/../secret.txt":    false,
		"file:///tmp/opened/ab/secret.txt":      false,
		"file://server/tmp/opened/a/index.html": false,
		"https://example.com/a":                 false,
	} {
		if got := fileURLInDir(raw, "/tmp/opened/a"); got != want {
			t.Errorf("fileURLInDir(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestFileNavigationStaysInAFilePagesDirectory(t *testing.T) {
	for raw, want := range map[string]string{
		"file:///Users/me/app/":           "/Users/me/app",
		"file:///Users/me/app/index.html": "/Users/me/app",
		"file:///Users/me/app/a%20b/":     "/Users/me/app/a b",
	} {
		if got, ok := fileBaseDir(raw); !ok || got != want {
			t.Errorf("fileBaseDir(%q) = %q, %v; want %q, true", raw, got, ok, want)
		}
	}
	if _, ok := fileBaseDir("https://example.com/app/"); ok {
		t.Error("fileBaseDir takes an https base URL")
	}
	for _, c := range []struct {
		url, dir   string
		restricted bool
		want       bool
	}{
		// A file: page, or HTML with a file: base URL, stays in its directory.
		{"file:///Users/me/app/", "/Users/me/app", false, true},
		{"file:///Users/me/app/next.html", "/Users/me/app", false, true},
		{"file:///Users/me/secret.txt", "/Users/me/app", false, false},
		// An unrestricted view with any other source leaves file: URLs to WebKit, as before file: pages.
		{"file:///Users/me/secret.txt", "", false, true},
		// A restricted view goes to no file outside a file page's directory.
		{"file:///Users/me/secret.txt", "", true, false},
		{"https://example.com/", "/Users/me/app", true, true},
	} {
		if got := fileNavigable(c.url, c.dir, c.restricted); got != c.want {
			t.Errorf("fileNavigable(%q, %q, %v) = %v, want %v", c.url, c.dir, c.restricted, got, c.want)
		}
	}
}

func TestWebKitHandlesItsOwnSchemes(t *testing.T) {
	loadWebKit()
	handles := func(name string) bool {
		return ffi.GetBoolOfID(objc.ID(Class("WKWebView")), sel("handlesURLScheme:"), NSString(name))
	}
	// core's webBuiltinSchemes refuses these, as WebKit would end the app.
	for _, name := range []string{"ws", "wss", "javascript", "ftp", "applewebdata", "webkit-fake-url", "blob", "about", "data", "file", "http", "https"} {
		if !handles(name) {
			t.Errorf("WKWebView does not handle %q", name)
		}
	}
	if handles("gallery") {
		t.Error("WKWebView handles an app's scheme")
	}
}

func TestAppleWebCancellation(t *testing.T) {
	for _, c := range []struct {
		domain string
		code   int
		want   bool
	}{
		{"NSURLErrorDomain", -999, true},
		{"WebKitErrorDomain", 102, true},
		{"NSURLErrorDomain", -1009, false},
		{"WebKitErrorDomain", 101, false},
		{"", 102, false},
	} {
		if got := appleWebCancellation(c.domain, c.code); got != c.want {
			t.Errorf("appleWebCancellation(%q, %d) = %v, want %v", c.domain, c.code, got, c.want)
		}
	}
}

func TestClosingWebCancelsItsDownloads(t *testing.T) {
	delegates := map[objc.ID]objc.ID{}
	cancelled := map[objc.ID]bool{}
	cls := RegisterClass("NsgoTestWebDownload", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: sel("delegate"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return delegates[self] }},
		{Cmd: sel("setDelegate:"), Fn: func(self objc.ID, _ objc.SEL, d objc.ID) { delegates[self] = d }},
		{Cmd: sel("cancel:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { cancelled[self] = true }},
	})
	closing, other := ffi.GetID(objc.ID(Class("NSObject")), sel("new")), ffi.GetID(objc.ID(Class("NSObject")), sel("new"))
	defer ffi.Send(closing, sel("release"))
	defer ffi.Send(other, sel("release"))
	mine, theirs := ffi.GetID(objc.ID(cls), sel("new")), ffi.GetID(objc.ID(cls), sel("new"))
	ffi.Send(mine, sel("retain"))
	defer ffi.Send(mine, sel("release"))
	defer ffi.Send(theirs, sel("release"))
	delegates[mine], delegates[theirs] = closing, other
	downloads[mine], downloads[theirs] = &driver.WebDownload{ID: "mine"}, &driver.WebDownload{ID: "theirs"}
	defer delete(downloads, theirs)

	(&Web{handler: closing}).cancelDownloads()
	if _, ok := downloads[mine]; ok || !cancelled[mine] || delegates[mine] != 0 {
		t.Error("a closing web view's download was kept")
	}
	if _, ok := downloads[theirs]; !ok || cancelled[theirs] {
		t.Error("a closing web view cancelled another view's download")
	}
}

func TestWebFailedNavClearsOwnHTMLNavAndStateQueueGeneration(t *testing.T) {
	WithPool(func() {
		loadWebKit()
		h := ffi.GetID(objc.ID(classWebHandler), sel("new"))
		defer ffi.Send(h, sel("release"))
		var events []driver.Event
		w := &Web{
			handler:    h,
			ownHTMLNav: objc.ID(0x1234),
			Dispatch:   func(ev driver.Event) { events = append(events, ev) },
		}
		webHandlers[h] = w
		defer delete(webHandlers, h)

		// A cancelled/failed HTML navigation clears ownHTMLNav so a reused
		// WKNavigation address cannot later mark an untrusted page as ownPage.
		cancelErr := ffi.GetIDOfIDIntID(objc.ID(Class("NSError")), sel("errorWithDomain:code:userInfo:"), NSString("NSURLErrorDomain"), -999, objc.ID(0))
		ffi.SendIDIDID(h, sel("webView:didFailProvisionalNavigation:withError:"), objc.ID(0), objc.ID(0x1234), cancelErr)
		if w.ownHTMLNav != 0 {
			t.Fatalf("ownHTMLNav = %#x after failed provisional navigation, want 0", w.ownHTMLNav)
		}
		if len(events) != 0 {
			t.Fatalf("cancelled navigation emitted events: %+v", events)
		}

		// A stale queued state-change closure from an earlier processGen must
		// not clear stateQueued for a newer generation. Observe state via FIFO
		// sentinels and drain with runMain so unrelated OnMain closures queued
		// before or between them cannot shift or coalesce either check.
		OnMain(func() {})
		w.queueStateChange()
		if !w.stateQueued {
			t.Fatal("queueStateChange did not mark stateQueued")
		}
		var staleChecked, staleSawQueued bool
		OnMain(func() {
			staleChecked = true
			staleSawQueued = w.stateQueued
		})
		w.processGen++
		w.stateQueued = false
		w.queueStateChange()
		if !w.stateQueued {
			t.Fatal("current queueStateChange did not mark stateQueued")
		}
		var currentChecked, currentSawQueued bool
		OnMain(func() {
			currentChecked = true
			currentSawQueued = w.stateQueued
		})
		runMain()
		if !staleChecked {
			t.Fatal("stale processGen sentinel did not run")
		}
		if !staleSawQueued {
			t.Fatal("stale processGen closure cleared stateQueued for the newer generation")
		}
		if !currentChecked {
			t.Fatal("current processGen sentinel did not run")
		}
		if currentSawQueued || w.stateQueued {
			t.Fatal("current processGen closure did not clear stateQueued")
		}
	})
}
