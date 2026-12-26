package msl_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
	irwgsl "github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

func TestCompilePipelineVec3HostShareableLayouts(t *testing.T) {
	t.Run("vec3_followed_by_scalar_in_uniform_and_storage", func(t *testing.T) {
		const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<uniform> u: Packet;
@group(0) @binding(1) var<storage, read> arr: array<Packet>;

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let p = arr[1u];
	return vec4<f32>(u.d + p.d, u.s + p.s);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {",
			"\tpacked_float3 M0;",
			"\tfloat M1;",
			"float3((B0).M0)",
			"float3((l1).M0)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "__pad") {
			t.Errorf("MSL emitted unexpected padding in tightly packed {vec3, f32}:\n%s", out.Source)
		}
	})

	t.Run("leading_and_trailing_padding_for_vec3_and_ivec3_uvec3", func(t *testing.T) {
		const src = `
struct Mixed {
	lead: f32,
	fv: vec3<f32>,
	afterF: f32,
	iv: vec3<i32>,
	afterI: i32,
	uv: vec3<u32>,
	tail: vec3<f32>,
}

@group(0) @binding(0) var<uniform> m: Mixed;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let fsum = m.fv + m.tail + vec3<f32>(m.lead + m.afterF);
	let isum = f32(m.iv.x + m.afterI);
	let usum = f32(m.uv.z);
	return vec4<f32>(fsum.x + isum, fsum.y + usum, fsum.z, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		st := prog.IR.Bindings[0].Type
		if st.StorageStructFieldOffset(0) != 0 || st.StorageStructFieldOffset(1) != 16 || st.StorageStructFieldOffset(2) != 28 ||
			st.StorageStructFieldOffset(3) != 32 || st.StorageStructFieldOffset(4) != 44 || st.StorageStructFieldOffset(5) != 48 ||
			st.StorageStructFieldOffset(6) != 64 || st.StorageSizeBytes() != 80 {
			t.Fatalf("unexpected WGSL layout: size=%d offsets=[%d %d %d %d %d %d %d]",
				st.StorageSizeBytes(),
				st.StorageStructFieldOffset(0), st.StorageStructFieldOffset(1), st.StorageStructFieldOffset(2),
				st.StorageStructFieldOffset(3), st.StorageStructFieldOffset(4), st.StorageStructFieldOffset(5), st.StorageStructFieldOffset(6))
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {",
			"\tfloat M0;\n\tuchar __pad0[12];\n\tpacked_float3 M1;\n\tfloat M2;\n\tpacked_int3 M3;\n\tint M4;\n\tpacked_uint3 M5;\n\tuchar __pad1[4];\n\tpacked_float3 M6;\n\tuchar __pad2[4];",
			"float3((B0).M1)",
			"int3((B0).M3)",
			"uint3((B0).M5)",
			"float3((B0).M6)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("vec3_followed_by_vec2_and_nested_structs", func(t *testing.T) {
		const src = `
struct Inner {
	v: vec3<f32>,
}

struct Outer {
	tag: f32,
	inner: Inner,
	pair: vec2<f32>,
	v3: vec3<f32>,
	v2: vec2<f32>,
}

@group(0) @binding(0) var<uniform> o: Outer;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(o.inner.v + o.v3, o.tag + o.pair.x + o.v2.y);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {\n\tpacked_float3 M0;\n\tuchar __pad0[4];\n};",
			"struct S1 {\n\tfloat M0;\n\tS0 M1;\n\tfloat2 M2;\n\tuchar __pad0[8];\n\tpacked_float3 M3;\n\tfloat2 M4;\n};",
			"float3(((B0).M1).M0)",
			"float3((B0).M3)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("arrays_of_vec3_keep_unpacked_float3_stride_16", func(t *testing.T) {
		const src = `
struct Uniforms {
	pts: array<vec3<f32>, 3>,
	scale: f32,
}

struct RuntimeBuf {
	count: u32,
	dirs: array<vec3<f32>>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var<storage, read> rb: RuntimeBuf;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.pts[2] + rb.dirs[1], u.scale + f32(rb.count));
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct S0 {\n\tarray<float3, 3> M0;\n\tfloat M1;\n};",
			"struct S1 {\n\tuint M0;\n\tfloat3 M1[1];\n};",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "packed_float3") {
			t.Errorf("array<vec3<f32>> must keep unpacked float3 (stride 16), got:\n%s", out.Source)
		}
	})

	t.Run("matrices_mat2x3_mat3x3_mat4x3_followed_by_scalar", func(t *testing.T) {
		const src = `
struct Mats {
	m23: mat2x3<f32>,
	s0: f32,
	m33: mat3x3<f32>,
	s1: f32,
	m43: mat4x3<f32>,
	s2: f32,
}

@group(0) @binding(0) var<uniform> u: Mats;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let a = u.m23 * vec2<f32>(1.0, 2.0);
	let b = u.m33 * a;
	let c = u.m43 * vec4<f32>(b, u.s0 + u.s1 + u.s2);
	return vec4<f32>(c, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct S0 {\n\tfloat2x3 M0;\n\tfloat M1;\n\tfloat3x3 M2;\n\tfloat M3;\n\tfloat4x3 M4;\n\tfloat M5;\n};",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("local_only_structs_keep_float3_while_shared_structs_convert_cleanly", func(t *testing.T) {
		const src = `
struct Shared {
	lead: f32,
	v: vec3<f32>,
	s: f32,
}

struct LocalOnly {
	v: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<storage, read> src: array<Shared>;
@group(0) @binding(1) var<storage, read_write> dst: array<Shared>;

fn bump(p: Shared) -> Shared {
	var localOnly = LocalOnly(p.v, p.s);
	return Shared(p.lead, localOnly.v + vec3<f32>(1.0, 2.0, 3.0), localOnly.s + 0.5);
}

@compute @workgroup_size(1)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	var cur = bump(src[i]);
	cur.v.x += 2.0;
	cur.v = cur.v * 2.0;
	dst[i] = cur;
	dst[i].v = vec3<f32>(4.0, 5.0, 6.0);
	dst[i].v.y += 1.0;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {\n\tfloat M0;\n\tuchar __pad0[12];\n\tpacked_float3 M1;\n\tfloat M2;\n};",
			"S0 __make_S0(float a0, float3 a1, float a2) {",
			"r.M1 = packed_float3(a1);",
			"struct S1 {\n\tfloat3 M0;\n\tfloat M1;\n};",
			"S1{float3((l0).M1), (l0).M2}",
			"__make_S0((l0).M0, ((l1).M0 + float3(1.0f, 2.0f, 3.0f)), ((l1).M1 + 0.5f))",
			"((l1).M1).x = ((float3((l1).M1)).x + 2.0f);",
			"(l1).M1 = packed_float3((float3((l1).M1) * 2.0f));",
			"((B1)[l0]).M1 = packed_float3(float3(4.0f, 5.0f, 6.0f));",
			"(((B1)[l0]).M1).y = ((float3(((B1)[l0]).M1)).y + 1.0f);",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})
}

func TestCompilePipelineUniformNaturalSize(t *testing.T) {
	const src = `
struct ScalarQuad { r: f32, g: f32, b: f32, a: f32 }
struct Uniforms { colors: array<ScalarQuad, 2>, tail: f32 }
@group(0) @binding(0) var<uniform> u: Uniforms;
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.colors[1].g, u.tail, u.colors[0].b, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	st := prog.IR.Bindings[0].Type
	if off, size, align := st.StorageStructFieldOffset(1), st.StorageSizeBytes(), st.StorageAlignBytes(); off != 32 || size != 36 || align != 4 {
		t.Fatalf("WGSL tail offset, size, alignment = %d, %d, %d; want 32, 36, 4", off, size, align)
	}
	out, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatal(err)
	}
	// No extra alignment or padding: in Metal, S0 is 16 bytes aligned
	// to 4, so S1 has a 32-byte array, then a float, and is 36 bytes.
	for _, want := range []string{
		"struct S0 {\n\tfloat M0;\n\tfloat M1;\n\tfloat M2;\n\tfloat M3;\n};",
		"struct S1 {\n\tarray<S0, 2> M0;\n\tfloat M1;\n};",
	} {
		if !strings.Contains(out.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, out.Source)
		}
	}
}

// TestStructOffsetsMatchWGSLInIRAndMSL checks the IR's WGSL offsets and the MSL struct that pads to them; the GLSL, HLSL and WGSL writers are only checked to accept the struct. HLSL lays it out by cbuffer and StructuredBuffer packing, a gap tracked in GitHub issues.
func TestStructOffsetsMatchWGSLInIRAndMSL(t *testing.T) {
	const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
	lead: f32,
	tail: vec3<f32>,
}

@group(0) @binding(0) var<uniform> u: Packet;
@group(0) @binding(1) var<storage, read> buf: array<Packet>;

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let p = buf[0];
	return vec4<f32>(u.d + p.tail, u.s + p.lead);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	st := prog.IR.Bindings[0].Type
	if got := [4]int{st.StorageStructFieldOffset(0), st.StorageStructFieldOffset(1), st.StorageStructFieldOffset(2), st.StorageStructFieldOffset(3)}; got != [4]int{0, 12, 16, 32} {
		t.Fatalf("WGSL offsets = %v, want [0 12 16 32]", got)
	}
	if st.StorageSizeBytes() != 48 || st.StorageStride() != 48 {
		t.Fatalf("struct size = %d, array stride = %d, want 48 each", st.StorageSizeBytes(), st.StorageStride())
	}

	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	if !strings.Contains(mslOut.Source, "struct alignas(16) S0 {\n\tpacked_float3 M0;\n\tfloat M1;\n\tfloat M2;\n\tuchar __pad0[12];\n\tpacked_float3 M3;\n\tuchar __pad1[4];\n};") {
		t.Errorf("unexpected MSL struct layout:\n%s", mslOut.Source)
	}
	if _, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430); err != nil {
		t.Errorf("glsl.CompilePipeline: %v", err)
	}
	if _, err := hlsl.CompilePipeline(prog.IR); err != nil {
		t.Errorf("hlsl.CompilePipeline: %v", err)
	}
	wgslSrc, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Errorf("irwgsl.CompilePipeline: %v", err)
	}
	if _, err := wgsl.CompilePipeline(wgslSrc); err != nil {
		t.Errorf("WGSL round-trip: %v", err)
	}
}

