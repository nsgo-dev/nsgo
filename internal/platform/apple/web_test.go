//go:build darwin

package apple

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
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
		return objc.Send[bool](objc.ID(Class("WKWebView")), sel("handlesURLScheme:"), NSString(name))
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
	closing, other := objc.ID(Class("NSObject")).Send(sel("new")), objc.ID(Class("NSObject")).Send(sel("new"))
	defer closing.Send(sel("release"))
	defer other.Send(sel("release"))
	mine, theirs := objc.ID(cls).Send(sel("new")), objc.ID(cls).Send(sel("new"))
	mine.Send(sel("retain"))
	defer mine.Send(sel("release"))
	defer theirs.Send(sel("release"))
	delegates[mine], delegates[theirs] = closing, other
	downloads[mine] = &appleDownload{item: driver.WebDownload{ID: "mine"}}
	downloads[theirs] = &appleDownload{item: driver.WebDownload{ID: "theirs"}}
	defer delete(downloads, theirs)

	(&Web{handler: closing}).cancelDownloads()
	if _, ok := downloads[mine]; ok || !cancelled[mine] || delegates[mine] != 0 {
		t.Error("a closing web view's download was kept")
	}
	if _, ok := downloads[theirs]; !ok || cancelled[theirs] {
		t.Error("a closing web view cancelled another view's download")
	}
}

func TestAppleWebDownloadDecisionAndCloseCleanup(t *testing.T) {
	WithPool(func() {
		delegates := map[objc.ID]objc.ID{}
		cancelled := map[objc.ID]bool{}
		cls := RegisterClass("NsgoTestWebDownloadDecide", Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("delegate"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return delegates[self] }},
			{Cmd: sel("setDelegate:"), Fn: func(self objc.ID, _ objc.SEL, d objc.ID) { delegates[self] = d }},
			{Cmd: sel("cancel:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { cancelled[self] = true }},
		})
		handler := objc.ID(Class("NSObject")).Send(sel("new"))
		defer handler.Send(sel("release"))

		var events []driver.Event
		w := &Web{
			handler:  handler,
			config:   driver.WebConfig{DownloadStart: true},
			Dispatch: func(ev driver.Event) { events = append(events, ev) },
		}

		// 1. Accepting a destination passes a sibling stage file URL and reports started with the target path.
		dir := t.TempDir()
		dest := filepath.Join(dir, "chosen.pdf")
		var gotURL string
		var calls int
		blk := objcblock.New(func(_ objc.Block, url objc.ID) {
			calls++
			if url != 0 {
				gotURL = GoString(url.Send(sel("path")))
			}
		})
		d1 := objc.ID(cls).Send(sel("new"))
		d1.Send(sel("retain"))
		defer d1.Send(sel("release"))
		delegates[d1] = handler
		downloads[d1] = &appleDownload{
			item:  driver.WebDownload{ID: "dl-1", URL: "https://example.com/a.pdf", Filename: "a.pdf"},
			done:  objc.ID(blk).Send(sel("copy")),
			owner: w,
		}
		blk.Release()

		w.decideDownload(driver.WebDownloadDecision{ID: "dl-1", Path: dest})
		if calls != 1 || gotURL == "" || gotURL == dest || filepath.Dir(gotURL) != dir {
			t.Fatalf("accept decision: calls=%d gotURL=%q dest=%q", calls, gotURL, dest)
		}
		if len(events) != 1 || events[0].Kind != driver.EventDownload {
			t.Fatalf("events = %+v, want started event", events)
		}
		if dl, ok := events[0].Data.(*driver.WebDownload); !ok || dl.Path != dest || dl.State != driver.WebDownloadStarted {
			t.Fatalf("started payload = %+v", events[0].Data)
		}
		delete(downloads, d1)
		d1.Send(sel("release"))

		// 2. Cancelling passes nil URL and emits no download events.
		events = nil
		var cancelCalls int
		var cancelArg objc.ID = 1
		blk2 := objcblock.New(func(_ objc.Block, url objc.ID) {
			cancelCalls++
			cancelArg = url
		})
		d2 := objc.ID(cls).Send(sel("new"))
		d2.Send(sel("retain"))
		defer d2.Send(sel("release"))
		delegates[d2] = handler
		downloads[d2] = &appleDownload{
			item:  driver.WebDownload{ID: "dl-2"},
			done:  objc.ID(blk2).Send(sel("copy")),
			owner: w,
		}
		blk2.Release()

		w.decideDownload(driver.WebDownloadDecision{ID: "dl-2", Path: ""})
		if cancelCalls != 1 || cancelArg != 0 || len(events) != 0 {
			t.Fatalf("cancel decision: calls=%d arg=%#x events=%+v", cancelCalls, cancelArg, events)
		}
		if _, ok := downloads[d2]; ok {
			t.Fatal("cancelled download remained in map")
		}

		// 3. Closing while a decision is still pending invokes the completion handler with nil and removes stage file.
		var closeCalls int
		var closeArg objc.ID = 1
		blk3 := objcblock.New(func(_ objc.Block, url objc.ID) {
			closeCalls++
			closeArg = url
		})
		d3 := objc.ID(cls).Send(sel("new"))
		d3.Send(sel("retain"))
		defer d3.Send(sel("release"))
		delegates[d3] = handler
		stageFile := filepath.Join(dir, ".pending.part")
		if err := os.WriteFile(stageFile, []byte("partial"), 0o644); err != nil {
			t.Fatal(err)
		}
		downloads[d3] = &appleDownload{
			item:      driver.WebDownload{ID: "dl-3"},
			stagePath: stageFile,
			done:      objc.ID(blk3).Send(sel("copy")),
			owner:     w,
		}
		blk3.Release()

		w.cancelDownloads()
		if closeCalls != 1 || closeArg != 0 || !cancelled[d3] {
			t.Fatalf("close pending download: calls=%d arg=%#x cancelled=%v", closeCalls, closeArg, cancelled[d3])
		}
		if _, err := os.Stat(stageFile); !os.IsNotExist(err) {
			t.Fatalf("stage file was not cleaned up on close: %v", err)
		}
	})
}

func TestWebFailedNavClearsOwnHTMLNavAndStateQueueGeneration(t *testing.T) {
	WithPool(func() {
		loadWebKit()
		h := objc.ID(classWebHandler).Send(sel("new"))
		defer h.Send(sel("release"))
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
		cancelErr := objc.ID(Class("NSError")).Send(sel("errorWithDomain:code:userInfo:"),
			NSString("NSURLErrorDomain"), -999, objc.ID(0))
		h.Send(sel("webView:didFailProvisionalNavigation:withError:"), objc.ID(0), objc.ID(0x1234), cancelErr)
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
