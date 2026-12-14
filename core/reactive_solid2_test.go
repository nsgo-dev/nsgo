package core

import (
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// assertGraphLinksConsistent verifies back-index integrity and duplicate-freedom
// between every computation's sources and every source's subscribers list.
func assertGraphLinksConsistent(t *testing.T, comps []*computation, srcs []source) {
	t.Helper()
	for _, c := range comps {
		seen := make(map[source]bool, len(c.sources))
		for i, link := range c.sources {
			if seen[link.src] {
				t.Fatalf("duplicate source %T in computation.sources at index %d", link.src, i)
			}
			seen[link.src] = true
			subs := link.src.readers()
			if link.at < 0 || link.at >= len(subs.list) {
				t.Fatalf("sourceLink[%d].at = %d out of bounds (len=%d)", i, link.at, len(subs.list))
			}
			rl := subs.list[link.at]
			if rl.c != c || rl.at != i {
				t.Fatalf("back-index mismatch: sources[%d] -> subs[%d] = {%p, %d}, want {%p, %d}",
					i, link.at, rl.c, rl.at, c, i)
			}
		}
	}
	for _, src := range srcs {
		subs := src.readers()
		for j, rl := range subs.list {
			if rl.c == nil {
				t.Fatalf("nil computation in subs.list[%d]", j)
			}
			if rl.at < 0 || rl.at >= len(rl.c.sources) {
				t.Fatalf("readerLink[%d].at = %d out of bounds (len=%d)", j, rl.at, len(rl.c.sources))
			}
			sl := rl.c.sources[rl.at]
			if sl.src != src || sl.at != j {
				t.Fatalf("forward-index mismatch: subs[%d] -> sources[%d] = {%T, %d}, want {%T, %d}",
					j, rl.at, sl.src, sl.at, src, j)
			}
		}
	}
}

func TestSolid2LinkReuseSteadyRerunAndDedup(t *testing.T) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	shared := NewSignal(root, 100)
	tick := NewSignal(root, 0)
	extra := NewSignal(root, 7)

	// Attach 50 readers to shared first, then attach the ticking computation in the middle,
	// then attach 50 more readers so any unlink+relink would visibly move it to the tail.
	var comps []*computation
	for range 50 {
		comps = append(comps, root.renderEffect(func() { _ = shared.Get() }))
	}

	runs := 0
	var got int
	target := root.renderEffect(func() {
		runs++
		// Repeated reads of the same signal within one run must deduplicate in O(1).
		got = shared.Get() + tick.Get() + tick.Get() + extra.Get() + shared.Get()
	})
	comps = append(comps, target)

	for range 50 {
		comps = append(comps, root.renderEffect(func() { _ = shared.Get() }))
	}

	if runs != 1 || got != 207 {
		t.Fatalf("initial runs=%d got=%d, want 1, 207", runs, got)
	}
	if len(target.sources) != 3 {
		t.Fatalf("len(target.sources) = %d, want 3 (deduplicated)", len(target.sources))
	}
	assertGraphLinksConsistent(t, comps, []source{shared, tick, extra})

	// Snapshot shared's subscriber order and target's exact slot.
	origOrder := make([]*computation, len(shared.subs.list))
	for i, r := range shared.subs.list {
		origOrder[i] = r.c
	}
	origSlot := target.sources[0].at

	for i := 1; i <= 10; i++ {
		tick.Set(i)
		if target.sources[0].at != origSlot {
			t.Fatalf("iteration %d: target moved in shared.subs from %d to %d (churn occurred)",
				i, origSlot, target.sources[0].at)
		}
		for j, r := range shared.subs.list {
			if r.c != origOrder[j] {
				t.Fatalf("iteration %d: shared.subs[%d] changed (churn occurred)", i, j)
			}
		}
	}
	if runs != 11 || got != 227 {
		t.Fatalf("after 10 ticks: runs=%d got=%d, want 11, 227", runs, got)
	}
	assertGraphLinksConsistent(t, comps, []source{shared, tick, extra})
}

