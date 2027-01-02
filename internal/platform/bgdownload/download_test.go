package bgdownload

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// testTransport adapts Go's net/http for unit testing bgdownload's pure-Go
// state machine without pulling net/http into production packages.
func testTransport(nowFn func() time.Time) Transport {
	if nowFn == nil {
		nowFn = time.Now
	}
	baseTransport := &http.Transport{
		DisableCompression: true,
		TLSClientConfig:    &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return func(ctx context.Context, req Request, consume func(Response, io.Reader) error) error {
		tr := baseTransport
		if req.CertificatePEM != "" {
			block, _ := pem.Decode([]byte(req.CertificatePEM))
			if block == nil || block.Type != "CERTIFICATE" {
				return SafeError("the pinned certificate is invalid for the download host")
			}
			expected, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return SafeError("the pinned certificate is invalid for the download host")
			}
			u, err := url.Parse(req.URL)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" {
				return SafeError("a pinned download requires HTTPS")
			}
			now := nowFn()
			if now.Before(expected.NotBefore) || now.After(expected.NotAfter) || expected.VerifyHostname(u.Hostname()) != nil {
				return SafeError("the pinned certificate is invalid for the download host")
			}
			dialer := &net.Dialer{Timeout: 10 * time.Second}
			pinnedTr := &http.Transport{
				DisableCompression: true,
				DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					host, _, err := net.SplitHostPort(addr)
					if err != nil {
						host = addr
					}
					raw, err := dialer.DialContext(ctx, network, addr)
					if err != nil {
						return nil, err
					}
					cfg := &tls.Config{
						MinVersion:         tls.VersionTLS12,
						ServerName:         host,
						InsecureSkipVerify: true,
						VerifyConnection: func(cs tls.ConnectionState) error {
							if len(cs.PeerCertificates) == 0 || !bytes.Equal(cs.PeerCertificates[0].Raw, expected.Raw) {
								return SafeError("the server certificate differs from the pinned certificate")
							}
							leaf := cs.PeerCertificates[0]
							now := nowFn()
							if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
								return SafeError("the pinned certificate has expired or is not yet valid")
							}
							if err := leaf.VerifyHostname(host); err != nil {
								return SafeError("the pinned certificate does not match the download host")
							}
							return nil
						},
					}
					conn := tls.Client(raw, cfg)
					if err := conn.HandshakeContext(ctx); err != nil {
						_ = raw.Close()
						return nil, err
					}
					return conn, nil
				},
			}
			defer pinnedTr.CloseIdleConnections()
			tr = pinnedTr
		}

		client := &http.Client{
			Transport: tr,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.URL, nil)
		if err != nil {
			return err
		}
		for k, v := range req.Headers {
			httpReq.Header.Set(k, v)
		}
		resp, err := client.Do(httpReq)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if safe, ok := errors.AsType[SafeError](err); ok {
				return safe
			}
			return SafeError("the download connection failed")
		}
		defer resp.Body.Close()
		headers := make(map[string][]string, len(resp.Header))
		for k, vs := range resp.Header {
			ck := driver.CanonicalHeaderKey(k)
			headers[ck] = append(headers[ck], vs...)
		}
		return consume(Response{
			Status:        resp.StatusCode,
			Headers:       headers,
			ContentLength: resp.ContentLength,
		}, resp.Body)
	}
}

func waitProgress(t *testing.T, ch <-chan driver.DownloadProgress, id string, match func(driver.DownloadProgress) bool) driver.DownloadProgress {
	t.Helper()
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case p := <-ch:
			if id != "" && p.ID != id {
				continue
			}
			if match(p) {
				return p
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for download progress (id=%q)", id)
		}
	}
}

