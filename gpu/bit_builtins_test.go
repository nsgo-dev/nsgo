package gpu_test

import (
	"math"
	"math/bits"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func refFirstLeadingBitU32(u uint32) uint32 {
	if u == 0 {
		return 0xFFFFFFFF
	}
	return 31 - uint32(bits.LeadingZeros32(u))
}

func refFirstLeadingBitI32(x int32) int32 {
	u := uint32(x)
	if x < 0 {
		u = ^u
	}
	if u == 0 {
		return -1
	}
	return int32(31 - bits.LeadingZeros32(u))
}

func refFirstTrailingBitU32(u uint32) uint32 {
	if u == 0 {
		return 0xFFFFFFFF
	}
	return uint32(bits.TrailingZeros32(u))
}

// TestComputeBitCountingBuiltinsU32 verifies all six WGSL bit-counting builtins
// on u32 inputs across both software and hardware compute pipelines (#4588).
func TestComputeBitCountingBuiltinsU32(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> output: array<u32>;

@compute @workgroup_size(16)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let i = id.x;
	if (i >= arrayLength(&input)) {
		return;
	}
	let v = input[i];
	let base = i * 6u;
	output[base + 0u] = reverseBits(v);
	output[base + 1u] = countOneBits(v);
	output[base + 2u] = countLeadingZeros(v);
	output[base + 3u] = countTrailingZeros(v);
	output[base + 4u] = firstLeadingBit(v);
	output[base + 5u] = firstTrailingBit(v);
}
`
	inputs := []uint32{
		0x00000000,
		0x00000001,
		0x00000002,
		0x00000003,
		0x00000080,
		0x00008000,
		0x00010000,
		0x00FF0000,
		0x12345678,
		0x55555555,
		0x7FFFFFFF,
		0x80000000,
		0x80000001,
		0xAAAAAAAA,
		0xDEADBEEF,
		0xFFFFFFFF,
	}

	mod := gpu.MustCompileWGSL(src)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage,
			Data:  packUint32s(inputs...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer input: %v", err)
		}
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Size:  uint64(len(inputs) * 6 * 4),
		})
		if err != nil {
			t.Fatalf("CreateBuffer output: %v", err)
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
		if err := pass.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		got := ct.readUint32s(t, outBuf, len(inputs)*6)
		names := []string{"reverseBits", "countOneBits", "countLeadingZeros", "countTrailingZeros", "firstLeadingBit", "firstTrailingBit"}
		for i, v := range inputs {
			wants := [6]uint32{
				bits.Reverse32(v),
				uint32(bits.OnesCount32(v)),
				uint32(bits.LeadingZeros32(v)),
				uint32(bits.TrailingZeros32(v)),
				refFirstLeadingBitU32(v),
				refFirstTrailingBitU32(v),
			}
			for k, want := range wants {
				if g := got[i*6+k]; g != want {
					t.Errorf("%s(0x%08X) = 0x%08X, want 0x%08X", names[k], v, g, want)
				}
			}
		}
	})
}

// TestComputeBitCountingBuiltinsI32 verifies all six WGSL bit-counting builtins
// on signed i32 inputs (including signed firstLeadingBit semantics) across both
// software and hardware compute pipelines (#4588).
func TestComputeBitCountingBuiltinsI32(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

@compute @workgroup_size(16)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let i = id.x;
	if (i >= arrayLength(&input)) {
		return;
	}
	let v = input[i];
	let base = i * 6u;
	output[base + 0u] = reverseBits(v);
	output[base + 1u] = countOneBits(v);
	output[base + 2u] = countLeadingZeros(v);
	output[base + 3u] = countTrailingZeros(v);
	output[base + 4u] = firstLeadingBit(v);
	output[base + 5u] = firstTrailingBit(v);
}
`
	inputs := []int32{
		0,
		1,
		-1,
		2,
		-2,
		12,
		-12,
		1 << 16,
		-(1 << 16),
		0x12345678,
		-0x12345678,
		math.MaxInt32,
		math.MinInt32,
	}

	mod := gpu.MustCompileWGSL(src)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage,
			Data:  packInt32s(inputs...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer input: %v", err)
		}
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Size:  uint64(len(inputs) * 6 * 4),
		})
		if err != nil {
			t.Fatalf("CreateBuffer output: %v", err)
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
		if err := pass.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		got := ct.readInt32s(t, outBuf, len(inputs)*6)
		names := []string{"reverseBits", "countOneBits", "countLeadingZeros", "countTrailingZeros", "firstLeadingBit", "firstTrailingBit"}
		for i, v := range inputs {
			u := uint32(v)
			wants := [6]int32{
				int32(bits.Reverse32(u)),
				int32(bits.OnesCount32(u)),
				int32(bits.LeadingZeros32(u)),
				int32(bits.TrailingZeros32(u)),
				refFirstLeadingBitI32(v),
				int32(refFirstTrailingBitU32(u)),
			}
			for k, want := range wants {
				if g := got[i*6+k]; g != want {
					t.Errorf("%s(%d) = %d, want %d", names[k], v, g, want)
				}
			}
		}
	})
}

