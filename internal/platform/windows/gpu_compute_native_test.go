//go:build windows

package windows

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// d3dTestRunner wraps a standalone Direct3D 11 device (hardware, falling back
// to WARP) and a d3dGPUController so native compute tests run on every Windows
// machine, including headless VMs with WARP.
type d3dTestRunner struct {
	t      *testing.T
	g      *gfx
	ctrl   *d3dGPUController
	ready  *driver.GPUEvent
	errors []*driver.GPUEvent
	rb     map[uint64]*driver.GPUEvent
	nextID driver.GPUID
	rbSeq  uint64
}

func newD3DTestRunner(t *testing.T, w, h uint32) *d3dTestRunner {
	t.Helper()
	return newD3DTestRunnerAt(t, w, h, d3dFeatureLevels[:])
}

// newD3DTestRunnerAt is newD3DTestRunner on a device of the highest of levels.
func newD3DTestRunnerAt(t *testing.T, w, h uint32, levels []uint32) *d3dTestRunner {
	t.Helper()
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	d3d, err := createD3DAt(d3dDriverHardware, levels)
	if err != nil {
		d3d, err = createD3DAt(d3dDriverWARP, levels)
		if err != nil {
			t.Skipf("no Direct3D 11 device: %v", err)
		}
	}
	r := &d3dTestRunner{
		t:  t,
		g:  &gfx{d3d: d3d},
		rb: map[uint64]*driver.GPUEvent{},
	}
	r.ctrl = newD3DGPUController(&d3d11NativeOps{own: r.g}, func(ev *driver.GPUEvent) {
		switch ev.Kind {
		case driver.GPUEventDeviceReady:
			r.ready = ev
		case driver.GPUEventError:
			r.errors = append(r.errors, ev)
		case driver.GPUEventReadback:
			r.rb[ev.ReadbackID] = ev
		}
	})
	t.Cleanup(func() {
		r.ctrl.Release()
		r.g.release()
	})
	if !r.ctrl.MountOrResize(w, h) || r.ready == nil {
		t.Fatalf("MountOrResize failed; errors=%+v", r.errors)
	}
	if !r.ready.Features.Compute || !r.ready.Features.StorageBuffers || !r.ready.Features.StorageTextures {
		t.Fatalf("expected Compute/StorageBuffers/StorageTextures true on D3D11 FL11+, got %+v", r.ready.Features)
	}
	return r
}

func (r *d3dTestRunner) id() driver.GPUID {
	r.nextID++
	return r.nextID
}

func (r *d3dTestRunner) submit(frame driver.GPUFrame) {
	r.t.Helper()
	frame.Generation = r.ready.Generation
	r.ctrl.Submit(frame)
	if len(r.errors) > 0 {
		r.t.Fatalf("D3D11 GPU error: %+v", r.errors)
	}
}

func (r *d3dTestRunner) readBuffer(id driver.GPUID, offset, size uint64) []byte {
	r.t.Helper()
	r.rbSeq++
	rid := r.rbSeq
	r.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{{
			Kind:         driver.GPUOpReadBuffer,
			ID:           id,
			Offset:       offset,
			ReadbackID:   rid,
			ReadbackSize: size,
		}},
	})
	ev := r.rb[rid]
	if ev == nil {
		r.t.Fatalf("ReadBuffer %d: no readback event", rid)
	}
	if ev.Message != "" {
		r.t.Fatalf("ReadBuffer %d error: %s", rid, ev.Message)
	}
	return ev.Pixels
}

func (r *d3dTestRunner) readUint32s(id driver.GPUID, n int) []uint32 {
	r.t.Helper()
	raw := r.readBuffer(id, 0, uint64(n*4))
	if len(raw) != n*4 {
		r.t.Fatalf("ReadBuffer returned %d bytes, want %d", len(raw), n*4)
	}
	out := make([]uint32, n)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	return out
}

func (r *d3dTestRunner) readTexture(id driver.GPUID, surface bool, w, h uint32) []byte {
	r.t.Helper()
	return r.readTextureRegion(id, surface, driver.GPUTextureRegion{Width: w, Height: h})
}

func (r *d3dTestRunner) readTextureRegion(id driver.GPUID, surface bool, region driver.GPUTextureRegion) []byte {
	r.t.Helper()
	r.rbSeq++
	rid := r.rbSeq
	r.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{{
			Kind:            driver.GPUOpReadTexture,
			ID:              id,
			ReadbackID:      rid,
			ReadbackSurface: surface,
			ReadbackRegion:  region,
		}},
	})
	ev := r.rb[rid]
	if ev == nil || ev.Message != "" {
		r.t.Fatalf("ReadTexture %d failed: %+v", rid, ev)
	}
	return ev.Pixels
}

func packU32(vals ...uint32) []byte {
	b := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[i*4:], v)
	}
	return b
}

