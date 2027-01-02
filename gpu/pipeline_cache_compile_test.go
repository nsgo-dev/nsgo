//go:build !nsgo_noshader

package gpu

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestTranslateShaderModuleAndArtifacts(t *testing.T) {
	if _, err := TranslateShaderModule(nil); err == nil {
		t.Fatal("TranslateShaderModule(nil) = nil, want error")
	}

	renderMod := MustCompileWGSL(`
struct Uniforms {
	mvp: mat4x4<f32>,
};
@group(0) @binding(0) var<uniform> u: Uniforms;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
};

@vertex
fn vs_main(@location(0) pos: vec3<f32>, @location(1) color: vec4<f32>) -> VSOut {
	var out: VSOut;
	out.pos = u.mvp * vec4<f32>(pos, 1.0);
	out.color = color;
	return out;
}

@fragment
fn fs_main(@location(0) color: vec4<f32>) -> @location(0) vec4<f32> {
	return color;
}
`)
	ps, err := TranslateShaderModule(renderMod)
	if err != nil {
		t.Fatalf("TranslateShaderModule(render) error: %v", err)
	}
	checkSource := func(name string, enabled bool, have bool) {
		t.Helper()
		if enabled && !have {
			t.Errorf("%s: missing expected translated source", name)
		}
		if !enabled && have {
			t.Errorf("%s: unexpectedly produced source when backend is not linked", name)
		}
	}
	checkSource("MSL", pipelineMSLEnabled, ps.MSL != "")
	checkSource("HLSL", pipelineHLSLEnabled, ps.HLSLVertex != "" && ps.HLSLPixel != "")
	checkSource("GLSL", pipelineGLSLEnabled, ps.GLSLVertex != "" && ps.GLSLFragment != "")
	checkSource("GLES", pipelineGLESEnabled, ps.GLESVertex != "" && ps.GLESFragment != "")
	checkSource("WGSL", pipelineWGSLEnabled, ps.WGSL != "")
	if ps.MSLError != nil || ps.HLSLError != nil || ps.GLSLError != nil || ps.GLESError != nil || ps.WGSLError != nil {
		t.Fatalf("unexpected backend errors: %+v", ps)
	}
	if pipelineGLSLEnabled && (!strings.HasPrefix(ps.GLSLVertex, "#version 330 core") || !strings.HasPrefix(ps.GLSLFragment, "#version 330 core")) {
		t.Errorf("non-storage render shader should stay on GLSL 3.30 core:\nVS:\n%s\nFS:\n%s", ps.GLSLVertex, ps.GLSLFragment)
	}
	if pipelineGLESEnabled && (!strings.HasPrefix(ps.GLESVertex, "#version 300 es") || !strings.HasPrefix(ps.GLESFragment, "#version 300 es")) {
		t.Errorf("non-storage render shader should stay on GLSL ES 3.00:\nVS:\n%s\nFS:\n%s", ps.GLESVertex, ps.GLESFragment)
	}

	// Storage buffer render shader succeeds on all linked backends, upgrading GLSL to 4.30 core and GLES to 3.10 es.
	storageMod := MustCompileWGSL(`
@group(0) @binding(0) var<storage, read> colors: array<vec4<f32>>;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
};

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(0.0, 0.0, 0.0, 1.0);
	out.color = colors[vid];
	return out;
}

@fragment
fn fs_main(@location(0) color: vec4<f32>) -> @location(0) vec4<f32> {
	return color;
}
`)
	sPS, err := TranslateShaderModule(storageMod)
	if err != nil {
		t.Fatalf("TranslateShaderModule(storage) unexpected error: %v", err)
	}
	checkSource("storage MSL", pipelineMSLEnabled, sPS.MSL != "")
	checkSource("storage HLSL", pipelineHLSLEnabled, sPS.HLSLVertex != "" && sPS.HLSLPixel != "")
	checkSource("storage GLSL", pipelineGLSLEnabled, sPS.GLSLVertex != "" && sPS.GLSLFragment != "")
	checkSource("storage GLES", pipelineGLESEnabled, sPS.GLESVertex != "" && sPS.GLESFragment != "")
	checkSource("storage WGSL", pipelineWGSLEnabled, sPS.WGSL != "")
	if sPS.MSLError != nil || sPS.HLSLError != nil || sPS.GLSLError != nil || sPS.GLESError != nil || sPS.WGSLError != nil {
		t.Errorf("unexpected storage shader errors: msl=%v hlsl=%v glsl=%v gles=%v wgsl=%v", sPS.MSLError, sPS.HLSLError, sPS.GLSLError, sPS.GLESError, sPS.WGSLError)
	}
	if pipelineGLSLEnabled && (!strings.HasPrefix(sPS.GLSLVertex, "#version 430 core") || !strings.HasPrefix(sPS.GLSLFragment, "#version 430 core")) {
		t.Errorf("storage render shader should use GLSL 4.30 core:\nVS:\n%s\nFS:\n%s", sPS.GLSLVertex, sPS.GLSLFragment)
	}
	if pipelineGLESEnabled && (!strings.HasPrefix(sPS.GLESVertex, "#version 310 es") || !strings.HasPrefix(sPS.GLESFragment, "#version 310 es")) {
		t.Errorf("storage render shader should use GLSL ES 3.10:\nVS:\n%s\nFS:\n%s", sPS.GLESVertex, sPS.GLESFragment)
	}

	// Fragment storage buffer + storage texture render shader populates GLSL 4.30 / GLES 3.10 artifacts and slot metadata.
	storageFragMod := MustCompileWGSL(`
@group(0) @binding(0) var<storage, read> palette: array<vec4<f32>>;
@group(0) @binding(1) var outImg: texture_storage_2d<rgba8unorm, write>;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let c = palette[0];
	textureStore(outImg, vec2<i32>(0, 0), c);
	return c;
}
`)
	art, err := compilePipelineArtifacts(driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: storageFragMod.ir},
		Fragment: driver.GPUShaderStage{IR: storageFragMod.ir},
	})
	if err != nil {
		t.Fatalf("compilePipelineArtifacts(storageFrag) unexpected error: %v", err)
	}
	checkSource("storageFrag MSL", pipelineMSLEnabled, art.MSLSource != "")
	checkSource("storageFrag HLSL", pipelineHLSLEnabled, art.HLSLVertexSource != "")
	checkSource("storageFrag GLSL", pipelineGLSLEnabled, art.GLSLVertexSource != "" && art.GLSLFragmentSource != "")
	checkSource("storageFrag GLES", pipelineGLESEnabled, art.GLESVertexSource != "" && art.GLESFragmentSource != "")
	checkSource("storageFrag WGSL", pipelineWGSLEnabled, art.WGSLSource != "")
	if pipelineGLSLEnabled {
		if !strings.HasPrefix(art.GLSLVertexSource, "#version 430 core") || !strings.HasPrefix(art.GLSLFragmentSource, "#version 430 core") {
			t.Errorf("storageFrag GLSL artifact version mismatch:\nVS:\n%s\nFS:\n%s", art.GLSLVertexSource, art.GLSLFragmentSource)
		}
		if len(art.GLSLStorageBuffers) != 1 || art.GLSLStorageBuffers[0].Group != 0 || art.GLSLStorageBuffers[0].Binding != 0 || art.GLSLStorageBuffers[0].Slot != 0 || !art.GLSLStorageBuffers[0].ReadOnly {
			t.Errorf("GLSLStorageBuffers = %+v", art.GLSLStorageBuffers)
		}
		if len(art.GLSLStorageImages) != 1 || art.GLSLStorageImages[0].Group != 0 || art.GLSLStorageImages[0].Binding != 1 || art.GLSLStorageImages[0].Slot != 0 || shaderir.StorageAccess(art.GLSLStorageImages[0].Access) != shaderir.StorageAccessWrite {
			t.Errorf("GLSLStorageImages = %+v", art.GLSLStorageImages)
		}
	}
	if pipelineGLESEnabled {
		if !strings.HasPrefix(art.GLESVertexSource, "#version 310 es") || !strings.HasPrefix(art.GLESFragmentSource, "#version 310 es") {
			t.Errorf("storageFrag GLES artifact version mismatch:\nVS:\n%s\nFS:\n%s", art.GLESVertexSource, art.GLESFragmentSource)
		}
		if len(art.GLESStorageBuffers) != 1 || art.GLESStorageBuffers[0].Group != 0 || art.GLESStorageBuffers[0].Binding != 0 || art.GLESStorageBuffers[0].Slot != 0 || !art.GLESStorageBuffers[0].ReadOnly {
			t.Errorf("GLESStorageBuffers = %+v", art.GLESStorageBuffers)
		}
		if len(art.GLESStorageImages) != 1 || art.GLESStorageImages[0].Group != 0 || art.GLESStorageImages[0].Binding != 1 || art.GLESStorageImages[0].Slot != 0 || shaderir.StorageAccess(art.GLESStorageImages[0].Access) != shaderir.StorageAccessWrite {
			t.Errorf("GLESStorageImages = %+v", art.GLESStorageImages)
		}
	}

	// Ray-query shader succeeds on MSL and reports errors on HLSL, GLSL, GLES, and WGSL;
	// compilePipelineArtifacts still succeeds when at least one backend compiles,
	// and returns an error when every linked backend rejects it.
	rayQueryMod := MustCompileWGSL(`
enable wgpu_ray_query;

@group(0) @binding(0) var scene: acceleration_structure;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	var rq: ray_query;
	rayQueryInitialize(&rq, scene, RayDesc(0u, 0xffu, 0.01, 100.0, vec3<f32>(0.0), vec3<f32>(0.0, 0.0, -1.0)));
	rayQueryProceed(&rq);
	return vec4<f32>(1.0);
}
`)
	rqPS, err := TranslateShaderModule(rayQueryMod)
	if pipelineHLSLEnabled || pipelineGLSLEnabled || pipelineGLESEnabled || pipelineWGSLEnabled {
		if err == nil {
			t.Fatal("TranslateShaderModule(rayQuery) = nil, want backend errors")
		}
	} else if err != nil {
		t.Fatalf("TranslateShaderModule(rayQuery) unexpected error: %v", err)
	}
	checkSource("rayQuery MSL", pipelineMSLEnabled, rqPS.MSL != "")
	if pipelineGLSLEnabled && (rqPS.GLSLError == nil || !strings.Contains(rqPS.GLSLError.Error(), "GLSL")) {
		t.Errorf("expected GLSLError naming GLSL, got %v", rqPS.GLSLError)
	}
	if pipelineGLESEnabled && (rqPS.GLESError == nil || !strings.Contains(rqPS.GLESError.Error(), "GLES")) {
		t.Errorf("expected GLESError naming GLES, got %v", rqPS.GLESError)
	}
	rqArt, err := compilePipelineArtifacts(driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: rayQueryMod.ir},
		Fragment: driver.GPUShaderStage{IR: rayQueryMod.ir},
	})
	if pipelineMSLEnabled {
		if err != nil {
			t.Fatalf("compilePipelineArtifacts(rayQuery) unexpected error: %v", err)
		}
		if rqArt.MSLSource == "" {
			t.Errorf("artifact MSL: missing expected translated source")
		}
	} else if err == nil {
		t.Fatal("compilePipelineArtifacts(rayQuery) = nil when no ray-query backend is linked, want error")
	}

	// Kage fragment module translates cleanly when self-contained.
	kageMod, err := CompileKage(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(1.0, 0.0, 0.0, 1.0)
}
`)
	if err != nil {
		t.Fatalf("CompileKage: %v", err)
	}
	kPS, err := TranslateShaderModule(kageMod)
	if err != nil {
		t.Fatalf("TranslateShaderModule(kage) error: %v", err)
	}
	checkSource("kage MSL", pipelineMSLEnabled, kPS.MSL != "")
	checkSource("kage HLSL", pipelineHLSLEnabled, kPS.HLSLPixel != "")
	checkSource("kage GLSL", pipelineGLSLEnabled, kPS.GLSLFragment != "")
	checkSource("kage GLES", pipelineGLESEnabled, kPS.GLESFragment != "")
	checkSource("kage WGSL", pipelineWGSLEnabled, kPS.WGSL != "")

	if _, err := compilePipelineArtifacts(driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: &shaderir.Program{}},
		Fragment: driver.GPUShaderStage{IR: &shaderir.Program{}},
	}); err == nil {
		t.Fatal("compilePipelineArtifacts(empty IR) = nil, want error")
	}

	// Panic recovery in pipeline translation turns translator panics into errors naming every enabled backend.
	panicIR := &shaderir.Program{
		Attributes: []shaderir.Type{{Main: shaderir.Array}},
		Bindings: []shaderir.Binding{{
			Kind: shaderir.BindingUniformBuffer,
			Type: shaderir.Type{Main: shaderir.Array},
		}},
		VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}},
	}
	_, pPS := translatePipelineIR(panicIR)
	for _, entry := range []struct {
		name    string
		enabled bool
		err     error
	}{
		{"MSL", pipelineMSLEnabled, pPS.MSLError},
		{"HLSL", pipelineHLSLEnabled, pPS.HLSLError},
		{"GLSL", pipelineGLSLEnabled, pPS.GLSLError},
		{"GLES", pipelineGLESEnabled, pPS.GLESError},
		{"WGSL", pipelineWGSLEnabled, pPS.WGSLError},
	} {
		if entry.enabled {
			if entry.err == nil || !strings.Contains(entry.err.Error(), entry.name) || !strings.Contains(entry.err.Error(), "panic:") {
				t.Errorf("%s panic error = %v, want recovered panic naming %s", entry.name, entry.err, entry.name)
			}
		} else if entry.err != nil {
			t.Errorf("%s disabled backend returned unexpected error %v", entry.name, entry.err)
		}
	}
}

// untranslatableModule returns a module that every shader translator rejects.
func untranslatableModule() *ShaderModule {
	return &ShaderModule{ir: &shaderir.Program{
		Attributes: []shaderir.Type{{Main: shaderir.Array}},
		Bindings: []shaderir.Binding{{
			Kind: shaderir.BindingUniformBuffer,
			Type: shaderir.Type{Main: shaderir.Array},
		}},
		VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}},
	}}
}

func TestCreatePipelineAsyncReportsTranslationFailure(t *testing.T) {
	sr := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev := sr.Device()
	// Stand in for a device that runs the native sources the cache holds.
	dev.adapter.API = APIMetal
	cache, err := NewPipelineCache(t.TempDir())
	if err != nil {
		t.Fatalf("NewPipelineCache: %v", err)
	}
	dev.SetPipelineCache(cache)

	bad := untranslatableModule()
	var callbackErr error
	p := dev.CreatePipelineAsync(nil, PipelineDesc{
		Vertex:  ShaderStage{Module: bad},
		Targets: []ColorTargetState{{Format: dev.SurfaceFormat()}},
	}, func(_ *Pipeline, err error) {
		callbackErr = err
	})
	if p == nil {
		t.Fatal("CreatePipelineAsync returned nil for a valid stage")
	}
	<-p.Done()
	if callbackErr == nil || !errors.Is(callbackErr, ErrShaderCompile) {
		t.Fatalf("onReady error = %v, want ErrShaderCompile", callbackErr)
	}
	if p.Ready() {
		t.Fatal("pipeline became ready after translation failure")
	}
	if err := p.Err(); err == nil || !errors.Is(err, ErrShaderCompile) {
		t.Fatalf("Pipeline.Err() = %v, want ErrShaderCompile", err)
	}
}

// The software device runs the IR itself, so a pipeline no linked translator accepts is created without artifacts instead of failing, as storage-buffer shaders were in Linux builds that link only GLSL 3.30 and ES 3.00 (#3686).
func TestSoftwareDeviceCreatesPipelineNoTranslatorAccepts(t *testing.T) {
	sr := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev := sr.Device()
	cache := NewMemoryPipelineCache()
	dev.SetPipelineCache(cache)
	desc := PipelineDesc{
		Vertex:  ShaderStage{Module: untranslatableModule()},
		Targets: []ColorTargetState{{Format: dev.SurfaceFormat()}},
	}

	if _, err := dev.CreatePipeline(nil, desc); err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	var asyncErr error
	p := dev.CreatePipelineAsync(nil, desc, func(_ *Pipeline, err error) { asyncErr = err })
	<-p.Done()
	if asyncErr != nil || !p.Ready() {
		t.Fatalf("CreatePipelineAsync: err = %v, ready = %t", asyncErr, p.Ready())
	}
	if st := cache.CacheStats(); st.Entries != 0 || st.Compilations != 0 {
		t.Fatalf("cache stored artifacts no translator produced: %+v", st)
	}
}

func TestCompilePipelineArtifactsSeparateModules(t *testing.T) {
	vsMod := MustCompileWGSL(`