func TestDownloadFullWithProgressAndHeaders(t *testing.T) {
	payload := bytes.Repeat([]byte("desktop-bgdownload-payload!"), 32<<10) // ~864 KiB
	var gotHeader atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader.Store(r.Header.Get("X-Download-Token"))
		if r.Header.Get("Accept-Encoding") != "identity" {
			http.Error(w, "expected identity encoding", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		for rem := payload; len(rem) > 0; {
			n := min(len(rem), 64<<10)
			if _, err := w.Write(rem[:n]); err != nil {
				return
			}
			w.(http.Flusher).Flush()
			rem = rem[n:]
			time.Sleep(8 * time.Millisecond)
		}
	}))
	defer server.Close()

	root := t.TempDir()
	dest := filepath.Join(root, "archive.bin")
	if err := os.WriteFile(dest, []byte("old-content"), 0o600); err != nil {
		t.Fatal(err)
	}

	updates := make(chan driver.DownloadProgress, 256)
	mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) {
		updates <- p
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	mgr.progressInterval = 20 * time.Millisecond

	mgr.Command(driver.DownloadCommand{
		Op:      "start",
		ID:      "full01",
		URL:     server.URL + "/archive.bin",
		Path:    dest,
		Headers: map[string]string{"X-Download-Token": "secret-123"},
	})

	var sawIntermediate bool
	var lastLoaded int64
	done := waitProgress(t, updates, "full01", func(p driver.DownloadProgress) bool {
		if p.State == "failed" {
			t.Fatalf("unexpected failure: %+v", p)
		}
		if p.State == "running" && p.Loaded > 0 && p.Loaded < int64(len(payload)) {
			sawIntermediate = true
			if p.Total != int64(len(payload)) {
				t.Errorf("progress Total = %d, want %d", p.Total, len(payload))
			}
		}
		if p.Loaded < lastLoaded {
			t.Errorf("Loaded went backwards: %d -> %d", lastLoaded, p.Loaded)
		}
		lastLoaded = p.Loaded
		return p.State == "completed"
	})

	if done.Loaded != int64(len(payload)) || done.Total != int64(len(payload)) || done.Path != dest {
		t.Fatalf("completed progress = %+v", done)
	}
	if !sawIntermediate {
		t.Fatal("expected at least one intermediate running progress update")
	}
	if got, _ := gotHeader.Load().(string); got != "secret-123" {
		t.Fatalf("X-Download-Token = %q, want secret-123", got)
	}
	actual, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(actual, payload) {
		t.Fatalf("published %d/%d bytes: %v", len(actual), len(payload), err)
	}
	if _, err := os.Stat(partialPathFor(dest, "full01")); !os.IsNotExist(err) {
		t.Fatalf("partial file still exists: %v", err)
	}
}

func TestDownloadRedirectsAndHeaderStripping(t *testing.T) {
	payload := []byte("redirected-body")
	var gotAuthOnTarget atomic.Value
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthOnTarget.Store(r.Header.Get("Authorization"))
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/final", http.StatusFound)
	}))
	defer redirector.Close()

	root := t.TempDir()
	dest := filepath.Join(root, "redir.bin")
	updates := make(chan driver.DownloadProgress, 32)
	mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) {
		updates <- p
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()

	mgr.Command(driver.DownloadCommand{
		Op:      "start",
		ID:      "redir01",
		URL:     redirector.URL + "/start",
		Path:    dest,
		Headers: map[string]string{"Authorization": "Bearer secret"},
	})
	waitProgress(t, updates, "redir01", func(p driver.DownloadProgress) bool {
		if p.State == "failed" {
			t.Fatalf("unexpected failure: %+v", p)
		}
		return p.State == "completed"
	})
	if got, _ := gotAuthOnTarget.Load().(string); got != "" {
		t.Fatalf("Authorization header leaked across origins: %q", got)
	}
	if actual, err := os.ReadFile(dest); err != nil || !bytes.Equal(actual, payload) {
		t.Fatalf("got %q, want %q (%v)", actual, payload, err)
	}
}

