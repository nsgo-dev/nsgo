package customcursor

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

func TestScaleForDisplay(t *testing.T) {
	makeBitmap := func(side int) *imagedecode.Image {
		rgba := image.NewRGBA(image.Rect(0, 0, side, side))
		for i := 0; i < len(rgba.Pix); i += 4 {
			rgba.Pix[i] = 0x10
			rgba.Pix[i+1] = 0x20
			rgba.Pix[i+2] = 0x30
			rgba.Pix[i+3] = 0xff
		}
		return imagedecode.FromPixels(rgba, imagedecode.BGRA)
	}

	// Acceptance cases from #7668: a 16x16 pt cursor at every scale measures
	// 16x16 points (within rounding to a pixel) with its hotspot on the same point.
	hot := driver.Point{X: 8, Y: 8}
	for _, tc := range []struct {
		name      string
		srcSide   int
		density   float32
		scale     float32
		wantSide  int
		wantHotX  int
		wantHotY  int
		unchanged bool
	}{
		{"1x at 1", 16, 1, 1, 16, 8, 8, true},
		{"2x at 2", 32, 2, 2, 32, 16, 16, true},
		{"3x at 3", 48, 3, 3, 48, 24, 24, true},
		{"1x at 1.25", 16, 1, 1.25, 20, 10, 10, false},
		{"2x at 1.5", 32, 2, 1.5, 24, 12, 12, false},
		{"3x at 2.5", 48, 3, 2.5, 40, 20, 20, false},
		{"1x alone at 2", 16, 1, 2, 32, 16, 16, false},
		{"2x alone at 1", 32, 2, 1, 16, 8, 8, false},
		{"2x at 3", 32, 2, 3, 48, 24, 24, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := makeBitmap(tc.srcSide)
			got, effDensity := ScaleForDisplay(src, tc.density, tc.scale)
			if tc.unchanged && got != src {
				t.Fatalf("expected unchanged image pointer when density == scale")
			}
			if !tc.unchanged && got == src {
				t.Fatalf("expected resampled image when density (%g) != scale (%g)", tc.density, tc.scale)
			}
			if got.Width != tc.wantSide || got.Height != tc.wantSide {
				t.Fatalf("size = %dx%d, want %dx%d", got.Width, got.Height, tc.wantSide, tc.wantSide)
			}
			hx, hy := driver.ClampHotspotPixels(hot, got.Width, got.Height, effDensity)
			if hx != tc.wantHotX || hy != tc.wantHotY {
				t.Fatalf("hotspot = (%d, %d), want (%d, %d)", hx, hy, tc.wantHotX, tc.wantHotY)
			}
		})
	}
}

func TestScaleForDisplaySVGHotspot(t *testing.T) {
	// An SVG in the 1x Image slot rasterized at 2x scale has Width=32 and Size.Width=16.
	// Its bitmap must stay unchanged, and its hotspot (8, 8) must scale to (16, 16).
	svg := &imagedecode.Image{
		Format: imagedecode.SVG,
		Width:  32,
		Height: 32,
		Size:   driver.Size{Width: 16, Height: 16},
		Frames: []imagedecode.Frame{{Pix: make([]byte, 32*32*4)}},
	}
	got, effDensity := ScaleForDisplay(svg, 1, 2)
	if got != svg {
		t.Fatalf("expected SVG bitmap to remain unchanged")
	}
	if effDensity != 2 {
		t.Fatalf("effective density = %g, want 2", effDensity)
	}
	hx, hy := driver.ClampHotspotPixels(driver.Point{X: 8, Y: 8}, got.Width, got.Height, effDensity)
	if hx != 16 || hy != 16 {
		t.Fatalf("hotspot = (%d, %d), want (16, 16)", hx, hy)
	}
}