// TestComputeBitCountingBuiltinsVectors verifies vector forms (vec4<u32> and
// vec4<i32>) of all six bit-counting builtins across software and hardware
// compute pipelines (#4588).
func TestComputeBitCountingBuiltinsVectors(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read> inU: array<vec4<u32>>;
@group(0) @binding(1) var<storage, read_write> outU: array<vec4<u32>>;
@group(0) @binding(2) var<storage, read> inI: array<vec4<i32>>;
@group(0) @binding(3) var<storage, read_write> outI: array<vec4<i32>>;

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let vu = inU[0];
	outU[0] = reverseBits(vu);
	outU[1] = countOneBits(vu);
	outU[2] = countLeadingZeros(vu);
	outU[3] = countTrailingZeros(vu);
	outU[4] = firstLeadingBit(vu);
	outU[5] = firstTrailingBit(vu);

	let vi = inI[0];
	outI[0] = reverseBits(vi);
	outI[1] = countOneBits(vi);
	outI[2] = countLeadingZeros(vi);
	outI[3] = countTrailingZeros(vi);
	outI[4] = firstLeadingBit(vi);
	outI[5] = firstTrailingBit(vi);
}
`
	vecU := [4]uint32{0, 1, 0x12345678, 0x80000000}
	vecI := [4]int32{0, -1, -2, math.MinInt32}

	mod := gpu.MustCompileWGSL(src)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		inUBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packUint32s(vecU[:]...)})
		if err != nil {
			t.Fatalf("CreateBuffer inU: %v", err)
		}
		outUBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: 6 * 16})
		if err != nil {
			t.Fatalf("CreateBuffer outU: %v", err)
		}
		inIBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packInt32s(vecI[:]...)})
		if err != nil {
			t.Fatalf("CreateBuffer inI: %v", err)
		}
		outIBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: 6 * 16})
		if err != nil {
			t.Fatalf("CreateBuffer outI: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
			{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
			{Binding: 3, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: inUBuf},
			{Binding: 1, Buffer: outUBuf},
			{Binding: 2, Buffer: inIBuf},
			{Binding: 3, Buffer: outIBuf},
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
		if err := pass.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		gotU := ct.readUint32s(t, outUBuf, 24)
		gotI := ct.readInt32s(t, outIBuf, 24)
		for lane := range 4 {
			u := vecU[lane]
			wantU := [6]uint32{
				bits.Reverse32(u),
				uint32(bits.OnesCount32(u)),
				uint32(bits.LeadingZeros32(u)),
				uint32(bits.TrailingZeros32(u)),
				refFirstLeadingBitU32(u),
				refFirstTrailingBitU32(u),
			}
			for op, w := range wantU {
				if g := gotU[op*4+lane]; g != w {
					t.Errorf("vec4<u32> op %d lane %d (0x%08X) = 0x%08X, want 0x%08X", op, lane, u, g, w)
				}
			}

			iv := vecI[lane]
			iu := uint32(iv)
			wantI := [6]int32{
				int32(bits.Reverse32(iu)),
				int32(bits.OnesCount32(iu)),
				int32(bits.LeadingZeros32(iu)),
				int32(bits.TrailingZeros32(iu)),
				refFirstLeadingBitI32(iv),
				int32(refFirstTrailingBitU32(iu)),
			}
			for op, w := range wantI {
				if g := gotI[op*4+lane]; g != w {
					t.Errorf("vec4<i32> op %d lane %d (%d) = %d, want %d", op, lane, iv, g, w)
				}
			}
		}
	})
}

// TestComputeBitCountingMultiEntry verifies selecting alternate compute entry
// points that reach different built-in helpers (#4588).
func TestComputeBitCountingMultiEntry(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;

@compute @workgroup_size(1)
fn identity(@builtin(global_invocation_id) id: vec3<u32>) {
	data[id.x] = data[id.x];
}

@compute @workgroup_size(1)
fn scramble(@builtin(global_invocation_id) id: vec3<u32>) {
	let v = reverseBits(data[id.x]);
	data[id.x] = v ^ firstLeadingBit(v);
}
`
	mod := gpu.MustCompileWGSL(src)
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		const initial uint32 = 0x12345678
		buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Data:  packUint32s(initial),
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
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: buf},
		})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: mod, EntryPoint: "scramble"},
			Layouts: []*gpu.BindGroupLayout{layout},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		enc := dev.BeginEncoder()
		pass := enc.BeginComputePass()
		pass.SetPipeline(pipe)
		pass.SetBindGroup(0, group)
		if err := pass.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		rev := bits.Reverse32(initial)
		want := rev ^ refFirstLeadingBitU32(rev)
		if got := ct.readUint32s(t, buf, 1)[0]; got != want {
			t.Fatalf("scramble(0x%08X) = 0x%08X, want 0x%08X", initial, got, want)
		}
	})
}

