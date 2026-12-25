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

// TestWebGPUColorTargetsKeepTheirOwnState draws to three targets on WebGPU, when the browser has it, and on WebGL 2.
func TestWebGPUColorTargetsKeepTheirOwnState(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUColorTargetsWGSL)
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
			t.Logf("%v, %d color attachments", v.gpu.ctrl.Backend, ready.Limits.MaxColorAttachments)
			if ready.Limits.MaxColorAttachments < 3 {
				t.Skip("this browser shares one blend state between draw buffers")
			}
			f := testhost.ColorTargetsFrame(ready.Generation, driver.GPUShaderStage{IR: prog.IR})
			f.ViewID = v.id
			s.SubmitGPU(f)
			var got []*driver.GPUEvent
			for readbacks := 0; readbacks < 3; {
				ev := next("the readbacks")
				got = append(got, ev)
				if ev.Kind == driver.GPUEventError {
					break
				}
				if ev.Kind == driver.GPUEventReadback {
					readbacks++
				}
			}
			if err := testhost.CheckColorTargets(got); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestWebGL2DrawsAddTheirBases draws from vertices and instances past the first on WebGL 2, whose gl_VertexID and gl_InstanceID leave out what the backend emulates.
func TestWebGL2DrawsAddTheirBases(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(testhost.GPUDrawBasesWGSL)
	if err != nil {
		t.Fatal(err)
	}
	defer func(prev bool) { gpuForceWebGL2 = prev }(gpuForceWebGL2)
	gpuForceWebGL2 = true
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
				f, err := testhost.DrawBasesFrame(ev.Generation, func(vertex string) (driver.GPUShaderStage, error) {
					ir, err := prog.SelectEntries(vertex, "fs_main", "")
					return driver.GPUShaderStage{IR: ir}, err
				})
				if err != nil {
					t.Fatal(err)
				}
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
	if err := testhost.CheckDrawBases(got); err != nil {
		t.Error(err)
	}
}
