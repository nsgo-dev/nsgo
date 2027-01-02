package windows

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBoundedStringCacheLRUEvictionAndConcurrency(t *testing.T) {
	c := newBoundedStringCache(3)
	c.put("a", "A")
	c.put("b", "B")
	c.put("c", "C")
	if c.len() != 3 {
		t.Fatalf("len = %d, want 3", c.len())
	}

	// Touch "a" so "b" becomes least recently used.
	if got, ok := c.get("a"); !ok || got != "A" {
		t.Fatalf("get(a) = (%q, %v), want (A, true)", got, ok)
	}
	c.put("d", "D")
	if c.len() != 3 {
		t.Fatalf("len after eviction = %d, want 3", c.len())
	}
	if _, ok := c.get("b"); ok {
		t.Fatal("expected least-recently-used key b to be evicted")
	}
	for _, k := range []string{"a", "c", "d"} {
		if _, ok := c.get(k); !ok {
			t.Fatalf("expected key %q to remain in cache", k)
		}
	}

	// Bound holds under large insert volume and concurrent access (-race).
	bounded := newBoundedStringCache(frontmostNameCacheLimit)
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := range frontmostNameCacheLimit + 80 {
				k := fmt.Sprintf("w%d/app-%d.exe", worker, i)
				bounded.put(k, fmt.Sprintf("App %d", i))
				bounded.get(k)
			}
		}(g)
	}
	wg.Wait()
	if got := bounded.len(); got > frontmostNameCacheLimit {
		t.Fatalf("bounded cache len = %d, exceeds limit %d", got, frontmostNameCacheLimit)
	}
}

func TestExeFallbackName(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{`C:\Program Files\Example\App.exe`, "App"},
		{`C:\Tools\TOOL.EXE`, "TOOL"},
		{`/usr/bin/foo.bar.exe`, "foo.bar"},
		{`notepad`, "notepad"},
		{`C:\dir\.hidden`, ".hidden"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := exeFallbackName(tc.path); got != tc.want {
			t.Errorf("exeFallbackName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestFrontmostNameLookupSyncCacheAndFallback(t *testing.T) {
	lookup := newFrontmostNameLookup(4)

	var pkgCalls, descCalls int
	readPkg := func(id string) string {
		pkgCalls++
		if id == "Known.Pkg!App" {
			return "Known Packaged App"
		}
		return ""
	}
	readDesc := func(path string) string {
		descCalls++
		if path == `C:\Apps\editor.exe` {
			return "Code Editor"
		}
		return ""
	}

	// Cold cache miss before resolution.
	if _, ok := lookup.cached("", `C:\Apps\editor.exe`); ok {
		t.Fatal("expected cold cache miss for unpackaged exe")
	}

	// Sync resolution caches version description and hits on subsequent checks.
	if got := lookup.resolveSync("", `C:\Apps\editor.exe`, readPkg, readDesc); got != "Code Editor" {
		t.Fatalf("resolveSync(editor) = %q, want Code Editor", got)
	}
	if got, ok := lookup.cached("", `C:\Apps\editor.exe`); !ok || got != "Code Editor" {
		t.Fatalf("cached(editor) = (%q, %v), want (Code Editor, true)", got, ok)
	}
	if got := lookup.resolveSync("", `C:\Apps\editor.exe`, readPkg, readDesc); got != "Code Editor" || descCalls != 1 {
		t.Fatalf("second resolveSync(editor) = %q, descCalls = %d, want 1", got, descCalls)
	}

	// Packaged AUMID takes precedence and avoids executable lookup.
	if got := lookup.resolveSync("Known.Pkg!App", `C:\Apps\other.exe`, readPkg, readDesc); got != "Known Packaged App" {
		t.Fatalf("resolveSync(packaged) = %q, want Known Packaged App", got)
	}
	if pkgCalls != 1 || descCalls != 1 {
		t.Fatalf("packaged hit calls = (pkg=%d, desc=%d), want (1, 1)", pkgCalls, descCalls)
	}

	// Unregistered packaged AUMID caches its negative lookup and falls back to exe name.
	if got := lookup.resolveSync("Unknown.Pkg!App", `C:\Apps\plain.exe`, readPkg, readDesc); got != "plain" {
		t.Fatalf("resolveSync(unknown pkg + plain) = %q, want plain", got)
	}
	if got, ok := lookup.cached("Unknown.Pkg!App", `C:\Apps\plain.exe`); !ok || got != "plain" {
		t.Fatalf("cached(unknown pkg + plain) = (%q, %v), want (plain, true)", got, ok)
	}
	if got := lookup.resolveSync("Unknown.Pkg!App", `C:\Apps\plain.exe`, readPkg, readDesc); got != "plain" || pkgCalls != 2 || descCalls != 2 {
		t.Fatalf("cached negative packaged lookup re-queried: got=%q pkgCalls=%d descCalls=%d", got, pkgCalls, descCalls)
	}

	// Unresolved packaged AUMID with no executable falls back to the AUMID itself.
	if got := lookup.resolveSync("Orphan.Pkg!App", "", readPkg, readDesc); got != "Orphan.Pkg!App" {
		t.Fatalf("resolveSync(orphan pkg) = %q, want Orphan.Pkg!App", got)
	}
}

func TestFrontmostNameLookupAsyncDeduplicationAndGen(t *testing.T) {
	lookup := newFrontmostNameLookup(8)
	var slowCalls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct {
		gen  uint64
		name string
	}, 2)

	readDesc := func(path string) string {
		if slowCalls.Add(1) == 1 {
			close(started)
		}
		<-release
		return "Resolved App"
	}
	onDone := func(gen uint64, name string) {
		done <- struct {
			gen  uint64
			name string
		}{gen: gen, name: name}
	}

	const path = `C:\Apps\slow.exe`
	if !lookup.startAsync(7, "", path, nil, readDesc, onDone) {
		t.Fatal("first startAsync did not launch")
	}
	<-started
	// Duplicate call while in flight must deduplicate instead of launching a second lookup.
	if lookup.startAsync(7, "", path, nil, readDesc, onDone) {
		t.Fatal("duplicate startAsync launched while lookup was in flight")
	}
	close(release)

	res := <-done
	if res.gen != 7 || res.name != "Resolved App" {
		t.Fatalf("async result = %+v, want {gen:7 name:Resolved App}", res)
	}
	if slowCalls.Load() != 1 {
		t.Fatalf("slowCalls = %d, want 1", slowCalls.Load())
	}
	if got, ok := lookup.cached("", path); !ok || got != "Resolved App" {
		t.Fatalf("cached after async = (%q, %v), want (Resolved App, true)", got, ok)
	}
}
