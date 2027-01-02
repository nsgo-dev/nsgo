//go:build darwin

package apple

import (
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// TestInParallelCallsEachOnce checks that every index is served exactly once, also with fewer calls than threads.
func TestInParallelCallsEachOnce(t *testing.T) {
	for _, n := range []int{0, 1, 3, 100} {
		calls := make([]atomic.Int32, n)
		inParallel(n, func(i int) { calls[i].Add(1) })
		for i := range calls {
			if got := calls[i].Load(); got != 1 {
				t.Errorf("of %d, call %d ran %d times", n, i, got)
			}
		}
	}
}

// TestLibraryAskedForAtOnceCompilesOnce checks that pipelines made at the same time from one source share one library, and that a source that does not compile fails for each of them instead of leaving one waiting.
func TestLibraryAskedForAtOnceCompilesOnce(t *testing.T) {
	dev, devGen := retainMetalDevice()
	if dev == 0 {
		t.Skip("no Metal device available")
	}
	defer dev.Send(selRelease)
	src := fmt.Sprintf("#include <metal_stdlib>\nusing namespace metal;\nkernel void noop(device ulong* out [[buffer(0)]]) { out[0] = %dul; }\n", time.Now().UnixNano())
	libs := make([]objc.ID, 8)
	errs := make([]error, 8)
	inParallel(len(libs), func(i int) { libs[i], errs[i] = gpuGetMetalLibrary(dev, devGen, src, false) })
	for i := range libs {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		if libs[i] != libs[0] {
			t.Errorf("request %d got a library of its own", i)
		}
		libs[i].Send(selRelease)
	}
	inParallel(len(libs), func(i int) { _, errs[i] = gpuGetMetalLibrary(dev, devGen, src+"broken", false) })
	for i, err := range errs {
		if err == nil {
			t.Errorf("request %d got a library from a source that does not compile", i)
		}
	}
	mtlLibCacheMu.Lock()
	defer mtlLibCacheMu.Unlock()
	if len(mtlLibBusy) > 0 {
		t.Errorf("%d libraries are still marked as being compiled", len(mtlLibBusy))
	}
}

// TestInParallelExceedsGOMAXPROCS verifies that inParallel runs more concurrent
// tasks than GOMAXPROCS so threads waiting in Metal or on <-busy do not starve
// additional tasks.
func TestInParallelExceedsGOMAXPROCS(t *testing.T) {
	n := runtime.GOMAXPROCS(0) + 2
	var active atomic.Int32
	allRunning := make(chan struct{})
	inParallel(n, func(_ int) {
		if int(active.Add(1)) == n {
			close(allRunning)
		}
		select {
		case <-allRunning:
		case <-time.After(5 * time.Second):
			t.Errorf("only %d of %d tasks ran concurrently", active.Load(), n)
		}
	})
}

func testSolidPipelineDesc(t *testing.T, label string, r, g, b float32, format driver.GPUTextureFormat) *driver.GPUPipelineDesc {
	t.Helper()
	prog, err := wgsl.CompilePipeline(fmt.Sprintf(`
@vertex fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	let x = select(-1.0, 1.0, (i & 1u) == 1u);
	let y = select(-1.0, 1.0, i >= 2u);
	return vec4<f32>(x, y, 0.5, 1.0);
}
@fragment fn fs() -> @location(0) vec4<f32> { return vec4<f32>(%f, %f, %f, 1.0); }
`, r, g, b))
	if err != nil {
		t.Fatal(err)
	}
	return &driver.GPUPipelineDesc{
		Label:     label,
		Vertex:    driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs"},
		Fragment:  driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs"},
		Primitive: driver.GPUPrimitiveState{Topology: driver.GPUTopologyTriangleStrip},
		Targets:   []driver.GPUColorTargetState{{Format: format}},
	}
}

// TestCompilePipelinesBuildsStatesForSameFrameDepthAndEarlierFrames checks that:
//  1. compilePipelines creates each new pipeline's Metal states immediately for
//     both view depth, no depth (offscreen), and depth textures created in the
//     same frame.
//  2. compileStates still builds states for pipelines created in earlier frames
//     when drawn with a new depth format.
func TestCompilePipelinesBuildsStatesForSameFrameDepthAndEarlierFrames(t *testing.T) {
	dev, devGen := retainMetalDevice()
	if dev == 0 {
		t.Skip("no Metal device available")
	}
	queue := dev.Send(sel("newCommandQueue"))
	if queue == 0 {
		dev.Send(selRelease)
		t.Skip("no Metal command queue available")
	}
	r := newGPURender(dev, devGen, 0, queue, driver.GPUViewConfig{DepthFormat: driver.GPUFormatDepth24Plus, SampleCount: 1}, driver.GPUFormatRGBA8Unorm, driver.GPUColorSpaceSRGB, nil)
	t.Cleanup(func() {
		unregisterGPURender(r)
		withPool(func() { r.releaseResources(true) })
	})
	withPool(func() {
		r.sizeSurface(8, 8)
	})

	sharedDesc := testSolidPipelineDesc(t, "shared-a", 1, 0, 0, driver.GPUFormatRGBA8Unorm)
	sharedDesc2 := *sharedDesc
	sharedDesc2.Label = "shared-b"
	distinctDesc := testSolidPipelineDesc(t, "distinct", 0, 1, 0, driver.GPUFormatRGBA8Unorm)

	const (
		offscreenColor driver.GPUID = 1
		sameFrameDepth driver.GPUID = 2
		stencilDepth   driver.GPUID = 3
		pipeA          driver.GPUID = 10
		pipeB          driver.GPUID = 11
		pipeC          driver.GPUID = 12
	)
	frame1 := driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: offscreenColor, Texture: &driver.GPUTextureDesc{Width: 8, Height: 8, Layers: 1, MipLevels: 1, SampleCount: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment}},
			{Kind: driver.GPUOpCreateTexture, ID: sameFrameDepth, Texture: &driver.GPUTextureDesc{Width: 8, Height: 8, Layers: 1, MipLevels: 1, SampleCount: 1, Format: driver.GPUFormatDepth24PlusStencil8, Usage: driver.GPUTextureRenderAttachment}},
			{Kind: driver.GPUOpCreatePipeline, ID: pipeA, Pipeline: sharedDesc},
			{Kind: driver.GPUOpCreatePipeline, ID: pipeB, Pipeline: &sharedDesc2},
			{Kind: driver.GPUOpCreatePipeline, ID: pipeC, Pipeline: distinctDesc},
		},
		Passes: []driver.GPUPass{
			// Offscreen color pass (depth = 0)
			{ColorAttachments: []driver.GPUColorAttachment{{Texture: offscreenColor}}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipeA}}},
			// Same-frame Depth24PlusStencil8 pass
			{ColorAttachments: []driver.GPUColorAttachment{{Texture: offscreenColor}}, DepthStencil: &driver.GPUDepthStencilAttachment{Texture: sameFrameDepth}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipeA}, {Kind: driver.GPUCmdSetPipeline, ID: pipeB}}},
			// View pass (view depth = Depth32Float)
			{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipeC}}},
		},
	}

	f1 := &frameRun{r: r, stagingCur: -1}
	withPool(func() {
		f1.compilePipelines(frame1.Ops, frame1.Passes)
	})

	// Before r.op and compileStates even run, every new pipeline must already have
	// the exact Metal render pipeline states for the frame's passes.
	checkStates := func(opIdx int, wantDepths ...uint) {
		t.Helper()
		c, ok := f1.compiled[&frame1.Ops[opIdx]]
		if !ok || c.err != nil || c.pipeline == nil {
			t.Fatalf("op %d compiled = %+v, ok=%v", opIdx, c, ok)
		}
		if len(c.pipeline.states) != len(wantDepths) {
			t.Fatalf("op %d compiled %d states (%v), want %v", opIdx, len(c.pipeline.states), c.pipeline.states, wantDepths)
		}
		for _, d := range wantDepths {
			if c.pipeline.states[d] == 0 {
				t.Errorf("op %d missing precompiled state for depth format %d", opIdx, d)
			}
		}
	}
	checkStates(2, 0, mtlPixelFormatDepth32FloatStencil) // pipeA: offscreen (0) + sameFrameDepth (260)
	checkStates(3, mtlPixelFormatDepth32FloatStencil)    // pipeB: sameFrameDepth (260)
	checkStates(4, mtlPixelFormatDepth32Float)           // pipeC: view depth (252)

	// Install frame1's resources into r.
	withPool(func() {
		for i := range frame1.Ops {
			r.op(f1, &frame1.Ops[i])
		}
		f1.compileStates(frame1.Passes)
	})

	// Frame 2 creates no new pipelines, but draws earlier-frame pipelines pipeB
	// and pipeC with a depth format neither has compiled yet (0 and 260).
	// compileStates must still compile them in parallel.
	frame2 := driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: stencilDepth, Texture: &driver.GPUTextureDesc{Width: 8, Height: 8, Layers: 1, MipLevels: 1, SampleCount: 1, Format: driver.GPUFormatDepth24PlusStencil8, Usage: driver.GPUTextureRenderAttachment}},
		},
		Passes: []driver.GPUPass{
			{ColorAttachments: []driver.GPUColorAttachment{{Texture: offscreenColor}}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipeB}}},
			{ColorAttachments: []driver.GPUColorAttachment{{Texture: offscreenColor}}, DepthStencil: &driver.GPUDepthStencilAttachment{Texture: stencilDepth}, Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: pipeC}}},
		},
	}
	f2 := &frameRun{r: r, stagingCur: -1}
	withPool(func() {
		f2.compilePipelines(frame2.Ops, frame2.Passes)
		for i := range frame2.Ops {
			r.op(f2, &frame2.Ops[i])
		}
		f2.compileStates(frame2.Passes)
	})
	if r.pipelines[pipeB].states[0] == 0 {
		t.Errorf("earlier-frame pipeB did not get state for depth 0 from compileStates")
	}
	if r.pipelines[pipeC].states[mtlPixelFormatDepth32FloatStencil] == 0 {
		t.Errorf("earlier-frame pipeC did not get state for depth %d from compileStates", mtlPixelFormatDepth32FloatStencil)
	}
}

