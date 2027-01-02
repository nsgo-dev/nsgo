package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const preciseMathComputeWGSL = `
struct Params {
	zero: u32,
	pad0: u32,
	pad1: u32,
	pad2: u32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(1)
fn check_math(@builtin(global_invocation_id) gid: vec3<u32>) {
	let nan = bitcast<f32>(0x7fc00000u + params.zero);
	let inf = bitcast<f32>(0x7f800000u + params.zero);
	let inf_diff = inf - inf;
	// a = 1 + 2^-23, so a*a rounds to c = 1 + 2^-22 in IEEE-754 f32.
	// Separate rounding gives (a*a) - c == 0.0 and (a*a - a*a) == 0.0, whereas
	// FMA contraction produces fma(a, a, -c) == 2^-46 != 0.0 and breaks
	// watertight a*b - c*d sign symmetry.
	let a = bitcast<f32>(0x3f800001u + params.zero);
	let c = bitcast<f32>(0x3f800002u + params.zero);
	let diff = a * a - c;
	let sym = a * a - a * a;

	var nan_ne = 0u;
	if (nan != nan) {
		nan_ne = 1u;
	}
	var inf_ne = 0u;
	if (inf_diff != 0.0) {
		inf_ne = 1u;
	}
	var bit_nan = 0u;
	if ((bitcast<u32>(nan) & 0x7f800000u) == 0x7f800000u) {
		bit_nan = 1u;
	}
	out[0] = nan_ne;
	out[1] = inf_ne;
	out[2] = bit_nan;
	out[3] = bitcast<u32>(diff);
	out[4] = bitcast<u32>(sym);
}
`

const preciseMathRenderWGSL = `
struct Params {
	zero: u32,
	pad0: u32,
	pad1: u32,
	pad2: u32,
}

@group(0) @binding(0) var<uniform> params: Params;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var pos = array<vec2<f32>, 3>(
		vec2<f32>(-1.0, -1.0),
		vec2<f32>(3.0, -1.0),
		vec2<f32>(-1.0, 3.0),
	);
	return vec4<f32>(pos[vid], 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let nan = bitcast<f32>(0x7fc00000u + params.zero);
	let inf = bitcast<f32>(0x7f800000u + params.zero);
	let inf_diff = inf - inf;
	let a = bitcast<f32>(0x3f800001u + params.zero);
	let c = bitcast<f32>(0x3f800002u + params.zero);
	let diff = a * a - c;
	var r = 0.0;
	var g = 0.0;
	var b = 0.0;
	if (nan != nan) {
		r = 1.0;
	}
	if (inf_diff != 0.0) {
		g = 1.0;
	}
	if (bitcast<u32>(diff) == 0u) {
		b = 1.0;
	}
	return vec4<f32>(r, g, b, 1.0);
}
`

func runPreciseMathCompute(t *testing.T, ct computeTarget, mod *gpu.ShaderModule, precise bool) (*gpu.ComputePipeline, []uint32) {
	t.Helper()
	dev := ct.dev
	params, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageUniform,
		Data:  packUint32s(0, 0, 0, 0),
	})
	if err != nil {
		t.Fatalf("CreateBuffer params: %v", err)
	}
	out, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
		Size:  20,
	})
	if err != nil {
		t.Fatalf("CreateBuffer out: %v", err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: params},
		{Binding: 1, Buffer: out},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute:     gpu.ShaderStage{Module: mod, EntryPoint: "check_math"},
		Layouts:     []*gpu.BindGroupLayout{layout},
		PreciseMath: precise,
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline(PreciseMath=%v): %v", precise, err)
	}
	enc := dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, group)
	if err := pass.Dispatch(1, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	pass.End()
	ct.submit(t, enc)
	return pipe, ct.readUint32s(t, out, 5)
}

