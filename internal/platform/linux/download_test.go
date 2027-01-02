//go:build linux && !android

package linux

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/bgdownload"
)

func TestEnableDownloadsWiresHost(t *testing.T) {
	if err := loadDownloadSoup(); err != nil {
		t.Skipf("libsoup 3 unavailable: %v", err)
	}
	defer bgdownload.ResetForTest()
	prev := linuxDownloadDir
	defer func() { linuxDownloadDir = prev }()

	payload := bytes.Repeat([]byte("linux-libsoup-download!"), 16<<10)
	const etag = `"linux-etag-1"`
	var sawRange atomic.Bool
	gate := make(chan struct{})
	var firstSent sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Linux-Test") != "ok" {
			http.Error(w, "missing header", http.StatusForbidden)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Accept-Ranges", "bytes")
		if rng := r.Header.Get("Range"); rng != "" {
			if r.Header.Get("If-Range") != etag {
				http.Error(w, "bad if-range", http.StatusBadRequest)
				return
			}
			startStr := strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-")
			start, _ := strconv.ParseInt(startStr, 10, 64)
			sawRange.Store(true)
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(payload)-1, len(payload)))
			w.Header().Set("Content-Length", strconv.FormatInt(int64(len(payload))-start, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[start:])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload[:64<<10])
		w.(http.Flusher).Flush()
		firstSent.Do(func() { close(gate) })
		<-r.Context().Done()
	}))
	defer server.Close()

	dir := t.TempDir()
	w := &window{dataDir: dir}
	var enabler driver.DownloadEnabler = w
	enabler.EnableDownloads()

	updates := make(chan driver.DownloadProgress, 64)
	stop := driver.HearDownloads(func(p driver.DownloadProgress) { updates <- p })
	defer stop()

	dest := filepath.Join(dir, "file.bin")
	if err := driver.SendDownload(driver.DownloadCommand{
		Op:      "start",
		ID:      "linuxdl01",
		URL:     server.URL + "/file.bin",
		Path:    dest,
		Headers: map[string]string{"X-Linux-Test": "ok"},
	}); err != nil {
		t.Fatalf("SendDownload: %v", err)
	}

	waitFor := func(cond func(driver.DownloadProgress) bool) driver.DownloadProgress {
		t.Helper()
		timer := time.NewTimer(15 * time.Second)
		defer timer.Stop()
		for {
			select {
			case p := <-updates:
				if p.ID != "linuxdl01" {
					continue
				}
				if p.State == "failed" {
					t.Fatalf("download failed: %+v", p)
				}
				if cond(p) {
					return p
				}
			case <-timer.C:
				t.Fatal("timed out waiting for Linux background download")
			}
		}
	}

	<-gate
	waitFor(func(p driver.DownloadProgress) bool { return p.State == "running" && p.Loaded > 0 })
	if err := driver.SendDownload(driver.DownloadCommand{Op: "pause", ID: "linuxdl01"}); err != nil {
		t.Fatal(err)
	}
	waitFor(func(p driver.DownloadProgress) bool { return p.State == "paused" })
	if err := driver.SendDownload(driver.DownloadCommand{Op: "resume", ID: "linuxdl01"}); err != nil {
		t.Fatal(err)
	}
	waitFor(func(p driver.DownloadProgress) bool { return p.State == "completed" })

	if !sawRange.Load() {
		t.Fatal("libsoup resume did not send Range request")
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("got %d/%d bytes (%v)", len(got), len(payload), err)
	}
}

func TestLinuxDownloadPinnedTLS(t *testing.T) {
	if err := loadDownloadSoup(); err != nil {
		t.Skipf("libsoup 3 unavailable: %v", err)
	}
	defer bgdownload.ResetForTest()

	payload := []byte("linux-pinned-tls-body")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()
	pin := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))

	otherKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	otherDER, err := x509.CreateCertificate(rand.Reader, otherTmpl, otherTmpl, &otherKey.PublicKey, otherKey)
	if err != nil {
		t.Fatal(err)
	}
	otherPin := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: otherDER}))

	cases := []struct {
		name, url, pin, want string
	}{
		{"valid pin", server.URL + "/ok", pin, "completed"},
		{"system trust rejects self-signed", server.URL + "/sys", "", "failed"},
		{"wrong host rejected", strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + "/host", pin, "failed"},
		{"wrong leaf rejected", server.URL + "/other", otherPin, "failed"},
		{"invalid PEM rejected", server.URL + "/bad", "invalid", "failed"},
	}

	dir := t.TempDir()
	w := &window{dataDir: dir}
	w.EnableDownloads()

	updates := make(chan driver.DownloadProgress, 64)
	stop := driver.HearDownloads(func(p driver.DownloadProgress) { updates <- p })
	defer stop()

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dest := filepath.Join(dir, fmt.Sprintf("tls-%d.bin", i))
			if err := os.WriteFile(dest, []byte("keep"), 0o600); err != nil {
				t.Fatal(err)
			}
			id := fmt.Sprintf("ltls%d", i)
			if err := driver.SendDownload(driver.DownloadCommand{
				Op:             "start",
				ID:             id,
				URL:            tc.url,
				Path:           dest,
				CertificatePEM: tc.pin,
			}); err != nil {
				t.Fatal(err)
			}
			timer := time.NewTimer(15 * time.Second)
			defer timer.Stop()
			for {
				select {
				case p := <-updates:
					if p.ID != id {
						continue
					}
					if p.State != "completed" && p.State != "failed" {
						continue
					}
					if p.State != tc.want {
						t.Fatalf("state = %q (err=%q), want %q", p.State, p.Error, tc.want)
					}
					actual, _ := os.ReadFile(dest)
					if tc.want == "completed" {
						if !bytes.Equal(actual, payload) {
							t.Fatalf("payload mismatch")
						}
					} else if string(actual) != "keep" {
						t.Fatalf("failed download modified destination: %q", actual)
					}
					return
				case <-timer.C:
					t.Fatalf("timed out waiting for %s", tc.name)
				}
			}
		})
	}
}
