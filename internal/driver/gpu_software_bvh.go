package driver

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
)

const (
	bvhMaxLeafTriangles = 4
	bvhMaxLeafInstances = 2
	bvhSAHBins          = 12
	bvhTraversalCost    = 0.5
	bvhMaxSAHDepth      = 40
	bvhMaxDepth         = 64
)

type bvhAABB struct {
	min [3]float32
	max [3]float32
}

func emptyAABB() bvhAABB {
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	return bvhAABB{
		min: [3]float32{posInf, posInf, posInf},
		max: [3]float32{negInf, negInf, negInf},
	}
}

func (b bvhAABB) valid() bool {
	return b.min[0] <= b.max[0] && b.min[1] <= b.max[1] && b.min[2] <= b.max[2]
}

func (b *bvhAABB) growPoint(p [3]float32) {
	if !isFinite3(p) {
		return
	}
	for i := range 3 {
		if p[i] < b.min[i] {
			b.min[i] = p[i]
		}
		if p[i] > b.max[i] {
			b.max[i] = p[i]
		}
	}
}

func (b *bvhAABB) growAABB(other bvhAABB) {
	if !other.valid() {
		return
	}
	for i := range 3 {
		if other.min[i] < b.min[i] {
			b.min[i] = other.min[i]
		}
		if other.max[i] > b.max[i] {
			b.max[i] = other.max[i]
		}
	}
}

func unionAABB(a, b bvhAABB) bvhAABB {
	out := a
	out.growAABB(b)
	return out
}

func (b bvhAABB) centroid() [3]float32 {
	if !b.valid() {
		return [3]float32{}
	}
	return [3]float32{
		float32(0.5 * (float64(b.min[0]) + float64(b.max[0]))),
		float32(0.5 * (float64(b.min[1]) + float64(b.max[1]))),
		float32(0.5 * (float64(b.min[2]) + float64(b.max[2]))),
	}
}

func (b bvhAABB) surfaceArea() float64 {
	if !b.valid() {
		return 0
	}
	dx := float64(b.max[0]) - float64(b.min[0])
	dy := float64(b.max[1]) - float64(b.min[1])
	dz := float64(b.max[2]) - float64(b.min[2])
	return 2.0 * (dx*dy + dy*dz + dz*dx)
}

