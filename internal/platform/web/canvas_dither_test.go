//go:build js && wasm

package web

import (
	"bytes"
	goimage "image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/shader"
)

// TestCanvasDithersShaderPaints draws the shader ramps through WebGL, whole and
// where a moving rectangle over them damaged the canvas.
func TestCanvasDithersShaderPaints(t *testing.T) {
	ir, err := shader.CompileFragment([]byte(canvastest.RampShader))
	if err != nil {
		t.Fatal(err)
	}
	draw := func(d *driver.Drawing, from float64, move bool) *goimage.RGBA {
		s, _ := canvasZoomSurface(t)
		s.EnableCanvasShaders()
		s.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 1, Value: from}})
		v := mountCanvas(s, 20, 21, 1, canvastest.RampWidth, canvastest.RampHeight)
		s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemCanvas, ID: 21, Drawing: d}}})
		s.changedCanvases()
		if move {
			s.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimSet, Node: 1, Value: 60}})
			s.changedCanvases()
		}
		return canvasPixels(v)
	}
	for _, r := range canvastest.ShaderRamps(&driver.ShaderProgram{IR: ir}) {
		off, on := draw(r.Drawing(nil, false, false), 0, false), draw(r.Drawing(nil, true, false), 0, false)
		for _, f := range r.Check(off, on, canvastest.Scale) {
			t.Errorf("%s: %s", r.Name, f)
		}
		if again := draw(r.Drawing(nil, true, false), 0, false); !bytes.Equal(on.Pix, again.Pix) {
			t.Errorf("%s: the same drawing gives other pixels", r.Name)
		}
		d := r.Drawing(nil, true, true)
		whole, moved := draw(d, 60, false), draw(d, 83, true)
		if n, at := canvastest.DifferBy(whole, moved, 0); n > 0 {
			t.Errorf("%s: a partial redraw differs from a full one in %d pixels, the first at %v", r.Name, n, at)
		}
	}
}