func TestSolid2LinkReuseReorderAddDrop(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	s1 := NewSignal(root, 1)
	s2 := NewSignal(root, 2)
	s3 := NewSignal(root, 3)
	s4 := NewSignal(root, 4)
	mode := NewSignal(root, 0)

	runs := 0
	var last int
	c := root.renderEffect(func() {
		runs++
		switch mode.Get() {
		case 0:
			last = s1.Get() + s2.Get() + s3.Get()
		case 1:
			// Reorder existing dependencies.
			last = s3.Get() + s1.Get() + s2.Get()
		case 2:
			// Add s4 in front, keep s3 and s1, drop s2.
			last = s4.Get() + s3.Get() + s1.Get()
		case 3:
			// Drop s3 and s1, keep only s4.
			last = s4.Get()
		case 4:
			// Write to a previously-read signal s4 before dropping it: must NOT cause a spurious rerun.
			s4.Set(40)
			last = s1.Get() + s2.Get()
		}
	})
	srcs := []source{mode, s1, s2, s3, s4}

	if runs != 1 || last != 6 {
		t.Fatalf("mode 0: runs=%d last=%d, want 1, 6", runs, last)
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)

	// Mode 1: reorder.
	mode.Set(1)
	if runs != 2 || last != 6 || len(c.sources) != 4 {
		t.Fatalf("mode 1: runs=%d last=%d sources=%d", runs, last, len(c.sources))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)

	// Mode 2: add s4, drop s2.
	mode.Set(2)
	if runs != 3 || last != 8 || len(s2.subs.list) != 0 || len(s4.subs.list) != 1 {
		t.Fatalf("mode 2: runs=%d last=%d s2subs=%d s4subs=%d", runs, last, len(s2.subs.list), len(s4.subs.list))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)
	// Updating dropped s2 must not trigger c.
	s2.Set(20)
	if runs != 3 {
		t.Fatalf("dropped s2 triggered rerun: runs=%d, want 3", runs)
	}

	// Mode 3: keep only mode + s4.
	mode.Set(3)
	if runs != 4 || last != 4 || len(c.sources) != 2 || len(s1.subs.list) != 0 || len(s3.subs.list) != 0 {
		t.Fatalf("mode 3: runs=%d last=%d sources=%d s1subs=%d s3subs=%d",
			runs, last, len(c.sources), len(s1.subs.list), len(s3.subs.list))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)

	// Mode 4: writes to previously-read s4 and drops it without reading s4.
	mode.Set(4)
	if runs != 5 || last != 21 || len(s4.subs.list) != 0 {
		t.Fatalf("mode 4: runs=%d last=%d s4subs=%d, want 5, 21, 0", runs, last, len(s4.subs.list))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)
}

func TestSolid2PanicDuringRerunUnlinksUnusedTail(t *testing.T) {
	var reported []error
	root := testRoot(RootOptions{Report: func(err error) { reported = append(reported, err) }})
	defer root.Dispose()

	s1 := NewSignal(root, 0)
	s2 := NewSignal(root, 10)
	s3 := NewSignal(root, 20)
	shouldPanic := false

	runs := 0
	c := root.renderEffect(func() {
		runs++
		_ = s1.Get()
		if shouldPanic {
			panic("boom mid-run")
		}
		_ = s2.Get() + s3.Get()
	})
	srcs := []source{s1, s2, s3}

	if runs != 1 || len(c.sources) != 3 {
		t.Fatalf("initial: runs=%d sources=%d", runs, len(c.sources))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)

	shouldPanic = true
	s1.Set(1)
	if len(reported) != 1 {
		t.Fatalf("reported errors = %d, want 1", len(reported))
	}
	if len(c.sources) != 1 || len(s1.subs.list) != 1 || len(s2.subs.list) != 0 || len(s3.subs.list) != 0 {
		t.Fatalf("after panic: sources=%d s1=%d s2=%d s3=%d, want 1, 1, 0, 0",
			len(c.sources), len(s1.subs.list), len(s2.subs.list), len(s3.subs.list))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)

	// Unused tail signals must no longer trigger the computation.
	s2.Set(11)
	s3.Set(21)
	if runs != 2 {
		t.Fatalf("unused tail signal triggered rerun: runs=%d, want 2", runs)
	}

	// Recovery on next run re-links s2 and s3 cleanly.
	shouldPanic = false
	s1.Set(2)
	if runs != 3 || len(c.sources) != 3 || len(s2.subs.list) != 1 || len(s3.subs.list) != 1 {
		t.Fatalf("after recovery: runs=%d sources=%d s2=%d s3=%d",
			runs, len(c.sources), len(s2.subs.list), len(s3.subs.list))
	}
	assertGraphLinksConsistent(t, []*computation{c}, srcs)
}

