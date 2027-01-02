package hlsl_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
)

func TestCompilePipelineHLSLSM50Constructs(t *testing.T) {
	const litWGSL = `
struct Uniforms {
	mvp: mat4x4<f32>,
	lightDir: vec4<f32>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = u.mvp * vec4<f32>(in.pos, 1.0);
	out.normal = in.normal;
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	let l = normalize(u.lightDir.xyz);
	let ndl = max(dot(n, l), 0.0);
	let albedo = textureSample(tex, samp, in.uv);
	let shade = vec3<f32>(0.2) + vec3<f32>(0.8) * ndl;
	return vec4<f32>(albedo.rgb * shade, albedo.a);
}
`
	prog, err := wgsl.CompilePipeline(litWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if out.VertexEntry != "vs_main" || out.PixelEntry != "fs_main" {
		t.Fatalf("entries = (%q, %q), want (vs_main, fs_main)", out.VertexEntry, out.PixelEntry)
	}
	if len(out.Registers) != 3 {
		t.Fatalf("registers = %d, want 3: %+v", len(out.Registers), out.Registers)
	}
	if out.Registers[0] != (hlsl.RegisterBinding{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Register: 0}) ||
		out.Registers[1] != (hlsl.RegisterBinding{Group: 0, Binding: 1, Kind: shaderir.BindingTexture, Register: 0}) ||
		out.Registers[2] != (hlsl.RegisterBinding{Group: 0, Binding: 2, Kind: shaderir.BindingSampler, Register: 0}) {
		t.Fatalf("unexpected register bindings: %+v", out.Registers)
	}

	// Vector splats must never emit invalid single-arg float3(0.2) which fxc rejects.
	if strings.Contains(out.PixelSource, "float3(0.2)") || strings.Contains(out.PixelSource, "float3(0.8)") {
		t.Errorf("HLSL PS emitted invalid single-arg float3(...) constructor:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "float3(0.2, 0.2, 0.2)") {
		t.Errorf("HLSL PS missing expanded float3(0.2, 0.2, 0.2):\n%s", out.PixelSource)
	}
	for _, want := range []string{"cbuffer CB0 : register(b0)", "Texture2D B1 : register(t0)", "SamplerState B2 : register(s0)", "mul("} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLStructConstructorAndDiscard(t *testing.T) {
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub:  []shaderir.Type{{Main: shaderir.Vec3}, {Main: shaderir.Float}},
	}
	p := &shaderir.Program{
		VertexEntry:   "vs_main",
		FragmentEntry: "fs_main",
		VertexFunc: shaderir.VertexFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{{Type: shaderir.Return}},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				LocalVars: []shaderir.Type{st},
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Assign,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 1},
							{
								Type:       shaderir.StructConstruct,
								StructType: &st,
								Exprs: []shaderir.Expr{
									{Type: shaderir.Call, Exprs: []shaderir.Expr{
										{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec3F},
										{Type: shaderir.LocalVariable, Index: 2},
									}},
									{Type: shaderir.LocalVariable, Index: 2},
								},
							},
						},
					},
					{Type: shaderir.Discard},
				},
			},
		},
	}
	out, err := hlsl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	if strings.Contains(out.PixelSource, "(S0){") {
		t.Errorf("HLSL PS emitted invalid C99 compound literal (S0){...}:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "S0 __make_S0(") || !strings.Contains(out.PixelSource, "__make_S0(") {
		t.Errorf("HLSL PS missing __make_S0 helper constructor:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "(float3)(l2)") {
		t.Errorf("HLSL PS missing single-arg vector cast (float3)(l2):\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "discard;\n\treturn (float4)0;") {
		t.Errorf("HLSL PS discard missing trailing return:\n%s", out.PixelSource)
	}
}

func TestCompilePipelineHLSLInterpolationAndMatrixConstructor(t *testing.T) {
	p := &shaderir.Program{
		VertexEntry:   "vs_main",
		FragmentEntry: "fs_main",
		Varyings:      []shaderir.Type{{Main: shaderir.Uint}, {Main: shaderir.Vec2}},
		VaryingMeta: []shaderir.StageIO{
			{Location: 0, Interpolation: shaderir.InterpFlat},
			{Location: 1, Interpolation: shaderir.InterpLinear},
		},
		VertexFunc: shaderir.VertexFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Assign,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 0},
							{
								Type: shaderir.Binary,
								Op:   shaderir.MatrixMul,
								Exprs: []shaderir.Expr{
									{
										Type: shaderir.Call,
										Exprs: []shaderir.Expr{
											{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Mat2F},
											{Type: shaderir.LocalVariable, Index: 2},
											{Type: shaderir.LocalVariable, Index: 2},
										},
									},
									{Type: shaderir.LocalVariable, Index: 2},
								},
							},
						},
					},
					{Type: shaderir.Return},
				},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{{Type: shaderir.Return, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 0}}}},
			},
		},
	}
	out, err := hlsl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	for _, want := range []string{"nointerpolation uint v0 : TEXCOORD0;", "noperspective float2 v1 : TEXCOORD1;", "mul(transpose(float2x2("} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLBufferStructsKeepWGSLOffsets(t *testing.T) {
	const src = `
struct P { s: f32, d: vec3<f32> }
@group(0) @binding(0) var<uniform> u: P;
@group(0) @binding(1) var<storage, read> b: array<P>;
@vertex fn vs_main() -> @builtin(position) vec4<f32> { return vec4<f32>(u.d + b[1].d, u.s + b[1].s); }
@fragment fn fs_main() -> @location(0) vec4<f32> { return vec4<f32>(u.d, u.s); }
@compute @workgroup_size(1) fn cs_main() {}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"cbuffer CB0 : register(b0) {\n\tuint4 B0[2];\n};",
		"asfloat(B0[0].x)",
		"asfloat(B0[1].xyz)",
		"ByteAddressBuffer B1 : register(t0)",
		"asfloat(B1.Load(32u))",
		"asfloat(B1.Load3(48u))",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL missing %q:\n%s", want, out.VertexSource)
		}
	}
	if strings.Contains(out.VertexSource, "__pad") {
		t.Errorf("HLSL should unpack cbuffer uint4[] directly without struct padding:\n%s", out.VertexSource)
	}
}

func TestCompilePipelineHLSLRawStorageTypes(t *testing.T) {
	const src = `
struct Inner {
	signed: i32,
	basis: mat2x3f,
	coords: array<vec2u, 2>,
}
struct Data {
	prefix: u32,
	inner: Inner,
	tail: array<vec3f>,
}
@group(0) @binding(0) var<storage, read> data: Data;
@group(0) @binding(1) var<storage, read> words: array<i32>;
@group(0) @binding(2) var<storage, read> grid: array<array<vec2i, 2>, 2>;
@group(0) @binding(3) var<storage, read> strength: f32;

fn color(part: Inner) -> vec3f {
	return part.basis * vec2f(f32(part.signed), f32(part.coords[1].x));
}
@vertex fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let n = arrayLength(&data.tail) + arrayLength(&words);
	let v = data.tail[i] + data.inner.basis[1] + color(data.inner);
	let s = f32(words[i] + grid[1][i].x) + strength;
	return vec4f(v, f32(n) + s);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"ByteAddressBuffer B0 : register(t0);",
		"ByteAddressBuffer B1 : register(t1);",
		"ByteAddressBuffer B2 : register(t2);",
		"ByteAddressBuffer B3 : register(t3);",
		"B0.GetDimensions(size); return (max(size, base) - base) / stride;",
		"__len_B0(80u, 16u)",
		"__len_B1(0u, 4u)",
		"asfloat(B0.Load3((uint((__in.__vertex_id + __base_vertex)) * 16u + 80u)))",
		"asfloat(B0.Load3(48u))",
		"asint(B0.Load(at))",
		"transpose(float2x3(asfloat(B0.Load3(at)), asfloat(B0.Load3((at + 16u)))))",
		"B0.Load2(at + i * 8u)",
		"asint(B1.Load(uint((__in.__vertex_id + __base_vertex)) * 4u))",
		"asint(B2.Load2((uint(min((__in.__vertex_id + __base_vertex), 1u)) * 8u + 16u)))",
		"asfloat(B3.Load(0u))",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL missing %q:\n%s", want, out.VertexSource)
		}
	}
	if strings.Contains(out.VertexSource, "StructuredBuffer") || strings.Contains(out.VertexSource, "[0];") {
		t.Errorf("HLSL materialized a typed resource or a runtime-sized array:\n%s", out.VertexSource)
	}
	binding := strings.Index(out.VertexSource, "ByteAddressBuffer B0")
	helper := strings.Index(out.VertexSource, "__load_B0_")
	entry := strings.Index(out.VertexSource, " vs_main(")
	if binding < 0 || helper <= binding || entry <= helper {
		t.Errorf("HLSL must declare the raw resource before its load helpers and entry point:\n%s", out.VertexSource)
	}
}