struct Uniforms {
	offset: vec2<f32>,
}
@group(0) @binding(0) var<uniform> u: Uniforms;
var<private> p_vs: f32 = 0.25;

fn f_vs(p: vec2<f32>) -> vec2<f32> {
	p_vs = p_vs + 0.0;
	return p + u.offset;
}

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) uv: vec2<f32>) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(f_vs(pos), 0.0, 1.0);
	out.uv = uv;
	return out;
}
`)
	fsMod := MustCompileWGSL(`
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;
var<private> p_fs: f32 = 0.5;

fn f_fs(uv: vec2<f32>) -> vec4<f32> {
	let c = textureSample(tex, samp, uv);
	return vec4<f32>(c.rgb * p_fs, c.a);
}

@fragment
fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return f_fs(uv);
}
`)
	dd := driver.GPUPipelineDesc{
		Label:    "separate-vs-fs",
		Vertex:   driver.GPUShaderStage{IR: vsMod.ir, EntryPoint: "vs_main"},
		Fragment: driver.GPUShaderStage{IR: fsMod.ir, EntryPoint: "fs_main"},
	}
	art, err := compilePipelineArtifacts(dd)
	if err != nil {
		t.Fatalf("compilePipelineArtifacts(separate): %v", err)
	}

	if pipelineMSLEnabled {
		if !strings.Contains(art.MSLSource, "constant S0& B0 [[buffer(8)]]") || !strings.Contains(art.MSLSource, "privates.P0") {
			t.Errorf("MSL vertex artifact missing UBO or private:\n%s", art.MSLSource)
		}
		if !strings.Contains(art.MSLFragmentSource, "texture2d<float> B0 [[texture(0)]]") ||
			!strings.Contains(art.MSLFragmentSource, "sampler B1 [[sampler(0)]]") ||
			!strings.Contains(art.MSLFragmentSource, "privates.P0") {
			t.Errorf("MSL fragment artifact missing texture/sampler/private:\n%s", art.MSLFragmentSource)
		}
		if art.MSLVertexEntry != "vs_main" || art.MSLFragmentEntry != "fs_main" {
			t.Errorf("MSL entries = (%q, %q), want (vs_main, fs_main)", art.MSLVertexEntry, art.MSLFragmentEntry)
		}
		if len(art.MSLSlots) != 1 || art.MSLSlots[0].Binding != 0 || art.MSLSlots[0].Slot != 8 {
			t.Errorf("MSL vertex slots = %+v", art.MSLSlots)
		}
		if len(art.MSLFragmentSlots) != 2 ||
			art.MSLFragmentSlots[0].Binding != 1 || art.MSLFragmentSlots[0].Slot != 0 ||
			art.MSLFragmentSlots[1].Binding != 2 || art.MSLFragmentSlots[1].Slot != 0 {
			t.Errorf("MSL fragment slots = %+v", art.MSLFragmentSlots)
		}
	}
	if pipelineHLSLEnabled {
		if !strings.Contains(art.HLSLVertexSource, "register(b0)") || !strings.Contains(art.HLSLVertexSource, "static float P0;") {
			t.Errorf("HLSL vertex artifact missing b0 or private:\n%s", art.HLSLVertexSource)
		}
		if !strings.Contains(art.HLSLPixelSource, "register(t0)") || !strings.Contains(art.HLSLPixelSource, "register(s0)") || !strings.Contains(art.HLSLPixelSource, "static float P0;") {
			t.Errorf("HLSL pixel artifact missing t0/s0/private:\n%s", art.HLSLPixelSource)
		}
		if len(art.HLSLRegisters) != 1 || art.HLSLRegisters[0].Binding != 0 {
			t.Errorf("HLSL vertex registers = %+v", art.HLSLRegisters)
		}
		if len(art.HLSLPixelRegisters) != 2 || art.HLSLPixelRegisters[0].Binding != 1 || art.HLSLPixelRegisters[1].Binding != 2 {
			t.Errorf("HLSL pixel registers = %+v", art.HLSLPixelRegisters)
		}
	}
	if pipelineGLSLEnabled {
		if !strings.Contains(art.GLSLVertexSource, "uniform UB0") || !strings.Contains(art.GLSLVertexSource, "float P0;") {
			t.Errorf("GLSL vertex artifact missing UB0 or private:\n%s", art.GLSLVertexSource)
		}
		if !strings.Contains(art.GLSLFragmentSource, "uniform sampler2D S_t0_s1;") || !strings.Contains(art.GLSLFragmentSource, "float P0;") {
			t.Errorf("GLSL fragment artifact missing sampler or private:\n%s", art.GLSLFragmentSource)
		}
		if len(art.GLSLUniformBlocks) != 1 || art.GLSLUniformBlocks[0].Binding != 0 {
			t.Errorf("GLSL uniform blocks = %+v", art.GLSLUniformBlocks)
		}
		if len(art.GLSLSamplerPairs) != 1 || art.GLSLSamplerPairs[0].TextureBinding != 1 || art.GLSLSamplerPairs[0].SamplerBinding != 2 {
			t.Errorf("GLSL sampler pairs = %+v", art.GLSLSamplerPairs)
		}
	}
	if pipelineGLESEnabled {
		if !strings.Contains(art.GLESVertexSource, "uniform UB0") || !strings.Contains(art.GLESFragmentSource, "uniform sampler2D S_t0_s1;") {
			t.Errorf("GLES artifacts missing expected stage bindings:\nVS:\n%s\nFS:\n%s", art.GLESVertexSource, art.GLESFragmentSource)
		}
		if len(art.GLESUniformBlocks) != 1 || len(art.GLESSamplerPairs) != 1 {
			t.Errorf("GLES tables = ubo:%+v sp:%+v", art.GLESUniformBlocks, art.GLESSamplerPairs)
		}
	}
	if pipelineWGSLEnabled {
		if !strings.Contains(art.WGSLSource, "@group(0) @binding(0)") || !strings.Contains(art.WGSLSource, "var<private> P0: f32;") {
			t.Errorf("WGSL vertex artifact missing binding 0 or private:\n%s", art.WGSLSource)
		}
		if !strings.Contains(art.WGSLFragmentSource, "@group(0) @binding(1)") ||
			!strings.Contains(art.WGSLFragmentSource, "@group(0) @binding(2)") ||
			!strings.Contains(art.WGSLFragmentSource, "var<private> P0: f32;") {
			t.Errorf("WGSL fragment artifact missing bindings 1/2 or private:\n%s", art.WGSLFragmentSource)
		}
	}

	// Verify disk persistence round-trip preserves separate-stage artifact fields.
	dir := t.TempDir()
	cache1, err := NewPipelineCache(dir)
	if err != nil {
		t.Fatalf("NewPipelineCache 1: %v", err)
	}
	desc := PipelineDesc{
		Label:    "separate-vs-fs",
		Vertex:   ShaderStage{Module: vsMod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: fsMod, EntryPoint: "fs_main"},
	}
	key := computePipelineCacheKey(desc, dd)
	cache1.store(key, desc.Label, art)

	cache2, err := NewPipelineCache(dir)
	if err != nil {
		t.Fatalf("NewPipelineCache 2: %v", err)
	}
	reloaded, ok := cache2.lookup(key)
	if !ok {
		t.Fatalf("reloaded cache missed separate-module key %s", key)
	}
	if pipelineMSLEnabled && (reloaded.MSLFragmentSource != art.MSLFragmentSource || len(reloaded.MSLFragmentSlots) != len(art.MSLFragmentSlots)) {
		t.Errorf("reloaded MSL fragment artifact mismatch")
	}
	if pipelineHLSLEnabled && len(reloaded.HLSLPixelRegisters) != len(art.HLSLPixelRegisters) {
		t.Errorf("reloaded HLSL pixel registers mismatch")
	}
	if pipelineWGSLEnabled && reloaded.WGSLFragmentSource != art.WGSLFragmentSource {
		t.Errorf("reloaded WGSL fragment source mismatch")
	}
}

func TestCompilePipelineArtifactsSeparateStorageModulesAndDiskRoundTrip(t *testing.T) {
	vsMod := MustCompileWGSL(`
