//go:build !nsgo_noshader

package gpu

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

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

	// Storage buffer render shader succeeds on MSL, HLSL, WGSL and reports GLSL/GLES errors.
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
	if pipelineGLSLEnabled || pipelineGLESEnabled {
		if err == nil {
			t.Fatal("TranslateShaderModule(storage) = nil, want GLSL/GLES errors")
		}
	} else if err != nil {
		t.Fatalf("TranslateShaderModule(storage) unexpected error: %v", err)
	}
	checkSource("storage MSL", pipelineMSLEnabled, sPS.MSL != "")
	checkSource("storage HLSL", pipelineHLSLEnabled, sPS.HLSLVertex != "" && sPS.HLSLPixel != "")
	checkSource("storage WGSL", pipelineWGSLEnabled, sPS.WGSL != "")
	if sPS.MSLError != nil || sPS.HLSLError != nil || sPS.WGSLError != nil {
		t.Errorf("unexpected errors on MSL/HLSL/WGSL: msl=%v hlsl=%v wgsl=%v", sPS.MSLError, sPS.HLSLError, sPS.WGSLError)
	}
	if pipelineGLSLEnabled && (sPS.GLSLError == nil || !strings.Contains(sPS.GLSLError.Error(), "GLSL") || !errors.Is(sPS.GLSLError, ErrUnsupported)) {
		t.Errorf("expected GLSLError naming GLSL and matching ErrUnsupported, got %v", sPS.GLSLError)
	}
	if pipelineGLESEnabled && (sPS.GLESError == nil || !strings.Contains(sPS.GLESError.Error(), "GLES") || !errors.Is(sPS.GLESError, ErrUnsupported)) {
		t.Errorf("expected GLESError naming GLES and matching ErrUnsupported, got %v", sPS.GLESError)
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

	// compilePipelineArtifacts still succeeds when at least one backend compiles,
	// and returns an error instead of empty artifacts when every backend fails.
	art, err := compilePipelineArtifacts(driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: storageMod.ir},
		Fragment: driver.GPUShaderStage{IR: storageMod.ir},
	})
	if pipelineMSLEnabled || pipelineHLSLEnabled || pipelineWGSLEnabled {
		if err != nil {
			t.Fatalf("compilePipelineArtifacts(storage) unexpected error: %v", err)
		}
		checkSource("artifact MSL", pipelineMSLEnabled, art.MSLSource != "")
		checkSource("artifact HLSL", pipelineHLSLEnabled, art.HLSLVertexSource != "")
		checkSource("artifact WGSL", pipelineWGSLEnabled, art.WGSLSource != "")
	} else if err == nil {
		t.Fatal("compilePipelineArtifacts(storage) = nil when only GLSL/GLES backends are linked, want error")
	}

	if _, err := compilePipelineArtifacts(driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: &shaderir.Program{}},
		Fragment: driver.GPUShaderStage{IR: &shaderir.Program{}},
	}); err == nil {
		t.Fatal("compilePipelineArtifacts(empty IR) = nil, want error")
	}

	// Panic recovery in pipeline translation turns translator panics into errors naming every enabled backend.
	panicIR := &shaderir.Program{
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

func TestCreatePipelineAsyncReportsTranslationFailure(t *testing.T) {
	sr := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev := sr.Device()
	cache, err := NewPipelineCache(t.TempDir())
	if err != nil {
		t.Fatalf("NewPipelineCache: %v", err)
	}
	dev.SetPipelineCache(cache)

	bad := &ShaderModule{ir: &shaderir.Program{
		Bindings: []shaderir.Binding{{
			Kind: shaderir.BindingUniformBuffer,
			Type: shaderir.Type{Main: shaderir.Array},
		}},
		VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}},
	}}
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

