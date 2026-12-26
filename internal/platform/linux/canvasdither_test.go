//go:build linux && !android

package linux

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/shader"
)

// ditherRaster returns the raster of d at value of node 1, drawn whole or, from
// another value, where that change damaged it, and whether it keeps the
// static part's pixels.
func ditherRaster(t testing.TB, d *driver.Drawing, from, value float64) (img *image.RGBA, static bool) {
	const scale = canvastest.Scale
	pw, ph := canvastest.RampWidth*scale, canvastest.RampHeight*scale
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: scale}}
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimCreateValue, Node: 1, Value: from}})
	v := &view{id: 1}
	w.views = []*view{nil, v}
	w.setCanvas(v, d)
	w.changedCanvases()
	w.rasterize(v, pw, ph, scale)
	defer func() { v.canvas.raster.release() }()
	v.canvas.whole = false
	if value != from {
		w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimSet, Node: 1, Value: value}})
		w.changedCanvases()
		if v.canvas.whole {
			t.Error("the change draws the whole canvas")
		}
		w.rasterize(v, pw, ph, scale)
	}
	return rasterImage(v.canvas.raster), v.canvas.raster.static != 0
}

func writePNG(name string, img image.Image) {
	if dir := os.Getenv("NSGO_CANVAS_PNG"); dir != "" {
		if f, err := os.Create(dir + "/linux-" + strings.ReplaceAll(name, " ", "-") + ".png"); err == nil {
			png.Encode(f, img)
			f.Close()
		}
	}
}

func checkRamp(t *testing.T, r canvastest.Ramp) {
	t.Helper()
	off, _ := ditherRaster(t, r.Drawing(nil, false, false), 0, 0)
	on, _ := ditherRaster(t, r.Drawing(nil, true, false), 0, 0)
	writePNG(r.Name+" off", off)
	writePNG(r.Name+" on", on)
	for _, f := range r.Check(off, on, canvastest.Scale) {
		t.Errorf("%s: %s", r.Name, f)
	}
	again, _ := ditherRaster(t, r.Drawing(nil, true, false), 0, 0)
	if !bytes.Equal(on.Pix, again.Pix) {
		t.Errorf("%s: the same drawing gives other pixels", r.Name)
	}
	// The rectangle moves over the ramp, whose pixels the raster keeps, and
	// then with a value under the ramp too, so the ramp is drawn again.
	d := r.Drawing(nil, true, true)
	whole, kept := ditherRaster(t, d, 60, 60)
	if !kept {
		t.Errorf("%s: no static part is kept", r.Name)
	}
	if part, _ := ditherRaster(t, d, 81, 60); !bytes.Equal(whole.Pix, part.Pix) {
		n, at := canvastest.DifferBy(whole, part, 0)
		t.Errorf("%s: over the kept part, %d pixels differ, the first at %v", r.Name, n, at)
	}
	split := d.Slots[0]
	under := *d
	under.Ops = append([]driver.DrawOp{{Kind: driver.DrawSave}, {Kind: driver.DrawBeginPath}, d.Ops[split.Op],
		{Kind: driver.DrawFill}, {Kind: driver.DrawRestore}}, d.Ops...)
	under.Slots = []driver.DrawSlot{split, split}
	under.Slots[0].Op, under.Slots[1].Op = 2, split.Op+5
	whole, _ = ditherRaster(t, &under, 60, 60)
	if part, _ := ditherRaster(t, &under, 81, 60); !bytes.Equal(whole.Pix, part.Pix) {
		n, at := canvastest.DifferBy(whole, part, 0)
		t.Errorf("%s: drawn again within what changed, %d pixels differ, the first at %v", r.Name, n, at)
	}
}

func TestCanvasDithersShadowsAndGradients(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	for _, r := range append(canvastest.ShadowRamps(), canvastest.GradientRamps()...) {
		checkRamp(t, r)
	}
}

func TestCanvasDithersShaderPaints(t *testing.T) {
	shadingPrograms(t) // skips without OpenGL
	ir, err := shader.CompileFragment([]byte(canvastest.RampShader))
	if err != nil {
		t.Fatal(err)
	}
	EnableCanvasShaders()
	for _, r := range canvastest.ShaderRamps(&driver.ShaderProgram{IR: ir}) {
		checkRamp(t, r) // on this thread, which holds the context
	}
}

// TestDitheredCanvasesKeepTheRest plays the shared samples dithered: what has
// no ramp keeps its pixels, and operators, clips and transforms still hold.
func TestDitheredCanvasesKeepTheRest(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	samples := append(canvastest.Samples(w, nil), canvastest.Split(w)...)
	for _, s := range samples {
		t.Run(s.Name, func(t *testing.T) {
			on := *s.Drawing
			on.Ops = append([]driver.DrawOp(nil), on.Ops...)
			for i := range on.Ops {
				on.Ops[i].SetDither(on.Ops[i].Kind.Paints())
			}
			off, got := playImage(w, s.Drawing, s.Width, s.Height), playImage(w, &on, s.Width, s.Height)
			writePNG(s.Name+" dithered", got)
			// Cairo draws a conic gradient as a mesh, up to a pixel off the
			// exact one, which shows around its center and on its seam.
			if n, at := canvastest.DifferBy(off, got, 8); n > 200 {
				t.Errorf("dithering moved %d pixels by more than 8 levels, the first at %v from %v to %v", n, at, off.RGBAAt(at.X, at.Y), got.RGBAAt(at.X, at.Y))
			}
		})
	}
}

// BenchmarkCanvasDither plays a page-sized gradient and a large card's shadow
// with dithering off and on.
func BenchmarkCanvasDither(b *testing.B) {
	if err := openLibs(); err != nil {
		b.Skip(err)
	}
	stops := []driver.GradientStop{{Color: driver.RGB(0x18181b)}, {Offset: 1, Color: driver.RGB(0x27272a)}}
	fill := func(g *driver.CanvasGradient) func(d *driver.Drawing) {
		return func(d *driver.Drawing) { d.SetFillGradient(g).FillRect(0, 0, 960, 540) }
	}
	for _, c := range []struct {
		name string
		draw func(d *driver.Drawing)
	}{
		{"linear", fill(driver.CanvasLinear(0, 0, 960, 540, stops...))},
		{"radial", fill(driver.CanvasRadial(480, 270, 0, 480, 270, 500, stops...))},
		{"conic", fill(driver.CanvasConic(0, 480, 270, stops...))},
		{"shadow", func(d *driver.Drawing) {
			d.SetShadow(driver.RGBA(0x000000, 0.2), 0, 8, 24).FillRect(320, 170, 320, 200)
		}},
		{"wide-shadow", func(d *driver.Drawing) {
			d.SetShadow(driver.RGBA(0x000000, 0.2), 0, 20, 80).FillRect(180, 120, 600, 300)
		}},
	} {
		for _, dither := range []bool{false, true} {
			name := c.name + "/off"
			if dither {
				name = c.name + "/on"
			}
			b.Run(name, func(b *testing.B) {
				w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: 2}}
				surface := cairoImageSurfaceCreate(0, 1920, 1080)
				defer cairoSurfaceDestroy(surface)
				cr := cairoCreate(surface)
				defer cairoDestroy(cr)
				cairoScale(cr, 2, 2)
				d := driver.NewDrawing(nil).SetDither(dither)
				c.draw(d)
				v := &view{drawing: d}
				for b.Loop() {
					w.playCanvas(v, cr, rect{w: 960, h: 540})
				}
			})
		}
	}
}
