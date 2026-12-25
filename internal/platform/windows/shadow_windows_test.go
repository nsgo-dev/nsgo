//go:build windows

package windows

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWindowsOuterShadowNineSliceSharing verifies that two large cards of
// different sizes with the same outer box shadow share a single compact baked
// Direct2D bitmap in gfx.outerShadows and render cleanly via drawOuterBoxShadow.
func TestWindowsOuterShadowNineSliceSharing(t *testing.T) {
	g, err := newGfx()
	if err != nil {
		t.Skipf("Direct2D unavailable: %v", err)
	}
	defer g.release()

	props := bitmapProperties1{
		format:    dxgiFormatBGRA,
		alphaMode: d2dAlphaPremultiplied,
		dpiX:      96,
		dpiY:      96,
		options:   d2dBitmapTarget,
	}
	var target *comObject
	if hr := g.dc.callSize(dcCreateBitmap, 640, 480, 0, 0,
		uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&target))); failed(hr) || target == nil {
		t.Fatalf("CreateBitmap target failed: hr=%#x", hr)
	}
	defer target.release()

	w := &window{scale: 1}
	p := newPainter(w, g)
	sh := driver.BoxShadow{
		Offset: driver.Point{X: 0, Y: 6},
		Blur:   16,
		Color:  driver.RGBA(0, 0.35),
	}
	style := &driver.ViewStyle{
		CornerRadius: 12,
		Effects:      &driver.Effects{Shadows: []driver.BoxShadow{sh}},
	}
	card1 := newBox(style, 320, 220)
	card2 := newBox(style, 520, 340)

	g.dc.call(dcSetTarget, target.ptr())
	g.dc.callF(rtSetDpi, 0b11, f32(96), f32(96))
	g.dc.call(rtBeginDraw)
	clearCol := colorF{}
	g.dc.call(rtClear, uintptr(unsafe.Pointer(&clearCol)))
	p.setTransform(translation(40, 40))
	p.drawBoxShadows(&view{}, style, &card1, style.Effects.Shadows, false)
	p.drawBoxShadows(&view{}, style, &card2, style.Effects.Shadows, false)
	p.release()
	hr := g.dc.call(rtEndDraw, 0, 0)
	g.dc.call(dcSetTarget, 0)
	if failed(hr) {
		t.Fatalf("EndDraw failed: hr=%#x", hr)
	}

	if len(g.outerShadows) != 1 {
		t.Fatalf("cached outer shadows = %d, want 1 shared nine-sliced bitmap for both large cards", len(g.outerShadows))
	}
	for k, baked := range g.outerShadows {
		if k.w >= 320 || k.h >= 220 {
			t.Fatalf("baked outer shadow key %vx%v was not compacted below 320x220", k.w, k.h)
		}
		if baked.bitmap == nil || baked.bytes <= 0 {
			t.Fatalf("baked outer shadow entry invalid: %+v", baked)
		}
	}
}

// TestWindowsEnvironmentReportsKeyboardCues verifies that Windows reads
// SPI_GETKEYBOARDCUES and populates Environment.KeyboardCues with an explicit
// on/off value (never KeyboardCuesUnspecified).
func TestWindowsEnvironmentReportsKeyboardCues(t *testing.T) {
	w := &window{scale: 1}
	env := w.buildEnvironment(true)
	want := keyboardCuesSetting(systemFlag(spiGetKeyboardCues, false))
	if env.KeyboardCues != want {
		t.Fatalf("env.KeyboardCues = %d, want %d", env.KeyboardCues, want)
	}
	if env.KeyboardCues == driver.KeyboardCuesUnspecified {
		t.Fatal("Windows environment left KeyboardCues unspecified")
	}
}
