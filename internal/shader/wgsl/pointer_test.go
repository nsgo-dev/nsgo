package wgsl_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
	wgslout "github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

func TestPointerParametersStandalone(t *testing.T) {
	const src = `
struct State {
	pos: vec2f,
	weights: array<f32, 3>,
	count: i32,
}

alias StatePtr = ptr<function, State>;

var<private> g_accum: f32 = 0.25;
var<private> g_arr: array<f32, 2> = array<f32, 2>(1.0, 2.0);

fn bump_scalar(p: ptr<function, f32, read_write>, d: f32) -> f32 {
	*p += d;
	return *p;
}

fn bump_int(n: ptr<function, i32>) {
	(*n)++;
}

fn scale_arr(a: ptr<function, array<f32, 3>>, k: f32) {
	for (var i = 0; i < 3; i++) {
		a[i] *= k;
		(*a)[i] += 0.1;
	}
}

fn step_inner(s: StatePtr, delta: f32) -> f32 {
	s.pos.x += delta;
	(*s).pos.y -= delta;
	bump_int(&s.count);
	scale_arr(&(*s).weights, 2.0);
	return bump_scalar(&s.weights[0], 0.5);
}

fn step_outer(s: ptr<function, State>, delta: f32) -> f32 {
	return step_inner(s, delta);
}

fn add_private(p: ptr<private, f32, read_write>, v: f32) {
	*p = *p + v;
}

fn add_private_arr(a: ptr<private, array<f32, 2>>) {
	add_private(&a[0], 0.5);
	a[1] += 1.0;
}

fn shade(uv: vec2f) -> vec4f {
	var st = State(uv, array<f32, 3>(0.1, 0.2, 0.3), 0);
	let lp = &st;
	let r = step_outer(lp, 0.25);
	add_private(&g_accum, 0.5);
	add_private_arr(&g_arr);
	var arr_copy = array<f32, 3>(1.0, 2.0, 3.0);
	let ap = &arr_copy;
	*ap = st.weights;
	return vec4f(r, st.pos.x + g_accum, g_arr[0] + ap[1], f32(st.count));
}
`
	p, err := wgsl.Compile(src)
	if err != nil {
		t.Fatalf("Compile standalone pointers: %v", err)
	}

	mslSrc := msl.Fragment(p.IR, "f")
	hlslSrc := hlsl.Fragment(p.IR, "f", 0, 1)
	glslSrc := glsl.Fragment(p.IR, "f", glsl.Options{Block: "U"})

	for lang, out := range map[string]string{
		"msl":  mslSrc,
		"hlsl": hlslSrc,
		"glsl": glslSrc,
	} {
		if strings.Contains(out, "?(") {
			t.Errorf("%s contains invalid output:\n%s", lang, out)
		}
	}

	for _, want := range []string{"thread float&", "thread int&", "thread S0&", "thread array<float, 3>&"} {
		if !strings.Contains(mslSrc, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslSrc)
		}
	}
	for _, want := range []string{"inout float", "inout int", "inout S0", "inout float l0[3]"} {
		if !strings.Contains(hlslSrc, want) {
			t.Errorf("HLSL missing %q:\n%s", want, hlslSrc)
		}
		if !strings.Contains(glslSrc, want) {
			t.Errorf("GLSL missing %q:\n%s", want, glslSrc)
		}
	}

	// Codec round-trip preserves standalone pointer IR identically.
	blob, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:    shaderir.KindFragmentWGSL,
		Program: p.IR,
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	decoded, err := shaderir.UnmarshalShader(blob)
	if err != nil {
		t.Fatalf("UnmarshalShader: %v", err)
	}
	if got := msl.Fragment(decoded.Program, "f"); got != mslSrc {
		t.Errorf("MSL mismatch after codec round-trip")
	}
	if got := hlsl.Fragment(decoded.Program, "f", 0, 1); got != hlslSrc {
		t.Errorf("HLSL mismatch after codec round-trip")
	}
	if got := glsl.Fragment(decoded.Program, "f", glsl.Options{Block: "U"}); got != glslSrc {
		t.Errorf("GLSL mismatch after codec round-trip")
	}
}

