package gpu_test

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// reduceWGSL sums an array of u32 in workgroups of 256 through workgroup memory, adding each workgroup's sum to a total.
const reduceWGSL = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> total: array<atomic<u32>>;

var<workgroup> partial: array<u32, 256>;

@compute @workgroup_size(256)
fn reduce(@builtin(global_invocation_id) gid: vec3<u32>, @builtin(local_invocation_index) lidx: u32) {
	var v = 0u;
	if (gid.x < arrayLength(&input)) {
		v = input[gid.x];
	}
	partial[lidx] = v;
	workgroupBarrier();
	for (var s = 128u; s > 0u; s = s >> 1u) {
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

// rayTriangleWGSL finds each ray's nearest hit among a list of triangles (Möller–Trumbore), as a path tracer's brute-force intersection kernel does.
const rayTriangleWGSL = `
struct Ray {
	origin: vec4<f32>,
	dir: vec4<f32>,
}

struct Hit {
	t: f32,
	tri: i32,
	u: f32,
	v: f32,
}

@group(0) @binding(0) var<storage, read> rays: array<Ray>;
@group(0) @binding(1) var<storage, read> verts: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read_write> hits: array<Hit>;

@compute @workgroup_size(64)
fn intersect(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i >= arrayLength(&rays)) {
		return;
	}
	let ray = rays[i];
	var best = Hit(1e30, -1, 0.0, 0.0);
	let count = arrayLength(&verts) / 3u;
	for (var k = 0u; k < count; k = k + 1u) {
		let v0 = verts[k * 3u].xyz;
		let e1 = verts[k * 3u + 1u].xyz - v0;
		let e2 = verts[k * 3u + 2u].xyz - v0;
		let p = cross(ray.dir.xyz, e2);
		let det = dot(e1, p);
		if (abs(det) < 1e-8) {
			continue;
		}
		let inv = 1.0 / det;
		let s = ray.origin.xyz - v0;
		let u = dot(s, p) * inv;
		if (u < 0.0 || u > 1.0) {
			continue;
		}
		let q = cross(s, e1);
		let v = dot(ray.dir.xyz, q) * inv;
		if (v < 0.0 || u + v > 1.0) {
			continue;
		}
		let t = dot(e2, q) * inv;
		if (t > 1e-4 && t < best.t) {
			best = Hit(t, i32(k), u, v);
		}
	}
	hits[i] = best;
}
`

// reduceJob is a reduction of n values set up on a device, ready to dispatch.
type reduceJob struct {
	ct          computeTarget
	total       *gpu.Buffer
	pipe        *gpu.ComputePipeline
	group       *gpu.BindGroup
	workgroups  uint32
	want        uint32
	zeroedTotal []byte
}

func newReduceJob(t testing.TB, ct computeTarget, n int) *reduceJob {
	t.Helper()
	dev := ct.dev
	values := make([]uint32, n)
	var want uint32
	for i := range values {
		values[i] = uint32(i*7919) % 1000
		want += values[i]
	}
	input, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packUint32s(values...)})
	if err != nil {
		t.Fatalf("CreateBuffer input: %v", err)
	}
	total, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst, Size: 4})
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
	group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: input}, {Binding: 1, Buffer: total}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(reduceWGSL), EntryPoint: "reduce"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	return &reduceJob{ct: ct, total: total, pipe: pipe, group: group, workgroups: uint32((n + 255) / 256), want: want, zeroedTotal: make([]byte, 4)}
}

// run zeroes the total, sums the input on the device and waits for it.
func (j *reduceJob) run(t testing.TB) {
	t.Helper()
	j.ct.dev.WriteBuffer(j.total, 0, j.zeroedTotal)
	enc := j.ct.dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(j.pipe)
	pass.SetBindGroup(0, j.group)
	if err := pass.Dispatch(j.workgroups, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	pass.End()
	j.ct.submit(t, enc)
}

func TestComputeReduction(t *testing.T) {
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		job := newReduceJob(t, ct, 1<<14+37)
		for range 2 {
			job.run(t)
			if got := ct.readUint32s(t, job.total, 1)[0]; got != job.want {
				t.Fatalf("sum = %d, want %d", got, job.want)
			}
		}
	})
}

