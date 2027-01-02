//go:build js && wasm

package web

import (
	"encoding/binary"
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

const webgpuComputeParticlesWGSL = `
struct Params {
	dt: f32,
	gain: f32,
	_pad0: f32,
	_pad1: f32,
}

struct Particle {
	pos: vec4<f32>,
	color: vec4<f32>,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var<storage, read> velocities: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read_write> particles: array<Particle>;

@compute @workgroup_size(4)
fn step_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let idx = gid.x;
	if (idx >= arrayLength(&particles)) {
		return;
	}
	var p = particles[idx];
	p.pos = p.pos + velocities[idx] * params.dt;
	p.color = vec4<f32>(0.0, params.gain, 0.0, 1.0);
	particles[idx] = p;
}
`

const webgpuComputeRenderParticlesWGSL = `
struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec4<f32>, @location(1) color: vec4<f32>) -> VSOut {
	var out: VSOut;
	out.pos = pos;
	out.color = color;
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

const webgpuComputeStorageTex2DWGSL = `
@group(0) @binding(0) var outTex: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(2, 2)
fn fill_tex(@builtin(global_invocation_id) gid: vec3<u32>) {
	let size = textureDimensions(outTex);
	if (gid.x < size.x && gid.y < size.y) {
		let r = f32(gid.x) / f32(max(size.x - 1u, 1u));
		let g = f32(gid.y) / f32(max(size.y - 1u, 1u));
		textureStore(outTex, vec2<i32>(gid.xy), vec4<f32>(r, g, 1.0, 1.0));
	}
}
`

const webgpuComputeMipDownsampleWGSL = `
@group(0) @binding(0) var src: texture_2d<f32>;
@group(0) @binding(1) var dst: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(2) var<uniform> level: vec4<u32>;

@compute @workgroup_size(4, 4)
fn down(@builtin(global_invocation_id) gid: vec3<u32>) {
	let size = textureDimensions(dst);
	if (gid.x < size.x && gid.y < size.y) {
		let c = textureLoad(src, vec2<i32>(gid.xy) * 2, i32(level.x) - 1);
		textureStore(dst, vec2<i32>(gid.xy), vec4<f32>(c.r + 1.0 / 255.0, c.g, c.b, 1.0));
	}
}
`

const webgpuComputeStorageTex3DWGSL = `
@group(0) @binding(0) var vol: texture_storage_3d<rgba8unorm, write>;

@compute @workgroup_size(2, 2, 2)
fn fill_vol(@builtin(global_invocation_id) gid: vec3<u32>) {
	let size = textureDimensions(vol);
	if (gid.x < size.x && gid.y < size.y && gid.z < size.z) {
		textureStore(vol, vec3<i32>(gid), vec4<f32>(f32(gid.x * 64u), f32(gid.y * 64u), f32(gid.z * 64u), 255.0) / 255.0);
	}
}
`

const webgpuComputeReduceWGSL = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> total: array<atomic<u32>>;

var<workgroup> partial: array<u32, 64>;

@compute @workgroup_size(64)
fn reduce(@builtin(global_invocation_id) gid: vec3<u32>, @builtin(local_invocation_index) lidx: u32) {
	var v = 0u;
	if (gid.x < arrayLength(&input)) {
		v = input[gid.x];
	}
	partial[lidx] = v;
	workgroupBarrier();
	for (var s = 32u; s > 0u; s = s >> 1u) {
		if (lidx < s) {
			partial[lidx] = partial[lidx] + partial[lidx + s];
		}
		workgroupBarrier();
	}
	if (lidx == 0u) {
		atomicAdd(&total[0], partial[0]);
	}
}
`

const webgpuComputeBumpWGSL = `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;

@compute @workgroup_size(4)
fn bump(@builtin(global_invocation_id) gid: vec3<u32>) {
	data[gid.x] = data[gid.x] + 0x01010101u;
}
`

func packU32(vals ...uint32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], v)
	}
	return out
}

