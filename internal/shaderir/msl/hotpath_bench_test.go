package msl_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/spirv"
	irwgsl "github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

const benchBackendPipelineSrc = `
struct Camera {
	view_proj: mat4x4<f32>,
	eye: vec3<f32>,
	time: f32,
}

struct Light {
	pos: vec3<f32>,
	intensity: f32,
	color: vec3<f32>,
	radius: f32,
}

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

@group(0) @binding(0) var<uniform> cam: Camera;
@group(0) @binding(1) var<storage, read> lights: array<Light>;
@group(0) @binding(2) var albedo_tex: texture_2d<f32>;
@group(0) @binding(3) var albedo_samp: sampler;

fn fresnel_schlick(cos_theta: f32, f0: vec3<f32>) -> vec3<f32> {
	let x = clamp(1.0 - cos_theta, 0.0, 1.0);
	let x2 = x * x;
	return f0 + (vec3<f32>(1.0) - f0) * (x2 * x2 * x);
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.clip = cam.view_proj * vec4<f32>(in.pos, 1.0);
	out.world_pos = in.pos;
	out.normal = normalize(in.normal);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let tex = textureSample(albedo_tex, albedo_samp, in.uv);
	let n = normalize(in.normal);
	let v = normalize(cam.eye - in.world_pos);
	var lo = vec3<f32>(0.0);
	let count = min(arrayLength(&lights), 8u);
	for (var i = 0u; i < count; i = i + 1u) {
		let l = lights[i];
		let d = l.pos - in.world_pos;
		let dist2 = max(dot(d, d), 0.001);
		let ld = d * inverseSqrt(dist2);
		let ndl = max(dot(n, ld), 0.0);
		let f = fresnel_schlick(max(dot(normalize(v + ld), v), 0.0), vec3<f32>(0.04));
		lo += (tex.rgb * 0.31830989 + f * 0.25) * l.color * (l.intensity / dist2) * ndl;
	}
	return vec4<f32>(lo, tex.a);
}
`

const benchBackendShadeSrc = `
struct Uniforms {
	tint: vec4f,
	radius: f32,
	strength: f32,
}

fn shade(uv: vec2f) -> vec4f {
	let px = uniforms.radius / max(nsh.size, vec2f(1.0));
	var acc = sample_content(uv) * 0.5;
	acc += sample_content(uv + vec2f(px.x, 0.0)) * 0.25;
	acc += sample_content(uv - vec2f(px.x, 0.0)) * 0.25;
	let c = mix(acc.rgb, uniforms.tint.rgb, uniforms.strength);
	return vec4f(c, acc.a * uniforms.tint.a);
}
`

const benchBackendComputeSrc = `
struct Params {
	count: u32,
	scale: f32,
	bias: f32,
	_pad: u32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var<storage, read> src: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read_write> dst: array<vec4<f32>>;

fn step_val(v: vec4<f32>, s: f32, b: f32) -> vec4<f32> {
	let t = v * s + vec4<f32>(b);
	return t / (vec4<f32>(1.0) + abs(t));
}

@compute @workgroup_size(64, 1, 1)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let idx = gid.x;
	if (idx >= params.count) {
		return;
	}
	var acc = src[idx];
	for (var i = 0u; i < 4u; i = i + 1u) {
		acc = step_val(acc, params.scale, params.bias);
	}
	dst[idx] = acc;
}
`

func BenchmarkBackendCompilePipeline(b *testing.B) {
	pp, err := wgsl.CompilePipeline(benchBackendPipelineSrc)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("MSL", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := msl.CompilePipeline(pp.IR); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("GLSL", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := glsl.CompilePipeline(pp.IR, glsl.GLSLVersion430); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("HLSL", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := hlsl.CompilePipeline(pp.IR); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("WGSL", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := irwgsl.CompilePipeline(pp.IR); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkBackendFragment(b *testing.B) {
	prog, err := wgsl.Compile(benchBackendShadeSrc)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("MSL_Compile", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = msl.Compile(prog.IR)
		}
	})
	b.Run("MSL_Fragment", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = msl.Fragment(prog.IR, "shade0")
		}
	})
	b.Run("GLSL_Compile", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = glsl.Compile(prog.IR, glsl.GLSLVersionES300, -1)
		}
	})
	b.Run("GLSL_Fragment", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = glsl.Fragment(prog.IR, "shade0", glsl.Options{})
		}
	})
	b.Run("HLSL_Compile", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _, _, _ = hlsl.Compile(prog.IR)
		}
	})
	b.Run("HLSL_Fragment", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = hlsl.Fragment(prog.IR, "shade0", 0, 0)
		}
	})
}

