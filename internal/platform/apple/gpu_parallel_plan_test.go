package apple

import (
	"errors"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func testDepthPixelFormat(f driver.GPUTextureFormat) uint {
	switch f {
	case driver.GPUFormatDepth24Plus, driver.GPUFormatDepth32Float:
		return 252
	case driver.GPUFormatDepth24PlusStencil8:
		return 260
	default:
		return 0
	}
}

func TestParallelWorkersExceedsGOMAXPROCS(t *testing.T) {
	if got := parallelWorkers(0); got != 0 {
		t.Fatalf("parallelWorkers(0) = %d, want 0", got)
	}
	if got := parallelWorkers(1); got != 1 {
		t.Fatalf("parallelWorkers(1) = %d, want 1", got)
	}
	big := runtime.GOMAXPROCS(0)*8 + 64
	got := parallelWorkers(big)
	if got <= runtime.GOMAXPROCS(0) {
		t.Fatalf("parallelWorkers(%d) = %d, want > GOMAXPROCS(%d)", big, got, runtime.GOMAXPROCS(0))
	}
	if got >= big {
		t.Fatalf("parallelWorkers(%d) = %d, want capped below %d", big, got, big)
	}
}

func TestFramePipelineDepths(t *testing.T) {
	const (
		d32   uint = 252
		d32s8 uint = 260
	)
	existing := map[driver.GPUID]uint{
		1: d32,   // existing depth texture kept across frame
		2: d32,   // existing depth texture overwritten by CreateTexture(Depth24PlusStencil8)
		3: d32s8, // existing depth texture destroyed in frame
	}
	existingFn := func(id driver.GPUID) (uint, bool) {
		f, ok := existing[id]
		return f, ok
	}

	pipeDesc := &driver.GPUPipelineDesc{Label: "p"}
	ops := []driver.GPUResourceOp{
		// Same-frame textures
		{Kind: driver.GPUOpCreateTexture, ID: 10, Texture: &driver.GPUTextureDesc{Format: driver.GPUFormatDepth32Float}},
		{Kind: driver.GPUOpCreateTexture, ID: 11, Texture: &driver.GPUTextureDesc{Format: driver.GPUFormatDepth24Plus}}, // same Metal format as Depth32Float
		{Kind: driver.GPUOpCreateTexture, ID: 12, Texture: &driver.GPUTextureDesc{Format: driver.GPUFormatRGBA8Unorm}},
		{Kind: driver.GPUOpDestroyTexture, ID: 2},
		{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{Format: driver.GPUFormatDepth24PlusStencil8}},
		{Kind: driver.GPUOpDestroyTexture, ID: 3},
		// Pipelines
		{Kind: driver.GPUOpCreatePipeline, ID: 100, Pipeline: pipeDesc}, // overwritten below -> should get no depths
		{Kind: driver.GPUOpCreatePipeline, ID: 100, Pipeline: pipeDesc}, // surviving op for ID 100
		{Kind: driver.GPUOpCreatePipeline, ID: 101, Pipeline: pipeDesc}, // destroyed below -> should get no depths
		{Kind: driver.GPUOpDestroyPipeline, ID: 101},
		{Kind: driver.GPUOpCreatePipeline, ID: 102, Pipeline: pipeDesc},
	}

	passes := []driver.GPUPass{
		// Compute pass: ignored.
		{IsCompute: true, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 100}}},
		// Depth-only pass with same-frame Depth32Float texture -> d32.
		{DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 10}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 100}}},
		// Same-frame Depth24Plus texture maps to the same Metal format (d32) -> deduplicated.
		{DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 11}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 100}}},
		// Offscreen color pass with no depth -> 0 (must not inherit view depth).
		{ColorAttachments: []driver.GPUColorAttachment{{Texture: 12}}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 100}}},
		// Re-created texture 2 now has Depth24PlusStencil8 -> d32s8.
		{DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 2}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 100}}},
		// Destroyed texture 3 -> missing depth attachment, skipped.
		{DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 3}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 102}}},
		// Implicit view pass -> inherits viewDepth (d32).
		{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 102}}},
		// MRT pass containing surface (Texture: 0) -> inherits viewDepth (d32), deduplicated.
		{ColorAttachments: []driver.GPUColorAttachment{{Texture: 12}, {Texture: 0}}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 102}}},
		// Explicit view depth (DepthStencil.Texture == 0) -> viewDepth (d32), deduplicated.
		{DepthStencil: &driver.GPUDepthStencilAttachment{Texture: 0}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 102}}},
		// Destroyed pipeline 101 -> ignored.
		{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: 101}}},
	}

	create, depths := framePipelineDepths(ops, passes, d32, existingFn, testDepthPixelFormat)
	if len(create) != 4 {
		t.Fatalf("len(create) = %d, want 4", len(create))
	}
	want := [][]uint{
		nil,             // overwritten pipeline 100
		{d32, 0, d32s8}, // surviving pipeline 100
		nil,             // destroyed pipeline 101
		{d32},           // pipeline 102
	}
	for i := range want {
		if !slices.Equal(depths[i], want[i]) {
			t.Errorf("depths[%d] = %v, want %v", i, depths[i], want[i])
		}
	}
}

