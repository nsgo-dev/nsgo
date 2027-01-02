package glsl_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

// TestCompilePipelineZeroesWorkgroupMemory verifies that GLSL 4.30 and GLSL ES 3.10 compute shaders zero every var<workgroup> variable (atomics, scalars, bools, fixed arrays, and structs) behind memoryBarrierShared() + barrier() before the kernel body runs.
func TestCompilePipelineZeroesWorkgroupMemory(t *testing.T) {
	const src = `
struct BoolPair {
	a: bool,
	b: bool,
}

struct Mixed {
	a: bool,
	b: u32,
}

@group(0) @binding(0) var<storage, read_write> out: array<u32>;

var<workgroup> count: atomic<u32>;
var<workgroup> tile: array<f32, 3>;
var<workgroup> flag: bool;
var<workgroup> flags: array<bool, 8>;
var<workgroup> pair: BoolPair;
var<workgroup> mixed: Mixed;

@compute @workgroup_size(4, 2)
fn cs_main(@builtin(local_invocation_index) lidx: u32) {
	_ = atomicAdd(&count, 1u);
	tile[lidx % 3u] = 1.0;
	if (flag || flags[lidx] || pair.a || mixed.a) { out[lidx] = mixed.b; }
	workgroupBarrier();
	out[lidx] = atomicLoad(&count);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, tc := range []struct {
		name   string
		ver    glsl.GLSLVersion
		header string
	}{
		{"GLSL430", glsl.GLSLVersion430, "#version 430 core"},
		{"GLES310", glsl.GLSLVersionES310, "#version 310 es"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := glsl.CompilePipeline(prog.IR, tc.ver)
			if err != nil {
				t.Fatalf("glsl.CompilePipeline: %v", err)
			}
			body := out.ComputeSource
			if !strings.HasPrefix(body, tc.header+"\n") {
				t.Fatalf("compute source missing %q header:\n%s", tc.header, body)
			}
			barrierIdx := strings.Index(body, "\tmemoryBarrierShared();\n\tbarrier();")
			atomicIdx := strings.Index(body, "atomicAdd(")
			if barrierIdx < 0 || atomicIdx < 0 || barrierIdx > atomicIdx {
				t.Fatalf("kernel does not zero workgroup memory behind memoryBarrierShared() + barrier() before its body:\n%s", body)
			}
			for _, want := range []string{
				"for (uint nsgo_wi = gl_LocalInvocationIndex; nsgo_wi < 3u; nsgo_wi += 8u)",
				"W1[nsgo_wi] = 0.0;",
				"for (uint nsgo_wi = gl_LocalInvocationIndex; nsgo_wi < 8u; nsgo_wi += 8u)",
				"W3[nsgo_wi] = false;",
				"if (gl_LocalInvocationIndex == 0u)",
				"W0 = 0u;",
				"W2 = false;",
				"W4 = S0(false, false);",
				"W5 = S1(false, 0u);",
				"memoryBarrierShared(); barrier();",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("compute source missing %q:\n%s", want, body)
				}
			}
		})
	}
}

// TestCompilePipelineStorageImageAccessAndOlderRejection checks that StorageImageSlot records the declared access mode and older GLSL versions reject compute shaders.
func TestCompilePipelineStorageImageAccessAndOlderRejection(t *testing.T) {
	const src = `
@group(0) @binding(0) var outTex: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	textureStore(outTex, vec2<i32>(i32(gid.x), i32(gid.y)), vec4<f32>(1.0, 0.0, 0.0, 1.0));
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, oldVer := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		if _, err := glsl.CompilePipeline(prog.IR, oldVer); err == nil {
			t.Errorf("expected error compiling compute shader for version %d", oldVer)
		}
	}
	out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline(430): %v", err)
	}
	if len(out.StorageImages) != 1 || out.StorageImages[0].Access != shaderir.StorageAccessWrite || out.StorageImages[0].Slot != 0 {
		t.Fatalf("StorageImages = %+v, want 1 write-only image at slot 0", out.StorageImages)
	}
}

