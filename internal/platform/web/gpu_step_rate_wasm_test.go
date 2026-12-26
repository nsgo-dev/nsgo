//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebGPUStepRate draws with a step rate of 2 on WebGL 2, and checks that WebGPU, when the browser has it, reports that it has none.
func TestWebGPUStepRate(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUStepRateWGSL)
	if err != nil {
		t.Fatal(err)
	}
	defer func(prev bool) { gpuForceWebGL2 = prev }(gpuForceWebGL2)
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
			s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
			s.initPendingGPUs()
			var got []*driver.GPUEvent
			for timeout := time.After(10 * time.Second); ; {
				select {
				case ev := <-events:
					got = append(got, ev)
					switch ev.Kind {
					case driver.GPUEventDeviceReady:
						t.Log(v.gpu.ctrl.Backend)
						webgl2 := v.gpu.ctrl.Backend == webgl.BackendWebGL2
						if ev.Features.InstanceStepRate != webgl2 {
							t.Errorf("InstanceStepRate %t, want %t", ev.Features.InstanceStepRate, webgl2)
						}
						if !webgl2 {
							return
						}
						f := testhost.StepRateFrame(ev.Generation, driver.GPUShaderStage{IR: prog.IR})
						f.ViewID = v.id
						s.SubmitGPU(f)
						continue
					case driver.GPUEventReadback, driver.GPUEventError:
					default:
						continue
					}
				case <-timeout:
				}
				break
			}
			if err := testhost.CheckStepRate(got); err != nil {
				t.Error(err)
			}
		})
	}
}
