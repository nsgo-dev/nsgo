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
				"for (uint __wi = gl_LocalInvocationIndex; __wi < 3u; __wi += 8u)",
				"W1[__wi] = 0.0;",
				"for (uint __wi = gl_LocalInvocationIndex; __wi < 8u; __wi += 8u)",
				"W3[__wi] = false;",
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
