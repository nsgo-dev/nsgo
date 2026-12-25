package gpu_test

import (
	"encoding/binary"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func packInt32s(vals ...int32) []byte {
	b := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[i*4:], uint32(v))
	}
	return b
}

func readUint32s(t *testing.T, dev *gpu.Device, buf *gpu.Buffer, count int) []uint32 {
	t.Helper()
	var raw []byte
	dev.ReadBuffer(buf, 0, uint64(count*4), func(data []byte, err error) {
		if err != nil {
			t.Fatalf("ReadBuffer: %v", err)
		}
		raw = data
	})
	if len(raw) != count*4 {
		t.Fatalf("ReadBuffer returned %d bytes, want %d", len(raw), count*4)
	}
	out := make([]uint32, count)
	for i := range count {
		out[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	return out
}

// TestComputeAtomicIndirectDraw verifies GPU-driven indirect draw argument
// generation using atomicAdd into a UsageStorage|UsageIndirect buffer (#3389),
// on the software device and the hardware GPU.
func TestComputeAtomicIndirectDraw(t *testing.T) {
	const countWGSL = `
@group(0) @binding(0) var<storage, read_write> args: array<atomic<u32>>;
@group(0) @binding(1) var<storage, read_write> slots: array<u32>;

@compute @workgroup_size(8)
fn count(@builtin(global_invocation_id) gid: vec3<u32>) {
	if ((gid.x & 1u) == 0u) {
		let slot = atomicAdd(&args[1], 1u);
		slots[slot] = gid.x + 2u;
	}
}
`
	const drawWGSL = `
@group(0) @binding(0) var<storage, read> slots: array<u32>;

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) @interpolate(flat) id: u32,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32, @builtin(instance_index) iid: u32) -> VSOut {
	var p = vec2<f32>(-1.0, -1.0);
	if (vid == 1u) { p = vec2<f32>(3.0, -1.0); }
	if (vid == 2u) { p = vec2<f32>(-1.0, 3.0); }
	var out: VSOut;
	out.pos = vec4<f32>(p, 0.0, 1.0);
	out.id = slots[iid];
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return vec4<f32>(f32(in.id) / 255.0, 1.0, 0.0, 1.0);
}
`
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		testComputeAtomicIndirectDraw(t, ct, countWGSL, drawWGSL)
	})
}

func testComputeAtomicIndirectDraw(t *testing.T, ct computeTarget, countWGSL, drawWGSL string) {
	dev := ct.dev
	csMod, err := gpu.CompileWGSL(countWGSL)
	if err != nil {
		t.Fatalf("CompileWGSL compute: %v", err)
	}
	renderMod, err := gpu.CompileWGSL(drawWGSL)
	if err != nil {
		t.Fatalf("CompileWGSL render: %v", err)
	}

	// DrawIndirectArgs: {vertexCount=3, instanceCount=0, firstVertex=0, firstInstance=0}
	argsBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Label: "indirect-args",
		Usage: gpu.UsageStorage | gpu.UsageIndirect | gpu.UsageCopySrc,
		Data:  packUint32s(3, 0, 0, 0),
	})
	if err != nil {
		t.Fatalf("CreateBuffer args: %v", err)
	}
	slotsBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Label: "slots",
		Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		Data:  packUint32s(make([]uint32, 16)...),
	})
	if err != nil {
		t.Fatalf("CreateBuffer slots: %v", err)
	}

	cBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout compute: %v", err)
	}
	cBG, err := dev.CreateBindGroup(nil, cBGL, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: argsBuf},
		{Binding: 1, Buffer: slotsBuf},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup compute: %v", err)
	}
	cPipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: csMod, EntryPoint: "count"},
		Layouts: []*gpu.BindGroupLayout{cBGL},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	rBGL, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageVertex, Type: gpu.BindingTypeReadOnlyStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout render: %v", err)
	}
	rBG, err := dev.CreateBindGroup(nil, rBGL, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: slotsBuf},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup render: %v", err)
	}
	rPipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: renderMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: renderMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{rBGL},
		Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(cPipe)
	cp.SetBindGroup(0, cBG)
	if err := cp.Dispatch(2, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()

	rp := enc.BeginRenderPass(gpu.RenderPassDesc{
		ColorAttachments: []gpu.ColorAttachment{{LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}},
	})
	rp.SetPipeline(rPipe)
	rp.SetBindGroup(0, rBG)
	rp.DrawIndirect(argsBuf, 0)
	rp.End()

	ct.submit(t, enc)

	gotArgs := ct.readUint32s(t, argsBuf, 4)
	if gotArgs[0] != 3 || gotArgs[1] != 8 || gotArgs[2] != 0 || gotArgs[3] != 0 {
		t.Fatalf("indirect args = %v, want [3 8 0 0]", gotArgs)
	}
	gotSlots := ct.readUint32s(t, slotsBuf, 8)
	sortedSlots := slices.Clone(gotSlots)
	slices.Sort(sortedSlots)
	wantSlots := []uint32{2, 4, 6, 8, 10, 12, 14, 16}
	if !slices.Equal(sortedSlots, wantSlots) {
		t.Errorf("sorted slots = %v, want %v (raw=%v)", sortedSlots, wantSlots, gotSlots)
	}
	// Workgroups may claim atomic slots in any order, so compare the last drawn
	// instance (iid=7) against the actual non-zero value written to slots[7].
	img, err := ct.image()
	if err != nil {
		t.Fatalf("Image: %v", err)
	}
	pix := img.Pix
	wantR := byte(gotSlots[7])
	if pix[0] != wantR || pix[1] != 255 || pix[2] != 0 || pix[3] != 255 {
		t.Errorf("rendered pixel = %v, want [%d 255 0 255] (slots=%v)", pix[:4], wantR, gotSlots)
	}
}

