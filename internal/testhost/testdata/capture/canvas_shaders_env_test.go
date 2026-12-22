package capture_test

import (
	"image"
	"image/color"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCanvasShadersReportWhetherImagesShade checks Env.SupportsCanvasShaders against what the target draws: a red image under SetShader with a program that fills green shows green where it reports true and red where it reports false (#5373).
func TestCanvasShadersReportWhetherImagesShade(t *testing.T) {
	switch nsgotest.Target() {
	case "":
		t.Skip("run with nsgo test -target")
	case "harmonyos":
		t.Skip("HarmonyOS's canvases draw only images from bytes or the app's resources yet")
	}
	red := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range red.Pix {
		red.Pix[i] = [4]byte{0xff, 0, 0, 0xff}[i%4]
	}
	src := core.ImageSource{Pixels: red, Version: 1}
	green := core.MustCompileShader(canvastest.SolidShader).Paint(core.Uniforms{"Color": []float64{0, 1, 0, 1}})
	var mu sync.Mutex
	var shades bool
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		cx.Effect(func() {
			v := cx.Env().SupportsCanvasShaders()
			mu.Lock()
			shades = v
			mu.Unlock()
		})
		return core.View{Style: core.Style{Background: core.RGB(0xffffff), Width: core.Pct(100), Height: core.Pct(100)},
			Children: []core.Node{core.Canvas{TestID: "shaded", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}, Draw: func(d *core.Drawing, size core.Size) {
				d.SetShader(green).DrawImageIn(src, 0, 0, float32(size.Width), float32(size.Height)).ClearShader()
			}}}}
	}, nsgotest.Size(80, 80))
	var scale float32
	app.Post(func() { scale = scope.Env().PixelRatio() })
	app.Settle()
	mu.Lock()
	want := shades
	mu.Unlock()
	origin := app.Find("id:shaded").Bounds().Origin
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		img := app.Capture()
		b := img.Bounds()
		// The canvas's center, in the capture's pixels.
		x := b.Min.X + int(float32(origin.X+20)*scale)
		y := b.Min.Y + int(float32(origin.Y+20)*scale)
		c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
		isGreen := c.G > 200 && c.R < 60 && c.B < 60
		isRed := c.R > 200 && c.G < 60 && c.B < 60
		if want && isGreen || !want && isRed {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("Env.SupportsCanvasShaders() = %v on target %q, but the shaded image's center is %v", want, nsgotest.Target(), c)
		}
	}
}
