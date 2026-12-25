//go:build darwin

package apple

import (
	"image"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func clippedBackgroundImage(t *testing.T, text *driver.AttributedText, size driver.Size, bg driver.Color, gradients []driver.GradientPaint) *image.RGBA {
	t.Helper()
	initCGBitmap()
	p := TextEngine{}.Prepare(text)
	defer p.Release()
	l := p.Layout(size).(*Layout)
	t.Cleanup(l.Release)
	w, h := int(size.Width), int(size.Height)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	const premultipliedLast = 1
	ctx := cgBitmapCtxNew(unsafe.Pointer(&img.Pix[0]), uintptr(w), uintptr(h), 8, uintptr(img.Stride), cgDeviceRGBSpace, premultipliedLast)
	defer Release(ctx)
	cgContextTranslateCTM(ctx, 0, float64(h))
	cgContextScaleCTM(ctx, 1, -1)
	PaintClippedBackground(ctx, l, Rect(0, 0, float64(w), float64(h)), bg, gradients, float64(w), float64(h))
	return img
}

func TestClippedBackgroundPaintsOnlyGlyphs(t *testing.T) {
	base := driver.TextStyle{Font: driver.Font{Family: "Menlo", Size: 32, Weight: 400}, Color: driver.RGB(0x000000)}
	green := driver.RGB(0x00ff00)
	size := driver.Size{Width: 120, Height: 60}
	img := clippedBackgroundImage(t, &driver.AttributedText{Text: "MW", Style: base}, size, green, nil)
	img2 := img.RGBAAt(0, 0)
	if img2.A != 0 {
		t.Fatalf("corner painted: %v", img2)
	}
	if p := img.RGBAAt(int(size.Width)-1, int(size.Height)-1); p.A != 0 {
		t.Fatalf("opposite corner painted: %v", p)
	}
	solid := 0
	for y := 0; y < int(size.Height); y++ {
		for x := 0; x < int(size.Width); x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if c.R != 0 || c.B != 0 || int(c.G) < int(c.A)-1 || int(c.G) > int(c.A)+1 {
				t.Fatalf("pixel %d,%d = %v, want premultiplied green", x, y, c)
			}
			if c.A > 200 {
				solid++
			}
		}
	}
	if solid < 40 {
		t.Fatalf("only %d solid glyph pixels", solid)
	}

	hidden := base
	text := "HIDDEN"
	hiddenImg := clippedBackgroundImage(t, &driver.AttributedText{
		Text:  text,
		Style: base,
		Spans: []driver.TextSpan{{Start: 0, End: len(text), Style: hidden, Hidden: true}},
	}, size, green, nil)
	for y := 0; y < int(size.Height); y++ {
		for x := 0; x < int(size.Width); x++ {
			if c := hiddenImg.RGBAAt(x, y); c.A != 0 {
				t.Fatalf("hidden span painted at %d,%d: %v", x, y, c)
			}
		}
	}
}

func TestClippedBackgroundPaintsGradientLeftToRight(t *testing.T) {
	base := driver.TextStyle{Font: driver.Font{Family: "Menlo", Size: 72, Weight: 400}, Color: driver.RGB(0x000000)}
	size := driver.Size{Width: 120, Height: 100}
	grad := driver.GradientPaint{
		Kind: driver.GradientLinear,
		X0:   0, Y0: 0.5, X1: 1, Y1: 0.5,
		Stops: []driver.GradientStop{{Offset: 0, Color: driver.RGB(0xff0000)}, {Offset: 1, Color: driver.RGB(0x0000ff)}},
	}
	img := clippedBackgroundImage(t, &driver.AttributedText{Text: "MW", Style: base}, size, 0, []driver.GradientPaint{grad})
	left, right := -1, -1
	for x := 0; x < int(size.Width); x++ {
		for y := 0; y < int(size.Height); y++ {
			if img.RGBAAt(x, y).A > 128 {
				if left < 0 {
					left = x
				}
				right = x
				break
			}
		}
	}
	if left < 0 || right <= left {
		t.Fatalf("gradient bounds = %d..%d", left, right)
	}
	dominant := func(x int) (red, blue bool) {
		for y := 0; y < int(size.Height); y++ {
			c := img.RGBAAt(x, y)
			if c.A > 128 {
				if c.R > 2*c.B {
					red = true
				}
				if c.B > 2*c.R {
					blue = true
				}
			}
		}
		return
	}
	if red, _ := dominant(left); !red {
		t.Fatalf("leftmost glyph pixels at x=%d are not red", left)
	}
	if _, blue := dominant(right); !blue {
		t.Fatalf("rightmost glyph pixels at x=%d are not blue", right)
	}
}
