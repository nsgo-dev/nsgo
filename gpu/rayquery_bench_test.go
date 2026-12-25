package gpu_test

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

// rayBenchQueryWGSL finds each ray's closest hit with a ray query.
const rayBenchQueryWGSL = `
enable wgpu_ray_query;

struct Ray {
	origin: vec4<f32>,
	dir: vec4<f32>,
}

@group(0) @binding(0) var scene: acceleration_structure;
@group(0) @binding(1) var<storage, read> rays: array<Ray>;
@group(0) @binding(2) var<storage, read_write> hits: array<vec2<u32>>;

@compute @workgroup_size(64)
fn trace(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i >= arrayLength(&rays)) {
		return;
	}
	let r = rays[i];
	var q: ray_query;
	rayQueryInitialize(&q, scene, RayDesc(RAY_FLAG_FORCE_OPAQUE, 0xFFu, 0.0, 1e30, r.origin.xyz, r.dir.xyz));
	rayQueryProceed(&q);
	let h = rayQueryGetCommittedIntersection(&q);
	if (h.kind == RAY_QUERY_INTERSECTION_NONE) {
		hits[i] = vec2<u32>(0xFFFFFFFFu, 0u);
	} else {
		hits[i] = vec2<u32>(h.primitive_index, bitcast<u32>(h.t));
	}
}
`

// rayBenchBVHWGSL finds each ray's closest hit by walking a BVH in the shader, as a path tracer does without ray queries: a stack of nodes, slab tests against their boxes and Möller–Trumbore against the triangles of their leaves.
const rayBenchBVHWGSL = `
struct Ray {
	origin: vec4<f32>,
	dir: vec4<f32>,
}

// lo.w holds a leaf's first triangle or an inner node's first child; hi.w a leaf's triangle count, 0 for an inner node.
struct Node {
	lo: vec4<f32>,
	hi: vec4<f32>,
}

@group(0) @binding(0) var<storage, read> nodes: array<Node>;
@group(0) @binding(1) var<storage, read> tris: array<vec4<f32>>;
@group(0) @binding(2) var<storage, read> rays: array<Ray>;
@group(0) @binding(3) var<storage, read_write> hits: array<vec2<u32>>;

fn slab(o: vec3<f32>, inv: vec3<f32>, lo: vec3<f32>, hi: vec3<f32>, tmax: f32) -> f32 {
	let a = (lo - o) * inv;
	let b = (hi - o) * inv;
	let tn = max(max(min(a.x, b.x), min(a.y, b.y)), min(a.z, b.z));
	let tf = min(min(max(a.x, b.x), max(a.y, b.y)), max(a.z, b.z));
	if (tf >= max(tn, 0.0) && tn < tmax) {
		return tn;
	}
	return 1e30;
}

@compute @workgroup_size(64)
fn trace(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	if (i >= arrayLength(&rays)) {
		return;
	}
	let o = rays[i].origin.xyz;
	let d = rays[i].dir.xyz;
	let inv = 1.0 / d;
	var best = 1e30;
	var prim = 0xFFFFFFFFu;
	var stack: array<u32, 64>;
	var sp = 1u;
	stack[0] = 0u;
	while (sp > 0u) {
		sp = sp - 1u;
		let n = nodes[stack[sp]];
		if (slab(o, inv, n.lo.xyz, n.hi.xyz, best) >= 1e30) {
			continue;
		}
		let first = bitcast<u32>(n.lo.w);
		let count = bitcast<u32>(n.hi.w);
		if (count == 0u) {
			stack[sp] = first;
			stack[sp + 1u] = first + 1u;
			sp = sp + 2u;
			continue;
		}
		for (var k = first; k < first + count; k = k + 1u) {
			let v0 = tris[k * 3u].xyz;
			let e1 = tris[k * 3u + 1u].xyz - v0;
			let e2 = tris[k * 3u + 2u].xyz - v0;
			let p = cross(d, e2);
			let det = dot(e1, p);
			if (abs(det) < 1e-12) {
				continue;
			}
			let invDet = 1.0 / det;
			let s = o - v0;
			let u = dot(s, p) * invDet;
			if (u < 0.0 || u > 1.0) {
				continue;
			}
			let q = cross(s, e1);
			let v = dot(d, q) * invDet;
			if (v < 0.0 || u + v > 1.0) {
				continue;
			}
			let t = dot(e2, q) * invDet;
			if (t > 0.0 && t < best) {
				best = t;
				prim = bitcast<u32>(tris[k * 3u].w);
			}
		}
	}
	hits[i] = vec2<u32>(prim, bitcast<u32>(best));
}
`