func TestDownloadPauseAndRangeResumeWithETagAcrossRestart(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789abcdef"), 64<<10) // 1 MiB
	const etag = `"etag-v1"`

	var sawRange atomic.Bool
	var sawIfRange atomic.Value
	var rangeOffset atomic.Int64
	gate := make(chan struct{})
	var firstChunkSent sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Auth") != "keep-me" {
			http.Error(w, "missing auth", http.StatusForbidden)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Accept-Ranges", "bytes")
		if rng := r.Header.Get("Range"); rng != "" {
			if r.Header.Get("If-Range") != etag {
				http.Error(w, "unexpected If-Range: "+r.Header.Get("If-Range"), http.StatusBadRequest)
				return
			}
			sawIfRange.Store(r.Header.Get("If-Range"))
			startStr := strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-")
			start, err := strconv.ParseInt(startStr, 10, 64)
			if err != nil || start <= 0 || start >= int64(len(payload)) {
				http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			sawRange.Store(true)
			rangeOffset.Store(start)
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(payload)-1, len(payload)))
			w.Header().Set("Content-Length", strconv.FormatInt(int64(len(payload))-start, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[start:])
			return
		}

		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		chunk := payload[:128<<10]
		if _, err := w.Write(chunk); err != nil {
			return
		}
		w.(http.Flusher).Flush()
		firstChunkSent.Do(func() { close(gate) })
		select {
		case <-r.Context().Done():
			return
		case <-time.After(10 * time.Second):
		}
	}))
	defer server.Close()

	root := t.TempDir()
	journalDir := filepath.Join(root, "journal")
	dest := filepath.Join(root, "video.mp4")

	updates := make(chan driver.DownloadProgress, 256)
	mgr1, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr1.Close()
	mgr1.progressInterval = 10 * time.Millisecond

	mgr1.Command(driver.DownloadCommand{
		Op:      "start",
		ID:      "resume01",
		URL:     server.URL + "/video.mp4",
		Path:    dest,
		Headers: map[string]string{"X-Auth": "keep-me"},
	})

	<-gate
	waitProgress(t, updates, "resume01", func(p driver.DownloadProgress) bool {
		return p.State == "running" && p.Loaded > 0
	})
	mgr1.Command(driver.DownloadCommand{Op: "pause", ID: "resume01"})

	paused := waitProgress(t, updates, "resume01", func(p driver.DownloadProgress) bool {
		return p.State == "paused"
	})
	if paused.Loaded <= 0 || paused.Loaded >= int64(len(payload)) {
		t.Fatalf("paused Loaded = %d, want in (0, %d)", paused.Loaded, len(payload))
	}
	if _, err := os.Stat(partialPathFor(dest, "resume01")); err != nil {
		t.Fatalf("partial file missing while paused: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(journalDir, "resume01.json"))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("journal permissions = %v, err = %v", info, err)
		}
	}
	mgr1.Close()

	// Simulate app restart with a fresh Manager on the same journal directory.
	updates2 := make(chan driver.DownloadProgress, 256)
	mgr2, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) { updates2 <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr2.Close()

	mgr2.Command(driver.DownloadCommand{Op: "list"})
	restored := waitProgress(t, updates2, "resume01", func(p driver.DownloadProgress) bool {
		return p.State == "paused"
	})
	if restored.Loaded != paused.Loaded {
		t.Fatalf("restored Loaded = %d, want %d", restored.Loaded, paused.Loaded)
	}

	mgr2.Command(driver.DownloadCommand{Op: "resume", ID: "resume01"})
	done := waitProgress(t, updates2, "resume01", func(p driver.DownloadProgress) bool {
		if p.State == "failed" {
			t.Fatalf("resume failed: %+v", p)
		}
		return p.State == "completed"
	})
	if done.Loaded != int64(len(payload)) || done.Total != int64(len(payload)) {
		t.Fatalf("completed = %+v", done)
	}
	if !sawRange.Load() || rangeOffset.Load() != paused.Loaded {
		t.Fatalf("sawRange=%v offset=%d want=%d", sawRange.Load(), rangeOffset.Load(), paused.Loaded)
	}
	if got, _ := sawIfRange.Load().(string); got != etag {
		t.Fatalf("If-Range = %q, want %q", got, etag)
	}
	actual, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(actual, payload) {
		t.Fatalf("final file mismatch: len=%d want=%d err=%v", len(actual), len(payload), err)
	}
}