func TestSolid2NestedMemoInsideOuterComputationAndLastObsCleanup(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()

	s1 := NewSignal(root, 1)
	s2 := NewSignal(root, 2)
	s3 := NewSignal(root, 3)

	memoRuns := 0
	m := NewMemo(root, func() int {
		memoRuns++
		return s1.Get() + s2.Get()
	})

	outerRuns := 0
	var out int
	outer := root.renderEffect(func() {
		outerRuns++
		// Read s1 BEFORE nested memo run (which also reads s1 and overwrites s1.subs.lastObs),
		// then read s1 AGAIN AFTER the memo returns. Must not duplicate s1 in outer.sources!
		a := s1.Get()
		b := m.Get()
		c := s1.Get()
		d := s3.Get()
		out = a + b + c + d
	})
	srcs := []source{s1, s2, s3, m}

	if outerRuns != 1 || memoRuns != 1 || out != 1+3+1+3 {
		t.Fatalf("initial: outerRuns=%d memoRuns=%d out=%d", outerRuns, memoRuns, out)
	}
	// outer should have exactly 3 unique sources: s1, m, s3.
	if len(outer.sources) != 3 {
		t.Fatalf("len(outer.sources) = %d, want 3 (s1, m, s3)", len(outer.sources))
	}
	assertGraphLinksConsistent(t, []*computation{outer, m.c}, srcs)

	s1.Set(10)
	if outerRuns != 2 || memoRuns != 2 || out != 10+12+10+3 {
		t.Fatalf("after s1=10: outerRuns=%d memoRuns=%d out=%d", outerRuns, memoRuns, out)
	}
	if len(outer.sources) != 3 {
		t.Fatalf("after s1=10: len(outer.sources) = %d, want 3", len(outer.sources))
	}
	assertGraphLinksConsistent(t, []*computation{outer, m.c}, srcs)

	s2.Set(20)
	if outerRuns != 3 || memoRuns != 3 || out != 10+30+10+3 {
		t.Fatalf("after s2=20: outerRuns=%d memoRuns=%d out=%d", outerRuns, memoRuns, out)
	}
	assertGraphLinksConsistent(t, []*computation{outer, m.c}, srcs)

	// Disposing outer must clear lastObs when it was the last observer, never retaining it.
	outer.Dispose()
	if s3.subs.lastObs != nil {
		t.Fatalf("s3.subs.lastObs = %p after last subscriber disposed, want nil", s3.subs.lastObs)
	}
	if m.c.subs.lastObs != nil {
		t.Fatalf("m.c.subs.lastObs = %p after last subscriber disposed, want nil", m.c.subs.lastObs)
	}
	if s1.subs.lastObs == outer {
		t.Fatalf("s1.subs.lastObs still retains disposed outer computation")
	}
}

