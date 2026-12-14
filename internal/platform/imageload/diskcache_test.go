package imageload

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// server answers with body and the headers set returns, counting requests
// and the validators they carry.
type server struct {
	*httptest.Server
	hits, revalidations atomic.Int32
	status              atomic.Int32
	headers             atomic.Value // func(http.Header)
}

func newServer(t *testing.T, body string) *server {
	s := &server{}
	s.status.Store(http.StatusOK)
	s.headers.Store(func(http.Header) {})
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.hits.Add(1)
		s.headers.Load().(func(http.Header))(w.Header())
		if r.Header.Get("If-None-Match") != "" && r.Header.Get("If-None-Match") == w.Header().Get("Etag") {
			s.revalidations.Add(1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.WriteHeader(int(s.status.Load()))
		w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func TestDiskCacheFreshness(t *testing.T) {
	s := newServer(t, "png bytes")
	s.headers.Store(func(h http.Header) { h.Set("Cache-Control", "max-age=60"); h.Set("Etag", `"v1"`) })
	c := newDiskCache(t.TempDir(), 1<<20)
	now := time.Now()
	c.now = func() time.Time { return now }
	ctx := context.Background()
	for range 2 {
		b, err := c.fetch(ctx, s.URL+"/a.png", nil)
		if err != nil || string(b) != "png bytes" {
			t.Fatalf("fetch = %q, %v", b, err)
		}
	}
	if s.hits.Load() != 1 {
		t.Fatalf("a fresh copy was fetched %d times", s.hits.Load())
	}
	// Stale, it revalidates with its ETag, and a 304 refreshes it.
	now = now.Add(2 * time.Minute)
	if b, err := c.fetch(ctx, s.URL+"/a.png", nil); err != nil || string(b) != "png bytes" || s.revalidations.Load() != 1 {
		t.Fatalf("revalidated %q, %v, %d", b, err, s.revalidations.Load())
	}
	c.fetch(ctx, s.URL+"/a.png", nil)
	if s.hits.Load() != 2 {
		t.Fatalf("the refreshed copy was not served: %d requests", s.hits.Load())
	}
	// Offline, a stale copy still shows.
	now = now.Add(time.Hour)
	s.Close()
	if b, err := c.fetch(ctx, s.URL+"/a.png", nil); err != nil || string(b) != "png bytes" {
		t.Fatalf("offline = %q, %v", b, err)
	}
	// Another handle on the same directory, as a new launch, reads it.
	again := newDiskCache(c.dir, 1<<20)
	again.now = c.now
	if e := again.read(s.URL + "/a.png"); e == nil || string(e.body) != "png bytes" {
		t.Fatalf("a new launch reads %+v", e)
	}
}

func TestDiskCacheRevalidationForbidsStorage(t *testing.T) {
	for _, policy := range []struct {
		name    string
		headers map[string]string
	}{
		{"Cache-Control", map[string]string{"Cache-Control": "no-store, max-age=60"}},
		{"Cache-Control upper", map[string]string{"Cache-Control": "NO-STORE, max-age=60"}},
		{"Vary", map[string]string{"Cache-Control": "max-age=60", "Vary": "*"}},
		{"Vary list", map[string]string{"Cache-Control": "max-age=60", "Vary": "Accept-Encoding, *"}},
	} {
		t.Run(policy.name, func(t *testing.T) {
			s := newServer(t, "image")
			c := newDiskCache(t.TempDir(), 1<<20)
			fetch := func() {
				t.Helper()
				if b, err := c.fetch(context.Background(), s.URL, nil); err != nil || string(b) != "image" {
					t.Fatalf("fetch = %q, %v", b, err)
				}
			}
			s.headers.Store(func(h http.Header) {
				h.Set("Etag", `"v1"`)
				h.Set("Cache-Control", "max-age=0")
			})
			fetch()

			// The 304 validates the bytes for this load only. The next
			// request must reach the server without the old ETag.
			s.headers.Store(func(h http.Header) {
				h.Set("Etag", `"v1"`)
				for k, v := range policy.headers {
					h.Set(k, v)
				}
			})
			for _, want := range []int32{2, 3} {
				fetch()
				if hits, validations := s.hits.Load(), s.revalidations.Load(); hits != want || validations != 1 {
					t.Fatalf("load %d: %d requests, %d revalidations", want, hits, validations)
				}
				if _, err := os.Stat(c.path(s.URL)); !os.IsNotExist(err) {
					t.Fatalf("load %d: expected no disk entry, stat: %v", want, err)
				}
			}
		})
	}
}

func TestDiskCacheRevalidationClearsStaleAge(t *testing.T) {
	s := newServer(t, "image")
	c := newDiskCache(t.TempDir(), 1<<20)
	c.scanned = true // no background trim reading the test clock
	now := time.Now()
	c.now = func() time.Time { return now }
	ctx := context.Background()

	s.headers.Store(func(h http.Header) {
		h.Set("Etag", `"v1"`)
		h.Set("Cache-Control", "max-age=600")
		h.Set("Age", "540")
	})
	if b, err := c.fetch(ctx, s.URL, nil); err != nil || string(b) != "image" {
		t.Fatalf("initial fetch = %q, %v", b, err)
	}

	// After the remaining 60s elapse, a 304 without Age resets the entry's age.
	now = now.Add(2 * time.Minute)
	s.headers.Store(func(h http.Header) {
		h.Set("Etag", `"v1"`)
		h.Set("Cache-Control", "max-age=60")
	})
	if b, err := c.fetch(ctx, s.URL, nil); err != nil || string(b) != "image" || s.revalidations.Load() != 1 {
		t.Fatalf("revalidated = %q, %v, %d", b, err, s.revalidations.Load())
	}

	now = now.Add(30 * time.Second)
	if b, err := c.fetch(ctx, s.URL, nil); err != nil || string(b) != "image" {
		t.Fatalf("cached fetch = %q, %v", b, err)
	}
	if s.hits.Load() != 2 {
		t.Fatalf("refreshed copy with cleared Age was not served fresh: %d requests", s.hits.Load())
	}
}

func TestDiskCachePolicy(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name    string
		headers map[string]string
		stored  bool
		fresh   time.Duration // fresh for this long after storing
	}{
		{"no-store", map[string]string{"Cache-Control": "no-store, max-age=60"}, false, 0},
		{"vary star", map[string]string{"Vary": "*", "Cache-Control": "max-age=60"}, false, 0},
		{"no-cache", map[string]string{"Cache-Control": "no-cache"}, true, 0},
		{"expires", map[string]string{"Date": date.Format(http.TimeFormat),
			"Expires": date.Add(time.Hour).Format(http.TimeFormat)}, true, time.Hour},
		{"heuristic", map[string]string{"Date": date.Format(http.TimeFormat),
			"Last-Modified": date.Add(-10 * time.Hour).Format(http.TimeFormat)}, true, time.Hour},
		{"heuristic cap", map[string]string{"Date": date.Format(http.TimeFormat),
			"Last-Modified": date.Add(-1000 * 24 * time.Hour).Format(http.TimeFormat)}, true, maxHeuristic},
		{"age", map[string]string{"Cache-Control": "max-age=600", "Age": "540"}, true, time.Minute},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newServer(t, "x")
			s.headers.Store(func(h http.Header) {
				for k, v := range c.headers {
					h.Set(k, v)
				}
			})
			dc := newDiskCache(t.TempDir(), 1<<20)
			dc.now = func() time.Time { return date }
			if _, err := dc.fetch(ctx, s.URL, nil); err != nil {
				t.Fatal(err)
			}
			e := dc.read(s.URL)
			if (e != nil) != c.stored {
				t.Fatalf("stored = %v", e != nil)
			}
			if e == nil {
				return
			}
			if got := e.fresh(date.Add(c.fresh - time.Second)); got != (c.fresh > 0) {
				t.Fatalf("fresh before %v = %v", c.fresh, got)
			}
			if e.fresh(date.Add(c.fresh + time.Second)) {
				t.Fatalf("fresh after %v", c.fresh)
			}
		})
	}
}