func TestHLSLDiscardReturnsMatchPixelSignature(t *testing.T) {
	const voidSrc = `
@fragment
fn fs_void() {
	discard;
}
`
	vp, err := wgsl.CompilePipeline(voidSrc)
	if err != nil {
		t.Fatal(err)
	}
	vOut, err := hlsl.CompilePipeline(vp.IR)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vOut.PixelSource, "void fs_void(") || !strings.Contains(vOut.PixelSource, "discard;\n\treturn;") {
		t.Errorf("void HLSL pixel shader discard mismatch:\n%s", vOut.PixelSource)
	}

	const mrtSrc = `
struct Out {
	@location(0) a: vec4<f32>,
	@location(1) b: vec4<f32>,
}
@fragment
fn fs_mrt() -> Out {
	discard;
	var o: Out;
	o.a = vec4<f32>(1.0);
	o.b = vec4<f32>(0.0);
	return o;
}
`
	mp, err := wgsl.CompilePipeline(mrtSrc)
	if err != nil {
		t.Fatal(err)
	}
	mOut, err := hlsl.CompilePipeline(mp.IR)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mOut.PixelSource, "discard;\n\treturn (FragOut)0;") {
		t.Errorf("MRT HLSL pixel shader discard mismatch:\n%s", mOut.PixelSource)
	}
}