func BenchmarkBackendSPIRVCompute(b *testing.B) {
	pp, err := wgsl.CompilePipeline(benchBackendComputeSrc)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := spirv.CompileCompute(pp.IR); err != nil {
			b.Fatal(err)
		}
	}
}

func shaHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

func TestBackendGoldenSnapshot(t *testing.T) {
	pp, err := wgsl.CompilePipeline(benchBackendPipelineSrc)
	if err != nil {
		t.Fatal(err)
	}
	mslPipe, err := msl.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatal(err)
	}
	glslPipe, err := glsl.CompilePipeline(pp.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatal(err)
	}
	hlslPipe, err := hlsl.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatal(err)
	}
	wgslPipe, err := irwgsl.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatal(err)
	}
	shadeProg, err := wgsl.Compile(benchBackendShadeSrc)
	if err != nil {
		t.Fatal(err)
	}
	kageProg, err := shader.CompileFragment([]byte("package main\nvar Time float\nfunc Fragment(dst vec4, pos vec2) vec4 { return image0At(pos) * abs(sin(Time)) }\n"))
	if err != nil {
		t.Fatal(err)
	}
	compPP, err := wgsl.CompilePipeline(benchBackendComputeSrc)
	if err != nil {
		t.Fatal(err)
	}
	spvMod, err := spirv.CompileCompute(compPP.IR)
	if err != nil {
		t.Fatal(err)
	}
	irBytes, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:            shaderir.KindPipeline,
		Program:         pp.IR,
		VertexEntries:   pp.VertexEntries,
		FragmentEntries: pp.FragmentEntries,
	})
	if err != nil {
		t.Fatal(err)
	}
	mslComp := msl.Compile(shadeProg.IR)
	mslFrag := msl.Fragment(shadeProg.IR, "shade0")
	glslV, glslF := glsl.Compile(shadeProg.IR, glsl.GLSLVersionES300, -1)
	glslFrag := glsl.Fragment(shadeProg.IR, "shade0", glsl.Options{})
	hlslV, hlslP, _, _ := hlsl.Compile(shadeProg.IR)
	hlslFrag := hlsl.Fragment(shadeProg.IR, "shade0", 0, 0)
	kageMSL := msl.Fragment(kageProg, "kage0")

	got := map[string]string{
		"mslPipe":   shaHex([]byte(mslPipe.Source)),
		"glslPipeV": shaHex([]byte(glslPipe.VertexSource)),
		"glslPipeF": shaHex([]byte(glslPipe.FragmentSource)),
		"hlslPipeV": shaHex([]byte(hlslPipe.VertexSource)),
		"hlslPipeP": shaHex([]byte(hlslPipe.PixelSource)),
		"wgslPipe":  shaHex([]byte(wgslPipe)),
		"spv":       shaHex(spvMod.Bytes()),
		"ir":        shaHex(irBytes),
		"mslComp":   shaHex([]byte(mslComp)),
		"mslFrag":   shaHex([]byte(mslFrag)),
		"glslV":     shaHex([]byte(glslV)),
		"glslF":     shaHex([]byte(glslF)),
		"glslFrag":  shaHex([]byte(glslFrag)),
		"hlslV":     shaHex([]byte(hlslV)),
		"hlslP":     shaHex([]byte(hlslP)),
		"hlslFrag":  shaHex([]byte(hlslFrag)),
		"kageMSL":   shaHex([]byte(kageMSL)),
	}
	want := map[string]string{
		"mslPipe":   "bea53c26a3df8673",
		"glslPipeV": "837695a29a60a5ee",
		"glslPipeF": "5cfda414e26f6239",
		"hlslPipeV": "2bb68cec633cc2d3",
		"hlslPipeP": "d7ba26ef0529da50",
		"wgslPipe":  "f0e2d26d4b0a16e5",
		"spv":       "6b8c2730d71ee2f3",
		"ir":        "211bee373cd6e71c",
		"mslComp":   "38d266fb3821dc35",
		"mslFrag":   "88799a52659c248b",
		"glslV":     "a4eb4e623fc1305c",
		"glslF":     "01837e02e47e601f",
		"glslFrag":  "4cf964445f8143fb",
		"hlslV":     "0d113f52b899c5ef",
		"hlslP":     "f2f9363c737ea162",
		"hlslFrag":  "0f85fc36373d4c16",
		"kageMSL":   "e6d9c10e38c3d9b7",
	}
	for k, w := range want {
		if g := got[k]; g != w {
			t.Errorf("golden mismatch for %s: got %s, want %s", k, g, w)
		}
	}
}
