//go:build darwin

package apple

import (
	"bytes"
	"image"
	"image/color"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// rampContexts draws d in each kind of context a canvas plays in, moving none
// of its bound values.
var rampContexts = []struct {
	name string
	draw func(t *testing.T, d *driver.Drawing) *image.RGBA
}{
	{"content layer", func(t *testing.T, d *driver.Drawing) *image.RGBA {
		return play(t, "dither", d, canvastest.RampWidth, canvastest.RampHeight, false)
	}},
	{"flipped content layer", func(t *testing.T, d *driver.Drawing) *image.RGBA {
		return play(t, "dither", d, canvastest.RampWidth, canvastest.RampHeight, true)
	}},
	{"asynchronous content layer", func(t *testing.T, d *driver.Drawing) *image.RGBA {
		return playLayer(canvastest.RampWidth, canvastest.RampHeight, false, true, func(ctx uintptr, baseUp bool) {
			Play(ctx, d, d.Ops, CanvasHost{Ratio: canvastest.Scale, BaseUp: baseUp})
		})
	}},
	{"kept layer", func(t *testing.T, d *driver.Drawing) *image.RGBA {
		return playLayer(canvastest.RampWidth, canvastest.RampHeight, false, false, func(ctx uintptr, baseUp bool) {
			l := NewCanvasLayer(ctx, d, d.Ops, driver.CanvasSplit{At: len(d.Ops)}, canvastest.RampWidth, canvastest.RampHeight,
				canvastest.Scale, CanvasHost{Ratio: canvastest.Scale, BaseUp: baseUp})
			if l == nil {
				t.Fatal("no layer")
			}
			defer l.Release()
			l.Draw(ctx, canvastest.RampWidth, canvastest.RampHeight)
		})
	}},
}

func checkRamp(t *testing.T, r canvastest.Ramp) {
	t.Helper()
	name := strings.ReplaceAll(r.Name, " ", "-")
	off := play(t, name+"-off", r.Drawing(TextEngine{}, false, false), canvastest.RampWidth, canvastest.RampHeight, false)
	d := r.Drawing(TextEngine{}, true, false)
	on := play(t, name+"-on", d, canvastest.RampWidth, canvastest.RampHeight, false)
	for _, f := range r.Check(off, on, canvastest.Scale) {
		t.Errorf("%s: %s", r.Name, f)
	}
	checkReplays(t, r.Name, d, on, 0)
}

// checkReplays draws d, which a content layer shows as on, in the other kinds
// of context and in part. A part drawn again may be up to levels off.
func checkReplays(t *testing.T, name string, d *driver.Drawing, on *image.RGBA, levels int) {
	t.Helper()
	for _, c := range rampContexts {
		if got := c.draw(t, d); !bytes.Equal(got.Pix, on.Pix) {
			n, at := canvastest.DifferBy(on, got, 0)
			t.Errorf("%s: in a %s, %d pixels differ, the first at %v", name, c.name, n, at)
		}
	}

	// A part drawn again, from a pixel off the pattern's period, as a damaged
	// layer is.
	const w, h, scale = canvastest.RampWidth, canvastest.RampHeight, canvastest.Scale
	draw := func(d *driver.Drawing, part *image.Rectangle) *image.RGBA {
		ctx, img := bitmap(w, h)
		defer Release(ctx)
		DrawTopDown(ctx, h, true, func(baseUp bool) {
			host := CanvasHost{Ratio: scale, BaseUp: baseUp, shadowScale: scale}
			Play(ctx, d, d.Ops, host)
			if part != nil {
				b := Rect(float64(part.Min.X)/scale, float64(part.Min.Y)/scale, float64(part.Dx())/scale, float64(part.Dy())/scale)
				cgContextBeginPath(ctx)
				cgContextAddRect(ctx, b)
				cgContextClip(ctx)
				cgContextClearRect(ctx, b)
				p := CGColor(driver.RGB(0xffffff))
				cgContextSetFillColor(ctx, p)
				cgContextFillRect(ctx, b)
				Release(p)
				Play(ctx, d, d.Ops, host)
			}
		})
		return img
	}
	part := image.Rect(163, 93, 611, 347)
	whole, again := draw(d, nil), draw(d, &part)
	// Core Graphics itself draws a slanted edge up to two levels otherwise
	// under another clip, dithered or not. The shape without its shadow tells
	// where its edges are.
	bare := *d
	bare.Ops = slices.DeleteFunc(slices.Clone(d.Ops), func(op driver.DrawOp) bool { return op.Kind == driver.DrawShadow })
	var shape *image.RGBA
	if len(bare.Ops) < len(d.Ops) {
		shape = draw(&bare, nil)
	}
	for y := range whole.Rect.Dy() {
		for x := range whole.Rect.Dx() {
			got, want := again.RGBAAt(x, y), whole.RGBAAt(x, y)
			if differ(got, want) > levels && (shape == nil || !onEdge(shape, x, y) || differ(got, want) > 2) {
				t.Errorf("%s: a part drawn again differs at %d, %d: %v, not %v", name, x, y, got, want)
				return
			}
		}
	}
}

// onEdge reports whether the pixels around x, y in img are not all one color.
func onEdge(img *image.RGBA, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if at := image.Pt(x+dx, y+dy); at.In(img.Rect) && img.RGBAAt(at.X, at.Y) != img.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}

// differ returns the levels a and b are apart in the channel they differ in
// most.
func differ(a, b color.RGBA) int {
	d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B), d(a.A, b.A))
}

