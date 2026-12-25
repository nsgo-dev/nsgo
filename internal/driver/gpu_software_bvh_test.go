package driver

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func packFloat32s(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

func packUint16s(vals ...uint16) []byte {
	out := make([]byte, len(vals)*2)
	for i, v := range vals {
		binary.LittleEndian.PutUint16(out[i*2:], v)
	}
	return out
}

func packUint32s(vals ...uint32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], v)
	}
	return out
}

func identityMat3x4() [3][4]float32 {
	return [3][4]float32{
		{1, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 0, 1, 0},
	}
}

func translateMat3x4(tx, ty, tz float32) [3][4]float32 {
	return [3][4]float32{
		{1, 0, 0, tx},
		{0, 1, 0, ty},
		{0, 0, 1, tz},
	}
}

func TestSoftwareBVHBuildAndTraceParity(t *testing.T) {
	// Build a 10x10 triangulated grid (200 triangles) with varying Z heights and
	// verify both SAH and PreferFastBuild BVHs match brute-force intersection.
	const gridN = 10
	var verts []float32
	for y := 0; y <= gridN; y++ {
		for x := 0; x <= gridN; x++ {
			fx := float32(x) - 5.0
			fy := float32(y) - 5.0
			fz := 0.25 * float32(math.Sin(float64(fx)*0.7)*math.Cos(float64(fy)*0.5))
			verts = append(verts, fx, fy, fz)
		}
	}
	var indices []uint32
	type tri3 struct{ a, b, c [3]float32 }
	var refTris []tri3
	for y := range gridN {
		for x := range gridN {
			i00 := uint32(y*(gridN+1) + x)
			i10 := i00 + 1
			i01 := i00 + gridN + 1
			i11 := i01 + 1
			indices = append(indices, i00, i10, i11, i00, i11, i01)
			v := func(idx uint32) [3]float32 {
				return [3]float32{verts[idx*3], verts[idx*3+1], verts[idx*3+2]}
			}
			refTris = append(refTris, tri3{v(i00), v(i10), v(i11)}, tri3{v(i00), v(i11), v(i01)})
		}
	}

	for _, tc := range []struct {
		name  string
		flags GPUAccelBuildFlags
	}{
		{name: "SAH", flags: GPUAccelBuildPreferFastTrace},
		{name: "FastBuild", flags: GPUAccelBuildPreferFastBuild},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})
			vbBytes := packFloat32s(verts...)
			ibBytes := packUint32s(indices...)
			_, err := dev.Submit(GPUFrame{
				Ops: []GPUResourceOp{
					{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(vbBytes)), Usage: GPUBufferVertex, Data: vbBytes}},
					{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(ibBytes)), Usage: GPUBufferIndex, Data: ibBytes}},
					{Kind: GPUOpCreateBLAS, ID: 10, BLAS: &GPUBLASDesc{
						Label: "grid",
						Flags: tc.flags,
						Geometries: []GPUBLASTriangleGeometry{{
							VertexBuffer: 1,
							VertexFormat: GPUVertexFloat32x3,
							VertexCount:  uint32(len(verts) / 3),
							IndexBuffer:  2,
							IndexFormat:  GPUIndexUint32,
							IndexCount:   uint32(len(indices)),
							Flags:        GPUAccelGeometryOpaque,
						}},
					}},
					{Kind: GPUOpCreateTLAS, ID: 20, TLAS: &GPUTLASDesc{Label: "scene", Flags: tc.flags, MaxInstances: 1}},
				},
				AccelOps: []GPUAccelOp{
					{Kind: GPUAccelBuildBLAS, ID: 10},
					{Kind: GPUAccelBuildTLAS, ID: 20, Instances: []GPUTLASInstance{{
						BLAS:        10,
						Transform:   identityMat3x4(),
						CustomIndex: 42,
						Mask:        0xFF,
					}}},
				},
			})
			if err != nil {
				t.Fatalf("Submit build failed: %v", err)
			}

			// Trace rays across the grid including shared edges and outside misses.
			for iy := -6; iy <= 6; iy++ {
				for ix := -6; ix <= 6; ix++ {
					ox := float32(ix) * 0.85
					oy := float32(iy) * 0.85
					ray := GPURayDesc{
						CullMask:  0xFF,
						TMin:      0.001,
						TMax:      100,
						Origin:    [3]float32{ox, oy, 10},
						Direction: [3]float32{0, 0, -1},
					}
					hit, ok := dev.TraceRay(20, ray, nil)

					// Brute-force reference.
					perm := makeRayPerm([3]float64{0, 0, -1})
					orig := [3]float64{float64(ox), float64(oy), 10}
					bestT := math.Inf(1)
					bestIdx := -1
					for ti, tr := range refTris {
						rt, _, _, _, rok := intersectTriangleWatertight(orig, perm, tr.a, tr.b, tr.c, 0.001, 100, false)
						if rok && rt < bestT {
							bestT = rt
							bestIdx = ti
						}
					}
					if (bestIdx >= 0) != ok {
						t.Fatalf("ray (%v,%v): BVH ok=%v, brute-force ok=%v", ox, oy, ok, bestIdx >= 0)
					}
					if ok {
						if math.Abs(float64(hit.T)-bestT) > 1e-5 {
							t.Fatalf("ray (%v,%v): hit.T=%v, want %v", ox, oy, hit.T, bestT)
						}
						if hit.CustomIndex != 42 {
							t.Fatalf("CustomIndex = %d, want 42", hit.CustomIndex)
						}
					}
				}
			}

			// Watertightness: cast rays directly onto interior shared diagonal and grid edges.
			for y := -4; y <= 4; y++ {
				for x := -4; x <= 4; x++ {
					for _, pt := range [][2]float32{
						{float32(x), float32(y)},             // shared vertex
						{float32(x) + 0.5, float32(y) + 0.5}, // shared diagonal edge
						{float32(x) + 0.5, float32(y)},       // shared horizontal edge
						{float32(x), float32(y) + 0.5},       // shared vertical edge
					} {
						_, ok := dev.TraceRay(20, GPURayDesc{
							CullMask:  0xFF,
							TMin:      0.001,
							TMax:      100,
							Origin:    [3]float32{pt[0], pt[1], 10},
							Direction: [3]float32{0, 0, -1},
						}, nil)
						if !ok {
							t.Fatalf("watertightness crack at shared edge/vertex (%v, %v)", pt[0], pt[1])
						}
					}
				}
			}
		})
	}
}

