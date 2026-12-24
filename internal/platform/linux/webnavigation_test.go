//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebNavigationHoldsTheTopLevelAndNotFrames shows a page of the one host WebView.AllowNavigation lists with a frame of another host, which loads and navigates within that host (#5699), and then has the top level try to reach the other host each way a page can. Each try is refused once, naming the URL, with no load reported, no script of the refused page run and the page still shown posting messages. It skips where WebKitGTK 6.0 is missing, in a process of its own as WebKit takes the first thread that uses it.
func TestWebNavigationHoldsTheTopLevelAndNotFrames(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_WEBKIT_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		dir := t.TempDir()
		cmd.Env = isolatedWebEnv(t, dir, "NSGO_TEST_WEBKIT_PROCESS="+t.Name())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		return
	}
	if err := openWebKit(); err != nil {
		t.Skip(err)
	}

	var mu sync.Mutex
	var shown []string // the refused pages whose script ran
	hold := make(chan struct{})
	var other string // the refused host's origin, which is the same server; set before the first request
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/page":
			fmt.Fprintf(rw, `<!doctype html><script>
addEventListener('message', (e) => window.nsgo.postMessage(e.data));
</script><iframe src="%s/frame"></iframe><iframe name="own" src="/own"></iframe>`, other)
		case "/frame":
			fmt.Fprint(rw, `<!doctype html><script>onload = () => { location.href = '/framed'; };</script>`)
		case "/framed":
			fmt.Fprint(rw, `<!doctype html><script>parent.postMessage('framed ' + location.host, '*');</script>`)
		case "/own":
			fmt.Fprint(rw, `<!doctype html><p>own</p>`)
		case "/next":
			fmt.Fprint(rw, `<!doctype html><p>next</p>`)
		case "/shown":
			mu.Lock()
			shown = append(shown, r.URL.RawQuery)
			mu.Unlock()
		case "/away":
			http.Redirect(rw, r, other+"/top?redirected", http.StatusFound)
		case "/back":
			http.Redirect(rw, r, strings.Replace(other, "localhost", "127.0.0.1", 1)+"/page", http.StatusFound)
		case "/hang":
			select {
			case <-hold:
			case <-r.Context().Done():
			}
		case "/file":
			rw.Header().Set("Content-Type", "application/octet-stream")
			rw.Header().Set("Content-Disposition", "attachment; filename=file.bin")
			fmt.Fprint(rw, "file")
		default: // a page of the refused host's
			fmt.Fprintf(rw, `<!doctype html><script>fetch('/shown?%s');</script>`, r.URL.RawQuery)
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(hold) })
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	page := server.URL + "/page"
	other = "http://localhost:" + port

	events := make(chan string, 256)
	title := "nsgo-native-" + t.Name()
	var root *core.Scope
	var ref core.Ref
	app := func(cx *core.Scope) core.Node {
		root = cx
		return core.WebView{Source: core.WebSrc(page), Ref: &ref, AllowNavigation: []string{"127.0.0.1"},
			Style:       core.Style{Width: core.Pt(300), Height: core.Pt(200)},
			OnLoadStart: func(n core.WebNavigation) { events <- "start " + n.URL },
			OnLoad:      func(n core.WebNavigation) { events <- "load " + n.URL },
			OnMessage:   func(data string) { events <- "message " + data },
			OnDownload:  func(d core.WebDownload) { events <- "download " + d.URL },
			OnError: func(err error) {
				var e *core.WebError
				if !errors.As(err, &e) || !strings.Contains(e.Message, "may not navigate") {
					events <- "error " + err.Error()
					return
				}
				events <- "refused " + e.URL
			}}
	}
	w := startTestWindow(t, app, Options{ID: "nsgo-test-web-frames", Title: title, Width: 300, Height: 200})
	var seen []string
	wait := func(want string) {
		t.Helper()
		timeout := time.After(20 * time.Second)
		for !slices.Contains(seen, want) {
			select {
			case e := <-events:
				seen = append(seen, e)
			case <-timeout:
				t.Fatalf("no %q in %q", want, seen)
			}
		}
	}
	run := func(script string) { root.Post(func() { ref.InjectJavaScript(script) }) }

	wait("message framed localhost:" + port)
	wait("load " + page)
	if want := []string{"start " + page, "message framed localhost:" + port, "load " + page}; len(seen) != 3 || !slices.Contains(seen, want[0]) {
		t.Fatalf("events = %q, want %q", seen, want)
	}

	leave := func(url string) string { return fmt.Sprintf("location.href = %q", url) }
	for _, c := range []struct{ name, script, url string }{
		{"location", leave(other + "/top?location"), other + "/top?location"},
		{"redirect", leave("/away"), other + "/top?redirected"},
		{"redirect back", leave(other + "/back"), other + "/back"},
		{"form", fmt.Sprintf(`{ const f = document.createElement('form'); f.method = 'post'; f.action = %q; document.body.append(f); f.submit(); }`, other+"/top?form"), other + "/top?form"},
		{"frame target", fmt.Sprintf(`{ const d = frames.own.document, a = d.createElement('a'); a.href = %q; a.target = '_top'; d.body.append(a); a.click(); }`, other+"/top?frame"), other + "/top?frame"},
		{"no answer", leave(other + "/hang"), other + "/hang"},
		{"no such host", leave("http://refused.invalid/"), "http://refused.invalid/"},
		{"attachment", leave(other + "/file"), other + "/file"},
		{"download", fmt.Sprintf(`{ const a = document.createElement('a'); a.href = %q; a.download = 'saved.bin'; document.body.append(a); a.click(); }`, other+"/file?link"), other + "/file?link"},
		{"other scheme", leave("mailto:someone@example.com"), "mailto:someone@example.com"},
	} {
		seen = nil
		run(c.script)
		wait("refused " + c.url)
		// The page shown is still the one that posts, also while the refused host has not answered.
		run(fmt.Sprintf("postMessage('after %s', '*')", c.name))
		wait("message after " + c.name)
		run(fmt.Sprintf("setTimeout(() => postMessage('later %s', '*'), 300)", c.name))
		wait("message later " + c.name)
		var refusals int
		for _, e := range seen {
			switch {
			case e == "refused "+c.url:
				refusals++
			case strings.HasPrefix(e, "message "), c.name == "redirect" && e == "start "+server.URL+"/away":
			default:
				t.Errorf("%s: event %q", c.name, e)
			}
		}
		if refusals != 1 {
			t.Errorf("%s: refused %d times: %q", c.name, refusals, seen)
		}
	}

	// A page the view may no longer show does not come back from WebKit's history cache, and a refused step leaves the view able to go on.
	next := server.URL + "/next"
	seen = nil
	run(leave(next))
	wait("load " + next)
	seen = nil
	w.onLoop(t, func() {
		for _, v := range w.views {
			if v != nil && !v.deleted && v.web != nil {
				v.web.config.Hosts = "refused.invalid"
			}
		}
	})
	root.Post(func() { ref.GoBack() })
	wait("refused " + page)
	// WebKit moves the history back to the page shown once its web process has heard of the refusal.
	waitTitle(t, w, func(string) bool {
		var current string
		w.onLoop(t, func() {
			for _, v := range w.views {
				if v != nil && !v.deleted && v.web != nil {
					current = goString(webkitBackForwardListItemGetURI(webkitBackForwardListGetCurrentItem(webkitWebViewGetBackForwardList(v.web.widget))))
				}
			}
		})
		return current == next
	})
	w.onLoop(t, func() {
		for _, v := range w.views {
			if v != nil && !v.deleted && v.web != nil {
				v.web.config.Hosts = "127.0.0.1"
			}
		}
	})
	root.Post(func() { ref.GoBack() })
	wait("load " + page)
	if want := []string{"refused " + page, "start " + page, "load " + page}; !slices.Equal(slices.DeleteFunc(seen, func(e string) bool { return strings.HasPrefix(e, "message ") }), want) {
		t.Errorf("history step events = %q, want %q", seen, want)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(shown) != 0 {
		t.Errorf("refused pages ran: %q", shown)
	}
}

