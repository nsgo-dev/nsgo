package android

import (
	"cmp"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebDownloadJava compiles and runs WebDownload.java on the host JVM against two local HTTP servers, verifying filename sanitization, data:/base64 decoding, same-origin and cross-origin header/Referer/cookie isolation across redirects, HTTP error handling and cancellation when a web view closes.
func TestWebDownloadJava(t *testing.T) {
	javac, java := androidJDK(t)
	classes := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), javac, "-d", classes,
		filepath.Join("java", "dev", "oneo", "nsgo", "WebDownload.java"),
		filepath.Join("testdata", "WebDownloadCheck.java")).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}

	writeEcho := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "auth=%s\ncookie=%s\nua=%s\nreferer=%s\n",
			r.Header.Get("X-App-Token"), r.Header.Get("Cookie"), r.Header.Get("User-Agent"), r.Header.Get("Referer"))
	}

	originB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeEcho(w, r)
	}))
	t.Cleanup(originB.Close)

	var originA *httptest.Server
	originA = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/file":
			writeEcho(w, r)
		case "/redirect-same":
			http.Redirect(w, r, "/file", http.StatusFound)
		case "/redirect-cross":
			http.Redirect(w, r, originB.URL+"/target", http.StatusFound)
		case "/redirect-file":
			w.Header().Set("Location", "file:///etc/passwd")
			w.WriteHeader(http.StatusFound)
		case "/missing":
			http.Error(w, "not found", http.StatusNotFound)
		case "/slow":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			flusher, _ := w.(http.Flusher)
			chunk := make([]byte, 1024)
			for range 200 {
				if _, err := w.Write(chunk); err != nil {
					return
				}
				if flusher != nil {
					flusher.Flush()
				}
				select {
				case <-r.Context().Done():
					return
				case <-time.After(50 * time.Millisecond):
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(originA.Close)

	dir := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.WebDownloadCheck",
		dir, originA.URL, originB.URL).CombinedOutput(); err != nil {
		t.Fatalf("WebDownloadCheck: %v\n%s", err, out)
	}
}

