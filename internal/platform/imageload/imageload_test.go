package imageload

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestConcurrentLoadsShareOneFetch(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-release
		w.Write([]byte("png-bytes"))
	}))
	defer srv.Close()
	src := core.Src(srv.URL + "/a.png")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if data, err := Load(context.Background(), src, nil); err != nil || string(data) != "png-bytes" {
				t.Errorf("Load = %q, %v", data, err)
			}
		})
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatalf("fetched %d times, want once", hits.Load())
	}
	if _, err := Load(context.Background(), src, nil); err != nil || hits.Load() != 1 {
		t.Fatalf("a cached load fetched again (%d) or failed: %v", hits.Load(), err)
	}
}

func TestDataURIAndCancel(t *testing.T) {
	data, err := Load(context.Background(), core.Src("data:image/png;base64,aGk="), nil)
	if err != nil || string(data) != "hi" {
		t.Fatalf("data URI = %q, %v", data, err)
	}
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(block)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := Load(ctx, core.Src(srv.URL+"/slow.png"), nil); err == nil {
		t.Fatal("a cancelled load succeeded")
	}
}

// A load right after the only waiter of a fetch cancelled it, as a canvas cache evicting and drawing a source again does, fetches anew instead of joining the cancelled fetch, and the cancelled fetch, returning later, leaves the new one in flight.
func TestLoadAfterCancelFetchesAnew(t *testing.T) {
	saved := HTTP
	defer func() { HTTP = saved }()
	var hits atomic.Int32
	first, second := make(chan struct{}), make(chan struct{})
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		switch hits.Add(1) {
		case 1:
			<-first
			return nil, ctx.Err()
		default:
			<-second
			return &Response{Status: 200, Body: []byte("png-bytes")}, nil
		}
	}
	src := core.Src("https://example.invalid/load-after-cancel.png")
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelled := make(chan error, 1)
	go func() {
		_, err := Load(ctx, src, nil)
		cancelled <- err
	}()
	waitFor("the first fetch did not start", func() bool { return hits.Load() == 1 })
	mu.Lock()
	old := inflight[src.URI]
	mu.Unlock()
	cancel()
	if err := <-cancelled; err != context.Canceled {
		t.Fatalf("cancelled Load = %v", err)
	}
	type result struct {
		data []byte
		err  error
	}
	results := make(chan result, 2)
	load := func() {
		data, err := Load(context.Background(), src, nil)
		results <- result{data, err}
	}
	go load()
	waitFor("a load after a cancel joined the cancelled fetch", func() bool { return hits.Load() == 2 })
	close(first)
	<-old.done
	mu.Lock()
	current := inflight[src.URI]
	mu.Unlock()
	if current == nil || current == old {
		t.Fatal("the cancelled fetch's end dropped the new fetch")
	}
	go load()
	time.Sleep(20 * time.Millisecond)
	close(second)
	for range 2 {
		if r := <-results; r.err != nil || string(r.data) != "png-bytes" {
			t.Fatalf("Load = %q, %v", r.data, r.err)
		}
	}
	if n := hits.Load(); n != 2 {
		t.Fatalf("fetched %d times, want 2", n)
	}
}

func TestInfoKeepsTheBytesForViews(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte("abc"))
	}))
	defer srv.Close()
	it := &driver.MountItem{Kind: driver.ItemImageInfo, Count: 7, Payload: &driver.ImageConfig{Source: core.Src(srv.URL + "/b.png")}}
	ev := Info(it, func(data []byte) (driver.Size, error) {
		return driver.Size{Width: driver.Points(len(data)), Height: 1}, nil
	})
	if ev.Kind != driver.EventImageInfo || ev.Count != 7 || ev.Size != (driver.Size{Width: 3, Height: 1}) || ev.Text != "" {
		t.Fatalf("Info = %+v", ev)
	}
	if data, err := Load(context.Background(), it.Image().Source, nil); err != nil || string(data) != "abc" || hits.Load() != 1 {
		t.Fatalf("a view's load after Info = %q, %v, after %d fetches", data, err, hits.Load())
	}
	if ev := Info(&driver.MountItem{Count: 8, Payload: &driver.ImageConfig{}}, nil); ev.Count != 8 || ev.Text == "" {
		t.Fatalf("Info of no source = %+v, want an error", ev)
	}
}

func isolatedCache(t *testing.T) {
	t.Helper()
	mu.Lock()
	saved := cache
	cache = newLRU(driver.DefaultImageCacheLimit)
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		cache = saved
		mu.Unlock()
	})
}