func unpackF32(raw []byte) []float32 {
	out := make([]float32, len(raw)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return out
}

func readBufferSync(t *testing.T, r *gpu.HardwareRenderer, buf *gpu.Buffer, offset, size uint64) []byte {
	t.Helper()
	var (
		data []byte
		err  error
		done bool
	)
	r.Device().ReadBuffer(buf, offset, size, func(b []byte, e error) {
		data, err, done = b, e, true
	})
	r.WaitIdle()
	if !done {
		t.Fatal("ReadBuffer did not invoke callback")
	}
	if err != nil {
		t.Fatalf("ReadBuffer(%d, %d): %v", offset, size, err)
	}
	if err := r.LastError(); err != nil {
		t.Fatalf("device error: %v", err)
	}
	return data
}

func readTextureSync(t *testing.T, r *gpu.HardwareRenderer, tex *gpu.Texture, region gpu.TextureRegion) []byte {
	t.Helper()
	var (
		px   []byte
		err  error
		done bool
	)
	r.Device().ReadTexture(tex, region, func(b []byte, e error) {
		px, err, done = b, e, true
	})
	r.WaitIdle()
	if !done {
		t.Fatal("ReadTexture did not invoke callback")
	}
	if err != nil {
		t.Fatalf("ReadTexture: %v", err)
	}
	if err := r.LastError(); err != nil {
		t.Fatalf("device error: %v", err)
	}
	return px
}

// TestWebGPUComputeCapabilities verifies that WebGPU reports full compute capabilities and limits while WebGL 2 keeps Features.Compute false.
func TestWebGPUComputeCapabilities(t *testing.T) {
	onEachGPUBackend(t, func(t *testing.T, backend webgl.BackendKind) {
		r := newTestRenderer(t, backend)
		caps := r.Device().Capabilities()
		wantCompute := backend == webgl.BackendWebGPU
		if caps.Features.Compute != wantCompute || r.Device().SupportsCompute() != wantCompute {
			t.Fatalf("%s Features.Compute=%v SupportsCompute=%v, want %v",
				backend, caps.Features.Compute, r.Device().SupportsCompute(), wantCompute)
		}
		if caps.Features.StorageBuffers != wantCompute {
			t.Errorf("%s Features.StorageBuffers=%v, want %v", backend, caps.Features.StorageBuffers, wantCompute)
		}
		if caps.Features.StorageTextures != wantCompute {
			t.Errorf("%s Features.StorageTextures=%v, want %v", backend, caps.Features.StorageTextures, wantCompute)
		}
		if caps.Features.StorageSubresources != wantCompute {
			t.Errorf("%s Features.StorageSubresources=%v, want %v", backend, caps.Features.StorageSubresources, wantCompute)
		}
		if wantCompute {
			lim := caps.Limits
			if lim.MaxStorageBufferBindingSize == 0 || lim.MaxComputeWorkgroupSizeX == 0 || lim.MaxComputeWorkgroupSizeY == 0 || lim.MaxComputeWorkgroupSizeZ == 0 || lim.MaxComputeInvocationsPerGroup == 0 || lim.MaxComputeWorkgroupsPerDim == 0 {
				t.Errorf("WebGPU compute limits not populated: %+v", lim)
			}
		}
	})
}

// TestWebGPUComputeDispatchAndRender exercises DispatchIndirect writing a storage+vertex buffer, ReadBuffer readback, compute-to-render vertex consumption, and 2D storage texture writes in one WebGPU frame.
func TestWebGPUComputeDispatchAndRender(t *testing.T) {
	requireDocument(t)
	r := newTestRenderer(t, webgl.BackendWebGPU)
	dev := r.Device()

	initVerts := packF32(
		-2.0, -1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		0.0, -1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		0.0, 1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		-2.0, -1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		0.0, 1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		-2.0, 1.0, 0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
	)
	velocities := packF32(
		1.0, 0.0, 0.0, 0.0,
		1.0, 0.0, 0.0, 0.0,
		1.0, 0.0, 0.0, 0.0,
		1.0, 0.0, 0.0, 0.0,
		1.0, 0.0, 0.0, 0.0,
		1.0, 0.0, 0.0, 0.0,
	)

	paramsBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageUniform,
		Data:  packF32(1.0, 1.0, 0.0, 0.0),
	})
	if err != nil {
		t.Fatalf("CreateBuffer params: %v", err)
	}
	velBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage,
		Data:  velocities,
	})
	if err != nil {
		t.Fatalf("CreateBuffer vel: %v", err)
	}
	vertBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageVertex | gpu.UsageCopySrc | gpu.UsageCopyDst,
		Data:  initVerts,
	})
	if err != nil {
		t.Fatalf("CreateBuffer verts: %v", err)
	}
	indirectBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageIndirect,
		Data:  packU32(2, 1, 1),
	})
	if err != nil {
		t.Fatalf("CreateBuffer indirect: %v", err)
	}

	cBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout compute: %v", err)
	}
	cBG, err := dev.CreateBindGroup(nil, cBGL, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: paramsBuf},
		{Binding: 1, Buffer: velBuf},
		{Binding: 2, Buffer: vertBuf},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup compute: %v", err)
	}
	cPipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:   "step_particles",
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeParticlesWGSL), EntryPoint: "step_main"},
		Layouts: []*gpu.BindGroupLayout{cBGL},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	renderMod := gpu.MustCompileWGSL(webgpuComputeRenderParticlesWGSL)
	colorTex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Width:  8,
		Height: 8,
		Format: gpu.FormatRGBA8Unorm,
		Usage:  gpu.TextureRenderAttachment | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture color: %v", err)
	}
	rPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Label:    "draw_particles",
		Vertex:   gpu.ShaderStage{Module: renderMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: renderMod, EntryPoint: "fs_main"},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride: 8 * 4,
			Attributes: []gpu.VertexAttribute{
				{Location: 0, Offset: 0, Format: gpu.VertexFloat32x4},
				{Location: 1, Offset: 4 * 4, Format: gpu.VertexFloat32x4},
			},
		}},
		Targets: []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline render: %v", err)
	}

	storageTex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Width:  4,
		Height: 4,
		Format: gpu.FormatRGBA8Unorm,
		Usage:  gpu.TextureStorageBinding | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture storage: %v", err)
	}
	tBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout storage tex: %v", err)
	}
	tBG, err := dev.CreateBindGroup(nil, tBGL, []gpu.BindGroupEntry{
		{Binding: 0, Texture: storageTex},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup storage tex: %v", err)
	}
	tPipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:   "fill_tex",
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeStorageTex2DWGSL), EntryPoint: "fill_tex"},
		Layouts: []*gpu.BindGroupLayout{tBGL},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline tex: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(cPipe)
	cp.SetBindGroup(0, cBG)
	if err := cp.DispatchIndirect(indirectBuf, 0); err != nil {
		t.Fatalf("DispatchIndirect: %v", err)
	}
	cp.SetPipeline(tPipe)
	cp.SetBindGroup(0, tBG)
	if err := cp.Dispatch(2, 2, 1); err != nil {
		t.Fatalf("Dispatch storage tex: %v", err)
	}
	cp.End()

	rp := enc.BeginRenderPass(gpu.RenderPassDesc{
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:    colorTex,
			LoadOp:     gpu.LoadClear,
			StoreOp:    gpu.StoreStore,
			ClearColor: core.RGB(0x000000),
		}},
	})
	rp.SetPipeline(rPipe)
	rp.SetVertexBuffer(0, vertBuf, 0)
	rp.Draw(6, 0)
	rp.End()

	dev.Submit(enc.Finish())

	gotFloats := unpackF32(readBufferSync(t, r, vertBuf, 0, 0))
	wantFloats := []float32{
		-1.0, -1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
		1.0, -1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
		1.0, 1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
		-1.0, -1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
		1.0, 1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
		-1.0, 1.0, 0.5, 1.0, 0.0, 1.0, 0.0, 1.0,
	}
	if len(gotFloats) != len(wantFloats) {
		t.Fatalf("ReadBuffer float count = %d, want %d", len(gotFloats), len(wantFloats))
	}
	for i := range wantFloats {
		if math.Abs(float64(gotFloats[i]-wantFloats[i])) > 1e-6 {
			t.Errorf("ReadBuffer float[%d] = %v, want %v", i, gotFloats[i], wantFloats[i])
		}
	}

	colorPx := readTextureSync(t, r, colorTex, gpu.TextureRegion{Width: 8, Height: 8})
	center := (4*8 + 4) * 4
	if got := [4]byte(colorPx[center : center+4]); got != [4]byte{0, 255, 0, 255} {
		t.Errorf("render pass center pixel = %v, want [0 255 0 255]", got)
	}
	right := (4*8 + 7) * 4
	if got := [4]byte(colorPx[right : right+4]); got != [4]byte{0, 255, 0, 255} {
		t.Errorf("render pass right pixel = %v, want [0 255 0 255]", got)
	}

	texPx := readTextureSync(t, r, storageTex, gpu.TextureRegion{Width: 4, Height: 4})
	if got := [4]byte(texPx[0:4]); got != [4]byte{0, 0, 255, 255} {
		t.Errorf("storageTex(0,0) = %v, want [0 0 255 255]", got)
	}
	p33 := (3*4 + 3) * 4
	if got := [4]byte(texPx[p33 : p33+4]); got != [4]byte{255, 255, 255, 255} {
		t.Errorf("storageTex(3,3) = %v, want [255 255 255 255]", got)
	}
}