func TestCompilePipelinePreciseMath(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> out: array<f32>;
var<private> pFloat: f32;
var<private> pInt: i32;

@compute @workgroup_size(1)
fn main() {
	let a = pFloat * 2.0 + 1.0;
	let b = pInt + 1;
	out[0] = a + f32(b);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	preciseOut, err := glsl.CompilePipelineWithOptions(prog.IR, glsl.GLSLVersion430, glsl.PipelineOptions{PreciseMath: true})
	if err != nil {
		t.Fatalf("CompilePipelineWithOptions(PreciseMath=true): %v", err)
	}
	if !strings.Contains(preciseOut.ComputeSource, "precise float P0;") {
		t.Errorf("expected precise qualifier on float private variable:\n%s", preciseOut.ComputeSource)
	}
	if strings.Contains(preciseOut.ComputeSource, "precise int P1;") {
		t.Errorf("unexpected precise qualifier on integer private variable:\n%s", preciseOut.ComputeSource)
	}
	defaultOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	if strings.Contains(defaultOut.ComputeSource, "precise ") {
		t.Errorf("unexpected precise qualifier when PreciseMath is false:\n%s", defaultOut.ComputeSource)
	}
}

func TestCompilePipelinePreciseMathAcrossVersions(t *testing.T) {
	const renderSrc = `
struct Params {
	zero: u32,
	pad0: u32,
	pad1: u32,
	pad2: u32,
}

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) @interpolate(flat) val: vec4<f32>,
}

@group(0) @binding(0) var<uniform> params: Params;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> VSOut {
	var out: VSOut;
	let a = bitcast<f32>(0x3f800001u + params.zero);
	let c = bitcast<f32>(0x3f800002u + params.zero);
	let d = a * a - c;
	out.pos = vec4<f32>(f32(vid), d, 0.0, 1.0);
	out.val = vec4<f32>(d, 0.0, 0.0, 1.0);
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	let a = bitcast<f32>(0x3f800001u + params.zero);
	let c = bitcast<f32>(0x3f800002u + params.zero);
	let diff = a * a - c;
	return vec4<f32>(diff, in.val.x, 0.0, 1.0);
}
`
	renderProg, err := wgsl.CompilePipeline(renderSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline render: %v", err)
	}
	for _, tc := range []struct {
		name        string
		version     glsl.GLSLVersion
		opts        glsl.PipelineOptions
		wantHeader  string
		wantExt     string
		wantPrecise bool
		wantESBase  bool
	}{
		{
			name:        "GLES320Core",
			version:     glsl.GLSLVersionES320,
			opts:        glsl.PipelineOptions{PreciseMath: true},
			wantHeader:  "#version 320 es\n",
			wantPrecise: true,
			wantESBase:  true,
		},
		{
			name:        "GLES310EXTShader5",
			version:     glsl.GLSLVersionES310,
			opts:        glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_EXT_gpu_shader5"},
			wantHeader:  "#version 310 es\n#extension GL_EXT_gpu_shader5 : require\n",
			wantExt:     "GL_EXT_gpu_shader5",
			wantPrecise: true,
			wantESBase:  true,
		},
		{
			name:        "GLES310OESShader5",
			version:     glsl.GLSLVersionES310,
			opts:        glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_OES_gpu_shader5"},
			wantHeader:  "#version 310 es\n#extension GL_OES_gpu_shader5 : require\n",
			wantExt:     "GL_OES_gpu_shader5",
			wantPrecise: true,
			wantESBase:  true,
		},
		{
			name:        "GLES310NoExt",
			version:     glsl.GLSLVersionES310,
			opts:        glsl.PipelineOptions{PreciseMath: true},
			wantHeader:  "#version 310 es\n",
			wantPrecise: false,
			wantESBase:  true,
		},
		{
			name:        "GLES300Ignored",
			version:     glsl.GLSLVersionES300,
			opts:        glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_EXT_gpu_shader5"},
			wantHeader:  "#version 300 es\n",
			wantPrecise: false,
			wantESBase:  true,
		},
		{
			name:        "GL400Core",
			version:     glsl.GLSLVersion400,
			opts:        glsl.PipelineOptions{PreciseMath: true},
			wantHeader:  "#version 400 core\n",
			wantPrecise: true,
		},
		{
			name:        "GL330ARBShader5",
			version:     glsl.GLSLVersionDefault,
			opts:        glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_ARB_gpu_shader5"},
			wantHeader:  "#version 330 core\n#extension GL_ARB_gpu_shader5 : require\n",
			wantExt:     "GL_ARB_gpu_shader5",
			wantPrecise: true,
		},
		{
			name:        "GL330NoExt",
			version:     glsl.GLSLVersionDefault,
			opts:        glsl.PipelineOptions{PreciseMath: true},
			wantHeader:  "#version 330 core\n",
			wantPrecise: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := glsl.CompilePipelineWithOptions(renderProg.IR, tc.version, tc.opts)
			if err != nil {
				t.Fatalf("CompilePipelineWithOptions: %v", err)
			}
			for _, stage := range []struct {
				name, src string
			}{
				{"vertex", out.VertexSource},
				{"fragment", out.FragmentSource},
			} {
				if !strings.HasPrefix(stage.src, tc.wantHeader) {
					t.Errorf("%s missing header %q:\n%s", stage.name, tc.wantHeader, stage.src)
				}
				if tc.wantExt == "" && strings.Contains(stage.src, "#extension ") {
					t.Errorf("%s unexpected #extension directive:\n%s", stage.name, stage.src)
				}
				if got := strings.Contains(stage.src, "precise "); got != tc.wantPrecise {
					t.Errorf("%s precise present = %t, want %t:\n%s", stage.name, got, tc.wantPrecise, stage.src)
				}
			}
			if tc.wantPrecise {
				if !strings.Contains(out.VertexSource, "precise gl_Position;") {
					t.Errorf("vertex missing precise gl_Position:\n%s", out.VertexSource)
				}
				if !strings.Contains(out.VertexSource, "precise flat out vec4 v0;") {
					t.Errorf("vertex missing precise flat out varying:\n%s", out.VertexSource)
				}
				if !strings.Contains(out.FragmentSource, "precise layout(location = 0) out vec4 fragColor;") {
					t.Errorf("fragment missing precise layout(location = 0) out:\n%s", out.FragmentSource)
				}
				// Fragment input varyings must never be qualified with precise.
				if strings.Contains(out.FragmentSource, "precise flat in") || strings.Contains(out.FragmentSource, "precise in ") {
					t.Errorf("fragment input must not be qualified precise:\n%s", out.FragmentSource)
				}
			}
			if tc.wantESBase && !strings.Contains(out.VertexSource, "nsgo_base.x") {
				t.Errorf("ES vertex shader missing nsgo_base.x for vertex_index:\n%s", out.VertexSource)
			}
		})
	}

	// Compute shaders support precise on GLSL ES 3.20 and GLSL ES 3.10 + EXT/OES_gpu_shader5, and reject GLSL 4.00.
	const compSrc = `
@group(0) @binding(0) var<storage, read_write> out: array<f32>;

@compute @workgroup_size(1)
fn main() {
	let a = out[0];
	let diff = a * a - out[1];
	out[0] = diff;
}
`
	compProg, err := wgsl.CompilePipeline(compSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline compute: %v", err)
	}
	if _, err := glsl.CompilePipelineWithOptions(compProg.IR, glsl.GLSLVersion400, glsl.PipelineOptions{PreciseMath: true}); err == nil {
		t.Fatal("expected GLSL 4.00 compute shader to fail")
	}
	for _, tc := range []struct {
		name       string
		version    glsl.GLSLVersion
		opts       glsl.PipelineOptions
		wantHeader string
	}{
		{"GLES320Compute", glsl.GLSLVersionES320, glsl.PipelineOptions{PreciseMath: true}, "#version 320 es\n"},
		{"GLES310EXTCompute", glsl.GLSLVersionES310, glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_EXT_gpu_shader5"}, "#version 310 es\n#extension GL_EXT_gpu_shader5 : require\n"},
		{"GLES310OESCompute", glsl.GLSLVersionES310, glsl.PipelineOptions{PreciseMath: true, PreciseExtension: "GL_OES_gpu_shader5"}, "#version 310 es\n#extension GL_OES_gpu_shader5 : require\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := glsl.CompilePipelineWithOptions(compProg.IR, tc.version, tc.opts)
			if err != nil {
				t.Fatalf("CompilePipelineWithOptions: %v", err)
			}
			if !strings.HasPrefix(out.ComputeSource, tc.wantHeader) {
				t.Errorf("compute missing header %q:\n%s", tc.wantHeader, out.ComputeSource)
			}
			if !strings.Contains(out.ComputeSource, "precise float ") {
				t.Errorf("compute missing precise qualifier:\n%s", out.ComputeSource)
			}
		})
	}
}

