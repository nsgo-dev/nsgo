package capture_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The tests named TestStyle hold every target's pixels to one drawing of a style, in points.

const styleW, styleH = 240, 160

var (
	styleBlack = core.RGB(0x000000)
	styleRed   = core.RGB(0xff0000)
	styleBlue  = core.RGB(0x0000ff)
	pxWhite    = color.RGBA{255, 255, 255, 255}
	pxBlack    = color.RGBA{0, 0, 0, 255}
	pxRed      = color.RGBA{255, 0, 0, 255}
	pxBlue     = color.RGBA{0, 0, 255, 255}
)

// stylePixels is a drawing whose pixels are asked for in points from its node's top left corner.
type stylePixels struct {
	img   image.Image
	scale float64
}

// drawStyle draws node at 40, 40 on white.
func drawStyle(t *testing.T, node core.Node) stylePixels {
	t.Helper()
	return drawStyleChange(t, node, nil)
}

// drawStyleChange is drawStyle of next, unless nil, drawn after node in its place, so what next changes moves by its Transition.
func drawStyleChange(t *testing.T, node, next core.Node) stylePixels {
	t.Helper()
	if nsgotest.Target() == "" {
		t.Skip("needs a target")
	}
	var scope *core.Scope
	var show func(core.Node)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		shown := core.NewSignalFunc(cx, node, func(a, b core.Node) bool { return false })
		show = shown.Set
		return core.View{Style: core.Style{FlexGrow: 1, Background: core.RGB(0xffffff), Color: styleBlack, FontSize: 14}, Children: []core.Node{
			core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(40), AlignItems: core.AlignStart}, Children: []core.Node{shown.Get()}},
		}}
	}, nsgotest.Size(styleW, styleH))
	app.Settle()
	// Pictures decode and the window presents after the app settles.
	time.Sleep(300 * time.Millisecond)
	if next != nil {
		app.Post(func() { show(next) })
		app.Settle()
		time.Sleep(300 * time.Millisecond)
	}
	// A phone's window is the screen's, whatever size the test asks for.
	var width core.Points
	app.Post(func() { width = scope.Env().Window().Width })
	app.Settle()
	img := captureWindow(t, app, scope)
	return stylePixels{img, float64(img.Bounds().Dx()) / float64(width)}
}

// captureWindow is what app's window draws. The Linux test host replays the nodes through Cairo at a pixel a point, so there it takes the app's own capture, which goes through the window's renderer.
func captureWindow(t *testing.T, app *nsgotest.App, scope *core.Scope) image.Image {
	t.Helper()
	if nsgotest.Target() != "linux" {
		return app.Capture()
	}
	got := make(chan image.Image, 1)
	app.Post(func() {
		scope.Capture(nil, func(data []byte, err error) {
			img, decodeErr := png.Decode(bytes.NewReader(data))
			if err != nil || decodeErr != nil {
				t.Errorf("capture: %v, %v", err, decodeErr)
			}
			got <- img
		})
	})
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		app.Settle()
		select {
		case img := <-got:
			if img == nil {
				t.FailNow()
			}
			return img
		default:
		}
	}
	t.Fatal("no capture")
	return nil
}

func (s stylePixels) at(x, y float64) color.RGBA {
	b := s.img.Bounds()
	return color.RGBAModel.Convert(s.img.At(b.Min.X+int((x+40)*s.scale), b.Min.Y+int((y+40)*s.scale))).(color.RGBA)
}

func (s stylePixels) want(t *testing.T, what string, x, y float64, c color.RGBA) {
	t.Helper()
	off := func(a, b uint8) bool { return max(int(a)-int(b), int(b)-int(a)) > 24 }
	if got := s.at(x, y); off(got.R, c.R) || off(got.G, c.G) || off(got.B, c.B) {
		t.Errorf("%s at %v, %v: %v, want %v", what, x, y, got, c)
	}
}

// ink is the bounds of the pixels within x0..x1 for which is reports true.
func (s stylePixels) ink(x0, x1 float64, is func(color.RGBA) bool) (left, top, right, bottom float64) {
	left, top, right, bottom = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for y := -40.0; y < styleH-40; y += 1 / s.scale {
		for x := x0; x < x1; x += 1 / s.scale {
			if is(s.at(x, y)) {
				left, top, right, bottom = min(left, x), min(top, y), max(right, x), max(bottom, y)
			}
		}
	}
	return
}

func dark(c color.RGBA) bool { return int(c.R)+int(c.G)+int(c.B) < 300 }

// styleBox is a 90 by 60 view.
func styleBox(s core.Style, children ...core.Node) core.Node {
	s.Width, s.Height = core.Pt(90), core.Pt(60)
	return core.View{Style: s, Children: children}
}

// blackLeft is a picture w by h, black left of at and white right of it.
func blackLeft(w, h, at int) core.ImageSource {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := pxWhite
			if x < at {
				c = pxBlack
			}
			img.SetRGBA(x, y, c)
		}
	}
	return core.ImageSource{Pixels: img}
}

func parseGradients(t *testing.T, s string) []core.Gradient {
	t.Helper()
	g, err := core.ParseGradients(s)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