func TestCanvasDithersShadows(t *testing.T) {
	ensureCanvas()
	for _, r := range canvastest.ShadowRamps() {
		checkRamp(t, r)
	}
}

// TestCanvasDithersTextShadows casts the shadows of texts, whose masks a second
// player draws: they lie, lean and turn as the ones Core Graphics casts.
func TestCanvasDithersTextShadows(t *testing.T) {
	ensureCanvas()
	const w, h = canvastest.RampWidth, canvastest.RampHeight
	// PingFang has no italic face, so its glyphs lean by a matrix.
	slanted := driver.Font{Family: "PingFang SC", Size: 60, Italic: true}
	red, blue := driver.GradientStop{Color: driver.RGB(0xff0000)}, driver.GradientStop{Offset: 1, Color: driver.RGB(0x0000ff)}
	for _, c := range []struct {
		name string
		draw func(d *driver.Drawing)
	}{
		{"upright", func(d *driver.Drawing) { d.FillText("Hill", 30, 100, driver.Font{Size: 60, Weight: 700}) }},
		{"slanted", func(d *driver.Drawing) { d.FillText("山川日", 30, 100, slanted) }},
		{"stroked", func(d *driver.Drawing) { d.SetLineWidth(2).StrokeText("山川日", 30, 100, slanted) }},
		{"outlines", func(d *driver.Drawing) {
			d.SetTextRendering(driver.TextRenderingGeometricPrecision).FillText("山川日", 30, 100, slanted)
		}},
		{"gradient", func(d *driver.Drawing) {
			d.SetFillGradient(driver.CanvasLinear(0, 0, w, 0, red, blue)).FillText("山川日", 30, 100, slanted)
		}},
		{"emoji", func(d *driver.Drawing) { d.FillText("😀a", 30, 100, driver.Font{Size: 60}) }},
		{"turned", func(d *driver.Drawing) {
			d.Translate(60, 40).Rotate(0.3).Scale(1.4, 0.9).FillText("山Hi", 0, 60, slanted)
		}},
	} {
		record := func(dither bool) *driver.Drawing {
			d := driver.NewDrawing(TextEngine{}).SetDither(dither).SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, w, h)
			c.draw(d.SetShadow(driver.RGBA(0x000000, 0.5), 12, 40, 14).SetFillColor(driver.RGB(0x3366cc)).SetStrokeColor(driver.RGB(0x3366cc)))
			return d
		}
		d := record(true)
		off, on := play(t, "text-"+c.name+"-off", record(false), w, h, false), play(t, "text-"+c.name+"-on", d, w, h, false)
		if bytes.Equal(off.Pix, on.Pix) {
			t.Errorf("%s: dithering changed nothing", c.name)
		}
		// The two blurs, one a little narrower than a Gaussian and one a
		// little wider, are up to 9 levels apart here. A shadow that leans
		// otherwise is 24 or more off.
		if n, at := canvastest.DifferBy(off, on, 12); n > 0 {
			t.Errorf("%s: dithering moved %d pixels by more than 12 levels, the first at %v from %v to %v", c.name, n, at,
				off.RGBAAt(at.X, at.Y), on.RGBAAt(at.X, at.Y))
		}
		// A part's shadow has a smaller mask, on which Core Graphics may draw
		// the glyphs' slanted edges a little otherwise, as macOS 26 does. That
		// takes a pixel over its dithering threshold here and there.
		checkReplays(t, c.name, d, on, 1)
	}
}