func TestD3D11ComputeAllAtomicBuiltinsAndWorkgroupZeroing(t *testing.T) {
	t.Run("all_atomics_u32_and_i32", func(t *testing.T) {
		const src = `
struct Indirect {
	vertexCount: u32,
	instanceCount: atomic<u32>,
}
@group(0) @binding(0) var<storage, read_write> ua: array<atomic<u32>>;
@group(0) @binding(1) var<storage, read_write> ia: array<atomic<i32>>;
@group(0) @binding(2) var<storage, read_write> ind: Indirect;
@group(0) @binding(3) var<storage, read_write> ulog: array<u32>;
@group(0) @binding(4) var<storage, read_write> ilog: array<i32>;

@compute @workgroup_size(1)
fn run() {
	atomicStore(&ua[0], 10u);
	ulog[0] = atomicLoad(&ua[0]);
	ulog[1] = atomicAdd(&ua[0], 5u);
	ulog[2] = atomicSub(&ua[0], 20u);
	ulog[3] = atomicLoad(&ua[0]);

	atomicStore(&ua[1], 5u);
	ulog[4] = atomicMax(&ua[1], 0x80000001u);
	ulog[5] = atomicMin(&ua[1], 0x80000005u);
	ulog[6] = atomicLoad(&ua[1]);

	atomicStore(&ua[2], 0xF0u);
	ulog[7] = atomicAnd(&ua[2], 0x3Cu);
	ulog[8] = atomicOr(&ua[2], 0x05u);
	ulog[9] = atomicXor(&ua[2], 0xFFu);
	ulog[10] = atomicExchange(&ua[2], 77u);
	ulog[11] = atomicLoad(&ua[2]);

	let casFail = atomicCompareExchangeWeak(&ua[2], 12u, 99u);
	ulog[12] = casFail.old_value;
	if (casFail.exchanged) { ulog[13] = 1u; } else { ulog[13] = 0u; }
	let casOk = atomicCompareExchangeWeak(&ua[2], 77u, 99u);
	ulog[14] = casOk.old_value;
	if (casOk.exchanged) { ulog[15] = 1u; } else { ulog[15] = 0u; }
	ulog[16] = atomicLoad(&ua[2]);

	var idx = 3u;
	let p = &ua[idx];
	idx = 0u;
	atomicStore(p, 100u);
	_ = atomicAdd(p, 23u);
	atomicAdd(&ind.instanceCount, 4u);
	let _ = atomicAdd(&ind.instanceCount, 6u);
	ulog[17] = atomicLoad(&ua[3]);
	ulog[18] = atomicLoad(&ind.instanceCount);

	atomicStore(&ia[0], -10i);
	ilog[0] = atomicLoad(&ia[0]);
	ilog[1] = atomicAdd(&ia[0], 3i);
	ilog[2] = atomicSub(&ia[0], 5i);
	ilog[3] = atomicMax(&ia[0], -20i);
	ilog[4] = atomicMax(&ia[0], -2i);
	ilog[5] = atomicMin(&ia[0], 5i);
	ilog[6] = atomicMin(&ia[0], -30i);
	ilog[7] = atomicLoad(&ia[0]);

	atomicStore(&ia[1], 0x0Fi);
	ilog[8] = atomicAnd(&ia[1], 0x06i);
	ilog[9] = atomicOr(&ia[1], 0x10i);
	ilog[10] = atomicXor(&ia[1], 0x03i);
	ilog[11] = atomicExchange(&ia[1], -8i);
	let icasFail = atomicCompareExchangeWeak(&ia[1], 0i, 1i);
	ilog[12] = icasFail.old_value;
	if (icasFail.exchanged) { ilog[13] = 1i; } else { ilog[13] = 0i; }
	let icasOk = atomicCompareExchangeWeak(&ia[1], -8i, 42i);
	ilog[14] = icasOk.old_value;
	if (icasOk.exchanged) { ilog[15] = 1i; } else { ilog[15] = 0i; }
	ilog[16] = atomicLoad(&ia[1]);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		ua, ia, ind, ulog, ilog := r.id(), r.id(), r.id(), r.id(), r.id()
		bgl, bg, pipe := r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: ua, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 16}},
				{Kind: driver.GPUOpCreateBuffer, ID: ia, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 16}},
				{Kind: driver.GPUOpCreateBuffer, ID: ind, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 8}},
				{Kind: driver.GPUOpCreateBuffer, ID: ulog, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 19 * 4}},
				{Kind: driver.GPUOpCreateBuffer, ID: ilog, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 17 * 4}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 3, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 4, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
					Layout: bgl,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: ua},
						{Binding: 1, Buffer: ia},
						{Binding: 2, Buffer: ind},
						{Binding: 3, Buffer: ulog},
						{Binding: 4, Buffer: ilog},
					},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "run"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				},
			}},
		})
		gotU := r.readUint32s(ulog, 19)
		wantU := []uint32{
			10, 10, 15, 0xFFFFFFFB,
			5, 0x80000001, 0x80000001,
			0xF0, 0x30, 0x35, 0xCA, 77,
			77, 0, 77, 1, 99,
			123, 10,
		}
		if !slices.Equal(gotU, wantU) {
			t.Fatalf("ulog = %v, want %v", gotU, wantU)
		}
		gotIWords := r.readUint32s(ilog, 17)
		gotI := make([]int32, len(gotIWords))
		for i, w := range gotIWords {
			gotI[i] = int32(w)
		}
		wantI := []int32{
			-10, -10, -7, -12, -12, -2, -2, -30,
			15, 6, 22, 21, -8, 0, -8, 1, 42,
		}
		if !slices.Equal(gotI, wantI) {
			t.Fatalf("ilog = %v, want %v", gotI, wantI)
		}
	})

	t.Run("workgroup_zeroing_and_barriers", func(t *testing.T) {
		const src = `
struct BoolPair { a: bool, b: bool }
@group(0) @binding(0) var<storage, read_write> out: array<u32>;
@group(0) @binding(1) var<storage, read_write> wgSums: array<u32>;

var<workgroup> pad: bool;
var<workgroup> flags: array<bool, 8>;
var<workgroup> pair: BoolPair;
var<workgroup> wgCount: atomic<u32>;

@compute @workgroup_size(8)
fn check(@builtin(workgroup_id) wid: vec3<u32>, @builtin(local_invocation_index) lidx: u32) {
	var bad = 0u;
	if (pad || flags[lidx] || pair.a || pair.b) { bad = 1u; }
	workgroupBarrier();
	_ = atomicAdd(&wgCount, lidx + 1u);
	if ((lidx & 1u) == 0u) { flags[lidx] = true; }
	if (lidx == 0u) {
		pad = true;
		pair.b = true;
	}
	workgroupBarrier();
	var v = bad * 100u;
	if (flags[lidx]) { v = v + 1u; }
	if (pad) { v = v + 2u; }
	if (pair.a) { v = v + 4u; }
	if (pair.b) { v = v + 8u; }
	if (wid.x == 0u) { out[lidx] = v; }
	if (lidx == 0u) { wgSums[wid.x] = atomicLoad(&wgCount); }
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		outBuf, sumsBuf, bgl, bg, pipe := r.id(), r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: outBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 32}},
				{Kind: driver.GPUOpCreateBuffer, ID: sumsBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 12}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  bgl,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: outBuf}, {Binding: 1, Buffer: sumsBuf}},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "check"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
		})
		wantOut := []uint32{11, 10, 11, 10, 11, 10, 11, 10}
		wantSums := []uint32{36, 36, 36}
		for pass := range 2 {
			r.submit(driver.GPUFrame{
				Passes: []driver.GPUPass{{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
						{Kind: driver.GPUCmdDispatch, U0: 3, U1: 1, U2: 1},
					},
				}},
			})
			if got := r.readUint32s(outBuf, 8); !slices.Equal(got, wantOut) {
				t.Fatalf("pass %d out = %v, want %v", pass, got, wantOut)
			}
			if got := r.readUint32s(sumsBuf, 3); !slices.Equal(got, wantSums) {
				t.Fatalf("pass %d wgSums = %v, want %v", pass, got, wantSums)
			}
		}
	})
}

