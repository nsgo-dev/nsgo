package wgsl_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
	irwgsl "github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

const fragDepthVertex = `
@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i & 1u), f32(i >> 1u), 0.5, 1.0);
}
`

// fragDepthSources writes ir in every backend's language and fails t on an error.
func fragDepthSources(t *testing.T, ir *shaderir.Program) (mslSrc, hlslSrc, glslSrc, wgslSrc string) {
	t.Helper()
	m, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	h, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	g, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	w, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	return m.Source, h.PixelSource, g.FragmentSource, w
}

func wantAll(t *testing.T, lang, src string, wants []string, unwanted ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(src, want) {
			t.Errorf("%s missing %q:\n%s", lang, want, src)
		}
	}
	for _, bad := range unwanted {
		if strings.Contains(src, bad) {
			t.Errorf("%s has %q:\n%s", lang, bad, src)
		}
	}
}

// A fragment output struct mixes @location colors with @builtin(frag_depth), which every backend writes as its depth output (#5097).
func TestFragDepthOutputBesideColor(t *testing.T) {
	prog, err := wgsl.CompilePipeline(fragDepthVertex + `
struct FOut {
	@builtin(frag_depth) depth: f32,
	@location(0) color: vec4<f32>,
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> FOut {
	var out: FOut;
	out.color = vec4<f32>(1.0, 0.0, 0.0, 1.0);
	out.depth = pos.x * 0.125;
	return out;
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	ir := prog.IR
	if got := ir.FragDepthOutput(); got != 0 {
		t.Fatalf("FragDepthOutput = %d, want 0", got)
	}
	if len(ir.FragmentOutputMeta) != 2 || ir.FragmentOutputMeta[1].Builtin != shaderir.BuiltinNone || ir.FragmentOutputMeta[1].Location != 0 {
		t.Fatalf("FragmentOutputMeta = %+v, want the depth then a color at location 0", ir.FragmentOutputMeta)
	}
	mslSrc, hlslSrc, glslSrc, wgslSrc := fragDepthSources(t, ir)
	wantAll(t, "MSL", mslSrc, []string{"float c0 [[depth(any)]];", "float4 c1 [[color(0)]];", "__fout.c0 = "})
	wantAll(t, "HLSL", hlslSrc, []string{"float c0 : SV_Depth;", "float4 c1 : SV_TARGET0;", "__fout.c0 = "})
	wantAll(t, "GLSL", glslSrc, []string{"gl_FragDepth = ", "vec4 fragColor1;"}, "fragColor0")
	wantAll(t, "WGSL", wgslSrc, []string{"@builtin(frag_depth) c0: f32,", "@location(0) c1: vec4<f32>,"})
}

// A fragment may return only its depth, as a depth pass that moves its surface does (#5097).
func TestFragDepthOnlyOutput(t *testing.T) {
	prog, err := wgsl.CompilePipeline(fragDepthVertex + `
@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @builtin(frag_depth) f32 {
	return pos.y * 0.25;
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	if got := prog.IR.FragDepthOutput(); got != 0 || len(prog.IR.FragmentOutputs) != 1 {
		t.Fatalf("FragDepthOutput = %d of %d outputs, want the only one", got, len(prog.IR.FragmentOutputs))
	}
	mslSrc, hlslSrc, glslSrc, wgslSrc := fragDepthSources(t, prog.IR)
	wantAll(t, "MSL", mslSrc, []string{"[[depth(any)]]"}, "[[color(")
	wantAll(t, "HLSL", hlslSrc, []string{"SV_Depth"}, "SV_TARGET")
	wantAll(t, "GLSL", glslSrc, []string{"gl_FragDepth = "}, "fragColor")
	wantAll(t, "WGSL", wgslSrc, []string{"@builtin(frag_depth)"}, "@location(0) c")
}

func TestFragDepthErrors(t *testing.T) {
	for _, tc := range []struct {
		name, src, want string
	}{
		{"not f32", `
struct FOut {
	@location(0) color: vec4<f32>,
	@builtin(frag_depth) depth: u32,
}
@fragment
fn fs_main() -> FOut {
	var out: FOut;
	return out;
}`, "@builtin(frag_depth) must have type f32"},
		{"twice", `
struct FOut {
	@builtin(frag_depth) a: f32,
	@builtin(frag_depth) b: f32,
}
@fragment
fn fs_main() -> FOut {
	var out: FOut;
	return out;
}`, "declares @builtin(frag_depth) twice"},
		{"fragment input", `
@fragment
fn fs_main(@builtin(frag_depth) d: f32) -> @location(0) vec4<f32> {
	return vec4<f32>(d);
}`, "d: @builtin(frag_depth) is a @fragment output, not a @fragment input"},
		{"other output builtin", `
@fragment
fn fs_main() -> @builtin(position) vec4<f32> {
	return vec4<f32>(1.0);
}`, "@builtin(position) is a @vertex output or @fragment input, not a @fragment output"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(fragDepthVertex + tc.src)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompilePipeline error = %v, want %q", err, tc.want)
			}
		})
	}
}