// TestSoftwareStorageBufferPipelineWithCache verifies that a software GPU device with a PipelineCache attached can create (synchronously and asynchronously) and render a render pipeline whose fragment shader reads a storage buffer, even on builds where only GLSL 3.30 / GLSL ES 3.00 translators are linked (#3686).
func TestSoftwareStorageBufferPipelineWithCache(t *testing.T) {
	const storageFragWGSL = `
@group(0) @binding(0) var<storage, read> palette: array<vec4<f32>>;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var pos = vec2<f32>(-1.0, -1.0);
	if (vid == 1u) {
		pos = vec2<f32>(3.0, -1.0);
	}
	if (vid == 2u) {
		pos = vec2<f32>(-1.0, 3.0);
	}
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return palette[0u];
}
`
	sr := NewSoftwareRenderer(16, 16, FormatDepth24Plus)
	defer sr.Close()
	dev := sr.Device()
	dev.SetPipelineCache(NewMemoryPipelineCache())

	mod := MustCompileWGSL(storageFragWGSL)
	bgl, err := dev.CreateBindGroupLayout(nil, []BindGroupLayoutEntry{
		{Binding: 0, Visibility: StageFragment, Type: BindingStorageRead},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	desc := PipelineDesc{
		Label:    "storage-frag",
		Vertex:   ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:  []*BindGroupLayout{bgl},
		Targets:  []ColorTargetState{{Format: dev.SurfaceFormat()}},
	}
	pipe, err := dev.CreatePipeline(nil, desc)
	if err != nil {
		t.Fatalf("CreatePipeline(storage) with cache on software device: %v", err)
	}

	asyncPipe := dev.CreatePipelineAsync(nil, desc, nil)
	if asyncPipe == nil {
		t.Fatal("CreatePipelineAsync(storage) returned nil")
	}
	<-asyncPipe.Done()
	if err := asyncPipe.Err(); err != nil {
		t.Fatalf("CreatePipelineAsync(storage) with cache on software device: %v", err)
	}

	colorData := make([]byte, 16)
	binary.LittleEndian.PutUint32(colorData[0:4], math.Float32bits(0.0))
	binary.LittleEndian.PutUint32(colorData[4:8], math.Float32bits(1.0))
	binary.LittleEndian.PutUint32(colorData[8:12], math.Float32bits(0.0))
	binary.LittleEndian.PutUint32(colorData[12:16], math.Float32bits(1.0))
	buf, err := dev.CreateBuffer(nil, BufferDesc{Usage: UsageStorage, Data: colorData})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []BindGroupEntry{{Binding: 0, Buffer: buf}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}

	frame := dev.BeginFrame(time.Time{})
	pass := frame.BeginRenderPass(RenderPassDesc{})
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg)
	pass.Draw(3, 0)
	pass.End()
	frame.Submit()

	img := sr.Image()
	if c := img.RGBAAt(8, 8); c.R > 5 || c.G < 250 || c.B > 5 || c.A < 250 {
		t.Fatalf("rendered storage-buffer pixel = %+v, want opaque green", c)
	}
}

// TestSoftwareDeviceAllowsUnsupportedOnlyTranslationFailure checks the GLSL/GLES-only translation failure path directly regardless of which translators are linked into the test binary (#3686).
func TestSoftwareDeviceAllowsUnsupportedOnlyTranslationFailure(t *testing.T) {
	if !pipelineGLSLEnabled && !pipelineGLESEnabled {
		t.Skip("needs GLSL or GLES translator linked")
	}
	storageMod := MustCompileWGSL(`
@group(0) @binding(0) var<storage, read> buf: array<vec4<f32>>;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return buf[0u];
}
`)
	dd := driver.GPUPipelineDesc{
		Vertex:   driver.GPUShaderStage{IR: storageMod.ir},
		Fragment: driver.GPUShaderStage{IR: storageMod.ir},
	}
	glslOnly := func(prog *shaderir.Program) (*driver.GPUPipelineArtifacts, PipelineSources) {
		art := &driver.GPUPipelineArtifacts{}
		var ps PipelineSources
		translatePipelineGLSL(prog, art, &ps)
		translatePipelineGLES(prog, art, &ps)
		return art, ps
	}
	_, err := compilePipelineArtifactsWith(dd, glslOnly)
	if err == nil {
		t.Fatal("compilePipelineArtifactsWith(GLSL/GLES-only, storage) = nil, want error")
	}
	if !errors.Is(err, ErrShaderCompile) || !errors.Is(err, ErrUnsupported) {
		t.Fatalf("compilePipelineArtifactsWith(GLSL/GLES-only, storage) = %v, want ErrShaderCompile + ErrUnsupported", err)
	}

	// Software devices execute IR directly and ignore unsupported-only native artifact failures; hardware devices do not.
	soft := &Device{adapter: AdapterInfo{API: APISoftware}}
	if !soft.allowMissingArtifacts(err) {
		t.Fatalf("software device rejected unsupported-only artifact error: %v", err)
	}
	hw := &Device{adapter: AdapterInfo{API: APIOpenGL}}
	if hw.allowMissingArtifacts(err) {
		t.Fatalf("hardware OpenGL device ignored unsupported artifact error: %v", err)
	}

	// Non-unsupported translation failures (such as a corrupt IR panic) must still fail on software devices.
	panicIR := &shaderir.Program{
		Bindings: []shaderir.Binding{{
			Kind: shaderir.BindingUniformBuffer,
			Type: shaderir.Type{Main: shaderir.Array},
		}},
		VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}},
	}
	_, panicErr := compilePipelineArtifactsWith(driver.GPUPipelineDesc{Vertex: driver.GPUShaderStage{IR: panicIR}}, glslOnly)
	if panicErr == nil || !errors.Is(panicErr, ErrShaderCompile) || errors.Is(panicErr, ErrUnsupported) {
		t.Fatalf("compilePipelineArtifactsWith(GLSL/GLES-only, panicIR) = %v, want ErrShaderCompile without ErrUnsupported", panicErr)
	}
	if soft.allowMissingArtifacts(panicErr) {
		t.Fatalf("software device ignored non-unsupported translation panic: %v", panicErr)
	}
}