func TestDownloadPauseAndRangeResumeWithLastModified(t *testing.T) {
	payload := bytes.Repeat([]byte("last-modified-resume"), 32<<10)
	const lastMod = "Wed, 21 Oct 2026 07:28:00 GMT"
	var sawIfRange atomic.Value
	gate := make(chan struct{})
	var firstSent sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Weak ETag must be ignored in favor of Last-Modified for If-Range.
		w.Header().Set("ETag", `W/"weak-tag"`)
		w.Header().Set("Last-Modified", lastMod)
		if rng := r.Header.Get("Range"); rng != "" {
			sawIfRange.Store(r.Header.Get("If-Range"))
			startStr := strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-")
			start, _ := strconv.ParseInt(startStr, 10, 64)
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

	root := t.TempDir()
	dest := filepath.Join(root, "lm.bin")
	updates := make(chan driver.DownloadProgress, 128)
	mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	mgr.progressInterval = 10 * time.Millisecond

	mgr.Command(driver.DownloadCommand{Op: "start", ID: "lm01", URL: server.URL + "/lm", Path: dest})
	<-gate
	waitProgress(t, updates, "lm01", func(p driver.DownloadProgress) bool { return p.State == "running" && p.Loaded > 0 })
	mgr.Command(driver.DownloadCommand{Op: "pause", ID: "lm01"})
	waitProgress(t, updates, "lm01", func(p driver.DownloadProgress) bool { return p.State == "paused" })
	mgr.Command(driver.DownloadCommand{Op: "resume", ID: "lm01"})
	waitProgress(t, updates, "lm01", func(p driver.DownloadProgress) bool {
		if p.State == "failed" {
			t.Fatalf("unexpected failure: %+v", p)
		}
		return p.State == "completed"
	})
	if got, _ := sawIfRange.Load().(string); got != lastMod {
		t.Fatalf("If-Range = %q, want %q", got, lastMod)
	}
	actual, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(actual, payload) {
		t.Fatalf("file mismatch: len=%d want=%d err=%v", len(actual), len(payload), err)
	}
}

func TestDownloadRangeResumeFallbacks(t *testing.T) {
	t.Run("server ignores Range returns 200", func(t *testing.T) {
		v1 := bytes.Repeat([]byte("A"), 128<<10)
		v2 := bytes.Repeat([]byte("B"), 96<<10) // shorter updated resource!
		var requests atomic.Int32
		gate := make(chan struct{})
		var firstSent sync.Once

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := requests.Add(1)
			if n == 1 {
				w.Header().Set("ETag", `"v1"`)
				w.Header().Set("Content-Length", strconv.Itoa(len(v1)))
				_, _ = w.Write(v1[:64<<10])
				w.(http.Flusher).Flush()
				firstSent.Do(func() { close(gate) })
				<-r.Context().Done()
				return
			}
			w.Header().Set("ETag", `"v2"`)
			w.Header().Set("Content-Length", strconv.Itoa(len(v2)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(v2)
		}))
		defer server.Close()

		root := t.TempDir()
		dest := filepath.Join(root, "fallback200.bin")
		updates := make(chan driver.DownloadProgress, 128)
		mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Close()
		mgr.progressInterval = 10 * time.Millisecond

		mgr.Command(driver.DownloadCommand{Op: "start", ID: "fb200", URL: server.URL, Path: dest})
		<-gate
		waitProgress(t, updates, "fb200", func(p driver.DownloadProgress) bool { return p.State == "running" && p.Loaded > 0 })
		mgr.Command(driver.DownloadCommand{Op: "pause", ID: "fb200"})
		waitProgress(t, updates, "fb200", func(p driver.DownloadProgress) bool { return p.State == "paused" })
		mgr.Command(driver.DownloadCommand{Op: "resume", ID: "fb200"})
		waitProgress(t, updates, "fb200", func(p driver.DownloadProgress) bool {
			if p.State == "failed" {
				t.Fatalf("unexpected failure: %+v", p)
			}
			return p.State == "completed"
		})
		actual, err := os.ReadFile(dest)
		if err != nil || !bytes.Equal(actual, v2) {
			t.Fatalf("got %d bytes, want %d bytes of v2 (err=%v)", len(actual), len(v2), err)
		}
	})

	t.Run("server returns 416 retries from zero", func(t *testing.T) {
		payload := bytes.Repeat([]byte("R"), 128<<10)
		var saw416 atomic.Bool
		gate := make(chan struct{})
		var firstSent sync.Once

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", `"r416"`)
			if r.Header.Get("Range") != "" {
				saw416.Store(true)
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			if !saw416.Load() {
				w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
				_, _ = w.Write(payload[:64<<10])
				w.(http.Flusher).Flush()
				firstSent.Do(func() { close(gate) })
				<-r.Context().Done()
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			_, _ = w.Write(payload)
		}))
		defer server.Close()

		root := t.TempDir()
		dest := filepath.Join(root, "fallback416.bin")
		updates := make(chan driver.DownloadProgress, 128)
		mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Close()
		mgr.progressInterval = 10 * time.Millisecond

		mgr.Command(driver.DownloadCommand{Op: "start", ID: "fb416", URL: server.URL, Path: dest})
		<-gate
		waitProgress(t, updates, "fb416", func(p driver.DownloadProgress) bool { return p.State == "running" && p.Loaded > 0 })
		mgr.Command(driver.DownloadCommand{Op: "pause", ID: "fb416"})
		waitProgress(t, updates, "fb416", func(p driver.DownloadProgress) bool { return p.State == "paused" })
		mgr.Command(driver.DownloadCommand{Op: "resume", ID: "fb416"})
		waitProgress(t, updates, "fb416", func(p driver.DownloadProgress) bool {
			if p.State == "failed" {
				t.Fatalf("unexpected failure: %+v", p)
			}
			return p.State == "completed"
		})
		if !saw416.Load() {
			t.Fatal("expected 416 path to be exercised")
		}
		actual, err := os.ReadFile(dest)
		if err != nil || !bytes.Equal(actual, payload) {
			t.Fatalf("file mismatch after 416 retry")
		}
	})

	t.Run("server returns 206 with changed ETag fails safely", func(t *testing.T) {
		payload := bytes.Repeat([]byte("X"), 128<<10)
		gate := make(chan struct{})
		var firstSent sync.Once

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rng := r.Header.Get("Range"); rng != "" {
				startStr := strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-")
				start, _ := strconv.ParseInt(startStr, 10, 64)
				w.Header().Set("ETag", `"mutated"`)
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(payload)-1, len(payload)))
				w.Header().Set("Content-Length", strconv.FormatInt(int64(len(payload))-start, 10))
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(payload[start:])
				return
			}
			w.Header().Set("ETag", `"original"`)
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			_, _ = w.Write(payload[:64<<10])
			w.(http.Flusher).Flush()
			firstSent.Do(func() { close(gate) })
			<-r.Context().Done()
		}))
		defer server.Close()

		root := t.TempDir()
		dest := filepath.Join(root, "changed.bin")
		if err := os.WriteFile(dest, []byte("keep-previous"), 0o600); err != nil {
			t.Fatal(err)
		}
		updates := make(chan driver.DownloadProgress, 128)
		mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
		if err != nil {
			t.Fatal(err)
		}
		defer mgr.Close()
		mgr.progressInterval = 10 * time.Millisecond

		mgr.Command(driver.DownloadCommand{Op: "start", ID: "mut01", URL: server.URL, Path: dest})
		<-gate
		waitProgress(t, updates, "mut01", func(p driver.DownloadProgress) bool { return p.State == "running" && p.Loaded > 0 })
		mgr.Command(driver.DownloadCommand{Op: "pause", ID: "mut01"})
		waitProgress(t, updates, "mut01", func(p driver.DownloadProgress) bool { return p.State == "paused" })
		mgr.Command(driver.DownloadCommand{Op: "resume", ID: "mut01"})
		failed := waitProgress(t, updates, "mut01", func(p driver.DownloadProgress) bool { return p.State == "failed" })
		if !strings.Contains(failed.Error, "changed") {
			t.Fatalf("unexpected error: %q", failed.Error)
		}
		actual, err := os.ReadFile(dest)
		if err != nil || string(actual) != "keep-previous" {
			t.Fatalf("destination modified on failure: %q (%v)", actual, err)
		}
	})
}

