//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestD3D11ColorTargetsKeepTheirOwnState(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUColorTargetsWGSL)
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
	if ready.Limits.MaxColorAttachments < 3 {
		t.Skipf("this device reports MaxColorAttachments %d", ready.Limits.MaxColorAttachments)
	}
	ctrl.Submit(testhost.ColorTargetsFrame(ready.Generation, driver.GPUShaderStage{IR: prog.IR}))
	if err := testhost.CheckColorTargets(events); err != nil {
		t.Error(err)
	}
}

func TestD3D11FloatTexturesKeepTheirBits(t *testing.T) {
	if !gpuAvailable() {
		t.Skip("Direct3D 11 or D3DCompile unavailable")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUFloatCopyWGSL)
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
	ctrl.Submit(testhost.FloatCopyFrame(ready.Generation, ready.Features, driver.GPUShaderStage{IR: prog.IR}))
	if err := testhost.CheckFloatCopies(ready.Features, events); err != nil {
		t.Error(err)
	}
}