// TestSchedulePipelinesStartsEverySourceAtOnce proves that many duplicate
// pipelines sharing one shader source never starve distinct shader sources,
// even when the duplicates far exceed GOMAXPROCS and parallelWorkers.
func TestSchedulePipelinesStartsEverySourceAtOnce(t *testing.T) {
	duplicates := max(parallelWorkers(1000)*2, 100)
	items := make([]pipelineCompileItem, 0, duplicates+2)
	for range duplicates {
		items = append(items, pipelineCompileItem{vsSource: "srcA", depths: []uint{252}})
	}
	items = append(items,
		pipelineCompileItem{vsSource: "srcB", depths: []uint{252}},
		pipelineCompileItem{vsSource: "srcC", depths: []uint{252}},
	)

	var startedA, startedB, startedC atomic.Int32
	allStarted := make(chan struct{})
	var allStartedOnce sync.Once
	markStarted := func() {
		if startedA.Load() > 0 && startedB.Load() > 0 && startedC.Load() > 0 {
			allStartedOnce.Do(func() { close(allStarted) })
		}
	}

	var compiledCount atomic.Int32
	var releasedCount atomic.Int32
	stateBuilt := make([]atomic.Int32, len(items))

	done := make(chan struct{})
	go func() {
		defer close(done)
		schedulePipelines(
			items,
			func(fn func()) { fn() },
			func(source string, _ bool) (string, error) {
				compiledCount.Add(1)
				switch source {
				case "srcA":
					startedA.Add(1)
				case "srcB":
					startedB.Add(1)
				case "srcC":
					startedC.Add(1)
				}
				markStarted()
				// Every source blocks until ALL three sources have entered compileLib.
				// If srcB or srcC were starved behind duplicates of srcA, this would deadlock.
				select {
				case <-allStarted:
				case <-time.After(5 * time.Second):
					return "", errors.New("timed out waiting for all sources to start at once")
				}
				return "lib:" + source, nil
			},
			func(string) { releasedCount.Add(1) },
			func(i int, vsLib, fsLib string, vsErr, fsErr error) (string, bool) {
				if vsErr != nil || fsErr != nil {
					t.Errorf("pipeline %d unexpected error: vs=%v fs=%v", i, vsErr, fsErr)
					return "", false
				}
				if vsLib != fsLib {
					t.Errorf("pipeline %d vsLib=%q != fsLib=%q", i, vsLib, fsLib)
				}
				return vsLib, true
			},
			func(i int, _ string, _ int, _ uint) {
				stateBuilt[i].Add(1)
			},
		)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("schedulePipelines hung: distinct sources did not start concurrently")
	}
	if got := compiledCount.Load(); got != 3 {
		t.Fatalf("compileLib called %d times, want 3 (once per distinct source)", got)
	}
	if got := releasedCount.Load(); got != 3 {
		t.Fatalf("releaseLib called %d times, want 3", got)
	}
	for i := range stateBuilt {
		if got := stateBuilt[i].Load(); got != 1 {
			t.Errorf("pipeline %d state built %d times, want 1", i, got)
		}
	}
}

