//go:build ios && nsgotest

package watchos_test

import (
	"image"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWatchOSDrawsClipPathAndBlur checks the host's pixels: a red box cut
// to a 25-point inset shows red only inside it, and a blurred one spreads
// its red past its edge.
func TestWatchOSDrawsClipPathAndBlur(t *testing.T) {
	red := core.RGB(0xff0000)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{TestID: "root", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.RGB(0x000000),
			Direction: core.Row, Gap: 20, Padding: core.All(20)}, Children: []core.Node{
			core.View{TestID: "clipped", Style: core.Style{Width: core.Pt(80), Height: core.Pt(80), Background: red,
				ClipPath: &core.ClipInset{Top: core.Pt(25), Right: core.Pt(25), Bottom: core.Pt(25), Left: core.Pt(25)}}},
			core.View{TestID: "blurred", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), Background: red,
				Filters: []core.Filter{core.Blur(6)}}},
		}}
	}, nsgotest.Environment(core.Environment{FontScale: 1}))
	app.WaitFor("id:blurred", 5*time.Second)
	app.Settle()
	root, clipped, blurred := app.Find("id:root").Frame, app.Find("id:clipped").Frame, app.Find("id:blurred").Frame
	img := app.Capture()
	scale := float64(img.Bounds().Dx()) / float64(root.Size.Width)
	isRed := func(x, y core.Points) bool {
		r, g, b, _ := img.At(img.Bounds().Min.X+int(float64(x)*scale), img.Bounds().Min.Y+int(float64(y)*scale)).RGBA()
		return r > 0xc000 && g < 0x4000 && b < 0x4000
	}
	cx, cy := clipped.Origin.X, clipped.Origin.Y
	if !isRed(cx+40, cy+40) {
		t.Errorf("the clipped box's middle is not red")
	}
	for _, p := range []image.Point{{10, 10}, {70, 40}, {40, 70}, {15, 60}} {
		if isRed(cx+core.Points(p.X), cy+core.Points(p.Y)) {
			t.Errorf("the clipped box draws at %v, outside its clip path", p)
		}
	}
	bx, by := blurred.Origin.X, blurred.Origin.Y
	r, _, _, _ := img.At(img.Bounds().Min.X+int(float64(bx-3)*scale), img.Bounds().Min.Y+int(float64(by+20)*scale)).RGBA()
	if r < 0x1000 {
		t.Errorf("the blurred box spreads no red 3 points past its edge")
	}
	app.Screenshot("watch-clip-path-blur")
}
