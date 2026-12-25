package wgsl_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// fragmentOnlyHelpers has a helper that discards on line 3 and one that calls it.
const fragmentOnlyHelpers = `
fn maybe_drop(x: f32) -> f32 {
	if (x < 0.0) { discard; }
	return x;
}
fn nested(x: f32) -> f32 {
	return maybe_drop(x) * 2.0;
}
`

const fragmentOnlyResources = `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler;
@group(0) @binding(2) var shadow: texture_depth_2d;
@group(0) @binding(3) var cmp: sampler_comparison;
@group(0) @binding(4) var<storage, read_write> buf: array<f32>;
`

func vertexCalling(name, x string) string {
	return `
@vertex
fn ` + name + `(@location(0) p: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(p, ` + x + `, 1.0);
}
`
}

func fragmentCalling(name, x string) string {
	return `
@fragment
fn ` + name + `(@builtin(position) p: vec4<f32>) -> @location(0) vec4<f32> {
	return vec4<f32>(` + x + `);
}
`
}

func computeCalling(name, x string) string {
	return `
@group(1) @binding(0) var<storage, read_write> out: array<f32>;
@compute @workgroup_size(1)
fn ` + name + `(@builtin(global_invocation_id) id: vec3<u32>) {
	let p = vec2<f32>(id.xy);
	out[0] = ` + x + `;
}
`
}

func wantCompileError(t *testing.T, err error, line int, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
	var e *wgsl.Error
	if !errors.As(err, &e) || e.Line != line {
		t.Fatalf("error %v is not at line %d", err, line)
	}
}

// WGSL allows discard only in functions reached from a fragment entry point, however deep the call (#6053).
func TestPipelineRefusesDiscardReachedFromOtherStages(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"vertex helper", vertexCalling("vs_main", "maybe_drop(p.x)"), "discard is not allowed in a vertex shader, and @vertex vs_main reaches it through maybe_drop"},
		{"vertex nested helper", vertexCalling("vs_main", "nested(p.x)"), "discard is not allowed in a vertex shader, and @vertex vs_main reaches it through maybe_drop"},
		{"vertex helper a fragment entry also calls", vertexCalling("vs_main", "nested(p.x)") + fragmentCalling("fs_main", "nested(p.x)"), "@vertex vs_main reaches it through maybe_drop"},
		{"compute helper", computeCalling("cs_main", "maybe_drop(p.x)"), "discard is not allowed in a compute shader, and @compute cs_main reaches it through maybe_drop"},
		{"compute nested helper", computeCalling("cs_main", "nested(p.x)"), "discard is not allowed in a compute shader, and @compute cs_main reaches it through maybe_drop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(fragmentOnlyHelpers + tc.src)
			wantCompileError(t, err, 3, tc.want)
		})
	}
}

// Built-ins that need derivatives are limited to fragment shaders as discard is, in the entry point and in a helper (#6053).
func TestPipelineRefusesDerivativesOutsideFragment(t *testing.T) {
	for name, call := range map[string]string{
		"dpdx": "dpdx(p.x)", "dpdxCoarse": "dpdxCoarse(p.x)", "dpdxFine": "dpdxFine(p.x)",
		"dpdy": "dpdy(p.x)", "dpdyCoarse": "dpdyCoarse(p.x)", "dpdyFine": "dpdyFine(p.x)",
		"fwidth": "fwidth(p.x)", "fwidthCoarse": "fwidthCoarse(p.x)", "fwidthFine": "fwidthFine(p.x)",
		"textureSample":        "textureSample(tex, samp, p).x",
		"textureSampleBias":    "textureSampleBias(tex, samp, p, 1.0).x",
		"textureSampleCompare": "textureSampleCompare(shadow, cmp, p, 0.5)",
	} {
		helper := fragmentOnlyResources + "fn helper(p: vec2<f32>) -> f32 { return " + call + "; }\n"
		for stage, entry := range map[string]func(name, x string) string{"vertex": vertexCalling, "compute": computeCalling} {
			t.Run(name+" in "+stage, func(t *testing.T) {
				_, err := wgsl.CompilePipeline(helper + entry("main", "helper(p)"))
				wantCompileError(t, err, 7, name+" is not allowed in a "+stage+" shader, and @"+stage+" main reaches it through helper")
				_, err = wgsl.CompilePipeline(fragmentOnlyResources + entry("main", call))
				if want := name + " is not allowed in a " + stage + " shader"; err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("error = %v, want %q", err, want)
				}
			})
		}
		if _, err := wgsl.CompilePipeline(helper + vertexCalling("vs_main", "0.0") + fragmentCalling("fs_main", "helper(p.xy)")); err != nil {
			t.Errorf("%s in a fragment helper: %v", name, err)
		}
	}
	explicit := fragmentOnlyResources + `
fn helper(p: vec2<f32>) -> f32 {
	return textureSampleLevel(tex, samp, p, 0.0).x + textureSampleGrad(tex, samp, p, p, p).x + textureSampleCompareLevel(shadow, cmp, p, 0.5) + textureLoad(tex, vec2<i32>(0), 0).x;
}
`
	for _, entry := range []string{vertexCalling("main", "helper(p)"), computeCalling("main", "helper(p)")} {
		if _, err := wgsl.CompilePipeline(explicit + entry); err != nil {
			t.Errorf("explicit-level sampling: %v", err)
		}
	}
}

// A helper that discards still compiles when only fragment entry points reach it, or none, beside entry points of every stage, and an alternative entry is checked when it is selected (#6053).
func TestPipelineAcceptsFragmentOnlyHelpers(t *testing.T) {
	src := fragmentOnlyHelpers +
		vertexCalling("vs_main", "0.0") + vertexCalling("vs_drop", "nested(p.x)") +
		fragmentCalling("fs_main", "nested(p.x)") + fragmentCalling("fs_direct", "maybe_drop(p.x)") +
		computeCalling("cs_main", "p.x")
	p, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	for _, fragment := range []string{"fs_main", "fs_direct"} {
		if _, err := p.SelectEntries("vs_main", fragment, ""); err != nil {
			t.Errorf("SelectEntries(vs_main, %s): %v", fragment, err)
		}
	}
	if _, err := p.SelectEntries("", "", "cs_main"); err != nil {
		t.Errorf("SelectEntries(cs_main): %v", err)
	}
	_, err = p.SelectEntries("vs_drop", "fs_main", "")
	wantCompileError(t, err, 3, "@vertex vs_drop reaches it through maybe_drop")

	if _, err := wgsl.CompilePipeline(fragmentOnlyHelpers + vertexCalling("vs_main", "0.0")); err != nil {
		t.Errorf("vertex module with an unreached helper: %v", err)
	}
	if _, err := wgsl.CompilePipeline(fragmentOnlyHelpers + fragmentCalling("fs_main", "nested(p.x)")); err != nil {
		t.Errorf("fragment module: %v", err)
	}
}