// TestCompilePipelineHelperPackedVec3 checks a helper that reads a buffer struct copied into its own local.
func TestCompilePipelineHelperPackedVec3(t *testing.T) {
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub:  []shaderir.Type{{Main: shaderir.Vec3}, {Main: shaderir.Float}},
	}
	p := &shaderir.Program{
		Bindings: []shaderir.Binding{
			{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Type: st},
		},
		Funcs: []shaderir.Func{
			{
				Index:  0,
				Return: shaderir.Type{Main: shaderir.Vec4},
				Block: &shaderir.Block{
					LocalVars:           []shaderir.Type{st},
					LocalVarIndexOffset: 0,
					Stmts: []shaderir.Stmt{
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 0},
								{Type: shaderir.BindingVariable, Index: 0},
							},
						},
						{
							Type: shaderir.Return,
							Exprs: []shaderir.Expr{
								{
									Type: shaderir.Call,
									Exprs: []shaderir.Expr{
										{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F},
										{
											Type: shaderir.FieldSelector,
											Exprs: []shaderir.Expr{
												{Type: shaderir.LocalVariable, Index: 0},
												{Type: shaderir.StructMember, Index: 0},
											},
										},
										{
											Type: shaderir.FieldSelector,
											Exprs: []shaderir.Expr{
												{Type: shaderir.LocalVariable, Index: 0},
												{Type: shaderir.StructMember, Index: 1},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Return,
						Exprs: []shaderir.Expr{
							{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.FunctionExpr, Index: 0}}},
						},
					},
				},
			},
		},
	}
	out, err := msl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	if !strings.Contains(out.Source, "float4(float3((l0).M0), (l0).M1)") {
		t.Errorf("expected helper packed_float3 read to unwrap to float3:\n%s", out.Source)
	}
}