// rayJob intersects rays with triangles on a device.
type rayJob struct {
	ct          computeTarget
	hits        *gpu.Buffer
	pipe        *gpu.ComputePipeline
	group       *gpu.BindGroup
	rays        int
	workgroups  uint32
	hitBytesLen uint64
}

// newRayJob makes a scene of triangles scattered in front of a grid of rays looking down -z.
func newRayJob(t testing.TB, ct computeTarget, side, triangles int) *rayJob {
	t.Helper()
	dev := ct.dev
	rng := rand.New(rand.NewPCG(1, 2))
	var rays []float32
	for y := range side {
		for x := range side {
			ox := (float32(x)+0.5)/float32(side)*2 - 1
			oy := (float32(y)+0.5)/float32(side)*2 - 1
			rays = append(rays, ox, oy, 1, 1, 0.05*ox, 0.05*oy, -1, 0)
		}
	}
	var verts []float32
	for range triangles {
		cx, cy, cz := rng.Float32()*2-1, rng.Float32()*2-1, -rng.Float32()*4
		for range 3 {
			verts = append(verts, cx+rng.Float32()*0.4-0.2, cy+rng.Float32()*0.4-0.2, cz+rng.Float32()*0.2-0.1, 1)
		}
	}
	rayBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packFloat32s(rays...)})
	if err != nil {
		t.Fatalf("CreateBuffer rays: %v", err)
	}
	vertBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: packFloat32s(verts...)})
	if err != nil {
		t.Fatalf("CreateBuffer verts: %v", err)
	}
	n := side * side
	hits, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: uint64(n * 16)})
	if err != nil {
		t.Fatalf("CreateBuffer hits: %v", err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: rayBuf}, {Binding: 1, Buffer: vertBuf}, {Binding: 2, Buffer: hits}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(rayTriangleWGSL), EntryPoint: "intersect"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	return &rayJob{ct: ct, hits: hits, pipe: pipe, group: group, rays: n, workgroups: uint32((n + 63) / 64), hitBytesLen: uint64(n * 16)}
}

func (j *rayJob) run(t testing.TB) {
	t.Helper()
	enc := j.ct.dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(j.pipe)
	pass.SetBindGroup(0, j.group)
	if err := pass.Dispatch(j.workgroups, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	pass.End()
	j.ct.submit(t, enc)
}

type rayHit struct {
	t    float32
	tri  int32
	u, v float32
}

func (j *rayJob) read(t testing.TB) []rayHit {
	t.Helper()
	raw := j.ct.readBytes(t, j.hits, 0, j.hitBytesLen)
	out := make([]rayHit, j.rays)
	for i := range out {
		b := raw[i*16:]
		out[i] = rayHit{
			t:   math.Float32frombits(binary.LittleEndian.Uint32(b)),
			tri: int32(binary.LittleEndian.Uint32(b[4:])),
			u:   math.Float32frombits(binary.LittleEndian.Uint32(b[8:])),
			v:   math.Float32frombits(binary.LittleEndian.Uint32(b[12:])),
		}
	}
	return out
}

// TestComputeRayTriangleMatchesSoftware intersects the same rays and triangles on the software device and the hardware GPU and holds the GPU to the software device's hits.
func TestComputeRayTriangleMatchesSoftware(t *testing.T) {
	const side, triangles = 32, 48
	want := func() []rayHit {
		job := newRayJob(t, softwareTarget(t, 1, 1), side, triangles)
		job.run(t)
		return job.read(t)
	}()
	hit := 0
	for _, h := range want {
		if h.tri >= 0 {
			hit++
		}
	}
	if hit < len(want)/10 || hit == len(want) {
		t.Fatalf("software device hit %d of %d rays, want a scene that hits some and misses some", hit, len(want))
	}
	ct, ok := computeRendererTarget(t)
	if !ok {
		t.Skip("no hardware GPU that runs compute")
	}
	job := newRayJob(t, ct, side, triangles)
	job.run(t)
	got := job.read(t)
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) <= 1e-4*max(1, math.Abs(float64(b))) }
	for i := range want {
		g, w := got[i], want[i]
		if g.tri != w.tri || (w.tri >= 0 && (!near(g.t, w.t) || !near(g.u, w.u) || !near(g.v, w.v))) {
			t.Errorf("ray %d: %s hit %+v, software hit %+v", i, ct.name, g, w)
		}
	}
}