// TestWebGPUComputeReadBufferRanges verifies unaligned buffer readback ranges and ordered compute + WriteBuffer updates on WebGPU.
func TestWebGPUComputeReadBufferRanges(t *testing.T) {
	requireDocument(t)
	r := newTestRenderer(t, webgl.BackendWebGPU)
	dev := r.Device()

	initial := make([]byte, 16)
	for i := range initial {
		initial[i] = byte(i)
	}
	buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
		Size:  18,
		Data:  initial,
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
		{Binding: 0, Buffer: buf, Size: 16},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeBumpWGSL), EntryPoint: "bump"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	bump := func() {
		enc := dev.BeginEncoder()
		cp := enc.BeginComputePass()
		cp.SetPipeline(pipe)
		cp.SetBindGroup(0, group)
		if err := cp.Dispatch(1, 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		cp.End()
		dev.Submit(enc.Finish())
	}
	bump()
	bump()
	dev.WriteBuffer(buf, 16, []byte{0xAA, 0xBB})

	want := slices.Clone(initial)
	for i := range want {
		want[i] += 2
	}
	want = append(want, 0xAA, 0xBB)

	for _, rng := range []struct{ offset, size uint64 }{{0, 0}, {1, 6}, {3, 1}, {5, 13}, {17, 1}, {2, 0}} {
		n := rng.size
		if n == 0 {
			n = uint64(len(want)) - rng.offset
		}
		if got := readBufferSync(t, r, buf, rng.offset, rng.size); !slices.Equal(got, want[rng.offset:rng.offset+n]) {
			t.Errorf("ReadBuffer(%d, %d) = %v, want %v", rng.offset, rng.size, got, want[rng.offset:rng.offset+n])
		}
	}
}