struct Uniforms {
	offset: vec2<f32>,
}
@group(0) @binding(0) var<uniform> u: Uniforms;

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos + u.offset, 0.0, 1.0);
}
`)
	fsMod := MustCompileWGSL(`
@group(0) @binding(1) var<storage, read> palette: array<vec4<f32>>;
@group(0) @binding(2) var outImg: texture_storage_2d<rgba8unorm, write>;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let c = palette[0];
	textureStore(outImg, vec2<i32>(0, 0), c);
	return c;
}
`)
	dd := driver.GPUPipelineDesc{
		Label:    "separate-vs-fs-storage",
		Vertex:   driver.GPUShaderStage{IR: vsMod.ir, EntryPoint: "vs_main"},
		Fragment: driver.GPUShaderStage{IR: fsMod.ir, EntryPoint: "fs_main"},
	}
	art, err := compilePipelineArtifacts(dd)
	if err != nil {
		t.Fatalf("compilePipelineArtifacts(separate-storage): %v", err)
	}

	if pipelineGLSLEnabled {
		if !strings.HasPrefix(art.GLSLVertexSource, "#version 430 core") || !strings.HasPrefix(art.GLSLFragmentSource, "#version 430 core") {
			t.Errorf("separate storage GLSL expected #version 430 core:\nVS:\n%s\nFS:\n%s", art.GLSLVertexSource, art.GLSLFragmentSource)
		}
		if len(art.GLSLUniformBlocks) != 1 || art.GLSLUniformBlocks[0].Binding != 0 {
			t.Errorf("GLSLUniformBlocks = %+v", art.GLSLUniformBlocks)
		}
		if len(art.GLSLStorageBuffers) != 1 || art.GLSLStorageBuffers[0].Group != 0 || art.GLSLStorageBuffers[0].Binding != 1 || !art.GLSLStorageBuffers[0].ReadOnly {
			t.Errorf("GLSLStorageBuffers = %+v", art.GLSLStorageBuffers)
		}
		if len(art.GLSLStorageImages) != 1 || art.GLSLStorageImages[0].Group != 0 || art.GLSLStorageImages[0].Binding != 2 {
			t.Errorf("GLSLStorageImages = %+v", art.GLSLStorageImages)
		}
	}
	if pipelineGLESEnabled {
		if !strings.HasPrefix(art.GLESVertexSource, "#version 310 es") || !strings.HasPrefix(art.GLESFragmentSource, "#version 310 es") {
			t.Errorf("separate storage GLES expected #version 310 es:\nVS:\n%s\nFS:\n%s", art.GLESVertexSource, art.GLESFragmentSource)
		}
		if len(art.GLESStorageBuffers) != 1 || art.GLESStorageBuffers[0].Binding != 1 {
			t.Errorf("GLESStorageBuffers = %+v", art.GLESStorageBuffers)
		}
		if len(art.GLESStorageImages) != 1 || art.GLESStorageImages[0].Binding != 2 {
			t.Errorf("GLESStorageImages = %+v", art.GLESStorageImages)
		}
	}

	dir := t.TempDir()
	cache1, err := NewPipelineCache(dir)
	if err != nil {
		t.Fatalf("NewPipelineCache 1: %v", err)
	}
	desc := PipelineDesc{
		Label:    dd.Label,
		Vertex:   ShaderStage{Module: vsMod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: fsMod, EntryPoint: "fs_main"},
	}
	key := computePipelineCacheKey(desc, dd)
	cache1.store(key, desc.Label, art)

	cache2, err := NewPipelineCache(dir)
	if err != nil {
		t.Fatalf("NewPipelineCache 2: %v", err)
	}
	reloaded, ok := cache2.lookup(key)
	if !ok {
		t.Fatalf("reloaded cache missed key %s", key)
	}
	if pipelineGLSLEnabled && (len(reloaded.GLSLStorageBuffers) != 1 || reloaded.GLSLStorageBuffers[0] != art.GLSLStorageBuffers[0] ||
		len(reloaded.GLSLStorageImages) != 1 || reloaded.GLSLStorageImages[0] != art.GLSLStorageImages[0]) {
		t.Errorf("reloaded GLSL storage slots mismatch: got sb=%+v si=%+v", reloaded.GLSLStorageBuffers, reloaded.GLSLStorageImages)
	}
	if pipelineGLESEnabled && (len(reloaded.GLESStorageBuffers) != 1 || reloaded.GLESStorageBuffers[0] != art.GLESStorageBuffers[0] ||
		len(reloaded.GLESStorageImages) != 1 || reloaded.GLESStorageImages[0] != art.GLESStorageImages[0]) {
		t.Errorf("reloaded GLES storage slots mismatch: got sb=%+v si=%+v", reloaded.GLESStorageBuffers, reloaded.GLESStorageImages)
	}
}

// Two pipelines built from distinct gpu.LoadShaderIR modules with identical entry
// names, layouts and targets must get distinct cache keys, distinct cached artifacts,
// and each draw its own shader when a PipelineCache is attached (#3961).
func TestPipelineCacheDistinctPrecompiledShaderIRKeysAndDraw(t *testing.T) {
	const redWGSL = `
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
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`
	const blueWGSL = `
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
	return vec4<f32>(0.0, 0.0, 1.0, 1.0);
}
`
	precompile := func(src string) *ShaderModule {
		t.Helper()
		compiled := MustCompileWGSL(src)
		raw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
			Kind:            shaderir.KindPipeline,
			Program:         compiled.ir,
			VertexEntries:   []string{"vs_main"},
			FragmentEntries: []string{"fs_main"},
		})
		if err != nil {
			t.Fatalf("MarshalShader: %v", err)
		}
		loaded, err := LoadShaderIR(raw)
		if err != nil {
			t.Fatalf("LoadShaderIR: %v", err)
		}
		if loaded.source != "" {
			t.Fatalf("expected LoadShaderIR module to have empty source, got %q", loaded.source)
		}
		return loaded
	}

	redMod := precompile(redWGSL)
	blueMod := precompile(blueWGSL)

	cacheDir := t.TempDir()
	cache, err := NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache: %v", err)
	}
	sr := NewSoftwareRenderer(16, 16, FormatUndefined)
	dev := sr.Device()
	TranslateLikeHardware(dev)
	dev.SetPipelineCache(cache)

	redPipe, err := dev.CreatePipeline(nil, PipelineDesc{
		Vertex:   ShaderStage{Module: redMod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: redMod, EntryPoint: "fs_main"},
		Targets:  []ColorTargetState{{Format: dev.SurfaceFormat()}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline red: %v", err)
	}
	bluePipe, err := dev.CreatePipeline(nil, PipelineDesc{
		Vertex:   ShaderStage{Module: blueMod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: blueMod, EntryPoint: "fs_main"},
		Targets:  []ColorTargetState{{Format: dev.SurfaceFormat()}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline blue: %v", err)
	}

	if redPipe.CacheKey() == "" || bluePipe.CacheKey() == "" {
		t.Fatalf("expected non-empty cache keys, got red=%q blue=%q", redPipe.CacheKey(), bluePipe.CacheKey())
	}
	if redPipe.CacheKey() == bluePipe.CacheKey() {
		t.Fatalf("distinct precompiled LoadShaderIR modules collided on cache key %q", redPipe.CacheKey())
	}
	st := cache.CacheStats()
	if st.Misses != 2 || st.Stores != 2 || st.Entries != 2 || st.Compilations != 2 {
		t.Fatalf("cache stats = %+v, want Misses=2 Stores=2 Entries=2 Compilations=2", st)
	}

	// Verify cached artifacts themselves differ (not aliased).
	redArt, okRed := cache.lookup(redPipe.CacheKey())
	blueArt, okBlue := cache.lookup(bluePipe.CacheKey())
	if !okRed || !okBlue {
		t.Fatalf("expected both precompiled pipelines in cache: red=%v blue=%v", okRed, okBlue)
	}
	if pipelineMSLEnabled && redArt.MSLSource == blueArt.MSLSource {
		t.Fatalf("red and blue precompiled pipelines produced identical MSL artifacts")
	}
	if pipelineWGSLEnabled && redArt.WGSLSource == blueArt.WGSLSource {
		t.Fatalf("red and blue precompiled pipelines produced identical WGSL artifacts")
	}
	if pipelineGLSLEnabled && redArt.GLSLFragmentSource == blueArt.GLSLFragmentSource {
		t.Fatalf("red and blue precompiled pipelines produced identical GLSL artifacts")
	}

	// Render with each pipeline and verify pixels match each shader.
	drawAndSample := func(p *Pipeline) (r, g, b byte) {
		t.Helper()
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(RenderPassDesc{})
		pass.SetPipeline(p)
		pass.Draw(3, 0)
		pass.End()
		dev.Submit(enc.Finish())
		img := sr.Image()
		c := img.RGBAAt(8, 8)
		return c.R, c.G, c.B
	}
	if r, g, b := drawAndSample(redPipe); r < 250 || g > 5 || b > 5 {
		t.Fatalf("red precompiled pipeline drew (%d,%d,%d), want red", r, g, b)
	}
	if r, g, b := drawAndSample(bluePipe); b < 250 || r > 5 || g > 5 {
		t.Fatalf("blue precompiled pipeline drew (%d,%d,%d), want blue", r, g, b)
	}
}

// Changing the translator version invalidates on-disk PipelineCache entries so
// translator fixes never serve stale cached artifacts across upgrades (#3961).
func TestPipelineCacheTranslatorVersionInvalidatesDiskEntry(t *testing.T) {
	origHook := pipelineTranslatorVersionSource
	t.Cleanup(func() { pipelineTranslatorVersionSource = origHook })

	ver := "test-translator-v1"
	pipelineTranslatorVersionSource = func() string { return ver }

	const wgsl = `
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(0.25, 0.5, 0.75, 1.0);
}
`
	mod := MustCompileWGSL(wgsl)
	cacheDir := t.TempDir()

	// Write cache entry under v1.
	cache1, err := NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache v1: %v", err)
	}
	sr1 := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev1 := sr1.Device()
	TranslateLikeHardware(dev1)
	dev1.SetPipelineCache(cache1)
	desc := PipelineDesc{
		Label:    "versioned",
		Vertex:   ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Targets:  []ColorTargetState{{Format: dev1.SurfaceFormat()}},
	}
	p1, err := dev1.CreatePipeline(nil, desc)
	if err != nil {
		t.Fatalf("CreatePipeline v1: %v", err)
	}
	if st := cache1.CacheStats(); st.Misses != 1 || st.Compilations != 1 || st.Entries != 1 {
		t.Fatalf("v1 stats = %+v, want Misses=1 Compilations=1 Entries=1", st)
	}

	// Reopening under the same translator version hits the disk cache.
	cache1b, err := NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache v1 reload: %v", err)
	}
	sr1b := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev1b := sr1b.Device()
	TranslateLikeHardware(dev1b)
	dev1b.SetPipelineCache(cache1b)
	p1b, err := dev1b.CreatePipeline(nil, desc)
	if err != nil {
		t.Fatalf("CreatePipeline v1 reload: %v", err)
	}
	if p1b.CacheKey() != p1.CacheKey() {
		t.Fatalf("same-version cache key changed: %q vs %q", p1b.CacheKey(), p1.CacheKey())
	}
	if st := cache1b.CacheStats(); st.Hits != 1 || st.Misses != 0 || st.Compilations != 0 {
		t.Fatalf("v1 reload stats = %+v, want Hits=1 Misses=0 Compilations=0", st)
	}

	// Bump the translator version: old on-disk records are ignored and a new key is compiled.
	ver = "test-translator-v2"
	cache2, err := NewPipelineCache(cacheDir)
	if err != nil {
		t.Fatalf("NewPipelineCache v2: %v", err)
	}
	if st := cache2.CacheStats(); st.Entries != 0 {
		t.Fatalf("v2 pre-load entries = %d, want 0 (stale v1 disk entries must be rejected)", st.Entries)
	}
	sr2 := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev2 := sr2.Device()
	TranslateLikeHardware(dev2)
	dev2.SetPipelineCache(cache2)
	p2, err := dev2.CreatePipeline(nil, desc)
	if err != nil {
		t.Fatalf("CreatePipeline v2: %v", err)
	}
	if p2.CacheKey() == p1.CacheKey() {
		t.Fatalf("translator version change kept identical cache key %q", p2.CacheKey())
	}
	if st := cache2.CacheStats(); st.Hits != 0 || st.Misses != 1 || st.Compilations != 1 {
		t.Fatalf("v2 stats = %+v, want Hits=0 Misses=1 Compilations=1", st)
	}
}

const loweringTestWGSL = `
@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`

func loweringTestDesc(mod *ShaderModule) PipelineDesc {
	return PipelineDesc{
		Vertex:        ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      ShaderStage{Module: mod, EntryPoint: "fs_main"},
		VertexBuffers: []VertexBufferLayout{{Stride: 8, Attributes: []VertexAttribute{{Format: VertexFloat32x2}}}},
		Targets:       []ColorTargetState{{Format: FormatRGBA8Unorm}},
		Retained:      true,
	}
}

// countTranslations counts compilePipelineArtifacts calls until t ends.
func countTranslations(t *testing.T) *atomic.Int32 {
	t.Helper()
	var n atomic.Int32
	prev := compilePipelineArtifactsHook
	compilePipelineArtifactsHook = func(dd driver.GPUPipelineDesc) (*driver.GPUPipelineArtifacts, error) {
		n.Add(1)
		return compilePipelineArtifacts(dd)
	}
	t.Cleanup(func() { compilePipelineArtifactsHook = prev })
	return &n
}

func newLoweringTestDevice(api GraphicsAPI, generation uint32, cache *PipelineCache) *Device {
	d := newDevice(nil, nil, generation, 8, 8, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{API: api})
	d.submitFn = func(f driver.GPUFrame) {
		if f.OnComplete != nil {
			f.OnComplete()
		}
	}
	d.SetPipelineCache(cache)
	return d
}

// createRestoreLoweringPipelines creates desc's pipeline on dev synchronously and asynchronously, then restores it onto next.
func createRestoreLoweringPipelines(t *testing.T, dev, next *Device, desc PipelineDesc) {
	t.Helper()
	if _, err := dev.CreatePipeline(nil, desc); err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	p := dev.CreatePipelineAsync(nil, desc, nil)
	<-p.Done()
	if err := p.Err(); err != nil {
		t.Fatalf("CreatePipelineAsync: %v", err)
	}
	next.restoreRetainedFrom(dev)
	if !p.Ready() || p.Epoch() != next.generation {
		t.Fatalf("pipeline not restored onto the next device: ready = %t, epoch = %d", p.Ready(), p.Epoch())
	}
}

// A device that runs the IR itself never reads translated sources, so with a cache attached it creates and restores pipelines without running a translator (#6027).
func TestSoftwareDeviceWithCacheRunsNoTranslator(t *testing.T) {
	translations := countTranslations(t)
	cache := NewMemoryPipelineCache()
	dev := newLoweringTestDevice(APISoftware, 1, cache)
	next := newLoweringTestDevice(APISoftware, 2, cache)

	createRestoreLoweringPipelines(t, dev, next, loweringTestDesc(MustCompileWGSL(loweringTestWGSL)))

	if n := translations.Load(); n != 0 {
		t.Fatalf("software device ran the translators %d times, want 0", n)
	}
	if st := cache.CacheStats(); st != (PipelineCacheStats{}) {
		t.Fatalf("software device used the cache: %+v", st)
	}
}

// A device that runs native sources translates a pipeline once and reuses the cached artifacts for the async pipeline and for both pipelines restored onto the next device.
func TestHardwareDeviceCachesPipelineArtifacts(t *testing.T) {
	translations := countTranslations(t)
	cache := NewMemoryPipelineCache()
	dev := newLoweringTestDevice(APIMetal, 1, cache)
	next := newLoweringTestDevice(APIMetal, 2, cache)

	createRestoreLoweringPipelines(t, dev, next, loweringTestDesc(MustCompileWGSL(loweringTestWGSL)))

	if n := translations.Load(); n != 1 {
		t.Fatalf("hardware device ran the translators %d times, want 1", n)
	}
	if st := cache.CacheStats(); st.Misses != 1 || st.Compilations != 1 || st.Stores != 1 || st.Entries != 1 || st.Hits != 3 {
		t.Fatalf("cache stats = %+v, want Misses=1 Compilations=1 Stores=1 Entries=1 Hits=3", st)
	}
}

func TestCheckPipelineLowering(t *testing.T) {
	if err := CheckPipelineLowering(loweringTestDesc(MustCompileWGSL(loweringTestWGSL))); err != nil {
		t.Fatalf("CheckPipelineLowering(valid) = %v", err)
	}
	if err := CheckPipelineLowering(PipelineDesc{}); !errors.Is(err, ErrInvalidDescriptor) {
		t.Fatalf("CheckPipelineLowering(no vertex stage) = %v, want ErrInvalidDescriptor", err)
	}
	if err := CheckPipelineLowering(PipelineDesc{Vertex: ShaderStage{Module: untranslatableModule()}}); !errors.Is(err, ErrShaderCompile) {
		t.Fatalf("CheckPipelineLowering(untranslatable) = %v, want ErrShaderCompile", err)
	}

	// MSL lowers ray queries and the other backends refuse them. Creating the pipeline on a device with a cache fails only when no linked backend accepts it, while the check reports each backend that refuses it.
	rayQuery := MustCompileWGSL(`
