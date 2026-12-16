package gpu_test

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// rayQueryWGSL casts one ray per invocation through a WGSL ray_query, confirming
// the candidates of non-opaque triangles with an even primitive index as an alpha
// test would, and writes what the committed intersection reports.
const rayQueryWGSL = `
enable wgpu_ray_query;

struct Ray {
	origin: vec4<f32>, // w: t_max
	dir: vec4<f32>,
	mask: u32,
	flags: u32,
	pad0: u32,
	pad1: u32,
}

struct Hit {
	kind: u32,
	t: f32,
	custom: u32,
	instance: u32,
	geometry: u32,
	primitive: u32,
	u: f32,
	v: f32,
	front: u32,
	pad: u32,
	wx: f32,
	wy: f32,
	wz: f32,
	ox: f32,
	oy: f32,
	oz: f32,
}

@group(0) @binding(0) var scene: acceleration_structure;
@group(0) @binding(1) var<storage, read> rays: array<Ray>;
@group(0) @binding(2) var<storage, read_write> hits: array<Hit>;

fn cast(q: ptr<function, ray_query>, r: Ray) -> RayIntersection {
	rayQueryInitialize(q, scene, RayDesc(r.flags, r.mask, 0.001, r.origin.w, r.origin.xyz, r.dir.xyz));
	while (rayQueryProceed(q)) {
		let c = rayQueryGetCandidateIntersection(q);
		if (c.kind == RAY_QUERY_INTERSECTION_TRIANGLE && (c.primitive_index & 1u) == 0u) {
			rayQueryConfirmIntersection(q);
		}
	}
	return rayQueryGetCommittedIntersection(q);
}

@compute @workgroup_size(64)
fn trace(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i >= arrayLength(&rays)) {
		return;
	}
	let r = rays[i];
	var q: ray_query;
	let h = cast(&q, r);
	var o: Hit;
	o.kind = h.kind;
	if (h.kind != RAY_QUERY_INTERSECTION_NONE) {
		o.t = h.t;
		o.custom = h.instance_custom_data;
		o.instance = h.instance_index;
		o.geometry = h.geometry_index;
		o.primitive = h.primitive_index;
		o.u = h.barycentrics.x;
		o.v = h.barycentrics.y;
		o.front = select(0u, 1u, h.front_face);
		let p = r.origin.xyz + r.dir.xyz * h.t;
		let local = h.world_to_object * vec4<f32>(p, 1.0);
		let world = h.object_to_world * vec4<f32>(local, 1.0);
		o.wx = world.x;
		o.wy = world.y;
		o.wz = world.z;
		o.ox = local.x;
		o.oy = local.y;
		o.oz = local.z;
	}
	hits[i] = o;
}
`

const rayStride, hitStride = 48, 64

type queryHit struct {
	kind, custom, instance, geometry, primitive, front uint32
	t, u, v                                            float32
	world, local                                       [3]float32
}

// rayScene is a small scene of three meshes in four instances on one device.
type rayScene struct {
	ct          computeTarget
	quadVerts   *gpu.Buffer
	quad, mixed *gpu.BLAS
	tlas        *gpu.TLAS
	instances   []gpu.TLASInstance
	rays, hits  *gpu.Buffer
	pipe        *gpu.ComputePipeline
	group       *gpu.BindGroup
	count       int
}

// translate returns a 3x4 affine transform that scales by s, rotates by angle about z and then moves to (x, y, z).
func translate(s, angle, x, y, z float32) [3][4]float32 {
	c, sn := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	return [3][4]float32{
		{s * c, -s * sn, 0, x},
		{s * sn, s * c, 0, y},
		{0, 0, s, z},
	}
}