// TestWebGPUComputeWorkgroupAtomicsAndBarriers exercises workgroup shared memory, atomicAdd, and gputest.CheckBarrierHelpers on WebGPU.
func TestWebGPUComputeWorkgroupAtomicsAndBarriers(t *testing.T) {
	requireDocument(t)
	r := newTestRenderer(t, webgl.BackendWebGPU)
	dev := r.Device()

	const n = 200
	values := make([]uint32, n)
	var want uint32
	for i := range values {
		values[i] = uint32(i*37+11) % 500
		want += values[i]
	}
	inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packU32(values...)})
	if err != nil {
		t.Fatalf("CreateBuffer input: %v", err)
	}
	totalBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst, Size: 4})
	if err != nil {
		t.Fatalf("CreateBuffer total: %v", err)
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
		{Binding: 1, Buffer: totalBuf},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeReduceWGSL), EntryPoint: "reduce"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(pipe)
	cp.SetBindGroup(0, group)
	if err := cp.Dispatch((n+63)/64, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()
	dev.Submit(enc.Finish())

	raw := readBufferSync(t, r, totalBuf, 0, 4)
	if got := binary.LittleEndian.Uint32(raw); got != want {
		t.Fatalf("atomic reduction sum = %d, want %d", got, want)
	}

	gputest.CheckBarrierHelpers(t, r)
}