func TestHLSLUniformMat3TrailingPadAndDynamicColumnWrite(t *testing.T) {
	const src = `
struct U {
	m33: mat3x3<f32>,
	s: f32,
	m43: mat4x3<f32>,
	t: f32,
}
@group(0) @binding(0) var<uniform> u: U;
@vertex fn vs_main(@builtin(vertex_index) idx: u32) -> @builtin(position) vec4<f32> {
	var m = u.m43;
	m[idx] = vec3<f32>(u.s, u.t, 1.0);
	let v = u.m33 * m[0];
	return vec4<f32>(v, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"cbuffer CB0 : register(b0) {\n\tuint4 B0[9];\n};",
		"asfloat(B0[3].x)",
		"asfloat(B0[8].x)",
		"transpose(float4x3(asfloat(B0[4].xyz), asfloat(B0[5].xyz), asfloat(B0[6].xyz), asfloat(B0[7].xyz)))",
		"transpose(float3x3(asfloat(B0[0].xyz), asfloat(B0[1].xyz), asfloat(B0[2].xyz)))",
		"uint __ci = uint(",
		"(l1)[0][__ci] = __col.x;",
		"(l1)[1][__ci] = __col.y;",
		"(l1)[2][__ci] = __col.z;",
		"transpose(l1)[0]",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
	if strings.Contains(out.VertexSource, "__pad") {
		t.Errorf("HLSL VS should not emit padded cbuffer structs:\n%s", out.VertexSource)
	}
}

func TestHLSLUniformCbufferLayoutExactWGSLOffsets(t *testing.T) {
	t.Run("nested_structs_vec3_vec2_arrays_and_matrices", func(t *testing.T) {
		const src = `
struct Inner1 {
	x: f32,
}

struct Inner2 {
	a: f32,
	b: f32,
}

struct Inner5 {
	a: f32,
	b: f32,
	c: f32,
	d: f32,
	e: f32,
}

struct Elem {
	p: vec3<f32>,
	s: f32,
}

struct Uniforms {
	head: vec4<f32>,      // 0..15
	in1: Inner1,          // 16..19 (rounded to 32 before next member)
	after1: vec4<f32>,    // 32..47
	in2: Inner2,          // 48..55 (rounded to 64 before next member)
	after2: vec4<f32>,    // 64..79
	in5: Inner5,          // 80..99 (rounded to 112 before next member)
	after5: vec4<f32>,    // 112..127
	v3: vec3<f32>,        // 128..139
	sAfterV3: f32,        // 140..143
	padScalar: f32,       // 144..147
	v2Aligned: vec2<f32>, // 152..159
	v2A: vec2<f32>,       // 160..167
	sMid: f32,            // 168..171
	v2B: vec2<f32>,       // 176..183
	si: i32,              // 184..187
	su: u32,              // 188..191
	arr3: array<vec3<f32>, 3>, // 192..239
	afterArr3: f32,       // 240..243
	elems: array<Elem, 2>, // 256..287
	afterElems: vec4<f32>, // 288..303
	m23: mat2x3<f32>,     // 304..335
	afterM23: f32,        // 336..339
	m44: mat4x4<f32>,     // 352..415
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var<uniform> small: Inner2;

fn sumInner2(v: Inner2) -> f32 {
	return v.a + v.b;
}

@vertex fn vs_main(@builtin(vertex_index) idx: u32) -> @builtin(position) vec4<f32> {
	let e = u.elems[idx];
	let arrCopy = u.arr3;
	let mv = u.m44 * (u.head + u.after1 + u.after2 + u.after5 + u.afterElems);
	let m23v = u.m23 * u.v2Aligned;
	let s = u.in1.x + sumInner2(u.in2) + sumInner2(small) + u.in5.e +
		u.sAfterV3 + u.padScalar + u.v2A.x + u.sMid + u.v2B.y +
		f32(u.si) + f32(u.su) + u.afterArr3 + u.afterM23 +
		arrCopy[2].x + e.s + u.elems[idx].s + u.m23[1].z;
	return vec4<f32>(mv.xyz + u.v3 + m23v, mv.w + s);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		typ := prog.IR.Bindings[0].Type
		wantOffsets := []int{
			0, 16, 32, 48, 64, 80, 112,
			128, 140, 144, 152, 160, 168, 176, 184, 188,
			192, 240, 256, 288, 304, 336, 352,
		}
		for i, want := range wantOffsets {
			if got := typ.StorageStructFieldOffset(i); got != want {
				t.Fatalf("WGSL field %d offset = %d, want %d", i, got, want)
			}
		}
		if got := typ.StorageSizeBytes(); got != 416 {
			t.Fatalf("WGSL struct size = %d, want 416", got)
		}

		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"cbuffer CB0 : register(b0) {\n\tuint4 B0[26];\n};",
			"cbuffer CB1 : register(b1) {\n\tuint4 B1[1];\n};",
			"asfloat(B0[0])",      // head @ 0
			"asfloat(B0[1].x)",    // in1.x @ 16
			"asfloat(B0[2])",      // after1 @ 32
			"asfloat(B0[4])",      // after2 @ 64
			"asfloat(B0[6].x)",    // in5.e @ 96
			"asfloat(B0[7])",      // after5 @ 112
			"asfloat(B0[8].xyz)",  // v3 @ 128
			"asfloat(B0[8].w)",    // sAfterV3 @ 140
			"asfloat(B0[9].x)",    // padScalar @ 144
			"asfloat(B0[9].zw)",   // v2Aligned @ 152
			"asfloat(B0[10].xy)",  // v2A @ 160
			"asfloat(B0[10].z)",   // sMid @ 168
			"asfloat(B0[11].xy)",  // v2B @ 176
			"asint(B0[11].z)",     // si @ 184
			"B0[11].w",            // su @ 188
			"asfloat(B0[15].x)",   // afterArr3 @ 240 (not 236!)
			"asfloat(B0[18])",     // afterElems @ 288
			"asfloat(B0[20].xyz)", // m23[1] @ 320
			"asfloat(B0[21].x)",   // afterM23 @ 336 (not 332!)
			"uint __cb_load1_B0(uint at)",
			"uint __cb_load1_B1(uint at)",
			"B0[(uint(min((__in.__vertex_id + __base_vertex), 1u)) * 16u + 268u) >> 4u].w",
		} {
			if !strings.Contains(out.VertexSource, want) {
				t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
			}
		}
		if strings.Contains(out.VertexSource, "__pad") {
			t.Errorf("HLSL VS emitted legacy __pad fields:\n%s", out.VertexSource)
		}
		// Declaration order: cbuffer -> __cb_load1_B0 -> __load_B0_* -> helper F0 -> entry vs_main.
		cbIdx := strings.Index(out.VertexSource, "cbuffer CB0")
		cbLoadIdx := strings.Index(out.VertexSource, "uint __cb_load1_B0(")
		loadIdx := strings.Index(out.VertexSource, "__load_B0_")
		fnIdx := strings.Index(out.VertexSource, "float F0(")
		entryIdx := strings.Index(out.VertexSource, "StageOut vs_main(")
		if cbIdx < 0 || cbLoadIdx <= cbIdx || loadIdx <= cbLoadIdx || fnIdx <= loadIdx || entryIdx <= fnIdx {
			t.Errorf("invalid HLSL declaration order: cb=%d cbLoad=%d load=%d fn=%d entry=%d\n%s",
				cbIdx, cbLoadIdx, loadIdx, fnIdx, entryIdx, out.VertexSource)
		}
	})

	t.Run("matCx2_and_sub16_nested_struct_direct_ir", func(t *testing.T) {
		inner := shaderir.Type{
			Main: shaderir.Struct,
			Sub:  []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Float}},
		}
		uType := shaderir.Type{
			Main: shaderir.Struct,
			Sub: []shaderir.Type{
				{Main: shaderir.Mat2},   // 0..15 (align 8, stride 8)
				{Main: shaderir.Float},  // 16..19
				{Main: shaderir.Mat3x2}, // 24..47 (align 8, stride 8)
				{Main: shaderir.Float},  // 48..51
				{Main: shaderir.Mat4x2}, // 56..87 (align 8, stride 8)
				{Main: shaderir.Float},  // 88..91
				inner,                   // 92..99 (align 4, size 8)
				{Main: shaderir.Float},  // 100..103
			},
		}
		if got := uType.StorageSizeBytes(); got != 104 {
			t.Fatalf("uType.StorageSizeBytes() = %d, want 104", got)
		}
		uVar := shaderir.Expr{Type: shaderir.BindingVariable, Index: 0}
		field := func(idx int) shaderir.Expr {
			return shaderir.Expr{
				Type: shaderir.FieldSelector,
				Exprs: []shaderir.Expr{
					uVar,
					{Type: shaderir.StructMember, Index: idx},
				},
			}
		}
		num := func(n int64) shaderir.Expr {
			return shaderir.Expr{Type: shaderir.NumberExpr, Const: shaderir.MakeInt64(n)}
		}
		dynIdx := shaderir.Expr{Type: shaderir.BuiltinInput, Index: int(shaderir.BuiltinVertexIndex)}
		p := &shaderir.Program{
			VertexEntry: "vs_main",
			Bindings: []shaderir.Binding{
				{Group: 0, Binding: 0, Name: "u", Kind: shaderir.BindingUniformBuffer, Type: uType},
			},
			VertexFunc: shaderir.VertexFunc{
				Block: &shaderir.Block{
					LocalVars: []shaderir.Type{
						{Main: shaderir.Vec2},
						{Main: shaderir.Vec2},
						{Main: shaderir.Vec2},
						{Main: shaderir.Vec2},
						inner,
					},
					Stmts: []shaderir.Stmt{
						// l1 = u.m22 * u.m22[1]
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 1},
								{
									Type: shaderir.Binary,
									Op:   shaderir.MatrixMul,
									Exprs: []shaderir.Expr{
										field(0),
										{Type: shaderir.Index, Exprs: []shaderir.Expr{field(0), num(1)}},
									},
								},
							},
						},
						// l2 = u.m32[2] + u.m42[3]
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 2},
								{
									Type: shaderir.Binary,
									Op:   shaderir.Add,
									Exprs: []shaderir.Expr{
										{Type: shaderir.Index, Exprs: []shaderir.Expr{field(2), num(2)}},
										{Type: shaderir.Index, Exprs: []shaderir.Expr{field(4), num(3)}},
									},
								},
							},
						},
						// l3 = u.m22[vertex_index]
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 3},
								{Type: shaderir.Index, Exprs: []shaderir.Expr{field(0), dynIdx}},
							},
						},
						// l4 = u.m32 * vec3(u.s1, u.s2, u.s3)
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 4},
								{
									Type: shaderir.Binary,
									Op:   shaderir.MatrixMul,
									Exprs: []shaderir.Expr{
										field(2),
										{
											Type: shaderir.Call,
											Exprs: []shaderir.Expr{
												{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec3F},
												field(1),
												field(3),
												field(5),
											},
										},
									},
								},
							},
						},
						// l5 = u.inner (whole struct load at offset 92)
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 5},
								field(6),
							},
						},
						// position = vec4(l1 + l2 + l3 + l4, l5.y + u.s4)
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 0},
								{
									Type: shaderir.Call,
									Exprs: []shaderir.Expr{
										{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F},
										{Type: shaderir.LocalVariable, Index: 1},
										{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 5}, {Type: shaderir.StructMember, Index: 1}}},
										field(7),
									},
								},
							},
						},
						{Type: shaderir.Return},
					},
				},
			},
		}
		out, err := hlsl.CompilePipeline(p)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"cbuffer CB0 : register(b0) {\n\tuint4 B0[7];\n};",
			"uint __cb_load1_B0(uint at)",
			"uint2 __cb_load2_B0(uint at)",
			"asfloat(B0[0].zw)", // m22[1] @ 8
			"asfloat(B0[1].x)",  // s1 @ 16
			"asfloat(B0[2].zw)", // m32[2] @ 40
			"asfloat(B0[3].x)",  // s2 @ 48
			"asfloat(B0[5].xy)", // m42[3] @ 80
			"asfloat(B0[5].z)",  // s3 @ 88
			"asfloat(B0[6].y)",  // s4 @ 100
			"__load_B0_0(92u)",  // inner @ 92
			"asfloat(__cb_load2_B0(uint((__in.__vertex_id + __base_vertex)) * 8u))",
			"transpose(float2x2(asfloat(B0[0].xy), asfloat(B0[0].zw)))",
			"transpose(float3x2(asfloat(B0[1].zw), asfloat(B0[2].xy), asfloat(B0[2].zw)))",
		} {
			if !strings.Contains(out.VertexSource, want) {
				t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
			}
		}
	})
}

