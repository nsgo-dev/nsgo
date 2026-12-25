//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/shader"
)

// playRamp plays d whole or, for one with a static part, from its lists, and
// then again within part, in points, unless it is empty.
func playRamp(t *testing.T, g *gfx, d *driver.Drawing, lists bool, part rectF) *image.RGBA {
	t.Helper()
	w := &window{scale: canvastest.Scale, animator: driver.NewAnimator(nil)}
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 1, Value: 60}})
	v := &view{id: 1, drawing: d}
	w.animator.BindCanvas(v.id, d.Slots)
	defer v.canvasCache.release()
	return drawImage(t, g, canvastest.RampWidth, canvastest.RampHeight, func(p *painter) {
		draw := func() {
			if lists {
				p.canvas(v, canvastest.RampWidth, canvastest.RampHeight)
			} else {
				p.playCanvas(v, w.animator.CanvasOps(v.id, d), canvastest.RampWidth, canvastest.RampHeight)
			}
		}
		draw()
		if part != (rectF{}) {
			p.pushClipRect(part)
			white := colorF{1, 1, 1, 1}
			p.dc.call(rtClear, uintptr(unsafe.Pointer(&white)))
			draw()
			p.pop()
		}
	}, w)
}

// TestCanvasDithersShaderPaints draws the shader ramps through Direct3D, played
// whole, in part and from command lists.
func TestCanvasDithersShaderPaints(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	(*window)(nil).EnableCanvasShaders()
	ir, err := shader.CompileFragment([]byte(canvastest.RampShader))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range canvastest.ShaderRamps(&driver.ShaderProgram{IR: ir}) {
		off, on := playRamp(t, g, r.Drawing(nil, false, false), false, rectF{}), playRamp(t, g, r.Drawing(nil, true, false), false, rectF{})
		if dir := os.Getenv("NSGO_CANVAS_PNG"); dir != "" {
			for name, img := range map[string]*image.RGBA{"off": off, "on": on} {
				if f, err := os.Create(dir + "/windows-" + strings.ReplaceAll(r.Name, " ", "-") + "-" + name + ".png"); err == nil {
					png.Encode(f, img)
					f.Close()
				}
			}
		}
		for _, f := range r.Check(off, on, canvastest.Scale) {
			t.Errorf("%s: %s", r.Name, f)
		}
		if again := playRamp(t, g, r.Drawing(nil, true, false), false, rectF{}); !bytes.Equal(on.Pix, again.Pix) {
			t.Errorf("%s: the same drawing gives other pixels", r.Name)
		}
		d := r.Drawing(nil, true, true)
		if whole, lists := playRamp(t, g, d, false, rectF{}), playRamp(t, g, d, true, rectF{}); !bytes.Equal(whole.Pix, lists.Pix) {
			n, at := canvastest.DifferBy(whole, lists, 0)
			t.Errorf("%s: from its lists, %d pixels differ, the first at %v", r.Name, n, at)
		}
		// From a pixel off the pattern's period.
		if part := playRamp(t, g, d, false, rectF{81.5, 46.5, 305.5, 173.5}); !bytes.Equal(playRamp(t, g, d, false, rectF{}).Pix, part.Pix) {
			t.Errorf("%s: a part drawn again differs", r.Name)
		}
	}
}

// TestCanvasLeavesShadowsAndGradientsToDirect2D has the other ramps of a
// dithered drawing come out as before.
func TestCanvasLeavesShadowsAndGradientsToDirect2D(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	for _, r := range append(canvastest.ShadowRamps(), canvastest.GradientRamps()...) {
		off, on := playRamp(t, g, r.Drawing(nil, false, false), false, rectF{}), playRamp(t, g, r.Drawing(nil, true, false), false, rectF{})
		if !bytes.Equal(off.Pix, on.Pix) {
			t.Errorf("%s: dithering changed it", r.Name)
		}
	}
}