func newRayScene(t testing.TB, ct computeTarget, rays []float32, raysU []uint32) *rayScene {
	t.Helper()
	dev := ct.dev
	if !dev.SupportsRayQuery() {
		t.Skipf("%s does not support ray queries", ct.name)
	}
	sc := &rayScene{ct: ct}
	var err error
	// A unit quad of two indexed triangles in the z = 0 plane.
	sc.quadVerts, err = dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex | gpu.UsageCopyDst, Data: packFloat32s(
		-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0,
	)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	quadIdx, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageIndex, Data: packUint16s(0, 1, 2, 0, 2, 3)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	sc.quad, err = dev.CreateBLAS(nil, gpu.BLASDesc{Label: "quad", Flags: gpu.AccelBuildAllowUpdate, Geometries: []gpu.BLASTriangleGeometry{{
		VertexBuffer: sc.quadVerts, VertexCount: 4, IndexBuffer: quadIdx, IndexCount: 6, IndexFormat: gpu.IndexUint16, Flags: gpu.AccelGeometryOpaque,
	}}})
	if err != nil {
		t.Fatalf("CreateBLAS quad: %v", err)
	}
	// Two non-opaque triangles side by side at z = 0 (float4 positions), in front of one opaque triangle at z = 1 (float3 positions in a 24-byte stride, indexed by u32).
	alpha, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(
		-1, -1, 0, 1, 0, -1, 0, 1, -1, 1, 0, 1,
		0, -1, 0, 1, 1, -1, 0, 1, 1, 1, 0, 1,
	)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	back, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(
		9, 9, 9, 9, 9, 9,
		-1.5, -1.5, 1, 0, 0, 0,
		1.5, -1.5, 1, 0, 0, 0,
		0, 1.5, 1, 0, 0, 0,
	)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	backIdx, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageIndex, Data: packUint32s(1, 2, 3)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	sc.mixed, err = dev.CreateBLAS(nil, gpu.BLASDesc{Label: "mixed", Geometries: []gpu.BLASTriangleGeometry{
		{VertexBuffer: alpha, VertexCount: 6, VertexFormat: gpu.VertexFloat32x4},
		{VertexBuffer: back, VertexStride: 24, VertexCount: 4, IndexBuffer: backIdx, IndexCount: 3, IndexFormat: gpu.IndexUint32, Flags: gpu.AccelGeometryOpaque},
	}})
	if err != nil {
		t.Fatalf("CreateBLAS mixed: %v", err)
	}
	sc.instances = []gpu.TLASInstance{
		{BLAS: sc.quad, Transform: translate(1, 0, 0, 0, 5), CustomIndex: 7, Mask: 0x01},
		{BLAS: sc.quad, Transform: translate(0.5, math.Pi/2, 3, 0, 6), CustomIndex: 11, Mask: 0x02, Flags: gpu.AccelInstanceTriangleCullDisable},
		{BLAS: sc.mixed, Transform: translate(1, 0, -3, 0, 4), CustomIndex: 0xABCDEF, Mask: 0x04},
		{BLAS: sc.quad, Transform: translate(1.5, 0.3, 0, 3, 8), CustomIndex: 3, Mask: 0x01, Flags: gpu.AccelInstanceTriangleFrontFaceCCW},
		// Mirrored in x: a transform of negative determinant, which leaves facing as the object space has it.
		{BLAS: sc.quad, Transform: [3][4]float32{{-0.7, 0, 0, 3}, {0, 0.7, 0, 3.2}, {0, 0, 0.7, 7}}, CustomIndex: 5, Mask: 0x02},
	}
	sc.tlas, err = dev.CreateTLAS(nil, gpu.TLASDesc{Label: "scene", Flags: gpu.AccelBuildAllowUpdate, MaxInstances: uint32(len(sc.instances))})
	if err != nil {
		t.Fatalf("CreateTLAS: %v", err)
	}
	enc := dev.BeginEncoder()
	for _, b := range []*gpu.BLAS{sc.quad, sc.mixed} {
		if err := enc.BuildBLAS(b); err != nil {
			t.Fatalf("BuildBLAS: %v", err)
		}
	}
	if err := enc.BuildTLAS(sc.tlas, sc.instances); err != nil {
		t.Fatalf("BuildTLAS: %v", err)
	}
	ct.submit(t, enc)

	sc.count = len(raysU) / 2
	data := make([]byte, sc.count*rayStride)
	for i := range sc.count {
		for k := range 8 {
			binary.LittleEndian.PutUint32(data[i*rayStride+k*4:], math.Float32bits(rays[i*8+k]))
		}
		binary.LittleEndian.PutUint32(data[i*rayStride+32:], raysU[i*2])
		binary.LittleEndian.PutUint32(data[i*rayStride+36:], raysU[i*2+1])
	}
	sc.rays, err = dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage, Data: data})
	if err != nil {
		t.Fatalf("CreateBuffer rays: %v", err)
	}
	sc.hits, err = dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: uint64(sc.count * hitStride)})
	if err != nil {
		t.Fatalf("CreateBuffer hits: %v", err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingAccelerationStructure},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	sc.group, err = dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Binding: 0, TLAS: sc.tlas}, {Binding: 1, Buffer: sc.rays}, {Binding: 2, Buffer: sc.hits}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	sc.pipe, err = dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(rayQueryWGSL), EntryPoint: "trace"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	return sc
}