func TestCacheBudgetLRUKeepAndClamping(t *testing.T) {
	isolatedCache(t)
	savedHTTP := HTTP
	defer func() { HTTP = savedHTTP }()

	fetches := map[string]int{}
	var fetchMu sync.Mutex
	payloads := map[string][]byte{
		"https://example.invalid/a.png": make([]byte, 100),
		"https://example.invalid/b.png": make([]byte, 100),
		"https://example.invalid/c.png": make([]byte, 100),
		"https://example.invalid/big":   make([]byte, 300),
	}
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		fetchMu.Lock()
		fetches[url]++
		fetchMu.Unlock()
		return &Response{Status: 200, Body: payloads[url]}, nil
	}
	load := func(u string) {
		t.Helper()
		if _, err := Load(context.Background(), core.Src(u), nil); err != nil {
			t.Fatalf("Load(%s): %v", u, err)
		}
	}

	if got := CacheLimit(); got != driver.DefaultImageCacheLimit {
		t.Fatalf("default CacheLimit = %d, want %d", got, driver.DefaultImageCacheLimit)
	}

	// Budget 250 bytes: holds 2 x 100B images, evicts LRU on the 3rd.
	SetCacheLimit(250)
	load("https://example.invalid/a.png")
	load("https://example.invalid/b.png")
	// Touch a.png so b.png becomes LRU.
	load("https://example.invalid/a.png")
	if fetches["https://example.invalid/a.png"] != 1 {
		t.Fatalf("a.png fetched %d times, want 1", fetches["https://example.invalid/a.png"])
	}
	load("https://example.invalid/c.png")
	if got := UnkeptCacheSize(); got != 200 {
		t.Fatalf("UnkeptCacheSize = %d, want 200", got)
	}
	// a.png and c.png should be cached; b.png should have been evicted.
	load("https://example.invalid/a.png")
	load("https://example.invalid/c.png")
	if fetches["https://example.invalid/a.png"] != 1 || fetches["https://example.invalid/c.png"] != 1 {
		t.Fatalf("MRU entries were evicted: fetches=%v", fetches)
	}
	load("https://example.invalid/b.png")
	if fetches["https://example.invalid/b.png"] != 2 {
		t.Fatalf("LRU entry b.png was not evicted: fetches=%v", fetches)
	}

	// Unkept entry larger than budget is not cached.
	load("https://example.invalid/big")
	load("https://example.invalid/big")
	if fetches["https://example.invalid/big"] != 2 {
		t.Fatalf("oversized unkept entry was cached: fetches=%v", fetches)
	}

	// Keep pins entries out of budget even when larger than the limit.
	ownerA, ownerB := new(int), new(int)
	Keep(ownerA, "https://example.invalid/big")
	Keep(ownerB, "https://example.invalid/big")
	load("https://example.invalid/big")
	load("https://example.invalid/big")
	if fetches["https://example.invalid/big"] != 3 {
		t.Fatalf("kept big entry was not cached: fetches=%v", fetches)
	}
	if CacheSize() != UnkeptCacheSize()+300 {
		t.Fatalf("CacheSize=%d UnkeptCacheSize=%d, want diff 300", CacheSize(), UnkeptCacheSize())
	}

	// Lowering the budget immediately evicts unkept entries down to the new budget while keeping pinned entries.
	SetCacheLimit(100)
	if UnkeptCacheSize() != 100 || CacheSize() != 400 {
		t.Fatalf("after shrinking to 100: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}

	// Negative budget clamps to 0, evicting all unkept entries while keeping pinned entries.
	SetCacheLimit(-42)
	if CacheLimit() != 0 {
		t.Fatalf("negative limit = %d, want 0", CacheLimit())
	}
	if UnkeptCacheSize() != 0 || CacheSize() != 300 {
		t.Fatalf("after zero limit: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}

	// Zero budget prevents caching new unkept entries.
	beforeA := fetches["https://example.invalid/a.png"]
	load("https://example.invalid/a.png")
	load("https://example.invalid/a.png")
	if fetches["https://example.invalid/a.png"] != beforeA+2 {
		t.Fatalf("zero budget cached unkept entry: fetches=%v", fetches)
	}

	// Releasing ownerA leaves ownerB's pin intact; releasing ownerB trims big immediately.
	ReleaseOwner(ownerA)
	if CacheSize() != 300 {
		t.Fatalf("big evicted while ownerB still kept it: total=%d", CacheSize())
	}
	Release(ownerB, "https://example.invalid/big")
	if CacheSize() != 0 || UnkeptCacheSize() != 0 {
		t.Fatalf("released big not trimmed at limit 0: total=%d unkept=%d", CacheSize(), UnkeptCacheSize())
	}
}

func TestTrimDropsUnkeptAndPreservesLimitAndKept(t *testing.T) {
	isolatedCache(t)
	SetCacheLimit(1024)
	owner := new(int)
	Keep(owner, "kept")
	mu.Lock()
	cache.put("kept", make([]byte, 200), nil, false)
	cache.put("a", make([]byte, 100), nil, false)
	cache.put("b", make([]byte, 150), nil, false)
	mu.Unlock()
	if UnkeptCacheSize() != 250 || CacheSize() != 450 {
		t.Fatalf("before Trim: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}
	Trim()
	if CacheLimit() != 1024 {
		t.Fatalf("Trim changed CacheLimit to %d, want 1024", CacheLimit())
	}
	if UnkeptCacheSize() != 0 || CacheSize() != 200 {
		t.Fatalf("after Trim: unkept=%d total=%d, want 0 and 200", UnkeptCacheSize(), CacheSize())
	}
}

type chunkCancelReader struct {
	reads   int
	cancel  context.CancelFunc
	payload []byte
	pos     int
}

func (r *chunkCancelReader) Read(p []byte) (int, error) {
	r.reads++
	if r.pos >= len(r.payload) {
		return 0, io.EOF
	}
	n := copy(p, r.payload[r.pos:])
	r.pos += n
	if r.reads == 1 && r.cancel != nil {
		r.cancel()
	}
	return n, nil
}

func TestFileReadRespectsCancellationAndProgress(t *testing.T) {
	isolatedCache(t)

	// 1. Mid-read cancellation stops reading after the first chunk and suppresses progress after cancel.
	ctx, cancel := context.WithCancel(context.Background())
	payload := bytes.Repeat([]byte("a"), fileReadChunk*3+17)
	cr := &chunkCancelReader{cancel: cancel, payload: payload}
	var cancelledProgress int
	if _, err := readContext(ctx, cr, int64(len(payload)), DownloadLimit(), func(loaded, total int64) {
		cancelledProgress++
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("readContext cancelled err = %v, want context.Canceled", err)
	}
	if cr.reads != 1 {
		t.Fatalf("readContext performed %d reads after cancel on chunk 1, want 1", cr.reads)
	}
	if cancelledProgress != 0 {
		t.Fatalf("readContext reported progress %d times after cancel, want 0", cancelledProgress)
	}

	// 2. Local file: load reports progress across chunks and returns exact bytes.
	dir := t.TempDir()
	bigPath := filepath.Join(dir, "big.bin")
	if err := os.WriteFile(bigPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	fileURI := driver.CanonicalFileURL(bigPath, runtime.GOOS == "windows")
	var progressCalls int
	var lastLoaded, lastTotal int64
	got, err := Load(context.Background(), core.Src(fileURI), func(loaded, total int64) {
		if loaded < lastLoaded {
			t.Errorf("progress went backwards: %d < %d", loaded, lastLoaded)
		}
		progressCalls++
		lastLoaded, lastTotal = loaded, total
	})
	if err != nil {
		t.Fatalf("Load(file) err = %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("Load(file) returned %d bytes, want %d", len(got), len(payload))
	}
	if progressCalls < 2 || lastLoaded != int64(len(payload)) || lastTotal != int64(len(payload)) {
		t.Fatalf("progress = (%d calls, %d/%d), want >=2 calls ending at %d/%d", progressCalls, lastLoaded, lastTotal, len(payload), len(payload))
	}

	// 3. Pre-cancelled file: load returns immediately without starting a fetch or polluting the LRU cache.
	otherPath := filepath.Join(dir, "other.bin")
	if err := os.WriteFile(otherPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	otherURI := driver.CanonicalFileURL(otherPath, runtime.GOOS == "windows")
	beforeSize := CacheSize()
	cancelledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	if _, err := Load(cancelledCtx, core.Src(otherURI), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Load(file) err = %v, want context.Canceled", err)
	}
	mu.Lock()
	_, stillInflight := inflight[otherURI]
	mu.Unlock()
	if stillInflight {
		t.Fatal("pre-cancelled Load started an in-flight fetch")
	}
	if gotSize := CacheSize(); gotSize != beforeSize {
		t.Fatalf("cancelled file load polluted LRU cache: size %d -> %d", beforeSize, gotSize)
	}

	// 4. Empty file reads cleanly without retaining a large backing buffer.
	emptyPath := filepath.Join(dir, "empty.bin")
	if err := os.WriteFile(emptyPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	emptyData, err := readFile(context.Background(), emptyPath, nil)
	if err != nil || len(emptyData) != 0 || cap(emptyData) != 0 {
		t.Fatalf("readFile(empty) = len %d cap %d, %v; want len 0 cap 0, nil", len(emptyData), cap(emptyData), err)
	}

	// 5. Initial buffer capacity guards against int64 overflow.
	if got := fileReadInitCap(math.MaxInt64); got != fileReadMaxInitCap {
		t.Fatalf("fileReadInitCap(MaxInt64) = %d, want %d", got, fileReadMaxInitCap)
	}
	if got := fileReadInitCap(0); got != 32<<10 {
		t.Fatalf("fileReadInitCap(0) = %d, want %d", got, 32<<10)
	}
	if got := fileReadInitCap(100); got != 101 {
		t.Fatalf("fileReadInitCap(100) = %d, want 101", got)
	}
}

func TestCancelledFetchDoesNotCacheCompletedResponse(t *testing.T) {
	isolatedCache(t)
	savedHTTP := HTTP
	defer func() { HTTP = savedHTTP }()

	started := make(chan struct{})
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		close(started)
		<-ctx.Done()
		// Return a 200 response with err == nil after ctx cancellation to exercise
		// call.fetch's ctx.Err() == nil cache guard deterministically.
		return &Response{Status: 200, Body: []byte("late-bytes")}, nil
	}

	uri := "https://example.invalid/cancelled-late-response.png"
	beforeSize := CacheSize()
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := Load(ctx, core.Src(uri), nil)
		errCh <- err
	}()

	<-started
	mu.Lock()
	c := inflight[uri]
	mu.Unlock()
	if c == nil {
		t.Fatal("expected in-flight call")
	}

	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Load err = %v, want context.Canceled", err)
	}
	<-c.done

	if gotSize := CacheSize(); gotSize != beforeSize {
		t.Fatalf("cancelled fetch with nil err polluted LRU cache: size %d -> %d", beforeSize, gotSize)
	}
}

func TestAssetURIConfinement(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	isolatedCache(t)

	base := t.TempDir()
	deep := filepath.Join(base, "a", "resources")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(deep, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "ok.png"), []byte("ok-asset"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "sub", "nested.png"), []byte("nested-asset"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "a", "secret"), []byte("secret-parent"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret"), []byte("secret-grandparent"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "secret")
	if err := os.WriteFile(outsideFile, []byte("secret-outside"), 0o644); err != nil {
		t.Fatal(err)
	}

	hasSymlinks := true
	if err := os.Symlink("ok.png", filepath.Join(deep, "inroot.png")); err != nil {
		hasSymlinks = false
	} else {
		if err := os.Symlink(outsideFile, filepath.Join(deep, "escape.png")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(deep, "escape_dir")); err != nil {
			t.Fatal(err)
		}
	}

	savedRoot := ResourceRoot
	ResourceRoot = deep
	t.Cleanup(func() { ResourceRoot = savedRoot })

	denyAll := func(raw string) error {
		return core.AccessDenied(core.AccessFS, raw)
	}

	for _, mode := range []struct {
		name  string
		check func(string) error
	}{
		{"unrestricted", nil},
		{"restricted", denyAll},
	} {
		t.Run(mode.name, func(t *testing.T) {
			makeSrc := func(uri string) driver.ImageSource {
				src := core.Src(uri)
				if mode.check != nil {
					driver.SetImageSourceCheck(&src, mode.check)
				}
				return src
			}

			for uri, want := range map[string]string{
				"asset:ok.png":          "ok-asset",
				"asset:/ok.png":         "ok-asset",
				"ASSET:/sub/nested.png": "nested-asset",
			} {
				got, err := Load(context.Background(), makeSrc(uri), nil)
				if err != nil || string(got) != want {
					t.Errorf("Load(%q) = %q, %v; want %q, nil", uri, got, err, want)
				}
			}
			if hasSymlinks {
				got, err := Load(context.Background(), makeSrc("asset:inroot.png"), nil)
				if err != nil || string(got) != "ok-asset" {
					t.Errorf("Load(asset:inroot.png) = %q, %v; want ok-asset, nil", got, err)
				}
			}

			badURIs := []string{
				"asset:../secret",
				"asset:/../../secret",
				"asset:sub/../../secret",
				"asset:/sub/%2e%2e/%2e%2e/secret",
				"asset://host/ok.png",
				"asset:///ok.png",
				`asset:..\secret`,
				"ASSET:../secret",
				"asset:",
				"asset:/",
			}
			if hasSymlinks {
				badURIs = append(badURIs, "asset:escape.png", "asset:escape_dir/secret")
			}
			for _, uri := range badURIs {
				if data, err := Load(context.Background(), makeSrc(uri), nil); err == nil {
					t.Errorf("Load(%q) succeeded with %q, want error", uri, data)
				}
			}
		})
	}

	if got, err := ReadResource("ok.png"); err != nil || string(got) != "ok-asset" {
		t.Fatalf("ReadResource(ok.png) = %q, %v; want ok-asset", got, err)
	}
	if got, err := ReadAsset(context.Background(), "ok.png"); err != nil || string(got) != "ok-asset" {
		t.Fatalf("ReadAsset(ok.png) = %q, %v; want ok-asset", got, err)
	}
	var gotLoaded, gotTotal int64
	if got, err := ReadAssetProgress(context.Background(), "ok.png", func(loaded, total int64) {
		gotLoaded, gotTotal = loaded, total
	}); err != nil || string(got) != "ok-asset" || gotLoaded != 8 || gotTotal != 8 {
		t.Fatalf("ReadAssetProgress(ok.png) = %q, %v, progress=(%d, %d); want ok-asset (8, 8)", got, err, gotLoaded, gotTotal)
	}
	badPaths := []string{"../secret", "/../../secret", "/ok.png", `..\secret`}
	if hasSymlinks {
		badPaths = append(badPaths, "escape.png", "escape_dir/secret")
	}
	for _, p := range badPaths {
		if data, err := ReadResource(p); err == nil {
			t.Errorf("ReadResource(%q) succeeded with %q, want error", p, data)
		}
		if data, err := ReadAsset(context.Background(), p); err == nil {
			t.Errorf("ReadAsset(%q) succeeded with %q, want error", p, data)
		}
	}
}

type countingReader struct {
	r    io.Reader
	read int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += int64(n)
	return n, err
}

func TestReadAllCapsInitialAllocationAndEnforcesLimit(t *testing.T) {
	isolatedCache(t)

	// 1. Bogus Content-Length (1<<50, MaxInt64, negative) with a 4-byte body succeeds cleanly without OOM.
	for _, bogusTotal := range []int64{1 << 50, math.MaxInt64, -1, -1 << 40} {
		got, err := ReadAll(bytes.NewReader([]byte("1234")), bogusTotal, nil)
		if err != nil || string(got) != "1234" {
			t.Fatalf("ReadAll(total=%d) = %q, %v; want %q, nil", bogusTotal, got, err, "1234")
		}
		if cap(got) > readAllMaxInitCap {
			t.Fatalf("ReadAll(total=%d) cap = %d, want <= %d", bogusTotal, cap(got), readAllMaxInitCap)
		}
	}

	// 2. Raw HTTP server sending bogus Content-Length: 1<<50 with a 4-byte body never panics/OOMs.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		for {
			line, err := br.ReadString('\n')
			if err != nil || line == "\r\n" {
				break
			}
		}
		fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n1234", int64(1)<<50)
	}()
	data, err := Load(context.Background(), core.Src("http://"+ln.Addr().String()+"/bogus"), nil)
	if err == nil && string(data) != "1234" {
		t.Fatalf("Load(bogus Content-Length) = %q, nil; want 1234 or clean transport error", data)
	}

	// 3. Enforce DownloadLimit via ReadAll and HTTP Load.
	SetDownloadLimit(4 << 10)
	t.Cleanup(func() { SetDownloadLimit(0) })

	exact := bytes.Repeat([]byte("x"), 4<<10)
	oversized := bytes.Repeat([]byte("y"), 4<<10+1)
	huge := bytes.Repeat([]byte("z"), 64<<10)

	if got, err := ReadAll(bytes.NewReader(exact), int64(len(exact)), nil); err != nil || len(got) != len(exact) {
		t.Fatalf("ReadAll(exact limit) = len %d, %v; want %d, nil", len(got), err, len(exact))
	}
	cr := &countingReader{r: bytes.NewReader(huge)}
	if _, err := ReadAll(cr, int64(len(huge)), nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("ReadAll(huge) err = %v, want ErrResponseTooLarge", err)
	}
	if cr.read > DownloadLimit()+1 {
		t.Fatalf("ReadAll read %d bytes past limit %d", cr.read, DownloadLimit())
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exact":
			w.Write(exact)
		case "/over":
			w.Write(oversized)
		}
	}))
	defer srv.Close()

	if got, err := Load(context.Background(), core.Src(srv.URL+"/exact"), nil); err != nil || len(got) != len(exact) {
		t.Fatalf("Load(exact) = len %d, %v; want %d, nil", len(got), err, len(exact))
	}
	if _, err := Load(context.Background(), core.Src(srv.URL+"/over"), nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("Load(over) err = %v, want ErrResponseTooLarge", err)
	}
}

func TestLoadLocalFileDownloadLimit(t *testing.T) {
	isolatedCache(t)
	SetDownloadLimit(4 << 10)
	t.Cleanup(func() { SetDownloadLimit(0) })

	dir := t.TempDir()
	exact := filepath.Join(dir, "exact.png")
	if err := os.WriteFile(exact, bytes.Repeat([]byte("x"), 4<<10), 0o644); err != nil {
		t.Fatal(err)
	}
	over := filepath.Join(dir, "over.png")
	if err := os.WriteFile(over, bytes.Repeat([]byte("y"), (4<<10)+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(context.Background(), core.Src(exact), nil); err != nil || len(got) != 4<<10 {
		t.Fatalf("Load(exact local file) = len %d, %v; want %d, nil", len(got), err, 4<<10)
	}
	if _, err := Load(context.Background(), core.Src(over), nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("Load(over local file) err = %v, want ErrResponseTooLarge", err)
	}
}

func TestLoadLocalFileNotRegularRefused(t *testing.T) {
	isolatedCache(t)
	if _, err := Load(context.Background(), core.Src(t.TempDir()), nil); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("Load(dir) err = %v, want not-a-regular-file refusal", err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("/dev/zero is Unix")
	}
	if _, err := Load(context.Background(), core.Src("/dev/zero"), nil); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("Load(/dev/zero) err = %v, want not-a-regular-file refusal", err)
	}
}

func TestReadContextCapsGrowingStreamAtLimitPlusOne(t *testing.T) {
	const limit int64 = 4 << 10
	exact := bytes.Repeat([]byte("a"), int(limit))
	got, err := readContext(context.Background(), bytes.NewReader(exact), 0, limit, nil)
	if err != nil || len(got) != int(limit) {
		t.Fatalf("readContext(total=0, exact) = len %d, %v; want %d, nil", len(got), err, limit)
	}
	cr := &countingReader{r: bytes.NewReader(bytes.Repeat([]byte("b"), 64<<10))}
	if _, err := readContext(context.Background(), cr, 0, limit, nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("readContext(total=0, growing) err = %v, want ErrResponseTooLarge", err)
	}
	if cr.read > limit+1 {
		t.Fatalf("readContext read %d bytes, want at most %d (limit+1)", cr.read, limit+1)
	}
}

func TestCheckedHTTPNoRedirectSkipsOversized302Body(t *testing.T) {
	isolatedCache(t)
	SetDownloadLimit(4 << 10)
	t.Cleanup(func() { SetDownloadLimit(0) })

	oversizedRedirectBody := bytes.Repeat([]byte("R"), 64<<10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			w.Header().Set("Location", "/final")
			w.WriteHeader(http.StatusFound)
			_, _ = w.Write(oversizedRedirectBody)
		case "/final":
			w.Write([]byte("final-ok"))
		}
	}))
	defer srv.Close()

	// Direct HTTPNoRedirect skips buffering the oversized 302 body.
	resp, err := HTTPNoRedirect(context.Background(), srv.URL+"/redirect", Header{}, nil)
	if err != nil {
		t.Fatalf("HTTPNoRedirect(302 oversized body) err = %v", err)
	}
	if resp.Status != http.StatusFound || resp.Header.Get("Location") != "/final" || len(resp.Body) != 0 {
		t.Fatalf("HTTPNoRedirect = status %d loc %q body %d bytes, want 302 /final 0 bytes", resp.Status, resp.Header.Get("Location"), len(resp.Body))
	}

	// Restricted Load follows the 302 without hitting ErrResponseTooLarge on the redirect body.
	src := core.Src(srv.URL + "/redirect")
	driver.SetImageSourceCheck(&src, func(string) error { return nil })
	got, err := Load(context.Background(), src, nil)
	if err != nil || string(got) != "final-ok" {
		t.Fatalf("restricted Load(302 oversized body) = %q, %v; want final-ok, nil", got, err)
	}
}

func TestConcurrentCheckedLoadsDeduplicateAndEnforcePerWaiterPolicy(t *testing.T) {
	isolatedCache(t)

	hostOf := func(raw string) string {
		u, _ := url.Parse(raw)
		return u.Host
	}
	allowHosts := func(hosts ...string) func(string) error {
		return func(raw string) error {
			u, err := url.Parse(raw)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
				return core.AccessDenied(core.AccessNetwork, raw)
			}
			if slices.Contains(hosts, u.Host) {
				return nil
			}
			return core.AccessDenied(core.AccessNetwork, raw)
		}
	}
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}

	t.Run("same policy deduplicates canonical URL", func(t *testing.T) {
		isolatedCache(t)
		var hits atomic.Int32
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			<-release
			w.Write([]byte("dup-bytes"))
		}))
		defer srv.Close()

		canon, err := driver.CanonicalHTTPURL(srv.URL + "/dup.png")
		if err != nil {
			t.Fatal(err)
		}
		altURI := strings.Replace(srv.URL, "http://", "HTTP://", 1) + "/dup.png"

		var wg sync.WaitGroup
		for i := range 8 {
			uri := srv.URL + "/dup.png"
			if i%2 == 1 {
				uri = altURI
			}
			wg.Go(func() {
				src := core.Src(uri)
				driver.SetImageSourceCheck(&src, allowHosts(hostOf(srv.URL)))
				data, err := Load(context.Background(), src, nil)
				if err != nil || string(data) != "dup-bytes" {
					t.Errorf("Load = %q, %v; want dup-bytes, nil", data, err)
				}
			})
		}
		waitFor("all 8 waiters did not join checkedInflight", func() bool {
			mu.Lock()
			c := checkedInflight[canon]
			n := 0
			if c != nil {
				n = len(c.waiters)
			}
			mu.Unlock()
			return n == 8
		})
		close(release)
		wg.Wait()
		if hits.Load() != 1 {
			t.Fatalf("fetched %d times, want 1", hits.Load())
		}
	})

	t.Run("mixed policies across redirect validate every hop per waiter", func(t *testing.T) {
		isolatedCache(t)
		var apiHits, cdnHits atomic.Int32
		release := make(chan struct{})
		cdnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cdnHits.Add(1)
			w.Write([]byte("cdn-ok"))
		}))
		defer cdnSrv.Close()
		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits.Add(1)
			<-release
			http.Redirect(w, r, cdnSrv.URL+"/pic.png", http.StatusFound)
		}))
		defer apiSrv.Close()

		rawURL := apiSrv.URL + "/to-cdn"
		canon, err := driver.CanonicalHTTPURL(rawURL)
		if err != nil {
			t.Fatal(err)
		}

		type res struct {
			data []byte
			err  error
		}
		resA, resB, resC := make(chan res, 1), make(chan res, 1), make(chan res, 1)
		start := func(out chan res, hosts ...string) {
			go func() {
				src := core.Src(rawURL)
				driver.SetImageSourceCheck(&src, allowHosts(hosts...))
				d, e := Load(context.Background(), src, nil)
				out <- res{d, e}
			}()
		}
		// B only grants api (denies cdn); A and C grant both api and cdn.
		start(resB, hostOf(apiSrv.URL))
		start(resA, hostOf(apiSrv.URL), hostOf(cdnSrv.URL))
		start(resC, hostOf(apiSrv.URL), hostOf(cdnSrv.URL))

		waitFor("all 3 waiters did not join checkedInflight", func() bool {
			mu.Lock()
			c := checkedInflight[canon]
			n := 0
			if c != nil {
				n = len(c.waiters)
			}
			mu.Unlock()
			return n == 3
		})
		close(release)

		gotA, gotB, gotC := <-resA, <-resB, <-resC
		if gotA.err != nil || string(gotA.data) != "cdn-ok" {
			t.Fatalf("waiter A = %q, %v; want cdn-ok, nil", gotA.data, gotA.err)
		}
		if gotC.err != nil || string(gotC.data) != "cdn-ok" {
			t.Fatalf("waiter C = %q, %v; want cdn-ok, nil", gotC.data, gotC.err)
		}
		if gotB.err == nil || core.ErrorCode(gotB.err) != core.CodeAccessDenied || len(gotB.data) != 0 {
			t.Fatalf("waiter B = %q, %v; want ERR_ACCESS_DENIED", gotB.data, gotB.err)
		}
		if apiHits.Load() != 1 || cdnHits.Load() != 1 {
			t.Fatalf("hits api=%d cdn=%d, want 1 and 1", apiHits.Load(), cdnHits.Load())
		}
	})

	t.Run("all waiters deny redirect without contacting target", func(t *testing.T) {
		isolatedCache(t)
		var apiHits, evilHits atomic.Int32
		release := make(chan struct{})
		evilSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			evilHits.Add(1)
			w.Write([]byte("evil-secret"))
		}))
		defer evilSrv.Close()
		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits.Add(1)
			<-release
			http.Redirect(w, r, evilSrv.URL+"/secret.png", http.StatusFound)
		}))
		defer apiSrv.Close()

		rawURL := apiSrv.URL + "/to-evil"
		canon, _ := driver.CanonicalHTTPURL(rawURL)
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				src := core.Src(rawURL)
				driver.SetImageSourceCheck(&src, allowHosts(hostOf(apiSrv.URL)))
				if data, err := Load(context.Background(), src, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
					t.Errorf("Load = %q, %v; want ERR_ACCESS_DENIED", data, err)
				}
			})
		}
		waitFor("all 4 waiters did not join checkedInflight", func() bool {
			mu.Lock()
			c := checkedInflight[canon]
			n := 0
			if c != nil {
				n = len(c.waiters)
			}
			mu.Unlock()
			return n == 4
		})
		close(release)
		wg.Wait()
		if apiHits.Load() != 1 {
			t.Fatalf("api hits = %d, want 1", apiHits.Load())
		}
		if evilHits.Load() != 0 {
			t.Fatalf("evil server contacted %d times, want 0", evilHits.Load())
		}
	})

	t.Run("strict waiter policy denial does not block permissive waiter joining late", func(t *testing.T) {
		isolatedCache(t)
		var cdnHits atomic.Int32
		cdnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cdnHits.Add(1)
			w.Write([]byte("cdn-ok"))
		}))
		defer cdnSrv.Close()
		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, cdnSrv.URL+"/pic.png", http.StatusFound)
		}))
		defer apiSrv.Close()

		rawURL := apiSrv.URL + "/to-cdn"
		canon, _ := driver.CanonicalHTTPURL(rawURL)
		strictBase := allowHosts(hostOf(apiSrv.URL))
		permissive := allowHosts(hostOf(apiSrv.URL), hostOf(cdnSrv.URL))

		bJoined := make(chan struct{})
		bDone := make(chan struct {
			data []byte
			err  error
		}, 1)

		var triggered atomic.Bool
		strictCheck := func(raw string) error {
			err := strictBase(raw)
			if err != nil && triggered.CompareAndSwap(false, true) {
				// While A is denying the redirect hop inside c.checkHop (which already
				// snapshotted only A), start B so B joins the same in-flight call right
				// before it finishes with policyDenied=true.
				go func() {
					srcB := core.Src(rawURL)
					driver.SetImageSourceCheck(&srcB, permissive)
					d, e := Load(context.Background(), srcB, nil)
					bDone <- struct {
						data []byte
						err  error
					}{d, e}
				}()
				waitFor("waiter B did not join checkedInflight", func() bool {
					mu.Lock()
					c := checkedInflight[canon]
					n := 0
					if c != nil {
						n = len(c.waiters)
					}
					mu.Unlock()
					return n == 2
				})
				close(bJoined)
			}
			return err
		}

		srcA := core.Src(rawURL)
		driver.SetImageSourceCheck(&srcA, strictCheck)
		if data, err := Load(context.Background(), srcA, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
			t.Fatalf("waiter A = %q, %v; want ERR_ACCESS_DENIED", data, err)
		}
		<-bJoined
		gotB := <-bDone
		if gotB.err != nil || string(gotB.data) != "cdn-ok" {
			t.Fatalf("waiter B = %q, %v; want cdn-ok, nil", gotB.data, gotB.err)
		}
		if cdnHits.Load() != 1 {
			t.Fatalf("cdn hits = %d, want 1", cdnHits.Load())
		}
	})

	t.Run("cancelling one waiter preserves shared checked fetch for remaining waiter", func(t *testing.T) {
		isolatedCache(t)
		var hits atomic.Int32
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			<-release
			w.Write([]byte("shared-ok"))
		}))
		defer srv.Close()

		rawURL := srv.URL + "/cancel-one.png"
		canon, _ := driver.CanonicalHTTPURL(rawURL)
		ctx1, cancel1 := context.WithCancel(context.Background())
		err1 := make(chan error, 1)
		res2 := make(chan struct {
			data []byte
			err  error
		}, 1)

		go func() {
			src := core.Src(rawURL)
			driver.SetImageSourceCheck(&src, allowHosts(hostOf(srv.URL)))
			_, err := Load(ctx1, src, nil)
			err1 <- err
		}()
		go func() {
			src := core.Src(rawURL)
			driver.SetImageSourceCheck(&src, allowHosts(hostOf(srv.URL)))
			d, err := Load(context.Background(), src, nil)
			res2 <- struct {
				data []byte
				err  error
			}{d, err}
		}()

		waitFor("both waiters did not join checkedInflight", func() bool {
			mu.Lock()
			c := checkedInflight[canon]
			n := 0
			if c != nil {
				n = len(c.waiters)
			}
			mu.Unlock()
			return n == 2
		})
		cancel1()
		if err := <-err1; !errors.Is(err, context.Canceled) {
			t.Fatalf("waiter 1 err = %v, want context.Canceled", err)
		}
		close(release)
		got2 := <-res2
		if got2.err != nil || string(got2.data) != "shared-ok" {
			t.Fatalf("waiter 2 = %q, %v; want shared-ok, nil", got2.data, got2.err)
		}
		if hits.Load() != 1 {
			t.Fatalf("hits = %d, want 1", hits.Load())
		}
	})
}

