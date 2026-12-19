package updatedownload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/updatepatch"
)

type serveFunc = func(context.Context, imageload.Header, string, imageload.Progress) (*imageload.Response, error)

// inTurn answers each request with the next of answers, and the last one after them.
func inTurn(answers ...serveFunc) serveFunc {
	var n int
	return func(ctx context.Context, h imageload.Header, dst string, p imageload.Progress) (*imageload.Response, error) {
		a := answers[min(n, len(answers)-1)]
		n++
		return a(ctx, h, dst, p)
	}
}

func status(code int) serveFunc {
	return func(context.Context, imageload.Header, string, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: code}, nil
	}
}

func TestDownloadRetriesTransientFailuresResuming(t *testing.T) {
	saveHTTPGlobals(t)
	body := bytes.Repeat([]byte("retried package "), 512)
	half := len(body) / 2
	u := updateFixture(t, pkgURL, body)
	// The only source is unavailable, then drops the connection halfway, then serves the rest.
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: inTurn(status(503), broken(body, half, nil), ranged(body))}}
	s.install(t)
	path, err := Download(context.Background(), u, privateStagingDir(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if got, _ := os.ReadFile(path); !bytes.Equal(got, body) {
		t.Fatal("the staged package is not the package")
	}
	want := []sourceRequest{{pkgURL, "", ""}, {pkgURL, "", ""}, {pkgURL, fmt.Sprintf("bytes=%d-", half), ""}}
	if !slices.Equal(s.asked, want) {
		t.Errorf("asked %+v, want %+v", s.asked, want)
	}
}

func TestDownloadGivesUpOnPermanentFailuresAndAfterRetries(t *testing.T) {
	saveHTTPGlobals(t)
	body := bytes.Repeat([]byte("package "), 512)
	u := updateFixture(t, pkgURL, body)
	for _, tc := range []struct {
		name  string
		serve serveFunc
		asked int
	}{
		// A permanent answer ends the download at once.
		{"gone", status(410), 1},
		{"forbidden", status(403), 1},
		// A transient one is retried Retries times.
		{"unavailable", status(503), Retries + 1},
		{"too many requests", status(429), Retries + 1},
		// A source sending its first bytes again and again, ignoring Range, adds nothing to the partial download after the first round.
		{"no progress", broken(body, 100, nil), Retries + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &sourceServer{serve: map[string]serveFunc{pkgURL: tc.serve}}
			s.install(t)
			if _, err := Download(context.Background(), u, privateStagingDir(t), nil); err == nil {
				t.Fatal("downloaded")
			}
			if len(s.asked) != tc.asked {
				t.Errorf("asked %d times, want %d", len(s.asked), tc.asked)
			}
		})
	}
}

// A source that drops the connection again and again, but further each time, is retried for as long as it gets further.
func TestDownloadRetriesForAsLongAsItGetsFurther(t *testing.T) {
	saveHTTPGlobals(t)
	body := bytes.Repeat([]byte("package "), 1024)
	const chunk = 512
	u := updateFixture(t, pkgURL, body)
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: func(ctx context.Context, h imageload.Header, dst string, p imageload.Progress) (*imageload.Response, error) {
		var start int
		_, _ = fmt.Sscanf(h.Get("Range"), "bytes=%d-", &start)
		end := min(start+chunk, len(body))
		resp := &imageload.Response{Status: 200, Header: imageload.Header{}}
		if start > 0 {
			resp.Status = 206
			resp.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(body)-1, len(body)))
		}
		if err := os.WriteFile(dst, body[start:end], 0o600); err != nil {
			return nil, err
		}
		if end < len(body) {
			return resp, errors.New("connection reset")
		}
		return resp, nil
	}}}
	s.install(t)
	path, err := Download(context.Background(), u, privateStagingDir(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if got, _ := os.ReadFile(path); !bytes.Equal(got, body) {
		t.Fatal("the staged package is not the package")
	}
	if want := len(body) / chunk; len(s.asked) != want || want <= Retries+1 {
		t.Errorf("asked %d times, want %d", len(s.asked), want)
	}
}

func TestDownloadStopsRetryingWhenCancelled(t *testing.T) {
	saveHTTPGlobals(t)
	RetryWait = time.Hour
	was := Quiet
	Quiet = 2 * time.Hour
	t.Cleanup(func() { Quiet = was })
	u := updateFixture(t, pkgURL, []byte("package"))
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: status(503)}}
	s.install(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Download(ctx, u, privateStagingDir(t), nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Download: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

// The last source, which nothing follows, reconnects once it stalls, resuming what it sent.
func TestDownloadReconnectsAStalledLastSource(t *testing.T) {
	saveHTTPGlobals(t)
	was := SourceStall
	SourceStall = 50 * time.Millisecond
	t.Cleanup(func() { SourceStall = was })
	body := bytes.Repeat([]byte("stalled package "), 512)
	half := len(body) / 2
	u := updateFixture(t, pkgURL, body)
	var ended error
	stall := func(ctx context.Context, _ imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
		progress(int64(half), int64(len(body)))
		if err := os.WriteFile(dst, body[:half], 0o600); err != nil {
			return nil, err
		}
		<-ctx.Done()
		ended = context.Cause(ctx)
		return &imageload.Response{Status: 200}, ctx.Err()
	}
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: inTurn(stall, ranged(body))}}
	s.install(t)
	path, err := Download(context.Background(), u, privateStagingDir(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if !errors.Is(ended, errStalled) {
		t.Errorf("the stalled answer ended with %v", ended)
	}
	want := []sourceRequest{{pkgURL, "", ""}, {pkgURL, fmt.Sprintf("bytes=%d-", half), ""}}
	if !slices.Equal(s.asked, want) {
		t.Errorf("asked %+v, want %+v", s.asked, want)
	}
}

// Retrying stops once Quiet passes without a byte, however many retries are left, so core's stall timeout does not end a download that would fall back to the whole package.
func TestDownloadStopsRetryingOnceQuiet(t *testing.T) {
	saveHTTPGlobals(t)
	was := Quiet
	Quiet = 50 * time.Millisecond
	t.Cleanup(func() { Quiet = was })
	RetryWait = 30 * time.Millisecond
	u := updateFixture(t, pkgURL, []byte("package"))
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: status(503)}}
	s.install(t)
	if _, err := Download(context.Background(), u, privateStagingDir(t), nil); err == nil {
		t.Fatal("downloaded")
	}
	// The second round ends 30ms in, and the 60ms wait before a third would pass Quiet.
	if len(s.asked) != 2 {
		t.Errorf("asked %d times, want 2", len(s.asked))
	}
}