// TestSchedulePipelinesBuildsStatesRightAfterOwnLibrary proves that a pipeline's
// states start and complete as soon as its own library finishes, without waiting
// for slower libraries from other sources.
func TestSchedulePipelinesBuildsStatesRightAfterOwnLibrary(t *testing.T) {
	items := []pipelineCompileItem{
		{vsSource: "fastA", depths: []uint{0, 252}}, // 2 depth formats
		{vsSource: "fastA", depths: []uint{252}},    // 1 depth format sharing fastA
		{vsSource: "slowB", depths: []uint{252}},    // blocked library
	}

	releaseSlowB := make(chan struct{})
	slowBStarted := make(chan struct{})
	fastStatesDone := make(chan struct{})
	var fastStatesRemaining atomic.Int32
	fastStatesRemaining.Store(3) // 2 states for item 0 + 1 state for item 1
	var slowStateBuilt atomic.Int32

	done := make(chan struct{})
	go func() {
		defer close(done)
		schedulePipelines(
			items,
			func(fn func()) { fn() },
			func(source string, _ bool) (string, error) {
				if source == "slowB" {
					close(slowBStarted)
					<-releaseSlowB
				}
				return "lib:" + source, nil
			},
			nil,
			func(_ int, vsLib, _ string, vsErr, fsErr error) (string, bool) {
				return vsLib, vsErr == nil && fsErr == nil
			},
			func(i int, _ string, _ int, _ uint) {
				if i == 0 || i == 1 {
					if fastStatesRemaining.Add(-1) == 0 {
						close(fastStatesDone)
					}
				} else {
					slowStateBuilt.Add(1)
				}
			},
		)
	}()

	select {
	case <-slowBStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("slowB library did not start")
	}
	select {
	case <-fastStatesDone:
	case <-time.After(5 * time.Second):
		close(releaseSlowB)
		t.Fatal("fastA pipeline states waited for slowB library to finish")
	}
	if slowStateBuilt.Load() != 0 {
		t.Fatalf("slowB state built before slowB library finished")
	}

	close(releaseSlowB)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("schedulePipelines did not finish after releasing slowB")
	}
	if slowStateBuilt.Load() != 1 {
		t.Fatalf("slowB state built %d times, want 1", slowStateBuilt.Load())
	}
}

// TestSchedulePipelinesSeparateVertexFragmentSources proves that separate vertex
// and fragment sources start concurrently and build states as soon as both finish,
// without waiting for an unrelated slow library.
func TestSchedulePipelinesSeparateVertexFragmentSources(t *testing.T) {
	items := []pipelineCompileItem{
		{vsSource: "vsA", fsSource: "fsA", depths: []uint{252}},
		{vsSource: "slowB", depths: []uint{252}},
	}

	var vsStarted, fsStarted atomic.Bool
	bothStarted := make(chan struct{})
	var bothOnce sync.Once
	releaseSlowB := make(chan struct{})
	pipe0StateDone := make(chan struct{})

	done := make(chan struct{})
	go func() {
		defer close(done)
		schedulePipelines(
			items,
			func(fn func()) { fn() },
			func(source string, _ bool) (string, error) {
				switch source {
				case "vsA":
					vsStarted.Store(true)
					if fsStarted.Load() {
						bothOnce.Do(func() { close(bothStarted) })
					}
					select {
					case <-bothStarted:
					case <-time.After(5 * time.Second):
						return "", errors.New("fsA did not start concurrently with vsA")
					}
				case "fsA":
					fsStarted.Store(true)
					if vsStarted.Load() {
						bothOnce.Do(func() { close(bothStarted) })
					}
					select {
					case <-bothStarted:
					case <-time.After(5 * time.Second):
						return "", errors.New("vsA did not start concurrently with fsA")
					}
				case "slowB":
					<-releaseSlowB
				}
				return "lib:" + source, nil
			},
			nil,
			func(i int, vsLib, fsLib string, vsErr, fsErr error) (string, bool) {
				if vsErr != nil || fsErr != nil {
					t.Errorf("item %d unexpected error: vs=%v fs=%v", i, vsErr, fsErr)
					return "", false
				}
				return vsLib + "+" + fsLib, true
			},
			func(i int, p string, _ int, _ uint) {
				if i == 0 {
					if p != "lib:vsA+lib:fsA" {
						t.Errorf("item 0 pipeline = %q, want lib:vsA+lib:fsA", p)
					}
					close(pipe0StateDone)
				}
			},
		)
	}()

	select {
	case <-pipe0StateDone:
	case <-time.After(5 * time.Second):
		close(releaseSlowB)
		t.Fatal("separate-stage pipeline state waited for unrelated slowB library")
	}
	close(releaseSlowB)
	<-done
}