enable wgpu_ray_query;

@group(0) @binding(0) var scene: acceleration_structure;

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	var rq: ray_query;
	rayQueryInitialize(&rq, scene, RayDesc(0u, 0xffu, 0.01, 100.0, vec3<f32>(0.0), vec3<f32>(0.0, 0.0, -1.0)));
	rayQueryProceed(&rq);
	return vec4<f32>(1.0);
}
`)
	err := CheckPipelineLowering(loweringTestDesc(rayQuery))
	for _, b := range []struct {
		name   string
		linked bool
	}{{"HLSL", pipelineHLSLEnabled}, {"GLSL", pipelineGLSLEnabled}, {"GLES", pipelineGLESEnabled}, {"WGSL", pipelineWGSLEnabled}} {
		if b.linked && (err == nil || !strings.Contains(err.Error(), b.name)) {
			t.Errorf("CheckPipelineLowering(ray query) = %v, want an error naming %s", err, b.name)
		}
	}
	if err != nil && !errors.Is(err, ErrShaderCompile) {
		t.Errorf("CheckPipelineLowering(ray query) = %v, want ErrShaderCompile", err)
	}
	if !pipelineHLSLEnabled && !pipelineGLSLEnabled && !pipelineGLESEnabled && !pipelineWGSLEnabled && pipelineMSLEnabled && err != nil {
		t.Errorf("CheckPipelineLowering(ray query) with only MSL linked = %v, want nil", err)
	}
}
