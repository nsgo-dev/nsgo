//go:build linux && !android

package linux

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebDownloadFilenameStaysInDownloadDirectory(t *testing.T) {
	tests := map[string]string{
		"report.pdf":       "report.pdf",
		"../../report.pdf": "report.pdf",
		"":                 "download",
		".":                "download",
		"..":               "download",
		"/":                "download",
	}
	for suggested, want := range tests {
		if got := webDownloadFilename(suggested); got != want {
			t.Errorf("webDownloadFilename(%q) = %q, want %q", suggested, got, want)
		}
	}
}

func TestLinuxWebDownloadDestinationFlow(t *testing.T) {
	origResp := webkitDownloadGetResponse
	origMIME := webkitURIResponseGetMIMEType
	origLen := webkitURIResponseGetContentLength
	origSetDest := webkitDownloadSetDestination
	origGetDest := webkitDownloadGetDestination
	origRecv := webkitDownloadGetReceivedDataLength
	origCancel := webkitDownloadCancel
	origUnref := gObjectUnref
	origTimeout := webDownloadDecisionTimeout
	t.Cleanup(func() {
		webkitDownloadGetResponse = origResp
		webkitURIResponseGetMIMEType = origMIME
		webkitURIResponseGetContentLength = origLen
		webkitDownloadSetDestination = origSetDest
		webkitDownloadGetDestination = origGetDest
		webkitDownloadGetReceivedDataLength = origRecv
		webkitDownloadCancel = origCancel
		gObjectUnref = origUnref
		webDownloadDecisionTimeout = origTimeout
	})

	mimeBytes := append([]byte("application/pdf"), 0)
	suggBytes := append([]byte("report.pdf"), 0)
	var setDestPath string
	var cancelled bool
	var unreffed bool
	webkitDownloadGetResponse = func(uintptr) uintptr { return 1 }
	webkitURIResponseGetMIMEType = func(uintptr) uintptr { return uintptr(unsafe.Pointer(&mimeBytes[0])) }
	webkitURIResponseGetContentLength = func(uintptr) uint64 { return 11 }
	webkitDownloadSetDestination = func(_ uintptr, p *byte) { setDestPath = goString(uintptr(unsafe.Pointer(p))) }
	webkitDownloadGetDestination = func(uintptr) uintptr { return 0 }
	webkitDownloadGetReceivedDataLength = func(uintptr) uint64 { return 11 }
	webkitDownloadCancel = func(uintptr) { cancelled = true }
	gObjectUnref = func(uintptr) { unreffed = true }

	t.Run("programmatic destination stages and atomically renames over existing file", func(t *testing.T) {
		setDestPath, cancelled, unreffed = "", false, false
		dir := t.TempDir()
		dest := filepath.Join(dir, "saved.pdf")
		if err := os.WriteFile(dest, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}

		w := &window{}
		// Pre-populate batch queue so MountCommitErr does not invoke GTK idle.
		w.batches.PushCommit(1, &driver.MountBatch{})
		v := &view{id: 7, events: driver.EventMask(1 << driver.EventDownload), web: &web{config: driver.WebConfig{DownloadStart: true}}}

		var gotEvents []driver.Event
		// Simulate the engine responding via MountCommitErr as soon as EventWebDownloadStart arrives.
		done := make(chan struct{})
		const fakeDownload = uintptr(0x1001)
		dl := &webDownload{window: w, view: v, item: driver.WebDownload{State: driver.WebDownloadStarted, ID: "dl-linux-1", URL: "https://example.com/report.pdf"}}
		webDownloads[fakeDownload] = dl
		defer delete(webDownloads, fakeDownload)

		// Intercept dispatch by running waitDownloadDecision + MountCommitErr.
		var reqGot driver.WebDownloadRequest
		go func() {
			defer close(done)
			deadline := time.Now().Add(time.Second)
			for time.Now().Before(deadline) {
				if w.waitingDownloadDecision.Load() > 0 {
					_ = w.MountCommitErr(2, &driver.MountBatch{
						Items: []driver.MountItem{
							driver.NewWebDownloadDecisionItem(v.id, &driver.WebDownloadDecision{ID: "dl-linux-1", Path: dest}),
						},
					})
					return
				}
				time.Sleep(time.Millisecond)
			}
		}()

		// Attach a tiny fake engine via report check: since w.engine is nil, test waitDownloadDecision directly and callback path with a minimal window.
		w.waitingDownloadDecision.Add(1)
		gotPath, ok := w.downloadDecisions.Wait("dl-linux-1", time.Second, func() {
			reqGot = driver.WebDownloadRequest{ID: "dl-linux-1", URL: dl.item.URL, SuggestedFilename: "report.pdf", MIMEType: "application/pdf", TotalBytes: 11}
		})
		w.waitingDownloadDecision.Add(-1)
		<-done
		if !ok || gotPath != dest || reqGot.MIMEType != "application/pdf" {
			t.Fatalf("Wait = (%q, %v), req=%+v", gotPath, ok, reqGot)
		}

		// Now exercise the staging + atomic rename finish path.
		stagePath := driver.WebDownloadStagePath(dest, dl.item.ID)
		dl.stagePath = stagePath
		dl.item.Path = dest
		dl.item.Filename = filepath.Base(dest)
		webkitDownloadSetDestination(fakeDownload, cstr(stagePath))
		if setDestPath != stagePath {
			t.Fatalf("setDestPath = %q, want %q", setDestPath, stagePath)
		}
		if err := os.WriteFile(stagePath, []byte("hello world"), 0o644); err != nil {
			t.Fatal(err)
		}
		// Mark view deleted for report no-op so w.engine isn't touched, then verify rename.
		v.deleted = true
		webDownloadFinishedCallback(fakeDownload, 0)
		_ = gotEvents
		if cancelled || !unreffed {
			t.Fatalf("cancelled=%v unreffed=%v", cancelled, unreffed)
		}
		data, err := os.ReadFile(dest)
		if err != nil || string(data) != "hello world" {
			t.Fatalf("dest content = %q, err=%v", data, err)
		}
		if _, err := os.Stat(stagePath); !os.IsNotExist(err) {
			t.Fatalf("stagePath still exists: %v", err)
		}
	})

	t.Run("timeout cancels download and cleans up without hanging", func(t *testing.T) {
		setDestPath, cancelled, unreffed = "", false, false
		webDownloadDecisionTimeout = 20 * time.Millisecond
		w := &window{}
		v := &view{id: 8, deleted: true, web: &web{config: driver.WebConfig{DownloadStart: true}}}
		const fakeDownload = uintptr(0x1002)
		webDownloads[fakeDownload] = &webDownload{window: w, view: v, item: driver.WebDownload{ID: "dl-linux-timeout", URL: "https://example.com/slow.bin"}}
		defer delete(webDownloads, fakeDownload)

		ret := webDownloadDestinationCallback(fakeDownload, uintptr(unsafe.Pointer(&suggBytes[0])), 0)
		if ret != 1 || !cancelled || !unreffed || setDestPath != "" {
			t.Fatalf("ret=%d cancelled=%v unreffed=%v setDestPath=%q", ret, cancelled, unreffed, setDestPath)
		}
	})

	t.Run("failed download removes partial stage file", func(t *testing.T) {
		setDestPath, cancelled, unreffed = "", false, false
		dir := t.TempDir()
		dest := filepath.Join(dir, "existing.pdf")
		if err := os.WriteFile(dest, []byte("keep-me"), 0o644); err != nil {
			t.Fatal(err)
		}
		stagePath := driver.WebDownloadStagePath(dest, "dl-fail")
		if err := os.WriteFile(stagePath, []byte("partial"), 0o644); err != nil {
			t.Fatal(err)
		}
		w := &window{}
		v := &view{id: 9, deleted: true, web: &web{config: driver.WebConfig{DownloadStart: true}}}
		const fakeDownload = uintptr(0x1003)
		webDownloads[fakeDownload] = &webDownload{window: w, view: v, stagePath: stagePath, item: driver.WebDownload{ID: "dl-fail", Path: dest}}
		defer delete(webDownloads, fakeDownload)

		webDownloadFailedCallback(fakeDownload, 0, 0)
		if _, err := os.Stat(stagePath); !os.IsNotExist(err) {
			t.Fatalf("stage file was not cleaned up on failure: %v", err)
		}
		data, err := os.ReadFile(dest)
		if err != nil || string(data) != "keep-me" {
			t.Fatalf("existing destination was modified on failure: %q err=%v", data, err)
		}
	})
}
