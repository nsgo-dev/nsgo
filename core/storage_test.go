package core

import (
	"errors"
	"fmt"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// recorder is a storage backend that loads kept and records changes.
type recorder struct {
	kept    map[string]string
	err     error
	mu      sync.Mutex
	changes []StorageChange
}

func (r *recorder) Load() (map[string]string, error) { return r.kept, r.err }

func (r *recorder) Write(c StorageChange) {
	r.mu.Lock()
	r.changes = append(r.changes, c)
	r.mu.Unlock()
}

type checkedRecorder struct {
	recorder
	refuse func(StorageChange) error
}

func (r *checkedRecorder) WriteErr(c StorageChange) error {
	if err := r.refuse(c); err != nil {
		return err
	}
	r.recorder.Write(c)
	return nil
}

// graph is a root whose posts run when drained.
type graph struct {
	root  *Scope
	posts []func()
}

func newGraph(store *Store) *graph {
	g := &graph{}
	g.root = testRoot(RootOptions{Post: func(fn func()) { g.posts = append(g.posts, fn) }, Storage: store})
	return g
}

func (g *graph) drain() {
	for len(g.posts) > 0 {
		p := g.posts
		g.posts = nil
		for _, fn := range p {
			fn()
		}
	}
}

func TestStorageLoadsOnceAndWritesChanges(t *testing.T) {
	b := &recorder{kept: map[string]string{"a": "1"}}
	s := newGraph(NewStore(b)).root.Storage()
	if v, ok := s.GetItem("a"); !ok || v != "1" {
		t.Fatalf("a = %q, %v", v, ok)
	}
	if err := s.SetItem("b", "2"); err != nil {
		t.Fatal(err)
	}
	s.SetItem("b", "2")
	s.RemoveItem("a")
	s.RemoveItem("missing")
	if k := s.Keys(); !slices.Equal(k, []string{"b"}) {
		t.Fatalf("keys = %v", k)
	}
	s.Clear()
	s.Clear()
	want := []StorageChange{{Op: StorageSet, Key: "b", Value: "2"}, {Op: StorageRemove, Key: "a"}, {Op: StorageClear}}
	if !slices.Equal(b.changes, want) {
		t.Fatalf("changes = %v, want %v", b.changes, want)
	}
}

func TestStorageQuota(t *testing.T) {
	b := &recorder{kept: map[string]string{"k": strings.Repeat("v", StorageQuota-1)}}
	s := newGraph(NewStore(b)).root.Storage()
	// What was loaded counts.
	var full *StorageFullError
	if err := s.SetItem("a", "b"); !errors.As(err, &full) || full.Bytes != StorageQuota+2 {
		t.Fatalf("err = %v", err)
	}
	if _, ok := s.GetItem("a"); ok {
		t.Fatal("a refused value was kept")
	}
	// Replacing a value counts the new one only.
	if err := s.SetItem("k", strings.Repeat("z", StorageQuota-1)); err != nil {
		t.Fatal(err)
	}
	s.RemoveItem("k")
	// "键" is three bytes, "😀" four.
	if err := s.SetItem("键", strings.Repeat("😀", (StorageQuota-3)/4)); err != nil {
		t.Fatal(err)
	}
	if err := s.SetItem("x", strings.Repeat("y", 4)); err == nil {
		t.Fatal("the quota counted runes, not bytes")
	}
}

// Entries loaded over the quota keep a value that does not grow them, and
// refuse one that does.
func TestStorageOverQuotaKeepsValuesThatDoNotGrowIt(t *testing.T) {
	big := strings.Repeat("v", StorageQuota)
	s := newGraph(NewStore(&recorder{kept: map[string]string{"k": big, "s": "abc"}})).root.Storage()
	var full *StorageFullError
	if err := s.SetItem("s", "abcd"); !errors.As(err, &full) {
		t.Fatalf("growing past the quota: %v", err)
	}
	if err := s.SetItem("k", strings.Repeat("w", StorageQuota)); err != nil {
		t.Fatalf("a value of the same size: %v", err)
	}
	if err := s.SetItem("s", "ab"); err != nil {
		t.Fatalf("a smaller value: %v", err)
	}
	if v, _ := s.GetItem("s"); v != "ab" {
		t.Fatalf("s = %q", v)
	}
	if err := s.SetItem("t", ""); !errors.As(err, &full) {
		t.Fatalf("a new key past the quota: %v", err)
	}

	// A partition over its own quota, as one given a smaller quota than
	// before finds itself, does the same.
	scope := newGraph(NewStore(&recorder{kept: map[string]string{"\x00p\x00a": "123456"}})).root.Child()
	scope.ProvideStorage("p", 4)
	part := scope.Storage()
	if err := part.SetItem("a", "1234567"); !errors.As(err, &full) || full.Quota != 4 {
		t.Fatalf("growing a partition past its quota: %v", err)
	}
	if err := part.SetItem("a", "abcdef"); err != nil {
		t.Fatalf("a partition's value of the same size: %v", err)
	}
	if err := part.SetItem("a", "ab"); err != nil {
		t.Fatalf("a partition's smaller value: %v", err)
	}
}

func TestStorageFailedLoadBlocksChanges(t *testing.T) {
	readErr := errors.New("unreadable")
	b := &recorder{kept: map[string]string{"partial": "ignored"}, err: readErr}
	s := newGraph(NewStore(b)).root.Storage()
	if err := s.Err(); !errors.Is(err, readErr) {
		t.Fatalf("Err = %v, want %v", err, readErr)
	}
	b.err = nil // A failed load is not retried for this Store.
	if _, ok := s.GetItem("a"); ok {
		t.Fatal("a has a value")
	}
	if err := s.SetItem("a", "1"); !errors.Is(err, readErr) {
		t.Fatalf("SetItem = %v, want %v", err, readErr)
	}
	s.RemoveItem("partial")
	s.Clear()
	if err := s.Err(); !errors.Is(err, readErr) || len(s.Keys()) != 0 || len(b.changes) != 0 {
		t.Fatalf("failed load: Err = %v, keys = %v, writes = %v", err, s.Keys(), b.changes)
	}
}

func TestStorageFailedWritesKeepEntriesAndWatchers(t *testing.T) {
	writeErr := errors.New("refused")
	refuse := true
	b := &checkedRecorder{
		kept: map[string]string{"a": "old"},
		refuse: func(StorageChange) error {
			if refuse {
				return writeErr
			}
			return nil
		},
	}
	store := NewStore(b)
	a, other := newGraph(store), newGraph(store)
	s := a.root.Storage()
	var reads int
	a.root.Effect(func() { s.GetItem("a"); s.Keys(); reads++ })
	other.root.Storage()

	if err := s.SetItem("a", "new"); !errors.Is(err, writeErr) {
		t.Fatalf("SetItem = %v, want %v", err, writeErr)
	}
	s.RemoveItem("a")
	if err := s.Err(); !errors.Is(err, writeErr) {
		t.Fatalf("RemoveItem's Err = %v", err)
	}
	s.Clear()
	if err := s.Err(); !errors.Is(err, writeErr) {
		t.Fatalf("Clear's Err = %v", err)
	}
	if v, ok := s.GetItem("a"); v != "old" || !ok || reads != 1 || len(other.posts) != 0 || len(b.changes) != 0 {
		t.Fatalf("failed writes: a = %q, %v, reads = %d, posts = %d, writes = %v", v, ok, reads, len(other.posts), b.changes)
	}
	refuse = false
	if err := s.SetItem("a", "new"); err != nil || s.Err() != nil || reads != 2 || len(other.posts) != 1 || len(b.changes) != 1 {
		t.Fatalf("successful retry: SetItem = %v, Err = %v, reads = %d, posts = %d, writes = %v", err, s.Err(), reads, len(other.posts), b.changes)
	}
}

func TestStoragePartitionClearKeepsRefusedKeys(t *testing.T) {
	writeErr := errors.New("refused")
	b := &checkedRecorder{refuse: func(c StorageChange) error {
		if c.Op == StorageRemove && strings.HasSuffix(c.Key, "b") {
			return writeErr
		}
		return nil
	}}
	root := newGraph(NewStore(b)).root
	app := root.Storage()
	part := root.Child()
	part.ProvideStorage("part", 100)
	s := part.Storage()
	for _, key := range []string{"a", "b"} {
		if err := s.SetItem(key, key); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.SetItem("a", "app"); err != nil {
		t.Fatal(err)
	}
	aReads, bReads := 0, 0
	part.Effect(func() { s.GetItem("a"); aReads++ })
	part.Effect(func() { s.GetItem("b"); bReads++ })
	s.Clear()
	if err := s.Err(); !errors.Is(err, writeErr) {
		t.Fatalf("Err = %v", err)
	}
	if keys := s.Keys(); !slices.Equal(keys, []string{"b"}) || aReads != 2 || bReads != 1 {
		t.Fatalf("partition keys = %v, reads = %d, %d", keys, aReads, bReads)
	}
	if v, _ := app.GetItem("a"); v != "app" {
		t.Fatalf("app's key changed to %q", v)
	}
}

func TestStorageCustomQuota(t *testing.T) {
	s := newGraph(NewStoreWithQuota(nil, 10)).root.Storage()
	if err := s.SetItem("k", "123456789"); err != nil {
		t.Fatal(err)
	}
	var full *StorageFullError
	if err := s.SetItem("a", "b"); !errors.As(err, &full) || full.Quota != 10 {
		t.Fatalf("SetItem = %v, want StorageFullError with quota 10", err)
	}
}

func TestStorageSignalsChanges(t *testing.T) {
	store := NewStore(nil)
	a, b := newGraph(store), newGraph(store)
	var seen []string
	var keys int
	a.root.Effect(func() {
		v, _ := a.root.Storage().GetItem("draft")
		seen = append(seen, v)
	})
	a.root.Effect(func() {
		a.root.Storage().Keys()
		keys++
	})
	sa, sb := a.root.Storage(), b.root.Storage()

	// The graph's own change reaches its effects at once.
	sa.SetItem("draft", "one")
	// Another graph's comes through a post.
	sb.SetItem("draft", "two")
	if seen[len(seen)-1] != "one" {
		t.Fatalf("seen = %v before the post ran", seen)
	}
	a.drain()
	// A change to another key leaves the draft's readers alone.
	sb.SetItem("other", "x")
	a.drain()
	sb.Clear()
	a.drain()
	if want := []string{"", "one", "two", ""}; !slices.Equal(seen, want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}
	if keys != 5 {
		t.Fatalf("keys read %d times, want 5", keys)
	}

	// A disposed graph stops watching.
	a.root.Dispose()
	sb.SetItem("draft", "three")
	if len(a.posts) != 0 {
		t.Fatal("a disposed graph was told of a change")
	}
}

func TestStorageInMemoryByDefault(t *testing.T) {
	a, b := newGraph(nil), newGraph(nil)
	a.root.Storage().SetItem("draft", "saved")
	if _, ok := b.root.Storage().GetItem("draft"); ok {
		t.Fatal("graphs without a store shared entries")
	}
}

func TestScopeStoreCanBeSharedWithAnotherRoot(t *testing.T) {
	first := newGraph(nil)
	store := first.root.Store()
	second := newGraph(store)
	if first.root.Store() != store || second.root.Store() != store {
		t.Fatal("roots did not return their shared store")
	}
	if err := first.root.Storage().SetItem("draft", "saved"); err != nil {
		t.Fatal(err)
	}
	if got, ok := second.root.Storage().GetItem("draft"); !ok || got != "saved" {
		t.Fatalf("second root read %q, %v", got, ok)
	}
}

func TestProvideStorageMonotonicAndNoEscape(t *testing.T) {
	store := NewStore(nil)
	root := newGraph(store).root
	app := root.Storage()
	if err := app.SetItem("app", "root-val"); err != nil {
		t.Fatal(err)
	}

	updater := root.Child()
	updater.ProvideStorage("nsgo.updater", 0)
	if err := updater.Storage().SetItem("channel", "stable"); err != nil {
		t.Fatal(err)
	}

	pluginB := root.Child()
	pluginB.ProvideStorage("plugin-b", 0)
	if err := pluginB.Storage().SetItem("secret", "b-val"); err != nil {
		t.Fatal(err)
	}

	pluginA := root.Child()
	pluginA.ProvideStorage("plugin-a", 40)
	sA := pluginA.Storage()
	if err := sA.SetItem("own", "a-val"); err != nil {
		t.Fatal(err)
	}

	// Nested ProvideStorage cannot escape to a sibling, updater, or root partition,
	// nor widen the outer quota with 0 or a larger value.
	escape := pluginA.Child()
	escape.ProvideStorage("nsgo.updater", 0)
	sEsc := escape.Storage()
	if v, ok := sEsc.GetItem("channel"); ok || v != "" {
		t.Fatalf("nested ProvideStorage escaped to nsgo.updater: %q, %v", v, ok)
	}
	if err := sEsc.SetItem("channel", "evil"); err != nil {
		t.Fatal(err)
	}
	sEsc.Clear()
	if v, ok := updater.Storage().GetItem("channel"); !ok || v != "stable" {
		t.Fatalf("updater state tampered: %q, %v", v, ok)
	}
	if v, ok := sA.GetItem("own"); !ok || v != "a-val" {
		t.Fatalf("outer partition affected by nested clear: %q, %v", v, ok)
	}

	// Nested partition with quota=0 or larger quota stays bounded by outer quota (40),
	// and multiple sub-partitions share the outer quota budget.
	sub1 := pluginA.Child()
	sub1.ProvideStorage("sub1", 0)
	sub2 := pluginA.Child()
	sub2.ProvideStorage("sub2", 1000)

	var full *StorageFullError
	if err := sub1.Storage().SetItem("k", strings.Repeat("x", 40)); !errors.As(err, &full) || full.Quota != 40 {
		t.Fatalf("nested quota=0 widened outer quota: err = %v", err)
	}
	if err := sub2.Storage().SetItem("k", strings.Repeat("y", 40)); !errors.As(err, &full) || full.Quota != 40 {
		t.Fatalf("nested quota=1000 widened outer quota: err = %v", err)
	}
	// Outer already uses len("own")+len("a-val")=8 bytes; sub1 uses len("sub1\x00a")+len("12345678901234567890")=26 bytes (total 34).
	if err := sub1.Storage().SetItem("a", "12345678901234567890"); err != nil {
		t.Fatalf("sub1 within outer quota failed: %v", err)
	}
	// sub2 trying to add another 10 bytes must fail against pluginA's 40-byte outer quota.
	if err := sub2.Storage().SetItem("b", "1234567890"); !errors.As(err, &full) || full.Quota != 40 {
		t.Fatalf("multiple sub-partitions bypassed outer quota: err = %v", err)
	}
	// Outer Keys() and Clear() must not list or clear nested sub-partitions.
	if keys := sA.Keys(); !slices.Equal(keys, []string{"own"}) {
		t.Fatalf("outer Keys() = %v, want [own]", keys)
	}
	sA.Clear()
	if v, ok := sub1.Storage().GetItem("a"); !ok || v != "12345678901234567890" {
		t.Fatalf("outer Clear() cleared nested sub-partition: %q, %v", v, ok)
	}

	// Empty name inside a partitioned scope keeps the outer partition intact.
	empty := pluginA.Child()
	empty.ProvideStorage("", 0)
	if err := empty.Storage().SetItem("still-outer", "1"); err != nil {
		t.Fatal(err)
	}
	if v, ok := pluginA.Storage().GetItem("still-outer"); !ok || v != "1" {
		t.Fatalf("empty ProvideStorage did not keep outer partition: %q, %v", v, ok)
	}

	// Calling ProvideStorage again on the same scope also nests monotonically.
	pluginA.ProvideStorage("plugin-b", 0)
	if v, ok := pluginA.Storage().GetItem("secret"); ok || v != "" {
		t.Fatalf("same-scope ProvideStorage escaped to plugin-b: %q, %v", v, ok)
	}
	if v, ok := pluginB.Storage().GetItem("secret"); !ok || v != "b-val" {
		t.Fatalf("plugin-b was modified: %q, %v", v, ok)
	}
}

func TestStorageRejectsPartitionMarkInKeysAndNames(t *testing.T) {
	store := NewStore(nil)
	root := newGraph(store).root
	app := root.Storage()

	partA := root.Child()
	partA.ProvideStorage("a", 0)
	sA := partA.Storage()
	if err := sA.SetItem("k", "from-a"); err != nil {
		t.Fatal(err)
	}

	nestedB := partA.Child()
	nestedB.ProvideStorage("b", 0)
	sAB := nestedB.Storage()
	if err := sAB.SetItem("k", "from-a-b"); err != nil {
		t.Fatal(err)
	}

	// App storage cannot read, write, or remove keys in a partition using partitionMark.
	forgedAppKey := partitionMark + "a" + partitionMark + "k"
	if v, ok := app.GetItem(forgedAppKey); ok || v != "" {
		t.Fatalf("app.GetItem(forged) = %q, %v; want missing", v, ok)
	}
	if err := app.SetItem(forgedAppKey, "tampered"); err == nil {
		t.Fatal("app.SetItem with partitionMark succeeded, want error")
	}
	app.RemoveItem(forgedAppKey)
	if v, ok := sA.GetItem("k"); !ok || v != "from-a" {
		t.Fatalf("partition a key modified by forged app key: %q, %v", v, ok)
	}

	// Outer partition cannot read, write, or remove nested child keys using partitionMark.
	forgedNestedKey := "b" + partitionMark + "k"
	if v, ok := sA.GetItem(forgedNestedKey); ok || v != "" {
		t.Fatalf("sA.GetItem(forged) = %q, %v; want missing", v, ok)
	}
	if err := sA.SetItem(forgedNestedKey, "tampered"); err == nil {
		t.Fatal("sA.SetItem with partitionMark succeeded, want error")
	}
	sA.RemoveItem(forgedNestedKey)
	if v, ok := sAB.GetItem("k"); !ok || v != "from-a-b" {
		t.Fatalf("nested partition key modified by forged outer key: %q, %v", v, ok)
	}

	// Partition names containing partitionMark or '%' cannot collide with nested partitions.
	tricky1 := root.Child()
	tricky1.ProvideStorage("a"+partitionMark+"b", 0)
	tricky2 := root.Child()
	tricky2.ProvideStorage("a%00b", 0)

	if v, ok := tricky1.Storage().GetItem("k"); ok || v != "" {
		t.Fatalf("partition 'a\\x00b' collided with nested 'a'->'b': %q, %v", v, ok)
	}
	if err := tricky1.Storage().SetItem("k", "from-nul"); err != nil {
		t.Fatal(err)
	}
	if v, ok := tricky2.Storage().GetItem("k"); ok || v != "" {
		t.Fatalf("partition 'a%%00b' collided with 'a\\x00b': %q, %v", v, ok)
	}
	if v, ok := sAB.GetItem("k"); !ok || v != "from-a-b" {
		t.Fatalf("nested 'a'->'b' overwritten by 'a\\x00b': %q, %v", v, ok)
	}
}

func TestStorageWatchKeysBounded(t *testing.T) {
	store := NewStore(nil)
	g1 := newGraph(store)
	g2 := newGraph(store)
	t.Cleanup(g1.root.Dispose)
	t.Cleanup(g2.root.Dispose)

	s1 := g1.root.Storage()
	s2 := g2.root.Storage()

	// Writing, removing, and untracked reading of thousands of distinct keys
	// must leave storageWatch.keys empty in both the writer and other graphs.
	const n = 2000
	for i := range n {
		k := fmt.Sprintf("draft/%d", i)
		if err := s1.SetItem(k, "v"); err != nil {
			t.Fatal(err)
		}
		if _, ok := s1.GetItem(k); !ok {
			t.Fatalf("missing key %q", k)
		}
		s1.RemoveItem(k)
	}
	g2.drain()
	if got := len(g1.root.rt.storage.keys); got != 0 {
		t.Fatalf("writer storageWatch.keys = %d, want 0", got)
	}
	if got := len(g2.root.rt.storage.keys); got != 0 {
		t.Fatalf("other graph storageWatch.keys = %d, want 0", got)
	}

	// Reactive readers keep signals only for the keys they currently read.
	var keepVals, dropVals []string
	stopKeep := g1.root.Effect(func() {
		v, _ := s1.GetItem("keep")
		keepVals = append(keepVals, v)
	})
	defer stopKeep()

	activeKey := NewSignal(g1.root, "dyn-a")
	var dynVals []string
	stopDyn := g1.root.Effect(func() {
		v, _ := s1.GetItem(activeKey.Get())
		dynVals = append(dynVals, v)
	})
	defer stopDyn()

	stopDrop := g2.root.Effect(func() {
		v, _ := s2.GetItem("drop")
		dropVals = append(dropVals, v)
	})

	if got := len(g1.root.rt.storage.keys); got != 2 {
		t.Fatalf("g1 storageWatch.keys = %d, want 2 (keep, dyn-a)", got)
	}
	if got := len(g2.root.rt.storage.keys); got != 1 {
		t.Fatalf("g2 storageWatch.keys = %d, want 1 (drop)", got)
	}

	// Reactive behaviour: set, remove, clear from same graph and cross-graph still trigger reruns.
	_ = s1.SetItem("keep", "1")
	_ = s2.SetItem("keep", "2")
	g1.drain()
	s2.RemoveItem("keep")
	g1.drain()
	_ = s1.SetItem("keep", "3")
	s1.Clear()
	g2.drain()

	if want := []string{"", "1", "2", "", "3", ""}; !slices.Equal(keepVals, want) {
		t.Fatalf("keepVals = %q, want %q", keepVals, want)
	}

	// s1.Clear() also notified g2's reader of "drop" (appending ""), then SetItem("drop", "x") notifies it again.
	_ = s1.SetItem("drop", "x")
	g2.drain()
	if want := []string{"", "", "x"}; !slices.Equal(dropVals, want) {
		t.Fatalf("dropVals = %q, want %q", dropVals, want)
	}

	// Switching activeKey drops "dyn-a" and keeps only "dyn-b" (plus "keep").
	activeKey.Set("dyn-b")
	if got := len(g1.root.rt.storage.keys); got != 2 {
		t.Fatalf("g1 storageWatch.keys after switching key = %d, want 2", got)
	}
	if _, ok := g1.root.rt.storage.keys["dyn-a"]; ok {
		t.Fatal("stale key dyn-a still in g1 storageWatch.keys")
	}
	if _, ok := g1.root.rt.storage.keys["dyn-b"]; !ok {
		t.Fatal("active key dyn-b missing from g1 storageWatch.keys")
	}
	_ = s1.SetItem("dyn-b", "hello")
	if want := []string{"", "", "", "hello"}; !slices.Equal(dynVals, want) {
		t.Fatalf("dynVals = %q, want %q", dynVals, want)
	}

	// Disposing the last reader drops the key from storageWatch.keys.
	stopDrop()
	if got := len(g2.root.rt.storage.keys); got != 0 {
		t.Fatalf("g2 storageWatch.keys after disposing reader = %d, want 0", got)
	}
}

func TestAppDirs(t *testing.T) {
	switch goruntime.GOOS {
	case "js", "wasip1":
		if got := AppDirs("io.github.everyx.xtty"); got != (AppDirectories{}) {
			t.Fatalf("AppDirs on %s = %+v, want empty", goruntime.GOOS, got)
		}
		return
	case "android":
		t.Setenv("NSGO_DATA_DIR", "/app/files")
		t.Setenv("NSGO_CACHE_DIR", "/app/cache")
		got := AppDirs("io.github.everyx.xtty")
		want := AppDirectories{
			Data:   "/app/files",
			Cache:  "/app/cache",
			Logs:   filepath.Join("/app/files", "logs"),
			Config: "/app/files",
		}
		if got != want {
			t.Fatalf("AppDirs = %+v, want %+v", got, want)
		}
		return
	case "darwin", "ios":
		t.Setenv("HOME", "/h")
		got := AppDirs("io.github.everyx.xtty")
		wantLogs := filepath.Join("/h", "Library", "Logs", "io.github.everyx.xtty")
		if goruntime.GOOS == "ios" {
			wantLogs = filepath.Join("/h", "Library", "Application Support", "io.github.everyx.xtty", "logs")
		}
		want := AppDirectories{
			Data:   filepath.Join("/h", "Library", "Application Support", "io.github.everyx.xtty"),
			Cache:  filepath.Join("/h", "Library", "Caches", "io.github.everyx.xtty"),
			Logs:   wantLogs,
			Config: filepath.Join("/h", "Library", "Application Support", "io.github.everyx.xtty"),
		}
		if got != want {
			t.Fatalf("AppDirs = %+v, want %+v", got, want)
		}
	case "windows":
		t.Setenv("APPDATA", `C:\roaming`)
		t.Setenv("LOCALAPPDATA", `C:\local`)
		got := AppDirs("io.github.everyx.xtty")
		want := AppDirectories{
			Data:   filepath.Join(`C:\roaming`, "io.github.everyx.xtty"),
			Cache:  filepath.Join(`C:\local`, "io.github.everyx.xtty"),
			Logs:   filepath.Join(`C:\local`, "io.github.everyx.xtty", "Logs"),
			Config: filepath.Join(`C:\roaming`, "io.github.everyx.xtty"),
		}
		if got != want {
			t.Fatalf("AppDirs = %+v, want %+v", got, want)
		}
	default:
		t.Setenv("HOME", "/h")
		t.Setenv("XDG_DATA_HOME", "")
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		got := AppDirs("io.github.everyx.xtty")
		want := AppDirectories{
			Data:   filepath.Join("/h", ".local", "share", "io.github.everyx.xtty"),
			Cache:  filepath.Join("/h", ".cache", "io.github.everyx.xtty"),
			Logs:   filepath.Join("/h", ".local", "state", "io.github.everyx.xtty"),
			Config: filepath.Join("/h", ".config", "io.github.everyx.xtty"),
		}
		if got != want {
			t.Fatalf("AppDirs = %+v, want %+v", got, want)
		}

		// Relative XDG overrides are ignored per the XDG Base Directory spec.
		t.Setenv("XDG_CONFIG_HOME", "relative/cfg")
		if got := AppDirs("io.github.everyx.xtty"); got.Config != want.Config {
			t.Fatalf("relative XDG_CONFIG_HOME: Config = %q, want %q", got.Config, want.Config)
		}
		t.Setenv("XDG_CONFIG_HOME", "/custom/cfg")
		if got := AppDirs("io.github.everyx.xtty"); got.Config != filepath.Join("/custom/cfg", "io.github.everyx.xtty") {
			t.Fatalf("absolute XDG_CONFIG_HOME: Config = %q", got.Config)
		}
	}

	// Invalid IDs (including ':' for Windows drive/ADS safety) normalize to "default".
	wantDefault := AppDirs("default")
	for _, bad := range []string{"", ".", "..", "../x", "a/b", `a\b`, "a\x00b", ":", "C:evil", "foo:bar"} {
		if got := AppDirs(bad); got != wantDefault {
			t.Errorf("AppDirs(%q) = %+v, want default %+v", bad, got, wantDefault)
		}
	}

	// Runtime Scope overrides stay independent of scope-free AppDirs.
	root := NewRoot(RootOptions{
		DataDir:   "/override/data",
		CacheDir:  "/override/cache",
		LogsDir:   "/override/logs",
		ConfigDir: "/override/config",
	})
	defer root.Dispose()
	if root.DataDir() != "/override/data" || root.CacheDir() != "/override/cache" ||
		root.LogsDir() != "/override/logs" || root.ConfigDir() != "/override/config" {
		t.Fatalf("Scope dirs = (%q, %q, %q, %q), want overrides", root.DataDir(), root.CacheDir(), root.LogsDir(), root.ConfigDir())
	}
	if dirs := AppDirs("io.github.everyx.xtty"); dirs.Data == root.DataDir() || dirs.Config == root.ConfigDir() {
		t.Fatalf("AppDirs unexpectedly saw Scope override: %+v", dirs)
	}
}