func TestCompilePipelineNoReservedDoubleUnderscore(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> out: array<atomic<u32>>;
var<workgroup> sharedArr: array<u32, 32>;

@compute @workgroup_size(4)
fn main(@builtin(local_invocation_index) idx: u32) {
	var localArr: array<u32, 24>;
	localArr[idx] = idx;
	sharedArr[idx] = localArr[idx];
	workgroupBarrier();
	let res = atomicCompareExchangeWeak(&out[0], 0u, sharedArr[idx]);
	if (res.exchanged) {
		atomicStore(&out[1], res.old_value);
	}
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	if strings.Contains(out.ComputeSource, "__") {
		t.Fatalf("GLSL output contains reserved '__' identifier:\n%s", out.ComputeSource)
	}
}

func TestCompilePipelineDesktopFragmentDerivativesAndFragCoord(t *testing.T) {
	const src = `
@vertex
fn vs(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let dy = dpdy(pos.y);
	return vec4<f32>(pos.x, dy, 0.0, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	desktop, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline(430): %v", err)
	}
	es, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("CompilePipeline(ES300): %v", err)
	}
	// Both count the position and dpdy from the target's top, in either row order glsl.RowsUniform tells.
	for name, src := range map[string]string{"desktop": desktop.FragmentSource, "ES": es.FragmentSource} {
		for _, want := range []string{
			"uniform int nsgo_rows;",
			"nsgo_rows > 0 ? float(nsgo_rows) - gl_FragCoord.y : gl_FragCoord.y",
			"(dFdy(",
			" * (nsgo_rows < 0 ? 1.0 : -1.0))",
		} {
			if !strings.Contains(src, want) {
				t.Errorf("%s GLSL missing %q:\n%s", name, want, src)
			}
		}
		if strings.Contains(src, "origin_upper_left") {
			t.Errorf("%s GLSL counts gl_FragCoord from the top itself:\n%s", name, src)
		}
	}
}

func TestCompilePipelineZeroValueStruct(t *testing.T) {
	const src = `
struct Inner { v: vec2<f32>, }
struct Outer { n: u32, inner: Inner, list: array<f32, 2>, }

@group(0) @binding(0) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(1)
fn main() {
	var cur = Outer(1u, Inner(vec2<f32>(1.0)), array<f32, 2>(1.0, 2.0));
	cur = Outer();
	out[0] = cur.n;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline(430): %v", err)
	}
	// GLSL has no constructor without arguments.
	if want := "S1(0u, S0(vec2(0.0)), float[2](0.0, 0.0))"; !strings.Contains(out.ComputeSource, want) {
		t.Errorf("GLSL missing %q:\n%s", want, out.ComputeSource)
	}
}

func TestCompilePipelineIndexedStructAssignmentLowering(t *testing.T) {
	const src = `
struct Item {
	a: u32,
	b: vec3<f32>,
}

@group(0) @binding(0) var<storage, read_write> out: array<f32>;
var<private> stack: array<Item, 8>;

fn makeItem(i: u32) -> Item {
	return Item(i, vec3<f32>(f32(i), 1.0, 2.0));
}

@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let idx = gid.x & 7u;
	stack[idx] = makeItem(gid.x);
	out[0] = stack[idx].b.x;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline(430): %v", err)
	}
	for _, want := range []string{"uint nsgo_idx =", "S0 nsgo_val =", "(P0)[nsgo_idx].M0 = nsgo_val.M0;", "(P0)[nsgo_idx].M1 = nsgo_val.M1;"} {
		if !strings.Contains(out.ComputeSource, want) {
			t.Errorf("indexed struct assignment missing %q:\n%s", want, out.ComputeSource)
		}
	}
}

func TestCompilePipelineComputeIntImmWorkaround(t *testing.T) {
	const withHelper = `
@group(0) @binding(0) var<storage, read_write> out: array<i32>;

fn cell(x: f32) -> i32 {
	return i32(floor(x));
}

@compute @workgroup_size(1)
fn main() {
	let a = cell(5.3);
	let b = cell(7.1);
	out[0] = (a + 1) + b;
}
`
	prog, err := wgsl.CompilePipeline(withHelper)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline(430): %v", err)
	}
	for _, want := range []string{"uint nsgo_zu = 0u;", "nsgo_zu = uint(gl_NumWorkGroups.x == 0u);", "(1 + int(nsgo_zu))"} {
		if !strings.Contains(out.ComputeSource, want) {
			t.Errorf("compute shader with helper missing %q:\n%s", want, out.ComputeSource)
		}
	}

	const noHelper = `
@group(0) @binding(0) var<storage, read_write> out: array<i32>;
@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	out[0] = i32(gid.x) + 1;
}
`
	prog2, err := wgsl.CompilePipeline(noHelper)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline(noHelper): %v", err)
	}
	out2, err := glsl.CompilePipeline(prog2.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("CompilePipeline(430, noHelper): %v", err)
	}
	if strings.Contains(out2.ComputeSource, "nsgo_zu") {
		t.Errorf("compute shader without helper functions should not emit nsgo_zu:\n%s", out2.ComputeSource)
	}
}

func TestCompilePipelineESSamplersAreHighPrecision(t *testing.T) {
	const src = `
@group(0) @binding(0) var data: texture_2d<f32>;
@group(0) @binding(1) var sky: texture_cube<f32>;
@group(0) @binding(2) var samp: sampler;

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i), 0.0, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return textureLoad(data, vec2<i32>(0, 0), 0) + textureSample(sky, samp, vec3<f32>(0.0, 0.0, 1.0));
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []glsl.GLSLVersion{glsl.GLSLVersionES300, glsl.GLSLVersionES310} {
		out, err := glsl.CompilePipeline(prog.IR, version)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"precision highp sampler2D;", "precision highp samplerCube;"} {
			if !strings.Contains(out.FragmentSource, want) {
				t.Errorf("version %v lacks %q:\n%s", version, want, out.FragmentSource)
			}
		}
	}
}