// TestCompilePipelinesErrorReporting verifies that a pipeline whose shader or
// state fails to compile in a multi-pipeline frame reports the same error code
// and message as before without breaking valid sibling pipelines.
func TestCompilePipelinesErrorReporting(t *testing.T) {
	events := make(chan *driver.GPUEvent, 32)
	h, err := newGPUHeadless(driver.GPUViewConfig{DepthFormat: driver.GPUFormatDepth24Plus, SampleCount: 1}, 8, 8, func(ev *driver.GPUEvent) {
		events <- ev
	})
	if err != nil {
		t.Skip(err)
	}
	defer h.Release()

	goodDesc := testSolidPipelineDesc(t, "good", 0, 1, 0, driver.GPUFormatRGBA8Unorm)
	badStateDesc := *goodDesc
	badStateDesc.Label = "bad-state"
	badStateDesc.VertexBuffers = []driver.GPUVertexBufferLayout{{
		Stride: 16,
		Attributes: []driver.GPUVertexAttribute{{
			Location: 0,
			Format:   driver.GPUVertexFormat(99), // unknown vertex attribute format -> makeState error
		}},
	}}
	badShaderDesc := &driver.GPUPipelineDesc{
		Label: "bad-shader",
	}

	const (
		goodPipe      driver.GPUID = 1
		badShaderPipe driver.GPUID = 2
		badStatePipe  driver.GPUID = 3
	)
	h.Submit(driver.GPUFrame{
		Generation: h.Ready().Generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreatePipeline, ID: goodPipe, Pipeline: goodDesc},
			{Kind: driver.GPUOpCreatePipeline, ID: badShaderPipe, Pipeline: badShaderDesc},
			{Kind: driver.GPUOpCreatePipeline, ID: badStatePipe, Pipeline: &badStateDesc},
		},
		Passes: []driver.GPUPass{
			{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: goodPipe}, {Kind: driver.GPUCmdDraw, U0: 4}}},
			{Commands: []driver.GPUCommand{{Kind: driver.GPUCmdSetPipeline, ID: badStatePipe}, {Kind: driver.GPUCmdDraw, U0: 4}}},
		},
	})
	h.Wait()

	var sawShaderErr, sawStateErr bool
	for len(events) > 0 {
		ev := <-events
		if ev.Kind != driver.GPUEventError {
			continue
		}
		if ev.ErrorCode == driver.GPUErrorShaderCompile && strings.Contains(ev.Message, `"bad-shader"`) {
			sawShaderErr = true
		}
		if ev.ErrorCode == driver.GPUErrorInvalidDescriptor && strings.Contains(ev.Message, `Metal could not make pipeline "bad-state"'s state:`) {
			sawStateErr = true
		}
	}
	if !sawShaderErr {
		t.Error("expected GPUErrorShaderCompile for bad-shader")
	}
	if !sawStateErr {
		t.Error("expected GPUErrorInvalidDescriptor for bad-state")
	}
}