// benchTerrain returns a side x side grid of quads, two triangles each, over a rolling height field, as positions and u32 indices.
func benchTerrain(side int) ([]float32, []uint32) {
	verts := make([]float32, 0, (side+1)*(side+1)*3)
	for y := 0; y <= side; y++ {
		for x := 0; x <= side; x++ {
			fx, fy := float64(x)/float64(side)*2-1, float64(y)/float64(side)*2-1
			h := 0.15*math.Sin(fx*9)*math.Cos(fy*7) + 0.05*math.Sin(fx*31+fy*23)
			verts = append(verts, float32(fx), float32(h), float32(fy))
		}
	}
	idx := make([]uint32, 0, side*side*6)
	for y := range side {
		for x := range side {
			a := uint32(y*(side+1) + x)
			b, c, d := a+1, a+uint32(side+1), a+uint32(side+2)
			idx = append(idx, a, c, b, b, c, d)
		}
	}
	return verts, idx
}

// benchRays returns n rays from above the terrain in random directions downward, as origin and direction vec4s.
func benchRays(n int) []float32 {
	rng := rand.New(rand.NewPCG(1, 2))
	out := make([]float32, 0, n*8)
	for range n {
		ox, oz := rng.Float64()*1.6-0.8, rng.Float64()*1.6-0.8
		dx, dy, dz := rng.Float64()-0.5, -0.5-rng.Float64(), rng.Float64()-0.5
		l := math.Sqrt(dx*dx + dy*dy + dz*dz)
		out = append(out, float32(ox), 1, float32(oz), 0, float32(dx/l), float32(dy/l), float32(dz/l), 0)
	}
	return out
}

type benchNode struct {
	lo, hi       [3]float32
	first, count uint32
}

// buildBenchBVH builds a binary BVH over the triangles by median splits on the widest axis of their centroids, leaves of up to four, ordering tris to match.
func buildBenchBVH(verts []float32, idx []uint32) ([]benchNode, []uint32) {
	n := len(idx) / 3
	order := make([]uint32, n)
	cent := make([][3]float32, n)
	for i := range n {
		order[i] = uint32(i)
		for k := range 3 {
			v := idx[i*3+k]
			for a := range 3 {
				cent[i][a] += verts[v*3+uint32(a)] / 3
			}
		}
	}
	bounds := func(lo, hi int) ([3]float32, [3]float32) {
		bmin := [3]float32{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}
		bmax := [3]float32{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
		for _, t := range order[lo:hi] {
			for k := range 3 {
				v := idx[t*3+uint32(k)]
				for a := range 3 {
					bmin[a] = min(bmin[a], verts[v*3+uint32(a)])
					bmax[a] = max(bmax[a], verts[v*3+uint32(a)])
				}
			}
		}
		return bmin, bmax
	}
	nodes := []benchNode{{}}
	var build func(node, lo, hi int)
	build = func(node, lo, hi int) {
		nodes[node].lo, nodes[node].hi = bounds(lo, hi)
		if hi-lo <= 4 {
			nodes[node].first, nodes[node].count = uint32(lo), uint32(hi-lo)
			return
		}
		cmin := [3]float32{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}
		cmax := [3]float32{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
		for _, t := range order[lo:hi] {
			for a := range 3 {
				cmin[a], cmax[a] = min(cmin[a], cent[t][a]), max(cmax[a], cent[t][a])
			}
		}
		axis := 0
		for a := 1; a < 3; a++ {
			if cmax[a]-cmin[a] > cmax[axis]-cmin[axis] {
				axis = a
			}
		}
		slices.SortFunc(order[lo:hi], func(a, b uint32) int {
			switch {
			case cent[a][axis] < cent[b][axis]:
				return -1
			case cent[a][axis] > cent[b][axis]:
				return 1
			}
			return 0
		})
		mid := (lo + hi) / 2
		left := len(nodes)
		nodes = append(nodes, benchNode{}, benchNode{})
		nodes[node].first = uint32(left)
		build(left, lo, mid)
		build(left+1, mid, hi)
	}
	build(0, 0, n)
	return nodes, order
}

// rayBenchJob traces the same rays through one of the two kernels on one device.
type rayBenchJob struct {
	ct    computeTarget
	pipe  *gpu.ComputePipeline
	group *gpu.BindGroup
	hits  *gpu.Buffer
	rays  int
}

func storageBuffer(t testing.TB, dev *gpu.Device, data []byte) *gpu.Buffer {
	t.Helper()
	b, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageVertex | gpu.UsageIndex | gpu.UsageCopySrc, Data: data})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	return b
}

