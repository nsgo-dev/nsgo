package windows

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestD3DProgramPoolLifecycleSharingSwapDeviceLossAndRecreate(t *testing.T) {
	type fakeRes struct {
		id       string
		released bool
	}
	var freed []string
	pool := d3dProgramPool[*fakeRes]{
		release: func(r **fakeRes) {
			if *r == nil {
				return
			}
			if (*r).released {
				t.Errorf("double COM release for %s", (*r).id)
			}
			(*r).released = true
			freed = append(freed, (*r).id)
			*r = nil
		},
	}

	p1 := &driver.ShaderProgram{}
	p2 := &driver.ShaderProgram{}
	compiles := 0
	compile := func(tag string) func(*driver.ShaderProgram) (*fakeRes, bool) {
		return func(*driver.ShaderProgram) (*fakeRes, bool) {
			compiles++
			return &fakeRes{id: fmt.Sprintf("%s#%d", tag, compiles)}, true
		}
	}

	// View 1 and View 2 share p1 -> compiled once.
	e1 := pool.bind(nil, p1)
	e2 := pool.bind(nil, p1)
	if e1 != e2 || pool.refsOf(p1) != 2 || pool.len() != 1 {
		t.Fatalf("shared bind: same=%v refs=%d len=%d", e1 == e2, pool.refsOf(p1), pool.len())
	}
	// Re-binding same program on View 1 is a no-op.
	if got := pool.bind(e1, p1); got != e1 || pool.refsOf(p1) != 2 {
		t.Fatalf("idempotent bind: same=%v refs=%d", got == e1, pool.refsOf(p1))
	}

	r1, ok := pool.ensure(e1, 1, compile("p1"))
	if !ok || *r1 == nil || compiles != 1 {
		t.Fatalf("first ensure: ok=%v compiles=%d", ok, compiles)
	}
	r2, ok := pool.ensure(e2, 1, compile("p1"))
	if !ok || *r2 != *r1 || compiles != 1 {
		t.Fatalf("second ensure should reuse compiled program: ok=%v same=%v compiles=%d", ok, *r2 == *r1, compiles)
	}

	// View 1 swaps p1 -> p2: p1 stays compiled for View 2.
	e1 = pool.bind(e1, p2)
	if pool.refsOf(p1) != 1 || pool.refsOf(p2) != 1 || len(freed) != 0 {
		t.Fatalf("after swap: p1=%d p2=%d freed=%v", pool.refsOf(p1), pool.refsOf(p2), freed)
	}
	if _, ok := pool.ensure(e1, 1, compile("p2")); !ok || compiles != 2 {
		t.Fatalf("compile p2: ok=%v compiles=%d", ok, compiles)
	}

	// Device loss frees COM resources of active entries while keeping refs so
	// surviving views recompile cleanly on generation 2.
	pool.releaseResources()
	if pool.compiledCount() != 0 || pool.refsOf(p1) != 1 || pool.refsOf(p2) != 1 {
		t.Fatalf("after device loss: compiled=%d p1=%d p2=%d", pool.compiledCount(), pool.refsOf(p1), pool.refsOf(p2))
	}
	slices.Sort(freed)
	if !slices.Equal(freed, []string{"p1#1", "p2#2"}) {
		t.Fatalf("freed on device loss = %v, want [p1#1 p2#2]", freed)
	}

	// View 2 unmounts right after device loss (without redrawing): removes p1 without double-releasing.
	pool.unbind(e2)
	if pool.refsOf(p1) != 0 || pool.len() != 1 {
		t.Fatalf("after View 2 unmount: refs(p1)=%d len=%d", pool.refsOf(p1), pool.len())
	}

	// View 1 redraws on generation 2 -> recompiles p2 cleanly.
	if _, ok := pool.ensure(e1, 2, compile("p2")); !ok || compiles != 3 {
		t.Fatalf("recompile p2 on gen 2: ok=%v compiles=%d", ok, compiles)
	}

	// View 1 unmounts -> frees p2#3 and empties the pool.
	freed = nil
	pool.unbind(e1)
	if !slices.Equal(freed, []string{"p2#3"}) || pool.len() != 0 {
		t.Fatalf("final unmount: freed=%v len=%d", freed, pool.len())
	}
	// Defensive double-unbind must be a safe no-op.
	pool.unbind(e1)

	// Re-creating p1 after full release compiles fresh.
	e3 := pool.bind(nil, p1)
	if _, ok := pool.ensure(e3, 2, compile("p1")); !ok || compiles != 4 {
		t.Fatalf("recreate p1: ok=%v compiles=%d", ok, compiles)
	}
	freed = nil
	pool.unbind(e3)
	if !slices.Equal(freed, []string{"p1#4"}) || pool.len() != 0 {
		t.Fatalf("release recreated p1: freed=%v len=%d", freed, pool.len())
	}
}

func TestD3DProgramPoolCompileFailureReleasesPartialResources(t *testing.T) {
	type partialRes struct {
		vs, ps   bool
		released int
	}
	releases := 0
	pool := d3dProgramPool[partialRes]{
		release: func(r *partialRes) {
			if r.vs || r.ps {
				releases++
				r.vs, r.ps = false, false
			}
		},
	}

	bad := &driver.ShaderProgram{}
	e := pool.bind(nil, bad)
	calls := 0
	failCompile := func(*driver.ShaderProgram) (partialRes, bool) {
		calls++
		// Simulate vertex shader created before pixel shader failed.
		return partialRes{vs: true}, false
	}

	if _, ok := pool.ensure(e, 1, failCompile); ok {
		t.Fatal("expected compilation failure")
	}
	if releases != 1 || calls != 1 {
		t.Fatalf("releases=%d calls=%d, want 1, 1", releases, calls)
	}
	// Repeat draw in same generation does not spam D3DCompile.
	if _, ok := pool.ensure(e, 1, failCompile); ok || calls != 1 {
		t.Fatalf("failed entry retried in same gen: calls=%d", calls)
	}
	// Unmounting removes the failed entry cleanly.
	pool.unbind(e)
	if pool.len() != 0 {
		t.Fatalf("len=%d after unbinding failed program, want 0", pool.len())
	}
}

func TestD3DHLSLCacheBoundsEntries(t *testing.T) {
	c := newD3DHLSLCache()
	for i := range d3dHLSLCacheMaxEntries + 32 {
		src := fmt.Sprintf("float4 ps_%d() : SV_Target { return float4(1,0,0,1); }", i)
		bc, diag := c.GetOrCompile(src, "ps", "ps_5_0", 0, nil, func(string, string, string, uint32) ([]byte, string) {
			return []byte{byte(i)}, ""
		})
		if diag != "" || len(bc) != 1 {
			t.Fatalf("compile %d failed: diag=%q len=%d", i, diag, len(bc))
		}
		if c.Len() > d3dHLSLCacheMaxEntries {
			t.Fatalf("cache len = %d, want <= %d", c.Len(), d3dHLSLCacheMaxEntries)
		}
	}
	if c.Len() != d3dHLSLCacheMaxEntries {
		t.Fatalf("cache len = %d, want %d", c.Len(), d3dHLSLCacheMaxEntries)
	}
	c.Clear()
	if c.Len() != 0 {
		t.Fatalf("after Clear, len = %d, want 0", c.Len())
	}
}