// TestComputeAllAtomicBuiltinsU32AndI32 verifies all 11 WGSL atomic built-ins
// on both atomic<u32> and atomic<i32>, including unsigned vs signed min/max,
// 32-bit wraparound, and compare-exchange success and failure paths.
func TestComputeAllAtomicBuiltinsU32AndI32(t *testing.T) {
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
	// u32 operations
	atomicStore(&ua[0], 10u);
	ulog[0] = atomicLoad(&ua[0]);                // 10
	ulog[1] = atomicAdd(&ua[0], 5u);             // old=10, new=15
	ulog[2] = atomicSub(&ua[0], 20u);            // old=15, new=0xFFFFFFFB (wrap)
	ulog[3] = atomicLoad(&ua[0]);                // 0xFFFFFFFB

	// Unsigned max/min with high bit set (0x80000001u > 5u as u32)
	atomicStore(&ua[1], 5u);
	ulog[4] = atomicMax(&ua[1], 0x80000001u);    // old=5, new=0x80000001
	ulog[5] = atomicMin(&ua[1], 0x80000005u);    // old=0x80000001, new=0x80000001
	ulog[6] = atomicLoad(&ua[1]);                // 0x80000001

	// Bitwise and/or/xor and exchange
	atomicStore(&ua[2], 0xF0u);
	ulog[7] = atomicAnd(&ua[2], 0x3Cu);          // old=0xF0, new=0x30
	ulog[8] = atomicOr(&ua[2], 0x05u);           // old=0x30, new=0x35
	ulog[9] = atomicXor(&ua[2], 0xFFu);          // old=0x35, new=0xCA
	ulog[10] = atomicExchange(&ua[2], 77u);      // old=0xCA, new=77
	ulog[11] = atomicLoad(&ua[2]);               // 77

	// Compare-exchange weak (fail then succeed)
	let casFail = atomicCompareExchangeWeak(&ua[2], 12u, 99u);
	ulog[12] = casFail.old_value;                // 77
	if (casFail.exchanged) { ulog[13] = 1u; } else { ulog[13] = 0u; }
	let casOk = atomicCompareExchangeWeak(&ua[2], 77u, 99u);
	ulog[14] = casOk.old_value;                  // 77
	if (casOk.exchanged) { ulog[15] = 1u; } else { ulog[15] = 0u; }
	ulog[16] = atomicLoad(&ua[2]);               // 99

	// Pointer let-binding captures dynamic index before mutation, plus struct atomic member & phony/standalone statements.
	var idx = 3u;
	let p = &ua[idx];
	idx = 0u;
	atomicStore(p, 100u);
	_ = atomicAdd(p, 23u);
	atomicAdd(&ind.instanceCount, 4u);
	let _ = atomicAdd(&ind.instanceCount, 6u);
	ulog[17] = atomicLoad(&ua[3]);               // 123
	ulog[18] = atomicLoad(&ind.instanceCount);   // 10

	// i32 operations (signed min/max with negative values)
	atomicStore(&ia[0], -10i);
	ilog[0] = atomicLoad(&ia[0]);                // -10
	ilog[1] = atomicAdd(&ia[0], 3i);             // old=-10, new=-7
	ilog[2] = atomicSub(&ia[0], 5i);             // old=-7, new=-12
	ilog[3] = atomicMax(&ia[0], -20i);           // old=-12, new=-12
	ilog[4] = atomicMax(&ia[0], -2i);            // old=-12, new=-2
	ilog[5] = atomicMin(&ia[0], 5i);             // old=-2, new=-2
	ilog[6] = atomicMin(&ia[0], -30i);           // old=-2, new=-30
	ilog[7] = atomicLoad(&ia[0]);                // -30

	atomicStore(&ia[1], 0x0Fi);
	ilog[8] = atomicAnd(&ia[1], 0x06i);          // old=15, new=6
	ilog[9] = atomicOr(&ia[1], 0x10i);           // old=6, new=22
	ilog[10] = atomicXor(&ia[1], 0x03i);         // old=22, new=21
	ilog[11] = atomicExchange(&ia[1], -8i);      // old=21, new=-8
	let icasFail = atomicCompareExchangeWeak(&ia[1], 0i, 1i);
	ilog[12] = icasFail.old_value;               // -8
	if (icasFail.exchanged) { ilog[13] = 1i; } else { ilog[13] = 0i; }
	let icasOk = atomicCompareExchangeWeak(&ia[1], -8i, 42i);
	ilog[14] = icasOk.old_value;                 // -8
	if (icasOk.exchanged) { ilog[15] = 1i; } else { ilog[15] = 0i; }
	ilog[16] = atomicLoad(&ia[1]);               // 42
}
`
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		testComputeAllAtomicBuiltins(t, ct, src)
	})
}

func testComputeAllAtomicBuiltins(t *testing.T, ct computeTarget, src string) {
	dev := ct.dev
	mod := gpu.MustCompileWGSL(src)

	mkBuf := func(n int) *gpu.Buffer {
		b, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Data:  packUint32s(make([]uint32, n)...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		return b
	}
	ua := mkBuf(4)
	ia := mkBuf(4)
	ind := mkBuf(2)
	ulog := mkBuf(19)
	ilog := mkBuf(17)

	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 3, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 4, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: ua},
		{Binding: 1, Buffer: ia},
		{Binding: 2, Buffer: ind},
		{Binding: 3, Buffer: ulog},
		{Binding: 4, Buffer: ilog},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: mod, EntryPoint: "run"},
		Layouts: []*gpu.BindGroupLayout{bgl},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(pipe)
	cp.SetBindGroup(0, bg)
	if err := cp.Dispatch(1, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()
	ct.submit(t, enc)

	gotU := ct.readUint32s(t, ulog, 19)
	wantU := []uint32{
		10, 10, 15, 0xFFFFFFFB,
		5, 0x80000001, 0x80000001,
		0xF0, 0x30, 0x35, 0xCA, 77,
		77, 0, 77, 1, 99,
		123, 10,
	}
	for i, want := range wantU {
		if gotU[i] != want {
			t.Errorf("ulog[%d] = %#x (%d), want %#x (%d)", i, gotU[i], gotU[i], want, want)
		}
	}

	gotI := ct.readInt32s(t, ilog, 17)
	wantI := []int32{
		-10, -10, -7, -12, -12, -2, -2, -30,
		15, 6, 22, 21, -8, 0, -8, 1, 42,
	}
	for i, want := range wantI {
		if gotI[i] != want {
			t.Errorf("ilog[%d] = %d, want %d", i, gotI[i], want)
		}
	}
}

// TestComputeWorkgroupAtomicsAndBarrier verifies var<workgroup> atomics
// synchronized with workgroupBarrier() across multiple workgroups, which start
// zeroed as WGSL requires though Metal's threadgroup memory does not.
func TestComputeWorkgroupAtomicsAndBarrier(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> wgSums: array<u32>;
@group(0) @binding(1) var<storage, read_write> wgMins: array<i32>;

var<workgroup> wgCount: atomic<u32>;
var<workgroup> wgMin: atomic<i32>;

@compute @workgroup_size(8)
fn reduce(
	@builtin(workgroup_id) wid: vec3<u32>,
	@builtin(local_invocation_index) lidx: u32,
) {
	if (lidx == 0u) {
		atomicStore(&wgMin, 1000i);
	}
	workgroupBarrier();
	_ = atomicAdd(&wgCount, lidx + 1u);
	let v = i32(wid.x * 10u) - i32(lidx);
	_ = atomicMin(&wgMin, v);
	workgroupBarrier();
	if (lidx == 0u) {
		wgSums[wid.x] = atomicLoad(&wgCount);
		wgMins[wid.x] = atomicLoad(&wgMin);
	}
}
`
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		testComputeWorkgroupAtomics(t, ct, src)
	})
}

