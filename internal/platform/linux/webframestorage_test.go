//go:build linux && !android

package linux

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebFrameStorageEndsWithTheApp runs an app twice whose page and its frames, one on another port of the page's host and one on another host, each count their loads in localStorage and IndexedDB: the DataStore keeps the page's counts and loses the frames', as WebView.DataStore says (#5700). Once WebKit keeps them, the documentation can drop that. WebKit keeps the first thread that uses it, so each run is a process of its own; it skips where WebKitGTK 6.0 is missing.
func TestWebFrameStorageEndsWithTheApp(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_WEBKIT_PROCESS") == t.Name() {
		frameStorageApp(t)
		return
	}
	// A document posts its counts to the page, or the page all three to the app, once they are stored.
	const count = `<!doctype html><script>
const loads = Number(localStorage.getItem('loads') || 0) + 1;
localStorage.setItem('loads', loads);
const counted = new Promise((resolve, reject) => {
	const open = indexedDB.open('nsgo', 1);
	open.onupgradeneeded = () => open.result.createObjectStore('s');
	open.onerror = () => reject(open.error);
	open.onsuccess = () => {
		const tx = open.result.transaction('s', 'readwrite'), s = tx.objectStore('s'), get = s.get('loads');
		let n;
		get.onsuccess = () => { n = (get.result || 0) + 1; s.put(n, 'loads'); };
		tx.oncomplete = () => resolve(loads + '/' + n);
	};
}).catch(e => loads + '/' + e.name);
`
	mux := http.NewServeMux()
	page := func(path, script string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, count+script)
		})
	}
	server, other := httptest.NewServer(mux), httptest.NewServer(mux)
	defer server.Close()
	defer other.Close()
	page("/frame", `counted.then(c => parent.postMessage(location.hostname + ' ' + c, '*'));</script>`)
	page("/page", `const got = [counted.then(c => 'page ' + c)];
for (const src of ['`+other.URL+`/frame', '`+strings.Replace(server.URL, "127.0.0.1", "localhost", 1)+`/frame']) {
	got.push(new Promise(resolve => addEventListener('message', e => { if (e.origin === new URL(src).origin) resolve(e.data); })));
	const frame = document.createElement('iframe');
	frame.src = src;
	document.documentElement.append(frame);
}
Promise.all(got).then(c => window.nsgo.postMessage(c.join(', ')));</script>`)

	dir := t.TempDir()
	for run := 1; run <= 2; run++ {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = isolatedWebEnv(t, dir, "NSGO_TEST_WEBKIT_PROCESS="+t.Name(), "NSGO_TEST_SERVER="+server.URL)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if strings.Contains(string(out), "--- SKIP") {
			t.Skipf("%s", out)
		}
		if want := fmt.Sprintf("counts: page %[1]d/%[1]d, 127.0.0.1 1/1, localhost 1/1\n", run); !strings.Contains(string(out), want) {
			t.Fatalf("got\n%s\nwant %s", out, want)
		}
	}
}

// frameStorageApp is a run of TestWebFrameStorageEndsWithTheApp's app: it logs the counts its page posts.
func frameStorageApp(t *testing.T) {
	if err := openWebKit(); err != nil {
		t.Skip(err)
	}
	title := "nsgo-native-frame-storage"
	app := func(cx *core.Scope) core.Node {
		return core.WebView{Source: core.WebSrc(os.Getenv("NSGO_TEST_SERVER") + "/page"), DataStore: "frames",
			Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(200)},
			OnMessage: func(m string) {
				t.Logf("counts: %s", m)
				// No event tells when the engine has written localStorage.
				cx.AfterFunc(2*time.Second, func() { cx.SetTitle(title + "|done") })
			}}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 320, Height: 240})
	waitForTitle(t, w, title+"|done")
}