func TestDiskCacheFailures(t *testing.T) {
	ctx := context.Background()
	s := newServer(t, "x")
	s.headers.Store(func(h http.Header) { h.Set("Cache-Control", "max-age=0") })
	dc := newDiskCache(t.TempDir(), 1<<20)
	if _, err := dc.fetch(ctx, s.URL, nil); err != nil {
		t.Fatal(err)
	}
	// A 5xx serves the stale copy; a 4xx drops it.
	s.status.Store(http.StatusServiceUnavailable)
	if b, err := dc.fetch(ctx, s.URL, nil); err != nil || string(b) != "x" {
		t.Fatalf("5xx = %q, %v", b, err)
	}
	s.status.Store(http.StatusNotFound)
	if _, err := dc.fetch(ctx, s.URL, nil); err == nil || dc.read(s.URL) != nil {
		t.Fatalf("4xx = %v, kept %v", err, dc.read(s.URL) != nil)
	}
	// must-revalidate copies are never served stale.
	s.status.Store(http.StatusOK)
	s.headers.Store(func(h http.Header) { h.Set("Cache-Control", "max-age=0, must-revalidate") })
	dc.fetch(ctx, s.URL, nil)
	s.status.Store(http.StatusBadGateway)
	if _, err := dc.fetch(ctx, s.URL, nil); err == nil {
		t.Fatal("a must-revalidate copy was served stale")
	}
	// A broken entry is a miss, and deleted.
	path := dc.path(s.URL)
	os.WriteFile(path, []byte("NSGOIMG1garbage"), 0o644)
	if dc.read(s.URL) != nil {
		t.Fatal("a broken entry was read")
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("a broken entry was kept")
	}
}