func TestComputePreciseMathNaNInfAndFMA(t *testing.T) {
	mod := gpu.MustCompileWGSL(preciseMathComputeWGSL)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		if !ct.dev.Features().PreciseMath {
			t.Errorf("%s: Features().PreciseMath = false, want true", ct.name)
		}
		// Create a fast-math pipeline first from the exact same shader module to ensure
		// backend library caches do not leak the fast-math library into the precise-math pipeline.
		fastPipe, fastGot := runPreciseMathCompute(t, ct, mod, false)
		precisePipe, got := runPreciseMathCompute(t, ct, mod, true)

		if fastPipe.CacheKey() == "" || precisePipe.CacheKey() == "" {
			t.Fatalf("expected non-empty compute cache keys, got fast=%q precise=%q", fastPipe.CacheKey(), precisePipe.CacheKey())
		}
		if fastPipe.CacheKey() == precisePipe.CacheKey() {
			t.Fatalf("fast-math and precise-math compute pipelines collided on cache key %q", fastPipe.CacheKey())
		}
		if fastGot[2] != 1 {
			t.Fatalf("fast-math bitcast NaN check = %d, want 1", fastGot[2])
		}
		if got[0] != 1 {
			t.Errorf("%s PreciseMath: nan != nan = %d, want 1", ct.name, got[0])
		}
		if got[1] != 1 {
			t.Errorf("%s PreciseMath: (inf - inf) != 0.0 = %d, want 1", ct.name, got[1])
		}
		if got[2] != 1 {
			t.Errorf("%s PreciseMath: bitcast NaN check = %d, want 1", ct.name, got[2])
		}
		if got[3] != 0 {
			t.Errorf("%s PreciseMath: bitcast(a*a - c) = 0x%08x, want 0 (unexpected FMA contraction)", ct.name, got[3])
		}
		if got[4] != 0 {
			t.Errorf("%s PreciseMath: bitcast(a*a - a*a) = 0x%08x, want 0 (unexpected FMA contraction)", ct.name, got[4])
		}
	})
}

func TestComputePreciseMathPipelineCacheIsolation(t *testing.T) {
	cacheDir := t.TempDir()
	mod := gpu.MustCompileWGSL(preciseMathComputeWGSL)

	runOnFreshHardware := func(t *testing.T, cache *gpu.PipelineCache) (fastKey, preciseKey string, preciseOut []uint32) {
		t.Helper()
		ct, ok := computeRendererTarget(t)
		if !ok {
			t.Skip("no hardware GPU that runs compute")
		}
		ct.dev.SetPipelineCache(cache)
		fp, _ := runPreciseMathCompute(t, ct, mod, false)
		pp, got := runPreciseMathCompute(t, ct, mod, true)
		return fp.CacheKey(), pp.CacheKey(), got
	}

	cache1, err := gpu.NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache launch 1: %v", err)
	}
	fastKey1, preciseKey1, got1 := runOnFreshHardware(t, cache1)
	if fastKey1 == preciseKey1 {
		t.Fatalf("fast and precise compute cache keys collided: %q", fastKey1)
	}
	if got1[0] != 1 || got1[1] != 1 || got1[2] != 1 || got1[3] != 0 || got1[4] != 0 {
		t.Fatalf("launch 1 PreciseMath output = %v, want [1 1 1 0 0]", got1)
	}

	// Second hardware device sharing the same on-disk PipelineCache must reuse the
	// matching binaries without mixing fast-math and precise-math cache entries.
	cache2, err := gpu.NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache launch 2: %v", err)
	}
	fastKey2, preciseKey2, got2 := runOnFreshHardware(t, cache2)
	if fastKey2 != fastKey1 || preciseKey2 != preciseKey1 {
		t.Fatalf("cache keys drifted across launches: fast (%q vs %q), precise (%q vs %q)", fastKey2, fastKey1, preciseKey2, preciseKey1)
	}
	if got2[0] != 1 || got2[1] != 1 || got2[2] != 1 || got2[3] != 0 || got2[4] != 0 {
		t.Fatalf("launch 2 PreciseMath output = %v, want [1 1 1 0 0]", got2)
	}
}