// TestComputeReadBufferRanges reads ranges that start and end off 4-byte words, which a Metal blit cannot copy directly on macOS, and checks writes from the CPU and from compute land in order across frames.
func TestComputeReadBufferRanges(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;

@compute @workgroup_size(4)
fn bump(@builtin(global_invocation_id) gid: vec3<u32>) {
	data[gid.x] = data[gid.x] + 0x01010101u;
}
`
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		initial := make([]byte, 16)
		for i := range initial {
			initial[i] = byte(i)
		}
		buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst, Size: 18, Data: initial})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer}})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: buf, Size: 16}})
		if err != nil {
			t.Fatalf("CreateBindGroup: %v", err)
		}
		pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
			Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(src), EntryPoint: "bump"},
			Layouts: []*gpu.BindGroupLayout{layout},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		bump := func() {
			enc := dev.BeginEncoder()
			pass := enc.BeginComputePass()
			pass.SetPipeline(pipe)
			pass.SetBindGroup(0, group)
			if err := pass.Dispatch(1, 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			dev.Submit(enc.Finish())
		}
		// Two frames bump the words without waiting between them, then the CPU overwrites bytes 16 and 17, past the shader's binding.
		bump()
		bump()
		dev.WriteBuffer(buf, 16, []byte{0xAA, 0xBB})
		want := slices.Clone(initial)
		for i := range want {
			want[i] += 2
		}
		want = append(want, 0xAA, 0xBB)
		for _, r := range []struct{ offset, size uint64 }{{0, 0}, {1, 6}, {3, 1}, {5, 13}, {17, 1}, {2, 0}} {
			n := r.size
			if n == 0 {
				n = uint64(len(want)) - r.offset
			}
			if got := ct.readBytes(t, buf, r.offset, r.size); !slices.Equal(got, want[r.offset:r.offset+n]) {
				t.Errorf("ReadBuffer(%d, %d) = %v, want %v", r.offset, r.size, got, want[r.offset:r.offset+n])
			}
		}
		if err := ct.lastError(); err != nil {
			t.Fatalf("%s device error: %v", ct.name, err)
		}
	})
}

// TestComputeUnconditionalForReturn verifies that a function ending in a
// condition-less for loop that exits only via return compiles and executes
// identically on both the software device and hardware compute backends (#4590).
func TestComputeUnconditionalForReturn(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> data: array<u32>;
@group(0) @binding(1) var<storage, read_write> evenData: array<u32>;

fn firstAbove(x: u32) -> u32 {
	for (var i = x; ; i++) {
		if (i > 10u) {
			return i;
		}
	}
}

fn firstEvenAbove(x: u32) -> u32 {
	for (var i = x; ; i++) {
		for (var j = 0u; j < 3u; j++) {
			if (j == 1u) {
				break;
			}
		}
		switch (i) {
			case 0u: { break; }
			default: {}
		}
		if (i % 2u != 0u) {
			continue;
		}
		if (i > 10u) {
			return i;
		}
	}
}

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let x = data[id.x];
	data[id.x] = firstAbove(x);
	evenData[id.x] = firstEvenAbove(x);
}
`
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("gpu.CompileWGSL: %v", err)
	}
	inputs := []uint32{0, 5, 10, 11, 25}
	wantFirst := []uint32{11, 11, 11, 11, 25}
	wantEven := []uint32{12, 12, 12, 12, 26}

	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		bufA, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
			Data:  packUint32s(inputs...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer data: %v", err)
		}
		bufB, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
			Size:  uint64(len(inputs) * 4),
		})
		if err != nil {
			t.Fatalf("CreateBuffer evenData: %v", err)
		}
		layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
		})
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{
			{Binding: 0, Buffer: bufA},
			{Binding: 1, Buffer: bufB},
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
		if err := pass.Dispatch(uint32(len(inputs)), 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		if got := ct.readUint32s(t, bufA, len(inputs)); !slices.Equal(got, wantFirst) {
			t.Errorf("%s firstAbove = %v, want %v", ct.name, got, wantFirst)
		}
		if got := ct.readUint32s(t, bufB, len(inputs)); !slices.Equal(got, wantEven) {
			t.Errorf("%s firstEvenAbove = %v, want %v", ct.name, got, wantEven)
		}
	})
}