func testComputeWorkgroupAtomics(t *testing.T, ct computeTarget, src string) {
	dev := ct.dev
	mod := gpu.MustCompileWGSL(src)

	sumsBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		Data:  packUint32s(0, 0, 0),
	})
	if err != nil {
		t.Fatalf("CreateBuffer sums: %v", err)
	}
	minsBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
		Usage: gpu.UsageStorage | gpu.UsageCopySrc,
		Data:  packInt32s(0, 0, 0),
	})
	if err != nil {
		t.Fatalf("CreateBuffer mins: %v", err)
	}
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: sumsBuf},
		{Binding: 1, Buffer: minsBuf},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: mod, EntryPoint: "reduce"},
		Layouts: []*gpu.BindGroupLayout{bgl},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(pipe)
	cp.SetBindGroup(0, bg)
	if err := cp.Dispatch(3, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()
	ct.submit(t, enc)

	gotSums := ct.readUint32s(t, sumsBuf, 3)
	// sum(1..8) = 36 per workgroup (workgroup vars reset per workgroup).
	for i, got := range gotSums {
		if got != 36 {
			t.Errorf("wgSums[%d] = %d, want 36", i, got)
		}
	}
	gotMins := ct.readInt32s(t, minsBuf, 3)
	wantMins := []int32{-7, 3, 13}
	for i, want := range wantMins {
		if gotMins[i] != want {
			t.Errorf("wgMins[%d] = %d, want %d", i, gotMins[i], want)
		}
	}
}