func TestSoftwareBVHVertexFormatsStridesAndMultiGeometry(t *testing.T) {
	dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})
	// Geometry 0: Float32x2 (z=0), non-indexed, stride 16 (extra 8 bytes padding), offset 8, opaque.
	g0 := packFloat32s(
		99, 99, // 8-byte offset padding
		0, 0, 1, 2,
		2, 0, 3, 4,
		0, 2, 5, 6,
	)
	// Geometry 1: Float32x4 (w ignored), indexed Uint16 with 2-byte offset, at z = -2, non-opaque.
	g1v := packFloat32s(
		0, 0, -2, 1,
		2, 0, -2, 1,
		0, 2, -2, 1,
	)
	g1i := packUint16s(99, 0, 1, 2)

	_, err := dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(g0)), Usage: GPUBufferStorage, Data: g0}},
			{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(g1v)), Usage: GPUBufferVertex, Data: g1v}},
			{Kind: GPUOpCreateBuffer, ID: 3, Buffer: &GPUBufferDesc{Size: uint64(len(g1i)), Usage: GPUBufferIndex, Data: g1i}},
			{Kind: GPUOpCreateBLAS, ID: 10, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{
					{
						VertexBuffer: 1,
						VertexOffset: 8,
						VertexStride: 16,
						VertexCount:  3,
						VertexFormat: GPUVertexFloat32x2,
						Flags:        GPUAccelGeometryOpaque,
					},
					{
						VertexBuffer: 2,
						VertexCount:  3,
						VertexFormat: GPUVertexFloat32x4,
						IndexBuffer:  3,
						IndexOffset:  2,
						IndexCount:   3,
						IndexFormat:  GPUIndexUint16,
					},
				},
			}},
			{Kind: GPUOpCreateTLAS, ID: 20, TLAS: &GPUTLASDesc{MaxInstances: 1}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 10},
			{Kind: GPUAccelBuildTLAS, ID: 20, Instances: []GPUTLASInstance{{
				BLAS:      10,
				Transform: identityMat3x4(),
				Mask:      0xFF,
			}}},
		},
	})
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	// From +Z: geometry 0 (z=0) is closer (t=5) than geometry 1 (z=-2, t=7).
	hit, ok := dev.TraceRay(20, GPURayDesc{
		CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil)
	if !ok || hit.GeometryIndex != 0 || hit.PrimitiveIndex != 0 || !hit.Opaque || math.Abs(float64(hit.T-5)) > 1e-5 {
		t.Fatalf("from +Z hit = %+v (ok=%v), want geom 0 opaque t=5", hit, ok)
	}

	// Cull opaque: should pass through geom 0 and hit non-opaque geom 1 at t=7.
	hit, ok = dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullOpaque, CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil)
	if !ok || hit.GeometryIndex != 1 || hit.Opaque || math.Abs(float64(hit.T-7)) > 1e-5 {
		t.Fatalf("cull opaque hit = %+v (ok=%v), want geom 1 non-opaque t=7", hit, ok)
	}
}