// TestComputeLoopReturnCalledInLoop verifies the issue #4736 reproducer: a
// helper whose body ends in a loop left only by return, called inside a
// caller's loop, compiles and produces identical results across software and
// hardware compute backends (including FXC on Direct3D 11).
func TestComputeLoopReturnCalledInLoop(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read> input: array<u32>;
@group(0) @binding(1) var<storage, read_write> output: array<u32>;

fn find(x: u32) -> bool {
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

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	var hits = 0u;
	for (var i = 0u; i < input[0]; i++) {
		if (find(id.x + i)) {
			hits++;
		}
	}
	output[id.x] = hits;
}
`
	mod, err := gpu.CompileWGSL(src)
	if err != nil {
		t.Fatalf("gpu.CompileWGSL: %v", err)
	}
	// input[0] = 3 (loop iterations per thread).
	// Chains:
	//   n=0 -> false
	//   n=1 -> input[1]=2 (<=5), next=input[2]=3 -> input[3]=9 (>5) -> true
	//   n=2 -> input[2]=3 (<=5), next=input[3]=9 -> input[9]=0, next=input[10]=0 -> false
	//   n=3 -> input[3]=9 (>5) -> true
	//   n=4 -> input[4]=1 (<=5), next=input[5]=0 -> false
	//   n=5 -> input[5]=0 (<=5), next=input[6]=7 -> input[7]=8 (>5) -> true
	//   n=6 -> input[6]=7 (>5) -> true
	input := []uint32{3, 2, 3, 9, 1, 0, 7, 8, 0, 0, 0}
	// id.x=0 checks n=0,1,2 -> F,T,F -> 1
	// id.x=1 checks n=1,2,3 -> T,F,T -> 2
	// id.x=2 checks n=2,3,4 -> F,T,F -> 1
	// id.x=3 checks n=3,4,5 -> T,F,T -> 2
	// id.x=4 checks n=4,5,6 -> F,T,T -> 2
	want := []uint32{1, 2, 1, 2, 2}

	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		dev := ct.dev
		inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage,
			Data:  packUint32s(input...),
		})
		if err != nil {
			t.Fatalf("CreateBuffer input: %v", err)
		}
		outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
			Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
			Size:  uint64(len(want) * 4),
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
		if err := pass.Dispatch(uint32(len(want)), 1, 1); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
		pass.End()
		ct.submit(t, enc)

		if got := ct.readUint32s(t, outBuf, len(want)); !slices.Equal(got, want) {
			t.Errorf("%s output = %v, want %v", ct.name, got, want)
		}
	})
}

// TestComputePrivateStructArrayInLoop verifies the issue #4735 reproducer: an
// array inside a var<private> struct, written with a dynamic index inside a
// loop (and nested structs with whole-struct copy/read/pointer calls), compiles
// and produces identical results across software and hardware compute backends
// (including FXC on Direct3D 11).
func TestComputePrivateStructArrayInLoop(t *testing.T) {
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
		mod, err := gpu.CompileWGSL(src)
		if err != nil {
			t.Fatalf("gpu.CompileWGSL: %v", err)
		}
		// Push 10 elements; the stack holds at most 8 (indices 1..8 -> sum 36).
		input := []uint32{10, 1, 2, 3, 4, 5, 6, 7, 8, 99, 100}
		want := []uint32{36, 36, 36}

		forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
			dev := ct.dev
			inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage,
				Data:  packUint32s(input...),
			})
			if err != nil {
				t.Fatalf("CreateBuffer input: %v", err)
			}
			outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
				Size:  uint64(len(want) * 4),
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
			if err := pass.Dispatch(uint32(len(want)), 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			ct.submit(t, enc)

			if got := ct.readUint32s(t, outBuf, len(want)); !slices.Equal(got, want) {
				t.Errorf("%s output = %v, want %v", ct.name, got, want)
			}
		})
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
		mod, err := gpu.CompileWGSL(src)
		if err != nil {
			t.Fatalf("gpu.CompileWGSL: %v", err)
		}
		// count=3, base items=[2, 4, 6]
		// id.x=0: cur={bias:1, [2,4,6]} sum=13; saved={bias:11, [102,4,6]} sum=123; newBias=11 -> 147
		// id.x=1: cur={bias:2, [3,5,7]} sum=17; saved={bias:12, [103,5,7]} sum=127; newBias=12 -> 156
		// id.x=2: cur={bias:3, [4,6,8]} sum=21; saved={bias:13, [104,6,8]} sum=131; newBias=13 -> 165
		input := []uint32{3, 2, 4, 6}
		want := []uint32{147, 156, 165}

		forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
			dev := ct.dev
			inBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage,
				Data:  packUint32s(input...),
			})
			if err != nil {
				t.Fatalf("CreateBuffer input: %v", err)
			}
			outBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{
				Usage: gpu.UsageStorage | gpu.UsageCopySrc | gpu.UsageCopyDst,
				Size:  uint64(len(want) * 4),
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
			if err := pass.Dispatch(uint32(len(want)), 1, 1); err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			pass.End()
			ct.submit(t, enc)

			if got := ct.readUint32s(t, outBuf, len(want)); !slices.Equal(got, want) {
				t.Errorf("%s output = %v, want %v", ct.name, got, want)
			}
		})
	})
}

// BenchmarkComputeReduce1M sums a million u32 values on each compute device, timing the dispatch through its readback being ready.
func BenchmarkComputeReduce1M(b *testing.B) {
	benchmarkComputeTargets(b, func(b *testing.B, ct computeTarget) {
		job := newReduceJob(b, ct, 1<<20)
		job.run(b)
		if got := ct.readUint32s(b, job.total, 1)[0]; got != job.want {
			b.Fatalf("sum = %d, want %d", got, job.want)
		}
		b.ResetTimer()
		for b.Loop() {
			job.run(b)
		}
		b.ReportMetric(float64(1<<20)*float64(b.N)/b.Elapsed().Seconds()/1e6, "Melem/s")
	})
}

// BenchmarkComputeRayTriangle intersects 128x128 rays with 256 triangles by brute force, 4M ray-triangle tests, on each compute device.
func BenchmarkComputeRayTriangle(b *testing.B) {
	benchmarkComputeTargets(b, func(b *testing.B, ct computeTarget) {
		job := newRayJob(b, ct, 128, 256)
		job.run(b)
		b.ResetTimer()
		for b.Loop() {
			job.run(b)
		}
		b.ReportMetric(float64(128*128*256)*float64(b.N)/b.Elapsed().Seconds()/1e6, "Mtests/s")
	})
}

func benchmarkComputeTargets(b *testing.B, fn func(b *testing.B, ct computeTarget)) {
	b.Run("software", func(b *testing.B) { fn(b, softwareTarget(b, 1, 1)) })
	b.Run("hardware", func(b *testing.B) {
		ct, ok := computeRendererTarget(b)
		if !ok {
			b.Skip("no hardware GPU that runs compute")
		}
		fn(b, ct)
	})
}
