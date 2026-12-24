//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

// mountWebGL2View mounts a w×h KindGPU view on the forced WebGL 2 backend and returns the surface, the view and the events it reports; it skips outside a browser with WebGL 2.
func mountWebGL2View(t *testing.T, id driver.NodeID, w, h float64) (*surface, *view, *[]*driver.GPUEvent) {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !probeWebGL2(js.Global()) {
		t.Skip("WebGL 2 is not available in this browser environment")
	}
	prevForce := gpuForceWebGL2
	gpuForceWebGL2 = true
	t.Cleanup(func() { gpuForceWebGL2 = prevForce })

	s := &surface{doc: doc}
	s.env.PixelRatio = 1
	v := s.create(id, driver.KindGPU)
	v.size = driver.Size{Width: driver.Points(w), Height: driver.Points(h)}
	doc.Get("body").Call("appendChild", v.el)
	t.Cleanup(func() {
		if v.gpu != nil {
			v.gpu.release()
		}
		v.el.Call("remove")
	})
	s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
	s.initPendingGPUs()
	g := v.gpu
	if g == nil || g.ctrl.State != webgl.StateReady || g.ctrl.Backend != webgl.BackendWebGL2 {
		t.Fatalf("expected WebGL 2 backend ready, got %+v", g)
	}
	events := &[]*driver.GPUEvent{}
	g.onEvent = func(ev *driver.GPUEvent) { *events = append(*events, ev) }
	return s, v, events
}

// webGL2Readbacks fails the test on any error event and returns the pixels of each readback by ID.
func webGL2Readbacks(t *testing.T, events []*driver.GPUEvent) map[uint64][]byte {
	t.Helper()
	out := map[uint64][]byte{}
	for _, ev := range events {
		switch ev.Kind {
		case driver.GPUEventError:
			t.Fatalf("unexpected GPUEventError: code=%d msg=%q", ev.ErrorCode, ev.Message)
		case driver.GPUEventReadback:
			if ev.Message != "" {
				t.Fatalf("readback %d failed: %s", ev.ReadbackID, ev.Message)
			}
			out[ev.ReadbackID] = ev.Pixels
		}
	}
	return out
}