// TestSchedulePipelinesPreservesErrorsAndReleasesLibs checks error propagation
// for skipped items, failing shared libraries, failing fragment libraries, and
// failing buildPipeline, while ensuring every compiled library is released once.
func TestSchedulePipelinesPreservesErrorsAndReleasesLibs(t *testing.T) {
	errBadShared := errors.New("bad shared shader")
	errBadFrag := errors.New("bad frag shader")

	items := []pipelineCompileItem{
		{skip: true, depths: []uint{252}},
		{vsSource: "badShared", depths: []uint{252}},
		{vsSource: "badShared", depths: []uint{252}},
		{vsSource: "goodVS", fsSource: "badFS", depths: []uint{252}},
		{vsSource: "goodVS", depths: []uint{252}}, // buildPipeline rejects this one
		{vsSource: "goodVS", depths: []uint{0, 252}},
	}

	gotErrs := make([]error, len(items))
	stateCount := make([]atomic.Int32, len(items))
	var releasedMu sync.Mutex
	released := map[string]int{}

	schedulePipelines(
		items,
		func(fn func()) { fn() },
		func(source string, _ bool) (string, error) {
			switch source {
			case "badShared":
				return "", errBadShared
			case "badFS":
				return "", errBadFrag
			default:
				return "lib:" + source, nil
			}
		},
		func(lib string) {
			releasedMu.Lock()
			released[lib]++
			releasedMu.Unlock()
		},
		func(i int, vsLib, _ string, vsErr, fsErr error) (string, bool) {
			if vsErr != nil {
				gotErrs[i] = vsErr
				return "", false
			}
			if fsErr != nil {
				gotErrs[i] = fsErr
				return "", false
			}
			if i == 4 {
				return "", false
			}
			return vsLib, true
		},
		func(i int, _ string, _ int, _ uint) {
			stateCount[i].Add(1)
		},
	)

	if !errors.Is(gotErrs[1], errBadShared) || !errors.Is(gotErrs[2], errBadShared) {
		t.Errorf("shared bad shader errors = [%v, %v], want %v for both", gotErrs[1], gotErrs[2], errBadShared)
	}
	if !errors.Is(gotErrs[3], errBadFrag) {
		t.Errorf("bad fragment shader error = %v, want %v", gotErrs[3], errBadFrag)
	}
	for _, i := range []int{0, 1, 2, 3, 4} {
		if got := stateCount[i].Load(); got != 0 {
			t.Errorf("item %d built %d states, want 0", i, got)
		}
	}
	if got := stateCount[5].Load(); got != 2 {
		t.Errorf("item 5 built %d states, want 2", got)
	}
	if len(released) != 1 || released["lib:goodVS"] != 1 {
		t.Errorf("released libs = %v, want map[lib:goodVS:1]", released)
	}
}