func TestPointerParametersPipelineAndEmitters(t *testing.T) {
	const src = `
struct Ray {
	origin: vec3<f32>,
	tmin: f32,
	dir: vec3<f32>,
	tmax: f32,
}

struct PathState {
	ray: Ray,
	weights: array<f32, 4>,
	bounces: u32,
}

@group(0) @binding(0) var<storage, read_write> out_rays: array<Ray>;
@group(0) @binding(1) var<storage, read_write> out_scores: array<f32>;

var<private> g_seed: u32 = 1u;
var<private> g_bias: f32 = 0.5;
var<private> g_table: array<f32, 4> = array<f32, 4>(1.0, 2.0, 3.0, 4.0);

fn bump_vec3(v: ptr<function, vec3<f32>>, delta: vec3<f32>) {
	*v = *v + delta;
}

fn scale_weights(w: ptr<function, array<f32, 4>>, factor: f32) {
	for (var i = 0u; i < 4u; i = i + 1u) {
		w[i] = w[i] * factor;
	}
}

fn advance_ray(r: ptr<function, Ray>, step: f32) {
	bump_vec3(&r.origin, r.dir * step);
	r.tmin += step;
}

fn advance_state_leaf(st: ptr<function, PathState>, step: f32) -> f32 {
	advance_ray(&st.ray, step);
	scale_weights(&(*st).weights, 0.5);
	st.bounces++;
	return st.weights[0] + st.ray.tmin;
}

fn advance_state(st: ptr<function, PathState>, step: f32) -> f32 {
	return advance_state_leaf(st, step);
}

fn next_seed(s: ptr<private, u32>) -> f32 {
	*s = (*s * 1664525u + 1013904223u);
	return f32(*s & 255u) + g_bias;
}

fn forward_seed(s: ptr<private, u32>) -> f32 {
	return next_seed(s);
}

fn scale_table(t: ptr<private, array<f32, 4>>, idx: u32) -> f32 {
	(*t)[idx] = t[idx] + 1.0;
	return t[idx];
}

fn tweak_col(col: ptr<function, vec3<f32>>) {
	*col = *col + vec3<f32>(1.0, 2.0, 3.0);
}

@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let idx = gid.x;
	var st = PathState(out_rays[idx], array<f32, 4>(2.0, 4.0, 6.0, 8.0), 0u);
	let score = advance_state(&st, 0.25) + forward_seed(&g_seed) + scale_table(&g_table, idx & 3u);
	var m = mat3x3<f32>(vec3<f32>(1.0, 0.0, 0.0), vec3<f32>(0.0, 1.0, 0.0), vec3<f32>(0.0, 0.0, 1.0));
	tweak_col(&m[1]);
	out_rays[idx] = st.ray;
	out_scores[idx] = score + m[1].y;
}
`
	pp, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline pointers: %v", err)
	}

	// MSL emitter checks
	mslOut, err := msl.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"thread float3&",
		"thread array<float, 4>&",
		"thread S0&",
		"thread S1&",
		"thread uint&",
		"packed_float3(__ptr0)", // copy-in/copy-out for buffer-struct vec3 field
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL pipeline missing %q:\n%s", want, mslOut.Source)
		}
	}

	// HLSL emitter checks
	hlslOut, err := hlsl.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"inout float3 l0",
		"inout A0 l0",
		"inout S1 l0",
		"inout S2 l0",
		"inout uint l0",
		"transpose(", // matrix column copy-in/copy-out
	} {
		if !strings.Contains(hlslOut.ComputeSource, want) {
			t.Errorf("HLSL pipeline missing %q:\n%s", want, hlslOut.ComputeSource)
		}
	}

	// GLSL 4.30 & ES 3.10 emitter checks
	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersion430, glsl.GLSLVersionES310} {
		glslOut, err := glsl.CompilePipeline(pp.IR, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		for _, want := range []string{
			"inout vec3 l0",
			"inout float l0[4]",
			"inout S0 l0",
			"inout S1 l0",
			"inout uint l0",
		} {
			if !strings.Contains(glslOut.ComputeSource, want) {
				t.Errorf("GLSL(%v) pipeline missing %q:\n%s", ver, want, glslOut.ComputeSource)
			}
		}
	}

	// WGSL emitter checks + round-trip compilation!
	wgslSrc, err := wgslout.CompilePipeline(pp.IR)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline emitter: %v", err)
	}
	for _, want := range []string{
		"ptr<function, vec3<f32>>",
		"ptr<function, array<f32, 4>>",
		"ptr<function, S0>",
		"ptr<function, S1>",
		"ptr<private, u32>",
		"ptr<private, array<f32, 4>>",
		"&(",
		"(*l0)",
	} {
		if !strings.Contains(wgslSrc, want) {
			t.Errorf("WGSL emitted missing %q:\n%s", want, wgslSrc)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslSrc); err != nil {
		t.Fatalf("WGSL emitter output failed round-trip CompilePipeline: %v\nSource:\n%s", err, wgslSrc)
	}

	// IR codec round-trip check
	blob, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:           shaderir.KindPipeline,
		Program:        pp.IR,
		ComputeEntries: pp.ComputeEntries,
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	dec, err := shaderir.UnmarshalShader(blob)
	if err != nil {
		t.Fatalf("UnmarshalShader: %v", err)
	}
	wgslRoundTrip, err := wgslout.CompilePipeline(dec.Program)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline after codec round-trip: %v", err)
	}
	if wgslRoundTrip != wgslSrc {
		t.Errorf("WGSL mismatch after codec round-trip:\nwant:\n%s\ngot:\n%s", wgslSrc, wgslRoundTrip)
	}
}