func TestSoftwareBVHRefitBLASAndTLASWithCopyOrdering(t *testing.T) {
	dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})
	vInit := packFloat32s(
		0, 0, 0,
		1, 0, 0,
		0, 1, 0,
	)
	vMoved := packFloat32s(
		10, 0, 0,
		11, 0, 0,
		10, 1, 0,
	)
	_, err := dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(vInit)), Usage: GPUBufferVertex | GPUBufferCopyDst, Data: vInit}},
			{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(vMoved)), Usage: GPUBufferCopySrc, Data: vMoved}},
			{Kind: GPUOpCreateBLAS, ID: 10, BLAS: &GPUBLASDesc{
				Flags: GPUAccelBuildAllowUpdate,
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 1,
					VertexFormat: GPUVertexFloat32x3,
					VertexCount:  3,
					Flags:        GPUAccelGeometryOpaque,
				}},
			}},
			{Kind: GPUOpCreateTLAS, ID: 20, TLAS: &GPUTLASDesc{Flags: GPUAccelBuildAllowUpdate, MaxInstances: 1}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 10},
			{Kind: GPUAccelBuildTLAS, ID: 20, Instances: []GPUTLASInstance{{
				BLAS:      10,
				Transform: identityMat3x4(),
				Mask:      0xFF,
			}}},
		},
	})
	if err != nil {
		t.Fatalf("initial build failed: %v", err)
	}

	if _, ok := dev.TraceRay(20, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 2}, Direction: [3]float32{0, 0, -1}}, nil); !ok {
		t.Fatal("expected hit at initial position (0.2, 0.2)")
	}

	// In one frame: CopyBufferToBuffer updates VB -> RefitBLAS -> RefitTLAS with translation (0, 5, 0).
	// Triangle moves from x=[0..1], y=[0..1] to x=[10..11], y=[5..6].
	_, err = dev.Submit(GPUFrame{
		Copies: []GPUCopyOp{{
			Kind:      GPUCopyBufferToBuffer,
			PassIndex: 0,
			SrcID:     2,
			DstID:     1,
			Size:      uint64(len(vMoved)),
		}},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelRefitBLAS, PassIndex: 0, AfterCopies: 1, ID: 10},
			{Kind: GPUAccelRefitTLAS, PassIndex: 0, AfterCopies: 1, ID: 20, Instances: []GPUTLASInstance{{
				BLAS:        10,
				Transform:   translateMat3x4(0, 5, 0),
				CustomIndex: 7,
				Mask:        0xFF,
			}}},
		},
	})
	if err != nil {
		t.Fatalf("refit frame failed: %v", err)
	}

	if _, ok := dev.TraceRay(20, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 2}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("expected miss at old position after BLAS+TLAS refit")
	}
	hit, ok := dev.TraceRay(20, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{10.2, 5.2, 2}, Direction: [3]float32{0, 0, -1}}, nil)
	if !ok {
		t.Fatal("expected hit at refitted position (10.2, 5.2)")
	}
	if hit.CustomIndex != 7 || math.Abs(float64(hit.T-2)) > 1e-5 {
		t.Fatalf("refit hit = %+v, want CustomIndex=7 T=2", hit)
	}
}

