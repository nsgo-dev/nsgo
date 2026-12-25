package gpu_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func readFloat32s(t testing.TB, ct computeTarget, buf *gpu.Buffer, count int) []float32 {
	t.Helper()
	raw := ct.readBytes(t, buf, 0, uint64(count*4))
	if len(raw) != count*4 {
		t.Fatalf("%s ReadBuffer returned %d bytes, want %d", ct.name, len(raw), count*4)
	}
	out := make([]float32, count)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return out
}

func TestWGSLArrayReturnCompute(t *testing.T) {
	t.Run("issue_4614_repro", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var<storage, read_write> data: array<f32>;

fn pair(x: f32) -> array<f32, 2> {
	return array<f32, 2>(x, x * 2.0);
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let p = pair(data[id.x]);
	data[id.x] = p[0] + p[1];
}
`
		mod, err := gpu.CompileWGSL(src)
		if err != nil {
			t.Fatalf("gpu.CompileWGSL: %v", err)
		}
		forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
			dev := ct.dev
			input := []float32{1.5, -2.0, 4.25, 10.0}
			buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
				Data:  packFloat32s(input...),
			})
			if err != nil {
				t.Fatalf("CreateBuffer: %v", err)
			}
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout: %v", err)
			}
			group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: buf}})
			if err != nil {
				t.Fatalf("CreateBindGroup: %v", err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: mod, EntryPoint: "run"},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if err != nil {
				t.Fatalf("CreateComputePipeline: %v", err)
			}
			enc := dev.BeginEncoder()
			pass := enc.BeginComputePass()
			pass.SetPipeline(pipe)
			pass.SetBindGroup(0, group)
			if err := pass.Dispatch(uint32(len(input)), 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			ct.submit(t, enc)

			got := readFloat32s(t, ct, buf, len(input))
			for i, x := range input {
				want := x + x*2.0
				if math.Abs(float64(got[i]-want)) > 1e-5 {
					t.Errorf("%s data[%d] = %v, want %v", ct.name, i, got[i], want)
				}
			}
		})
	})

	t.Run("nested_vectors_structs_and_chaining", func(t *testing.T) {
		const src = `
struct Sample {
	weight: f32,
	color: vec4<f32>,
}

@group(0) @binding(0) var<storage, read> src: array<f32>;
@group(0) @binding(1) var<storage, read_write> dst: array<f32>;

fn pair(x: f32) -> array<f32, 2> {
	return array<f32, 2>(x, x * 2.0);
}

fn forward_pair(x: f32) -> array<f32, 2> {
	return pair(x);
}

fn sum_pair(p: array<f32, 2>) -> f32 {
	return p[0] + p[1];
}

fn make_vecs(x: f32) -> array<vec4<f32>, 4> {
	return array<vec4<f32>, 4>(
		vec4<f32>(x, 1.0, 2.0, 3.0),
		vec4<f32>(x + 1.0, 2.0, 3.0, 4.0),
		vec4<f32>(x + 2.0, 3.0, 4.0, 5.0),
		vec4<f32>(x + 3.0, 4.0, 5.0, 6.0),
	);
}

fn make_samples(x: f32) -> array<Sample, 2> {
	return array<Sample, 2>(
		Sample(x, vec4<f32>(x, 1.0, 0.0, 1.0)),
		Sample(x * 3.0, vec4<f32>(0.0, x + 2.0, 0.0, 1.0)),
	);
}

fn make_grid(x: f32) -> array<array<f32, 2>, 2> {
	return array<array<f32, 2>, 2>(pair(x), pair(x + 1.0));
}

fn sum_grid(g: array<array<f32, 2>, 2>) -> f32 {
	return g[0][0] + g[0][1] + g[1][0] + g[1][1];
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let x = src[id.x];
	let p = pair(x);
	let direct = forward_pair(x)[1];
	let dynVal = pair(x)[id.x % 2u];
	let chained = sum_pair(pair(x));
	let vecVal = make_vecs(x)[2].x + make_vecs(x)[3].w;
	let samp = make_samples(x)[1];
	let sampVal = samp.weight + samp.color.y;
	let gridVal = make_grid(x)[1][0] + sum_grid(make_grid(x));
	dst[id.x] = p[0] + p[1] + direct + dynVal + chained + vecVal + sampVal + gridVal;
}
`
		mod, err := gpu.CompileWGSL(src)
		if err != nil {
			t.Fatalf("gpu.CompileWGSL: %v", err)
		}
		forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
			dev := ct.dev
			input := []float32{1.0, 2.5, -3.0, 4.0}
			inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage,
				Data:  packFloat32s(input...),
			})
			if err != nil {
				t.Fatalf("CreateBuffer in: %v", err)
			}
			outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc,
				Size:  uint64(len(input) * 4),
			})
			if err != nil {
				t.Fatalf("CreateBuffer out: %v", err)
			}
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
				{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout: %v", err)
			}
			group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
				{Binding: 0, Buffer: inBuf},
				{Binding: 1, Buffer: outBuf},
			})
			if err != nil {
				t.Fatalf("CreateBindGroup: %v", err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: mod, EntryPoint: "run"},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if err != nil {
				t.Fatalf("CreateComputePipeline: %v", err)
			}
			enc := dev.BeginEncoder()
			pass := enc.BeginComputePass()
			pass.SetPipeline(pipe)
			pass.SetBindGroup(0, group)
			if err := pass.Dispatch(uint32(len(input)), 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			ct.submit(t, enc)

			got := readFloat32s(t, ct, outBuf, len(input))
			for i, x := range input {
				p0, p1 := x, x*2.0
				direct := x * 2.0
				dynVal := p0
				if i%2 == 1 {
					dynVal = p1
				}
				chained := p0 + p1
				vecVal := (x + 2.0) + 6.0
				sampVal := (x * 3.0) + (x + 2.0)
				gridVal := (x + 1.0) + (x + x*2.0 + (x + 1.0) + (x+1.0)*2.0)
				want := p0 + p1 + direct + dynVal + chained + vecVal + sampVal + gridVal
				if math.Abs(float64(got[i]-want)) > 1e-4 {
					t.Errorf("%s dst[%d] = %v, want %v", ct.name, i, got[i], want)
				}
			}
		})
	})

	t.Run("value_semantics_and_matrix_arrays", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var<storage, read> src: array<f32>;
@group(0) @binding(1) var<storage, read_write> dst: array<f32>;

fn pair(x: f32) -> array<f32, 2> {
	return array<f32, 2>(x, x * 2.0);
}

fn bump(a: array<f32, 2>) -> array<f32, 2> {
	var out = a;
	out[0] = out[0] + 10.0;
	return out;
}

fn make_mats(x: f32) -> array<mat2x2<f32>, 2> {
	return array<mat2x2<f32>, 2>(
		mat2x2<f32>(x, 1.0, 2.0, x + 3.0),
		mat2x2<f32>(x + 4.0, 5.0, 6.0, x + 7.0),
	);
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let x = src[id.x];
	var a = pair(x);
	var b = a;
	b[0] = 99.0;
	let bumped = bump(a);
	var g = array<array<f32, 2>, 2>(a, a);
	g[0][0] = 77.0;
	let mCol = make_mats(x)[1][0];
	// a[0] must remain x (not 99, not x+10, not 77), g[1][0] must remain x.
	dst[id.x] = a[0] + b[0] + bumped[0] + g[1][0] + mCol.x + mCol.y;
}
`
		mod, err := gpu.CompileWGSL(src)
		if err != nil {
			t.Fatalf("gpu.CompileWGSL: %v", err)
		}
		forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
			dev := ct.dev
			input := []float32{1.0, 2.5, -3.0, 4.0}
			inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage,
				Data:  packFloat32s(input...),
			})
			if err != nil {
				t.Fatalf("CreateBuffer in: %v", err)
			}
			outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc,
				Size:  uint64(len(input) * 4),
			})
			if err != nil {
				t.Fatalf("CreateBuffer out: %v", err)
			}
			layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
				{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
				{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
			})
			if err != nil {
				t.Fatalf("CreateBindGroupLayout: %v", err)
			}
			group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
				{Binding: 0, Buffer: inBuf},
				{Binding: 1, Buffer: outBuf},
			})
			if err != nil {
				t.Fatalf("CreateBindGroup: %v", err)
			}
			pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
				Compute: gpu.ShaderStage{Module: mod, EntryPoint: "run"},
				Layouts: []*gpu.BindGroupLayout{layout},
			})
			if err != nil {
				t.Fatalf("CreateComputePipeline: %v", err)
			}
			enc := dev.BeginEncoder()
			pass := enc.BeginComputePass()
			pass.SetPipeline(pipe)
			pass.SetBindGroup(0, group)
			if err := pass.Dispatch(uint32(len(input)), 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			ct.submit(t, enc)

			got := readFloat32s(t, ct, outBuf, len(input))
			for i, x := range input {
				want := x + 99.0 + (x + 10.0) + x + (x + 4.0) + 5.0
				if math.Abs(float64(got[i]-want)) > 1e-4 {
					t.Errorf("%s dst[%d] = %v, want %v", ct.name, i, got[i], want)
				}
			}
		})
	})
}