func (sc *rayScene) trace(t testing.TB) []queryHit {
	t.Helper()
	enc := sc.ct.dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(sc.pipe)
	pass.SetBindGroup(0, sc.group)
	pass.Dispatch(uint32((sc.count+63)/64), 1, 1)
	pass.End()
	sc.ct.submit(t, enc)
	raw := sc.ct.readBytes(t, sc.hits, 0, uint64(sc.count*hitStride))
	out := make([]queryHit, sc.count)
	for i := range out {
		w := func(k int) uint32 { return binary.LittleEndian.Uint32(raw[i*hitStride+k*4:]) }
		f := func(k int) float32 { return math.Float32frombits(w(k)) }
		out[i] = queryHit{
			kind: w(0), t: f(1), custom: w(2), instance: w(3), geometry: w(4), primitive: w(5), u: f(6), v: f(7), front: w(8),
			world: [3]float32{f(10), f(11), f(12)}, local: [3]float32{f(13), f(14), f(15)},
		}
	}
	return out
}

// testRays returns a grid of rays toward +z and back toward -z across the scene, with each grid point's mask and flags varied.
func testRays() ([]float32, []uint32) {
	masks := []uint32{0xFF, 0x01, 0x06, 0x04}
	flags := []uint32{0, 0x10, 0x20, 0x01, 0x02 | 0x80, 0x40, 0x04, 0x100}
	var rays []float32
	var ints []uint32
	i := 0
	for y := range 24 {
		for x := range 40 {
			// Positions off the quads' diagonals and edges, so each backend's watertight test picks the same triangle.
			px := -4.6 + float32(x)*0.237 + 0.0131
			py := -1.7 + float32(y)*0.29 + 0.0077
			for dir := range 2 {
				oz, dz := float32(-1), float32(1)
				if dir == 1 {
					oz, dz = 12, -1
				}
				dx := 0.02 * float32(i%5-2)
				rays = append(rays, px, py, oz, 100, dx, 0.01*float32(i%3-1), dz, 0)
				ints = append(ints, masks[i%len(masks)], flags[(i/len(masks))%len(flags)])
				i++
			}
		}
	}
	return rays, ints
}

