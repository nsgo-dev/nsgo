//go:build windows

package windows

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func renderWindowsView(t *testing.T, root *view, width, height uint32) []byte {
	t.Helper()
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	w := &window{
		scale:        1,
		animator:     driver.NewAnimator(nil),
		transparent:  true,
		baseComposed: true,
	}
	props := bitmapProperties1{
		format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied,
		dpiX: 96, dpiY: 96, options: d2dBitmapTarget,
	}
	var target *comObject
	if failed(g.dc.callSize(dcCreateBitmap, width, height, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&target)))) {
		t.Fatal("failed to create premultiplied target bitmap")
	}
	defer target.release()

	g.dc.call(dcSetTarget, target.ptr())
	g.dc.callF(rtSetDpi, 0b11, f32(96), f32(96))
	g.dc.call(rtBeginDraw)
	p := newPainter(w, g)
	p.targetWidth, p.targetHeight, p.targetAlpha = width, height, true
	p.setTransform(identity)
	var clear colorF
	g.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
	p.draw(root, identity, 0, 0)
	p.release()
	if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
		t.Fatal(hresultError("EndDraw", hr))
	}
	g.dc.call(dcSetTarget, 0)
	pix := bitmapPixels(g.dc, target, width, height, 1)
	if len(pix) == 0 {
		t.Fatal("bitmapPixels returned empty buffer")
	}
	return pix
}

func makeClippedTextView(t *testing.T, style *driver.ViewStyle) (*view, uint32, uint32, func()) {
	t.Helper()
	tw := testWindow()
	prep := tw.Prepare(&driver.AttributedText{
		Text: "MMMMMM",
		Style: driver.TextStyle{
			Font:  driver.Font{Family: "Segoe UI", Size: 40, Weight: 700},
			Color: 0, // transparent text so only clipped background shows
		},
	})
	size := prep.Measure(driver.Auto)
	layout := prep.Layout(size).(*textLayout)
	w := uint32(size.Width) + 20
	h := uint32(size.Height) + 20
	v := &view{
		id:      1,
		kind:    driver.KindText,
		frame:   driver.Bounds{Size: driver.Size{Width: driver.Points(w), Height: driver.Points(h)}},
		content: driver.Bounds{Origin: driver.Point{X: 10, Y: 10}, Size: size},
		style:   style,
		text:    layout,
	}
	return v, w, h, func() {
		layout.Release()
		prep.Release()
	}
}