func TestCompilePipelineHLSLComputeArrayLengthAndRawStorage(t *testing.T) {
	t.Run("compute_struct_embedded_runtime_arrays_read_write_and_atomics", func(t *testing.T) {
		const src = `
struct InBuf {
	tag: u32,
	dirs: array<vec3<f32>>,
}

struct OutBuf {
	count: atomic<u32>,
	minSigned: atomic<i32>,
	lastCount: u32,
	items: array<vec3<f32>>,
}

@group(0) @binding(0) var<storage, read> flat: array<u32>;
@group(0) @binding(1) var<storage, read> srcBuf: InBuf;
@group(0) @binding(2) var<storage, read_write> dstBuf: OutBuf;

@compute @workgroup_size(8)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let nFlat = arrayLength(&flat);
	let nSrc = arrayLength(&srcBuf.dirs);
	let nDst = arrayLength(&dstBuf.items);
	if (gid.x < nDst && gid.x < nSrc) {
		dstBuf.items[gid.x] = srcBuf.dirs[gid.x] + vec3<f32>(f32(nFlat), f32(srcBuf.tag), f32(nDst));
		dstBuf.items[gid.x].y = 2.5;
	}
	if (gid.x == 0u) {
		dstBuf.lastCount = atomicAdd(&dstBuf.count, 1u);
		let _ = atomicMin(&dstBuf.minSigned, -5i);
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"ByteAddressBuffer B0 : register(t0);",
			"ByteAddressBuffer B1 : register(t1);",
			"RWByteAddressBuffer B2 : register(u0);",
			"uint __len_B0(uint base, uint stride) { uint size; B0.GetDimensions(size); return (max(size, base) - base) / stride; }",
			"uint __len_B1(uint base, uint stride) { uint size; B1.GetDimensions(size); return (max(size, base) - base) / stride; }",
			"uint __len_B2(uint base, uint stride) { uint size; B2.GetDimensions(size); return (max(size, base) - base) / stride; }",
			"__len_B0(0u, 4u)",
			"__len_B1(16u, 16u)",
			"__len_B2(16u, 16u)",
			"asfloat(B1.Load3((uint((__global_invocation_id).x) * 16u + 16u)))",
			"B2.Store3((uint((__global_invocation_id).x) * 16u + 16u), asuint(",
			"B2.Store((uint((__global_invocation_id).x) * 16u + 20u), asuint(2.5))",
			"B2.InterlockedAdd(0u, 1u, l3);",
			"B2.Store(8u, l3);",
			"B2.InterlockedCompareExchange(__addr, __cur, asuint(__next), __prev);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		if strings.Contains(out.ComputeSource, "[0];") {
			t.Errorf("HLSL CS materialized an invalid zero-length array typedef:\n%s", out.ComputeSource)
		}
		if strings.Contains(out.ComputeSource, "l1 = 0u;") || strings.Contains(out.ComputeSource, "l2 = 0u;") {
			t.Errorf("HLSL CS lowered struct-embedded arrayLength to 0u:\n%s", out.ComputeSource)
		}
	})

	t.Run("compute_struct_embedded_struct_array_store_and_load_helpers", func(t *testing.T) {
		const src = `
struct Particle {
	pos: vec3<f32>,
	mass: f32,
}

struct ParticleBuffer {
	count: u32,
	items: array<Particle>,
}

@group(0) @binding(0) var<storage, read> inBuf: ParticleBuffer;
@group(0) @binding(1) var<storage, read_write> outBuf: ParticleBuffer;

@compute @workgroup_size(4)
fn step(@builtin(global_invocation_id) gid: vec3<u32>) {
	let n = arrayLength(&inBuf.items);
	let m = arrayLength(&outBuf.items);
	if (gid.x < n && gid.x < m) {
		let p = inBuf.items[gid.x];
		outBuf.items[gid.x] = p;
	}
	if (gid.x == 0u) {
		outBuf.count = m;
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"ByteAddressBuffer B0 : register(t0);",
			"RWByteAddressBuffer B1 : register(u0);",
			"__len_B0(16u, 16u)",
			"__len_B1(16u, 16u)",
			"__load_B0_",
			"__store_B1_",
			"B1.Store(0u, l1);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		if strings.Contains(out.ComputeSource, "StructuredBuffer") || strings.Contains(out.ComputeSource, "[0];") {
			t.Errorf("HLSL CS materialized StructuredBuffer or zero-length array:\n%s", out.ComputeSource)
		}
	})
}

func TestCompilePipelineHLSLReservedEntryPoints(t *testing.T) {
	for _, tc := range []struct {
		entry string
		want  string
	}{
		{"main", "main"},
		{"cs_main", "cs_main"},
		{"float", "nsgo_entry_float"},
		{"sample", "nsgo_entry_sample"},
		{"point", "nsgo_entry_point"},
		{"float4", "nsgo_entry_float4"},
		{"mod", "nsgo_entry_mod"},
		{"faceforward", "nsgo_entry_faceforward"},
		{"DeviceMemoryBarrierWithGroupSync", "nsgo_entry_DeviceMemoryBarrierWithGroupSync"},
		{"StageOut", "nsgo_entry_StageOut"},
		{"B0", "nsgo_entry_B0"},
		{"CB0", "nsgo_entry_CB0"},
		{"P0_M0", "nsgo_entry_P0_M0"},
		{"_main", "nsgo_entry_main"},
	} {
		t.Run(tc.entry, func(t *testing.T) {
			src := `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;
@compute @workgroup_size(1)
fn ` + tc.entry + `(@builtin(global_invocation_id) id: vec3<u32>) {
	data[id.x] = data[id.x] + 1u;
}
`
			prog, err := wgsl.CompilePipeline(src)
			if err != nil {
				t.Fatalf("wgsl.CompilePipeline: %v", err)
			}
			out, err := hlsl.CompilePipeline(prog.IR)
			if err != nil {
				t.Fatalf("hlsl.CompilePipeline: %v", err)
			}
			if out.ComputeEntry != tc.want {
				t.Errorf("ComputeEntry = %q, want %q", out.ComputeEntry, tc.want)
			}
			wantDecl := "void " + tc.want + "("
			if !strings.Contains(out.ComputeSource, wantDecl) {
				t.Errorf("HLSL CS missing %q:\n%s", wantDecl, out.ComputeSource)
			}
		})
	}
}

func TestCompilePipelineHLSLZeroesWorkgroupMemory(t *testing.T) {
	const src = `
struct BoolPair {
	a: bool,
	b: bool,
}

@group(0) @binding(0) var<storage, read_write> out: array<u32>;

var<workgroup> count: atomic<u32>;
var<workgroup> tile: array<f32, 3>;
var<workgroup> flag: bool;
var<workgroup> flags: array<bool, 8>;
var<workgroup> pair: BoolPair;
var<workgroup> grid: array<array<u32, 4>, 2>;

@compute @workgroup_size(4, 2)
fn cs_main(@builtin(local_invocation_index) lidx: u32) {
	_ = atomicAdd(&count, 1u);
	tile[lidx % 3u] = 1.0;
	if (flag || flags[lidx] || pair.a) {
		out[lidx] = grid[0][0];
	}
	workgroupBarrier();
	out[lidx] = atomicLoad(&count);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	idx := strings.Index(out.ComputeSource, "void cs_main(")
	if idx < 0 {
		t.Fatalf("missing cs_main:\n%s", out.ComputeSource)
	}
	body := out.ComputeSource[idx:]
	zeroBarrier := strings.Index(body, "GroupMemoryBarrierWithGroupSync();")
	firstOp := strings.Index(body, "InterlockedAdd(")
	if zeroBarrier < 0 || firstOp < 0 || zeroBarrier > firstOp {
		t.Fatalf("workgroup zeroing barrier must precede kernel body:\n%s", body)
	}
	for _, want := range []string{
		"if (__local_invocation_index == 0u) {",
		"W0 = (uint)0;",
		"W2 = (bool)0;",
		"W4 = (S0)0;",
		"for (uint __wg_i = __local_invocation_index; __wg_i < 3u; __wg_i += 8u)",
		"W1[__wg_i] = (float)0;",
		"for (uint __wg_i = __local_invocation_index; __wg_i < 8u; __wg_i += 8u)",
		"W3[__wg_i] = (bool)0;",
		"W5[__wg_i / 4u][__wg_i % 4u] = (uint)0;",
	} {
		if !strings.Contains(body[:zeroBarrier], want) {
			t.Errorf("workgroup zeroing prelude missing %q:\n%s", want, body)
		}
	}
}

func TestCompilePipelineHLSLNumWorkgroupsRegister(t *testing.T) {
	const src = `
struct Params {
	scale: u32,
}
@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(1)
fn main(@builtin(num_workgroups) nwg: vec3<u32>) {
	out[0] = nwg.x * params.scale;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if !out.HasNumWorkgroups || out.NumWorkgroupsRegister != 1 {
		t.Fatalf("HasNumWorkgroups=%v NumWorkgroupsRegister=%d, want true, 1", out.HasNumWorkgroups, out.NumWorkgroupsRegister)
	}
	if !strings.Contains(out.ComputeSource, "cbuffer __NSGoComputeMeta : register(b1)") {
		t.Errorf("missing __NSGoComputeMeta at register(b1):\n%s", out.ComputeSource)
	}
}

func TestHLSLFallbackReturnForTrailingLoops(t *testing.T) {
	t.Run("pipeline_helpers_and_types", func(t *testing.T) {
		const src = `
struct Hit {
	pos: vec3<f32>,
	idx: u32,
}

@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> output: array<u32>;

fn findBool(x: u32) -> bool {
	var n = x;
	loop {
		if (n == 0u) {
			return false;
		}
		if (input[n] > 5u) {
			return true;
		}
		n = input[n + 1u];
	}
}

fn findVec(x: u32) -> vec3<f32> {
	var n = x;
	loop {
		if (n == 0u) {
			return vec3<f32>(1.0, 2.0, 3.0);
		}
		n = input[n];
	}
}

fn findMat(x: u32) -> mat2x3<f32> {
	var n = x;
	loop {
		if (n == 0u) {
			return mat2x3<f32>(vec3<f32>(1.0, 0.0, 0.0), vec3<f32>(0.0, 1.0, 0.0));
		}
		n = input[n];
	}
}

fn findStruct(x: u32) -> Hit {
	var n = x;
	if (n == 0u) {
		return Hit(vec3<f32>(0.0), 0u);
	} else {
		loop {
			if (input[n] > 3u) {
				return Hit(vec3<f32>(f32(n)), n);
			}
			n = input[n];
		}
	}
}

fn findArray(x: u32) -> array<u32, 2> {
	var n = x;
	loop {
		if (input[n] > 0u) {
			return array<u32, 2>(n, n + 1u);
		}
		n = n + 1u;
	}
}

fn directIfElse(x: u32) -> u32 {
	if (x > 5u) {
		return 1u;
	} else {
		return 2u;
	}
}

fn voidLoop(x: u32) {
	var n = x;
	loop {
		if (n == 0u) {
			return;
		}
		n = input[n];
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	var acc = 0u;
	for (var i = 0u; i < input[0]; i++) {
		if (findBool(id.x + i)) {
			acc++;
		}
		let v = findVec(i);
		let m = findMat(i);
		let h = findStruct(i);
		let a = findArray(i);
		voidLoop(i);
		acc += directIfElse(i) + h.idx + a[0] + u32(v.x + m[0].x);
	}
	output[id.x] = acc;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"\treturn (bool)0;\n}",
			"\treturn (float3)0;\n}",
			"\treturn (float3x2)0;\n}",
			"\treturn (S0)0;\n}",
			"\treturn (R0)0;\n}",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing fallback return %q:\n%s", want, out.ComputeSource)
			}
		}
		// directIfElse ends syntactically in return on both branches; no fallback needed.
		if strings.Contains(out.ComputeSource, "return (uint)0;") {
			t.Errorf("HLSL CS emitted unnecessary fallback return for directIfElse:\n%s", out.ComputeSource)
		}
		// voidLoop returns void; must not emit a value return.
		if strings.Contains(out.ComputeSource, "return (void)0;") {
			t.Errorf("HLSL CS emitted invalid void fallback return:\n%s", out.ComputeSource)
		}
	})

	t.Run("fragment_and_view_shader", func(t *testing.T) {
		const pipeSrc = `
@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var v = pos.x;
	loop {
		if (v >= 0.0) {
			return vec4<f32>(v, 0.0, 0.0, 1.0);
		}
		v = v + 1.0;
	}
}
`
		pProg, err := wgsl.CompilePipeline(pipeSrc)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		pOut, err := hlsl.CompilePipeline(pProg.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		if !strings.Contains(pOut.PixelSource, "\t}\n\treturn (float4)0;\n}") {
			t.Errorf("HLSL pipeline PS missing fallback return after trailing loop:\n%s", pOut.PixelSource)
		}

		const viewSrc = `
fn pick(x: f32) -> f32 {
	var v = x;
	loop {
		if (v > 0.5) {
			return v;
		}
		v = v + 0.25;
	}
}

fn shade(uv: vec2f) -> vec4f {
	var v = pick(uv.x);
	loop {
		if (v >= 0.0) {
			return vec4f(v, uv.y, 0.0, 1.0);
		}
		v = v + 1.0;
	}
}
`
		vProg, err := wgsl.Compile(viewSrc)
		if err != nil {
			t.Fatalf("wgsl.Compile: %v", err)
		}
		_, ps, _, _ := hlsl.Compile(vProg.IR)
		if !strings.Contains(ps, "\treturn (float)0;\n}") {
			t.Errorf("hlsl.Compile missing helper fallback return:\n%s", ps)
		}
		if !strings.Contains(ps, "\treturn (float4)0;\n}") {
			t.Errorf("hlsl.Compile missing PSMain fallback return:\n%s", ps)
		}
		frag := hlsl.Fragment(vProg.IR, "Shade", 0, 0)
		if !strings.Contains(frag, "\treturn (float)0;\n}") || !strings.Contains(frag, "\treturn (float4)0;\n}") {
			t.Errorf("hlsl.Fragment missing fallback returns:\n%s", frag)
		}
	})
}

func TestHLSLFlattenPrivateStructWithArrays(t *testing.T) {
	t.Run("issue4735_repro", func(t *testing.T) {
		const src = `
struct Stack {
	items: array<i32, 8>,
	n: u32,
}

@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

var<private> stk: Stack;

fn push(v: i32) {
	if (stk.n < 8u) {
		stk.items[stk.n] = v;
		stk.n++;
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	stk.n = 0u;
	for (var i = 0u; i < u32(input[0]); i++) {
		push(input[i + 1u]);
	}
	var s = 0;
	for (var i = 0u; i < stk.n; i++) {
		s += stk.items[i];
	}
	output[id.x] = s;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"static A0 P0_M0;",
			"static uint P0_M1;",
			"void __write_P0(S1 v)",
			"P0_M0 = v.M0;",
			"P0_M1 = v.M1;",
			"(P0_M0)[min(P0_M1, 7u)] = l0;",
			"P0_M1 = (P0_M1 + 1u);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		for _, forbid := range []string{"static S1 P0;", "(P0).M0", "(P0).M1"} {
			if strings.Contains(out.ComputeSource, forbid) {
				t.Errorf("HLSL CS should not contain unflattened %q:\n%s", forbid, out.ComputeSource)
			}
		}
	})

	t.Run("nested_structs_multiple_arrays_copy_pass_return_and_ptr", func(t *testing.T) {
		const src = `
struct Meta {
	tag: u32,
	weight: f32,
}

struct Stack {
	items: array<i32, 4>,
	weights: array<f32, 4>,
	n: u32,
}

struct State {
	meta: Meta,
	stack: Stack,
	extra: u32,
}

@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

var<private> st: State;
var<private> backup: State;
var<private> plain: Meta;

fn make_stack(seed: i32) -> Stack {
	var s: Stack;
	s.items[0] = seed;
	s.weights[0] = 1.0;
	s.n = 1u;
	return s;
}

fn sum_state(v: State) -> i32 {
	var acc = i32(v.meta.tag + v.extra);
	for (var i = 0u; i < v.stack.n; i++) {
		acc += v.stack.items[i] + i32(v.stack.weights[i]);
	}
	return acc;
}

fn clone_state() -> State {
	return st;
}

fn reset_state(p: ptr<private, State>) -> u32 {
	p.extra = 3u;
	p.stack.items[0] = 7;
	p.stack.n = 1u;
	return p.extra;
}

fn bump_first(a: ptr<private, array<i32, 4>>) {
	(*a)[0] = (*a)[0] + 1;
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	plain = Meta(2u, 0.5);
	st.meta = plain;
	st.stack = make_stack(input[0]);
	for (var i = 1u; i < u32(input[1]); i++) {
		if (st.stack.n < 4u) {
			st.stack.items[st.stack.n] = input[i + 1u];
			st.stack.weights[st.stack.n] = f32(i);
			st.stack.n++;
		}
	}
	backup = st;
	let snap = clone_state();
	let r = reset_state(&backup);
	bump_first(&st.stack.items);
	output[id.x] = sum_state(snap) + sum_state(st) + sum_state(backup) + i32(r);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"static S0 P0_M0;",
			"static A1 P0_M1_M0;",
			"static A2 P0_M1_M1;",
			"static uint P0_M1_M2;",
			"static uint P0_M2;",
			"static S0 P2;",
			"__read_P0_M1()",
			"__read_P0()",
			"__write_P0_M1(",
			"__write_P0(",
			"__read_P1()",
			"__write_P1(",
			"(P0_M1_M0)[min(P0_M1_M2, 3u)] =",
			"__ptr0 = __read_P1();",
			"__write_P1(__ptr0);",
			"(P0_M1_M0);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		// Nested helpers must precede parent helpers.
		if iChild, iParent := strings.Index(out.ComputeSource, "__read_P0_M1() {"), strings.Index(out.ComputeSource, "__read_P0() {"); iChild < 0 || iParent < 0 || iChild >= iParent {
			t.Errorf("__read_P0_M1 must precede __read_P0:\n%s", out.ComputeSource)
		}
		if iChild, iParent := strings.Index(out.ComputeSource, "void __write_P0_M1("), strings.Index(out.ComputeSource, "void __write_P0("); iChild < 0 || iParent < 0 || iChild >= iParent {
			t.Errorf("__write_P0_M1 must precede __write_P0:\n%s", out.ComputeSource)
		}
		// Plain struct without arrays must stay unflattened.
		if strings.Contains(out.ComputeSource, "P2_M0") {
			t.Errorf("plain struct P2 without arrays should not be flattened:\n%s", out.ComputeSource)
		}
	})

	t.Run("view_shader_compile_and_fragment", func(t *testing.T) {
		const viewSrc = `
struct Stack {
	items: array<i32, 8>,
	n: u32,
}

var<private> stk: Stack;

fn push(v: i32) {
	if (stk.n < 8u) {
		stk.items[stk.n] = v;
		stk.n++;
	}
}

fn tweak(s: ptr<private, Stack>) -> i32 {
	s.items[0] = s.items[0] + 1;
	return s.items[0];
}

fn shade(uv: vec2f) -> vec4f {
	stk.n = 0u;
	let count = u32(uv.x * 6.0);
	for (var i = 0u; i < count; i++) {
		push(i32(i) + 1);
	}
	let first = tweak(&stk);
	let snap = stk;
	var acc = first + snap.items[0];
	for (var i = 0u; i < stk.n; i++) {
		acc += stk.items[i];
	}
	return vec4f(f32(acc), uv.y, 0.0, 1.0);
}
`
		vProg, err := wgsl.Compile(viewSrc)
		if err != nil {
			t.Fatalf("wgsl.Compile: %v", err)
		}
		_, ps, _, _ := hlsl.Compile(vProg.IR)
		frag := hlsl.Fragment(vProg.IR, "Shade", 0, 0)
		for name, out := range map[string]string{"hlsl.Compile": ps, "hlsl.Fragment": frag} {
			for _, want := range []string{
				"static int P0_M0[8];",
				"static uint P0_M1;",
				"__read_P0()",
				"void __write_P0(",
				"(P0_M0)[min(P0_M1, 7u)] = l0;",
				"__ptr0 = __read_P0();",
				"__write_P0(__ptr0);",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("%s missing %q:\n%s", name, want, out)
				}
			}
			if strings.Contains(out, "static S0 P0;") {
				t.Errorf("%s should not emit unflattened static S0 P0:\n%s", name, out)
			}
		}
	})
}

// The vertex and fragment stages' UAVs share one row of slots with the color targets, so their registers stay clear of the targets' and of each other's, while the compute stage's start at u0 (#6156).
func TestGraphicsStorageRegisters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var<storage, read_write> kernelOnly: array<u32>;
@group(0) @binding(1) var dst: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(2) var<storage, read_write> counts: array<u32>;
@group(0) @binding(3) var<storage, read_write> seen: array<u32>;
@group(0) @binding(4) var<uniform> tint: vec4<f32>;

fn count(i: u32) { counts[i] = 1u; }

@vertex fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	seen[i] = i;
	return vec4<f32>(0.0);
}
@fragment fn fs(@builtin(position) at: vec4<f32>) -> @location(0) vec4<f32> {
	textureStore(dst, vec2<i32>(at.xy), tint);
	count(3u);
	return tint;
}
@compute @workgroup_size(1) fn cs() {
	kernelOnly[0] = 1u;
	count(0u);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatal(err)
	}
	const (
		buffer  = shaderir.BindingStorageBufferReadWrite
		texture = shaderir.BindingStorageTexture
	)
	tint := hlsl.RegisterBinding{Binding: 4, Kind: shaderir.BindingUniformBuffer}
	drawBase := hlsl.RegisterBinding{Group: shaderir.DrawBaseGroup, Kind: shaderir.BindingUniformBuffer, Register: 1}
	for _, tc := range []struct {
		stage string
		got   []hlsl.RegisterBinding
		want  []hlsl.RegisterBinding
	}{
		{"vertex", out.VertexRegisters, []hlsl.RegisterBinding{{Binding: 3, Kind: buffer, Register: 63}, tint, drawBase}},
		{"pixel", out.PixelRegisters, []hlsl.RegisterBinding{{Binding: 1, Kind: texture, Register: 7}, {Binding: 2, Kind: buffer, Register: 6}, tint}},
		{"compute", out.Registers, []hlsl.RegisterBinding{{Binding: 0, Kind: buffer}, {Binding: 1, Kind: texture, Register: 1}, {Binding: 2, Kind: buffer, Register: 2}, {Binding: 3, Kind: buffer, Register: 3}, tint}},
	} {
		if !slices.Equal(tc.got, tc.want) {
			t.Errorf("%s registers = %+v, want %+v", tc.stage, tc.got, tc.want)
		}
	}
	graphics := []string{"RWByteAddressBuffer B0 : register(u8);", "RWTexture2D<float4> B1 : register(u7);", "RWByteAddressBuffer B2 : register(u6);", "RWByteAddressBuffer B3 : register(u63);"}
	for _, tc := range []struct {
		stage, source string
		want          []string
	}{
		{"vertex", out.VertexSource, graphics},
		{"pixel", out.PixelSource, graphics},
		{"compute", out.ComputeSource, []string{"RWByteAddressBuffer B0 : register(u0);", "RWTexture2D<float4> B1 : register(u1);", "RWByteAddressBuffer B2 : register(u2);", "RWByteAddressBuffer B3 : register(u3);"}},
	} {
		for _, want := range tc.want {
			if !strings.Contains(tc.source, want) {
				t.Errorf("the %s source lacks %q:\n%s", tc.stage, want, tc.source)
			}
		}
	}
}

// TestDrawBasesOnlyWhereRead checks that a vertex stage has the constant buffer of a draw's bases only if it reads vertex_index or instance_index, and that one without a register to spare is refused.
func TestDrawBasesOnlyWhereRead(t *testing.T) {
	compile := func(src string) (hlsl.PipelineSource, error) {
		t.Helper()
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		return hlsl.CompilePipeline(prog.IR)
	}
	out, err := compile(`@vertex fn vs(@location(0) p: vec4<f32>) -> @builtin(position) vec4<f32> { return p; }`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.VertexSource, "__NSGoDrawBase") || len(out.VertexRegisters) != 0 {
		t.Errorf("a shader that reads no index has registers %v:\n%s", out.VertexRegisters, out.VertexSource)
	}
	for _, index := range []string{"vertex_index", "instance_index"} {
		out, err := compile(`@vertex fn vs(@builtin(` + index + `) i: u32) -> @builtin(position) vec4<f32> { return vec4<f32>(f32(i)); }`)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.VertexSource, "cbuffer __NSGoDrawBase : register(b0) {\n\tuint2 __draw_args;\n\tuint __base_vertex;\n\tuint __first_instance;\n};") {
			t.Errorf("%s: no draw bases in\n%s", index, out.VertexSource)
		}
	}
	var full, sum strings.Builder
	for i := range 14 {
		fmt.Fprintf(&full, "@group(%d) @binding(%d) var<uniform> u%d: vec4<f32>;\n", i/8, i%8, i)
		fmt.Fprintf(&sum, " + u%d", i)
	}
	if _, err := compile(full.String() + `@vertex fn vs(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> { return vec4<f32>(f32(i))` + sum.String() + `; }`); err == nil || !strings.Contains(err.Error(), "vertex_index") {
		t.Errorf("14 uniform buffers and vertex_index: %v, want an error that names it", err)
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
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, forbidden := range []string{"discard;", "ddx(", "W0["} {
		if strings.Contains(out.VertexSource, forbidden) {
			t.Errorf("vertex source contains %q:\n%s", forbidden, out.VertexSource)
		}
	}
	if !strings.Contains(out.PixelSource, "discard;") || !strings.Contains(out.PixelSource, "ddx(") {
		t.Errorf("pixel source missing discard or ddx:\n%s", out.PixelSource)
	}
	if strings.Contains(out.PixelSource, "W0[") {
		t.Errorf("pixel source contains workgroup access:\n%s", out.PixelSource)
	}
	for _, forbidden := range []string{"discard;", "ddx("} {
		if strings.Contains(out.ComputeSource, forbidden) {
			t.Errorf("compute source contains %q:\n%s", forbidden, out.ComputeSource)
		}
	}
	if !strings.Contains(out.ComputeSource, "W0[") {
		t.Errorf("compute source missing workgroup helper:\n%s", out.ComputeSource)
	}
}