// handleParamsWGSL is the canonical helper-parameter case from
// gpu/handle_params_test.go: helpers take textures, depth textures and
// samplers, some through another helper, and are called with different
// bindings (#6066).
const handleParamsWGSL = `
@group(0) @binding(0) var depth_a: texture_depth_2d;
@group(0) @binding(1) var depth_b: texture_depth_2d;
@group(0) @binding(2) var samp: sampler;
@group(0) @binding(3) var color_a: texture_2d<f32>;
@group(0) @binding(4) var color_b: texture_2d<f32>;
@group(0) @binding(5) var shadow_samp: sampler_comparison;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.uv = pos * vec2<f32>(0.5, -0.5) + vec2<f32>(0.5, 0.5);
	return out;
}

fn read_depth(tex: texture_depth_2d, uv: vec2<f32>) -> f32 {
	return textureSampleLevel(tex, samp, uv, 0);
}

fn lit(tex: texture_depth_2d, s: sampler_comparison, uv: vec2<f32>, ref: f32) -> f32 {
	return textureSampleCompareLevel(tex, s, uv, ref);
}

fn read_color(tex: texture_2d<f32>, s: sampler, uv: vec2<f32>) -> vec4<f32> {
	return textureSampleLevel(tex, s, uv, 0.0);
}

fn read_color_twice_removed(tex: texture_2d<f32>, s: sampler, uv: vec2<f32>) -> vec4<f32> {
	return read_color(tex, s, uv);
}

fn width_of(tex: texture_2d<f32>) -> f32 {
	return f32(textureDimensions(tex).x);
}

fn texel(tex: texture_2d<f32>) -> vec4<f32> {
	return textureLoad(tex, vec2<i32>(0, 0), 0);
}

@fragment
fn fs_depth(in: VOut) -> @location(0) vec4<f32> {
	let a = read_depth(depth_a, in.uv);
	let b = read_depth(depth_b, in.uv);
	return vec4<f32>(a, b, lit(depth_a, shadow_samp, in.uv, 0.5), lit(depth_b, shadow_samp, in.uv, 0.5));
}

@fragment
fn fs_color(in: VOut) -> @location(0) vec4<f32> {
	let a = read_color(color_a, samp, in.uv);
	let b = read_color_twice_removed(color_b, samp, in.uv);
	return vec4<f32>(a.r, b.r, width_of(color_b) / 8.0, texel(color_b).g);
}
`