// TestWebNavigationSendsNothingSubresourcesLeaveOut has a page confined to its own host by WebView.AllowNavigation and WebView.Subresources both try to send another host something by navigating there. The other host must hear no request, not even one it would only have been refused the page of, and OnError hears of each try once. It skips where WebKitGTK 6.0 is missing, in a process of its own as WebKit takes the first thread that uses it.
func TestWebNavigationSendsNothingSubresourcesLeaveOut(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_WEBKIT_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = isolatedWebEnv(t, t.TempDir(), "NSGO_TEST_WEBKIT_PROCESS="+t.Name())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		return
	}
	if err := openWebKit(); err != nil {
		t.Skip(err)
	}

	var mu sync.Mutex
	var heard []string // the other host's requests
	var other string   // the other host's origin, which is the same server; set before the first request
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Host, "127.0.0.1:") {
			mu.Lock()
			heard = append(heard, r.Method+" "+r.URL.String())
			mu.Unlock()
			return
		}
		rw.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/page":
			fmt.Fprint(rw, `<!doctype html><script>
addEventListener('message', (e) => window.nsgo.postMessage(e.data));
function post(action) { const f = document.createElement('form'); f.method = 'post'; f.action = action; f.innerHTML = '<input name=secret value=1>'; document.body.append(f); f.submit(); }
</script><body><iframe name="own" src="/own"></iframe>`)
		case "/own":
			fmt.Fprint(rw, `<!doctype html><script>parent.postMessage('framed', '*');</script>`)
		case "/away":
			// 307 has WebKit send a form's data again.
			http.Redirect(rw, r, other+"/?redirected"+r.Method, http.StatusTemporaryRedirect)
		}
	}))
	t.Cleanup(server.Close)
	other = strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	events := make(chan string, 256)
	title := "nsgo-native-" + t.Name()
	var root *core.Scope
	var ref core.Ref
	app := func(cx *core.Scope) core.Node {
		root = cx
		return core.WebView{Source: core.WebSrc(server.URL + "/page"), Ref: &ref, AllowNavigation: []string{"127.0.0.1"},
			Subresources: &core.WebSubresources{Hosts: []string{"127.0.0.1"}},
			Style:        core.Style{Width: core.Pt(300), Height: core.Pt(200)},
			OnMessage:    func(data string) { events <- data },
			OnError: func(err error) {
				var e *core.WebError
				if !errors.As(err, &e) || !strings.Contains(e.Message, "may not navigate") {
					events <- "error " + err.Error()
					return
				}
				events <- "refused " + e.URL
			}}
	}
	startTestWindow(t, app, Options{ID: "nsgo-test-web-subresources", Title: title, Width: 300, Height: 200})
	var seen []string
	wait := func(want string) {
		t.Helper()
		timeout := time.After(20 * time.Second)
		for !slices.Contains(seen, want) {
			select {
			case e := <-events:
				seen = append(seen, e)
			case <-timeout:
				t.Fatalf("no %q in %q", want, seen)
			}
		}
	}
	wait("framed")
	for _, c := range []struct{ name, script, url string }{
		{"location", fmt.Sprintf("location.href = %q", other+"/?secret"), other + "/?secret"},
		{"form", fmt.Sprintf("post(%q)", other+"/?form"), other + "/?form"},
		{"redirect", "location.href = '/away'", other + "/?redirectedGET"},
		{"form redirect", "post('/away')", other + "/?redirectedPOST"},
		{"frame", fmt.Sprintf("frames.own.location.href = %q", other+"/?frame"), other + "/?frame"},
	} {
		seen = nil
		root.Post(func() { ref.InjectJavaScript(c.script) })
		wait("refused " + c.url)
		// Long enough for a request WebKit went on with to arrive, and the page shown still posts.
		root.Post(func() {
			ref.InjectJavaScript(fmt.Sprintf("setTimeout(() => postMessage('later %s', '*'), 300)", c.name))
		})
		wait("later " + c.name)
		if want := []string{"refused " + c.url, "later " + c.name}; !slices.Equal(seen, want) {
			t.Errorf("%s: events = %q, want %q", c.name, seen, want)
		}
		mu.Lock()
		if len(heard) != 0 {
			t.Errorf("%s: the other host heard %q", c.name, heard)
		}
		heard = nil
		mu.Unlock()
	}
}
