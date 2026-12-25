//go:build darwin

package apple

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMetalGPUPresentMode checks that a macOS layer reports PresentImmediate alone beside VSync, and that a presenting frame's mode turns the CAMetalLayer's display sync off and on again.
func TestMetalGPUPresentMode(t *testing.T) {
	events := make(chan *driver.GPUEvent, 8)
	var layer *GPULayer
	withPool(func() {
		layer = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) { events <- ev })
		if layer != nil {
			layer.Resize(8, 8, 1)
		}
	})
	if layer == nil {
		t.Skip("Metal unavailable")
	}
	t.Cleanup(func() { withPool(layer.Release) })
	var ready *driver.GPUEvent
	select {
	case ready = <-events:
	case <-time.After(15 * time.Second):
		t.Fatal("no GPU event")
	}
	if ready.Kind != driver.GPUEventDeviceReady {
		t.Fatalf("first event = %+v, want the device ready", ready)
	}
	if !ready.Features.PresentImmediate || ready.Features.PresentMailbox {
		t.Fatalf("PresentImmediate %v, PresentMailbox %v; want true, false", ready.Features.PresentImmediate, ready.Features.PresentMailbox)
	}
	displaySync := func() bool {
		var on bool
		withPool(func() { on = objc.Send[bool](layer.Layer, sel("displaySyncEnabled")) })
		return on
	}
	if !displaySync() {
		t.Fatal("a new layer does not wait for the display")
	}
	present := func(mode driver.GPUPresentMode) {
		t.Helper()
		done := make(chan struct{})
		layer.Submit(driver.GPUFrame{
			Generation:  ready.Generation,
			Present:     true,
			PresentMode: mode,
			OnComplete:  func() { close(done) },
			Passes:      []driver.GPUPass{{ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}}}},
		})
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			t.Fatal("the presenting frame did not complete")
		}
	}
	present(driver.GPUPresentImmediate)
	if displaySync() {
		t.Error("a PresentImmediate frame left display sync on")
	}
	present(driver.GPUPresentVSync)
	if !displaySync() {
		t.Error("a PresentVSync frame left display sync off")
	}
}