func TestWGSLArrayReturnRender(t *testing.T) {
	const src = `
struct Channel {
	v: f32,
}

fn pair(x: f32) -> array<f32, 2> {
	return array<f32, 2>(x, x * 2.0);
}

fn sum_pair(p: array<f32, 2>) -> f32 {
	return p[0] + p[1];
}

fn palette() -> array<vec4<f32>, 4> {
	return array<vec4<f32>, 4>(
		vec4<f32>(0.2, 0.0, 0.0, 1.0),
		vec4<f32>(0.0, 0.4, 0.0, 1.0),
		vec4<f32>(0.0, 0.0, 0.6, 1.0),
		vec4<f32>(0.2, 0.4, 0.6, 1.0),
	);
}

fn channels() -> array<Channel, 2> {
	return array<Channel, 2>(Channel(0.25), Channel(0.75));
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var pos = array<vec2<f32>, 3>(
		vec2<f32>(-1.0, -1.0),
		vec2<f32>(3.0, -1.0),
		vec2<f32>(-1.0, 3.0),
	);
	let p = pos[vid];
	return vec4<f32>(p.x, p.y, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let p = pair(0.2);
	let r = p[0] + pair(0.2)[1];          // 0.2 + 0.4 = 0.6
	let g = sum_pair(pair(0.1)) + palette()[1].y; // 0.3 + 0.4 = 0.7
	let b = channels()[1].v;              // 0.75
	return vec4<f32>(r, g, b, 1.0);
}
`
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("gpu.CompileWGSL: %v", err)
	}
	forEachComputeTarget(t, 8, 8, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
			Width:  8,
			Height: 8,
			Format: gpu.FormatRGBA8Unorm,
			Usage:  gpu.TextureRenderAttachment | gpu.TextureCopySrc,
		})
		if err != nil {
			t.Fatalf("CreateTexture: %v", err)
		}
		pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
		})
		if err != nil {
			t.Fatalf("CreatePipeline: %v", err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				Texture:    tex,
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x000000),
			}},
		})
		pass.SetPipeline(pipe)
		pass.Draw(3, 0)
		pass.End()
		ct.submit(t, enc)

		px := ct.readTexture(t, tex, gpu.TextureRegion{Width: 8, Height: 8})
		off := (4*8 + 4) * 4
		got := [4]byte{px[off], px[off+1], px[off+2], px[off+3]}
		want := [4]byte{153, 179, 191, 255} // round(0.6*255), round(0.7*255), round(0.75*255), 255
		for c := range 4 {
			diff := int(got[c]) - int(want[c])
			if diff < -2 || diff > 2 {
				t.Fatalf("%s center pixel = %v, want ~%v", ct.name, got, want)
			}
		}
	})
}