func TestSolid2StaticRenderEffectAutoPruning(t *testing.T) {
	t.Run("zero-dep static renderEffect is pruned and Dispose is safe", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()
		parent := root.Child()
		ran := 0
		c := parent.renderEffect(func() { ran++ })
		if ran != 1 {
			t.Fatalf("ran = %d, want 1", ran)
		}
		if !c.Disposed() {
			t.Fatal("static 0-dep renderEffect was not marked disposed")
		}
		if c.parent != nil {
			t.Fatal("pruned renderEffect still retains parent pointer")
		}
		if parent.first != nil || parent.last != nil {
			t.Fatal("pruned renderEffect was not detached from parent scope")
		}
		// Calling Dispose on a pruned renderEffect must be a safe no-op.
		c.Dispose()
		parent.Dispose()
	})

	t.Run("renderEffect with cleanup is not pruned", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()
		parent := root.Child()
		cleaned := 0
		c := parent.renderEffect(func() {
			parent.Cleanup(func() { cleaned++ })
		})
		if c.Disposed() {
			t.Fatal("renderEffect with cleanup was pruned")
		}
		if parent.first != &c.Scope {
			t.Fatal("renderEffect with cleanup was detached from parent")
		}
		parent.Dispose()
		if cleaned != 1 {
			t.Fatalf("cleaned = %d, want 1", cleaned)
		}
	})

	t.Run("renderEffect with child scope is not pruned", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()
		parent := root.Child()
		var child *Scope
		c := parent.renderEffect(func() {
			child = parent.Child()
		})
		if c.Disposed() || child.Disposed() {
			t.Fatal("renderEffect with child scope was pruned")
		}
		parent.Dispose()
		if !child.Disposed() {
			t.Fatal("child scope was not disposed with parent")
		}
	})

	t.Run("renderEffect with timer is not pruned", func(t *testing.T) {
		clk := NewManualClock(time.Unix(0, 0))
		r := testRoot(RootOptions{Clock: clk, Post: func(fn func()) { fn() }})
		defer r.Dispose()
		parent := r.Child()
		fired := 0
		c := parent.renderEffect(func() {
			parent.AfterFunc(time.Second, func() { fired++ })
		})
		if c.Disposed() {
			t.Fatal("renderEffect with pending timer was pruned")
		}
		parent.Dispose()
		clk.Advance(2 * time.Second)
		if fired != 0 {
			t.Fatalf("timer fired %d times after parent dispose, want 0", fired)
		}
	})

	t.Run("renderEffect with devtools forgets pruned scope", func(t *testing.T) {
		prev := devtools.Enabled
		devtools.Enabled = true
		defer func() { devtools.Enabled = prev }()

		r := testRoot(RootOptions{})
		defer r.Dispose()
		parent := r.Child()
		c := parent.renderEffect(func() {})
		if !c.Disposed() {
			t.Fatal("static renderEffect was not pruned under DevTools")
		}
		if _, ok := r.rt.dev.comps[c]; ok {
			t.Fatal("DevTools still holds pruned static renderEffect in comps")
		}
	})

	t.Run("nested static and reactive renderEffects do not alias spareComp", func(t *testing.T) {
		r := testRoot(RootOptions{})
		defer r.Dispose()
		parent := r.Child()
		sig := NewSignal(parent, 1)

		// Warm spareComp first.
		parent.renderEffect(func() {})
		if r.rt.spareComp == nil {
			t.Fatal("spareComp was not populated after static renderEffect")
		}

		var innerStatic, innerReactive *computation
		var got int
		outer := parent.renderEffect(func() {
			innerStatic = parent.renderEffect(func() {})
			innerReactive = parent.renderEffect(func() {
				got = sig.Get()
			})
		})
		if outer.Disposed() {
			t.Fatal("outer renderEffect owning reactive child was pruned")
		}
		if !innerStatic.Disposed() {
			t.Fatal("nested static renderEffect was not pruned")
		}
		if innerReactive.Disposed() {
			t.Fatal("nested reactive renderEffect was pruned")
		}
		if outer == innerReactive {
			t.Fatal("outer and innerReactive aliased the same computation")
		}
		if got != 1 {
			t.Fatalf("got = %d, want 1", got)
		}
		sig.Set(9)
		if got != 9 {
			t.Fatalf("after sig.Set(9): got = %d, want 9", got)
		}
		parent.Dispose()
		if !outer.Disposed() || !innerReactive.Disposed() {
			t.Fatal("disposing parent did not dispose outer and innerReactive")
		}
	})

	t.Run("static renderEffect reuses spareComp with zero allocations", func(t *testing.T) {
		r := NewRoot(RootOptions{})
		defer r.Dispose()
		parent := r.Child()
		var sink int
		fn := func() { sink++ }
		// Warm spareComp.
		parent.renderEffect(fn)
		allocs := testing.AllocsPerRun(100, func() {
			c := parent.renderEffect(fn)
			if c != prunedComp {
				t.Fatal("expected prunedComp sentinel")
			}
		})
		if allocs != 0 {
			t.Fatalf("static renderEffect allocs = %v, want 0", allocs)
		}
		if sink == 0 {
			t.Fatal("fn did not run")
		}
	})

	t.Run("renderEffect with stopped timer is pruned without recycling", func(t *testing.T) {
		clk := NewManualClock(time.Unix(0, 0))
		r := testRoot(RootOptions{Clock: clk, Post: func(fn func()) { fn() }})
		defer r.Dispose()
		parent := r.Child()
		c := parent.renderEffect(func() {
			stop := parent.AfterFunc(time.Second, func() {})
			stop()
		})
		if !c.Disposed() {
			t.Fatal("renderEffect with stopped timer was not pruned")
		}
		if c == prunedComp {
			t.Fatal("renderEffect that armed a timer should not recycle into spareComp")
		}
	})
}

func TestSolid2StructSizesAndLazyAsync(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 && unsafe.Sizeof(compCausal{}) == 0 {
		if got := unsafe.Sizeof(Scope{}); got > 184 {
			t.Fatalf("unsafe.Sizeof(Scope{}) = %d, want <= 184", got)
		}
		if got := unsafe.Sizeof(computation{}); got > 256 {
			t.Fatalf("unsafe.Sizeof(computation{}) = %d, want <= 256", got)
		}
	}
	root := testRoot(RootOptions{})
	defer root.Dispose()
	s := NewSignal(root, 1)
	m := NewMemo(root, func() int { return s.Get() + 1 })
	var got int
	c := root.renderEffect(func() { got = m.Get() })
	if got != 2 {
		t.Fatalf("got = %d, want 2", got)
	}
	if m.c.async != nil || c.async != nil {
		t.Fatal("synchronous memo or renderEffect allocated compAsync")
	}
}

