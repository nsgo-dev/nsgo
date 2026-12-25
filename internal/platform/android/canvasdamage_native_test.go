//go:build android && nsgotest

package android

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestCanvasPartialRedrawsMatchWholeOnes moves a dot a canvas draws from an
// animated value, which CanvasNode redraws in its backing only where
// CanvasDamage bounds the change, and checks after each move that the
// canvas shows what it shows drawn again whole: no dot left behind and
// nothing clipped off the new one.
func TestCanvasPartialRedrawsMatchWholeOnes(t *testing.T) {
	const side, dotY, mark = 160, 60, 10
	var scope *core.Scope
	var x *core.AnimatedValue
	var whole *core.Signal[int]
	marks := []driver.Color{driver.RGB(0x00aa00), driver.RGB(0x0000aa)}
	shown := []color.RGBA{{G: 0xaa, A: 0xff}, {B: 0xaa, A: 0xff}}
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		x = core.NewAnimatedValue(cx, 40)
		whole = core.NewSignal(cx, 0)
		return core.View{
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.RGB(0xffffff)},
			Children: []core.Node{core.Canvas{Style: core.Style{Width: core.Pt(side), Height: core.Pt(side)},
				Draw: func(d *core.Drawing, size core.Size) {
					d.SetFillColor(driver.RGB(0xeeeeff)).FillRect(0, 0, float32(size.Width), float32(size.Height))
					d.SetStrokeColor(driver.RGB(0x2266cc)).SetLineWidth(2).BeginPath().MoveTo(0, dotY+20)
					for i := 0; i <= side/10; i++ {
						d.LineTo(float32(i*10), dotY+20+float32((i*7)%30)-15)
					}
					d.Stroke()
					// A new drawing, which CanvasNode draws whole, shows
					// in the corner, which the comparison leaves out.
					d.SetFillColor(marks[whole.Get()%2]).FillRect(side-mark, side-mark, mark, mark)
					d.SetFillColor(driver.RGB(0xcc2222)).BeginPath().Arc(40, dotY, 8, 0, 2*math.Pi, false).Bind(core.ArgX, x).Fill()
				}}},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	ratio := float64(math.Float32frombits(s.s.ratio.Load()))
	px := func(pt float64) int { return int(math.Round(pt * ratio)) }
	shot := func() image.Image {
		t.Helper()
		data, err := s.Screenshot()
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	at := func(img image.Image, xPt, yPt float64) color.RGBA {
		b := img.Bounds()
		return color.RGBAModel.Convert(img.At(b.Min.X+px(xPt), b.Min.Y+px(yPt))).(color.RGBA)
	}
	red := color.RGBA{R: 0xcc, G: 0x22, B: 0x22, A: 0xff}
	// await takes screenshots until ready holds of one, then one more a
	// little later, so that nothing still lands on what it returns.
	await := func(what string, ready func(image.Image) bool) image.Image {
		t.Helper()
		s.Sync()
		deadline := time.Now().Add(5 * time.Second)
		for !ready(shot()) {
			if time.Now().After(deadline) {
				t.Fatalf("%s did not show", what)
			}
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(200 * time.Millisecond)
		return shot()
	}
	await("the first frame", func(img image.Image) bool { return nearPixelColor(at(img, 40, dotY), red) })
	from := 40.0
	for i, to := range []float64{80, 120, 30, 150, 60} {
		step := fmt.Sprintf("move %d to %v", i, to)
		scope.Post(func() { x.Set(to) })
		partial := await(step, func(img image.Image) bool {
			return nearPixelColor(at(img, to, dotY), red) && !nearPixelColor(at(img, from, dotY), red)
		})
		scope.Post(func() { whole.Set(i + 1) })
		full := await(step+" drawn whole", func(img image.Image) bool {
			return nearPixelColor(at(img, side-mark/2, side-mark/2), shown[(i+1)%2])
		})
		// Skia antialiases a stroke a little differently where a clip
		// crosses it, so a few pixels on the clip's edges may differ by
		// some levels; a dot left behind or cut off differs in hundreds
		// of pixels by far more.
		seams, wrong, n, edge := 0, 0, px(side), px(side-mark-1)
		b := partial.Bounds()
		for y := range n {
			for x := range n {
				if x >= edge && y >= edge {
					continue
				}
				p := color.RGBAModel.Convert(partial.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA)
				q := color.RGBAModel.Convert(full.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA)
				switch d := max(levels(p.R, q.R), levels(p.G, q.G), levels(p.B, q.B)); {
				case d > 96:
					wrong++
				case d > 3:
					seams++
				}
			}
		}
		if wrong > 0 || seams > 64 {
			t.Errorf("%s: of %d pixels, %d of the partial redraw differ from a whole one and %d differ slightly", step, n*n, wrong, seams)
		}
		from = to
	}
}

func levels(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
