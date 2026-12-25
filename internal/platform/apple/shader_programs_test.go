package apple

import (
	"slices"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMetalPipelinePoolLifecycleSharingSwapAndRecreate(t *testing.T) {
	var pool metalPipelinePool[uintptr, int]
	p1 := &driver.ShaderProgram{}
	p2 := &driver.ShaderProgram{}

	// Layer 1 acquires p1 on generation 1 -> triggers compile.
	e1, start, drop, hasDrop := pool.swap(nil, p1, 1, 101, nil)
	if !start || hasDrop || drop != 0 {
		t.Fatalf("first acquire: start=%v hasDrop=%v drop=%v", start, hasDrop, drop)
	}
	if pool.len() != 1 || pool.refsOf(p1) != 1 {
		t.Fatalf("pool len=%d refs=%d, want 1, 1", pool.len(), pool.refsOf(p1))
	}

	// Layer 2 acquires the same p1 while compiling -> shares entry, no second compile.
	e2, start, drop, hasDrop := pool.swap(nil, p1, 1, 102, nil)
	if start || hasDrop || e2 != e1 {
		t.Fatalf("second acquire: start=%v hasDrop=%v same=%v", start, hasDrop, e2 == e1)
	}
	if pool.refsOf(p1) != 2 {
		t.Fatalf("refs=%d, want 2", pool.refsOf(p1))
	}

	// Re-setting p1 on layer 1 is a no-op.
	e1Again, start, _, hasDrop := pool.swap(e1, p1, 1, 101, nil)
	if start || hasDrop || e1Again != e1 || pool.refsOf(p1) != 2 {
		t.Fatalf("idempotent set: start=%v hasDrop=%v same=%v refs=%d", start, hasDrop, e1Again == e1, pool.refsOf(p1))
	}

	// Compile finishes -> both layers notified, state becomes visible.
	waiting, drop, hasDrop := pool.complete(e1, 0xA1, 1)
	if hasDrop || drop != 0 || !slices.Equal(waiting, []int{101, 102}) {
		t.Fatalf("complete: waiting=%v drop=%x hasDrop=%v", waiting, drop, hasDrop)
	}
	if got := pool.state(e1); got != 0xA1 {
		t.Fatalf("state = %x, want 0xA1", got)
	}

	// Layer 1 swaps p1 -> p2: p1 stays alive (refs=1 for layer 2), p2 starts compile.
	e1Next, start, drop, hasDrop := pool.swap(e1, p2, 1, 101, nil)
	if !start || hasDrop || e1Next == e1 {
		t.Fatalf("swap p1->p2: start=%v hasDrop=%v", start, hasDrop)
	}
	if pool.refsOf(p1) != 1 || pool.refsOf(p2) != 1 || pool.len() != 2 {
		t.Fatalf("after swap: p1=%d p2=%d len=%d", pool.refsOf(p1), pool.refsOf(p2), pool.len())
	}

	// Layer 2 unmounts -> last reference to p1 drops, returning handle 0xA1 for release.
	drop, hasDrop = pool.release(e2, 102)
	if !hasDrop || drop != 0xA1 {
		t.Fatalf("release last ref of p1: drop=%x hasDrop=%v, want 0xA1, true", drop, hasDrop)
	}
	if pool.refsOf(p1) != 0 || pool.len() != 1 || pool.state(e1) != 0 {
		t.Fatalf("after p1 release: refs=%d len=%d state=%x", pool.refsOf(p1), pool.len(), pool.state(e1))
	}

	// Defensive double-release of e2 must not drop handle twice.
	if drop, hasDrop := pool.release(e2, 102); hasDrop || drop != 0 {
		t.Fatalf("double release returned drop=%x hasDrop=%v", drop, hasDrop)
	}

	// Re-creating p1 after release compiles fresh.
	e3, start, _, hasDrop := pool.swap(nil, p1, 1, 103, nil)
	if !start || hasDrop || e3 == e1 || pool.refsOf(p1) != 1 {
		t.Fatalf("recreate p1: start=%v hasDrop=%v same=%v refs=%d", start, hasDrop, e3 == e1, pool.refsOf(p1))
	}

	// Complete and release remaining entries.
	_, _, _ = pool.complete(e1Next, 0xB2, 1)
	_, _, _ = pool.complete(e3, 0xA2, 1)
	if d, ok := pool.release(e1Next, 101); !ok || d != 0xB2 {
		t.Fatalf("release p2: drop=%x ok=%v", d, ok)
	}
	if d, ok := pool.release(e3, 103); !ok || d != 0xA2 {
		t.Fatalf("release recreated p1: drop=%x ok=%v", d, ok)
	}
	if pool.len() != 0 {
		t.Fatalf("pool len=%d, want 0", pool.len())
	}
}

func TestMetalPipelinePoolReleaseWhileCompilingDropsHandleOnComplete(t *testing.T) {
	var pool metalPipelinePool[uintptr, int]
	p := &driver.ShaderProgram{}

	e, start, _, _ := pool.swap(nil, p, 1, 1, nil)
	if !start {
		t.Fatal("expected startCompile=true")
	}

	// View unmounts before async compilation completes.
	drop, hasDrop := pool.release(e, 1)
	if hasDrop || drop != 0 {
		t.Fatalf("release while compiling dropped %x", drop)
	}
	if pool.len() != 0 {
		t.Fatalf("pool len=%d, want 0 after unmount while compiling", pool.len())
	}

	// Async compile finishes later: must immediately return handle to release and wake nobody.
	waiting, drop, hasDrop := pool.complete(e, 0xDEAD, 1)
	if len(waiting) != 0 || !hasDrop || drop != 0xDEAD {
		t.Fatalf("complete after release: waiting=%v drop=%x hasDrop=%v, want [], 0xDEAD, true", waiting, drop, hasDrop)
	}
	if pool.state(e) != 0 || pool.len() != 0 {
		t.Fatalf("entry retained state=%x or remained in pool len=%d", pool.state(e), pool.len())
	}
}

func TestMetalPipelinePoolCompileFailureAndDeviceRotation(t *testing.T) {
	var pool metalPipelinePool[uintptr, int]
	bad := &driver.ShaderProgram{}
	good := &driver.ShaderProgram{}

	// Failed compile (handle == 0) cleans up without dropping a zero handle.
	eb, _, _, _ := pool.swap(nil, bad, 1, 1, nil)
	waiting, drop, hasDrop := pool.complete(eb, 0, 1)
	if hasDrop || drop != 0 || !slices.Equal(waiting, []int{1}) {
		t.Fatalf("failed complete: waiting=%v drop=%x hasDrop=%v", waiting, drop, hasDrop)
	}
	if drop, hasDrop := pool.release(eb, 1); hasDrop || drop != 0 || pool.len() != 0 {
		t.Fatalf("release failed entry: drop=%x hasDrop=%v len=%d", drop, hasDrop, pool.len())
	}

	// Device rotation: old entry detached from map, new layer compiles for gen 2,
	// and old layer still safely releases its gen-1 handle when it swaps/unmounts.
	eg1, _, _, _ := pool.swap(nil, good, 1, 10, nil)
	_, _, _ = pool.complete(eg1, 0x111, 1)
	pool.invalidate(2)
	if pool.len() != 0 {
		t.Fatalf("after invalidate(2), pool len=%d, want 0", pool.len())
	}
	if pool.state(eg1) != 0x111 {
		t.Fatalf("invalidate prematurely cleared live entry handle: %x", pool.state(eg1))
	}

	eg2, start, _, hasDrop := pool.swap(nil, good, 2, 20, nil)
	if !start || hasDrop || eg2 == eg1 {
		t.Fatalf("gen-2 acquire: start=%v hasDrop=%v same=%v", start, hasDrop, eg2 == eg1)
	}
	_, _, _ = pool.complete(eg2, 0x222, 2)

	// Old layer swaps onto gen 2 -> shares eg2 and releases gen-1 handle 0x111.
	eg1Swapped, start, drop, hasDrop := pool.swap(eg1, good, 2, 10, nil)
	if start || eg1Swapped != eg2 || !hasDrop || drop != 0x111 {
		t.Fatalf("old layer migrating to gen 2: start=%v same=%v drop=%x hasDrop=%v", start, eg1Swapped == eg2, drop, hasDrop)
	}
	if pool.refsOf(good) != 2 {
		t.Fatalf("gen-2 refs=%d, want 2", pool.refsOf(good))
	}
	if _, hasDrop := pool.release(eg2, 10); hasDrop {
		t.Fatal("released gen-2 handle while layer 20 still holds a reference")
	}
	if drop, hasDrop := pool.release(eg2, 20); !hasDrop || drop != 0x222 || pool.len() != 0 {
		t.Fatalf("final gen-2 release: drop=%x hasDrop=%v len=%d", drop, hasDrop, pool.len())
	}
}

func TestMetalPipelinePoolConcurrentAccess(t *testing.T) {
	var pool metalPipelinePool[uintptr, int]
	prog := &driver.ShaderProgram{}

	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for step := range 25 {
				gen := uint64(1 + step/10)
				e, start, _, _ := pool.swap(nil, prog, gen, id, nil)
				if start {
					_, _, _ = pool.complete(e, uintptr(id+step+1), gen)
				}
				_ = pool.state(e)
				_, _ = pool.release(e, id)
			}
		}(i + 1)
	}
	wg.Wait()
	if pool.len() != 0 {
		t.Fatalf("leaked %d entries after concurrent churn", pool.len())
	}
}