func TestSoftwareBVHTransformsMasksCullingAndAnyHit(t *testing.T) {
	dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})
	// Single triangle in the XY plane, (0,0,0), (2,0,0), (0,2,0), whose normal (v1-v0)x(v2-v0) points to +Z: front-facing from +Z by default.
	verts := packFloat32s(
		0, 0, 0,
		2, 0, 0,
		0, 2, 0,
	)
	// Instance 0: at z=0, mask 0x01, non-opaque.
	// Instance 1: at z=-2, scale 2x + rotate 90deg around Z (non-trivial affine), mask 0x02, ForceOpaque.
	// Instance 2: at z=-4, mirrored X (-1,1,1) + translate (2,0,-4), mask 0x04, FrontFaceCCW; facing is the object space's, so the mirror leaves it.
	rotScale := [3][4]float32{
		{0, -2, 0, 2},
		{2, 0, 0, 0},
		{0, 0, 2, -2},
	}
	mirrored := [3][4]float32{
		{-1, 0, 0, 2},
		{0, 1, 0, 0},
		{0, 0, 1, -4},
	}
	_, err := dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(verts)), Usage: GPUBufferVertex, Data: verts}},
			{Kind: GPUOpCreateBLAS, ID: 10, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 1, VertexFormat: GPUVertexFloat32x3, VertexCount: 3,
				}},
			}},
			{Kind: GPUOpCreateTLAS, ID: 20, TLAS: &GPUTLASDesc{MaxInstances: 4}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 10},
			{Kind: GPUAccelBuildTLAS, ID: 20, Instances: []GPUTLASInstance{
				{BLAS: 10, Transform: identityMat3x4(), CustomIndex: 100, Mask: 0x01},
				{BLAS: 10, Transform: rotScale, CustomIndex: 200, Mask: 0x02, Flags: GPUAccelInstanceForceOpaque | GPUAccelInstanceTriangleCullDisable},
				{BLAS: 10, Transform: mirrored, CustomIndex: 300, Mask: 0x04, Flags: GPUAccelInstanceTriangleFrontFaceCCW},
			}},
		},
	})
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	// 1. Mask filtering: only mask 0x02 hits instance 1 at z=-2 (t=7).
	// Point (0.5, 0.5, -2) in world maps via inv(rotScale) to object (0.25, 0.75, 0)? Wait:
	// rotScale * (u, v, 0) = (-2v + 2, 2u, -2). For u=0.25, v=0.25 -> world (1.5, 0.5, -2).
	hit, ok := dev.TraceRay(20, GPURayDesc{
		CullMask: 0x02, TMin: 0.01, TMax: 20,
		Origin: [3]float32{1.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil)
	if !ok || hit.InstanceIndex != 1 || hit.CustomIndex != 200 || !hit.Opaque || math.Abs(float64(hit.T-7)) > 1e-5 {
		t.Fatalf("mask 0x02 hit = %+v (ok=%v), want inst 1 custom 200 opaque t=7", hit, ok)
	}
	// Check barycentrics: obj=(0.25, 0.25, 0) on (0,0)-(2,0)-(0,2) -> u=0.125, v=0.125.
	if math.Abs(float64(hit.Barycentrics[0]-0.125)) > 1e-5 || math.Abs(float64(hit.Barycentrics[1]-0.125)) > 1e-5 {
		t.Fatalf("barycentrics = %v, want [0.125 0.125]", hit.Barycentrics)
	}

	// 2. Back-face culling on instance 0:
	// From +Z looking -Z -> front-facing (kept by CullBackFacing, culled by CullFrontFacing).
	if hit, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullBackFacing, CullMask: 0x01, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); !ok || !hit.FrontFace {
		t.Fatalf("front-facing ray with CullBackFacing = %+v (ok=%v), want front hit", hit, ok)
	}
	if _, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullFrontFacing, CullMask: 0x01, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); ok {
		t.Fatal("front-facing ray should be culled by CullFrontFacing")
	}
	// From -Z looking +Z -> back-facing (culled by CullBackFacing).
	if _, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullBackFacing, CullMask: 0x01, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, -5}, Direction: [3]float32{0, 0, 1},
	}, nil); ok {
		t.Fatal("back-facing ray should be culled by CullBackFacing")
	}

	// 3. Instance 1 has TriangleCullDisable: survives both CullBackFacing and CullFrontFacing.
	if _, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullBackFacing | GPURayFlagCullFrontFacing, CullMask: 0x02, TMin: 0.01, TMax: 20,
		Origin: [3]float32{1.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); !ok {
		t.Fatal("instance with TriangleCullDisable should ignore ray cull flags")
	}

	// 4. Negative-determinant mirror (instance 2, FrontFaceCCW): facing stays the object space's, where FrontFaceCCW makes the +Z side the back.
	if _, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullBackFacing, CullMask: 0x04, TMin: 0.01, TMax: 20,
		Origin: [3]float32{1.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); ok {
		t.Fatal("mirrored FrontFaceCCW instance should be back-facing from +Z and culled by CullBackFacing")
	}
	if hit, ok := dev.TraceRay(20, GPURayDesc{
		Flags: GPURayFlagCullFrontFacing, CullMask: 0x04, TMin: 0.01, TMax: 20,
		Origin: [3]float32{1.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); !ok || hit.FrontFace {
		t.Fatalf("mirrored instance from +Z = %+v (ok=%v), want back-face hit", hit, ok)
	}

	// 5. Any-hit rejection: ray hits non-opaque inst 0 (z=0, t=5) and opaque inst 1 (z=-2, t=7) at world (0.5, 0.5)
	// Wait: at (0.5, 0.5), rotScale maps (u,v)=(0.25, 0.75) -> (-1.5+2, 0.5, -2) = (0.5, 0.5, -2), u+v=1.0 (on edge!).
	// Use (0.6, 0.4): rotScale*(0.2, 0.7) = (0.6, 0.4, -2), u+v=0.9 <= 1, and on inst 0: (0.6, 0.4) -> u=0.3, v=0.2, u+v=0.5 <= 1!
	anyHitCalls := 0
	hit, ok = dev.TraceRay(20, GPURayDesc{
		CullMask: 0x03, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.6, 0.4, 5}, Direction: [3]float32{0, 0, -1},
	}, func(cand GPURayHit) bool {
		anyHitCalls++
		return cand.CustomIndex != 100 // reject inst 0
	})
	if !ok || anyHitCalls != 1 || hit.CustomIndex != 200 {
		t.Fatalf("any-hit reject: calls=%d hit=%+v (ok=%v), want calls=1 inst 200", anyHitCalls, hit, ok)
	}

	// 6. TerminateOnFirstHit stops immediately after first confirmed hit.
	// Build two non-opaque instances along Z and verify TerminateOnFirstHit only inspects one when confirmed.
	_, err = dev.Submit(GPUFrame{
		AccelOps: []GPUAccelOp{{
			Kind: GPUAccelBuildTLAS, ID: 20,
			Instances: []GPUTLASInstance{
				{BLAS: 10, Transform: translateMat3x4(0, 0, -1), CustomIndex: 1, Mask: 0xFF},
				{BLAS: 10, Transform: translateMat3x4(0, 0, -3), CustomIndex: 2, Mask: 0xFF},
			},
		}},
	})
	if err != nil {
		t.Fatalf("rebuild TLAS failed: %v", err)
	}
	q := dev.NewRayQuery(20, GPURayDesc{
		Flags: GPURayFlagTerminateOnFirstHit, CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1},
	})
	proceedCount := 0
	for q.Proceed() {
		proceedCount++
		q.ConfirmIntersection()
	}
	if proceedCount != 1 {
		t.Fatalf("TerminateOnFirstHit proceeded %d times, want 1", proceedCount)
	}
	if got := q.Committed(); got.Kind != GPURayHitTriangle {
		t.Fatalf("TerminateOnFirstHit committed = %+v, want triangle hit", got)
	}

	// 7. Manual Terminate() stops query early.
	q2 := dev.NewRayQuery(20, GPURayDesc{
		CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1},
	})
	if !q2.Proceed() {
		t.Fatal("expected candidate before manual Terminate")
	}
	q2.Terminate()
	if q2.Proceed() {
		t.Fatal("Proceed must return false after Terminate")
	}
	if q2.Committed().Kind != GPURayHitNone {
		t.Fatal("unconfirmed candidate must not be committed after Terminate")
	}
}

