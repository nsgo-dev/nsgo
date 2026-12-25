package canvastest

import (
	"fmt"
	"image"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The shadow sample's size in points.
const ShadowWidth, ShadowHeight = 240, 120

// The shadow sample's offset and blur.
const shadowX, shadowY, shadowBlur = 100, 20, 16

// Shadow is a drawing that casts a red 60 by 40 rectangle's blue shadow,
// blurred or not, under a transform of its own, which moves neither the
// rectangle nor the shadow (CheckShadow).
type Shadow struct {
	Name    string
	Blurred bool
	Drawing *driver.Drawing
}

// Shadows draws the rectangle plainly, stretched and turned.
func Shadows(text driver.TextEngine) []Shadow {
	var out []Shadow
	for _, blurred := range []bool{false, true} {
		for _, s := range []struct {
			name string
			draw func(d *driver.Drawing)
		}{
			{"plain", func(d *driver.Drawing) { d.FillRect(20, 30, 60, 40) }},
			{"scaled", func(d *driver.Drawing) { d.Scale(2, 0.5).FillRect(10, 60, 30, 80) }},
			{"rotated", func(d *driver.Drawing) { d.Translate(50, 50).Rotate(math.Pi/2).FillRect(-20, -30, 40, 60) }},
		} {
			d, blur := driver.NewDrawing(text), float32(0)
			if blurred {
				blur = shadowBlur
			}
			s.draw(d.SetShadow(driver.RGB(0x0000ff), shadowX, shadowY, blur).SetFillColor(driver.RGB(0xff0000)))
			out = append(out, Shadow{Name: fmt.Sprintf("%s blurred %v", s.name, blurred), Blurred: blurred, Drawing: d})
		}
	}
	return out
}

// CheckShadow returns what is wrong with a capture of s over white or
// nothing at scale pixels a point: the shadow lies its offset from the
// rectangle and, when blurred, fades over a Gaussian's width of half the
// blur, all in points.
func CheckShadow(img *image.RGBA, s Shadow, scale float64) []string {
	var failed []string
	// How much of the shadow's blue covers the pixel, from 0 to 1, over white or nothing.
	cover := func(x, y int) float64 {
		p := img.Pix[img.PixOffset(x, y):]
		return float64(p[3]-p[0]) / 255
	}
	var shadow image.Rectangle
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			if cover(x, y) >= 0.5 {
				shadow = shadow.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	at := func(v float64) int { return int(math.Round(v * scale)) }
	want := image.Rect(at(20+shadowX), at(30+shadowY), at(80+shadowX), at(70+shadowY))
	// A blur rounds the corners, not the sides' middles.
	near := func(a, b int) bool { return max(a-b, b-a) <= 1+at(0.5) }
	if !near(shadow.Min.X, want.Min.X) || !near(shadow.Min.Y, want.Min.Y) || !near(shadow.Max.X, want.Max.X) || !near(shadow.Max.Y, want.Max.Y) {
		failed = append(failed, fmt.Sprintf("the shadow covers %v, want %v", shadow, want))
	}
	// A Gaussian edge falls from 90% to 10% over 2.563 deviations.
	y, high, low := at(50+shadowY), 0, 0
	for x := at(50 + shadowX); x < img.Rect.Dx(); x++ {
		if c := cover(x, y); c >= 0.9 {
			high = x
		} else if c >= 0.1 {
			low = x
		}
	}
	fade := 0.0
	if s.Blurred {
		fade = 2.563 * shadowBlur / 2 * scale
	}
	if got := float64(max(low-high, 0)); math.Abs(got-fade) > 0.15*fade+1 {
		failed = append(failed, fmt.Sprintf("the shadow's edge fades over %v pixels, want %.0f", got, fade))
	}
	return failed
}
