package glsl_test

import (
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
	if !strings.Contains(desktop.FragmentSource, "layout(origin_upper_left) in vec4 gl_FragCoord;") {
		t.Errorf("desktop GLSL missing origin_upper_left:\n%s", desktop.FragmentSource)
	}
	if !strings.Contains(desktop.FragmentSource, "(dFdy(") || !strings.Contains(desktop.FragmentSource, ") * (nsgo_flipY ? 1.0 : -1.0))") {
		t.Errorf("desktop GLSL missing dFdy negated unless nsgo_flipY:\n%s", desktop.FragmentSource)
	}
	es, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("CompilePipeline(ES300): %v", err)
	}
	if strings.Contains(es.FragmentSource, "origin_upper_left") {
		t.Errorf("GLSL ES should not emit origin_upper_left:\n%s", es.FragmentSource)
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

// TestCompilePipelineFlipYUniform holds the contract a backend drawing into a top-left-origin texture relies on: each vertex exit, early returns included, negates clip-space Y before remapping depth while nsgo_flipY is set, and both stages declare the uniform (#5355).
func TestCompilePipelineFlipYUniform(t *testing.T) {
	const src = `
@vertex
fn vs(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	if (vid == 0u) {
		return vec4<f32>(-1.0, -1.0, 0.0, 1.0);
	}
	return vec4<f32>(1.0, 1.0, 0.0, 1.0);
}

@fragment
fn fs(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	return vec4<f32>(dpdy(pos.y), 0.0, 0.0, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	for _, version := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		out, err := glsl.CompilePipeline(prog.IR, version)
		if err != nil {
			t.Fatalf("CompilePipeline(%v): %v", version, err)
		}
		decl := "uniform bool " + glsl.FlipYUniform + ";"
		if !strings.Contains(out.VertexSource, decl) || !strings.Contains(out.FragmentSource, decl) {
			t.Errorf("version %v: both stages should declare %q:\n%s\n%s", version, decl, out.VertexSource, out.FragmentSource)
		}
		flip := "if (nsgo_flipY) { gl_Position.y = -gl_Position.y; }"
		depth := "gl_Position.z = gl_Position.z * 2.0 - gl_Position.w;"
		if nf, nd := strings.Count(out.VertexSource, flip), strings.Count(out.VertexSource, depth); nf < 2 || nf != nd {
			t.Errorf("version %v: %d Y flips for %d depth remaps, want one before each of at least two exits:\n%s", version, nf, nd, out.VertexSource)
		}
		for rest := out.VertexSource; strings.Contains(rest, depth); {
			i := strings.Index(rest, depth)
			if !strings.HasSuffix(strings.TrimRight(rest[:i], " \t\n"), flip) {
				t.Errorf("version %v: depth remap not preceded by the Y flip:\n%s", version, out.VertexSource)
				break
			}
			rest = rest[i+len(depth):]
		}
	}
}