func TestLoadHeadersCacheIsolationAndPin(t *testing.T) {
	isolatedCache(t)
	var hits atomic.Int32
	var seenHeaders []http.Header
	var muHdr sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		muHdr.Lock()
		seenHeaders = append(seenHeaders, r.Header.Clone())
		muHdr.Unlock()
		auth := r.Header.Get("Authorization")
		custom := r.Header.Get("X-Custom")
		w.Write([]byte(auth + "|" + custom))
	}))
	defer srv.Close()

	urlA := srv.URL + "/item.png"
	src1 := driver.ImageSource{URI: urlA, Headers: map[string]string{
		"authorization": "Bearer token-1",
		"x-custom":      "alpha",
		"Host":          "spoofed.invalid",
		"Bad\nName":     "ignored",
	}}
	got, err := Load(context.Background(), src1, nil)
	if err != nil || string(got) != "Bearer token-1|alpha" {
		t.Fatalf("Load(src1) = %q, %v", got, err)
	}

	// Same normalized header under different case hits memory cache.
	src1Upper := driver.ImageSource{URI: urlA, Headers: map[string]string{"Authorization": " Bearer token-1 ", "X-CUSTOM": "alpha"}}
	got, err = Load(context.Background(), src1Upper, nil)
	if err != nil || string(got) != "Bearer token-1|alpha" || hits.Load() != 1 {
		t.Fatalf("normalized hit = %q, %v (hits=%d)", got, err, hits.Load())
	}

	// Different Authorization value or missing headers must not reuse cached entry.
	src2 := driver.ImageSource{URI: urlA, Headers: map[string]string{"Authorization": "Bearer token-2"}}
	got, err = Load(context.Background(), src2, nil)
	if err != nil || string(got) != "Bearer token-2|" || hits.Load() != 2 {
		t.Fatalf("Load(src2) = %q, %v (hits=%d)", got, err, hits.Load())
	}
	got, err = Load(context.Background(), driver.ImageSource{URI: urlA}, nil)
	if err != nil || string(got) != "|" || hits.Load() != 3 {
		t.Fatalf("Load(plain) = %q, %v (hits=%d)", got, err, hits.Load())
	}

	// Wire check: spoofed Host / invalid names were dropped.
	muHdr.Lock()
	h0 := seenHeaders[0]
	muHdr.Unlock()
	if h0.Get("Authorization") != "Bearer token-1" || h0.Get("X-Custom") != "alpha" || h0.Get("Host") != "" {
		t.Fatalf("wire headers = %v", h0)
	}

	// Keep with ImageSource.Key() pins src1 across SetCacheLimit(0), while src2 is evicted.
	owner := new(int)
	Keep(owner, src1.Key())
	SetCacheLimit(0)
	defer SetCacheLimit(driver.DefaultImageCacheLimit)
	if _, err := Load(context.Background(), src1, nil); err != nil || hits.Load() != 3 {
		t.Fatalf("pinned Load(src1) refetched (%d) or failed: %v", hits.Load(), err)
	}
	if _, err := Load(context.Background(), src2, nil); err != nil || hits.Load() != 4 {
		t.Fatalf("unpinned Load(src2) should have been evicted (hits=%d, err=%v)", hits.Load(), err)
	}
	ReleaseOwner(owner)

	// Checked sources also isolate memory cache by headers.
	checkedSrc1 := src1
	checkedSrc2 := src2
	allow := func(string) error { return nil }
	driver.SetImageSourceCheck(&checkedSrc1, allow)
	driver.SetImageSourceCheck(&checkedSrc2, allow)
	if _, err := Load(context.Background(), checkedSrc1, nil); err != nil {
		t.Fatalf("checkedSrc1 err = %v", err)
	}
	if d, err := Load(context.Background(), checkedSrc2, nil); err != nil || string(d) != "Bearer token-2|" {
		t.Fatalf("checkedSrc2 = %q, %v", d, err)
	}

	// Concurrent in-flight requests for the same URI with different headers do not share one fetch.
	beforeConcurrent := hits.Load()
	gate := make(chan struct{})
	srvBlock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-gate
		w.Write([]byte(r.Header.Get("X-Variant")))
	}))
	defer srvBlock.Close()
	var wg sync.WaitGroup
	var g1, g2 []byte
	wg.Add(2)
	go func() {
		defer wg.Done()
		g1, _ = Load(context.Background(), driver.ImageSource{URI: srvBlock.URL + "/x.png", Headers: map[string]string{"X-Variant": "one"}}, nil)
	}()
	go func() {
		defer wg.Done()
		g2, _ = Load(context.Background(), driver.ImageSource{URI: srvBlock.URL + "/x.png", Headers: map[string]string{"X-Variant": "two"}}, nil)
	}()
	time.Sleep(40 * time.Millisecond)
	close(gate)
	wg.Wait()
	if hits.Load()-beforeConcurrent != 2 || string(g1) != "one" || string(g2) != "two" {
		t.Fatalf("concurrent distinct headers: hits=%d g1=%q g2=%q", hits.Load()-beforeConcurrent, g1, g2)
	}
}