// TestCompilePipelineHelperHandleParameters checks that WGSL helpers taking
// textures or samplers emit valid GLSL that samples, loads and measures the
// concrete bindings each call passes, including depth and comparison
// samplers, textureLoad, textureDimensions and nested helpers (#6066).
func TestCompilePipelineHelperHandleParameters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(handleParamsWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	if prog.SelectEntries == nil {
		t.Fatal("SelectEntries is nil for a module with two fragment entries")
	}

	cases := []struct {
		entry string
		wants []string
		pairs map[string]struct {
			hasSampler bool
			comparison bool
			texture    shaderir.BasicType
		}
	}{
		{
			entry: "fs_depth",
			wants: []string{
				"uniform sampler2D S_t0_s2;",
				"uniform sampler2D S_t1_s2;",
				"uniform sampler2DShadow S_t0_s5;",
				"uniform sampler2DShadow S_t1_s5;",
				"textureLod(S_t0_s2, l1, float(0)).r",
				"textureLod(S_t1_s2, l1, float(0)).r",
				"textureGrad(S_t0_s5, vec3(l2, l3), vec2(0.0), vec2(0.0))",
				"textureGrad(S_t1_s5, vec3(l2, l3), vec2(0.0), vec2(0.0))",
			},
			pairs: map[string]struct {
				hasSampler bool
				comparison bool
				texture    shaderir.BasicType
			}{
				"S_t0_s2": {true, false, shaderir.TextureDepth2D},
				"S_t1_s2": {true, false, shaderir.TextureDepth2D},
				"S_t0_s5": {true, true, shaderir.TextureDepth2D},
				"S_t1_s5": {true, true, shaderir.TextureDepth2D},
			},
		},
		{
			entry: "fs_color",
			wants: []string{
				"uniform sampler2D S_t3_s2;",
				"uniform sampler2D S_t4_s2;",
				"uniform sampler2D S_t4_raw;",
				"textureLod(S_t3_s2, l2, 0.0)",
				"textureLod(S_t4_s2, l2, 0.0)",
				"return F2_4_2(l2);",
				"uvec2(textureSize(S_t4_raw, 0))",
				"texelFetch(S_t4_raw, ivec2(ivec2(0, 0)), int(0))",
			},
			pairs: map[string]struct {
				hasSampler bool
				comparison bool
				texture    shaderir.BasicType
			}{
				"S_t3_s2":  {true, false, shaderir.Texture2D},
				"S_t4_s2":  {true, false, shaderir.Texture2D},
				"S_t4_raw": {false, false, shaderir.Texture2D},
			},
		},
	}

	for _, version := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		for _, tc := range cases {
			t.Run(tc.entry, func(t *testing.T) {
				ir, err := prog.SelectEntries("", tc.entry, "")
				if err != nil {
					t.Fatalf("SelectEntries(%s): %v", tc.entry, err)
				}
				out, err := glsl.CompilePipeline(ir, version)
				if err != nil {
					t.Fatalf("glsl.CompilePipeline: %v", err)
				}
				src := out.FragmentSource
				if strings.Contains(src, "?(unknown type") || strings.Contains(src, "?(") {
					t.Fatalf("GLSL contains a placeholder for an unknown type or expression:\n%s", src)
				}
				for _, want := range tc.wants {
					if !strings.Contains(src, want) {
						t.Errorf("GLSL missing %q:\n%s", want, src)
					}
				}
				if len(out.SamplerPairs) != len(tc.pairs) {
					t.Errorf("SamplerPairs = %+v, want %d pairs", out.SamplerPairs, len(tc.pairs))
				}
				for _, sp := range out.SamplerPairs {
					want, ok := tc.pairs[sp.Name]
					if !ok {
						t.Errorf("unexpected sampler pair %+v", sp)
						continue
					}
					if sp.HasSampler != want.hasSampler || sp.Comparison != want.comparison || sp.TextureType != want.texture {
						t.Errorf("sampler pair %s = {HasSampler:%v Comparison:%v TextureType:%v}, want {HasSampler:%v Comparison:%v TextureType:%v}",
							sp.Name, sp.HasSampler, sp.Comparison, sp.TextureType, want.hasSampler, want.comparison, want.texture)
					}
				}
			})
		}
	}
}