func TestD3D11ComputeReductionAndRayTriangleParityWithSoftware(t *testing.T) {
	const reduceWGSL = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> total: array<atomic<u32>>;
var<workgroup> partial: array<u32, 256>;
@compute @workgroup_size(256)
fn reduce(@builtin(global_invocation_id) gid: vec3<u32>, @builtin(local_invocation_index) lidx: u32) {
	var v = 0u;
	if (gid.x < arrayLength(&input)) { v = input[gid.x]; }
	partial[lidx] = v;
	workgroupBarrier();
	for (var s = 128u; s > 0u; s = s >> 1u) {
		if (lidx < s) { partial[lidx] = partial[lidx] + partial[lidx + s]; }
		workgroupBarrier();
	}
	if (lidx == 0u) { atomicAdd(&total[0], partial[0]); }
}
`
	const rayWGSL = `
struct Ray { origin: vec4<f32>, dir: vec4<f32> }
struct Hit { t: f32, tri: i32, u: f32, v: f32 }
@group(0) @binding(0) var<storage, read> rays: array<Ray>;
@group(0) @binding(1) var<storage, read> verts: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read_write> hits: array<Hit>;
@compute @workgroup_size(64)
fn intersect(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i >= arrayLength(&rays)) { return; }
	let ray = rays[i];
	var best = Hit(1e30, -1, 0.0, 0.0);
	let count = arrayLength(&verts) / 3u;
	for (var k = 0u; k < count; k = k + 1u) {
		let v0 = verts[k * 3u].xyz;
		let e1 = verts[k * 3u + 1u].xyz - v0;
		let e2 = verts[k * 3u + 2u].xyz - v0;
		let p = cross(ray.dir.xyz, e2);
		let det = dot(e1, p);
		if (abs(det) < 1e-8) { continue; }
		let inv = 1.0 / det;
		let s = ray.origin.xyz - v0;
		let u = dot(s, p) * inv;
		if (u < 0.0 || u > 1.0) { continue; }
		let q = cross(s, e1);
		let v = dot(ray.dir.xyz, q) * inv;
		if (v < 0.0 || u + v > 1.0) { continue; }
		let t = dot(e2, q) * inv;
		if (t > 1e-4 && t < best.t) { best = Hit(t, i32(k), u, v); }
	}
	hits[i] = best;
}
`
	r := newD3DTestRunner(t, 1, 1)

	// 1. Reduction of 16,421 u32s.
	const n = 1<<14 + 37
	values := make([]uint32, n)
	var wantSum uint32
	for i := range values {
		values[i] = uint32(i*7919) % 1000
		wantSum += values[i]
	}
	redProg, err := wgsl.CompilePipeline(reduceWGSL)
	if err != nil {
		t.Fatal(err)
	}
	inBuf, totBuf, bgl, bg, pipe := r.id(), r.id(), r.id(), r.id(), r.id()
	r.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: inBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage, Data: packU32(values...)}},
			{Kind: driver.GPUOpCreateBuffer, ID: totBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc | driver.GPUBufferCopyDst, Size: 4}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
					{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
				},
			}},
			{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
				Layout:  bgl,
				Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: inBuf}, {Binding: 1, Buffer: totBuf}},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: redProg.IR, EntryPoint: "reduce"},
				Layouts: []driver.GPUID{bgl},
			}},
		},
		Passes: []driver.GPUPass{{
			IsCompute: true,
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
				{Kind: driver.GPUCmdDispatch, U0: uint32((n + 255) / 256), U1: 1, U2: 1},
			},
		}},
	})
	if got := r.readUint32s(totBuf, 1)[0]; got != wantSum {
		t.Fatalf("D3D11 reduction = %d, want %d", got, wantSum)
	}

	// 2. Ray-triangle parity against gpu.NewSoftwareRenderer.
	const side, triangles = 16, 32
	rng := rand.New(rand.NewPCG(1, 2))
	var rays, verts []float32
	for y := range side {
		for x := range side {
			ox := (float32(x)+0.5)/float32(side)*2 - 1
			oy := (float32(y)+0.5)/float32(side)*2 - 1
			rays = append(rays, ox, oy, 1, 1, 0.05*ox, 0.05*oy, -1, 0)
		}
	}
	for range triangles {
		cx, cy, cz := rng.Float32()*2-1, rng.Float32()*2-1, -rng.Float32()*4
		for range 3 {
			verts = append(verts, cx+rng.Float32()*0.4-0.2, cy+rng.Float32()*0.4-0.2, cz+rng.Float32()*0.2-0.1, 1)
		}
	}
	rayBytes, vertBytes := packF32(rays...), packF32(verts...)
	numRays := side * side

	// Software reference
	sr := gpu.NewSoftwareRenderer(1, 1, gpu.FormatUndefined)
	defer sr.Close()
	sdev := sr.Device()
	sRayBuf, _ := sdev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: rayBytes})
	sVertBuf, _ := sdev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: vertBytes})
	sHitsBuf, _ := sdev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: uint64(numRays * 16)})
	sBGL, _ := sdev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	sBG, _ := sdev.CreateBindGroup(nil, sBGL, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: sRayBuf}, {Binding: 1, Buffer: sVertBuf}, {Binding: 2, Buffer: sHitsBuf},
	})
	sPipe, err := sdev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(rayWGSL), EntryPoint: "intersect"},
		Layouts: []*gpu.BindGroupLayout{sBGL},
	})
	if err != nil {
		t.Fatal(err)
	}
	sEnc := sdev.BeginEncoder()
	sCP := sEnc.BeginComputePass()
	sCP.SetPipeline(sPipe)
	sCP.SetBindGroup(0, sBG)
	_ = sCP.Dispatch(uint32((numRays+63)/64), 1, 1)
	sCP.End()
	sdev.Submit(sEnc.Finish())
	var swRaw []byte
	sdev.ReadBuffer(sHitsBuf, 0, uint64(numRays*16), func(data []byte, err error) {
		if err != nil {
			t.Fatal(err)
		}
		swRaw = data
	})
	sr.WaitIdle()

	// D3D11 run
	rayProg, err := wgsl.CompilePipeline(rayWGSL)
	if err != nil {
		t.Fatal(err)
	}
	dRayBuf, dVertBuf, dHitsBuf, dBGL, dBG, dPipe := r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
	r.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: dRayBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage, Data: rayBytes}},
			{Kind: driver.GPUOpCreateBuffer, ID: dVertBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage, Data: vertBytes}},
			{Kind: driver.GPUOpCreateBuffer, ID: dHitsBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: uint64(numRays * 16)}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: dBGL, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
					{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
					{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
				},
			}},
			{Kind: driver.GPUOpCreateBindGroup, ID: dBG, BindGroup: &driver.GPUBindGroupDesc{
				Layout: dBGL,
				Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: dRayBuf}, {Binding: 1, Buffer: dVertBuf}, {Binding: 2, Buffer: dHitsBuf},
				},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: dPipe, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: rayProg.IR, EntryPoint: "intersect"},
				Layouts: []driver.GPUID{dBGL},
			}},
		},
		Passes: []driver.GPUPass{{
			IsCompute: true,
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetComputePipeline, ID: dPipe},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: dBG},
				{Kind: driver.GPUCmdDispatch, U0: uint32((numRays + 63) / 64), U1: 1, U2: 1},
			},
		}},
	})
	d3dRaw := r.readBuffer(dHitsBuf, 0, uint64(numRays*16))
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) <= 1e-4*max(1, math.Abs(float64(b))) }
	for i := range numRays {
		sb, db := swRaw[i*16:], d3dRaw[i*16:]
		swTri := int32(binary.LittleEndian.Uint32(sb[4:]))
		dTri := int32(binary.LittleEndian.Uint32(db[4:]))
		swT := math.Float32frombits(binary.LittleEndian.Uint32(sb[0:]))
		dT := math.Float32frombits(binary.LittleEndian.Uint32(db[0:]))
		if swTri != dTri || (swTri >= 0 && !near(dT, swT)) {
			t.Fatalf("ray %d mismatch: d3d=(tri=%d t=%f) software=(tri=%d t=%f)", i, dTri, dT, swTri, swT)
		}
	}
}

func TestD3D11ComputeHazardsDynamicOffsetsIndirectAndReadBufferRanges(t *testing.T) {
	// 1. Dynamic uniform + storage offsets + sampled texture in compute, followed by UAV->SRV ping-pong within one compute pass.
	t.Run("dynamic_offsets_sampler_and_ping_pong", func(t *testing.T) {
		const src = `
