//go:build windows

package windows

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/bgdownload"
)

func TestEnableDownloadsWiresHost(t *testing.T) {
	defer bgdownload.ResetForTest()
	prev := winDownloadDir
	defer func() { winDownloadDir = prev }()

	payload := []byte("windows-enabler-download")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	dir := t.TempDir()
	w := &window{dataDir: dir}
	var enabler driver.DownloadEnabler = w
	enabler.EnableDownloads()

	updates := make(chan driver.DownloadProgress, 32)
	stop := driver.HearDownloads(func(p driver.DownloadProgress) { updates <- p })
	defer stop()

	dest := filepath.Join(dir, "file.bin")
	if err := driver.SendDownload(driver.DownloadCommand{
		Op:   "start",
		ID:   "windl01",
		URL:  server.URL,
		Path: dest,
	}); err != nil {
		t.Fatalf("SendDownload: %v", err)
	}

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		select {
		case p := <-updates:
			if p.ID != "windl01" {
				continue
			}
			if p.State == "failed" {
				t.Fatalf("download failed: %+v", p)
			}
			if p.State == "completed" {
				got, err := os.ReadFile(dest)
				if err != nil || !bytes.Equal(got, payload) {
					t.Fatalf("got %q, want %q (%v)", got, payload, err)
				}
				return
			}
		case <-timer.C:
			t.Fatal("timed out waiting for Windows background download")
		}
	}
}
