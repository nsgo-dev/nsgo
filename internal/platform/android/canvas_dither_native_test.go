//go:build android && nsgotest

package android

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestTextRPCCanvasDither verifies Drawing.SetDither(true) on Android for
// opaque gradients, translucent gradients and blurred shadows in both
// hardware-accelerated Canvas and software ARGB_8888 backing-bitmap modes,
// plus determinism and partial-redraw seam consistency (#5737).
// Named with the TestTextRPC prefix so CI's android-emulator-c leg runs it.
func TestTextRPCCanvasDither(t *testing.T) {
	const w, h = canvastest.RampWidth, canvastest.RampHeight
	stops := []driver.GradientStop{
		{Color: driver.RGB(0x18181b)},
		{Offset: 1, Color: driver.RGB(0x27272a)},
	}
	linear := driver.CanvasLinear(0, 0, w, 10, stops...)
	translucentLinear := driver.CanvasLinear(0, 0, w, 0,
		driver.GradientStop{Color: driver.RGBA(0x000000, 0.08)},
		driver.GradientStop{Offset: 1, Color: driver.RGBA(0x000000, 0.01)})
	radial := driver.CanvasRadial(150, 90, 5, 180, 100, 220, stops...)
	conic := driver.CanvasConic(1, 180, 100, stops...)
	shadowSetup := func(d *core.Drawing, alpha float32) *core.Drawing {
		return d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, w, h).
			SetShadow(driver.RGBA(0x1e1b4b, alpha), 90, 3.5, 70).
			SetFillColor(driver.RGB(0x3366cc))
	}

	type rampCase struct {
		name   string
		across image.Rectangle
		draw   func(d *core.Drawing)
	}
	cases := []rampCase{
		{"linear gradient", image.Rect(40, 98, 320, 102), func(d *core.Drawing) {
			d.SetFillGradient(linear).FillRect(0, 0, w, h)
		}},
		{"translucent gradient", image.Rect(40, 98, 320, 102), func(d *core.Drawing) {
			d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, w, h)
			d.SetAlpha(0.5).SetFillGradient(translucentLinear).FillRect(0, 0, w, h)
		}},
		{"radial gradient", image.Rect(190, 98, 350, 102), func(d *core.Drawing) {
			d.SetFillGradient(radial).FillRect(0, 0, w, h)
		}},
		{"conic gradient", image.Rect(40, 20, 320, 24), func(d *core.Drawing) {
			d.SetFillGradient(conic).FillRect(0, 0, w, h)
		}},
		{"gradient of a stroke", image.Rect(40, 98, 320, 102), func(d *core.Drawing) {
			d.SetStrokeGradient(linear).SetLineWidth(60).BeginPath().MoveTo(20, 100).LineTo(340, 100).Stroke()
		}},
		{"gradient of a text", image.Rectangle{}, func(d *core.Drawing) {
			d.SetFillGradient(linear).FillText("\u2014\u2014\u2014", 0, 180, driver.Font{Size: 200, Weight: 700})
		}},
		{"shadow", image.Rect(196, 90, 300, 94), func(d *core.Drawing) {
			shadowSetup(d, 0.06).FillRect(20, 20, 120, 160)
		}},
		{"shadow of a stroke", image.Rect(216, 90, 300, 94), func(d *core.Drawing) {
			shadowSetup(d, 0.12).SetStrokeColor(driver.RGB(0x3366cc)).SetLineWidth(60).
				BeginPath().MoveTo(100, 20).LineTo(100, 180).Stroke()
		}},
		{"shadow under a transform", image.Rect(196, 90, 300, 94), func(d *core.Drawing) {
			shadowSetup(d, 0.06).Translate(80, 100).Rotate(0.02).Scale(2, 0.5).FillRect(-30, -160, 60, 320)
		}},
	}

	var scope *core.Scope
	var idxSig *core.Signal[int]
	var ditherSig *core.Signal[bool]
	var backingSig *core.Signal[bool]
	var animSig *core.Signal[bool]
	var markerSig *core.Signal[int]
	var boxX *core.AnimatedValue

	markers := []driver.Color{
		driver.RGB(0xff0000), driver.RGB(0x00ff00),
		driver.RGB(0x0000ff), driver.RGB(0xffff00),
	}
	markerRGBA := []color.RGBA{
		{R: 0xff, A: 0xff}, {G: 0xff, A: 0xff},
		{B: 0xff, A: 0xff}, {R: 0xff, G: 0xff, A: 0xff},
	}

	live, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		idxSig = core.NewSignal(cx, 0)
		ditherSig = core.NewSignal(cx, false)
		backingSig = core.NewSignal(cx, false)
		animSig = core.NewSignal(cx, false)
		markerSig = core.NewSignal(cx, 0)
		boxX = core.NewAnimatedValue(cx, 61)
		return core.View{
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.RGB(0xffffff)},
			Children: []core.Node{
				core.Canvas{
					Style: core.Style{Width: core.Pt(w), Height: core.Pt(h)},
					Draw: func(d *core.Drawing, _ core.Size) {
						c := cases[idxSig.Get()]
						d.SetDither(ditherSig.Get())
						d.Save()
						c.draw(d)
						d.Restore()
						// Solid color reference patch (must remain unchanged under SetDither).
						d.SetFillColor(driver.RGB(0x7f8081)).FillRect(2, 2, 16, 12)
						if animSig.Get() {
							d.SetFillColor(driver.RGBA(0x00aa00, 0.3)).BeginPath().
								Rect(61, 33, 107, 119).Bind(core.ArgX, boxX).Fill()
						}
						if backingSig.Get() {
							// Offscreen geometric-precision text forces CanvasNode's
							// software ARGB_8888 backing bitmap at exact 1:1 scale.
							d.Save().SetTextRendering(core.TextRenderingGeometricPrecision).
								FillText(" ", -100, -100, core.Font{Size: 1}).Restore()
						}
					},
				},
				core.Canvas{
					Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)},
					Draw: func(d *core.Drawing, _ core.Size) {
						d.SetFillColor(markers[markerSig.Get()%len(markers)]).FillRect(0, 0, 20, 20)
					},
				},
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := live.(*testSurface)
	ratio := float64(math.Float32frombits(s.s.ratio.Load()))
	px := func(pt int) int { return int(math.Round(float64(pt) * ratio)) }
	cw, ch := px(w), px(h)
	t.Logf("density ratio=%.3f canvasPx=%dx%d", ratio, cw, ch)

	shot := func() image.Image {
		t.Helper()
		raw, err := s.Screenshot()
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	cropRGBA := func(img image.Image, r image.Rectangle) *image.RGBA {
		out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		for y := 0; y < r.Dy(); y++ {
			for x := 0; x < r.Dx(); x++ {
				out.SetRGBA(x, y, color.RGBAModel.Convert(img.At(r.Min.X+x, r.Min.Y+y)).(color.RGBA))
			}
		}
		return out
	}
	flatRun := func(img *image.RGBA, strip image.Rectangle) int {
		run, most := 0, 0
		for x := strip.Min.X; x < strip.Max.X; x++ {
			same := true
			first := img.RGBAAt(max(x-1, strip.Min.X), strip.Min.Y)
			for y := strip.Min.Y; y < strip.Max.Y; y++ {
				same = same && img.RGBAAt(x, y) == first
			}
			if same {
				run++
			} else {
				run = 0
			}
			most = max(most, run)
		}
		return most
	}

	step := 0
	capture := func(idx int, dither, backing, anim bool) *image.RGBA {
		t.Helper()
		step++
		wantMark := markerRGBA[step%len(markerRGBA)]
		scope.Post(func() {
			idxSig.Set(idx)
			ditherSig.Set(dither)
			backingSig.Set(backing)
			animSig.Set(anim)
			markerSig.Set(step)
		})
		s.Sync()
		deadline := time.Now().Add(5 * time.Second)
		for {
			img := shot()
			b := img.Bounds()
			got := color.RGBAModel.Convert(img.At(b.Min.X+px(10), b.Min.Y+px(h+10))).(color.RGBA)
			if levels(got.R, wantMark.R) < 8 && levels(got.G, wantMark.G) < 8 && levels(got.B, wantMark.B) < 8 {
				time.Sleep(150 * time.Millisecond)
				img = shot()
				b = img.Bounds()
				return cropRGBA(img, image.Rect(b.Min.X, b.Min.Y, b.Min.X+cw, b.Min.Y+ch))
			}
			if time.Now().After(deadline) {
				t.Fatalf("marker %v did not show (got %v)", wantMark, got)
			}
			time.Sleep(30 * time.Millisecond)
		}
	}

	solidRect := image.Rect(px(2), px(2), px(18), px(14))
	for _, backing := range []bool{false, true} {
		mode := "hw"
		if backing {
			mode = "backing"
		}
		for i, c := range cases {
			off := capture(i, false, backing, false)
			on := capture(i, true, backing, false)
			if c.across.Empty() {
				n, _ := canvastest.DifferBy(off, on, 0)
				t.Logf("%-7s %-26s changed=%d", mode, c.name, n)
				if n < 1000 {
					t.Errorf("%s %s: dithering changed only %d pixels, want >= 1000", mode, c.name, n)
				}
			} else {
				strip := image.Rect(px(c.across.Min.X), px(c.across.Min.Y), px(c.across.Max.X), px(c.across.Max.Y))
				fOff := flatRun(off, strip)
				fOn := flatRun(on, strip)
				t.Logf("%-7s %-26s flatOff=%3d flatOn=%3d", mode, c.name, fOff, fOn)
				if fOff < 20 {
					t.Errorf("%s %s: undithered widest flat band = %d px (< 20; ramp tests nothing)", mode, c.name, fOff)
				}
				if fOn > 12 {
					t.Errorf("%s %s: dithered widest flat band = %d px (> 12)", mode, c.name, fOn)
				}
			}
			if n, at := canvastest.DifferBy(off, on, 3); n > cw {
				t.Errorf("%s %s: dithering moved %d pixels by > 3 levels (first at %v: %v -> %v)",
					mode, c.name, n, at, off.RGBAAt(at.X, at.Y), on.RGBAAt(at.X, at.Y))
			}
			if n, at := canvastest.DifferBy(off.SubImage(solidRect).(*image.RGBA), on.SubImage(solidRect).(*image.RGBA), 0); n > 0 {
				t.Errorf("%s %s: dithering changed solid patch at %v from %v to %v",
					mode, c.name, at, off.RGBAAt(at.X, at.Y), on.RGBAAt(at.X, at.Y))
			}
		}
	}

	// Determinism: playing a dithered shadow twice produces identical bytes.
	first := capture(6, true, true, false)
	second := capture(6, true, true, false)
	if !bytes.Equal(first.Pix, second.Pix) {
		n, at := canvastest.DifferBy(first, second, 0)
		t.Errorf("dithered shadow not deterministic: %d pixels differ (first at %v)", n, at)
	}

	// Partial redraw in backing bitmap over a dithered shadow and a dithered
	// translucent gradient must match a full redraw seamlessly.
	for _, idx := range []int{1, 6} {
		scope.Post(func() { boxX.Set(81) })
		_ = capture(idx, true, true, true)
		scope.Post(func() { boxX.Set(61) })
		s.Sync()
		time.Sleep(250 * time.Millisecond)
		img := shot()
		b := img.Bounds()
		partial := cropRGBA(img, image.Rect(b.Min.X, b.Min.Y, b.Min.X+cw, b.Min.Y+ch))
		// Force a full redraw at the same x=61 via a new commit.
		full := capture(idx, true, true, true)
		if n, at := canvastest.DifferBy(full, partial, 1); n > 0 {
			t.Errorf("partial redraw over %s: %d pixels differ by > 1 level (first at %v: full=%v partial=%v)",
				cases[idx].name, n, at, full.RGBAAt(at.X, at.Y), partial.RGBAAt(at.X, at.Y))
		}
	}
}
