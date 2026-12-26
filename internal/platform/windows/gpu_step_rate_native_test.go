//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestD3D11StepRate(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUStepRateWGSL)
	if err != nil {
		t.Fatal(err)
	}
	var events []*driver.GPUEvent
	ctrl := newD3DGPUController(&d3d11NativeOps{scaleFn: func() float32 { return 1 }}, func(ev *driver.GPUEvent) { events = append(events, ev) })
	defer ctrl.Release()
	ctrl.Configure(driver.GPUViewConfig{ColorFormat: driver.GPUFormatBGRA8Unorm, SampleCount: 1})
	if !ctrl.MountOrResize(4, 4) {
		t.Fatal("MountOrResize failed")
	}
	var ready *driver.GPUEvent
	for _, ev := range events {
		if ev.Kind == driver.GPUEventDeviceReady {
			ready = ev
		}
	}
	if ready == nil {
		t.Fatal("no GPUEventDeviceReady")
	}
	if !ready.Features.InstanceStepRate {
		t.Error("the device reports no InstanceStepRate")
	}
	ctrl.Submit(testhost.StepRateFrame(ready.Generation, driver.GPUShaderStage{IR: prog.IR}))
	if err := testhost.CheckStepRate(events); err != nil {
		t.Error(err)
	}
}