func TestDiskCacheTrims(t *testing.T) {
	dir := t.TempDir()
	dc := newDiskCache(dir, 1<<20)
	dc.scanned = true // no trims while writing
	now := time.Now()
	dc.now = func() time.Time { return now }
	old := filepath.Join(dir, "tmp-left")
	os.WriteFile(old, []byte("x"), 0o644)
	os.Chtimes(old, now.Add(-2*time.Hour), now.Add(-2*time.Hour))
	for i := range 10 {
		e := &cached{url: "https://example.com/" + string(rune('a'+i)), stored: now, header: Header{},
			body: []byte(strings.Repeat("x", 450))}
		dc.write(e)
		os.Chtimes(dc.path(e.url), now.Add(time.Duration(i)*time.Second), now.Add(time.Duration(i)*time.Second))
	}
	dc.limit = 4000
	dc.trim()
	if dc.size > 4000*3/4 {
		t.Fatalf("size %d after trimming", dc.size)
	}
	if dc.read("https://example.com/a") != nil || dc.read("https://example.com/j") == nil {
		t.Fatal("trimming kept the oldest or dropped the newest")
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("an old temporary file was kept")
	}
	// Images larger than an eighth of the cache are not kept.
	big := &cached{url: "https://example.com/big", header: Header{}, body: make([]byte, 600)}
	if big.storable(4000) {
		t.Fatal("an image over an eighth of the cache is kept")
	}
}

// TestDiskCacheAgeOverflow: an Age (or max-age) beyond what a
// nanosecond Duration holds saturates instead of wrapping the
// duration negative, which made entries fresh for centuries;
// ordinary ages still expire on time.
func TestDiskCacheAgeOverflow(t *testing.T) {
	stored := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := &cached{
		url:    "https://example.com/a.png",
		stored: stored,
		header: Header{
			"Cache-Control": {"max-age=60"},
			"Age":           {"10000000000"},
		},
	}
	if e.fresh(stored) || e.fresh(stored.Add(time.Hour)) {
		t.Fatal("entry with Age=10000000000 and max-age=60 is fresh")
	}
	e.header.Set("Age", "120")
	if e.fresh(stored) {
		t.Fatal("sane Age=120 with max-age=60 should be stale at stored time")
	}
	e.header.Set("Age", "30")
	if !e.fresh(stored) || e.fresh(stored.Add(31*time.Second)) {
		t.Fatal("Age=30 with max-age=60 should be fresh at stored, stale 31s later")
	}
	e.header.Set("Cache-Control", "max-age=10000000000")
	e.header.Set("Age", "0")
	if got := e.lifetime(); got <= 0 {
		t.Fatalf("lifetime(max-age=10000000000) = %v, want saturated positive", got)
	}
	// Age exactly at the saturation cap plus real elapsed time must
	// not wrap the addition back to a fresh-looking negative age.
	e.header.Set("Age", "9223372036")
	if e.fresh(stored.Add(2 * time.Second)) {
		t.Fatal("Age at the duration cap plus elapsed time wrapped fresh")
	}

	// Values beyond int64/uint64 (including huge digit strings) must
	// saturate per RFC 9111 §1.2.2 rather than failing to parse and
	// being ignored as Age=0 or max-age=0.
	huge := []string{
		"9223372037",           // maxDurationSeconds + 1
		"9223372036854775808",  // math.MaxInt64 + 1
		"18446744073709551616", // math.MaxUint64 + 1
		strings.Repeat("9", 500),
	}
	for _, v := range huge {
		e.header.Set("Cache-Control", "max-age=60")
		e.header.Set("Age", v)
		if e.fresh(stored) {
			t.Fatalf("entry with overflowing Age=%q and max-age=60 is fresh", v)
		}
		e.header.Set("Cache-Control", "max-age="+v)
		e.header.Set("Age", "0")
		if got := e.lifetime(); got != maxDuration {
			t.Fatalf("lifetime(max-age=%q) = %v, want %v", v, got, maxDuration)
		}
		// Saturated Age with saturated max-age must still be stale,
		// including under backward clock skew.
		e.header.Set("Age", v)
		if e.fresh(stored) || e.fresh(stored.Add(-10*time.Second)) {
			t.Fatalf("entry with saturated Age=%q and saturated max-age is fresh", v)
		}
	}

	// Exact boundary and leading zeros.
	if got, ok := parseDeltaSeconds("9223372036"); !ok || got != 9223372036*time.Second {
		t.Fatalf("parseDeltaSeconds(9223372036) = %v, %v", got, ok)
	}
	if got, ok := parseDeltaSeconds("00000000000000000000000060"); !ok || got != 60*time.Second {
		t.Fatalf("parseDeltaSeconds(leading zeros) = %v, %v", got, ok)
	}

	// Non-1*DIGIT values are rejected per RFC 9111 delta-seconds.
	for _, bad := range []string{"", "+60", "-60", "60s", " 60", "60 ", "99999999999999999999abc"} {
		if _, ok := parseDeltaSeconds(bad); ok {
			t.Fatalf("parseDeltaSeconds(%q) accepted invalid delta-seconds", bad)
		}
	}
	for _, bad := range []string{"", "+60", "-60", "60s", " 60", `"60 "`, "99999999999999999999abc"} {
		e.header.Set("Cache-Control", "max-age="+bad)
		if got := e.lifetime(); got != 0 {
			t.Fatalf("lifetime(max-age=%q) = %v, want 0", bad, got)
		}
	}

	// Backward clock skew must not make an already-stale entry fresh,
	// and invalid Age values are ignored per RFC 9111 §5.1.
	e.header.Set("Cache-Control", "max-age=60")
	e.header.Set("Age", "60")
	if e.fresh(stored.Add(-5 * time.Second)) {
		t.Fatal("Age=60 with max-age=60 became fresh under backward clock skew")
	}
	e.header.Set("Age", "+120")
	if !e.fresh(stored) {
		t.Fatal("invalid Age=+120 should be ignored per RFC 9111")
	}
	e.header.Set("Age", "120, 10")
	if e.fresh(stored) {
		t.Fatal("list-based Age=120, 10 should use first member 120")
	}
}

