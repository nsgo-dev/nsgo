//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebGPUFloatTexturesKeepTheirBits uploads, draws and reads back each float format on WebGPU, when the browser has it, and on WebGL 2.
func TestWebGPUFloatTexturesKeepTheirBits(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUFloatCopyWGSL)
	if err != nil {
		t.Fatal(err)
	}
	prevForce := gpuForceWebGL2
	defer func() { gpuForceWebGL2 = prevForce }()
	for _, tc := range []struct {
		name   string
		webgl2 bool
	}{{"preferred", false}, {"webgl2", true}} {
		t.Run(tc.name, func(t *testing.T) {
			gpuForceWebGL2 = tc.webgl2
			s := &surface{doc: doc}
			s.env.PixelRatio = 1
			v := s.create(2, driver.KindGPU)
			v.size = driver.Size{Width: 4, Height: 4}
			doc.Get("body").Call("appendChild", v.el)
			defer func() {
				v.gpu.release()
				v.el.Call("remove")
			}()
			events := make(chan *driver.GPUEvent, 16)
			v.gpu.onEvent = func(ev *driver.GPUEvent) { events <- ev }
			next := func(what string) *driver.GPUEvent {
				t.Helper()
				select {
				case ev := <-events:
					return ev
				case <-time.After(5 * time.Second):
					t.Fatalf("timed out waiting for %s", what)
					return nil
				}
			}
			s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
			s.initPendingGPUs()
			ready := next("the device")
			if ready.Kind != driver.GPUEventDeviceReady {
				t.Fatalf("first event: %+v", ready)
			}
			t.Logf("%v, %v", v.gpu.ctrl.Backend, ready.Features.FormatUsages)
			if ready.Features.ExtendedFormatUsage(driver.GPUFormatRGBA32Float)&driver.GPUFormatSampled == 0 {
				t.Error("RGBA32Float cannot be sampled")
			}
			f := testhost.FloatCopyFrame(ready.Generation, ready.Features, driver.GPUShaderStage{IR: prog.IR})
			f.ViewID = v.id
			s.SubmitGPU(f)
			var got []*driver.GPUEvent
			for readbacks := 0; readbacks < len(f.Passes); {
				ev := next("the readbacks")
				got = append(got, ev)
				if ev.Kind == driver.GPUEventError {
					break
				}
				if ev.Kind == driver.GPUEventReadback {
					readbacks++
				}
			}
			if err := testhost.CheckFloatCopies(ready.Features, got); err != nil {
				t.Error(err)
			}
		})
	}
}