// TestComputeWorkgroupByteAlignedZeroing verifies 1-byte-aligned var<workgroup>
// variables (such as array<bool, 8> and a bool-only struct placed after a bool)
// are zeroed cleanly without misaligned 4-byte stores on Metal.
func TestComputeWorkgroupByteAlignedZeroing(t *testing.T) {
	const src = `
struct BoolPair {
	a: bool,
	b: bool,
}

@group(0) @binding(0) var<storage, read_write> out: array<u32>;

var<workgroup> pad: bool;
var<workgroup> flags: array<bool, 8>;
var<workgroup> pair: BoolPair;

@compute @workgroup_size(8)
fn check(@builtin(local_invocation_index) lidx: u32) {
	var bad = 0u;
	if (pad || flags[lidx] || pair.a || pair.b) {
		bad = 1u;
	}
	workgroupBarrier();
	if ((lidx & 1u) == 0u) {
		flags[lidx] = true;
	}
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
	out[lidx] = v;
}
`
	forEachComputeTarget(t, 4, 4, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		mod := gpu.MustCompileWGSL(src)
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc,
			Data:  packUint32s(make([]uint32, 8)...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: outBuf},
		})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: mod, EntryPoint: "check"},
			Layouts: []*gpu.BindGroupLayout{bgl},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		want := []uint32{11, 10, 11, 10, 11, 10, 11, 10}
		for pass := range 2 {
			enc := dev.BeginEncoder()
			cp := enc.BeginComputePass()
			cp.SetPipeline(pipe)
			cp.SetBindGroup(0, bg)
			if err := cp.Dispatch(1, 1, 1); err != nil {
				t.Fatalf("pass %d Dispatch: %v", pass, err)
			}
			cp.End()
			ct.submit(t, enc)
			got := ct.readUint32s(t, outBuf, 8)
			if !slices.Equal(got, want) {
				t.Errorf("pass %d out = %v, want %v", pass, got, want)
			}
		}
	})
}

// TestCoreCompileWGSLStillRejectsAtomicAndPtr verifies non-pipeline fragment
// shaders compiled via core.CompileWGSL reject atomics, pointer variables, and
// storage pointers (#3389, #4622).
func TestCoreCompileWGSLStillRejectsAtomicAndPtr(t *testing.T) {
	if _, err := core.CompileWGSL(`fn shade(uv: vec2f) -> vec4f { var a: atomic<u32>; return vec4f(0.0); }`); err == nil || !strings.Contains(err.Error(), "atomic") {
		t.Errorf("core.CompileWGSL(atomic) err = %v, want atomic rejection", err)
	}
	if _, err := core.CompileWGSL(`fn shade(uv: vec2f) -> vec4f { var p: ptr<function, u32>; return vec4f(0.0); }`); err == nil || !strings.Contains(err.Error(), "pointer") {
		t.Errorf("core.CompileWGSL(ptr var) err = %v, want pointer rejection", err)
	}
	if _, err := core.CompileWGSL(`fn f(p: ptr<storage, u32>) {} fn shade(uv: vec2f) -> vec4f { return vec4f(0.0); }`); err == nil || !strings.Contains(err.Error(), "pointer") {
		t.Errorf("core.CompileWGSL(storage ptr) err = %v, want storage pointer rejection", err)
	}
}