func TestBackgroundClipTextLayeredComposition(t *testing.T) {
	pixel := func(pix []byte, w uint32, x, y int) (r, g, b, a uint8) {
		i := (y*int(w) + x) * 4
		return pix[i+2], pix[i+1], pix[i], pix[i+3]
	}

	t.Run("linear_gradient", func(t *testing.T) {
		v, w, h, cleanup := makeClippedTextView(t, &driver.ViewStyle{
			Opacity: 1,
			Effects: &driver.Effects{
				BackgroundClipText: true,
				Gradients: []driver.GradientPaint{{
					Kind: driver.GradientLinear,
					X0:   0, Y0: 0.5, X1: 1, Y1: 0.5,
					Stops: []driver.GradientStop{
						{Offset: 0, Color: driver.RGB(0xff0000)},
						{Offset: 1, Color: driver.RGB(0x0000ff)},
					},
				}},
			},
		})
		defer cleanup()
		pix := renderWindowsView(t, v, w, h)
		// Corner padding outside glyphs must stay transparent.
		if r, g, b, a := pixel(pix, w, 1, 1); a != 0 {
			t.Fatalf("padding corner pixel = rgba(%d,%d,%d,%d), want transparent", r, g, b, a)
		}
		left, right := -1, -1
		for x := range int(w) {
			for y := range int(h) {
				if _, _, _, a := pixel(pix, w, x, y); a > 128 {
					if left < 0 {
						left = x
					}
					right = x
				}
			}
		}
		if left < 0 || right <= left {
			t.Fatalf("glyph bounds = %d..%d, want non-empty", left, right)
		}
		var leftRed, rightBlue bool
		for y := range int(h) {
			if r, _, b, a := pixel(pix, w, left+2, y); a > 128 && r > 2*b {
				leftRed = true
			}
			if r, _, b, a := pixel(pix, w, right-2, y); a > 128 && b > 2*r {
				rightBlue = true
			}
		}
		if !leftRed || !rightBlue {
			t.Fatalf("linear gradient clipped text: leftRed=%v rightBlue=%v", leftRed, rightBlue)
		}
	})

	t.Run("background_under_translucent_gradient", func(t *testing.T) {
		// Solid red background under 50% translucent blue gradient -> purple glyphs (both R and B high).
		v, w, h, cleanup := makeClippedTextView(t, &driver.ViewStyle{
			Opacity:    1,
			Background: driver.RGB(0xff0000),
			Effects: &driver.Effects{
				BackgroundClipText: true,
				Gradients: []driver.GradientPaint{{
					Kind: driver.GradientLinear,
					X0:   0, Y0: 0, X1: 1, Y1: 0,
					Stops: []driver.GradientStop{
						{Offset: 0, Color: driver.RGBA(0x0000ff, 0.5)},
						{Offset: 1, Color: driver.RGBA(0x0000ff, 0.5)},
					},
				}},
			},
		})
		defer cleanup()
		pix := renderWindowsView(t, v, w, h)
		if _, _, _, a := pixel(pix, w, 1, 1); a != 0 {
			t.Fatalf("padding corner alpha = %d, want 0", a)
		}
		var sawPurple bool
		for y := range int(h) {
			for x := range int(w) {
				r, g, b, a := pixel(pix, w, x, y)
				if a > 200 && r > 90 && b > 90 && g < 30 {
					sawPurple = true
				}
			}
		}
		if !sawPurple {
			t.Fatal("expected glyphs to composite translucent blue gradient over solid red background (purple), got none")
		}
	})

	t.Run("stacked_gradients", func(t *testing.T) {
		// Gradients[0] (50% translucent green on top) over Gradients[1] (opaque red below) -> both R and G high.
		v, w, h, cleanup := makeClippedTextView(t, &driver.ViewStyle{
			Opacity: 1,
			Effects: &driver.Effects{
				BackgroundClipText: true,
				Gradients: []driver.GradientPaint{
					{
						Kind: driver.GradientLinear,
						X0:   0, Y0: 0, X1: 1, Y1: 0,
						Stops: []driver.GradientStop{
							{Offset: 0, Color: driver.RGBA(0x00ff00, 0.5)},
							{Offset: 1, Color: driver.RGBA(0x00ff00, 0.5)},
						},
					},
					{
						Kind: driver.GradientLinear,
						X0:   0, Y0: 0, X1: 1, Y1: 0,
						Stops: []driver.GradientStop{
							{Offset: 0, Color: driver.RGB(0xff0000)},
							{Offset: 1, Color: driver.RGB(0xff0000)},
						},
					},
				},
			},
		})
		defer cleanup()
		pix := renderWindowsView(t, v, w, h)
		var sawYellowish bool
		for y := range int(h) {
			for x := range int(w) {
				r, g, b, a := pixel(pix, w, x, y)
				if a > 200 && r > 90 && g > 90 && b < 30 {
					sawYellowish = true
				}
			}
		}
		if !sawYellowish {
			t.Fatal("expected glyphs to composite stacked Gradients[0] over Gradients[1], got none")
		}
	})

	t.Run("conic_gradient", func(t *testing.T) {
		v, w, h, cleanup := makeClippedTextView(t, &driver.ViewStyle{
			Opacity: 1,
			Effects: &driver.Effects{
				BackgroundClipText: true,
				Gradients: []driver.GradientPaint{{
					Kind: driver.GradientConic,
					CX:   0.5, CY: 0.5,
					Stops: []driver.GradientStop{
						{Offset: 0, Color: driver.RGB(0x00ff00)},
						{Offset: 1, Color: driver.RGB(0x00ff00)},
					},
				}},
			},
		})
		defer cleanup()
		pix := renderWindowsView(t, v, w, h)
		var sawGreen bool
		for y := range int(h) {
			for x := range int(w) {
				r, g, b, a := pixel(pix, w, x, y)
				if a > 200 && g > 200 && r < 40 && b < 40 {
					sawGreen = true
				}
			}
		}
		if !sawGreen {
			t.Fatal("expected conic gradient clipped text to paint green glyphs, got none")
		}
	})

	t.Run("non_text_view_paints_nothing", func(t *testing.T) {
		root := &view{
			id:    1,
			kind:  driver.KindView,
			frame: driver.Bounds{Size: driver.Size{Width: 80, Height: 40}},
			style: &driver.ViewStyle{
				Opacity:    1,
				Background: driver.RGB(0xff0000),
				Effects: &driver.Effects{
					BackgroundClipText: true,
					Gradients: []driver.GradientPaint{{
						Kind: driver.GradientLinear,
						X1:   1,
						Stops: []driver.GradientStop{
							{Offset: 0, Color: driver.RGB(0x00ff00)},
							{Offset: 1, Color: driver.RGB(0x0000ff)},
						},
					}},
				},
			},
		}
		pix := renderWindowsView(t, root, 80, 40)
		for i := 3; i < len(pix); i += 4 {
			if pix[i] != 0 {
				t.Fatalf("non-text view with BackgroundClipText painted alpha=%d, want 0", pix[i])
			}
		}
	})
}