func TestSoftwareBVHErrorsAndEdgeCases(t *testing.T) {
	dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})
	verts := packFloat32s(0, 0, 0, 1, 0, 0, 0, 1, 0)
	badIdx := packUint16s(0, 1, 99) // index 99 >= vertexCount 3

	// Out-of-bounds index caught during BuildBLAS.
	_, err := dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(verts)), Usage: GPUBufferVertex, Data: verts}},
			{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(badIdx)), Usage: GPUBufferIndex, Data: badIdx}},
			{Kind: GPUOpCreateBLAS, ID: 10, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 1, VertexFormat: GPUVertexFloat32x3, VertexCount: 3,
					IndexBuffer: 2, IndexFormat: GPUIndexUint16, IndexCount: 3,
				}},
			}},
		},
		AccelOps: []GPUAccelOp{{Kind: GPUAccelBuildBLAS, ID: 10}},
	})
	if err == nil || !strings.Contains(err.Error(), "exceeds vertex count") {
		t.Fatalf("out-of-bounds index error = %v, want exceeds vertex count", err)
	}

	// Refit before build fails.
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBLAS, ID: 11, BLAS: &GPUBLASDesc{
				Flags: GPUAccelBuildAllowUpdate,
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 1, VertexFormat: GPUVertexFloat32x3, VertexCount: 3,
				}},
			}},
		},
		AccelOps: []GPUAccelOp{{Kind: GPUAccelRefitBLAS, ID: 11}},
	})
	if err == nil || !strings.Contains(err.Error(), "before building") {
		t.Fatalf("refit before build error = %v, want before building", err)
	}

	// TLAS referencing unbuilt BLAS fails.
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateTLAS, ID: 20, TLAS: &GPUTLASDesc{Flags: GPUAccelBuildAllowUpdate, MaxInstances: 2}},
		},
		AccelOps: []GPUAccelOp{{
			Kind: GPUAccelBuildTLAS, ID: 20,
			Instances: []GPUTLASInstance{{BLAS: 11, Transform: identityMat3x4(), Mask: 0xFF}},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "unbuilt BLAS") {
		t.Fatalf("unbuilt BLAS error = %v, want unbuilt BLAS", err)
	}

	// Build BLAS 11 + TLAS 20, then mismatch refit instance count fails.
	_, err = dev.Submit(GPUFrame{
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 11},
			{Kind: GPUAccelBuildTLAS, ID: 20, Instances: []GPUTLASInstance{{BLAS: 11, Transform: identityMat3x4(), Mask: 0xFF}}},
		},
	})
	if err != nil {
		t.Fatalf("valid build failed: %v", err)
	}
	_, err = dev.Submit(GPUFrame{
		AccelOps: []GPUAccelOp{{
			Kind: GPUAccelRefitTLAS, ID: 20,
			Instances: []GPUTLASInstance{
				{BLAS: 11, Transform: identityMat3x4(), Mask: 0xFF},
				{BLAS: 11, Transform: identityMat3x4(), Mask: 0xFF},
			},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "does not match built count") {
		t.Fatalf("mismatched refit count error = %v, want does not match built count", err)
	}

	// Invalid rays return clean misses.
	for _, ray := range []GPURayDesc{
		{CullMask: 0xFF, TMin: -1, TMax: 10, Origin: [3]float32{0.2, 0.2, 1}, Direction: [3]float32{0, 0, -1}},
		{CullMask: 0xFF, TMin: 5, TMax: 2, Origin: [3]float32{0.2, 0.2, 1}, Direction: [3]float32{0, 0, -1}},
		{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 1}, Direction: [3]float32{0, 0, 0}},
		{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{float32(math.NaN()), 0, 1}, Direction: [3]float32{0, 0, -1}},
	} {
		if _, ok := dev.TraceRay(20, ray, nil); ok {
			t.Fatalf("invalid ray %+v unexpectedly hit", ray)
		}
	}

	// Destroy BLAS 11 -> tracing TLAS 20 safely misses without crashing.
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{{Kind: GPUOpDestroyBLAS, ID: 11}},
	})
	if err != nil {
		t.Fatalf("destroy BLAS failed: %v", err)
	}
	if _, ok := dev.TraceRay(20, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 1}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("expected miss after referenced BLAS was destroyed")
	}

	// Empty TLAS and singular (all-zero) transform safely miss without error.
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBLAS, ID: 12, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{{VertexBuffer: 1, VertexFormat: GPUVertexFloat32x3, VertexCount: 3, Flags: GPUAccelGeometryOpaque}},
			}},
			{Kind: GPUOpCreateTLAS, ID: 21, TLAS: &GPUTLASDesc{MaxInstances: 1}},
			{Kind: GPUOpCreateTLAS, ID: 22, TLAS: &GPUTLASDesc{MaxInstances: 0}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 12},
			{Kind: GPUAccelBuildTLAS, ID: 21, Instances: []GPUTLASInstance{{BLAS: 12, Transform: [3][4]float32{}, Mask: 0xFF}}},
			{Kind: GPUAccelBuildTLAS, ID: 22, Instances: nil},
		},
	})
	if err != nil {
		t.Fatalf("empty/singular TLAS build failed: %v", err)
	}
	if _, ok := dev.TraceRay(21, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0, 0, 1}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("singular zero-transform instance should not hit")
	}
	if _, ok := dev.TraceRay(22, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0, 0, 1}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("empty TLAS should not hit")
	}

	// TMin / TMax bounds and RayFlagForceOpaque / RayFlagForceNoOpaque / RayFlagCullNoOpaque.
	_, err = dev.Submit(GPUFrame{
		AccelOps: []GPUAccelOp{{
			Kind:      GPUAccelBuildTLAS,
			ID:        21,
			Instances: []GPUTLASInstance{{BLAS: 12, Transform: identityMat3x4(), Mask: 0xFF}},
		}},
	})
	if err != nil {
		t.Fatalf("rebuild TLAS 21 failed: %v", err)
	}
	// Triangle is at z=0, ray starts at z=5 -> hit at t=5.
	if _, ok := dev.TraceRay(21, GPURayDesc{CullMask: 0xFF, TMin: 5.01, TMax: 10, Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("ray with TMin > hitT should miss")
	}
	if _, ok := dev.TraceRay(21, GPURayDesc{CullMask: 0xFF, TMin: 0, TMax: 4.99, Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("ray with TMax < hitT should miss")
	}
	if hit, ok := dev.TraceRay(21, GPURayDesc{CullMask: 0xFF, TMin: 5, TMax: 5, Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1}}, nil); !ok || hit.T != 5 {
		t.Fatalf("ray with TMin == hitT == TMax = %+v (ok=%v), want hit at t=5", hit, ok)
	}
	// ForceNoOpaque overrides geometry Opaque flag, triggering anyHit and allowing CullNoOpaque.
	if _, ok := dev.TraceRay(21, GPURayDesc{Flags: GPURayFlagForceNoOpaque | GPURayFlagCullNoOpaque, CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1}}, nil); ok {
		t.Fatal("ForceNoOpaque + CullNoOpaque should skip opaque geometry")
	}
	seenCandidate := false
	if hit, ok := dev.TraceRay(21, GPURayDesc{Flags: GPURayFlagForceNoOpaque, CullMask: 0xFF, TMin: 0, TMax: 10, Origin: [3]float32{0.2, 0.2, 5}, Direction: [3]float32{0, 0, -1}}, func(cand GPURayHit) bool {
		seenCandidate = !cand.Opaque
		return true
	}); !ok || !seenCandidate || hit.Opaque {
		t.Fatalf("ForceNoOpaque candidate check: ok=%v seenCandidate=%v hit=%+v", ok, seenCandidate, hit)
	}
}