func newRayBenchJob(t testing.TB, ct computeTarget, query bool, side, rays int) *rayBenchJob {
	t.Helper()
	dev := ct.dev
	verts, idx := benchTerrain(side)
	j := &rayBenchJob{ct: ct, rays: rays}
	rayBuf := storageBuffer(t, dev, packFloat32s(benchRays(rays)...))
	var err error
	j.hits, err = dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: uint64(rays * 8)})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	var entries []gpu.BindGroupLayoutEntry
	var bound []gpu.BindGroupEntry
	src := rayBenchBVHWGSL
	if query {
		src = rayBenchQueryWGSL
		blas, err := dev.CreateBLAS(nil, gpu.BLASDesc{Flags: gpu.AccelBuildPreferFastTrace, Geometries: []gpu.BLASTriangleGeometry{{
			VertexBuffer: storageBuffer(t, dev, packFloat32s(verts...)), VertexCount: uint32(len(verts) / 3),
			IndexBuffer: storageBuffer(t, dev, packUint32s(idx...)), IndexCount: uint32(len(idx)), IndexFormat: gpu.IndexUint32,
			Flags: gpu.AccelGeometryOpaque,
		}}})
		if err != nil {
			t.Fatalf("CreateBLAS: %v", err)
		}
		tlas, err := dev.CreateTLAS(nil, gpu.TLASDesc{Flags: gpu.AccelBuildPreferFastTrace, MaxInstances: 1})
		if err != nil {
			t.Fatalf("CreateTLAS: %v", err)
		}
		enc := dev.BeginEncoder()
		if err := enc.BuildBLAS(blas); err != nil {
			t.Fatalf("BuildBLAS: %v", err)
		}
		if err := enc.BuildTLAS(tlas, []gpu.TLASInstance{{BLAS: blas, Transform: gpu.IdentityTransform(), Mask: 0xFF}}); err != nil {
			t.Fatalf("BuildTLAS: %v", err)
		}
		ct.submit(t, enc)
		entries = []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingAccelerationStructure}}
		bound = []gpu.BindGroupEntry{{Binding: 0, TLAS: tlas}}
	} else {
		nodes, order := buildBenchBVH(verts, idx)
		nodeData := make([]float32, 0, len(nodes)*8)
		for _, n := range nodes {
			nodeData = append(nodeData, n.lo[0], n.lo[1], n.lo[2], math.Float32frombits(n.first), n.hi[0], n.hi[1], n.hi[2], math.Float32frombits(n.count))
		}
		triData := make([]float32, 0, len(order)*12)
		for _, tri := range order {
			for k := range 3 {
				v := idx[tri*3+uint32(k)]
				triData = append(triData, verts[v*3], verts[v*3+1], verts[v*3+2], math.Float32frombits(tri))
			}
		}
		entries = []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
			{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		}
		bound = []gpu.BindGroupEntry{{Binding: 0, Buffer: storageBuffer(t, dev, packFloat32s(nodeData...))}, {Binding: 1, Buffer: storageBuffer(t, dev, packFloat32s(triData...))}}
	}
	n := uint32(len(entries))
	entries = append(entries,
		gpu.BindGroupLayoutEntry{Binding: n, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		gpu.BindGroupLayoutEntry{Binding: n + 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	)
	bound = append(bound, gpu.BindGroupEntry{Binding: n, Buffer: rayBuf}, gpu.BindGroupEntry{Binding: n + 1, Buffer: j.hits})
	layout, err := dev.CreateBindGroupLayout(nil, entries)
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	j.group, err = dev.CreateBindGroup(nil, layout, bound)
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	j.pipe, err = dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Compute: gpu.ShaderStage{Module: gpu.MustCompileWGSL(src), EntryPoint: "trace"},
		Layouts: []*gpu.BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	return j
}

func (j *rayBenchJob) run(t testing.TB) {
	t.Helper()
	enc := j.ct.dev.BeginEncoder()
	pass := enc.BeginComputePass()
	pass.SetPipeline(j.pipe)
	pass.SetBindGroup(0, j.group)
	pass.Dispatch(uint32((j.rays+63)/64), 1, 1)
	pass.End()
	j.ct.submit(t, enc)
}

// read returns each ray's hit triangle, ^0 for a miss, and distance.
func (j *rayBenchJob) read(t testing.TB) ([]uint32, []float32) {
	raw := j.ct.readBytes(t, j.hits, 0, uint64(j.rays*8))
	prims, ts := make([]uint32, j.rays), make([]float32, j.rays)
	for i := range j.rays {
		prims[i] = binary.LittleEndian.Uint32(raw[i*8:])
		ts[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*8+4:]))
	}
	return prims, ts
}

