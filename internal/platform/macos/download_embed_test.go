//go:build darwin && !ios

package macos

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestEmbeddedNewViewDownloads verifies that an embedded macOS view (NewView)
// configures the Apple transfer host on demand when core.Scope.Download is used
// without overwriting it across additional views.
func TestEmbeddedNewViewDownloads(t *testing.T) {
	payload := []byte("embedded macos download payload")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	prevDir, prevID := macDownloadDir, macDownloadID
	onMain(func() {
		macDownloadDir, macDownloadID = "", ""
		macDownloadOnce = sync.Once{}
	})

	ready := make(chan *core.Scope, 1)
	var window objc.ID
	var ev *View
	dataDir := t.TempDir()
	onMain(func() {
		loadAppKit()
		const titled, backingBuffered = 1, 2
		window = objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(
			sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(200, 200, 200, 200), uint(titled), uint(backingBuffered), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		ev = NewView(func(cx *core.Scope) core.Node {
			select {
			case ready <- cx:
			default:
			}
			return core.View{}
		}, Options{
			ID:     "dev.nsgo.embedmacdl",
			Width:  200,
			Height: 200,
			Host:   engine.HostOptions{DataDir: dataDir},
		})
		window.Send(sel("setContentView:"), objc.ID(ev.Handle()))
	})
	t.Cleanup(func() {
		onMain(func() {
			if ev != nil {
				ev.Close()
			}
			if window != 0 {
				window.Send(sel("close"))
				window.Send(selRelease)
			}
			macDownloadDir, macDownloadID = prevDir, prevID
			macDownloadOnce = sync.Once{}
		})
	})

	var cx *core.Scope
	select {
	case cx = <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("embedded macOS NewView did not start")
	}

	dest := filepath.Join(t.TempDir(), "file.bin")
	done := make(chan core.DownloadProgress, 16)
	errCh := make(chan error, 1)
	cx.Post(func() {
		task, err := cx.Download(core.DownloadRequest{URL: server.URL + "/file"}, dest, core.DownloadOptions{})
		if err != nil {
			errCh <- err
			return
		}
		task.OnUpdate(cx, func(p core.DownloadProgress) {
			if p.State == core.DownloadCompleted || p.State == core.DownloadFailed {
				done <- p
			}
		})
		errCh <- nil
	})
	if err := <-errCh; err != nil {
		t.Fatalf("cx.Download in embedded macOS NewView: %v", err)
	}
	deadline := time.Now().Add(20 * time.Second)
	var completed *core.DownloadProgress
	for completed == nil && time.Now().Before(deadline) {
		select {
		case p := <-done:
			completed = &p
		default:
			onMain(func() {
				until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.05)
				objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
			})
		}
	}
	if completed == nil {
		t.Fatal("timed out waiting for embedded macOS download")
	}
	if completed.State != core.DownloadCompleted {
		t.Fatalf("embedded macOS download ended in %q: %s", completed.State, completed.Error)
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("downloaded file = %q, %v; want %q", got, err, payload)
	}
}