func TestRayQueryMatchesSoftware(t *testing.T) {
	rays, ints := testRays()
	soft := newRayScene(t, softwareTarget(t, 1, 1), rays, ints)
	want := soft.trace(t)
	checkRaySceneHits(t, want, ints)

	ct, ok := hardwareTarget(t, 1, 1)
	if !ok || !ct.dev.SupportsRayQuery() {
		t.Skip("no hardware GPU that runs ray queries")
	}
	hw := newRayScene(t, ct, rays, ints)
	compareRayHits(t, ct.name, hw.trace(t), want, ints)

	// Move the quad's vertices and the instances, refit both levels, and trace again.
	moved := packFloat32s(-1.2, -0.8, 0.3, 0.9, -1.1, 0, 1.1, 1.2, -0.2, -0.8, 0.9, 0.1)
	for _, sc := range []*rayScene{soft, hw} {
		sc.ct.dev.WriteBuffer(sc.quadVerts, 0, moved)
		insts := append([]gpu.TLASInstance(nil), sc.instances...)
		insts[0].Transform = translate(1.2, 0.2, 0.3, -0.2, 5.5)
		insts[2].Transform = translate(0.8, -0.4, -2.6, 0.3, 4.2)
		enc := sc.ct.dev.BeginEncoder()
		if err := enc.RefitBLAS(sc.quad); err != nil {
			t.Fatalf("RefitBLAS: %v", err)
		}
		if err := enc.RefitTLAS(sc.tlas, insts); err != nil {
			t.Fatalf("RefitTLAS: %v", err)
		}
		sc.ct.submit(t, enc)
	}
	refit := soft.trace(t)
	changed := 0
	for i := range refit {
		if refit[i].kind != want[i].kind || math.Abs(float64(refit[i].t-want[i].t)) > 1e-3 {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("refitting changed no hit on the software device")
	}
	compareRayHits(t, ct.name+" after refit", hw.trace(t), refit, ints)

	// Swap an instance's BLAS while keeping the same unique BLAS set and instance count:
	// Metal must rebuild rather than refit in place with a changed accelerationStructureIndex.
	for _, sc := range []*rayScene{soft, hw} {
		swapped := append([]gpu.TLASInstance(nil), sc.instances...)
		swapped[1].BLAS = sc.mixed
		enc := sc.ct.dev.BeginEncoder()
		if err := enc.RefitTLAS(sc.tlas, swapped); err != nil {
			t.Fatalf("RefitTLAS(swapped BLAS): %v", err)
		}
		sc.ct.submit(t, enc)
	}
	compareRayHits(t, ct.name+" after BLAS swap", hw.trace(t), soft.trace(t), ints)
}

// checkRaySceneHits holds the software device to hits worked out by hand.
func checkRaySceneHits(t *testing.T, hits []queryHit, ints []uint32) {
	t.Helper()
	counts := map[uint32]int{}
	for _, h := range hits {
		if h.kind == 1 {
			counts[h.custom]++
		}
	}
	for _, custom := range []uint32{7, 11, 0xABCDEF, 3, 5} {
		if counts[custom] == 0 {
			t.Errorf("no ray hit the instance of custom index %#x; hits per instance: %v", custom, counts)
		}
	}
	// The first ray of the grid's middle row toward +z at x near 0: find one that hits the quad at z = 5 head on.
	found := false
	for i, h := range hits {
		if h.kind == 1 && h.custom == 7 && ints[i*2+1] == 0 {
			found = true
			if h.instance != 0 || h.geometry != 0 || h.primitive > 1 {
				t.Errorf("hit %d on the first quad = %+v", i, h)
			}
			if math.Abs(float64(h.local[2])) > 1e-4 {
				t.Errorf("hit %d lies at z %v in the quad's space, want 0", i, h.local[2])
			}
		}
	}
	if !found {
		t.Error("no unflagged ray hit the first quad")
	}
}

func compareRayHits(t *testing.T, name string, got, want []queryHit, ints []uint32) {
	t.Helper()
	near := func(a, b, tol float32) bool {
		return math.Abs(float64(a-b)) <= float64(tol)*max(1, math.Abs(float64(b)))
	}
	bad := 0
	for i := range want {
		g, w := got[i], want[i]
		ok := g.kind == w.kind
		// A ray that accepts any hit may end on any triangle it crosses.
		if ok && w.kind != 0 && ints[i*2+1]&0x04 == 0 {
			ok = g.custom == w.custom && g.instance == w.instance && g.geometry == w.geometry && g.primitive == w.primitive &&
				g.front == w.front && near(g.t, w.t, 1e-4) && near(g.u, w.u, 1e-4) && near(g.v, w.v, 1e-4)
			for k := range 3 {
				ok = ok && near(g.world[k], w.world[k], 1e-4) && near(g.local[k], w.local[k], 1e-4)
			}
		}
		if !ok {
			if bad < 10 {
				t.Errorf("%s ray %d (mask %#x, flags %#x): got %+v, want %+v", name, i, ints[i*2], ints[i*2+1], g, w)
			}
			bad++
		}
	}
	if bad > 0 {
		t.Errorf("%s: %d of %d rays differ from the software device", name, bad, len(want))
	}
}

func TestRayQueryHardwareFlag(t *testing.T) {
	ct, ok := hardwareTarget(t, 1, 1)
	if !ok {
		t.Skip("no hardware GPU that runs compute")
	}
	caps := ct.dev.Capabilities()
	t.Logf("host GPU %q (%s): RayQuery=%v RayQueryHardware=%v", caps.Adapter.Description, caps.Adapter.API, caps.Features.RayQuery, caps.Features.RayQueryHardware)
	if caps.Features.RayQuery != ct.dev.SupportsRayQuery() {
		t.Fatalf("Features.RayQuery (%v) != SupportsRayQuery() (%v)", caps.Features.RayQuery, ct.dev.SupportsRayQuery())
	}
	if caps.Features.RayQueryHardware != ct.dev.SupportsHardwareRayQuery() {
		t.Fatalf("Features.RayQueryHardware (%v) != SupportsHardwareRayQuery() (%v)", caps.Features.RayQueryHardware, ct.dev.SupportsHardwareRayQuery())
	}
	if caps.Features.RayQueryHardware && !caps.Features.RayQuery {
		t.Fatal("Features.RayQueryHardware is true while Features.RayQuery is false")
	}
}

func TestRayQueryUnsupportedDevice(t *testing.T) {
	ct, ok := hardwareTarget(t, 1, 1)
	if !ok {
		t.Skip("no hardware GPU that runs compute")
	}
	if ct.dev.SupportsRayQuery() {
		t.Skip("the hardware GPU runs ray queries")
	}
	if ct.dev.Capabilities().Features.RayQuery {
		t.Fatal("Features.RayQuery is true where SupportsRayQuery is false")
	}
	if ct.dev.SupportsHardwareRayQuery() || ct.dev.Capabilities().Features.RayQueryHardware {
		t.Fatal("RayQueryHardware is true where SupportsRayQuery is false")
	}
	_, err := ct.dev.CreateTLAS(nil, gpu.TLASDesc{MaxInstances: 1})
	if !errors.Is(err, gpu.ErrUnsupported) {
		t.Fatalf("CreateTLAS error = %v, want ErrUnsupported", err)
	}
	_, err = ct.dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(rayQueryWGSL), EntryPoint: "trace"}})
	if !errors.Is(err, gpu.ErrUnsupported) {
		t.Fatalf("CreateComputePipeline error = %v, want ErrUnsupported", err)
	}
}

func TestRayQueryRenderStageRejected(t *testing.T) {
	soft := softwareTarget(t, 1, 1)
	mod := gpu.MustCompileWGSL(`enable wgpu_ray_query;
@group(0) @binding(0) var scene: acceleration_structure;

@vertex fn vs() -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}

@fragment fn fs_plain() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0);
}

@fragment fn fs_ray() -> @location(0) vec4<f32> {
	var q: ray_query;
	rayQueryInitialize(&q, scene, RayDesc(RAY_FLAG_NONE, 0xFFu, 0.0, 10.0, vec3<f32>(0.0), vec3<f32>(0.0, 0.0, 1.0)));
	rayQueryProceed(&q);
	return vec4<f32>(1.0);
}
`)
	_, err := soft.dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_ray"},
		Targets:  []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
	})
	if !errors.Is(err, gpu.ErrUnsupported) {
		t.Fatalf("CreatePipeline(alternate fragment using ray_query) error = %v, want ErrUnsupported", err)
	}
}