func TestSolid2LazyMemoAndUnobservedAutoSleep(t *testing.T) {
	t.Run("lazy evaluation on first Get and GetUntracked", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()

		s := NewSignal(root, 5)
		runs := 0
		m := NewMemo(root, func() int {
			runs++
			return s.Get() * 2
		})
		funcRuns := 0
		mf := NewMemoFunc(root, func() []int {
			funcRuns++
			return []int{s.Get()}
		}, slices.Equal)

		if runs != 0 || funcRuns != 0 {
			t.Fatalf("memos ran eagerly on creation: runs=%d funcRuns=%d", runs, funcRuns)
		}
		if len(s.subs.list) != 0 {
			t.Fatalf("lazy memos subscribed before first read: len(s.subs)=%d", len(s.subs.list))
		}

		// Writes before first read must not evaluate the memo.
		s.Set(6)
		s.Set(7)
		if runs != 0 || funcRuns != 0 {
			t.Fatalf("memos ran on upstream writes before first read: runs=%d funcRuns=%d", runs, funcRuns)
		}

		// First GetUntracked evaluates once and caches clean value.
		if got := m.GetUntracked(); got != 14 {
			t.Fatalf("m.GetUntracked() = %d, want 14", got)
		}
		if runs != 1 {
			t.Fatalf("runs = %d, want 1", runs)
		}
		// Second GetUntracked with no upstream write hits clean cache in O(1).
		if got := m.GetUntracked(); got != 14 || runs != 1 {
			t.Fatalf("second GetUntracked: got=%d runs=%d, want 14, 1", got, runs)
		}

		// First Get inside effect evaluates NewMemoFunc once and tracks updates.
		var seen [][]int
		root.Effect(func() {
			seen = append(seen, mf.Get())
		})
		if funcRuns != 1 || len(seen) != 1 || !slices.Equal(seen[0], []int{7}) {
			t.Fatalf("mf initial: funcRuns=%d seen=%v", funcRuns, seen)
		}
		s.Set(8)
		if funcRuns != 2 || len(seen) != 2 || !slices.Equal(seen[1], []int{8}) {
			t.Fatalf("mf after s=8: funcRuns=%d seen=%v", funcRuns, seen)
		}
	})

	t.Run("diamond deduplication with lazy memos", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()

		s := NewSignal(root, 1)
		aRuns, bRuns, joinRuns, effRuns := 0, 0, 0, 0
		mA := NewMemo(root, func() int { aRuns++; return s.Get() + 10 })
		mB := NewMemo(root, func() int { bRuns++; return s.Get() * 2 })
		mJoin := NewMemo(root, func() int { joinRuns++; return mA.Get() + mB.Get() })

		if aRuns != 0 || bRuns != 0 || joinRuns != 0 {
			t.Fatalf("lazy diamond ran eagerly: %d %d %d", aRuns, bRuns, joinRuns)
		}

		var got int
		root.Effect(func() {
			effRuns++
			got = mJoin.Get()
		})
		if aRuns != 1 || bRuns != 1 || joinRuns != 1 || effRuns != 1 || got != 13 {
			t.Fatalf("initial diamond: runs=(%d,%d,%d,%d) got=%d", aRuns, bRuns, joinRuns, effRuns, got)
		}

		s.Set(2)
		if aRuns != 2 || bRuns != 2 || joinRuns != 2 || effRuns != 2 || got != 16 {
			t.Fatalf("after s=2: runs=(%d,%d,%d,%d) got=%d", aRuns, bRuns, joinRuns, effRuns, got)
		}
	})

	t.Run("unobserved auto-sleep and wake-up", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()

		s := NewSignal(root, 1)
		runs := 0
		m := NewMemo(root, func() int {
			runs++
			return s.Get() * 10
		})

		// Read once: subscribes to s.
		if got := m.GetUntracked(); got != 10 || len(s.subs.list) != 1 {
			t.Fatalf("after first read: got=%d subs=%d", got, len(s.subs.list))
		}

		// Upstream write while unobserved puts m to sleep (unlinks from s, marks dirty).
		s.Set(2)
		if len(s.subs.list) != 0 || len(m.c.sources) != 0 || runs != 1 {
			t.Fatalf("after unobserved write: s.subs=%d m.sources=%d runs=%d, want 0, 0, 1",
				len(s.subs.list), len(m.c.sources), runs)
		}

		// Subsequent writes cost zero and do not re-run m.
		for i := 3; i <= 50; i++ {
			s.Set(i)
		}
		if len(s.subs.list) != 0 || runs != 1 {
			t.Fatalf("after 50 sleeping writes: s.subs=%d runs=%d, want 0, 1", len(s.subs.list), runs)
		}

		// Next read wakes m up, recomputes latest value, and re-subscribes.
		if got := m.GetUntracked(); got != 500 || runs != 2 || len(s.subs.list) != 1 {
			t.Fatalf("after wake-up: got=%d runs=%d s.subs=%d, want 500, 2, 1", got, runs, len(s.subs.list))
		}
		// Clean hit while no writes occur.
		if got := m.GetUntracked(); got != 500 || runs != 2 {
			t.Fatalf("cached after wake-up: got=%d runs=%d, want 500, 2", got, runs)
		}
	})

	t.Run("cascading auto-sleep with mixed live subscribers is safe during notify", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()

		s := NewSignal(root, 1)
		mUnobs1 := NewMemo(root, func() int { return s.Get() + 1 })
		mChainA := NewMemo(root, func() int { return s.Get() + 2 })
		mChainB := NewMemo(root, func() int { return mChainA.Get() + 3 })
		mDiamond := NewMemo(root, func() int { return s.Get() + mChainA.Get() })
		mUnobs2 := NewMemo(root, func() int { return s.Get() + 4 })

		// Prime all unobserved memos so they subscribe to s and mChainA.
		_ = mUnobs1.GetUntracked()
		_ = mChainB.GetUntracked()
		_ = mDiamond.GetUntracked()
		_ = mUnobs2.GetUntracked()

		// Also subscribe a live effect in the middle/end of s.subs.list.
		var liveVal int
		liveRuns := 0
		root.Effect(func() {
			liveRuns++
			liveVal = s.Get()
		})

		if len(s.subs.list) != 5 {
			t.Fatalf("primed s.subs = %d, want 5", len(s.subs.list))
		}

		// Single write must sleep all unobserved memos (including chain & diamond)
		// without skipping the live effect or panicking on swap-remove.
		s.Set(42)
		if liveRuns != 2 || liveVal != 42 {
			t.Fatalf("live effect: runs=%d val=%d, want 2, 42", liveRuns, liveVal)
		}
		if len(s.subs.list) != 1 {
			t.Fatalf("after cascading sleep: len(s.subs.list) = %d, want 1 (live effect only)", len(s.subs.list))
		}
		if len(mChainA.c.subs.list) != 0 {
			t.Fatalf("after cascading sleep: len(mChainA.subs) = %d, want 0", len(mChainA.c.subs.list))
		}

		// All sleeping memos still produce fresh values when read again.
		if mUnobs1.GetUntracked() != 43 || mChainB.GetUntracked() != 47 ||
			mDiamond.GetUntracked() != 86 || mUnobs2.GetUntracked() != 46 {
			t.Fatalf("woken memos returned stale values: %d %d %d %d",
				mUnobs1.GetUntracked(), mChainB.GetUntracked(), mDiamond.GetUntracked(), mUnobs2.GetUntracked())
		}
	})

	t.Run("unobserved memo owning a cleanup does not auto-sleep", func(t *testing.T) {
		root := testRoot(RootOptions{})
		defer root.Dispose()

		s := NewSignal(root, 1)
		cleaned := 0
		m := NewMemo(root, func() int {
			v := s.Get()
			root.Cleanup(func() { cleaned++ })
			return v
		})
		if m.GetUntracked() != 1 || len(s.subs.list) != 1 {
			t.Fatalf("initial: got=%d subs=%d", m.GetUntracked(), len(s.subs.list))
		}
		s.Set(2)
		// Because m owns a cleanup, it stays linked rather than sleeping.
		if len(s.subs.list) != 1 {
			t.Fatalf("memo with cleanup slept unexpectedly: len(s.subs) = %d, want 1", len(s.subs.list))
		}
		if got := m.GetUntracked(); got != 2 || cleaned != 1 {
			t.Fatalf("rerun: got=%d cleaned=%d, want 2, 1", got, cleaned)
		}
	})
}
