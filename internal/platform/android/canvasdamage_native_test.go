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
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestCanvasPartialRedrawsMatchWholeOnes moves a dot a canvas draws from an
// animated value, which CanvasNode redraws in its backing only where
// CanvasDamage bounds the change, and checks after each move that the
// canvas shows what a second canvas, drawn whole at the same position each
// time, shows: no dot left behind and nothing clipped off the new one.
func TestCanvasPartialRedrawsMatchWholeOnes(t *testing.T) {
	const side = 160
	var scope *core.Scope
	var x *core.AnimatedValue
	var at *core.Signal[float64]
	paint := func(d *core.Drawing, size core.Size) {
		d.SetFillColor(driver.RGB(0xeeeeff)).FillRect(0, 0, float32(size.Width), float32(size.Height))
		d.SetStrokeColor(driver.RGB(0x2266cc)).SetLineWidth(2).BeginPath().MoveTo(0, side/2)
		for i := 0; i <= side/10; i++ {
			d.LineTo(float32(i*10), side/2+float32((i*7)%30)-15)
		}
		d.Stroke()
	}
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		x = core.NewAnimatedValue(cx, 40)
		at = core.NewSignal(cx, 40.0)
		style := core.Style{Width: driver.Pt(side), Height: driver.Pt(side)}
		return core.View{
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Direction: core.Column, Background: core.RGB(0xffffff)},
			Children: []core.Node{
				core.Canvas{Style: style, Draw: func(d *core.Drawing, size core.Size) {
					paint(d, size)
					d.SetFillColor(driver.RGB(0xcc2222)).BeginPath().Arc(40, 60, 8, 0, 2*math.Pi, false).Bind(core.ArgX, x).Fill()
				}},
				core.Canvas{Style: style, Draw: func(d *core.Drawing, size core.Size) {
					paint(d, size)
					d.SetFillColor(driver.RGB(0xcc2222)).BeginPath().Arc(float32(at.Get()), 60, 8, 0, 2*math.Pi, false).Fill()
				}},
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)

	// differ counts the pixels where the animated canvas, at the top, and
	// the whole one below it differ by more than antialiasing does.
	differ := func() (int, int) {
		data, err := s.Screenshot()
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		ratio := float64(math.Float32frombits(s.s.ratio.Load()))
		px := int(math.Round(side * ratio))
		b := img.Bounds()
		n := 0
		for y := range px {
			for x := range px {
				p := color.RGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA)
				q := color.RGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+px+y)).(color.RGBA)
				if !nearPixelColor(p, q) {
					n++
				}
			}
		}
		return n, px
	}
	match := func(step string) {
		t.Helper()
		s.Sync()
		deadline := time.Now().Add(5 * time.Second)
		for {
			n, px := differ()
			if n == 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: %d of %d pixels of the partial redraw differ from a whole one", step, n, px*px)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	match("start")
	for _, to := range []float64{80, 120, 30, 150, 60} {
		scope.Post(func() {
			x.Set(to)
			at.Set(to)
		})
		match(image.Pt(int(to), 60).String())
	}
}