// TestWebGPUComputeStorageTextureSubresourcesAnd3D verifies mip-chain downsampling (reading previous mip via sampled view while writing next mip via storage view) and 3D storage textures on WebGPU.
func TestWebGPUComputeStorageTextureSubresourcesAnd3D(t *testing.T) {
	requireDocument(t)
	r := newTestRenderer(t, webgl.BackendWebGPU)
	dev := r.Device()

	// 1. Mip-chain downsample: same texture bound as sampled (previous mip) and storage (current mip).
	const size = 8
	levels := gpu.MaxMipLevels(size, size)
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Width:     size,
		Height:    size,
		MipLevels: levels,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureStorageBinding | gpu.TextureSampled | gpu.TextureCopyDst | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture mip chain: %v", err)
	}
	base := make([]byte, size*size*4)
	for y := range size {
		for x := range size {
			copy(base[(y*size+x)*4:], []byte{10, byte(x*16 + y), 7, 255})
		}
	}
	dev.WriteTexture(tex, gpu.TextureCopy{Texture: tex}, base, gpu.DataLayout{BytesPerRow: size * 4, RowsPerImage: size})

	mipLayout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTexture},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout mip: %v", err)
	}
	mipPipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeMipDownsampleWGSL), EntryPoint: "down"},
		Layouts: []*gpu.BindGroupLayout{mipLayout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline mip: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(mipPipe)
	for level := uint32(1); level < levels; level++ {
		buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageUniform, Data: packU32(level, 0, 0, 0)})
		if err != nil {
			t.Fatalf("CreateBuffer level %d: %v", level, err)
		}
		bg, err := dev.CreateBindGroup(nil, mipLayout, []gpu.BindGroupEntry{
			{Binding: 0, Texture: tex},
			{Binding: 1, Texture: tex, MipLevel: level},
			{Binding: 2, Buffer: buf},
		})
		if err != nil {
			t.Fatalf("CreateBindGroup level %d: %v", level, err)
		}
		cp.SetBindGroup(0, bg)
		if err := cp.Dispatch(size/4, size/4, 1); err != nil {
			t.Fatalf("Dispatch level %d: %v", level, err)
		}
	}
	cp.End()
	dev.Submit(enc.Finish())

	for level := range levels {
		n := uint32(size) >> level
		px := readTextureSync(t, r, tex, gpu.TextureRegion{MipLevel: level, Width: n, Height: n})
		for i := range n * n {
			x, y := i%n, i/n
			if got, want := [4]byte(px[i*4:i*4+4]), [4]byte{byte(10 + level), byte((x<<level)*16 + (y << level)), 7, 255}; got != want {
				t.Fatalf("mip level %d texel (%d,%d) = %v, want %v", level, x, y, got, want)
			}
		}
	}

	// 2. 3D storage texture write + slice readback.
	vol, err := dev.CreateTexture(nil, gpu.TextureDesc{
		Dimension: gpu.Dim3D,
		Width:     4,
		Height:    4,
		Depth:     4,
		Format:    gpu.FormatRGBA8Unorm,
		Usage:     gpu.TextureStorageBinding | gpu.TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture 3D: %v", err)
	}
	volLayout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout 3D: %v", err)
	}
	volBG, err := dev.CreateBindGroup(nil, volLayout, []gpu.BindGroupEntry{
		{Binding: 0, Texture: vol},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup 3D: %v", err)
	}
	volPipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(webgpuComputeStorageTex3DWGSL), EntryPoint: "fill_vol"},
		Layouts: []*gpu.BindGroupLayout{volLayout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline 3D: %v", err)
	}
	enc3D := dev.BeginEncoder()
	cp3D := enc3D.BeginComputePass()
	cp3D.SetPipeline(volPipe)
	cp3D.SetBindGroup(0, volBG)
	if err := cp3D.Dispatch(2, 2, 2); err != nil {
		t.Fatalf("Dispatch 3D: %v", err)
	}
	cp3D.End()
	dev.Submit(enc3D.Finish())

	for z := range uint32(4) {
		px := readTextureSync(t, r, vol, gpu.TextureRegion{Z: z, Width: 4, Height: 4})
		for y := range uint32(4) {
			for x := range uint32(4) {
				i := (y*4 + x) * 4
				if got, want := [4]byte(px[i:i+4]), [4]byte{byte(x * 64), byte(y * 64), byte(z * 64), 255}; got != want {
					t.Fatalf("3D voxel (%d,%d,%d) = %v, want %v", x, y, z, got, want)
				}
			}
		}
	}
}

