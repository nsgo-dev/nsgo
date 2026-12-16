package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAccelScopeCleanupOnUnmount(t *testing.T) {
	var (
		show *core.Signal[bool]
		blas *gpu.BLAS
		tlas *gpu.TLAS
		bg   *gpu.BindGroup
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, true)
		return core.Show{
			When: func() bool { return show.Get() },
			Then: func(cx *core.Scope) core.Node {
				return gpu.View(cx, gpu.ViewProps{
					TestID: "rt-view",
					Style:  core.Style{Width: core.Pt(32), Height: core.Pt(32)},
					OnReady: func(dev *gpu.Device) {
						if !dev.SupportsRayQuery() {
							t.Fatal("headless gpu.View should support RayQuery")
						}
						if dev.SupportsHardwareRayQuery() || dev.Features().RayQueryHardware {
							t.Fatal("headless gpu.View should report RayQueryHardware false")
						}
						vb, err := dev.CreateBuffer(cx, gpu.BufferDesc{
							Usage: gpu.UsageVertex,
							Data:  packFloat32s(0, 0, 0, 1, 0, 0, 0, 1, 0),
						})
						if err != nil {
							t.Fatalf("CreateBuffer: %v", err)
						}
						blas, err = dev.CreateBLAS(cx, gpu.BLASDesc{
							Label:      "tri",
							Flags:      gpu.AccelBuildAllowUpdate,
							Geometries: []gpu.BLASTriangleGeometry{{VertexBuffer: vb, VertexCount: 3, Flags: gpu.AccelGeometryOpaque}},
						})
						if err != nil {
							t.Fatalf("CreateBLAS: %v", err)
						}
						tlas, err = dev.CreateTLAS(cx, gpu.TLASDesc{
							Label:        "scene",
							Flags:        gpu.AccelBuildAllowUpdate,
							MaxInstances: 1,
						})
						if err != nil {
							t.Fatalf("CreateTLAS: %v", err)
						}
						bgl, err := dev.CreateBindGroupLayout(cx, []gpu.BindGroupLayoutEntry{
							{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingAccelerationStructure},
						})
						if err != nil {
							t.Fatalf("CreateBindGroupLayout: %v", err)
						}
						bg, err = dev.CreateBindGroup(cx, bgl, []gpu.BindGroupEntry{{Binding: 0, TLAS: tlas}})
						if err != nil {
							t.Fatalf("CreateBindGroup: %v", err)
						}
						enc := dev.BeginEncoder()
						if err := enc.BuildBLAS(blas); err != nil {
							t.Fatalf("BuildBLAS: %v", err)
						}
						if err := enc.BuildTLAS(tlas, []gpu.TLASInstance{{
							BLAS:      blas,
							Transform: gpu.IdentityTransform(),
							Mask:      0xFF,
						}}); err != nil {
							t.Fatalf("BuildTLAS: %v", err)
						}
						dev.Submit(enc.Finish())
					},
				})
			},
		}
	})

	app.Settle()
	if blas == nil || !blas.Valid() || tlas == nil || !tlas.Valid() || bg == nil || !bg.Valid() {
		t.Fatalf("expected live BLAS/TLAS/BG after mount: blas=%v tlas=%v bg=%v", blas, tlas, bg)
	}
	frames := app.GPUFrames()
	if len(frames) == 0 || frames[0].AccelOpsCount != 2 {
		t.Fatalf("expected recorded frame with 2 accel ops, got %+v", frames)
	}

	// Unmounting the view disposes cx and closes BLAS, TLAS, and BindGroup.
	app.Post(func() { show.Set(false) })
	app.Settle()
	if blas.Valid() || tlas.Valid() || bg.Valid() {
		t.Fatalf("expected BLAS/TLAS/BG closed on scope disposal: blas=%v tlas=%v bg=%v", blas.Valid(), tlas.Valid(), bg.Valid())
	}
}