// TestRenderBitCountingBuiltins verifies bit-counting builtins across vertex
// and fragment render pipelines (both single-module and separate vertex/fragment
// modules) on software and hardware renderers (#4588).
func TestRenderBitCountingBuiltins(t *testing.T) {
	const vertSrc = `
@group(0) @binding(0) var<uniform> params: vec4<u32>;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) @interpolate(flat) vbits: vec4<u32>,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> VSOut {
	var pos = vec2<f32>(-1.0, -1.0);
	if (vid == 1u) { pos = vec2<f32>(3.0, -1.0); }
	if (vid == 2u) { pos = vec2<f32>(-1.0, 3.0); }
	var out: VSOut;
	out.pos = vec4<f32>(pos, 0.5, 1.0);
	// params.x = 0x12345678u -> reverseBits = 0x1E6A2C48u, low byte = 0x48 = 72
	// params.y = 0x00FF00F0u -> countOneBits = 12, countLeadingZeros = 8
	out.vbits = vec4<u32>(
		reverseBits(params.x) & 0xFFu,
		countOneBits(params.y),
		countLeadingZeros(params.y),
		params.z,
	);
	return out;
}
`
	const fragSrc = `
@group(0) @binding(0) var<uniform> params: vec4<u32>;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) @interpolate(flat) vbits: vec4<u32>,
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	// params.z = 0x00001000u -> countTrailingZeros = 12, firstTrailingBit = 12, firstLeadingBit = 12
	let r = in.vbits.x;                                       // 72
	let g = in.vbits.y + in.vbits.z;                          // 12 + 8 = 20
	let b = countTrailingZeros(in.vbits.w) + firstLeadingBit(in.vbits.w); // 12 + 12 = 24
	let a = firstTrailingBit(params.w) + u32(firstLeadingBit(-2i) + 200i); // 4 + (0 + 200) = 204
	return vec4<f32>(f32(r) / 255.0, f32(g) / 255.0, f32(b) / 255.0, f32(a) / 255.0);
}
`
	const combinedSrc = vertSrc + `
@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	let r = in.vbits.x;
	let g = in.vbits.y + in.vbits.z;
	let b = countTrailingZeros(in.vbits.w) + firstLeadingBit(in.vbits.w);
	let a = firstTrailingBit(params.w) + u32(firstLeadingBit(-2i) + 200i);
	return vec4<f32>(f32(r) / 255.0, f32(g) / 255.0, f32(b) / 255.0, f32(a) / 255.0);
}
`
	combinedMod := gpu.MustCompileWGSL(combinedSrc)
	vertMod := gpu.MustCompileWGSL(vertSrc)
	fragMod := gpu.MustCompileWGSL(fragSrc)

	modes := []struct {
		name      string
		vert, frg *gpu.ShaderModule
	}{
		{"single_module", combinedMod, combinedMod},
		{"separate_modules", vertMod, fragMod},
	}

	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
				dev := ct.dev
				tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
					Width:  4,
					Height: 4,
					Format: gpu.FormatRGBA8Unorm,
					Usage:  gpu.TextureRenderAttachment | gpu.TextureCopySrc,
				})
				if err != nil {
					t.Fatalf("CreateTexture: %v", err)
				}
				uni, err := dev.CreateBuffer(nil, gpu.BufferDesc{
					Usage: gpu.UsageUniform,
					Data:  packUint32s(0x12345678, 0x00FF00F0, 0x00001000, 0x00000010),
				})
				if err != nil {
					t.Fatalf("CreateBuffer uniform: %v", err)
				}
				layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
					{Binding: 0, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingUniform},
				})
				if err != nil {
					t.Fatalf("CreateBindGroupLayout: %v", err)
				}
				group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
					{Binding: 0, Buffer: uni},
				})
				if err != nil {
					t.Fatalf("CreateBindGroup: %v", err)
				}
				pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
					Vertex:   gpu.ShaderStage{Module: mode.vert, EntryPoint: "vs_main"},
					Fragment: gpu.ShaderStage{Module: mode.frg, EntryPoint: "fs_main"},
					Layouts:  []*gpu.BindGroupLayout{layout},
					Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
				})
				if err != nil {
					t.Fatalf("CreatePipeline: %v", err)
				}
				enc := dev.BeginEncoder()
				pass := enc.BeginRenderPass(gpu.RenderPassDesc{
					ColorAttachments: []gpu.ColorAttachment{{Texture: tex}},
				})
				pass.ClearColor(core.RGB(0x000000))
				pass.SetPipeline(pipe)
				pass.SetBindGroup(0, group)
				pass.Draw(3, 0)
				pass.End()
				ct.submit(t, enc)

				px := ct.readTexture(t, tex, gpu.TextureRegion{Width: 4, Height: 4})
				got := px[(2*4+2)*4 : (2*4+2)*4+4]
				want := []byte{72, 20, 24, 204}
				for i := range 4 {
					if got[i] != want[i] {
						t.Fatalf("pixel = %v, want %v", got, want)
					}
				}
			})
		})
	}
}