// TestRayQueryBenchSceneAgrees holds the benchmark's two kernels to the same hits, so their timings compare the same work.
func TestRayQueryBenchSceneAgrees(t *testing.T) {
	forEachComputeTarget(t, 1, 1, func(t *testing.T, ct computeTarget) {
		if !ct.dev.SupportsRayQuery() {
			t.Skipf("%s does not support ray queries", ct.name)
		}
		rays := 4096
		if ct.name == "software" {
			rays = 256
		}
		q := newRayBenchJob(t, ct, true, 64, rays)
		w := newRayBenchJob(t, ct, false, 64, rays)
		q.run(t)
		w.run(t)
		qp, qt := q.read(t)
		wp, wt := w.read(t)
		hit, differ := 0, 0
		for i := range rays {
			if qp[i] != ^uint32(0) {
				hit++
			}
			if qp[i] != wp[i] && math.Abs(float64(qt[i]-wt[i])) > 1e-4 {
				differ++
			}
		}
		if hit < rays/2 {
			t.Errorf("%d of %d rays hit the terrain, want most", hit, rays)
		}
		// A ray through a shared edge may report either triangle.
		if differ > rays/200 {
			t.Errorf("%d of %d rays differ between the ray query and the shader's BVH", differ, rays)
		}
	})
}

// BenchmarkRayQuery traces random rays against a 131,072-triangle terrain: with ray queries, and with a BVH the shader walks itself, on the software device (16,384 rays) and on the hardware GPU (1,048,576 rays), timing the dispatch through its completion.
func BenchmarkRayQuery(b *testing.B) {
	for _, kernel := range []struct {
		name  string
		query bool
	}{{"query", true}, {"shader-bvh", false}} {
		b.Run(kernel.name, func(b *testing.B) {
			benchmarkComputeTargets(b, func(b *testing.B, ct computeTarget) {
				if kernel.query && !ct.dev.SupportsRayQuery() {
					b.Skipf("%s does not support ray queries", ct.name)
				}
				rays := 1 << 20
				if ct.name == "software" {
					rays = 1 << 14
				}
				job := newRayBenchJob(b, ct, kernel.query, 256, rays)
				job.run(b)
				b.ResetTimer()
				for b.Loop() {
					job.run(b)
				}
				b.ReportMetric(float64(rays)*float64(b.N)/b.Elapsed().Seconds()/1e6, "Mrays/s")
			})
		})
	}
}
