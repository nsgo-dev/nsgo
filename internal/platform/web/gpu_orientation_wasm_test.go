//go:build js && wasm

package web

import (
	"errors"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

// webgl2Host makes a WebGL 2 device on a canvas of its own, as the web has no other headless device.
type webgl2Host struct{}

type webgl2Headless struct {
	*webgl.Backend
	ready *driver.GPUEvent
}

func (h webgl2Headless) Ready() *driver.GPUEvent { return h.ready }
func (h webgl2Headless) Wait()                   {}
func (h webgl2Headless) Release()                { h.Destroy() }

func (webgl2Host) NewGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (driver.GPUHeadless, error) {
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", width)
	canvas.Set("height", height)
	gl := canvas.Call("getContext", "webgl2", webgl.ContextAttributes(cfg))
	if !gl.Truthy() {
		return nil, errors.New("no WebGL 2 context")
	}
	ctrl := webgl.NewController(1)
	ctrl.Configure(cfg)
	ctrl.Width, ctrl.Height = width, height
	b := webgl.New(gl, ctrl, emit, webgl.Options{})
	return webgl2Headless{b, b.MarkReady()}, nil
}

// TestWebGL2KeepsTheTopRowFirst holds the WebGL 2 fallback to the software device's orientation (#5488). Run in a browser with: nsgo test -target web ./internal/platform/web
func TestWebGL2KeepsTheTopRowFirst(t *testing.T) {
	if !js.Global().Get("document").Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !probeWebGL2(js.Global()) {
		t.Skip("WebGL 2 is not available in this browser environment")
	}
	prev := driver.GPUHeadlessHost
	driver.GPUHeadlessHost = webgl2Host{}
	defer func() { driver.GPUHeadlessHost = prev }()
	r, err := gpu.NewHardwareRenderer(gputest.Width, gputest.Height, gpu.FormatUndefined)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	gputest.CheckOrientation(t, r)
}