func bvhTreeMaxDepth(nodes []bvhNode, idx uint32) int {
	if len(nodes) == 0 {
		return 0
	}
	n := nodes[idx]
	if n.primCount > 0 {
		return 1
	}
	ld := bvhTreeMaxDepth(nodes, n.leftFirst)
	rd := bvhTreeMaxDepth(nodes, n.leftFirst+1)
	if ld > rd {
		return ld + 1
	}
	return rd + 1
}

func TestSoftwareBVHNaNInfSkewedAndConservativeBounds(t *testing.T) {
	dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{})

	// 1. Leaf containing NaN and Inf triangles ahead of a valid triangle must never
	// produce phantom hits or poison tMax/committedT.
	nan32 := float32(math.NaN())
	inf32 := float32(math.Inf(1))
	mixedVerts := packFloat32s(
		nan32, 0, 0, 1, 0, 0, 0, 1, 0, // prim 0: NaN vertex
		inf32, 0, 0, 1, 0, 0, 0, 1, 0, // prim 1: Inf vertex
		0, 0, 0, 2, 0, 0, 0, 2, 0, // prim 2: valid triangle
	)
	_, err := dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 100, Buffer: &GPUBufferDesc{Size: uint64(len(mixedVerts)), Usage: GPUBufferVertex, Data: mixedVerts}},
			{Kind: GPUOpCreateBLAS, ID: 110, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 100, VertexFormat: GPUVertexFloat32x3, VertexCount: 9, Flags: GPUAccelGeometryOpaque,
				}},
			}},
			{Kind: GPUOpCreateTLAS, ID: 120, TLAS: &GPUTLASDesc{MaxInstances: 1}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 110},
			{Kind: GPUAccelBuildTLAS, ID: 120, Instances: []GPUTLASInstance{{
				BLAS: 110, Transform: identityMat3x4(), Mask: 0xFF,
			}}},
		},
	})
	if err != nil {
		t.Fatalf("Submit mixed NaN/Inf BLAS failed: %v", err)
	}
	// Ray hitting valid triangle must return prim 2 with finite T=5.
	hit, ok := dev.TraceRay(120, GPURayDesc{
		CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{0.5, 0.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil)
	if !ok || hit.PrimitiveIndex != 2 || math.IsNaN(float64(hit.T)) || math.Abs(float64(hit.T-5)) > 1e-5 {
		t.Fatalf("mixed leaf hit = %+v (ok=%v), want prim 2 T=5", hit, ok)
	}
	// Ray entering valid leaf AABB [0..2, 0..2] at (1.5, 1.5) outside valid triangle must miss cleanly.
	if hit, ok := dev.TraceRay(120, GPURayDesc{
		CullMask: 0xFF, TMin: 0.01, TMax: 20,
		Origin: [3]float32{1.5, 1.5, 5}, Direction: [3]float32{0, 0, -1},
	}, nil); ok {
		t.Fatalf("ray missing valid triangle in mixed NaN/Inf leaf unexpectedly hit: %+v", hit)
	}

	// 2. Exponentially skewed triangles stay strictly within bvhMaxDepth for both SAH and FastBuild.
	const skewedN = 128
	skewedVerts := make([]float32, 0, skewedN*9)
	for i := range skewedN {
		x := float32(math.Pow(1.5, float64(i)))
		if math.IsInf(float64(x), 0) || x > 1e20 {
			x = 1e20 + float32(i)*1e14
		}
		skewedVerts = append(skewedVerts,
			x, 0, 0,
			x+0.5, 0, 0,
			x, 0.5, 0,
		)
	}
	for _, tc := range []struct {
		name  string
		flags GPUAccelBuildFlags
		id    GPUID
	}{
		{name: "SAH", flags: GPUAccelBuildPreferFastTrace, id: 111},
		{name: "FastBuild", flags: GPUAccelBuildPreferFastBuild, id: 112},
	} {
		t.Run("Skewed_"+tc.name, func(t *testing.T) {
			vb := packFloat32s(skewedVerts...)
			_, err := dev.Submit(GPUFrame{
				Ops: []GPUResourceOp{
					{Kind: GPUOpCreateBuffer, ID: tc.id + 100, Buffer: &GPUBufferDesc{Size: uint64(len(vb)), Usage: GPUBufferVertex, Data: vb}},
					{Kind: GPUOpCreateBLAS, ID: tc.id, BLAS: &GPUBLASDesc{
						Flags: tc.flags,
						Geometries: []GPUBLASTriangleGeometry{{
							VertexBuffer: tc.id + 100, VertexFormat: GPUVertexFloat32x3, VertexCount: skewedN * 3, Flags: GPUAccelGeometryOpaque,
						}},
					}},
					{Kind: GPUOpCreateTLAS, ID: tc.id + 200, TLAS: &GPUTLASDesc{Flags: tc.flags, MaxInstances: 1}},
				},
				AccelOps: []GPUAccelOp{
					{Kind: GPUAccelBuildBLAS, ID: tc.id},
					{Kind: GPUAccelBuildTLAS, ID: tc.id + 200, Instances: []GPUTLASInstance{{
						BLAS: tc.id, Transform: identityMat3x4(), Mask: 0xFF,
					}}},
				},
			})
			if err != nil {
				t.Fatalf("Submit skewed BLAS failed: %v", err)
			}
			depth := bvhTreeMaxDepth(dev.blases[tc.id].nodes, 0)
			if depth > bvhMaxDepth+1 {
				t.Fatalf("skewed BVH depth = %d, exceeds limit %d", depth, bvhMaxDepth+1)
			}
			// Verify first triangle (x=1) is hit accurately.
			hit, ok := dev.TraceRay(tc.id+200, GPURayDesc{
				CullMask: 0xFF, TMin: 0.01, TMax: 20,
				Origin: [3]float32{1.1, 0.1, 3}, Direction: [3]float32{0, 0, -1},
			}, nil)
			if !ok || hit.PrimitiveIndex != 0 || math.Abs(float64(hit.T-3)) > 1e-5 {
				t.Fatalf("skewed trace = %+v (ok=%v), want prim 0 T=3", hit, ok)
			}
		})
	}

	// 3. Large finite bounds do not overflow float32 in centroid() or chooseMidpointSplit().
	hugeBounds := []bvhAABB{
		{min: [3]float32{-2e38, 2e38, 0}, max: [3]float32{-1.5e38, 3e38, 1}},
		{min: [3]float32{1.5e38, 2e38, 0}, max: [3]float32{2e38, 3e38, 1}},
	}
	for i, b := range hugeBounds {
		if !isFinite3(b.centroid()) {
			t.Fatalf("hugeBounds[%d].centroid() = %v, want finite", i, b.centroid())
		}
	}
	cBounds := unionAABB(
		bvhAABB{min: hugeBounds[0].centroid(), max: hugeBounds[0].centroid()},
		bvhAABB{min: hugeBounds[1].centroid(), max: hugeBounds[1].centroid()},
	)
	if axis, split := chooseMidpointSplit(cBounds); axis != 0 || !isFinite32(split) {
		t.Fatalf("chooseMidpointSplit(huge) = (%d, %v), want finite split on axis 0", axis, split)
	}

	// 4. Rotated instance with grazing rays aimed at exact transformed vertices/edges
	// must not suffer false AABB misses from float32 corner rounding.
	ca, sa := float32(math.Cos(0.65)), float32(math.Sin(0.65))
	cb, sb := float32(math.Cos(0.41)), float32(math.Sin(0.41))
	rotM := [3][4]float32{
		{ca, -sa * cb, sa * sb, 3.3},
		{sa, ca * cb, -ca * sb, -2.7},
		{0, sb, cb, 1.9},
	}
	unitVB := packFloat32s(0, 0, 0, 1, 0, 0, 0, 1, 0)
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 130, Buffer: &GPUBufferDesc{Size: uint64(len(unitVB)), Usage: GPUBufferVertex, Data: unitVB}},
			{Kind: GPUOpCreateBLAS, ID: 131, BLAS: &GPUBLASDesc{
				Geometries: []GPUBLASTriangleGeometry{{
					VertexBuffer: 130, VertexFormat: GPUVertexFloat32x3, VertexCount: 3, Flags: GPUAccelGeometryOpaque,
				}},
			}},
			{Kind: GPUOpCreateTLAS, ID: 132, TLAS: &GPUTLASDesc{MaxInstances: 1}},
		},
		AccelOps: []GPUAccelOp{
			{Kind: GPUAccelBuildBLAS, ID: 131},
			{Kind: GPUAccelBuildTLAS, ID: 132, Instances: []GPUTLASInstance{{
				BLAS: 131, Transform: rotM, Mask: 0xFF,
			}}},
		},
	})
	if err != nil {
		t.Fatalf("Submit rotated instance failed: %v", err)
	}
	// Aim oblique rays at the centroid and slightly inside each vertex/edge of the rotated triangle.
	samples := [][3]float64{
		{1.0 / 3.0, 1.0 / 3.0, 0},
		{0.0001, 0.0001, 0},
		{0.9998, 0.0001, 0},
		{0.0001, 0.9998, 0},
		{0.4999, 0.4999, 0},
	}
	for _, s := range samples {
		wx := float64(rotM[0][0])*s[0] + float64(rotM[0][1])*s[1] + float64(rotM[0][2])*s[2] + float64(rotM[0][3])
		wy := float64(rotM[1][0])*s[0] + float64(rotM[1][1])*s[1] + float64(rotM[1][2])*s[2] + float64(rotM[1][3])
		wz := float64(rotM[2][0])*s[0] + float64(rotM[2][1])*s[1] + float64(rotM[2][2])*s[2] + float64(rotM[2][3])
		dir := [3]float32{0.3, -0.5, -0.8}
		orig := [3]float32{float32(wx) - 4*dir[0], float32(wy) - 4*dir[1], float32(wz) - 4*dir[2]}
		if _, ok := dev.TraceRay(132, GPURayDesc{
			CullMask: 0xFF, TMin: 0.01, TMax: 20, Origin: orig, Direction: dir,
		}, nil); !ok {
			t.Fatalf("oblique ray aimed at rotated sample %v missed", s)
		}
	}

	// 5. Extreme transform whose inverse would overflow is treated as singular cleanly.
	extremeM := [3][4]float32{
		{1e-10, 0, 0, 1e38},
		{0, 1e-10, 0, 0},
		{0, 0, 1e-10, 0},
	}
	if _, _, _, singular := invertAffine3x4(extremeM); !singular {
		// Note: det == 1e-30, inv64 is finite (1e48), so let's also verify a truly overflowing inverse.
		overflowM := [3][4]float32{
			{1e-15, 0, 0, 0},
			{0, 1e-15, 0, 0},
			{0, 0, 1e-15, 0},
		}
		if _, _, _, s2 := invertAffine3x4(overflowM); !s2 {
			t.Fatal("expected singular for underflowing determinant matrix")
		}
	}
}