func TestRenderPipelinePreciseMath(t *testing.T) {
	mod := gpu.MustCompileWGSL(preciseMathRenderWGSL)
	forEachComputeTarget(t, 8, 8, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		params, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageUniform,
			Data:  packUint32s(0, 0, 0, 0),
		})
		if err != nil {
			t.Fatalf("CreateBuffer params: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: params},
		})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		// Compile fast-math render pipeline first from the same module to verify library cache separation.
		fastPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:      gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:    gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:     []*gpu.BindGroupLayout{layout},
			Targets:     []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			PreciseMath: false,
		})
		if err != nil {
			t.Fatalf("CreatePipeline(PreciseMath=false): %v", err)
		}
		precisePipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:      gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:    gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:     []*gpu.BindGroupLayout{layout},
			Targets:     []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
			PreciseMath: true,
		})
		if err != nil {
			t.Fatalf("CreatePipeline(PreciseMath=true): %v", err)
		}
		if fastPipe.CacheKey() == precisePipe.CacheKey() {
			t.Fatalf("render pipeline cache keys collided between PreciseMath=false and true: %q", fastPipe.CacheKey())
		}

		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x000000),
			}},
		})
		pass.SetPipeline(precisePipe)
		pass.SetBindGroup(0, group)
		pass.Draw(3, 0)
		pass.End()
		ct.submit(t, enc)

		img, err := ct.image()
		if err != nil {
			t.Fatalf("read image: %v", err)
		}
		c := img.RGBAAt(4, 4)
		if c.R < 250 || c.G < 250 || c.B < 250 {
			t.Fatalf("%s PreciseMath render pixel = %+v, want (255,255,255,255) [R=nan!=nan, G=inf-inf!=0, B=no-FMA]", ct.name, c)
		}
	})
}

func TestPipelineCacheKeyDistinguishesPreciseMath(t *testing.T) {
	cache := gpu.NewMemoryPipelineCache()
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	t.Cleanup(sr.Close)
	dev := sr.Device()
	gpu.TranslateLikeHardware(dev)
	dev.SetPipelineCache(cache)

	// Render pipeline keys and cache entries must distinguish PreciseMath.
	renderMod := gpu.MustCompileWGSL(preciseMathRenderWGSL)
	renderBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout render: %v", err)
	}
	renderBase := gpu.PipelineDesc{
		Label:    "precise-test-render",
		Vertex:   gpu.ShaderStage{Module: renderMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: renderMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{renderBGL},
		Targets:  []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
	}
	rFast, err := dev.CreatePipeline(nil, renderBase)
	if err != nil {
		t.Fatalf("CreatePipeline fast: %v", err)
	}
	renderPrecise := renderBase
	renderPrecise.PreciseMath = true
	rPrecise, err := dev.CreatePipeline(nil, renderPrecise)
	if err != nil {
		t.Fatalf("CreatePipeline precise: %v", err)
	}
	if rFast.CacheKey() == "" || rPrecise.CacheKey() == "" {
		t.Fatalf("expected non-empty render cache keys: fast=%q precise=%q", rFast.CacheKey(), rPrecise.CacheKey())
	}
	if rFast.CacheKey() == rPrecise.CacheKey() {
		t.Fatalf("render PipelineCacheKey collided for PreciseMath=false and true: %q", rFast.CacheKey())
	}
	if st := cache.CacheStats(); st.Misses != 2 || st.Entries != 2 {
		t.Fatalf("render cache stats = %+v, want Misses=2 Entries=2", st)
	}

	// Re-creating with PreciseMath=true hits the existing precise entry.
	rPrecise2, err := dev.CreatePipeline(nil, renderPrecise)
	if err != nil {
		t.Fatalf("CreatePipeline precise 2: %v", err)
	}
	if rPrecise2.CacheKey() != rPrecise.CacheKey() {
		t.Fatalf("precise render cache key drifted: %q vs %q", rPrecise2.CacheKey(), rPrecise.CacheKey())
	}
	if st := cache.CacheStats(); st.Hits != 1 || st.Misses != 2 {
		t.Fatalf("render cache stats after hit = %+v, want Hits=1 Misses=2", st)
	}

	// Compute pipeline keys must distinguish PreciseMath and stay deterministic.
	compMod := gpu.MustCompileWGSL(preciseMathComputeWGSL)
	compBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout compute: %v", err)
	}
	cFast, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:       "precise-test-compute",
		Compute:     gpu.ShaderStage{Module: compMod, EntryPoint: "check_math"},
		Layouts:     []*gpu.BindGroupLayout{compBGL},
		PreciseMath: false,
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline fast: %v", err)
	}
	cPrecise, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:       "precise-test-compute",
		Compute:     gpu.ShaderStage{Module: compMod, EntryPoint: "check_math"},
		Layouts:     []*gpu.BindGroupLayout{compBGL},
		PreciseMath: true,
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline precise: %v", err)
	}
	cPreciseDefaultEntry, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute:     gpu.ShaderStage{Module: compMod},
		Layouts:     []*gpu.BindGroupLayout{compBGL},
		PreciseMath: true,
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline precise default entry: %v", err)
	}
	if cFast.CacheKey() == "" || cPrecise.CacheKey() == "" {
		t.Fatalf("expected non-empty compute cache keys: fast=%q precise=%q", cFast.CacheKey(), cPrecise.CacheKey())
	}
	if cFast.CacheKey() == cPrecise.CacheKey() {
		t.Fatalf("compute CacheKey collided for PreciseMath=false and true: %q", cFast.CacheKey())
	}
	if cPrecise.CacheKey() != cPreciseDefaultEntry.CacheKey() {
		t.Fatalf("compute CacheKey differed for explicit vs default entry point: %q vs %q", cPrecise.CacheKey(), cPreciseDefaultEntry.CacheKey())
	}
	if cFast.CacheKey() == rFast.CacheKey() || cPrecise.CacheKey() == rPrecise.CacheKey() {
		t.Fatalf("compute and render cache keys collided")
	}
}