struct Params { add: vec4<f32> }
@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var srcTex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;
@group(0) @binding(3) var<storage, read> srcBuf: array<u32>;
@group(0) @binding(4) var<storage, read_write> dstBuf: array<u32>;

@compute @workgroup_size(4)
fn step(@builtin(global_invocation_id) gid: vec3<u32>) {
	let c = textureSampleLevel(srcTex, samp, vec2<f32>(0.5, 0.5), 0.0);
	dstBuf[gid.x] = srcBuf[gid.x] + u32(params.add.x) + u32(round(c.r * 10.0));
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		// 512-byte uniform buffer: slot 0 (+0) has add.x=10, slot 1 (+256) has add.x=100.
		uData := make([]byte, 512)
		copy(uData[0:16], packF32(10, 0, 0, 0))
		copy(uData[256:272], packF32(100, 0, 0, 0))
		uBuf, bufA, bufB, tex, samp := r.id(), r.id(), r.id(), r.id(), r.id()
		bgl, bgAB, bgBA, pipe := r.id(), r.id(), r.id(), r.id()
		// 1x1 texture with R=0.5 (~128 -> round(0.502*10) = 5)
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: uBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferUniform, Size: 512, Data: uData}},
				{Kind: driver.GPUOpCreateBuffer, ID: bufA, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Data: packU32(1, 2, 3, 4, 50, 60, 70, 80)}},
				{Kind: driver.GPUOpCreateBuffer, ID: bufB, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 32}},
				{Kind: driver.GPUOpCreateTexture, ID: tex, Texture: &driver.GPUTextureDesc{Width: 1, Height: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureSampled | driver.GPUTextureCopyDst}},
				{Kind: driver.GPUOpWriteTexture, ID: tex, Data: []byte{128, 0, 0, 255}, DataLayout: driver.GPUDataLayout{BytesPerRow: 4, RowsPerImage: 1}},
				{Kind: driver.GPUOpCreateSampler, ID: samp, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingTexture},
						{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingSampler},
						{Binding: 3, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead, HasDynamicOffset: true},
						{Binding: 4, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bgAB, BindGroup: &driver.GPUBindGroupDesc{
					Layout: bgl,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: uBuf, Size: 256},
						{Binding: 1, Texture: tex},
						{Binding: 2, Sampler: samp},
						{Binding: 3, Buffer: bufA, Size: 16},
						{Binding: 4, Buffer: bufB, Size: 16},
					},
				}},
				// Second bind group reverses bufB (SRV) -> bufA (UAV) within the same compute pass!
				{Kind: driver.GPUOpCreateBindGroup, ID: bgBA, BindGroup: &driver.GPUBindGroupDesc{
					Layout: bgl,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: uBuf, Size: 256},
						{Binding: 1, Texture: tex},
						{Binding: 2, Sampler: samp},
						{Binding: 3, Buffer: bufB, Size: 16},
						{Binding: 4, Buffer: bufA, Size: 16},
					},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "step"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					// Dispatch 1: uBuf+0 (add=10), bufA+16 ([50,60,70,80]) + 5 -> bufB = [65,75,85,95]
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bgAB, DynamicOffsets: []uint32{0, 16}},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
					// Dispatch 2: uBuf+256 (add=100), bufB+0 ([65,75,85,95]) + 5 -> bufA[0..3] = [170,180,190,200]
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bgBA, DynamicOffsets: []uint32{256, 0}},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				},
			}},
		})
		if gotB := r.readUint32s(bufB, 4); !slices.Equal(gotB, []uint32{65, 75, 85, 95}) {
			t.Fatalf("bufB = %v, want [65 75 85 95]", gotB)
		}
		if gotA := r.readUint32s(bufA, 4); !slices.Equal(gotA, []uint32{170, 180, 190, 200}) {
			t.Fatalf("bufA after ping-pong = %v, want [170 180 190 200]", gotA)
		}
	})

	// 2. DispatchIndirect + @builtin(num_workgroups) + storage texture + DrawIndirect + render pass.
	t.Run("indirect_dispatch_storage_texture_and_draw_indirect", func(t *testing.T) {
		const csWGSL = `
@group(0) @binding(0) var<storage, read_write> drawArgs: array<atomic<u32>>;
@group(0) @binding(1) var outTex: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(2, 2, 1)
fn fill(@builtin(global_invocation_id) gid: vec3<u32>, @builtin(num_workgroups) nwg: vec3<u32>) {
	if (gid.x == 0u && gid.y == 0u) {
		atomicStore(&drawArgs[0], 3u);
		atomicStore(&drawArgs[1], 1u);
	}
	let r = f32(nwg.x) / 4.0;
	textureStore(outTex, vec2<i32>(i32(gid.x), i32(gid.y)), vec4<f32>(r, 1.0, 0.0, 1.0));
}
`
		const renderWGSL = `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler;
@vertex fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var p = vec2<f32>(-1.0, -1.0);
	if (vid == 1u) { p = vec2<f32>(3.0, -1.0); }
	if (vid == 2u) { p = vec2<f32>(-1.0, 3.0); }
	return vec4<f32>(p, 0.0, 1.0);
}
@fragment fn fs_main() -> @location(0) vec4<f32> {
	return textureSample(tex, samp, vec2<f32>(0.5, 0.5));
}
`
		csProg, err := wgsl.CompilePipeline(csWGSL)
		if err != nil {
			t.Fatal(err)
		}
		rsProg, err := wgsl.CompilePipeline(renderWGSL)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		dispArgs, drawArgs, stex, samp := r.id(), r.id(), r.id(), r.id()
		cBGL, cBG, cPipe, rBGL, rBG, rPipe := r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: dispArgs, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferIndirect, Data: packU32(2, 2, 1)}},
				{Kind: driver.GPUOpCreateBuffer, ID: drawArgs, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferIndirect | driver.GPUBufferCopySrc, Data: packU32(0, 0, 0, 0)}},
				{Kind: driver.GPUOpCreateTexture, ID: stex, Texture: &driver.GPUTextureDesc{Width: 4, Height: 4, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureSampled | driver.GPUTextureCopySrc}},
				{Kind: driver.GPUOpCreateSampler, ID: samp, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: cBGL, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: cBG, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  cBGL,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: drawArgs}, {Binding: 1, Texture: stex}},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: cPipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: csProg.IR, EntryPoint: "fill"},
					Layouts: []driver.GPUID{cBGL},
				}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: rBGL, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
						{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: rBG, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  rBGL,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: stex}, {Binding: 1, Sampler: samp}},
				}},
				{Kind: driver.GPUOpCreatePipeline, ID: rPipe, Pipeline: &driver.GPUPipelineDesc{
					Vertex:   driver.GPUShaderStage{IR: rsProg.IR, EntryPoint: "vs_main"},
					Fragment: driver.GPUShaderStage{IR: rsProg.IR, EntryPoint: "fs_main"},
					Layouts:  []driver.GPUID{rBGL},
					Targets:  []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
				}},
			},
			Passes: []driver.GPUPass{
				{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: cPipe},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: cBG},
						{Kind: driver.GPUCmdDispatchIndirect, ID: dispArgs, Offset: 0},
					},
				},
				{
					ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetPipeline, ID: rPipe},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: rBG},
						{Kind: driver.GPUCmdDrawIndirect, ID: drawArgs, Offset: 0},
					},
				},
			},
		})
		// nwg.x = 2 -> r = 0.5 (~128), g = 255, b = 0, a = 255
		pix := r.readTexture(0, true, 4, 4)
		if pix[0] < 126 || pix[0] > 129 || pix[1] != 255 || pix[2] != 0 || pix[3] != 255 {
			t.Fatalf("rendered pixel from storage texture + DrawIndirect = %v, want [~128 255 0 255]", pix[:4])
		}
	})

	// A storage binding writes the one mip level and array layer it names (#6023).
	t.Run("storage_texture_mip_levels", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var dst: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(1) var<uniform> marker: vec4<u32>;

@compute @workgroup_size(4, 4)
fn fill(@builtin(global_invocation_id) gid: vec3<u32>) {
	let size = textureDimensions(dst);
	if (gid.x < size.x && gid.y < size.y) {
		textureStore(dst, vec2<i32>(gid.xy), vec4<f32>(f32(size.x), f32(size.y), f32(gid.x * 16u + gid.y), f32(marker.x)) / 255.0);
	}
}
`)
		if err != nil {
			t.Fatal(err)
		}
		const w, h, layers, levels = 8, 4, 2, 4
		r := newD3DTestRunner(t, 4, 4)
		tex, layout, pipe := r.id(), r.id(), r.id()
		ops := []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: tex, Texture: &driver.GPUTextureDesc{Dimension: driver.GPUDim2DArray, Width: w, Height: h, Layers: layers, MipLevels: levels, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureCopySrc}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
					{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform},
				},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fill"},
				Layouts: []driver.GPUID{layout},
			}},
		}
		commands := []driver.GPUCommand{{Kind: driver.GPUCmdSetComputePipeline, ID: pipe}}
		marker := func(layer, level uint32) uint32 { return layer*levels + level + 1 }
		for layer := range uint32(layers) {
			for level := range uint32(levels) {
				buf, group := r.id(), r.id()
				ops = append(ops,
					driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: buf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferUniform, Data: packU32(marker(layer, level), 0, 0, 0)}},
					driver.GPUResourceOp{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{
						Layout:  layout,
						Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: tex, MipLevel: level, ArrayLayer: layer}, {Binding: 1, Buffer: buf, Size: 16}},
					}},
				)
				commands = append(commands,
					driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
					driver.GPUCommand{Kind: driver.GPUCmdDispatch, U0: w / 4, U1: h / 4, U2: 1},
				)
			}
		}
		r.submit(driver.GPUFrame{Ops: ops, Passes: []driver.GPUPass{{IsCompute: true, Commands: commands}}})
		for layer := range uint32(layers) {
			for level := range uint32(levels) {
				lw, lh := max(uint32(w)>>level, 1), max(uint32(h)>>level, 1)
				px := r.readTextureRegion(tex, false, driver.GPUTextureRegion{MipLevel: level, ArrayLayer: layer, Width: lw, Height: lh})
				if len(px) != int(lw*lh*4) {
					t.Fatalf("level %d layer %d readback = %d bytes, want %d", level, layer, len(px), lw*lh*4)
				}
				for i := range lw * lh {
					x, y := i%lw, i/lw
					if got, want := [4]byte(px[i*4:]), [4]byte{byte(lw), byte(lh), byte(x*16 + y), byte(marker(layer, level))}; got != want {
						t.Fatalf("level %d layer %d texel (%d,%d) = %v, want %v (size, coordinates, marker)", level, layer, x, y, got, want)
					}
				}
			}
		}
	})

	// Each level is made from the previous one, read through a sampled binding of the texture the storage binding writes: Direct3D 11 unbinds an SRV that overlaps a bound UAV, so the sampled binding must cover only the levels before the written one (#6023).
	t.Run("storage_texture_mip_chain_from_previous_level", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline(`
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
`)
		if err != nil {
			t.Fatal(err)
		}
		const size, levels = 8, 4
		r := newD3DTestRunner(t, 4, 4)
		tex, layout, pipe := r.id(), r.id(), r.id()
		base := make([]byte, size*size*4)
		for i := range size * size {
			copy(base[i*4:], []byte{10, byte(i%size*16 + i/size), 7, 255})
		}
		ops := []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: tex, Texture: &driver.GPUTextureDesc{Width: size, Height: size, Layers: 1, MipLevels: levels, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureSampled | driver.GPUTextureCopyDst | driver.GPUTextureCopySrc}},
			{Kind: driver.GPUOpWriteTexture, ID: tex, TextureDst: driver.GPUTextureCopy{Texture: tex}, Data: base, DataLayout: driver.GPUDataLayout{BytesPerRow: size * 4, RowsPerImage: size}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingTexture},
					{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
					{Binding: 2, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingUniform},
				},
			}},
			{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
				Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "down"},
				Layouts: []driver.GPUID{layout},
			}},
		}
		commands := []driver.GPUCommand{{Kind: driver.GPUCmdSetComputePipeline, ID: pipe}}
		for level := uint32(1); level < levels; level++ {
			buf, group := r.id(), r.id()
			ops = append(ops,
				driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: buf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferUniform, Data: packU32(level, 0, 0, 0)}},
				driver.GPUResourceOp{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  layout,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: tex}, {Binding: 1, Texture: tex, MipLevel: level}, {Binding: 2, Buffer: buf, Size: 16}},
				}},
			)
			commands = append(commands,
				driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
				driver.GPUCommand{Kind: driver.GPUCmdDispatch, U0: size / 4, U1: size / 4, U2: 1},
			)
		}
		r.submit(driver.GPUFrame{Ops: ops, Passes: []driver.GPUPass{{IsCompute: true, Commands: commands}}})
		for level := range uint32(levels) {
			n := uint32(size) >> level
			px := r.readTextureRegion(tex, false, driver.GPUTextureRegion{MipLevel: level, Width: n, Height: n})
			if len(px) != int(n*n*4) {
				t.Fatalf("level %d readback = %d bytes, want %d", level, len(px), n*n*4)
			}
			for i := range n * n {
				x, y := i%n, i/n
				if got, want := [4]byte(px[i*4:]), [4]byte{byte(10 + level), byte(x<<level*16 + y<<level), 7, 255}; got != want {
					t.Fatalf("level %d texel (%d,%d) = %v, want %v", level, x, y, got, want)
				}
			}
		}
	})

	// Two layers written in one dispatch: a UAV of layer 0 that covered every layer would overlap the other, and Direct3D 11 would unbind it (#6023).
	t.Run("storage_texture_layers_in_one_dispatch", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var a: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(1) var b: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(4, 4)
fn fill(@builtin(global_invocation_id) gid: vec3<u32>) {
	let at = vec2<i32>(gid.xy);
	textureStore(a, at, vec4<f32>(f32(gid.x), f32(gid.y), 1.0, 255.0) / 255.0);
	textureStore(b, at, vec4<f32>(f32(gid.x), f32(gid.y), 2.0, 255.0) / 255.0);
}
`)
		if err != nil {
			t.Fatal(err)
		}
		const size = 4
		r := newD3DTestRunner(t, 4, 4)
		tex, layout, group, pipe := r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateTexture, ID: tex, Texture: &driver.GPUTextureDesc{Dimension: driver.GPUDim2DArray, Width: size, Height: size, Layers: 2, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureStorage | driver.GPUTextureCopySrc}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: layout, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageTexture},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: group, BindGroup: &driver.GPUBindGroupDesc{Layout: layout, Entries: []driver.GPUBindGroupEntry{{Binding: 0, Texture: tex}, {Binding: 1, Texture: tex, ArrayLayer: 1}}}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fill"},
					Layouts: []driver.GPUID{layout},
				}},
			},
			Passes: []driver.GPUPass{{IsCompute: true, Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
				{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
			}}},
		})
		for layer := range uint32(2) {
			px := r.readTextureRegion(tex, false, driver.GPUTextureRegion{ArrayLayer: layer, Width: size, Height: size})
			if len(px) != size*size*4 {
				t.Fatalf("layer %d readback = %d bytes, want %d", layer, len(px), size*size*4)
			}
			for i := range size * size {
				if got, want := [4]byte(px[i*4:]), [4]byte{byte(i % size), byte(i / size), byte(layer + 1), 255}; got != want {
					t.Fatalf("layer %d texel (%d,%d) = %v, want %v", layer, i%size, i/size, got, want)
				}
			}
		}
	})

	// 3. Unaligned ReadBuffer ranges across multiple dispatches and CPU writes.
	t.Run("unaligned_read_buffer_ranges", func(t *testing.T) {
		const src = `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;
@compute @workgroup_size(4)
fn bump(@builtin(global_invocation_id) gid: vec3<u32>) {
	data[gid.x] = data[gid.x] + 0x01010101u;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 1, 1)
		initial := make([]byte, 16)
		for i := range initial {
			initial[i] = byte(i)
		}
		buf, bgl, bg, pipe := r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: buf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc | driver.GPUBufferCopyDst, Size: 18, Data: initial}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage}},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  bgl,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: buf, Size: 16}},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "bump"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
			Passes: []driver.GPUPass{
				{IsCompute: true, Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				}},
				{IsCompute: true, Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
					{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
				}},
			},
		})
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{{Kind: driver.GPUOpWriteBuffer, ID: buf, Offset: 16, Data: []byte{0xAA, 0xBB}}},
		})
		want := slices.Clone(initial)
		for i := range want {
			want[i] += 2
		}
		want = append(want, 0xAA, 0xBB)
		for _, tc := range []struct{ offset, size uint64 }{{0, 0}, {1, 6}, {3, 1}, {5, 13}, {17, 1}, {2, 0}} {
			n := tc.size
			if n == 0 {
				n = uint64(len(want)) - tc.offset
			}
			got := r.readBuffer(buf, tc.offset, tc.size)
			if !slices.Equal(got, want[tc.offset:tc.offset+n]) {
				t.Fatalf("ReadBuffer(%d, %d) = %v, want %v", tc.offset, tc.size, got, want[tc.offset:tc.offset+n])
			}
		}
	})

	// 4. Compute writing a shared Storage|Vertex buffer + CopyBufferToBuffer into a Uniform buffer -> Render pass.
	t.Run("compute_vertex_buffer_and_copy_to_uniform", func(t *testing.T) {
		const csWGSL = `
struct Vertex { pos: vec4<f32>, color: vec4<f32> }
@group(0) @binding(0) var<storage, read_write> verts: array<Vertex>;
@group(0) @binding(1) var<storage, read_write> tintOut: array<vec4<f32>>;

@compute @workgroup_size(4)
fn move(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i < arrayLength(&verts)) {
		verts[i].pos = verts[i].pos + vec4<f32>(1.0, 0.0, 0.0, 0.0);
		verts[i].color = vec4<f32>(0.0, 1.0, 0.0, 1.0);
	}
	if (i == 0u) {
		tintOut[0] = vec4<f32>(0.25, 0.5, 0.75, 1.0);
	}
}
`
		const rsWGSL = `
struct Tint { c: vec4<f32> }
@group(0) @binding(0) var<uniform> tint: Tint;
struct VIn { @location(0) pos: vec4<f32>, @location(1) col: vec4<f32> }
struct VOut { @builtin(position) pos: vec4<f32>, @location(0) col: vec4<f32> }
@vertex fn vs_main(in: VIn) -> VOut {
	var o: VOut;
	o.pos = in.pos;
	o.col = in.col * tint.c;
	return o;
}
@fragment fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	return vec4<f32>(tint.c.r, in.col.g, tint.c.b, 1.0);
}
`
		csProg, err := wgsl.CompilePipeline(csWGSL)
		if err != nil {
			t.Fatal(err)
		}
		rsProg, err := wgsl.CompilePipeline(rsWGSL)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		initVerts := packF32(
			-2, -1, 0, 1, 0, 0, 0, 1,
			2, -1, 0, 1, 0, 0, 0, 1,
			-2, 3, 0, 1, 0, 0, 0, 1,
		)
		vBuf, tintSrc, tintUni := r.id(), r.id(), r.id()
		cBGL, cBG, cPipe, rBGL, rBG, rPipe := r.id(), r.id(), r.id(), r.id(), r.id(), r.id()
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: vBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferVertex | driver.GPUBufferCopySrc, Data: initVerts}},
				{Kind: driver.GPUOpCreateBuffer, ID: tintSrc, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 16}},
				{Kind: driver.GPUOpCreateBuffer, ID: tintUni, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferUniform | driver.GPUBufferCopyDst, Size: 16}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: cBGL, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: cBG, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  cBGL,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: vBuf}, {Binding: 1, Buffer: tintSrc}},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: cPipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: csProg.IR, EntryPoint: "move"},
					Layouts: []driver.GPUID{cBGL},
				}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: rBGL, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{{Binding: 0, Visibility: driver.GPUStageVertex | driver.GPUStageFragment, Type: driver.GPUBindingUniform}},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: rBG, BindGroup: &driver.GPUBindGroupDesc{
					Layout:  rBGL,
					Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: tintUni}},
				}},
				{Kind: driver.GPUOpCreatePipeline, ID: rPipe, Pipeline: &driver.GPUPipelineDesc{
					Vertex:   driver.GPUShaderStage{IR: rsProg.IR, EntryPoint: "vs_main"},
					Fragment: driver.GPUShaderStage{IR: rsProg.IR, EntryPoint: "fs_main"},
					Layouts:  []driver.GPUID{rBGL},
					VertexBuffers: []driver.GPUVertexBufferLayout{{
						Stride: 32,
						Attributes: []driver.GPUVertexAttribute{
							{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x4},
							{Location: 1, Offset: 16, Format: driver.GPUVertexFloat32x4},
						},
					}},
					Targets: []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
				}},
			},
			Copies: []driver.GPUCopyOp{{
				Kind:      driver.GPUCopyBufferToBuffer,
				PassIndex: 1, // runs after compute pass 0, before render pass 1
				SrcID:     tintSrc,
				DstID:     tintUni,
				Size:      16,
			}},
			Passes: []driver.GPUPass{
				{
					IsCompute: true,
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetComputePipeline, ID: cPipe},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: cBG},
						{Kind: driver.GPUCmdDispatch, U0: 1, U1: 1, U2: 1},
					},
				},
				{
					ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetPipeline, ID: rPipe},
						{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: rBG},
						{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: vBuf},
						{Kind: driver.GPUCmdDraw, U0: 3, U1: 0},
					},
				},
			},
		})
		pix := r.readTexture(0, true, 4, 4)
		// Expected RGBA = (~64, ~128, ~191, 255)
		if pix[0] < 62 || pix[0] > 66 || pix[1] < 126 || pix[1] > 129 || pix[2] < 189 || pix[2] > 193 || pix[3] != 255 {
			t.Fatalf("rendered pixel = %v, want [~64 ~128 ~191 255]", pix[:4])
		}
	})

	// 5. Workgroup exceeding 1024 threads is rejected with GPUErrorInvalidDescriptor.
	t.Run("reject_workgroup_over_1024", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline(`@compute @workgroup_size(32, 33, 1) fn big() {}`)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 1, 1)
		pipe := r.id()
		r.ctrl.Submit(driver.GPUFrame{
			Generation: r.ready.Generation,
			Ops: []driver.GPUResourceOp{{
				Kind: driver.GPUOpCreateComputePipeline,
				ID:   pipe,
				ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "big"},
				},
			}},
		})
		if len(r.errors) != 1 || r.errors[0].ErrorCode != driver.GPUErrorInvalidDescriptor {
			t.Fatalf("errors = %+v, want 1 GPUErrorInvalidDescriptor", r.errors)
		}
	})
}

// TestD3D11ComputePrivateStructArrayInLoop executes compute kernels that
// dynamically index arrays inside var<private> structs in loops on Direct3D 11
// (hardware or WARP) and checks the GPU readback values (#4735).
func TestD3D11ComputePrivateStructArrayInLoop(t *testing.T) {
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
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		inBuf, outBuf, bgl, bg, pipe := r.id(), r.id(), r.id(), r.id(), r.id()
		input := packU32(10, 1, 2, 3, 4, 5, 6, 7, 8, 99, 100)
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: inBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage, Data: input}},
				{Kind: driver.GPUOpCreateBuffer, ID: outBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 12}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
					Layout: bgl,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: inBuf},
						{Binding: 1, Buffer: outBuf},
					},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "run"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
					{Kind: driver.GPUCmdDispatch, U0: 3, U1: 1, U2: 1},
				},
			}},
		})
		if got, want := r.readUint32s(outBuf, 3), []uint32{36, 36, 36}; !slices.Equal(got, want) {
			t.Fatalf("output = %v, want %v", got, want)
		}
	})

	t.Run("nested_copy_value_and_ptr", func(t *testing.T) {
		const src = `