// TestCompilePipelineNestedBlockPackedVec3 checks that a buffer struct local declared in a function's outer block keeps its packed vec3 reads and writes inside if and for bodies, in a helper and in an entry point.
func TestCompilePipelineNestedBlockPackedVec3(t *testing.T) {
	const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<uniform> u: Packet;

fn shade(k: f32) -> vec4<f32> {
	var p = u;
	if (k > 0.5) {
		p.d = p.d * k;
	}
	for (var i = 0; i < 2; i++) {
		p.s = p.s + p.d.x;
	}
	return vec4<f32>(p.d, p.s);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var q = u;
	if (pos.x > 1.0) {
		q.d = vec3<f32>(pos.y);
	}
	for (var i = 0; i < 2; i++) {
		q.s = q.s + q.d.z;
	}
	return shade(q.s) + vec4<f32>(q.d, 0.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		" = packed_float3((float3((l1).M0) * ",
		"(float3((l1).M0)).x",
		" = packed_float3(float3(",
		"(float3((l1).M0)).z",
		"float4(float3((l1).M0), (l1).M1)",
	} {
		if !strings.Contains(out.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, out.Source)
		}
	}
}

func TestCompilePipelineSeparateModulesAndPrivates(t *testing.T) {
	const vsWGSL = `
struct Uniforms {
	offset: vec2<f32>,
}
@group(0) @binding(0) var<uniform> u: Uniforms;
var<private> p_vs: f32 = 0.25;

fn f_vs(p: vec2<f32>) -> vec2<f32> {
	p_vs = p_vs + 0.0;
	return p + u.offset;
}

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) scale: f32,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) uv: vec2<f32>) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(f_vs(pos), 0.0, 1.0);
	out.uv = uv;
	out.scale = p_vs;
	return out;
}
`
	const fsWGSL = `
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;
var<private> p_fs: f32 = 0.5;

fn f_fs(uv: vec2<f32>) -> vec4<f32> {
	let c = textureSample(tex, samp, uv);
	return vec4<f32>(c.rgb * p_fs, c.a);
}

struct FSIn {
	@location(0) uv: vec2<f32>,
	@location(1) scale: f32,
}

@fragment
fn fs_main(in: FSIn) -> @location(0) vec4<f32> {
	let c = f_fs(in.uv);
	return vec4<f32>(c.rgb + vec3<f32>(in.scale), c.a);
}
`
	vsProg, err := wgsl.CompilePipeline(vsWGSL)
	if err != nil {
		t.Fatalf("compile vs: %v", err)
	}
	fsProg, err := wgsl.CompilePipeline(fsWGSL)
	if err != nil {
		t.Fatalf("compile fs: %v", err)
	}

	// Independent stage compilation across MSL, HLSL, GLSL, GLES, and WGSL.
	vsMSL, err := msl.CompilePipeline(vsProg.IR)
	if err != nil {
		t.Fatalf("msl vs: %v", err)
	}
	fsMSL, err := msl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("msl fs: %v", err)
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n};",
		"thread Privates& privates",
		"Privates privates = {};",
		"privates.P0",
		"constant S0& B0 [[buffer(8)]]",
		"vertex StageOut vs_main(",
	} {
		if !strings.Contains(vsMSL.Source, want) {
			t.Errorf("VS MSL missing %q:\n%s", want, vsMSL.Source)
		}
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n};",
		"thread Privates& privates",
		"Privates privates = {};",
		"privates.P0",
		"texture2d<float> B0 [[texture(0)]]",
		"sampler B1 [[sampler(0)]]",
		"B0.sample(B1,",
		"fragment float4 fs_main(",
	} {
		if !strings.Contains(fsMSL.Source, want) {
			t.Errorf("FS MSL missing %q:\n%s", want, fsMSL.Source)
		}
	}
	if len(vsMSL.Slots) != 1 || vsMSL.Slots[0] != (msl.BindingSlot{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 8}) {
		t.Errorf("VS MSL slots = %+v", vsMSL.Slots)
	}
	if len(fsMSL.Slots) != 2 ||
		fsMSL.Slots[0] != (msl.BindingSlot{Group: 0, Binding: 1, Kind: shaderir.BindingTexture, Slot: 0}) ||
		fsMSL.Slots[1] != (msl.BindingSlot{Group: 0, Binding: 2, Kind: shaderir.BindingSampler, Slot: 0}) {
		t.Errorf("FS MSL slots = %+v", fsMSL.Slots)
	}

	// HLSL, GLSL, and WGSL emit var<private> cleanly per stage.
	fsHLSL, err := hlsl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("hlsl fs: %v", err)
	}
	if !strings.Contains(fsHLSL.PixelSource, "static float P0;") {
		t.Errorf("FS HLSL missing static float P0:\n%s", fsHLSL.PixelSource)
	}
	fsGLSL, err := glsl.CompilePipeline(fsProg.IR, glsl.GLSLVersionDefault)
	if err != nil {
		t.Fatalf("glsl fs: %v", err)
	}
	if !strings.Contains(fsGLSL.FragmentSource, "float P0;") {
		t.Errorf("FS GLSL missing float P0:\n%s", fsGLSL.FragmentSource)
	}
	fsOutWGSL, err := irwgsl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("wgsl fs: %v", err)
	}
	if !strings.Contains(fsOutWGSL, "var<private> P0: f32;") {
		t.Errorf("FS WGSL missing var<private> P0:\n%s", fsOutWGSL)
	}

	// Merged IR also compiles cleanly to MSL with all 3 bindings, both privates, and remapped helpers.
	merged := shaderir.MergeStages(vsProg.IR, fsProg.IR)
	mergedMSL, err := msl.CompilePipeline(merged)
	if err != nil {
		t.Fatalf("msl merged: %v", err)
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n\tfloat P1;\n};",
		"constant S0& B0 [[buffer(8)]]",
		"texture2d<float> B1 [[texture(0)]]",
		"sampler B2 [[sampler(0)]]",
		"B1.sample(B2,",
		"privates.P0",
		"privates.P1",
	} {
		if !strings.Contains(mergedMSL.Source, want) {
			t.Errorf("merged MSL missing %q:\n%s", want, mergedMSL.Source)
		}
	}
}