func TestRetainedPreciseMathComputePipelineRestoresKey(t *testing.T) {
	compMod := gpu.MustCompileWGSL(preciseMathComputeWGSL)
	var (
		pipe      *gpu.ComputePipeline
		keyBefore string
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return gpu.View(cx, gpu.ViewProps{
			TestID: "retained-precise",
			Style:  core.Style{Width: core.Pt(8), Height: core.Pt(8)},
			OnReady: func(d *gpu.Device) {
				if pipe != nil {
					return
				}
				bgl, err := d.CreateBindGroupLayout(cx, []gpu.BindGroupLayoutEntry{
					{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
					{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
				})
				if err != nil {
					t.Fatalf("CreateBindGroupLayout: %v", err)
				}
				pipe, err = d.CreateComputePipeline(cx, gpu.ComputePipelineDesc{
					Compute:     gpu.ShaderStage{Module: compMod, EntryPoint: "check_math"},
					Layouts:     []*gpu.BindGroupLayout{bgl},
					PreciseMath: true,
					Retained:    true,
				})
				if err != nil {
					t.Fatalf("CreateComputePipeline: %v", err)
				}
				keyBefore = pipe.CacheKey()
			},
		})
	}, nsgotest.Size(8, 8))

	app.Settle()
	if pipe == nil || keyBefore == "" {
		t.Fatal("expected retained compute pipeline with non-empty CacheKey")
	}
	app.TriggerGPUDeviceLost("id:retained-precise", nsgotest.GPULostReset, "reset")
	app.RestoreGPUDevice("id:retained-precise")
	app.Settle()
	if !pipe.Valid() {
		t.Fatal("retained compute pipeline not valid after restore")
	}
	if pipe.CacheKey() != keyBefore {
		t.Fatalf("retained compute pipeline CacheKey changed across restore: %q vs %q", pipe.CacheKey(), keyBefore)
	}
}
