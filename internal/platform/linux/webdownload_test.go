//go:build linux && !android

package linux

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebDownloadStartNative verifies WebView.OnDownloadStart end-to-end on
// WebKitGTK 6.0: choosing a custom destination (atomically overwriting an
// existing file) and cancelling a second download before its body is written.
func TestWebDownloadStartNative(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("NSGO_TEST_WEBKIT_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_WEBKIT_PROCESS="+t.Name())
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

	const payload = "hello webkit"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/allow":
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
			_, _ = w.Write([]byte(payload))
		case "/cancel":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", `attachment; filename="skip.bin"`)
			_, _ = w.Write([]byte("do-not-save"))
		default:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html>
<a id="a" href="/allow" download>allow</a>
<a id="c" href="/cancel" download>cancel</a>
<script>
window.addEventListener('load', () => {
  document.getElementById('a').click();
  setTimeout(() => document.getElementById('c').click(), 150);
});
</script>`))
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "chosen.txt")
	if err := os.WriteFile(dest, []byte("old-content"), 0o644); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var reqs []core.WebDownloadRequest
	var events []core.WebDownload
	cancelSeen := false

	app := func(cx *core.Scope) core.Node {
		return core.WebView{
			Source: core.WebSrc(srv.URL + "/"),
			Style:  core.Style{Width: driver.Pt(200), Height: driver.Pt(150)},
			OnDownloadStart: func(req core.WebDownloadRequest, decide func(path string)) {
				mu.Lock()
				reqs = append(reqs, req)
				if strings.HasSuffix(req.URL, "/cancel") {
					cancelSeen = true
					mu.Unlock()
					decide("")
					return
				}
				mu.Unlock()
				decide(dest)
			},
			OnDownload: func(dl core.WebDownload) {
				mu.Lock()
				events = append(events, dl)
				mu.Unlock()
			},
		}
	}

	startTestWindow(t, app, Options{Title: "nsgo-native-" + t.Name(), Width: 200, Height: 150})

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		finished := false
		for _, ev := range events {
			if ev.State == core.WebDownloadFinished && ev.Path == dest {
				finished = true
			}
			if ev.State == core.WebDownloadFailed {
				mu.Unlock()
				t.Fatalf("unexpected download failure: %+v", ev)
			}
		}
		done := finished && cancelSeen
		mu.Unlock()
		if done {
			// Give WebKit a short window to ensure the cancelled download emits no events.
			time.Sleep(150 * time.Millisecond)
			break
		}
		if time.Now().After(deadline) {
			mu.Lock()
			t.Fatalf("timed out waiting for WebKitGTK downloads: reqs=%+v events=%+v", reqs, events)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(reqs) != 2 {
		t.Fatalf("reqs = %+v, want 2 download requests", reqs)
	}
	if reqs[0].SuggestedFilename != "report.txt" || reqs[0].MIMEType != "text/plain" || reqs[0].TotalBytes != int64(len(payload)) {
		t.Fatalf("first req = %+v, want report.txt text/plain %d", reqs[0], len(payload))
	}
	if len(events) != 2 || events[0].State != core.WebDownloadStarted || events[1].State != core.WebDownloadFinished ||
		events[1].Path != dest || events[1].Bytes != int64(len(payload)) {
		t.Fatalf("events = %+v, want only started+finished for %q", events, dest)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != payload {
		t.Fatalf("dest content = %q, err=%v, want %q", data, err, payload)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "chosen.txt" {
		t.Fatalf("dir entries = %v, err=%v, want only chosen.txt (no leftover stage file)", entries, err)
	}
}
