package capture_test

import (
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCanvasGeometricTextMovesSmoothly draws geometric-precision text in a
// grid of cells, each a quarter pixel further right and down than the last,
// filled, and stroked in the row below, and checks on the screen that its
// ink follows evenly on both axes and its fill stays on its stroke, where
// glyphs snapped to the pixel grid would jump.
func TestCanvasGeometricTextMovesSmoothly(t *testing.T) {
	if nsgotest.Target() == "" {
		t.Skip("run with nsgo test -target")
	}
	const (
		cols, frames = 3, 9 // three columns keep the grid, 120 × 192 pt, on a phone emulator's narrow screen
		cellW, cellH = 40, 32
		step         = 0.25 // in pixels
	)
	font := core.Font{Size: 18}
	var scale float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scale = cx.Env().PixelRatio()
		return core.View{Style: core.Style{Background: core.RGB(0xffffff), Width: core.Pct(100), Height: core.Pct(100)},
			Children: []core.Node{core.Canvas{
				TestID: "text",
				Style:  core.Style{Width: core.Pt(cols * cellW), Height: core.Pt(2 * frames / cols * cellH)},
				Draw: func(d *core.Drawing, _ core.Size) {
					d.SetFillColor(core.RGB(0xffffff)).FillRect(0, 0, cols*cellW, 2*frames/cols*cellH)
					d.SetTextRendering(core.TextRenderingGeometricPrecision)
					d.SetFillColor(core.RGB(0)).SetStrokeColor(core.RGB(0)).SetLineWidth(1)
					for i := range frames {
						at := float32(i) * step / scale
						x, y := float32(i%cols*cellW)+6+at, float32(i/cols*2*cellH)+22+at
						d.FillText("Hg", x, y, font)
						d.StrokeText("Hg", x, y+cellH, font)
					}
				},
			}}}
	}, nsgotest.Size(cols*cellW, 2*frames/cols*cellH))
	app.Settle()
	origin := app.Find("id:text").Bounds().Origin
	var failed []string
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		failed = checkGeometricText(app.Capture(), origin, scale, cols, frames, cellW, cellH, step)
		if len(failed) == 0 {
			return
		}
		if time.Now().After(deadline) {
			break
		}
	}
	for _, f := range failed {
		t.Error(f)
	}
}

// checkGeometricText reports the cells of img whose ink does not move by
// step pixels from the last cell's, or whose stroke moves off its fill.
func checkGeometricText(img image.Image, origin core.Point, scale float32, cols, frames, cellW, cellH int, step float64) []string {
	s := float64(scale)
	centroid := func(cx, cy int) (float64, float64, bool) {
		x0, y0 := int(math.Round((float64(origin.X)+float64(cx))*s)), int(math.Round((float64(origin.Y)+float64(cy))*s))
		var sum, sx, sy float64
		for y := y0; y < y0+int(float64(cellH)*s); y++ {
			for x := x0; x < x0+int(float64(cellW)*s); x++ {
				// Premultiplied, so transparent pixels, such as a
				// window's rounded corners, hold no ink.
				r, g, b, a := img.At(x, y).RGBA()
				ink := (float64(a) - float64(r+g+b)/3) / 0xffff
				sum, sx, sy = sum+ink, sx+ink*float64(x-x0), sy+ink*float64(y-y0)
			}
		}
		return sx / sum, sy / sum, sum > 0
	}
	var failed []string
	var lastX, lastY, firstDX, firstDY float64
	for i := range frames {
		cx, cy := i%cols*cellW, i/cols*2*cellH
		x, y, ok := centroid(cx, cy)
		sx, sy, sok := centroid(cx, cy+cellH)
		if !ok || !sok {
			return []string{fmt.Sprintf("cell %d drew no ink", i)}
		}
		if i > 0 {
			if dx, dy := x-lastX, y-lastY; math.Abs(dx-step) > 0.1 || math.Abs(dy-step) > 0.1 {
				failed = append(failed, fmt.Sprintf("cell %d moved the fill's ink by (%.3f, %.3f) pixels, want (%v, %v)", i, dx, dy, step, step))
			}
			if dx, dy := sx-x-firstDX, sy-y-firstDY; math.Abs(dx) > 0.1 || math.Abs(dy) > 0.1 {
				failed = append(failed, fmt.Sprintf("cell %d moved the stroke (%.3f, %.3f) pixels off the fill", i, dx, dy))
			}
		} else {
			firstDX, firstDY = sx-x, sy-y
		}
		lastX, lastY = x, y
	}
	return failed
}