// The last source, once it has answered a Range request with the whole package, which a reconnection would start again, may send a byte at a time.
func TestDownloadFinishesFromASlowLastSourceWithoutRange(t *testing.T) {
	saveHTTPGlobals(t)
	was := SourceStall
	SourceStall = 50 * time.Millisecond
	t.Cleanup(func() { SourceStall = was })
	body := bytes.Repeat([]byte("slow package "), 64)
	u := updateFixture(t, pkgURL, body)
	stall := func(ctx context.Context, _ imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
		progress(100, int64(len(body)))
		if err := os.WriteFile(dst, body[:100], 0o600); err != nil {
			return nil, err
		}
		<-ctx.Done()
		return &imageload.Response{Status: 200}, ctx.Err()
	}
	trickle := func(ctx context.Context, _ imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
		for i := range 10 {
			select {
			case <-ctx.Done():
				return &imageload.Response{Status: 200}, ctx.Err()
			case <-time.After(20 * time.Millisecond):
			}
			progress(int64(i+1), int64(len(body)))
		}
		return &imageload.Response{Status: 200}, os.WriteFile(dst, body, 0o600)
	}
	// The first answer stalls, the second ignores Range and stalls, and the third ignores it and sends a byte every 20ms, longer than SourceStall in all.
	s := &sourceServer{serve: map[string]serveFunc{pkgURL: inTurn(stall, stall, trickle)}}
	s.install(t)
	path, err := Download(context.Background(), u, privateStagingDir(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if got, _ := os.ReadFile(path); !bytes.Equal(got, body) {
		t.Fatal("the staged package is not the package")
	}
	if len(s.asked) != 3 {
		t.Errorf("asked %d times, want 3", len(s.asked))
	}
}

const patchURL = "https://example.com/releases/hello-1.0-to-2.0-linux-x64.AppImage.patch"

// patchFixture is an installed copy at base, the previous version's package, and the next version's, with a patch between them.
func patchFixture(t *testing.T) (base string, old, next, patch []byte) {
	t.Helper()
	r := rand.New(rand.NewPCG(7, 8))
	old = make([]byte, 256<<10)
	for i := range old {
		old[i] = byte(r.Uint32())
	}
	next = append(append(slices.Clone(old[:100<<10]), []byte("what the next version adds")...), old[100<<10:]...)
	next[200<<10]++
	var p bytes.Buffer
	if err := updatepatch.Make(old, next, &p); err != nil {
		t.Fatal(err)
	}
	base = filepath.Join(t.TempDir(), "hello.AppImage")
	if err := os.WriteFile(base, old, 0o700); err != nil {
		t.Fatal(err)
	}
	return base, old, next, p.Bytes()
}

func withPatch(u driver.Update, patch, base []byte) driver.Update {
	sum, baseSum := sha256.Sum256(patch), sha256.Sum256(base)
	u.Patches = []driver.UpdatePatch{
		// A patch from another version's package, which the copy is not, comes first.
		{URL: "https://example.com/releases/other.patch", Size: 10, SHA256: strings.Repeat("ab", 32), BaseSize: int64(len(base)), BaseSHA256: strings.Repeat("cd", 32)},
		{URL: patchURL, Size: int64(len(patch)), SHA256: fmt.Sprintf("%x", sum), BaseSize: int64(len(base)), BaseSHA256: fmt.Sprintf("%x", baseSum)},
	}
	return u
}

func TestDownloadAppliesThePatchFromTheInstalledCopy(t *testing.T) {
	saveHTTPGlobals(t)
	base, old, next, patch := patchFixture(t)
	PatchBase = func(driver.Update) string { return base }
	u := withPatch(updateFixture(t, pkgURL, next), patch, old)
	s := &sourceServer{serve: map[string]serveFunc{patchURL: whole(patch, nil)}}
	s.install(t)
	var totals []int64
	dir := privateStagingDir(t)
	path, err := Download(context.Background(), u, dir, func(p driver.UpdateDownloadProgress) { totals = append(totals, p.Total) })
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if got, _ := os.ReadFile(path); !bytes.Equal(got, next) {
		t.Fatal("the staged package is not the next version's")
	}
	if v, ok := LookupVerified(path); !ok || v.Size != int64(len(next)) {
		t.Errorf("verified %+v, %v", v, ok)
	}
	if !slices.Equal(s.urls(), []string{patchURL}) {
		t.Errorf("asked %q, want the patch alone", s.urls())
	}
	if len(totals) == 0 || totals[0] != int64(len(patch)) {
		t.Errorf("progress totals %v, want the patch's %d bytes", totals, len(patch))
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("left %v beside the package", entries)
	}
	if len(patch) > len(next)/10 {
		t.Errorf("a patch of %d bytes for a %d-byte package", len(patch), len(next))
	}
}

func TestDownloadFallsBackToTheWholePackage(t *testing.T) {
	base, old, next, patch := patchFixture(t)
	for _, tc := range []struct {
		name string
		// copy is what the installed copy holds, serve what the patch's URL answers.
		copy  []byte
		serve serveFunc
		asked []string
	}{
		// A copy no patch is from asks for none.
		{"another copy", append(slices.Clone(old[:len(old)-1]), 0), whole(patch, nil), []string{pkgURL}},
		{"no patch served", old, status(404), []string{patchURL, pkgURL}},
		{"bytes that are not the patch", old, whole(bytes.Repeat([]byte{1}, len(patch)), nil), []string{patchURL, pkgURL}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saveHTTPGlobals(t)
			if err := os.WriteFile(base, tc.copy, 0o700); err != nil {
				t.Fatal(err)
			}
			PatchBase = func(driver.Update) string { return base }
			u := withPatch(updateFixture(t, pkgURL, next), patch, old)
			s := &sourceServer{serve: map[string]serveFunc{patchURL: tc.serve, pkgURL: whole(next, nil)}}
			s.install(t)
			path, err := Download(context.Background(), u, privateStagingDir(t), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer ForgetVerified(path)
			if got, _ := os.ReadFile(path); !bytes.Equal(got, next) {
				t.Fatal("the staged package is not the next version's")
			}
			if !slices.Equal(s.urls(), tc.asked) {
				t.Errorf("asked %q, want %q", s.urls(), tc.asked)
			}
		})
	}

	// A patch that makes something else than the package, as one listed for another package would, is refused by the package's digest.
	t.Run("makes another package", func(t *testing.T) {
		saveHTTPGlobals(t)
		if err := os.WriteFile(base, old, 0o700); err != nil {
			t.Fatal(err)
		}
		PatchBase = func(driver.Update) string { return base }
		var wrong bytes.Buffer
		if err := updatepatch.Make(old, append(slices.Clone(next[:len(next)-1]), 0), &wrong); err != nil {
			t.Fatal(err)
		}
		u := withPatch(updateFixture(t, pkgURL, next), wrong.Bytes(), old)
		s := &sourceServer{serve: map[string]serveFunc{patchURL: whole(wrong.Bytes(), nil), pkgURL: whole(next, nil)}}
		s.install(t)
		path, err := Download(context.Background(), u, privateStagingDir(t), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer ForgetVerified(path)
		if got, _ := os.ReadFile(path); !bytes.Equal(got, next) || !slices.Equal(s.urls(), []string{patchURL, pkgURL}) {
			t.Errorf("asked %q", s.urls())
		}
	})
}

// A whole package an earlier download began is resumed rather than patched, and a patch an earlier download began is resumed.
func TestDownloadResumesAPatch(t *testing.T) {
	saveHTTPGlobals(t)
	Retries = 0
	base, old, next, patch := patchFixture(t)
	PatchBase = func(driver.Update) string { return base }
	u := withPatch(updateFixture(t, pkgURL, next), patch, old)
	half := len(patch) / 2
	s := &sourceServer{serve: map[string]serveFunc{patchURL: broken(patch, half, nil), pkgURL: status(503)}}
	s.install(t)
	dir := privateStagingDir(t)
	if _, err := Download(context.Background(), u, dir, nil); err == nil {
		t.Fatal("downloaded")
	}
	s.asked = nil
	s.serve[patchURL] = ranged(patch)
	path, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if got, _ := os.ReadFile(path); !bytes.Equal(got, next) {
		t.Fatal("the staged package is not the next version's")
	}
	if want := []sourceRequest{{patchURL, fmt.Sprintf("bytes=%d-", half), ""}}; !slices.Equal(s.asked, want) {
		t.Errorf("asked %+v, want %+v", s.asked, want)
	}
}