func TestLoadHeadersCrossOriginRedirectStripsCustomHeaders(t *testing.T) {
	type captured struct {
		path, auth, cookie, referer, custom string
	}
	var originBLog, originALog []captured
	var muLog sync.Mutex
	var originAURL, originBURL string

	originB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		muLog.Lock()
		originBLog = append(originBLog, captured{
			path:    r.URL.Path,
			auth:    r.Header.Get("Authorization"),
			cookie:  r.Header.Get("Cookie"),
			referer: r.Header.Get("Referer"),
			custom:  r.Header.Get("X-Custom"),
		})
		muLog.Unlock()
		switch r.URL.Path {
		case "/cross-final":
			w.Write([]byte("cross-ok"))
		case "/bounce-back":
			http.Redirect(w, r, originAURL+"/landed-after-cross", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer originB.Close()
	originBURL = originB.URL

	originA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		muLog.Lock()
		originALog = append(originALog, captured{
			path:    r.URL.Path,
			auth:    r.Header.Get("Authorization"),
			cookie:  r.Header.Get("Cookie"),
			referer: r.Header.Get("Referer"),
			custom:  r.Header.Get("X-Custom"),
		})
		muLog.Unlock()
		switch r.URL.Path {
		case "/same-origin":
			http.Redirect(w, r, "/same-final", http.StatusFound)
		case "/same-final":
			w.Write([]byte(r.Header.Get("Authorization") + "|" + r.Header.Get("X-Custom")))
		case "/to-cross":
			http.Redirect(w, r, originBURL+"/cross-final", http.StatusFound)
		case "/to-bounce":
			http.Redirect(w, r, originBURL+"/bounce-back", http.StatusFound)
		case "/landed-after-cross":
			w.Write([]byte("bounced:" + r.Header.Get("Authorization")))
		default:
			http.NotFound(w, r)
		}
	}))
	defer originA.Close()
	originAURL = originA.URL

	hdrs := map[string]string{
		"Authorization": "Bearer super-secret",
		"Cookie":        "session=xyz",
		"Referer":       originAURL + "/page",
		"X-Custom":      "tag",
	}

	for _, restricted := range []bool{false, true} {
		t.Run(fmt.Sprintf("restricted=%v", restricted), func(t *testing.T) {
			isolatedCache(t)
			muLog.Lock()
			originALog, originBLog = nil, nil
			muLog.Unlock()

			makeSrc := func(path string) driver.ImageSource {
				s := driver.ImageSource{URI: originAURL + path, Headers: hdrs}
				if restricted {
					driver.SetImageSourceCheck(&s, func(string) error { return nil })
				}
				return s
			}

			// Same-origin redirect retains headers.
			if data, err := Load(context.Background(), makeSrc("/same-origin"), nil); err != nil || string(data) != "Bearer super-secret|tag" {
				t.Fatalf("same-origin redirect = %q, %v", data, err)
			}
			// Cross-origin redirect drops all custom headers on originB.
			if data, err := Load(context.Background(), makeSrc("/to-cross"), nil); err != nil || string(data) != "cross-ok" {
				t.Fatalf("cross-origin redirect = %q, %v", data, err)
			}
			// Bounce back originA -> originB -> originA never re-attaches custom headers.
			if data, err := Load(context.Background(), makeSrc("/to-bounce"), nil); err != nil || string(data) != "bounced:" {
				t.Fatalf("bounce-back redirect = %q, %v", data, err)
			}

			muLog.Lock()
			bHits := slices.Clone(originBLog)
			aHits := slices.Clone(originALog)
			muLog.Unlock()
			if len(bHits) != 2 {
				t.Fatalf("originB hits = %d, want 2: %+v", len(bHits), bHits)
			}
			for _, h := range bHits {
				if h.auth != "" || h.cookie != "" || h.referer != "" || h.custom != "" {
					t.Fatalf("originB received leaked headers on %s: %+v", h.path, h)
				}
			}
			for _, h := range aHits {
				if h.path == "/landed-after-cross" && (h.auth != "" || h.cookie != "" || h.referer != "" || h.custom != "") {
					t.Fatalf("bounce-back re-sent custom headers on %s: %+v", h.path, h)
				}
			}
		})
	}

	// Custom headers fail closed when HTTPNoRedirect is missing.
	isolatedCache(t)
	savedNoRedirect := HTTPNoRedirect
	HTTPNoRedirect = nil
	defer func() { HTTPNoRedirect = savedNoRedirect }()
	if _, err := Load(context.Background(), driver.ImageSource{URI: originAURL + "/same-final", Headers: hdrs}, nil); !errors.Is(err, errNoRedirectControl) {
		t.Fatalf("nil HTTPNoRedirect with Headers = %v, want %v", err, errNoRedirectControl)
	}
}