func TestCompilePipelineArrayLength(t *testing.T) {
	t.Run("compute_top_level_and_struct_embedded_and_helper", func(t *testing.T) {
		const src = `
struct OutBuf {
	count: u32,
	items: array<vec3<f32>>,
}

@group(0) @binding(0) var<storage, read> src: array<f32>;
@group(0) @binding(1) var<storage, read_write> dst: OutBuf;
@group(0) @binding(2) var<storage, read> unused_len: array<u32>;

fn helper_len() -> u32 {
	return arrayLength(&src) + arrayLength(&dst.items);
}

@compute @workgroup_size(8)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let n_src = arrayLength(&src);
	let n_items = arrayLength(&dst.items);
	if (gid.x < n_items && gid.x < n_src) {
		dst.items[gid.x] = vec3<f32>(src[gid.x], f32(unused_len[0]), f32(helper_len()));
	}
	if (gid.x == 0u) {
		dst.count = n_items;
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		if out.BufferSizesSlot != 3 {
			t.Fatalf("BufferSizesSlot = %d, want 3", out.BufferSizesSlot)
		}
		if len(out.BufferSizeBindings) != 2 {
			t.Fatalf("BufferSizeBindings = %+v, want 2 entries", out.BufferSizeBindings)
		}
		if out.BufferSizeBindings[0] != (msl.BindingSlot{Group: 0, Binding: 0, Kind: shaderir.BindingStorageBufferRead, Slot: 0}) ||
			out.BufferSizeBindings[1] != (msl.BindingSlot{Group: 0, Binding: 1, Kind: shaderir.BindingStorageBufferReadWrite, Slot: 1}) {
			t.Fatalf("unexpected BufferSizeBindings: %+v", out.BufferSizeBindings)
		}
		for _, want := range []string{
			"constant uint* __nsgo_buffer_sizes [[buffer(3)]]",
			"constant uint* __nsgo_buffer_sizes)",
			"(__nsgo_buffer_sizes[0] / 4u)",
			"((max(__nsgo_buffer_sizes[1], 16u) - 16u) / 16u)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "sizeof(") {
			t.Errorf("MSL still contains sizeof() for arrayLength:\n%s", out.Source)
		}
	})

	t.Run("render_stages_reserve_slot_after_bindings_and_omit_when_unused", func(t *testing.T) {
		const withLen = `
struct Packet {
	tag: f32,
	vals: array<vec4<f32>>,
}

@group(0) @binding(0) var<storage, read> flat: array<u32>;
@group(0) @binding(1) var<storage, read> pkt: Packet;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	let n = arrayLength(&flat);
	return vec4<f32>(f32(vid), f32(n), 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let m = arrayLength(&pkt.vals);
	return vec4<f32>(f32(m), pkt.tag, 0.0, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(withLen)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		// Render pipelines reserve buffer slots 0..7 for vertex buffers, 8..9 for storage buffers -> 10 for sizes.
		if out.BufferSizesSlot != 10 {
			t.Fatalf("BufferSizesSlot = %d, want 10", out.BufferSizesSlot)
		}
		if len(out.BufferSizeBindings) != 2 {
			t.Fatalf("BufferSizeBindings = %+v, want 2 entries", out.BufferSizeBindings)
		}
		for _, want := range []string{
			"vertex StageOut vs_main(",
			"fragment float4 fs_main(",
			"constant uint* __nsgo_buffer_sizes [[buffer(10)]]",
			"(__nsgo_buffer_sizes[0] / 4u)",
			"((max(__nsgo_buffer_sizes[1], 16u) - 16u) / 16u)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}

		const withoutLen = `
@group(0) @binding(0) var<storage, read> flat: array<u32>;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(f32(flat[0]), 0.0, 0.0, 1.0);
}
`
		noLenProg, err := wgsl.CompilePipeline(withoutLen)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline withoutLen: %v", err)
		}
		noLenOut, err := msl.CompilePipeline(noLenProg.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline withoutLen: %v", err)
		}
		if noLenOut.BufferSizesSlot != 0 || len(noLenOut.BufferSizeBindings) != 0 {
			t.Fatalf("shader without arrayLength reserved buffer sizes: slot=%d bindings=%+v", noLenOut.BufferSizesSlot, noLenOut.BufferSizeBindings)
		}
		if strings.Contains(noLenOut.Source, "__nsgo_buffer_sizes") {
			t.Errorf("shader without arrayLength emitted __nsgo_buffer_sizes:\n%s", noLenOut.Source)
		}
	})
}

// calleeBeforeCallerWGSL calls each function before declaring it, which WGSL allows and MSL, HLSL and GLSL do not (#4252).
const calleeBeforeCallerWGSL = `
@group(0) @binding(0) var<uniform> gain: vec4<f32>;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> VSOut {
	var out: VSOut;
	out.uv = corner(i);
	out.pos = vec4<f32>(out.uv * 2.0 - 1.0, 0.0, 1.0);
	return out;
}

fn shade(uv: vec2<f32>) -> vec4<f32> {
	return vec4<f32>(tint(vec3<f32>(uv, 1.0)), 1.0);
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return shade(in.uv);
}

fn tint(c: vec3<f32>) -> vec3<f32> {
	return c * gain.xyz * half();
}

fn corner(i: u32) -> vec2<f32> {
	return vec2<f32>(f32(i & 1u), f32(i >> 1u)) * half();
}

fn half() -> f32 {
	return 0.5;
}
`

// TestCompilePipelineDefinesCalleesFirst checks that every backend defines a function before the first line that calls it, whatever order the WGSL declares them in.
func TestCompilePipelineDefinesCalleesFirst(t *testing.T) {
	prog, err := wgsl.CompilePipeline(calleeBeforeCallerWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	if len(prog.IR.Funcs) != 4 {
		t.Fatalf("got %d helper functions, want 4", len(prog.IR.Funcs))
	}
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	glslOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionDefault)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	for name, src := range map[string]string{
		"msl":           mslOut.Source,
		"hlsl vertex":   hlslOut.VertexSource,
		"hlsl pixel":    hlslOut.PixelSource,
		"glsl vertex":   glslOut.VertexSource,
		"glsl fragment": glslOut.FragmentSource,
	} {
		checkCalleesDefinedFirst(t, name, src, len(prog.IR.Funcs))
	}
}

var helperRef = regexp.MustCompile(`\bF(\d+)\(`)

// checkCalleesDefinedFirst fails unless each helper Fn is defined before any line that calls it, and every helper is defined.
func checkCalleesDefinedFirst(t *testing.T, name, src string, helpers int) {
	t.Helper()
	defined := map[string]bool{}
	for line := range strings.SplitSeq(src, "\n") {
		refs := helperRef.FindAllStringSubmatch(line, -1)
		if len(refs) == 0 {
			continue
		}
		start := 0
		if !strings.HasPrefix(line, "\t") && strings.HasSuffix(line, "{") {
			defined[refs[0][1]] = true
			start = 1
		}
		for _, r := range refs[start:] {
			if !defined[r[1]] {
				t.Errorf("%s calls F%s before defining it:\n%s", name, r[1], src)
				return
			}
		}
	}
	if len(defined) != helpers {
		t.Errorf("%s defines %d helpers, want %d:\n%s", name, len(defined), helpers, src)
	}
}

// WGSL's coarse and fine derivatives keep their form where a language has it, and fall back to the plain derivative where it does not (#4198).
func TestCompilePipelineDerivativeForms(t *testing.T) {
	const src = `
@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let f = pos.x * pos.y;
	return vec4<f32>(dpdxCoarse(f) + dpdxFine(f), dpdyCoarse(f) + dpdyFine(f), fwidthCoarse(f), fwidthFine(f));
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	glslOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionDefault)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("WGSL round-trip: %v", err)
	}
	for _, c := range []struct {
		lang, src string
		want      []string
	}{
		{"MSL", mslOut.Source, []string{"dfdx(", "dfdy(", "fwidth("}},
		{"HLSL", hlslOut.PixelSource, []string{"ddx_coarse(", "ddx_fine(", "ddy_coarse(", "ddy_fine(", "fwidth("}},
		{"GLSL", glslOut.FragmentSource, []string{"dFdx(", "dFdy(", "fwidth("}},
		{"WGSL", wgslOut, []string{"dpdxCoarse(", "dpdxFine(", "dpdyCoarse(", "dpdyFine(", "fwidthCoarse(", "fwidthFine("}},
	} {
		for _, w := range c.want {
			if !strings.Contains(c.src, w) {
				t.Errorf("%s lacks %q:\n%s", c.lang, w, c.src)
			}
		}
		for _, bad := range []string{"Coarse(", "Fine("} {
			if c.lang != "WGSL" && strings.Contains(c.src, bad) {
				t.Errorf("%s calls a derivative it does not have, %q:\n%s", c.lang, bad, c.src)
			}
		}
	}
}

// TestCompilePipelineZeroesWorkgroupMemory checks that a kernel zeroes its workgroup variables, which WGSL starts at zero and Metal leaves undefined, before its body runs, using threadgroup uint* for 4-byte-aligned variables and threadgroup uchar* for 1-byte-aligned ones.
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
	out, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	body := out.Source[strings.Index(out.Source, "kernel void cs_main("):]
	zeroed := strings.Index(body, "threadgroup_barrier(mem_flags::mem_threadgroup);")
	if zeroed < 0 || zeroed > strings.Index(body, "atomic_fetch_add_explicit") {
		t.Fatalf("the kernel does not zero workgroup memory behind a barrier before its body:\n%s", body)
	}
	for _, tc := range []struct {
		idx       int
		wordAlign bool
	}{
		{0, true},  // atomic<u32>
		{1, true},  // array<f32, 3>
		{2, false}, // bool
		{3, false}, // array<bool, 8>
		{4, false}, // struct BoolPair
		{5, true},  // struct Mixed
	} {
		w := string(rune('0' + tc.idx))
		uintZero := "for (uint __i = __local_invocation_index; __i < sizeof(W" + w + ") / 4; __i += 8u) { reinterpret_cast<threadgroup uint*>(&W" + w + ")[__i] = 0u; }"
		ucharZero := "for (uint __i = __local_invocation_index; __i < sizeof(W" + w + "); __i += 8u) { reinterpret_cast<threadgroup uchar*>(&W" + w + ")[__i] = 0; }"
		if tc.wordAlign {
			if !strings.Contains(body, uintZero) {
				t.Errorf("W%s missing word-aligned zeroing %q:\n%s", w, uintZero, body)
			}
			if strings.Contains(body, "reinterpret_cast<threadgroup uchar*>(&W"+w+")") {
				t.Errorf("W%s unexpectedly used byte zeroing:\n%s", w, body)
			}
		} else {
			if !strings.Contains(body, ucharZero) {
				t.Errorf("W%s missing byte-aligned zeroing %q:\n%s", w, ucharZero, body)
			}
			if strings.Contains(body, "reinterpret_cast<threadgroup uint*>(&W"+w+")") {
				t.Errorf("W%s unexpectedly used misaligned uint* zeroing:\n%s", w, body)
			}
		}
	}
}

func TestCompilePipelineRenamesReservedEntryPoints(t *testing.T) {
	t.Run("compute_reserved_names", func(t *testing.T) {
		for _, tc := range []struct {
			entry string
			want  string
		}{
			{"main", "nsgo_entry_main"},
			{"kernel", "nsgo_entry_kernel"},
			{"device", "nsgo_entry_device"},
			{"class", "nsgo_entry_class"},
			{"float4", "nsgo_entry_float4"},
			{"packed_float3", "nsgo_entry_packed_float3"},
			{"float4x4", "nsgo_entry_float4x4"},
			{"sin", "nsgo_entry_sin"},
			{"faceforward", "nsgo_entry_faceforward"},
			{"StageOut", "nsgo_entry_StageOut"},
			{"S0", "nsgo_entry_S0"},
			{"F0", "nsgo_entry_F0"},
			{"_main", "nsgo_entry_main"},
			{"cs_main", "cs_main"},
		} {
			t.Run(tc.entry, func(t *testing.T) {
				src := fmt.Sprintf(`
@group(0) @binding(0) var<storage, read_write> data: array<u32>;
@compute @workgroup_size(1)
fn %s(@builtin(global_invocation_id) id: vec3<u32>) {
	data[id.x] = data[id.x] + 1u;
}
`, tc.entry)
				prog, err := wgsl.CompilePipeline(src)
				if err != nil {
					t.Fatalf("wgsl.CompilePipeline: %v", err)
				}
				out, err := msl.CompilePipeline(prog.IR)
				if err != nil {
					t.Fatalf("msl.CompilePipeline: %v", err)
				}
				if out.ComputeEntry != tc.want {
					t.Errorf("ComputeEntry = %q, want %q", out.ComputeEntry, tc.want)
				}
				wantDecl := fmt.Sprintf("kernel void %s(", tc.want)
				if !strings.Contains(out.Source, wantDecl) {
					t.Errorf("MSL missing %q:\n%s", wantDecl, out.Source)
				}
				if tc.want != tc.entry {
					badDecl := fmt.Sprintf("kernel void %s(", tc.entry)
					if strings.Contains(out.Source, badDecl) {
						t.Errorf("MSL still emits unrenamed %q:\n%s", badDecl, out.Source)
					}
				}
			})
		}
	})

	t.Run("render_reserved_and_collision_avoidance", func(t *testing.T) {
		for _, tc := range []struct {
			name, vs, fs, wantVS, wantFS string
		}{
			{"vertex_main_fragment_device", "main", "device", "nsgo_entry_main", "nsgo_entry_device"},
			{"vertex_safe_fragment_main", "vs_main", "main", "vs_main", "nsgo_entry_main"},
			{"renamed_avoids_other_stage_literal", "main", "nsgo_entry_main", "nsgo_entry_main_2", "nsgo_entry_main"},
			{"other_stage_literal_before_renamed", "nsgo_entry_main", "main", "nsgo_entry_main", "nsgo_entry_main_2"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				src := fmt.Sprintf(`
@vertex fn %s(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i), 0.0, 0.0, 1.0);
}
@fragment fn %s() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`, tc.vs, tc.fs)
				prog, err := wgsl.CompilePipeline(src)
				if err != nil {
					t.Fatalf("wgsl.CompilePipeline: %v", err)
				}
				out, err := msl.CompilePipeline(prog.IR)
				if err != nil {
					t.Fatalf("msl.CompilePipeline: %v", err)
				}
				if out.VertexEntry != tc.wantVS || out.FragmentEntry != tc.wantFS {
					t.Errorf("entries = (%q, %q), want (%q, %q)", out.VertexEntry, out.FragmentEntry, tc.wantVS, tc.wantFS)
				}
				if !strings.Contains(out.Source, "vertex StageOut "+tc.wantVS+"(") {
					t.Errorf("MSL missing vertex %q:\n%s", tc.wantVS, out.Source)
				}
				if !strings.Contains(out.Source, "fragment float4 "+tc.wantFS+"(") {
					t.Errorf("MSL missing fragment %q:\n%s", tc.wantFS, out.Source)
				}
			})
		}
	})
}

// TestCompilePipelineDiscardsAgainBeforeReturning covers the three forms of a fragment entry point: Apple's compiler can lose a lone discard_fragment in a large shader, so each return is preceded by one behind a volatile flag.
func TestCompilePipelineDiscardsAgainBeforeReturning(t *testing.T) {
	const (
		declare = "\tvolatile bool __discarded = false;\n"
		discard = "\t\t__discarded = true;\n\t\tdiscard_fragment();\n"
	)
	again := func(indent string) string {
		return indent + "if (__discarded) {\n" + indent + "\tdiscard_fragment();\n" + indent + "}\n"
	}
	for _, tc := range []struct {
		name, src string
		want      []string
		returns   int
	}{
		{
			name: "color",
			src: `
@fragment
fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	if (uv.x < 0.5) {
		discard;
	}
	if (uv.y < 0.5) {
		return vec4<f32>(uv, 0.0, 1.0);
	}
	return vec4<f32>(1.0);
}
`,
			want:    []string{declare, discard, again("\t\t\t") + "\t\t\treturn __color;\n", again("\t\t") + "\t\treturn __color;\n"},
			returns: 2,
		},
		{
			name: "outputs",
			src: `