// TestDrawBasesOnlyWhereRead checks that a vertex stage has the uniform block of a draw's bases only if it reads an index OpenGL leaves one out of: instance_index, and on OpenGL ES vertex_index.
func TestDrawBasesOnlyWhereRead(t *testing.T) {
	for _, tc := range []struct {
		param       string
		desktop, es bool
	}{
		{"@location(0) i: f32", false, false},
		{"@builtin(vertex_index) i: u32", false, true},
		{"@builtin(instance_index) i: u32", true, true},
	} {
		prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var<uniform> u: vec4<f32>;
@vertex fn vs(` + tc.param + `) -> @builtin(position) vec4<f32> { return u * f32(i); }
@fragment fn fs() -> @location(0) vec4<f32> { return u; }`)
		if err != nil {
			t.Fatal(err)
		}
		for version, want := range map[glsl.GLSLVersion]bool{glsl.GLSLVersionDefault: tc.desktop, glsl.GLSLVersion430: tc.desktop, glsl.GLSLVersionES300: tc.es, glsl.GLSLVersionES310: tc.es} {
			out, err := glsl.CompilePipeline(prog.IR, version)
			if err != nil {
				t.Fatal(err)
			}
			listed := slices.Contains(out.UniformBlocks, glsl.UniformBlockSlot{Group: shaderir.DrawBaseGroup, BlockName: "nsgo_DrawBase", Slot: 1})
			if declared := strings.Contains(out.VertexSource, "uniform nsgo_DrawBase {"); listed != want || declared != want {
				t.Errorf("%s, version %v: listed %t, declared %t, want %t:\n%s", tc.param, version, listed, declared, want, out.VertexSource)
			}
			if strings.Contains(out.FragmentSource, "nsgo_DrawBase") {
				t.Errorf("%s, version %v: the fragment stage has it too", tc.param, version)
			}
		}
	}
}

func TestCompilePipelinePrunesUnreachedStageHelpers(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> out: array<f32>;
var<workgroup> tile: array<f32, 4>;

fn maybe_drop(x: f32) {
	if (x < 0.0) {
		discard;
	}
}

fn frag_helper(x: f32) -> vec4<f32> {
	maybe_drop(x);
	return vec4<f32>(dpdx(x), 0.0, 0.0, 1.0);
}

fn touch_wg(i: u32) -> f32 {
	return tile[i];
}

@vertex
fn vs_main(@location(0) p: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(p, 0.0, 1.0);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	return frag_helper(pos.x);
}

@compute @workgroup_size(4)
fn cs_main(@builtin(local_invocation_index) idx: u32) {
	tile[idx] = 1.0;
	workgroupBarrier();
	out[idx] = touch_wg(idx);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersion430, glsl.GLSLVersionES310} {
		out, err := glsl.CompilePipeline(prog.IR, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		for _, forbidden := range []string{"discard", "dFdx", "W0["} {
			if strings.Contains(out.VertexSource, forbidden) {
				t.Errorf("version %v vertex source contains %q:\n%s", ver, forbidden, out.VertexSource)
			}
		}
		if !strings.Contains(out.FragmentSource, "discard;") || !strings.Contains(out.FragmentSource, "dFdx(") {
			t.Errorf("version %v fragment source missing discard or dFdx:\n%s", ver, out.FragmentSource)
		}
		if strings.Contains(out.FragmentSource, "W0[") {
			t.Errorf("version %v fragment source contains workgroup access:\n%s", ver, out.FragmentSource)
		}
		for _, forbidden := range []string{"discard", "dFdx"} {
			if strings.Contains(out.ComputeSource, forbidden) {
				t.Errorf("version %v compute source contains %q:\n%s", ver, forbidden, out.ComputeSource)
			}
		}
		if !strings.Contains(out.ComputeSource, "W0[") {
			t.Errorf("version %v compute source missing workgroup helper:\n%s", ver, out.ComputeSource)
		}
	}
}

func TestCompilePipelineWGSLUniformLayouts(t *testing.T) {
	t.Run("matCx2_offsets_and_trailing_scalars", func(t *testing.T) {
		const src = `
struct Inner {
	m: mat2x2<f32>,
	s: f32,
	k: u32,
}

struct Uniforms {
	lead: vec2<f32>,
	m22: mat2x2<f32>,
	m32: mat3x2<f32>,
	m42: mat4x2<f32>,
	inner: Inner,
	after: vec4<f32>,
	mats: array<mat2x2<f32>, 3>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var<uniform> tiny: vec2<f32>;

fn evalInner(x: Inner, v: vec2<f32>) -> vec2<f32> {
	return x.m * v + vec2<f32>(x.s, f32(x.k));
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	let col = u.m32[vid % 3u];
	let arrMat = u.mats[vid % 3u];
	let a = u.m22 * u.lead + col + u.m42 * u.after + arrMat * tiny;
	let b = evalInner(u.inner, a);
	return vec4<f32>(b, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.m22[1], tiny);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		// Check WGSL byte offsets:
		// lead:0(8), m22:8(16), m32:24(24), m42:48(32), inner:80(24, padded to 112), after:112(16), mats:128(48) -> total 176 bytes = 11 uvec4s.
		uType := prog.IR.Bindings[0].Type
		wantOffsets := []int{0, 8, 24, 48, 80, 112, 128}
		for i, want := range wantOffsets {
			if got := uType.StorageStructFieldOffset(i); got != want {
				t.Fatalf("field %d offset = %d, want %d", i, got, want)
			}
		}
		if got := uType.StorageSizeBytes(); got != 176 {
			t.Fatalf("Uniforms size = %d, want 176", got)
		}

		for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300, glsl.GLSLVersion430, glsl.GLSLVersionES310} {
			out, err := glsl.CompilePipeline(prog.IR, ver)
			if err != nil {
				t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
			}
			for _, src := range []string{out.VertexSource, out.FragmentSource} {
				if strings.Contains(src, "__") {
					t.Errorf("version %v emitted reserved '__':\n%s", ver, src)
				}
			}
			for _, want := range []string{
				"uvec4 B0[11];",
				"uvec4 B1[1];",
				// m22 at offset 8 straddles B0[0].zw and B0[1].xy.
				"mat2(uintBitsToFloat(B0[0].zw), uintBitsToFloat(B0[1].xy))",
				// m42 at offset 48 starts at B0[3].xy .. B0[4].zw.
				"mat4x2(uintBitsToFloat(B0[3].xy), uintBitsToFloat(B0[3].zw), uintBitsToFloat(B0[4].xy), uintBitsToFloat(B0[4].zw))",
				// Dynamic column index into m32 uses 8-byte vec2 helper.
				"uvec2 nsgo_uw2_0(uint off)",
				"uintBitsToFloat(nsgo_uw2_0(",
				// Whole-struct Inner loaded via helper at offset 80u.
				"nsgo_uload_B0_",
				"(80u)",
				// Dynamic array<mat2x2<f32>, 3> loads 16-byte-strided elements.
				" * 16u",
			} {
				if !strings.Contains(out.VertexSource, want) {
					t.Errorf("version %v VS missing %q:\n%s", ver, want, out.VertexSource)
				}
			}
			// Fragment reads u.m22[1] at constant byte offset 8 + 8 = 16 -> B0[1].xy, and tiny at B1[0].xy.
			for _, want := range []string{
				"uintBitsToFloat(B0[1].xy)",
				"uintBitsToFloat(B1[0].xy)",
			} {
				if !strings.Contains(out.FragmentSource, want) {
					t.Errorf("version %v FS missing %q:\n%s", ver, want, out.FragmentSource)
				}
			}
		}
	})

	t.Run("sub_16_and_non_multiple_16_uniform_structs", func(t *testing.T) {
		const src = `
struct Pair { x: f32, y: f32 }
struct Five { v: vec4<f32>, tail: f32 }
struct MatAndScalar { m: mat2x2<f32>, s: i32 }

@group(0) @binding(0) var<uniform> p: Pair;
@group(0) @binding(1) var<uniform> f: Five;
@group(0) @binding(2) var<uniform> ms: MatAndScalar;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let r = ms.m * vec2<f32>(p.x, p.y);
	return vec4<f32>(r, f.tail + f32(ms.s), f.v.w);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		if got := prog.IR.Bindings[0].Type.StorageSizeBytes(); got != 8 {
			t.Fatalf("Pair size = %d, want 8", got)
		}
		if got := prog.IR.Bindings[1].Type.StorageSizeBytes(); got != 32 {
			t.Fatalf("Five size = %d, want 32 (vec4 align 16)", got)
		}
		if got := prog.IR.Bindings[2].Type.StorageSizeBytes(); got != 24 {
			t.Fatalf("MatAndScalar size = %d, want 24", got)
		}
		out, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionES300)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"uvec4 B0[1];",
			"uvec4 B1[2];",
			"uvec4 B2[2];",
			"uintBitsToFloat(B0[0].x)",
			"uintBitsToFloat(B0[0].y)",
			"uintBitsToFloat(B1[1].x)",
			"mat2(uintBitsToFloat(B2[0].xy), uintBitsToFloat(B2[0].zw))",
			"int(B2[1].x)",
		} {
			if !strings.Contains(out.FragmentSource, want) {
				t.Errorf("ES300 FS missing %q:\n%s", want, out.FragmentSource)
			}
		}
	})

	t.Run("direct_ir_scalar_array_and_unaligned_nested_struct", func(t *testing.T) {
		// Direct shaderir.Program testing 4-byte-strided uniform array dynamic indexing
		// to verify the generic word reader handles arbitrary strides cleanly.
		arrType := shaderir.Type{Main: shaderir.Array, Length: 4, Sub: []shaderir.Type{{Main: shaderir.Float}}}
		p := &shaderir.Program{
			Bindings: []shaderir.Binding{{
				Group:   0,
				Binding: 0,
				Kind:    shaderir.BindingUniformBuffer,
				Type:    arrType,
			}},
			FragmentEntry: "fs",
			FragmentFunc: shaderir.FragmentFunc{
				Block: &shaderir.Block{
					LocalVars: []shaderir.Type{{Main: shaderir.Uint}},
					Stmts: []shaderir.Stmt{
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 1},
								{Type: shaderir.NumberExpr, Const: shaderir.MakeInt64(2), Unsigned: true},
							},
						},
						{
							Type: shaderir.Return,
							Exprs: []shaderir.Expr{{
								Type: shaderir.Call,
								Exprs: []shaderir.Expr{
									{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F},
									{
										Type: shaderir.Index,
										Exprs: []shaderir.Expr{
											{Type: shaderir.BindingVariable, Index: 0},
											{Type: shaderir.LocalVariable, Index: 1},
										},
									},
									{Type: shaderir.NumberExpr, Const: shaderir.MakeFloat64(0)},
									{Type: shaderir.NumberExpr, Const: shaderir.MakeFloat64(0)},
									{Type: shaderir.NumberExpr, Const: shaderir.MakeFloat64(1)},
								},
							}},
						},
					},
				},
			},
		}
		out, err := glsl.CompilePipeline(p, glsl.GLSLVersionES300)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"uvec4 B0[1];",
			"uint nsgo_uw0(uint off)",
			"uintBitsToFloat(nsgo_uw0(uint(l1) * 4u))",
		} {
			if !strings.Contains(out.FragmentSource, want) {
				t.Errorf("ES300 FS missing %q:\n%s", want, out.FragmentSource)
			}
		}
	})
}
