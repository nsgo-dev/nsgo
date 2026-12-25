package wgsl_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

const builtinStageFragment = `
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0);
}
`

const builtinStageVertex = `
@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i), 0.0, 0.0, 1.0);
}
`

// A built-in in a stage or direction the WGSL spec does not allow is refused at its declaration, as Tint and Naga refuse it, rather than turned into a varying or read as a built-in input (#5912).
func TestPipelineRefusesBuiltinInWrongStage(t *testing.T) {
	for _, tc := range []struct {
		name, src, want string
		line            int
	}{
		{"front_facing vertex output", `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@builtin(front_facing) ff: bool,
}
@vertex
fn vs_main() -> VOut {
	var out: VOut;
	return out;
}` + builtinStageFragment, "ff: @builtin(front_facing) is a @fragment input, not a @vertex output", 4},
		{"frag_depth vertex output", `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@builtin(frag_depth) depth: f32,
}
@vertex
fn vs_main() -> VOut {
	var out: VOut;
	return out;
}` + builtinStageFragment, "depth: @builtin(frag_depth) is a @fragment output, not a @vertex output", 4},
		{"instance_index vertex output", `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@builtin(instance_index) inst: u32,
}
@vertex
fn vs_main() -> VOut {
	var out: VOut;
	return out;
}` + builtinStageFragment, "inst: @builtin(instance_index) is a @vertex input, not a @vertex output", 4},
		{"position vertex input", `
@vertex
fn vs_main(@builtin(position) p: vec4<f32>) -> @builtin(position) vec4<f32> {
	return p;
}` + builtinStageFragment, "p: @builtin(position) is a @vertex output or @fragment input, not a @vertex input", 3},
		{"vertex_index fragment input", builtinStageVertex + `
@fragment
fn fs_main(@builtin(vertex_index) i: u32) -> @location(0) vec4<f32> {
	return vec4<f32>(f32(i));
}`, "i: @builtin(vertex_index) is a @vertex input, not a @fragment input", 8},
		{"vertex_index fragment input struct", builtinStageVertex + `
struct FIn {
	@builtin(position) pos: vec4<f32>,
	@builtin(vertex_index) i: u32,
}
@fragment
fn fs_main(in: FIn) -> @location(0) vec4<f32> {
	return vec4<f32>(f32(in.i));
}`, "i: @builtin(vertex_index) is a @vertex input, not a @fragment input", 9},
		{"global_invocation_id fragment input", builtinStageVertex + `
@fragment
fn fs_main(@builtin(global_invocation_id) id: vec3<u32>) -> @location(0) vec4<f32> {
	return vec4<f32>(f32(id.x));
}`, "id: @builtin(global_invocation_id) is a @compute input, not a @fragment input", 8},
		{"front_facing fragment output", builtinStageVertex + `
@fragment
fn fs_main() -> @builtin(front_facing) bool {
	return true;
}`, "@builtin(front_facing) is a @fragment input, not a @fragment output", 8},
		{"sample_index vertex output", `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@builtin(sample_index) s: u32,
}
@vertex
fn vs_main() -> VOut {
	var out: VOut;
	return out;
}` + builtinStageFragment, "s: @builtin(sample_index) is a @fragment input, not a @vertex output", 4},
		{"clip_distances unsupported", `
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@builtin(clip_distances) clip: array<f32, 1>,
}
@vertex
fn vs_main() -> VOut {
	var out: VOut;
	return out;
}` + builtinStageFragment, "clip: @builtin(clip_distances) is not supported yet", 4},
		{"unknown", builtinStageVertex + `
@fragment
fn fs_main(@builtin(bogus) b: u32) -> @location(0) vec4<f32> {
	return vec4<f32>(f32(b));
}`, "b: unknown @builtin(bogus)", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompilePipeline error = %v, want %q", err, tc.want)
			}
			var serr *wgsl.Error
			if !errors.As(err, &serr) || serr.Line != tc.line {
				t.Fatalf("CompilePipeline error %v is not at line %d", err, tc.line)
			}
		})
	}
}

// A compute entry's parameters take only compute built-ins, and a vertex or fragment one names its stage (#5912).
func TestComputeRefusesBuiltinOfOtherStage(t *testing.T) {
	_, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var<storage, read_write> buf: array<u32>;
@compute @workgroup_size(1)
fn main(@builtin(vertex_index) i: u32) {
	buf[i] = 1u;
}`)
	const want = "i: @builtin(vertex_index) is a @vertex input, not a @compute input"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("CompilePipeline error = %v, want %q", err, want)
	}
}

// Every built-in in a stage and direction WGSL allows still compiles.
func TestPipelineAcceptsBuiltinsInTheirStages(t *testing.T) {
	_, err := wgsl.CompilePipeline(`
struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}
@vertex
fn vs_main(@builtin(vertex_index) v: u32, @builtin(instance_index) inst: u32) -> VOut {
	var out: VOut;
	out.pos = vec4<f32>(f32(v), f32(inst), 0.0, 1.0);
	out.uv = vec2<f32>(0.5);
	return out;
}
struct FIn {
	@builtin(position) pos: vec4<f32>,
	@builtin(front_facing) ff: bool,
	@location(0) uv: vec2<f32>,
}
struct FOut {
	@builtin(frag_depth) depth: f32,
	@location(0) color: vec4<f32>,
}
@fragment
fn fs_main(in: FIn) -> FOut {
	var out: FOut;
	out.depth = in.pos.z;
	out.color = select(vec4<f32>(0.0), vec4<f32>(in.uv, 0.0, 1.0), in.ff);
	return out;
}`)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
}