// TestWebGPUComputeTeardown verifies compute pipelines, compute pass timestamps (when supported), and pending readbacks release cleanly without leaking js.Funcs or listeners.
func TestWebGPUComputeTeardown(t *testing.T) {
	requireDocument(t)
	g := newTestGPU(t, webgl.BackendWebGPU)
	prog, err := wgsl.CompilePipeline(webgpuComputeBumpWGSL)
	if err != nil {
		t.Fatal(err)
	}
	timingLabel := ""
	if g.ready.Features.TimestampQueries {
		timingLabel = "bump-compute"
	}
	g.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{
				Size:  16,
				Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc | driver.GPUBufferCopyDst,
				Data:  packU32(1, 2, 3, 4),
			}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 2, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
				},
			}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 3, BindGroup: &driver.GPUBindGroupDesc{
				Layout:  2,
				Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: 1, Size: 16}},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: 4, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "bump"},
				Layouts: []driver.GPUID{2},
			}},
			{Kind: driver.GPUOpReadBuffer, ID: 1, ReadbackID: 77, ReadbackSize: 16},
		},
		Passes: []driver.GPUPass{{
			IsCompute:   true,
			TimingLabel: timingLabel,
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetComputePipeline, ID: 4},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 3},
				{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
			},
		}},
	})
	ev := g.next(t, driver.GPUEventReadback)
	if ev.Message != "" || len(ev.Pixels) != 16 {
		t.Fatalf("readback = %d bytes (%s), want 16", len(ev.Pixels), ev.Message)
	}
	want := packU32(1+0x01010101, 2+0x01010101, 3+0x01010101, 4+0x01010101)
	if !slices.Equal(ev.Pixels, want) {
		t.Fatalf("compute buffer = %v, want %v", ev.Pixels, want)
	}

	v := g.v.gpu
	v.release()
	waitFor(t, "the view's js.Funcs to go", func() bool { return len(v.pendingFuncs) == 0 })
	if len(v.listeners) != 0 || v.backend != nil {
		t.Fatalf("leaked after release: %d listeners, backend %v", len(v.listeners), v.backend)
	}
}
