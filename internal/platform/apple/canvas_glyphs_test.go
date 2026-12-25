//go:build darwin

package apple

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// countPixelsIn counts the pixels of img within the points of r that match.
func countPixelsIn(img *image.RGBA, r image.Rectangle, match func(r, g, b uint8) bool) int {
	n := 0
	r = image.Rect(r.Min.X*canvastest.Scale, r.Min.Y*canvastest.Scale, r.Max.X*canvastest.Scale, r.Max.Y*canvastest.Scale)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if match(c.R, c.G, c.B) {
				n++
			}
		}
	}
	return n
}

// TestGeometricTextDrawsColorGlyphs fills an emoji with geometric precision: a font of color glyphs has no outlines to fill, so its run draws as glyphs, in their own colors rather than the fill's.
func TestGeometricTextDrawsColorGlyphs(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		d := driver.NewDrawing(nil).SetTextRendering(driver.TextRenderingGeometricPrecision).
			SetFillColor(0x000000ff).FillText("🙂", 8, 40, driver.Font{Size: 32})
		img := play(t, "geometric-emoji", d, 60, 60, flipped)
		// The face is yellow, red and green well above blue, and sits upright on the baseline from x 8: none of it lands outside the glyph's box, as it would mirrored or offset.
		yellow := func(r, g, b uint8) bool { return r > 180 && g > 120 && b < 100 }
		box := image.Rect(6, 6, 50, 46)
		if n := countPixelsIn(img, box, yellow); n < 200*canvastest.Scale*canvastest.Scale {
			t.Errorf("flipped %v: %d yellow pixels in the glyph's box, want the emoji's face", flipped, n)
		}
		if n := countPixelsIn(img, image.Rect(0, 0, 60, 60), yellow) - countPixelsIn(img, box, yellow); n != 0 {
			t.Errorf("flipped %v: %d yellow pixels outside the glyph's box, want none", flipped, n)
		}
	}
}

// TestGeometricTextKeepsPath builds a path, fills geometric-precision text partway through and then fills the path: the text's glyph outlines neither replace the path nor join it.
func TestGeometricTextKeepsPath(t *testing.T) {
	red := func(r, g, b uint8) bool { return r > 200 && g < 60 && b < 60 }
	blue := func(r, g, b uint8) bool { return r < 60 && g < 60 && b > 200 }
	for _, flipped := range []bool{false, true} {
		d := driver.NewDrawing(nil).SetTextRendering(driver.TextRenderingGeometricPrecision).
			BeginPath().MoveTo(4, 4).LineTo(36, 4).LineTo(36, 36).
			SetFillColor(0x0000ffff).FillText("H", 50, 30, driver.Font{Size: 28}).
			LineTo(4, 36).SetFillColor(0xff0000ff).Fill()
		img := play(t, "geometric-path", d, 90, 40, flipped)
		// The square, closed after the text, fills red whole.
		if n, want := countPixelsIn(img, image.Rect(6, 6, 34, 34), red), 28*28*canvastest.Scale*canvastest.Scale; n != want {
			t.Errorf("flipped %v: %d of the square's %d pixels red", flipped, n, want)
		}
		// The text fills blue once, and the path's fill leaves it blue.
		if n := countPixelsIn(img, image.Rect(46, 0, 90, 40), blue); n < 20 {
			t.Errorf("flipped %v: %d blue pixels, want the text's", flipped, n)
		}
		if n := countPixelsIn(img, image.Rect(46, 0, 90, 40), red); n != 0 {
			t.Errorf("flipped %v: %d red pixels in the text, want none", flipped, n)
		}
	}
}