func TestCanvasDithersShaderPaints(t *testing.T) {
	ensureCanvas()
	for _, r := range canvastest.ShaderRamps(compilePrograms(t, true, canvastest.RampShader)[0]) {
		checkRamp(t, r)
	}
}

// TestCanvasLeavesGradientsToCoreGraphics has a dithered drawing's gradients
// come out as before: Core Graphics dithers them itself.
func TestCanvasLeavesGradientsToCoreGraphics(t *testing.T) {
	ensureCanvas()
	for _, r := range canvastest.GradientRamps() {
		draw := func(dither bool) []byte {
			return play(t, "gradient", r.Drawing(TextEngine{}, dither, false), canvastest.RampWidth, canvastest.RampHeight, false).Pix
		}
		if !bytes.Equal(draw(false), draw(true)) {
			t.Errorf("%s: dithering changed it", r.Name)
		}
	}
}

// TestDitheredShadowsKeepTheirSize casts the shadow sample's shadows, which a
// dithered drawing blurs itself, where Core Graphics casts them.
func TestDitheredShadowsKeepTheirSize(t *testing.T) {
	const w, h, scale = canvastest.ShadowWidth, canvastest.ShadowHeight, canvastest.Scale
	for _, s := range canvastest.Shadows(TextEngine{}) {
		for i := range s.Drawing.Ops {
			s.Drawing.Ops[i].SetDither(s.Drawing.Ops[i].Kind.Paints())
		}
		for _, flipped := range []bool{false, true} {
			for _, f := range canvastest.CheckShadow(play(t, "dithered-shadow", s.Drawing, w, h, flipped), s, scale) {
				t.Errorf("%s, flipped %v: %s", s.Name, flipped, f)
			}
		}
	}
}

// TestDitheredCanvasesKeepTheRest plays the shared samples dithered: what has
// no soft shadow keeps its pixels, and clips, operators, dashes and transforms
// hold in the shadows' masks.
func TestDitheredCanvasesKeepTheRest(t *testing.T) {
	ensureCanvas()
	for _, s := range append(canvastest.Samples(TextEngine{}, nil), canvastest.Split(TextEngine{})...) {
		off := play(t, s.Name, s.Drawing, s.Width, s.Height, false)
		on := *s.Drawing
		on.Ops = append([]driver.DrawOp(nil), on.Ops...)
		for i := range on.Ops {
			on.Ops[i].SetDither(on.Ops[i].Kind.Paints())
		}
		got := play(t, s.Name+"-dithered", &on, s.Width, s.Height, false)
		// Core Graphics' blur is a little narrower than a Gaussian, and the
		// dithered one a little wider.
		if n, at := canvastest.DifferBy(off, got, 12); n > 0 {
			t.Errorf("%s: dithering moved %d pixels by more than 12 levels, the first at %v from %v to %v", s.Name, n, at,
				off.RGBAAt(at.X, at.Y), got.RGBAAt(at.X, at.Y))
		}
	}
}

// BenchmarkCanvasDither draws a card's shadow and a wide one with dithering
// off and on.
func BenchmarkCanvasDither(b *testing.B) {
	for _, c := range []struct {
		name string
		draw func(d *driver.Drawing)
	}{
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
				ctx, img := bitmap(960, 540)
				defer runtime.KeepAlive(img) // the context draws into its pixels
				defer Release(ctx)
				d := driver.NewDrawing(nil).SetDither(dither)
				c.draw(d)
				for b.Loop() {
					Play(ctx, d, d.Ops, CanvasHost{Ratio: canvastest.Scale, shadowScale: canvastest.Scale})
				}
			})
		}
	}
}