func TestDownloadHTTPErrorAndCancellationCleanup(t *testing.T) {
	gate := make(chan struct{})
	var slowStarted sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			http.Error(w, "nope", http.StatusNotFound)
		case "/slow":
			w.Header().Set("Content-Length", strconv.Itoa(1<<20))
			_, _ = w.Write(bytes.Repeat([]byte{9}, 64<<10))
			w.(http.Flusher).Flush()
			slowStarted.Do(func() { close(gate) })
			<-r.Context().Done()
		}
	}))
	defer server.Close()

	root := t.TempDir()
	journalDir := filepath.Join(root, "journal")
	updates := make(chan driver.DownloadProgress, 128)
	mgr, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	mgr.progressInterval = 10 * time.Millisecond

	errDest := filepath.Join(root, "missing.bin")
	if err := os.WriteFile(errDest, []byte("intact"), 0o600); err != nil {
		t.Fatal(err)
	}
	mgr.Command(driver.DownloadCommand{
		Op:   "start",
		ID:   "err404",
		URL:  server.URL + "/missing?token=supersecret",
		Path: errDest,
	})
	failed := waitProgress(t, updates, "err404", func(p driver.DownloadProgress) bool { return p.State == "failed" })
	if failed.Error != "the server returned HTTP 404" {
		t.Fatalf("error = %q, want HTTP 404 message", failed.Error)
	}
	if strings.Contains(failed.Error, "supersecret") {
		t.Fatalf("error leaked URL query secret: %q", failed.Error)
	}
	if got, _ := os.ReadFile(errDest); string(got) != "intact" {
		t.Fatalf("404 modified existing destination: %q", got)
	}

	cancelDest := filepath.Join(root, "cancel.bin")
	if err := os.WriteFile(cancelDest, []byte("stay"), 0o600); err != nil {
		t.Fatal(err)
	}
	mgr.Command(driver.DownloadCommand{
		Op:      "start",
		ID:      "cancel01",
		URL:     server.URL + "/slow?secret=xyz",
		Path:    cancelDest,
		Headers: map[string]string{"Authorization": "Bearer secret-token"},
	})
	<-gate
	waitProgress(t, updates, "cancel01", func(p driver.DownloadProgress) bool {
		return p.State == "running" && p.Loaded > 0
	})
	mgr.Command(driver.DownloadCommand{Op: "cancel", ID: "cancel01"})
	waitProgress(t, updates, "cancel01", func(p driver.DownloadProgress) bool { return p.State == "canceled" })
	if _, err := os.Stat(partialPathFor(cancelDest, "cancel01")); !os.IsNotExist(err) {
		t.Fatalf("partial file was not deleted on cancel: %v", err)
	}
	if got, _ := os.ReadFile(cancelDest); string(got) != "stay" {
		t.Fatalf("cancel modified destination: %q", got)
	}
	rawJournal, err := os.ReadFile(filepath.Join(journalDir, "cancel01.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(rawJournal, []byte("secret-token")) || bytes.Contains(rawJournal, []byte("secret=xyz")) {
		t.Fatalf("terminal journal leaked credentials: %s", rawJournal)
	}
}

