//go:build darwin && !ios

package nsgotest

import (
	"image"
	"image/color"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowlessShaderOffscreen(t *testing.T) {
	requireWindowlessHost(t)
	inner, err := core.CompileShader(`package main
func Fragment(dst vec4, pos vec2) vec4 { return image0At(pos).grba }
`)
	if err != nil {
		t.Fatal(err)
	}
	outer, err := core.CompileShader(`package main
func Fragment(dst vec4, pos vec2) vec4 { return image0At(pos).brga }
`)
	if err != nil {
		t.Fatal(err)
	}
	size := core.Size{Width: 2, Height: 1}
	render := func(id uint64, red uint8) {
		pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
		pixels.SetRGBA(0, 0, color.RGBA{R: red, A: 255})
		src := core.ImageSource{Pixels: pixels}
		layer := &core.Drawing{}
		layer.DrawImage(src, 0, 0)
		layer.DrawShader(inner.Paint(nil, src), 1, 0, 1, 1)
		off := &driver.OffscreenCanvas{ID: id, Version: 1, Size: size, Scale: 1, Drawing: layer}
		d := &core.Drawing{}
		d.DrawShader(outer.Paint(nil, core.ImageSource{Offscreen: off}), 0, 0, 2, 1)
		img, err := Render(d, size, 1)
		if err != nil {
			t.Errorf("render %d: %v", id, err)
			return
		}
		if got := img.RGBAAt(0, 0); got != (color.RGBA{G: red, A: 255}) {
			t.Errorf("render %d: shaded DrawImage = %v, want green %d", id, got, red)
		}
		if got := img.RGBAAt(1, 0); got != (color.RGBA{B: red, A: 255}) {
			t.Errorf("render %d: chained DrawShader = %v, want blue %d", id, got, red)
		}
	}
	// Neither Metal pipeline has compiled yet. There is no second frame to redraw.
	render(1, 255)
	// Both kinds of pixel input must stay off the main thread's frame cache.
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() { render(uint64(i+2), uint8(40+i*50)) })
	}
	wg.Wait()
}

func TestWindowlessShaderOffscreenMeshCycle(t *testing.T) {
	requireWindowlessHost(t)
	size := core.Size{Width: 4, Height: 4}
	d := &core.Drawing{}
	off := &driver.OffscreenCanvas{ID: 1, Version: 1, Size: size, Scale: 1, Drawing: d}
	d.DrawVertices(core.ImageSource{Offscreen: off}, []driver.CanvasVertex{
		{}, {Position: core.Point{X: 4}}, {Position: core.Point{Y: 4}},
	})
	if _, err := Render(d, size, 1); err == nil {
		t.Fatal("mesh sampling its own offscreen drawing did not report a cycle")
	}
}