// TestCanvasGeometricTextKeepsPaints fills and strokes geometric-precision text with a gradient red above the middle of its capitals and blue below, and fills an emoji, and checks on the screen that the gradient stays where it was set and the emoji keeps its colors, which outlines of each glyph run drawn in a space of its own lose. It runs on Windows, Android and Linux, whose geometric-precision text fills as outlines.
func TestCanvasGeometricTextKeepsPaints(t *testing.T) {
	if target := nsgotest.Target(); target != "windows" && target != "android" && target != "linux" {
		t.Skip("run with nsgo test -target windows, android or linux")
	}
	const (
		w, h  = 240, 100
		split = 35 // where the gradient turns from red to blue
	)
	font := core.Font{Size: 32}
	var scale float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scale = cx.Env().PixelRatio()
		return core.View{Style: core.Style{Background: core.RGB(0xffffff), Width: core.Pct(100), Height: core.Pct(100)},
			Children: []core.Node{core.Canvas{
				TestID: "text",
				Style:  core.Style{Width: core.Pt(w), Height: core.Pt(h)},
				Draw: func(d *core.Drawing, _ core.Size) {
					d.SetFillColor(core.RGB(0xffffff)).FillRect(0, 0, w, h)
					d.SetTextRendering(core.TextRenderingGeometricPrecision)
					gradient := core.CanvasLinear(0, split-20, 0, split+20,
						core.GradientStop{Offset: 0, Color: core.RGB(0xff0000)}, core.GradientStop{Offset: 0.5, Color: core.RGB(0xff0000)},
						core.GradientStop{Offset: 0.5, Color: core.RGB(0x0000ff)}, core.GradientStop{Offset: 1, Color: core.RGB(0x0000ff)})
					d.SetFillGradient(gradient).FillText("HH", 8, split+11, font)
					d.SetStrokeGradient(gradient).SetLineWidth(2).StrokeText("HH", w/2+8, split+11, font)
					d.SetFillColor(core.RGB(0)).FillText("\U0001F600", 8, 90, core.Font{Size: 28})
				},
			}}}
	}, nsgotest.Size(w, h))
	app.Settle()
	origin := app.Find("id:text").Bounds().Origin
	var failed []string
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		failed = checkGeometricPaints(app.Capture(), origin, scale, w, split)
		if len(failed) == 0 {
			return
		}
		if time.Now().After(deadline) {
			break
		}
	}
	for _, f := range failed {
		t.Error(f)
	}
}

// checkGeometricPaints reports where img's gradient text is not mostly red above split and blue below it, in the fill's half of the canvas and the stroke's, and whether its emoji, below split+20, drew no color.
func checkGeometricPaints(img image.Image, origin core.Point, scale float32, w, split int) []string {
	s := float64(scale)
	px := func(x, y float64) (int, int) {
		return int(math.Round((float64(origin.X) + x) * s)), int(math.Round((float64(origin.Y) + y) * s))
	}
	// count returns the pixels in the box from x0, y0 to x1, y1, in points, that are mostly red, mostly blue, and of any strong color.
	count := func(x0, y0, x1, y1 float64) (red, blue, colored int) {
		ax, ay := px(x0, y0)
		bx, by := px(x1, y1)
		for y := ay; y < by; y++ {
			for x := ax; x < bx; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				r, g, b = r>>8, g>>8, b>>8
				switch {
				case r > b+80 && r > g+80:
					red++
				case b > r+80 && b > g+80:
					blue++
				}
				if max(r, g, b)-min(r, g, b) > 80 {
					colored++
				}
			}
		}
		return red, blue, colored
	}
	var failed []string
	for i, name := range []string{"fill", "stroke"} {
		x0 := float64(i * w / 2)
		x1 := x0 + float64(w/2)
		red, blue, _ := count(x0, 0, x1, float64(split-1))
		if red == 0 || blue > red/10 {
			failed = append(failed, fmt.Sprintf("the %s above the gradient's split drew %d red and %d blue pixels, want red", name, red, blue))
		}
		red, blue, _ = count(x0, float64(split+1), x1, float64(split+20))
		if blue == 0 || red > blue/10 {
			failed = append(failed, fmt.Sprintf("the %s below the gradient's split drew %d red and %d blue pixels, want blue", name, red, blue))
		}
	}
	if _, _, colored := count(0, float64(split+20), float64(w/2), float64(split+65)); colored == 0 {
		failed = append(failed, "the emoji drew no color")
	}
	return failed
}