func TestDownloadRestartPersistenceAndForget(t *testing.T) {
	payload := []byte("persisted-payload")
	inFlightStarted := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			_, _ = w.Write(payload)
		case "/fail":
			w.WriteHeader(http.StatusInternalServerError)
		case "/hang":
			w.Header().Set("Content-Length", strconv.Itoa(1<<20))
			_, _ = w.Write(bytes.Repeat([]byte{1}, 16<<10))
			w.(http.Flusher).Flush()
			once.Do(func() { close(inFlightStarted) })
			<-r.Context().Done()
		}
	}))
	defer server.Close()

	root := t.TempDir()
	journalDir := filepath.Join(root, "journal")
	updates := make(chan driver.DownloadProgress, 128)
	mgr1, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr1.Close()

	okPath := filepath.Join(root, "ok.bin")
	failPath := filepath.Join(root, "fail.bin")
	hangPath := filepath.Join(root, "hang.bin")
	mgr1.Command(driver.DownloadCommand{Op: "start", ID: "ok1", URL: server.URL + "/ok", Path: okPath})
	mgr1.Command(driver.DownloadCommand{Op: "start", ID: "fail1", URL: server.URL + "/fail", Path: failPath})
	mgr1.Command(driver.DownloadCommand{Op: "start", ID: "hang1", URL: server.URL + "/hang", Path: hangPath})

	var okDone, failDone bool
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for !okDone || !failDone {
		select {
		case p := <-updates:
			if p.ID == "ok1" && p.State == "completed" {
				okDone = true
			}
			if p.ID == "fail1" && p.State == "failed" {
				failDone = true
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for ok1 (%v) and fail1 (%v)", okDone, failDone)
		}
	}
	<-inFlightStarted
	mgr1.Close()

	// Also plant a "publishing" record with its partial file intact to verify crash recovery.
	pubPath := filepath.Join(root, "pub.bin")
	pubData := []byte("recovered-from-publishing")
	if err := os.WriteFile(partialPathFor(pubPath, "pub1"), pubData, 0o600); err != nil {
		t.Fatal(err)
	}
	pubRec, _ := json.Marshal(&taskRecord{
		ID:     "pub1",
		Path:   pubPath,
		State:  "publishing",
		Loaded: int64(len(pubData)),
		Total:  int64(len(pubData)),
		Seq:    99,
	})
	if err := os.WriteFile(filepath.Join(journalDir, "pub1.json"), pubRec, 0o600); err != nil {
		t.Fatal(err)
	}

	var replayed []driver.DownloadProgress
	mgr2, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) {
		replayed = append(replayed, p)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr2.Close()

	mgr2.Command(driver.DownloadCommand{Op: "list"})
	got := map[string]driver.DownloadProgress{}
	for _, p := range replayed {
		got[p.ID] = p
	}
	if got["ok1"].State != "completed" || got["fail1"].State != "failed" ||
		got["hang1"].State != "interrupted" || got["pub1"].State != "completed" {
		t.Fatalf("replayed states = %+v", got)
	}
	if data, err := os.ReadFile(pubPath); err != nil || !bytes.Equal(data, pubData) {
		t.Fatalf("publishing crash recovery failed: %q, %v", data, err)
	}
	if _, err := os.Stat(partialPathFor(hangPath, "hang1")); !os.IsNotExist(err) {
		t.Fatalf("interrupted partial file not cleaned up on restore: %v", err)
	}

	mgr2.Command(driver.DownloadCommand{Op: "forget", ID: "ok1"})
	mgr2.Close()

	var afterForget []driver.DownloadProgress
	mgr3, err := NewManager(journalDir, testTransport(nil), func(p driver.DownloadProgress) {
		afterForget = append(afterForget, p)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr3.Close()
	mgr3.Command(driver.DownloadCommand{Op: "list"})
	for _, p := range afterForget {
		if p.ID == "ok1" {
			t.Fatalf("forgotten task ok1 was replayed: %+v", p)
		}
	}
}

func TestDownloadPinnedCertificate(t *testing.T) {
	payload := []byte("pinned-secret-file")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()
	cert := server.Certificate()
	pin := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))

	otherKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(99),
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
		name      string
		url       string
		pin       string
		now       time.Time
		wantState string
	}{
		{"valid exact pin", server.URL + "/ok", pin, time.Now(), "completed"},
		{"system trust rejects self-signed", server.URL + "/sys", "", time.Now(), "failed"},
		{"wrong hostname rejected", strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + "/host", pin, time.Now(), "failed"},
		{"invalid PEM rejected", server.URL + "/badpem", "not-a-cert", time.Now(), "failed"},
		{"different leaf cert rejected", server.URL + "/otherpin", otherPin, time.Now(), "failed"},
		{"expired cert rejected", server.URL + "/expired", pin, cert.NotAfter.Add(time.Hour), "failed"},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, "out.bin")
			if err := os.WriteFile(dest, []byte("prior"), 0o600); err != nil {
				t.Fatal(err)
			}
			updates := make(chan driver.DownloadProgress, 32)
			now := tc.now
			mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(func() time.Time { return now }), func(p driver.DownloadProgress) {
				updates <- p
			})
			if err != nil {
				t.Fatal(err)
			}
			defer mgr.Close()

			id := fmt.Sprintf("tls%d", i)
			mgr.Command(driver.DownloadCommand{Op: "start", ID: id, URL: tc.url, Path: dest, CertificatePEM: tc.pin})
			final := waitProgress(t, updates, id, func(p driver.DownloadProgress) bool {
				return p.State == "completed" || p.State == "failed"
			})
			if final.State != tc.wantState {
				t.Fatalf("state = %q (err=%q), want %q", final.State, final.Error, tc.wantState)
			}
			actual, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantState == "completed" {
				if !bytes.Equal(actual, payload) {
					t.Fatalf("completed payload mismatch")
				}
			} else if string(actual) != "prior" {
				t.Fatalf("failed TLS download modified destination: %q", actual)
			}
		})
	}
}