// TestWebDownloadStartJava runs WebNode.java on the host JVM against Android stubs with WebConfig.DownloadStart set: WebDownloadStartCheck asserts that a download asks before it is requested or written and does what the app decides, and the requests and events it reports decode as the ones core.WebView.OnDownloadStart and OnDownload get.
func TestWebDownloadStartJava(t *testing.T) {
	var (
		mu   sync.Mutex
		hits []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, r.URL.Path)
		mu.Unlock()
		fmt.Fprint(w, "hello")
	}))
	t.Cleanup(server.Close)
	dir := t.TempDir()

	var in writer
	in.str(dir)
	in.str(server.URL)
	r := reader{runJavaAlgorithm(t, "weberror", "WebDownloadStartCheck", in.buf, "WebNode", "WebMedia", "WebDownload", "Protocol", "NativeStateStore")}

	var ids []string
	wantRequests := []driver.WebDownloadRequest{
		{URL: server.URL + "/file", SuggestedFilename: "download", MIMEType: "text/plain", TotalBytes: 5},
		{URL: server.URL + "/dropped", SuggestedFilename: "download", MIMEType: "text/plain", TotalBytes: -1},
		{URL: server.URL + "/file", SuggestedFilename: "download", MIMEType: "text/plain", TotalBytes: 5},
		{URL: "data:text/plain;base64,ZGF0YQ==", SuggestedFilename: "notes.txt", MIMEType: "text/plain", TotalBytes: -1},
		{URL: "blob:https://app.example/1", SuggestedFilename: "blob.bin", MIMEType: "application/octet-stream", TotalBytes: 5},
		{URL: server.URL + "/late", SuggestedFilename: "download", MIMEType: "text/plain", TotalBytes: 5},
	}
	if n := int(r.u32()); n != len(wantRequests) {
		t.Fatalf("the app was asked about %d downloads, want %d", n, len(wantRequests))
	}
	for i, want := range wantRequests {
		data := r.str()
		got := readWebDownloadRequest(data)
		if got == nil || got.ID == "" || slices.Contains(ids, got.ID) {
			t.Fatalf("request %d is %s", i, data)
		}
		ids = append(ids, got.ID)
		want.ID = got.ID
		if *got != want {
			t.Errorf("request %d = %+v, want %+v", i, *got, want)
		}
	}

	wantEvents := []driver.WebDownload{
		{State: driver.WebDownloadStarted, ID: ids[0], URL: server.URL + "/file", Filename: "chosen.txt", Path: filepath.Join(dir, "chosen.txt")},
		{State: driver.WebDownloadFinished, ID: ids[0], URL: server.URL + "/file", Filename: "chosen.txt", Path: filepath.Join(dir, "chosen.txt"), Bytes: 5},
		{State: driver.WebDownloadStarted, ID: ids[2], URL: server.URL + "/file", Filename: "a.txt", Path: filepath.Join(dir, "missing", "a.txt")},
		{State: driver.WebDownloadFailed, ID: ids[2], URL: server.URL + "/file", Filename: "a.txt", Path: filepath.Join(dir, "missing", "a.txt")},
		{State: driver.WebDownloadStarted, ID: ids[3], URL: "data:text/plain;base64,ZGF0YQ==", Filename: "data.txt", Path: filepath.Join(dir, "data.txt")},
		{State: driver.WebDownloadFinished, ID: ids[3], URL: "data:text/plain;base64,ZGF0YQ==", Filename: "data.txt", Path: filepath.Join(dir, "data.txt"), Bytes: 4},
		{State: driver.WebDownloadStarted, ID: ids[4], URL: "blob:https://app.example/1", Filename: "blob.bin", Path: filepath.Join(dir, "blob.bin")},
		{State: driver.WebDownloadFinished, ID: ids[4], URL: "blob:https://app.example/1", Filename: "blob.bin", Path: filepath.Join(dir, "blob.bin"), Bytes: 5},
		{State: driver.WebDownloadFailed, URL: "ftp://app.example/a", Filename: "download"},
	}
	if n := int(r.u32()); n != len(wantEvents) {
		t.Fatalf("Java reported %d download events, want %d", n, len(wantEvents))
	}
	for i, want := range wantEvents {
		data := r.str()
		got := readWebDownload(data)
		if got == nil || (got.Message != "") != (want.State == driver.WebDownloadFailed) {
			t.Fatalf("event %d is %s", i, data)
		}
		want.ID, want.Message = cmp.Or(want.ID, got.ID), got.Message
		if *got != want {
			t.Errorf("event %d = %+v, want %+v", i, *got, want)
		}
	}
	if len(r.buf) != 0 {
		t.Errorf("Java wrote %d unexpected trailing bytes", len(r.buf))
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"/file", "/file"}; !slices.Equal(hits, want) {
		t.Errorf("the server was asked for %q, want %q: a download was fetched before the app decided, or after it was dropped", hits, want)
	}
}

// TestWriteWebDownloadDecision verifies that writeWebCommand serializes WebDecideDownload as NsgoView reads it: the command, the download's ID and the path.
func TestWriteWebDownloadDecision(t *testing.T) {
	for _, path := range []string{"/data/user/0/app/files/a.txt", ""} {
		it := driver.NewWebDownloadDecisionItem(3, &driver.WebDownloadDecision{ID: "dl-1", Path: path})
		var w writer
		writeWebCommand(&w, &it)
		r := reader{w.buf}
		if command, id, got := driver.WebCommand(r.byte()), r.str(), r.str(); command != driver.WebDecideDownload || id != "dl-1" || got != path || len(r.buf) != 0 {
			t.Errorf("decision %q wrote (%d, %q, %q), %d bytes left", path, command, id, got, len(r.buf))
		}
	}
}