func (b bvhAABB) intersect64(orig, invDir [3]float64, tMin, tMax float64) (float64, bool) {
	if !b.valid() {
		return 0, false
	}
	lo, hi := tMin, tMax
	for axis := range 3 {
		inv := invDir[axis]
		bMin := float64(b.min[axis])
		bMax := float64(b.max[axis])
		if math.IsInf(inv, 0) {
			if orig[axis] < bMin || orig[axis] > bMax {
				return 0, false
			}
			continue
		}
		t0 := (bMin - orig[axis]) * inv
		t1 := (bMax - orig[axis]) * inv
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		// Conservative slab rounding margin (Ize 2013) so rays grazing an AABB
		// face or hitting right at tMin == tMax are never falsely culled.
		if !math.IsInf(t0, 0) {
			t0 -= 1e-12 * (1.0 + math.Abs(t0))
		}
		if !math.IsInf(t1, 0) {
			t1 += 1e-12 * (1.0 + math.Abs(t1))
		}
		if t0 > lo {
			lo = t0
		}
		if t1 < hi {
			hi = t1
		}
		if math.IsNaN(lo) || math.IsNaN(hi) || hi < lo {
			return 0, false
		}
	}
	return lo, true
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFinite3_64(v [3]float64) bool {
	return isFinite64(v[0]) && isFinite64(v[1]) && isFinite64(v[2])
}

func isFinite32(v float32) bool {
	return isFinite64(float64(v))
}

func isFinite3(v [3]float32) bool {
	return isFinite32(v[0]) && isFinite32(v[1]) && isFinite32(v[2])
}

func isFiniteMat3x4(m [3][4]float32) bool {
	for r := range 3 {
		for c := range 4 {
			if !isFinite32(m[r][c]) {
				return false
			}
		}
	}
	return true
}

func roundDown32(v float64) float32 {
	if v <= -math.MaxFloat32 {
		return -math.MaxFloat32
	}
	if v >= math.MaxFloat32 {
		return math.MaxFloat32
	}
	f := float32(v)
	if float64(f) > v {
		f = math.Nextafter32(f, float32(math.Inf(-1)))
	}
	return f
}

func roundUp32(v float64) float32 {
	if v >= math.MaxFloat32 {
		return math.MaxFloat32
	}
	if v <= -math.MaxFloat32 {
		return -math.MaxFloat32
	}
	f := float32(v)
	if float64(f) < v {
		f = math.Nextafter32(f, float32(math.Inf(1)))
	}
	return f
}

func transformAABB3x4(m [3][4]float32, box bvhAABB) bvhAABB {
	if !box.valid() {
		return emptyAABB()
	}
	min64 := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	max64 := [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	xs := [2]float64{float64(box.min[0]), float64(box.max[0])}
	ys := [2]float64{float64(box.min[1]), float64(box.max[1])}
	zs := [2]float64{float64(box.min[2]), float64(box.max[2])}
	for _, x := range xs {
		for _, y := range ys {
			for _, z := range zs {
				p := [3]float64{
					float64(m[0][0])*x + float64(m[0][1])*y + float64(m[0][2])*z + float64(m[0][3]),
					float64(m[1][0])*x + float64(m[1][1])*y + float64(m[1][2])*z + float64(m[1][3]),
					float64(m[2][0])*x + float64(m[2][1])*y + float64(m[2][2])*z + float64(m[2][3]),
				}
				if !isFinite3_64(p) {
					continue
				}
				for i := range 3 {
					if p[i] < min64[i] {
						min64[i] = p[i]
					}
					if p[i] > max64[i] {
						max64[i] = p[i]
					}
				}
			}
		}
	}
	if min64[0] > max64[0] || min64[1] > max64[1] || min64[2] > max64[2] {
		return emptyAABB()
	}
	return bvhAABB{
		min: [3]float32{roundDown32(min64[0]), roundDown32(min64[1]), roundDown32(min64[2])},
		max: [3]float32{roundUp32(max64[0]), roundUp32(max64[1]), roundUp32(max64[2])},
	}
}

func invertAffine3x4(m [3][4]float32) (inv64 [3][4]float64, inv32 [3][4]float32, det float64, singular bool) {
	a00, a01, a02 := float64(m[0][0]), float64(m[0][1]), float64(m[0][2])
	a10, a11, a12 := float64(m[1][0]), float64(m[1][1]), float64(m[1][2])
	a20, a21, a22 := float64(m[2][0]), float64(m[2][1]), float64(m[2][2])

	c00 := a11*a22 - a12*a21
	c01 := -(a10*a22 - a12*a20)
	c02 := a10*a21 - a11*a20
	det = a00*c00 + a01*c01 + a02*c02
	if math.Abs(det) < 1e-30 || math.IsNaN(det) || math.IsInf(det, 0) {
		return inv64, inv32, 0, true
	}
	invDet := 1.0 / det
	inv64[0][0] = c00 * invDet
	inv64[0][1] = -(a01*a22 - a02*a21) * invDet
	inv64[0][2] = (a01*a12 - a02*a11) * invDet
	inv64[1][0] = c01 * invDet
	inv64[1][1] = (a00*a22 - a02*a20) * invDet
	inv64[1][2] = -(a00*a12 - a02*a10) * invDet
	inv64[2][0] = c02 * invDet
	inv64[2][1] = -(a00*a21 - a01*a20) * invDet
	inv64[2][2] = (a00*a11 - a01*a10) * invDet

	t0, t1, t2 := float64(m[0][3]), float64(m[1][3]), float64(m[2][3])
	inv64[0][3] = -(inv64[0][0]*t0 + inv64[0][1]*t1 + inv64[0][2]*t2)
	inv64[1][3] = -(inv64[1][0]*t0 + inv64[1][1]*t1 + inv64[1][2]*t2)
	inv64[2][3] = -(inv64[2][0]*t0 + inv64[2][1]*t1 + inv64[2][2]*t2)

	for r := range 3 {
		for c := range 4 {
			if !isFinite64(inv64[r][c]) {
				return [3][4]float64{}, [3][4]float32{}, 0, true
			}
			inv32[r][c] = float32(inv64[r][c])
		}
	}
	return inv64, inv32, det, false
}

type bvhNode struct {
	bounds    bvhAABB
	leftFirst uint32
	primCount uint32
}

type softBVHTriangle struct {
	v0, v1, v2 [3]float32
	geomIndex  uint32
	primIndex  uint32
	opaque     bool
}

func (t softBVHTriangle) bounds() bvhAABB {
	if !isFinite3(t.v0) || !isFinite3(t.v1) || !isFinite3(t.v2) {
		return emptyAABB()
	}
	b := emptyAABB()
	b.growPoint(t.v0)
	b.growPoint(t.v1)
	b.growPoint(t.v2)
	return b
}

type softBLAS struct {
	desc        GPUBLASDesc
	built       bool
	geometries  []GPUBLASTriangleGeometry
	triangles   []softBVHTriangle
	nodes       []bvhNode
	primIndices []uint32
}

type softTLASInstance struct {
	desc            GPUTLASInstance
	worldToObject64 [3][4]float64
	worldToObject32 [3][4]float32
	singular        bool
	bounds          bvhAABB
}

type softTLAS struct {
	desc        GPUTLASDesc
	built       bool
	instances   []softTLASInstance
	nodes       []bvhNode
	primIndices []uint32
}

// buildBVH constructs a flat-array binary BVH over primBounds using binned SAH
// (or midpoint splitting when GPUAccelBuildPreferFastBuild is set).
func buildBVH(primBounds []bvhAABB, flags GPUAccelBuildFlags, maxLeaf int) ([]bvhNode, []uint32) {
	n := len(primBounds)
	if n == 0 {
		return nil, nil
	}
	if maxLeaf < 1 {
		maxLeaf = 1
	}
	centroids := make([][3]float32, n)
	indices := make([]uint32, n)
	for i := range n {
		centroids[i] = primBounds[i].centroid()
		indices[i] = uint32(i)
	}
	nodes := make([]bvhNode, 1, 2*n)
	nodes[0] = bvhNode{leftFirst: 0, primCount: uint32(n)}
	fastBuild := flags&GPUAccelBuildPreferFastBuild != 0

	var subdivide func(nodeIdx uint32, depth int)
	subdivide = func(nodeIdx uint32, depth int) {
		first := nodes[nodeIdx].leftFirst
		count := nodes[nodeIdx].primCount

		bounds := emptyAABB()
		cBounds := emptyAABB()
		for i := range count {
			idx := indices[first+i]
			if !primBounds[idx].valid() {
				continue
			}
			bounds.growAABB(primBounds[idx])
			cBounds.growPoint(centroids[idx])
		}
		nodes[nodeIdx].bounds = bounds
		if int(count) <= maxLeaf || !bounds.valid() || depth >= bvhMaxDepth {
			return
		}

		bestAxis := -1
		var splitPos float32
		if depth < bvhMaxSAHDepth {
			if fastBuild {
				bestAxis, splitPos = chooseMidpointSplit(cBounds)
			} else {
				var bestCost float64
				bestAxis, splitPos, bestCost = chooseSAHSplit(bounds, cBounds, indices[first:first+count], primBounds, centroids)
				if bestAxis >= 0 && bestCost >= float64(count) && int(count) <= maxLeaf*2 {
					return
				}
			}
		}

		var mid uint32
		if bestAxis >= 0 {
			i := first
			j := first + count - 1
			for i <= j {
				if centroids[indices[i]][bestAxis] < splitPos {
					i++
				} else {
					indices[i], indices[j] = indices[j], indices[i]
					if j == 0 {
						break
					}
					j--
				}
			}
			mid = i - first
		}
		if mid == 0 || mid == count {
			// Fallback to deterministic equal-count partition when centroids coincide
			// or depth exceeds bvhMaxSAHDepth.
			mid = count / 2
		}

		leftIdx := uint32(len(nodes))
		nodes = append(nodes,
			bvhNode{leftFirst: first, primCount: mid},
			bvhNode{leftFirst: first + mid, primCount: count - mid},
		)
		nodes[nodeIdx].leftFirst = leftIdx
		nodes[nodeIdx].primCount = 0

		subdivide(leftIdx, depth+1)
		subdivide(leftIdx+1, depth+1)
	}

	subdivide(0, 0)
	return nodes, indices
}

func chooseMidpointSplit(cBounds bvhAABB) (int, float32) {
	if !cBounds.valid() {
		return -1, 0
	}
	bestAxis := -1
	var bestExtent float64
	for axis := range 3 {
		ext := float64(cBounds.max[axis]) - float64(cBounds.min[axis])
		if ext > bestExtent {
			bestExtent = ext
			bestAxis = axis
		}
	}
	if bestAxis < 0 || bestExtent <= 0 {
		return -1, 0
	}
	return bestAxis, float32(0.5 * (float64(cBounds.min[bestAxis]) + float64(cBounds.max[bestAxis])))
}

type sahBin struct {
	bounds bvhAABB
	count  uint32
}

func chooseSAHSplit(nodeBounds, cBounds bvhAABB, prims []uint32, primBounds []bvhAABB, centroids [][3]float32) (int, float32, float64) {
	if !cBounds.valid() {
		return -1, 0, math.Inf(1)
	}
	parentArea := nodeBounds.surfaceArea()
	if parentArea <= 0 {
		return -1, 0, math.Inf(1)
	}
	bestAxis := -1
	var bestSplit float32
	bestCost := math.Inf(1)

	for axis := range 3 {
		cMin := float64(cBounds.min[axis])
		cMax := float64(cBounds.max[axis])
		extent := cMax - cMin
		if extent <= 1e-12 {
			continue
		}
		var bins [bvhSAHBins]sahBin
		for b := range bvhSAHBins {
			bins[b].bounds = emptyAABB()
		}
		scale := float64(bvhSAHBins) / extent
		for _, idx := range prims {
			if !primBounds[idx].valid() {
				continue
			}
			b := int((float64(centroids[idx][axis]) - cMin) * scale)
			if b < 0 {
				b = 0
			} else if b >= bvhSAHBins {
				b = bvhSAHBins - 1
			}
			bins[b].count++
			bins[b].bounds.growAABB(primBounds[idx])
		}

		var leftArea [bvhSAHBins - 1]float64
		var leftCount [bvhSAHBins - 1]uint32
		leftBox := emptyAABB()
		var lSum uint32
		for i := range bvhSAHBins - 1 {
			lSum += bins[i].count
			leftBox.growAABB(bins[i].bounds)
			leftCount[i] = lSum
			leftArea[i] = leftBox.surfaceArea()
		}

		rightBox := emptyAABB()
		var rSum uint32
		for i := bvhSAHBins - 2; i >= 0; i-- {
			rSum += bins[i+1].count
			rightBox.growAABB(bins[i+1].bounds)
			if leftCount[i] == 0 || rSum == 0 {
				continue
			}
			cost := bvhTraversalCost + (float64(leftCount[i])*leftArea[i]+float64(rSum)*rightBox.surfaceArea())/parentArea
			if cost < bestCost {
				bestCost = cost
				bestAxis = axis
				bestSplit = float32(cMin + extent*float64(i+1)/float64(bvhSAHBins))
			}
		}
	}
	return bestAxis, bestSplit, bestCost
}

// refitBVH updates every node's AABB bottom-up in O(N) without changing topology.
// Because buildBVH always allocates children after their parent, walking nodes
// in reverse index order visits children before their parent.
func refitBVH(nodes []bvhNode, primIndices []uint32, primBounds []bvhAABB) {
	for i := len(nodes) - 1; i >= 0; i-- {
		n := &nodes[i]
		if n.primCount > 0 {
			box := emptyAABB()
			for j := range n.primCount {
				box.growAABB(primBounds[primIndices[n.leftFirst+j]])
			}
			n.bounds = box
		} else {
			n.bounds = unionAABB(nodes[n.leftFirst].bounds, nodes[n.leftFirst+1].bounds)
		}
	}
}

func (d *GPUSoftwareDevice) readBLASTriangles(geoms []GPUBLASTriangleGeometry) ([]softBVHTriangle, error) {
	totalTris := 0
	for gi, g := range geoms {
		if g.IndexBuffer != 0 {
			if g.IndexCount == 0 || g.IndexCount%3 != 0 {
				return nil, fmt.Errorf("gpu: BLAS geometry %d index count %d must be a positive multiple of 3", gi, g.IndexCount)
			}
			totalTris += int(g.IndexCount / 3)
		} else {
			if g.VertexCount == 0 || g.VertexCount%3 != 0 {
				return nil, fmt.Errorf("gpu: BLAS geometry %d vertex count %d must be a positive multiple of 3", gi, g.VertexCount)
			}
			totalTris += int(g.VertexCount / 3)
		}
	}
	tris := make([]softBVHTriangle, 0, totalTris)
	for gi, g := range geoms {
		vb, ok := d.buffers[g.VertexBuffer]
		if !ok {
			return nil, fmt.Errorf("gpu: BLAS geometry %d references unknown vertex buffer %d", gi, g.VertexBuffer)
		}
		if vb.desc.Usage&(GPUBufferVertex|GPUBufferStorage) == 0 {
			return nil, fmt.Errorf("gpu: BLAS geometry %d vertex buffer %d lacks vertex or storage usage", gi, g.VertexBuffer)
		}
		vfmt := g.VertexFormat
		if vfmt == 0 {
			vfmt = GPUVertexFloat32x3
		}
		var components int
		switch vfmt {
		case GPUVertexFloat32x2:
			components = 2
		case GPUVertexFloat32x3:
			components = 3
		case GPUVertexFloat32x4:
			components = 4
		default:
			return nil, fmt.Errorf("gpu: BLAS geometry %d unsupported vertex position format %d", gi, vfmt)
		}
		elemSize := vfmt.ByteSize()
		stride := g.VertexStride
		if stride == 0 {
			stride = elemSize
		}
		if stride < elemSize || stride%4 != 0 {
			return nil, fmt.Errorf("gpu: BLAS geometry %d invalid vertex stride %d for format size %d", gi, stride, elemSize)
		}
		if g.VertexCount == 0 || g.VertexOffset%4 != 0 || g.VertexOffset > uint64(len(vb.data)) {
			return nil, fmt.Errorf("gpu: BLAS geometry %d vertex buffer offset or count out of range", gi)
		}
		avail := uint64(len(vb.data)) - g.VertexOffset
		if elemSize > avail || (g.VertexCount > 1 && uint64(g.VertexCount-1) > (avail-elemSize)/stride) {
			return nil, fmt.Errorf("gpu: BLAS geometry %d vertex buffer range out of bounds", gi)
		}

		readPos := func(idx uint32) [3]float32 {
			off := g.VertexOffset + uint64(idx)*stride
			x := math.Float32frombits(binary.LittleEndian.Uint32(vb.data[off:]))
			y := math.Float32frombits(binary.LittleEndian.Uint32(vb.data[off+4:]))
			var z float32
			if components >= 3 {
				z = math.Float32frombits(binary.LittleEndian.Uint32(vb.data[off+8:]))
			}
			return [3]float32{x, y, z}
		}

		opaque := g.Flags&GPUAccelGeometryOpaque != 0
		if g.IndexBuffer != 0 {
			ib, ok := d.buffers[g.IndexBuffer]
			if !ok {
				return nil, fmt.Errorf("gpu: BLAS geometry %d references unknown index buffer %d", gi, g.IndexBuffer)
			}
			if ib.desc.Usage&(GPUBufferIndex|GPUBufferStorage) == 0 {
				return nil, fmt.Errorf("gpu: BLAS geometry %d index buffer %d lacks index or storage usage", gi, g.IndexBuffer)
			}
			var idxSize uint64
			switch g.IndexFormat {
			case GPUIndexUint16:
				idxSize = 2
			case GPUIndexUint32:
				idxSize = 4
			default:
				return nil, fmt.Errorf("gpu: BLAS geometry %d unsupported index format %d", gi, g.IndexFormat)
			}
			if g.IndexOffset%idxSize != 0 || g.IndexOffset > uint64(len(ib.data)) {
				return nil, fmt.Errorf("gpu: BLAS geometry %d index buffer offset out of range", gi)
			}
			iAvail := uint64(len(ib.data)) - g.IndexOffset
			if uint64(g.IndexCount) > iAvail/idxSize {
				return nil, fmt.Errorf("gpu: BLAS geometry %d index buffer range out of bounds", gi)
			}
			readIdx := func(n uint32) uint32 {
				off := g.IndexOffset + uint64(n)*idxSize
				if g.IndexFormat == GPUIndexUint16 {
					return uint32(binary.LittleEndian.Uint16(ib.data[off:]))
				}
				return binary.LittleEndian.Uint32(ib.data[off:])
			}
			triCount := g.IndexCount / 3
			for t := range triCount {
				i0 := readIdx(t * 3)
				i1 := readIdx(t*3 + 1)
				i2 := readIdx(t*3 + 2)
				if i0 >= g.VertexCount || i1 >= g.VertexCount || i2 >= g.VertexCount {
					return nil, fmt.Errorf("gpu: BLAS geometry %d triangle %d index (%d,%d,%d) exceeds vertex count %d", gi, t, i0, i1, i2, g.VertexCount)
				}
				tris = append(tris, softBVHTriangle{
					v0:        readPos(i0),
					v1:        readPos(i1),
					v2:        readPos(i2),
					geomIndex: uint32(gi),
					primIndex: t,
					opaque:    opaque,
				})
			}
		} else {
			triCount := g.VertexCount / 3
			for t := range triCount {
				tris = append(tris, softBVHTriangle{
					v0:        readPos(t * 3),
					v1:        readPos(t*3 + 1),
					v2:        readPos(t*3 + 2),
					geomIndex: uint32(gi),
					primIndex: t,
					opaque:    opaque,
				})
			}
		}
	}
	return tris, nil
}

func (d *GPUSoftwareDevice) execAccelOp(op GPUAccelOp) error {
	switch op.Kind {
	case GPUAccelBuildBLAS:
		b, ok := d.blases[op.ID]
		if !ok {
			return fmt.Errorf("gpu: unknown BLAS %d", op.ID)
		}
		geoms := op.Geometries
		if len(geoms) == 0 {
			geoms = b.desc.Geometries
		}
		tris, err := d.readBLASTriangles(geoms)
		if err != nil {
			return err
		}
		primBounds := make([]bvhAABB, len(tris))
		for i, tr := range tris {
			primBounds[i] = tr.bounds()
		}
		nodes, indices := buildBVH(primBounds, b.desc.Flags, bvhMaxLeafTriangles)
		b.geometries = slices.Clone(geoms)
		b.triangles = tris
		b.nodes = nodes
		b.primIndices = indices
		b.built = true
		return nil

	case GPUAccelRefitBLAS:
		b, ok := d.blases[op.ID]
		if !ok {
			return fmt.Errorf("gpu: unknown BLAS %d", op.ID)
		}
		if b.desc.Flags&GPUAccelBuildAllowUpdate == 0 {
			return fmt.Errorf("gpu: BLAS %d was not created with AllowUpdate", op.ID)
		}
		if !b.built {
			return fmt.Errorf("gpu: cannot refit BLAS %d before building it", op.ID)
		}
		geoms := op.Geometries
		if len(geoms) == 0 {
			geoms = b.geometries
		}
		tris, err := d.readBLASTriangles(geoms)
		if err != nil {
			return err
		}
		if len(tris) != len(b.triangles) {
			return fmt.Errorf("gpu: BLAS %d refit triangle count %d does not match built count %d", op.ID, len(tris), len(b.triangles))
		}
		b.triangles = tris
		primBounds := make([]bvhAABB, len(tris))
		for i, tr := range tris {
			primBounds[i] = tr.bounds()
		}
		refitBVH(b.nodes, b.primIndices, primBounds)
		return nil

	case GPUAccelBuildTLAS:
		t, ok := d.tlases[op.ID]
		if !ok {
			return fmt.Errorf("gpu: unknown TLAS %d", op.ID)
		}
		if uint32(len(op.Instances)) > t.desc.MaxInstances {
			return fmt.Errorf("gpu: TLAS %d instance count %d exceeds MaxInstances %d", op.ID, len(op.Instances), t.desc.MaxInstances)
		}
		insts, primBounds, err := d.prepareTLASInstances(op.Instances)
		if err != nil {
			return err
		}
		nodes, indices := buildBVH(primBounds, t.desc.Flags, bvhMaxLeafInstances)
		t.instances = insts
		t.nodes = nodes
		t.primIndices = indices
		t.built = true
		return nil

	case GPUAccelRefitTLAS:
		t, ok := d.tlases[op.ID]
		if !ok {
			return fmt.Errorf("gpu: unknown TLAS %d", op.ID)
		}
		if t.desc.Flags&GPUAccelBuildAllowUpdate == 0 {
			return fmt.Errorf("gpu: TLAS %d was not created with AllowUpdate", op.ID)
		}
		if !t.built {
			return fmt.Errorf("gpu: cannot refit TLAS %d before building it", op.ID)
		}
		if len(op.Instances) != len(t.instances) {
			return fmt.Errorf("gpu: TLAS %d refit instance count %d does not match built count %d", op.ID, len(op.Instances), len(t.instances))
		}
		insts, primBounds, err := d.prepareTLASInstances(op.Instances)
		if err != nil {
			return err
		}
		t.instances = insts
		refitBVH(t.nodes, t.primIndices, primBounds)
		return nil
	}
	return nil
}

func (d *GPUSoftwareDevice) prepareTLASInstances(raw []GPUTLASInstance) ([]softTLASInstance, []bvhAABB, error) {
	insts := make([]softTLASInstance, len(raw))
	primBounds := make([]bvhAABB, len(raw))
	for i, ri := range raw {
		b, ok := d.blases[ri.BLAS]
		if !ok {
			return nil, nil, fmt.Errorf("gpu: TLAS instance %d references unknown or destroyed BLAS %d", i, ri.BLAS)
		}
		if !b.built {
			return nil, nil, fmt.Errorf("gpu: TLAS instance %d references unbuilt BLAS %d", i, ri.BLAS)
		}
		if !isFiniteMat3x4(ri.Transform) {
			return nil, nil, fmt.Errorf("gpu: TLAS instance %d transform contains non-finite value", i)
		}
		inv64, inv32, _, singular := invertAffine3x4(ri.Transform)
		box := emptyAABB()
		if !singular && len(b.nodes) > 0 {
			box = transformAABB3x4(ri.Transform, b.nodes[0].bounds)
		}
		insts[i] = softTLASInstance{
			desc:            ri,
			worldToObject64: inv64,
			worldToObject32: inv32,
			singular:        singular,
			bounds:          box,
		}
		primBounds[i] = box
	}
	return insts, primBounds, nil
}

// bvhRayPerm holds precomputed Woop-Benthin-Wald watertight ray axis permutation
// and shear constants for one object-space ray direction.
type bvhRayPerm struct {
	kx, ky, kz int
	sx, sy, sz float64
}

func makeRayPerm(dir [3]float64) bvhRayPerm {
	ax, ay, az := math.Abs(dir[0]), math.Abs(dir[1]), math.Abs(dir[2])
	var kx, ky, kz int
	if ax >= ay && ax >= az {
		kz, kx, ky = 0, 1, 2
	} else if ay >= az {
		kz, kx, ky = 1, 2, 0
	} else {
		kz, kx, ky = 2, 0, 1
	}
	if dir[kz] < 0 {
		kx, ky = ky, kx
	}
	sz := 1.0 / dir[kz]
	return bvhRayPerm{
		kx: kx,
		ky: ky,
		kz: kz,
		sx: -dir[kx] * sz,
		sy: -dir[ky] * sz,
		sz: sz,
	}
}

// intersectTriangleWatertight implements Woop-Benthin-Wald watertight ray-triangle
// intersection in float64. det > 0 indicates CCW winding viewed from the ray origin.
func intersectTriangleWatertight(orig [3]float64, p bvhRayPerm, v0, v1, v2 [3]float32, tMin, tMax float64, strictLess bool) (t, u, v, det float64, ok bool) {
	if !isFinite3(v0) || !isFinite3(v1) || !isFinite3(v2) {
		return 0, 0, 0, 0, false
	}
	a := [3]float64{float64(v0[0]) - orig[0], float64(v0[1]) - orig[1], float64(v0[2]) - orig[2]}
	b := [3]float64{float64(v1[0]) - orig[0], float64(v1[1]) - orig[1], float64(v1[2]) - orig[2]}
	c := [3]float64{float64(v2[0]) - orig[0], float64(v2[1]) - orig[1], float64(v2[2]) - orig[2]}

	az := a[p.kz]
	bz := b[p.kz]
	cz := c[p.kz]

	ax := a[p.kx] + p.sx*az
	ay := a[p.ky] + p.sy*az
	bx := b[p.kx] + p.sx*bz
	by := b[p.ky] + p.sy*bz
	cx := c[p.kx] + p.sx*cz
	cy := c[p.ky] + p.sy*cz

	uEdge := cx*by - cy*bx
	vEdge := ax*cy - ay*cx
	wEdge := bx*ay - by*ax

	if (uEdge < 0 || vEdge < 0 || wEdge < 0) && (uEdge > 0 || vEdge > 0 || wEdge > 0) {
		return 0, 0, 0, 0, false
	}
	det = uEdge + vEdge + wEdge
	if det == 0 || !isFinite64(det) {
		return 0, 0, 0, 0, false
	}

	tScaled := (uEdge*az + vEdge*bz + wEdge*cz) * p.sz
	t = tScaled / det
	if !(t >= tMin && t <= tMax) || (strictLess && !(t < tMax)) {
		return 0, 0, 0, 0, false
	}
	invDet := 1.0 / det
	u = vEdge * invDet
	v = wEdge * invDet
	if !isFinite64(u) || !isFinite64(v) {
		return 0, 0, 0, 0, false
	}
	return t, u, v, det, true
}

// GPURayQuery implements a deterministic stateful ray traversal over a software
// TLAS, matching the WebGPU ray_query execution model (Proceed, Candidate,
// ConfirmIntersection, Terminate, Committed).
type GPURayQuery struct {
	ray         GPURayDesc
	tMin        float64
	tMax        float64
	worldOrig   [3]float64
	worldDir    [3]float64
	worldInvDir [3]float64

	tlas        *softTLAS
	blases      map[GPUID]*softBLAS
	tlasStack   []uint32
	tlasLeafPos uint32
	tlasLeafEnd uint32

	inInstance  bool
	curInstIdx  uint32
	curInst     softTLASInstance
	curBLAS     *softBLAS
	objOrig     [3]float64
	objDir      [3]float64
	objInvDir   [3]float64
	objPerm     bvhRayPerm
	blasStack   []uint32
	blasLeafPos uint32
	blasLeafEnd uint32

	candidate    GPURayHit
	candidateT   float64
	hasCandidate bool
	committed    GPURayHit
	committedT   float64
	terminated   bool
	done         bool
}

// NewRayQuery initializes a stateful ray query against tlasID on d.
// The caller must not submit frames concurrently while stepping the returned query.
func (d *GPUSoftwareDevice) NewRayQuery(tlasID GPUID, ray GPURayDesc) *GPURayQuery {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.initRayQueryLocked(tlasID, ray)
}

func (d *GPUSoftwareDevice) initRayQueryLocked(tlasID GPUID, ray GPURayDesc) *GPURayQuery {
	q := &GPURayQuery{}
	d.resetRayQuery(q, tlasID, ray)
	return q
}

// resetRayQuery starts q over for ray against tlasID, keeping its stacks'
// storage. A shader's ray_query resets its query this way each time it calls
// rayQueryInitialize; a ray skipping triangles finds nothing, as the TLAS
// holds nothing else.
func (d *GPUSoftwareDevice) resetRayQuery(q *GPURayQuery, tlasID GPUID, ray GPURayDesc) {
	tlasStack, blasStack := q.tlasStack[:0], q.blasStack[:0]
	*q = GPURayQuery{ray: ray, done: true, tlasStack: tlasStack, blasStack: blasStack}
	if !isFinite3(ray.Origin) || !isFinite3(ray.Direction) || !isFinite32(ray.TMin) || !isFinite32(ray.TMax) {
		return
	}
	if ray.TMin < 0 || ray.TMax < ray.TMin || ray.Flags&GPURayFlagSkipTriangles != 0 {
		return
	}
	if ray.Direction[0] == 0 && ray.Direction[1] == 0 && ray.Direction[2] == 0 {
		return
	}
	tlas, ok := d.tlases[tlasID]
	if !ok || !tlas.built || len(tlas.nodes) == 0 {
		return
	}
	q.done = false
	q.tlas = tlas
	q.blases = d.blases
	q.tMin = float64(ray.TMin)
	q.tMax = float64(ray.TMax)
	q.worldOrig = [3]float64{float64(ray.Origin[0]), float64(ray.Origin[1]), float64(ray.Origin[2])}
	q.worldDir = [3]float64{float64(ray.Direction[0]), float64(ray.Direction[1]), float64(ray.Direction[2])}
	q.worldInvDir = [3]float64{1.0 / q.worldDir[0], 1.0 / q.worldDir[1], 1.0 / q.worldDir[2]}
	if cap(q.tlasStack) == 0 {
		q.tlasStack = make([]uint32, 0, 64)
	}
	if cap(q.blasStack) == 0 {
		q.blasStack = make([]uint32, 0, 64)
	}
	q.tlasStack = append(q.tlasStack, 0)
}

// TraceRay casts ray against tlasID and returns the committed hit (if any).
// For non-opaque triangles, anyHit is invoked on each candidate; returning true
// confirms the hit and returning false rejects it. When anyHit is nil, all
// non-opaque candidates are confirmed automatically.
func (d *GPUSoftwareDevice) TraceRay(tlasID GPUID, ray GPURayDesc, anyHit func(GPURayHit) bool) (GPURayHit, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	q := d.initRayQueryLocked(tlasID, ray)
	for q.Proceed() {
		if anyHit == nil || anyHit(q.Candidate()) {
			q.ConfirmIntersection()
		}
	}
	hit := q.Committed()
	return hit, hit.Kind != GPURayHitNone
}

// Candidate returns the current non-opaque candidate intersection when the last
// Proceed call returned true.
func (q *GPURayQuery) Candidate() GPURayHit {
	if q == nil || !q.hasCandidate {
		return GPURayHit{}
	}
	return q.candidate
}

// Committed returns the closest (or first, under TerminateOnFirstHit) committed
// intersection found so far.
func (q *GPURayQuery) Committed() GPURayHit {
	if q == nil {
		return GPURayHit{}
	}
	return q.committed
}

// ConfirmIntersection commits the current candidate intersection, tightening tMax.
func (q *GPURayQuery) ConfirmIntersection() {
	if q == nil || !q.hasCandidate || q.terminated {
		return
	}
	q.commit(q.candidate, q.candidateT)
	q.hasCandidate = false
}

// Terminate stops traversal immediately; subsequent Proceed calls return false.
func (q *GPURayQuery) Terminate() {
	if q == nil {
		return
	}
	q.terminated = true
	q.hasCandidate = false
	q.done = true
}

func (q *GPURayQuery) commit(hit GPURayHit, t float64) {
	if q.committed.Kind == GPURayHitNone || t < q.committedT {
		q.committed = hit
		q.committedT = t
		q.tMax = t
	}
	if q.ray.Flags&GPURayFlagTerminateOnFirstHit != 0 {
		q.terminated = true
	}
}

// Proceed advances traversal until a non-opaque candidate intersection requires
// confirmation (returning true) or traversal finishes (returning false).
func (q *GPURayQuery) Proceed() bool {
	if q == nil || q.done || q.terminated {
		return false
	}
	q.hasCandidate = false
	q.candidate = GPURayHit{}

	for !q.terminated {
		if q.inInstance {
			for q.blasLeafPos < q.blasLeafEnd {
				triIdx := q.curBLAS.primIndices[q.blasLeafPos]
				q.blasLeafPos++
				tri := q.curBLAS.triangles[triIdx]
				hit, t, ok := q.testTriangle(tri)
				if !ok {
					continue
				}
				if hit.Opaque {
					q.commit(hit, t)
					if q.terminated {
						q.done = true
						return false
					}
				} else {
					q.candidate = hit
					q.candidateT = t
					q.hasCandidate = true
					return true
				}
			}
			if len(q.blasStack) > 0 {
				nodeIdx := q.blasStack[len(q.blasStack)-1]
				q.blasStack = q.blasStack[:len(q.blasStack)-1]
				node := q.curBLAS.nodes[nodeIdx]
				if _, ok := node.bounds.intersect64(q.objOrig, q.objInvDir, q.tMin, q.tMax); !ok {
					continue
				}
				if node.primCount > 0 {
					q.blasLeafPos = node.leftFirst
					q.blasLeafEnd = node.leftFirst + node.primCount
				} else {
					q.pushChildren(&q.blasStack, q.curBLAS.nodes, node.leftFirst, q.objOrig, q.objInvDir)
				}
				continue
			}
			q.inInstance = false
			q.curBLAS = nil
		}

		if q.tlasLeafPos < q.tlasLeafEnd {
			instIdx := q.tlas.primIndices[q.tlasLeafPos]
			q.tlasLeafPos++
			q.enterInstance(instIdx)
			continue
		}

		if len(q.tlasStack) > 0 {
			nodeIdx := q.tlasStack[len(q.tlasStack)-1]
			q.tlasStack = q.tlasStack[:len(q.tlasStack)-1]
			node := q.tlas.nodes[nodeIdx]
			if _, ok := node.bounds.intersect64(q.worldOrig, q.worldInvDir, q.tMin, q.tMax); !ok {
				continue
			}
			if node.primCount > 0 {
				q.tlasLeafPos = node.leftFirst
				q.tlasLeafEnd = node.leftFirst + node.primCount
			} else {
				q.pushChildren(&q.tlasStack, q.tlas.nodes, node.leftFirst, q.worldOrig, q.worldInvDir)
			}
			continue
		}

		break
	}

	q.done = true
	return false
}

func (q *GPURayQuery) pushChildren(stack *[]uint32, nodes []bvhNode, leftIdx uint32, orig, invDir [3]float64) {
	rightIdx := leftIdx + 1
	tL, hitL := nodes[leftIdx].bounds.intersect64(orig, invDir, q.tMin, q.tMax)
	tR, hitR := nodes[rightIdx].bounds.intersect64(orig, invDir, q.tMin, q.tMax)
	if hitL && hitR {
		if tL <= tR {
			*stack = append(*stack, rightIdx, leftIdx)
		} else {
			*stack = append(*stack, leftIdx, rightIdx)
		}
	} else if hitL {
		*stack = append(*stack, leftIdx)
	} else if hitR {
		*stack = append(*stack, rightIdx)
	}
}

func (q *GPURayQuery) enterInstance(instIdx uint32) {
	inst := q.tlas.instances[instIdx]
	if (q.ray.CullMask & inst.desc.Mask) == 0 {
		return
	}
	if inst.singular {
		return
	}
	blas, ok := q.blases[inst.desc.BLAS]
	if !ok || !blas.built || len(blas.nodes) == 0 {
		return
	}
	if _, hit := inst.bounds.intersect64(q.worldOrig, q.worldInvDir, q.tMin, q.tMax); !hit {
		return
	}
	m := inst.worldToObject64
	wo, wd := q.worldOrig, q.worldDir
	objOrig := [3]float64{
		m[0][0]*wo[0] + m[0][1]*wo[1] + m[0][2]*wo[2] + m[0][3],
		m[1][0]*wo[0] + m[1][1]*wo[1] + m[1][2]*wo[2] + m[1][3],
		m[2][0]*wo[0] + m[2][1]*wo[1] + m[2][2]*wo[2] + m[2][3],
	}
	objDir := [3]float64{
		m[0][0]*wd[0] + m[0][1]*wd[1] + m[0][2]*wd[2],
		m[1][0]*wd[0] + m[1][1]*wd[1] + m[1][2]*wd[2],
		m[2][0]*wd[0] + m[2][1]*wd[1] + m[2][2]*wd[2],
	}
	if !isFinite3_64(objOrig) || !isFinite3_64(objDir) {
		return
	}
	maxDir := max(math.Abs(objDir[0]), math.Abs(objDir[1]), math.Abs(objDir[2]))
	if maxDir == 0 || math.IsInf(1.0/maxDir, 0) {
		return
	}
	q.inInstance = true
	q.curInstIdx = instIdx
	q.curInst = inst
	q.curBLAS = blas
	q.objOrig = objOrig
	q.objDir = objDir
	q.objInvDir = [3]float64{1.0 / objDir[0], 1.0 / objDir[1], 1.0 / objDir[2]}
	q.objPerm = makeRayPerm(objDir)
	q.blasStack = append(q.blasStack[:0], 0)
	q.blasLeafPos = 0
	q.blasLeafEnd = 0
}

func (q *GPURayQuery) testTriangle(tri softBVHTriangle) (GPURayHit, float64, bool) {
	opaque := tri.opaque
	instFlags := q.curInst.desc.Flags
	if instFlags&GPUAccelInstanceForceOpaque != 0 {
		opaque = true
	} else if instFlags&GPUAccelInstanceForceNonOpaque != 0 {
		opaque = false
	}
	if q.ray.Flags&GPURayFlagForceOpaque != 0 {
		opaque = true
	} else if q.ray.Flags&GPURayFlagForceNoOpaque != 0 {
		opaque = false
	}
	if opaque && q.ray.Flags&GPURayFlagCullOpaque != 0 {
		return GPURayHit{}, 0, false
	}
	if !opaque && q.ray.Flags&GPURayFlagCullNoOpaque != 0 {
		return GPURayHit{}, 0, false
	}

	strictLess := q.committed.Kind != GPURayHitNone
	t, u, v, det, ok := intersectTriangleWatertight(q.objOrig, q.objPerm, tri.v0, tri.v1, tri.v2, q.tMin, q.tMax, strictLess)
	if !ok {
		return GPURayHit{}, 0, false
	}

	// Facing is the object space's, as DXR, Vulkan and Metal define it: by
	// default a triangle is front-facing where its vertices run clockwise
	// seen from the ray's origin in a left-handed system, so where the ray
	// meets the side its right-handed normal, (v1-v0)x(v2-v0), points to;
	// det > 0 there. The instance transform, mirroring or not, leaves it.
	frontFace := det > 0
	if instFlags&GPUAccelInstanceTriangleFrontFaceCCW != 0 {
		frontFace = !frontFace
	}

	if instFlags&GPUAccelInstanceTriangleCullDisable == 0 {
		if !frontFace && q.ray.Flags&GPURayFlagCullBackFacing != 0 {
			return GPURayHit{}, 0, false
		}
		if frontFace && q.ray.Flags&GPURayFlagCullFrontFacing != 0 {
			return GPURayHit{}, 0, false
		}
	}

	return GPURayHit{
		Kind:           GPURayHitTriangle,
		T:              float32(t),
		InstanceIndex:  q.curInstIdx,
		CustomIndex:    q.curInst.desc.CustomIndex,
		GeometryIndex:  tri.geomIndex,
		PrimitiveIndex: tri.primIndex,
		Barycentrics:   [2]float32{float32(u), float32(v)},
		FrontFace:      frontFace,
		Opaque:         opaque,
		ObjectToWorld:  q.curInst.desc.Transform,
		WorldToObject:  q.curInst.worldToObject32,
	}, t, true
}