func TestDownloadConcurrentAndDuplicateDestination(t *testing.T) {
	const count = 6
	payloads := make([][]byte, count)
	for i := range count {
		payloads[i] = bytes.Repeat([]byte{byte('a' + i)}, (16+i*4)<<10)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idx, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/file/"))
		if err != nil || idx < 0 || idx >= count {
			http.NotFound(w, r)
			return
		}
		time.Sleep(15 * time.Millisecond)
		w.Header().Set("Content-Length", strconv.Itoa(len(payloads[idx])))
		_, _ = w.Write(payloads[idx])
	}))
	defer server.Close()

	root := t.TempDir()
	updates := make(chan driver.DownloadProgress, 512)
	mgr, err := NewManager(filepath.Join(root, "journal"), testTransport(nil), func(p driver.DownloadProgress) { updates <- p })
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	mgr.maxParallel = 2

	for i := range count {
		mgr.Command(driver.DownloadCommand{
			Op:   "start",
			ID:   fmt.Sprintf("conc%d", i),
			URL:  fmt.Sprintf("%s/file/%d", server.URL, i),
			Path: filepath.Join(root, fmt.Sprintf("f%d.bin", i)),
		})
	}
	mgr.Command(driver.DownloadCommand{
		Op:   "start",
		ID:   "dup0",
		URL:  server.URL + "/file/0",
		Path: filepath.Join(root, "f0.bin"),
	})

	done := map[string]driver.DownloadProgress{}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for len(done) < count+1 {
		select {
		case p := <-updates:
			if isTerminal(p.State) {
				done[p.ID] = p
			}
		case <-timer.C:
			t.Fatalf("timed out; finished %d/%d (%+v)", len(done), count+1, done)
		}
	}

	if done["dup0"].State != "failed" {
		t.Fatalf("duplicate destination state = %q, want failed", done["dup0"].State)
	}
	for i := range count {
		id := fmt.Sprintf("conc%d", i)
		if done[id].State != "completed" {
			t.Fatalf("%s state = %q (err=%q)", id, done[id].State, done[id].Error)
		}
		got, err := os.ReadFile(filepath.Join(root, fmt.Sprintf("f%d.bin", i)))
		if err != nil || !bytes.Equal(got, payloads[i]) {
			t.Fatalf("%s file mismatch", id)
		}
	}
}

func TestConfigureConnectsDriver(t *testing.T) {
	defer ResetForTest()
	payload := []byte("driver-connected-download")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	dataDir := t.TempDir()
	Configure(testTransport(nil), dataDir)
	dest := filepath.Join(dataDir, "hello.txt")

	updates := make(chan driver.DownloadProgress, 32)
	stop := driver.HearDownloads(func(p driver.DownloadProgress) { updates <- p })
	defer stop()

	if err := driver.SendDownload(driver.DownloadCommand{
		Op:   "start",
		ID:   "cfg01",
		URL:  server.URL,
		Path: dest,
	}); err != nil {
		t.Fatalf("SendDownload: %v", err)
	}
	waitProgress(t, updates, "cfg01", func(p driver.DownloadProgress) bool {
		if p.State == "failed" {
			t.Fatalf("failed: %+v", p)
		}
		return p.State == "completed"
	})
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q (%v)", got, payload, err)
	}
}