struct Inner {
	items: array<i32, 4>,
	n: u32,
}

struct Outer {
	bias: i32,
	inner: Inner,
}

@group(0) @binding(0) var<storage, read> input: array<i32>;
@group(0) @binding(1) var<storage, read_write> output: array<i32>;

var<private> cur: Outer;
var<private> saved: Outer;

fn push_inner(v: i32) {
	if (cur.inner.n < 4u) {
		cur.inner.items[cur.inner.n] = v;
		cur.inner.n++;
	}
}

fn sum_outer(o: Outer) -> i32 {
	var acc = o.bias;
	for (var i = 0u; i < o.inner.n; i++) {
		acc += o.inner.items[i];
	}
	return acc;
}

fn bump_saved(p: ptr<private, Outer>) -> i32 {
	p.bias = p.bias + 10;
	p.inner.items[0] = p.inner.items[0] + 100;
	return p.bias;
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	cur = Outer();
	cur.bias = i32(id.x) + 1;
	let count = u32(input[0]);
	for (var i = 0u; i < count; i++) {
		push_inner(input[i + 1u] + i32(id.x));
	}
	saved = cur;
	let newBias = bump_saved(&saved);
	output[id.x] = sum_outer(cur) + sum_outer(saved) + newBias;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatal(err)
		}
		r := newD3DTestRunner(t, 4, 4)
		inBuf, outBuf, bgl, bg, pipe := r.id(), r.id(), r.id(), r.id(), r.id()
		input := packU32(3, 2, 4, 6)
		r.submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateBuffer, ID: inBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage, Data: input}},
				{Kind: driver.GPUOpCreateBuffer, ID: outBuf, Buffer: &driver.GPUBufferDesc{Usage: driver.GPUBufferStorage | driver.GPUBufferCopySrc, Size: 12}},
				{Kind: driver.GPUOpCreateBindGroupLayout, ID: bgl, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorageRead},
						{Binding: 1, Visibility: driver.GPUStageCompute, Type: driver.GPUBindingStorage},
					},
				}},
				{Kind: driver.GPUOpCreateBindGroup, ID: bg, BindGroup: &driver.GPUBindGroupDesc{
					Layout: bgl,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: inBuf},
						{Binding: 1, Buffer: outBuf},
					},
				}},
				{Kind: driver.GPUOpCreateComputePipeline, ID: pipe, ComputePipeline: &driver.GPUComputePipelineDesc{
					Compute: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "run"},
					Layouts: []driver.GPUID{bgl},
				}},
			},
			Passes: []driver.GPUPass{{
				IsCompute: true,
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetComputePipeline, ID: pipe},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: bg},
					{Kind: driver.GPUCmdDispatch, U0: 3, U1: 1, U2: 1},
				},
			}},
		})
		if got, want := r.readUint32s(outBuf, 3), []uint32{147, 156, 165}; !slices.Equal(got, want) {
			t.Fatalf("output = %v, want %v", got, want)
		}
	})
}