func TestLoadSensitiveHeadersBypassDiskCacheAndIsolatePublicHeaders(t *testing.T) {
	isolatedCache(t)
	dir := t.TempDir()
	prev := disk.Swap(newDiskCache(filepath.Join(dir, "images"), 1<<20))
	defer disk.Store(prev)

	var bodyVer atomic.Int32
	bodyVer.Store(1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=3600")
		w.Write([]byte(fmt.Sprintf("v%d:%s:%s:%s", bodyVer.Load(), r.Header.Get("Authorization"), r.Header.Get("Cookie"), r.Header.Get("X-Tenant"))))
	}))
	defer srv.Close()

	// Sensitive headers never write to disk and never read an existing public disk entry.
	for _, hdr := range []map[string]string{
		{"Authorization": "Bearer secret-jwt"},
		{"Cookie": "sid=secret-cookie"},
		{"X-Api-Key": "secret-key"},
	} {
		if _, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/priv.png", Headers: hdr}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "images")); len(entries) != 0 {
		t.Fatalf("sensitive headers wrote %d disk cache files, want 0", len(entries))
	}

	// Populate public disk cache for the same URL without headers, then verify sensitive request ignores it.
	if got, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/shared.png"}, nil); err != nil || string(got) != "v1:::" {
		t.Fatalf("public load = %q, %v", got, err)
	}
	bodyVer.Store(2)
	mu.Lock()
	cache.trim()
	mu.Unlock()
	if got, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/shared.png", Headers: map[string]string{"Authorization": "Bearer priv"}}, nil); err != nil || string(got) != "v2:Bearer priv::" {
		t.Fatalf("authenticated load reused public disk cache: %q, %v", got, err)
	}

	// Non-sensitive custom headers use isolated disk cache entries without storing plaintext header values.
	if got, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/tenant.png", Headers: map[string]string{"X-Tenant": "acme-tenant"}}, nil); err != nil || string(got) != "v2:::acme-tenant" {
		t.Fatalf("tenant acme load = %q, %v", got, err)
	}
	bodyVer.Store(3)
	mu.Lock()
	cache.trim()
	mu.Unlock()
	// Different non-sensitive header misses acme entry and gets v3.
	if got, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/tenant.png", Headers: map[string]string{"X-Tenant": "beta-tenant"}}, nil); err != nil || string(got) != "v3:::beta-tenant" {
		t.Fatalf("tenant beta load = %q, %v", got, err)
	}
	// Repeat acme header hits acme's disk cache entry after memory trim, and disk file never stores plaintext value.
	if got, err := Load(context.Background(), driver.ImageSource{URI: srv.URL + "/tenant.png", Headers: map[string]string{"X-Tenant": "acme-tenant"}}, nil); err != nil || string(got) != "v2:::acme-tenant" {
		t.Fatalf("tenant acme disk hit = %q, %v", got, err)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "images"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ent := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, "images", ent.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if e, err := decodeEntry(raw); err == nil && strings.Contains(e.url, "acme-tenant") {
			t.Fatalf("disk entry url leaked plaintext header value: %q", e.url)
		}
	}
}