func TestPointerParameterValidationErrors(t *testing.T) {
	pipelineCases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "address of let variable",
			src: `
fn f(p: ptr<function, i32>) { *p = 1; }
@compute @workgroup_size(1) fn main() { let x = 1; f(&x); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of non-const let variable",
			src: `
fn f(p: ptr<function, u32>) { *p = 1u; }
@compute @workgroup_size(1) fn main(@builtin(global_invocation_id) gid: vec3<u32>) { let x = gid.x; f(&x); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of const",
			src: `
const C = 1i;
fn f(p: ptr<function, i32>) { *p = 2; }
@compute @workgroup_size(1) fn main() { f(&C); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of value parameter",
			src: `
fn g(p: ptr<function, i32>) { *p = 1; }
fn f(x: i32) { g(&x); }
@compute @workgroup_size(1) fn main() { f(1); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of pointer parameter",
			src: `
fn f(p: ptr<function, i32>) { let q = &p; }
@compute @workgroup_size(1) fn main() { var x = 1; f(&x); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of literal",
			src: `
fn f(p: ptr<function, i32>) { *p = 1; }
@compute @workgroup_size(1) fn main() { f(&1); }`,
			want: "cannot take the address of a non-variable",
		},
		{
			name: "address of vector swizzle component",
			src: `
fn f(p: ptr<function, f32>) { *p = 1.0; }
@compute @workgroup_size(1) fn main() { var v = vec3<f32>(1.0); f(&v.x); }`,
			want: "cannot take the address of a vector component",
		},
		{
			name: "address of vector indexed component",
			src: `
fn f(p: ptr<function, f32>) { *p = 1.0; }
@compute @workgroup_size(1) fn main() { var v = vec3<f32>(1.0); f(&v[0]); }`,
			want: "cannot take the address of a vector component",
		},
		{
			name: "address of vector component through pointer",
			src: `
fn g(p: ptr<function, f32>) { *p = 1.0; }
fn f(v: ptr<function, vec3<f32>>) { g(&v.x); }
@compute @workgroup_size(1) fn main() { var v = vec3<f32>(1.0); f(&v); }`,
			want: "cannot take the address of a vector component",
		},
		{
			name: "disallowed storage ptr param",
			src: `
fn f(p: ptr<storage, f32>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "pointer parameters only support function and private address spaces, not storage",
		},
		{
			name: "disallowed uniform ptr param",
			src: `
fn f(p: ptr<uniform, f32>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "pointer parameters only support function and private address spaces, not uniform",
		},
		{
			name: "disallowed workgroup ptr param",
			src: `
fn f(p: ptr<workgroup, f32>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "pointer parameters only support function and private address spaces, not workgroup",
		},
		{
			name: "invalid access mode read on function ptr",
			src: `
fn f(p: ptr<function, f32, read>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "must have read_write access mode, not read",
		},
		{
			name: "passing private ptr to function ptr param",
			src: `
var<private> g: i32 = 0;
fn f(p: ptr<function, i32>) { *p = 1; }
@compute @workgroup_size(1) fn main() { f(&g); }`,
			want: "cannot use a ptr<private, i32> as a ptr<function, i32>",
		},
		{
			name: "passing function ptr to private ptr param",
			src: `
fn f(p: ptr<private, i32>) { *p = 1; }
@compute @workgroup_size(1) fn main() { var x = 0; f(&x); }`,
			want: "cannot use a ptr<function, i32> as a ptr<private, i32>",
		},
		{
			name: "passing storage ptr to function ptr param",
			src: `
@group(0) @binding(0) var<storage, read_write> buf: array<f32>;
fn f(p: ptr<function, f32>) { *p = 1.0; }
@compute @workgroup_size(1) fn main() { f(&buf[0]); }`,
			want: "cannot use a ptr<storage, f32> as a ptr<function, f32>",
		},
		{
			name: "passing workgroup ptr to private ptr param",
			src: `
var<workgroup> w: f32;
fn f(p: ptr<private, f32>) { *p = 1.0; }
@compute @workgroup_size(1) fn main() { f(&w); }`,
			want: "cannot use a ptr<workgroup, f32> as a ptr<private, f32>",
		},
		{
			name: "returning pointer",
			src: `
fn f(p: ptr<function, f32>) -> ptr<function, f32> { return p; }
@compute @workgroup_size(1) fn main() {}`,
			want: "a function cannot return a pointer",
		},
		{
			name: "pointer in struct member",
			src: `
struct Bad { p: ptr<function, f32> }
@compute @workgroup_size(1) fn main() {}`,
			want: "cannot have a pointer type",
		},
		{
			name: "pointer in array element",
			src: `
fn f(a: ptr<function, array<ptr<function, f32>, 2>>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "array element cannot have a pointer type",
		},
		{
			name: "pointer in local var",
			src: `
@compute @workgroup_size(1) fn main() { var x = 1; var p = &x; }`,
			want: "var p cannot have a pointer type",
		},
		{
			name: "pointer in private var",
			src: `
var<private> p: ptr<function, i32>;
@compute @workgroup_size(1) fn main() {}`,
			want: "var p cannot have a pointer type",
		},
		{
			name: "pointer in workgroup var",
			src: `
var<workgroup> p: ptr<function, i32>;
@compute @workgroup_size(1) fn main() {}`,
			want: "workgroup variable p cannot have a pointer type",
		},
		{
			name: "pointer in const",
			src: `
@compute @workgroup_size(1) fn main() { var x = 1; const p = &x; }`,
			want: "const p cannot have a pointer type",
		},
		{
			name: "pointer to pointer",
			src: `
fn f(p: ptr<function, ptr<function, i32>>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "cannot form a pointer to a pointer",
		},
		{
			name: "pointer on compute entry point",
			src: `
@compute @workgroup_size(1) fn main(p: ptr<function, u32>) {}`,
			want: "entry point parameter p cannot have a pointer type",
		},
		{
			name: "dereferencing non-pointer",
			src: `
@compute @workgroup_size(1) fn main() { var x = 1; let y = *x; }`,
			want: "cannot dereference a i32",
		},
		{
			name: "assigning to pointer parameter directly",
			src: `
fn f(p: ptr<function, i32>) { p = 1; }
@compute @workgroup_size(1) fn main() { var x = 0; f(&x); }`,
			want: "the expression is not a variable",
		},
		{
			name: "comparing pointers",
			src: `
fn f(a: ptr<function, i32>, b: ptr<function, i32>) -> bool { return a == b; }
@compute @workgroup_size(1) fn main() { var x = 0; var y = 0; _ = f(&x, &y); }`,
			want: "== compares values of one type",
		},
		{
			name: "alias same local variable",
			src: `
fn swap(a: ptr<function, i32>, b: ptr<function, i32>) { let t = *a; *a = *b; *b = t; }
@compute @workgroup_size(1) fn main() { var x = 1; swap(&x, &x); }`,
			want: "alias the same variable x",
		},
		{
			name: "alias same struct fields",
			src: `
struct Pair { a: i32, b: i32 }
fn f(x: ptr<function, i32>, y: ptr<function, i32>) { *x = 1; *y = 2; }
@compute @workgroup_size(1) fn main() { var p = Pair(0, 0); f(&p.a, &p.b); }`,
			want: "alias the same variable p",
		},
		{
			name: "alias struct and its field",
			src: `
struct Pair { a: i32, b: i32 }
fn f(p: ptr<function, Pair>, x: ptr<function, i32>) { p.b = 1; *x = 2; }
@compute @workgroup_size(1) fn main() { var p = Pair(0, 0); f(&p, &p.a); }`,
			want: "alias the same variable p",
		},
		{
			name: "alias same array elements",
			src: `
fn f(x: ptr<function, i32>, y: ptr<function, i32>) { *x = 1; *y = 2; }
@compute @workgroup_size(1) fn main() { var a = array<i32, 2>(0, 0); f(&a[0], &a[1]); }`,
			want: "alias the same variable a",
		},
		{
			name: "alias via let pointer",
			src: `
fn f(x: ptr<function, i32>, y: ptr<function, i32>) { *x = 1; *y = 2; }
@compute @workgroup_size(1) fn main() { var a = 0; let p = &a; let q = p; f(p, q); }`,
			want: "alias the same variable a",
		},
		{
			name: "alias forwarded pointer parameter",
			src: `
struct Pair { a: i32, b: i32 }
fn inner(p: ptr<function, Pair>, x: ptr<function, i32>) { p.b = 1; *x = 2; }
fn outer(p: ptr<function, Pair>) { inner(p, &p.a); }
@compute @workgroup_size(1) fn main() { var s = Pair(0, 0); outer(&s); }`,
			want: "alias the same variable p",
		},
		{
			name: "alias private variable directly read by callee",
			src: `
var<private> g: i32 = 1;
fn f(p: ptr<private, i32>) { *p = g + 1; }
@compute @workgroup_size(1) fn main() { f(&g); }`,
			want: "aliases private variable g accessed by f",
		},
		{
			name: "alias private variable directly written by callee",
			src: `
var<private> g: i32 = 1;
fn f(p: ptr<private, i32>) { *p = 2; g = 3; }
@compute @workgroup_size(1) fn main() { f(&g); }`,
			want: "aliases private variable g accessed by f",
		},
		{
			name: "alias private variable transitively accessed by callee",
			src: `
var<private> g: i32 = 1;
fn leaf() -> i32 { return g; }
fn mid(p: ptr<private, i32>) { *p = leaf() + 1; }
@compute @workgroup_size(1) fn main() { mid(&g); }`,
			want: "aliases private variable g accessed by mid",
		},
	}

	for _, tc := range pipelineCases {
		t.Run("pipeline/"+tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}

	standaloneCases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "return pointer",
			src:  `fn f(p: ptr<function, f32>) -> ptr<function, f32> { return p; } fn shade(uv: vec2f) -> vec4f { return vec4f(0.0); }`,
			want: "a function cannot return a pointer",
		},
		{
			name: "struct pointer member",
			src:  `struct S { p: ptr<function, f32> } fn shade(uv: vec2f) -> vec4f { return vec4f(0.0); }`,
			want: "cannot have a pointer type",
		},
		{
			name: "alias local variable",
			src: `
fn add2(a: ptr<function, f32>, b: ptr<function, f32>) { *a += *b; }
fn shade(uv: vec2f) -> vec4f { var x = 1.0; add2(&x, &x); return vec4f(x); }`,
			want: "alias the same variable x",
		},
		{
			name: "alias private variable",
			src: `
var<private> g: f32 = 1.0;
fn bad(p: ptr<private, f32>) { *p += g; }
fn shade(uv: vec2f) -> vec4f { bad(&g); return vec4f(g); }`,
			want: "aliases private variable g accessed by bad",
		},
	}

	for _, tc := range standaloneCases {
		t.Run("standalone/"+tc.name, func(t *testing.T) {
			_, err := wgsl.Compile(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}