func TestDiskCacheHeaderIsolationRevalidationAndSensitiveBypass(t *testing.T) {
	ctx := context.Background()
	var ver atomic.Int32
	ver.Store(1)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		tenant := r.Header.Get("X-Tenant")
		etag := fmt.Sprintf(`"%s-v%d"`, tenant, ver.Load())
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "max-age=0")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Write([]byte(tenant + ":" + r.Header.Get("Authorization")))
	}))
	defer srv.Close()

	dir := t.TempDir()
	dc := newDiskCache(dir, 1<<20)

	// Populate isolated non-sensitive entries and revalidate with 304 while preserving headers.
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"X-Tenant": "one"}, nil); err != nil || string(b) != "one:" {
		t.Fatalf("first fetch = %q, %v", b, err)
	}
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"X-Tenant": "two"}, nil); err != nil || string(b) != "two:" {
		t.Fatalf("second fetch = %q, %v", b, err)
	}
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"X-Tenant": "one"}, nil); err != nil || string(b) != "one:" {
		t.Fatalf("304 revalidation = %q, %v", b, err)
	}

	// Sensitive header fetches bypass disk read and write cleanly.
	hitsBefore := hits.Load()
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"Authorization": "Bearer s1"}, nil); err != nil || string(b) != ":Bearer s1" {
		t.Fatalf("sensitive fetch 1 = %q, %v", b, err)
	}
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"Authorization": "Bearer s1"}, nil); err != nil || string(b) != ":Bearer s1" {
		t.Fatalf("sensitive fetch 2 = %q, %v", b, err)
	}
	if hits.Load()-hitsBefore != 2 {
		t.Fatalf("sensitive fetches hit disk cache (hits=%d, want 2)", hits.Load()-hitsBefore)
	}

	// Explicit Cache-Control request header bypasses disk cache cleanly.
	hitsBefore = hits.Load()
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"X-Tenant": "one", "Cache-Control": "no-cache"}, nil); err != nil || string(b) != "one:" {
		t.Fatalf("Cache-Control fetch 1 = %q, %v", b, err)
	}
	if b, err := dc.fetchWithHeaders(ctx, srv.URL+"/r.png", map[string]string{"X-Tenant": "one", "Cache-Control": "no-cache"}, nil); err != nil || string(b) != "one:" {
		t.Fatalf("Cache-Control fetch 2 = %q, %v", b, err)
	}
	if hits.Load()-hitsBefore != 2 {
		t.Fatalf("Cache-Control fetches hit disk cache (hits=%d, want 2)", hits.Load()-hitsBefore)
	}
}