struct Out {
	@location(0) a: vec4<f32>,
	@location(1) b: vec4<f32>,
}

@fragment
fn fs_main(@location(0) uv: vec2<f32>) -> Out {
	var out: Out;
	if (uv.x < 0.5) {
		discard;
	}
	out.a = vec4<f32>(uv, 0.0, 1.0);
	out.b = vec4<f32>(1.0);
	return out;
}
`,
			want:    []string{declare, discard, again("\t") + "\treturn __fout;\n"},
			returns: 1,
		},
		{
			name: "void",
			src: `
@fragment
fn fs_main(@location(0) uv: vec2<f32>) {
	if (uv.x < 0.5) {
		discard;
	}
	if (uv.y < 0.5) {
		return;
	}
}
`,
			want:    []string{declare, discard, again("\t\t") + "\t\treturn;\n", again("\t") + "}\n"},
			returns: 2,
		},
		{
			name: "helper",
			src: `
fn cut(x: f32) -> f32 {
	if (x < 0.5) {
		discard;
	}
	return x;
}

fn shade(uv: vec2<f32>) -> vec4<f32> {
	return vec4<f32>(cut(uv.x), uv.y, 0.0, 1.0);
}

@fragment
fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return shade(uv);
}
`,
			want:    []string{declare, discard, "(thread volatile bool& __discarded, float l0)", "(thread volatile bool& __discarded, float2 l0)", "F0(__discarded, ", "float4 __color = F1(__discarded, ", again("\t\t") + "\t\treturn __color;\n"},
			returns: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := wgsl.CompilePipeline(tc.src)
			if err != nil {
				t.Fatalf("wgsl.CompilePipeline: %v", err)
			}
			out, err := msl.CompilePipeline(prog.IR)
			if err != nil {
				t.Fatalf("msl.CompilePipeline: %v", err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out.Source, want) {
					t.Errorf("MSL has no %q:\n%s", want, out.Source)
				}
			}
			if n := strings.Count(out.Source, "if (__discarded)"); n < tc.returns {
				t.Errorf("%d returns discard again, want at least %d:\n%s", n, tc.returns, out.Source)
			}
		})
	}

	t.Run("no discard", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline("@fragment\nfn fs_main() -> @location(0) vec4<f32> {\n\treturn vec4<f32>(1.0);\n}\n")
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		if strings.Contains(out.Source, "__discarded") {
			t.Errorf("a shader that never discards carries the flag:\n%s", out.Source)
		}
	})
}
