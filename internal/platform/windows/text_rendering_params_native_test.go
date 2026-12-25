//go:build windows

package windows

import (
	"bytes"
	"math"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRenderingParamsScaleModesAndCache(t *testing.T) {
	factory := dwriteFactory()
	if factory == nil {
		t.Skip("DirectWrite unavailable")
	}
	var base *comObject
	if failed(factory.call(dwCreateRenderingParams, uintptr(unsafe.Pointer(&base)))) || base == nil {
		t.Fatal("CreateRenderingParams failed")
	}
	defer base.release()

	aliased := uint32(base.call(rpGetRenderingMode)) == dwRenderingModeAliased || !fontSmoothingEnabled()

	p1x := renderingParamsFor(0, 1.0)
	if p1x == nil {
		t.Fatal("renderingParamsFor(0, 1.0) returned nil")
	}
	defer p1x.release()

	pHi := renderingParamsFor(0, 1.25)
	if pHi == nil {
		t.Fatal("renderingParamsFor(0, 1.25) returned nil")
	}
	defer pHi.release()

	check := func(name string, p *comObject, wantMode uint32) {
		t.Helper()
		if g := p.getFloat(rpGetGamma); g < minTextGamma {
			t.Errorf("%s: GetGamma() = %v, want >= %v", name, g, minTextGamma)
		}
		if ec := p.getFloat(rpGetEnhancedContrast); ec < minTextContrast {
			t.Errorf("%s: GetEnhancedContrast() = %v, want >= %v", name, ec, minTextContrast)
		}
		if p1 := p.query(&iidDWriteRenderingParams1); p1 != nil {
			defer p1.release()
			if gec := p1.getFloat(rp1GetGrayscaleEnhancedContrast); gec < minTextContrast {
				t.Errorf("%s: GetGrayscaleEnhancedContrast() = %v, want >= %v", name, gec, minTextContrast)
			}
		}
		if geom := uint32(p.call(rpGetPixelGeometry)); geom != dwPixelGeometryFlat {
			t.Errorf("%s: GetPixelGeometry() = %d, want FLAT (%d)", name, geom, dwPixelGeometryFlat)
		}
		if ct := p.getFloat(rpGetClearTypeLevel); ct != 0 {
			t.Errorf("%s: GetClearTypeLevel() = %v, want 0", name, ct)
		}
		if mode := uint32(p.call(rpGetRenderingMode)); mode != wantMode {
			t.Errorf("%s: GetRenderingMode() = %d, want %d", name, mode, wantMode)
		}
	}

	want1x := dwRenderingModeDefault
	wantHi := dwRenderingModeNaturalSymmetric
	if aliased {
		want1x, wantHi = dwRenderingModeAliased, dwRenderingModeAliased
	}
	check("1.0x", p1x, want1x)
	check("1.25x", pHi, wantHi)

	if p1x.ptr() == pHi.ptr() {
		t.Fatal("1.0x and 1.25x must use distinct cached IDWriteRenderingParams objects")
	}

	// Repeat calls hit the per-scale-tier cache.
	again1x := renderingParamsFor(0, 1.0)
	defer again1x.release()
	if again1x.ptr() != p1x.ptr() {
		t.Errorf("1.0x cache miss: %#x != %#x", again1x.ptr(), p1x.ptr())
	}
	againHi := renderingParamsFor(0, 1.5)
	defer againHi.release()
	if againHi.ptr() != pHi.ptr() {
		t.Errorf("1.5x did not share HiDPI cache entry: %#x != %#x", againHi.ptr(), pHi.ptr())
	}

	// Invalidation bumps the generation and rebuilds a fresh COM object.
	genBefore := renderingParamsGeneration()
	invalidateRenderingParams()
	if renderingParamsGeneration() == genBefore {
		t.Fatal("invalidateRenderingParams did not advance generation")
	}
	rebuilt := renderingParamsFor(0, 1.0)
	defer rebuilt.release()
	if rebuilt.ptr() == p1x.ptr() {
		t.Error("invalidateRenderingParams returned stale cached object")
	}
}

func TestTextPixelSnappingProducesIdenticalPixels(t *testing.T) {
	if testing.Short() {
		t.Skip("uses Direct2D/DirectWrite device")
	}
	g, err := newGfx()
	if err != nil {
		t.Fatalf("newGfx: %v", err)
	}
	defer g.release()

	at := &driver.AttributedText{
		Text: "Hamburgefonstiv 0123456789",
		Style: driver.TextStyle{
			Font:  driver.Font{Size: 14},
			Color: driver.RGB(0x111111),
		},
	}
	pt := (*window)(nil).Prepare(at)
	defer pt.Release()
	sz := pt.Measure(driver.Auto)
	tl := pt.Layout(sz).(*textLayout)
	defer tl.Release()
	if len(tl.lines) == 0 {
		t.Fatal("layout produced zero lines")
	}
	baseline := tl.lines[0].baseline
	lineLeft := tl.lineLeft

	for _, scale := range []float32{1.0, 1.5} {
		wPx := uint32(math.Round(240 * float64(scale)))
		hPx := uint32(math.Round(40 * float64(scale)))

		renderAt := func(tx, ty float64) []byte {
			props := bitmapProperties1{
				format:    dxgiFormatBGRA,
				alphaMode: d2dAlphaPremultiplied,
				dpiX:      96 * scale,
				dpiY:      96 * scale,
				options:   d2dBitmapTarget,
			}
			var bmp *comObject
			if hr := g.dc.callSize(dcCreateBitmap, wPx, hPx, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&bmp))); failed(hr) || bmp == nil {
				t.Fatalf("CreateBitmap: %#x", uint32(hr))
			}
			defer bmp.release()

			g.dc.call(dcSetTarget, bmp.ptr())
			g.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
			setTextRenderingParams(g.dc, 0, scale)
			g.dc.call(rtBeginDraw)
			white := colorF{1, 1, 1, 1}
			g.dc.call(rtClear, uintptr(unsafe.Pointer(&white)))

			p := &painter{g: g, dc: g.dc, scale: scale, m: identity, alpha: 1}
			black := colorF{a: 1}
			g.dc.call(rtCreateSolidColorBrush, uintptr(unsafe.Pointer(&black)), 0, uintptr(unsafe.Pointer(&p.brush)))
			p.setTransform(translation(tx, ty))
			tl.draw(p, 0, 0)
			p.release()

			hr := g.dc.call(rtEndDraw, 0, 0)
			g.dc.call(dcSetTarget, 0)
			if failed(hr) {
				t.Fatalf("EndDraw: %#x", uint32(hr))
			}
			px := bitmapPixels(g.dc, bmp, wPx, hPx, scale)
			if len(px) == 0 {
				t.Fatal("bitmapPixels returned empty slice")
			}
			return px
		}

		exactX := 8.0/float64(scale) - float64(lineLeft)
		exactY := 20.0/float64(scale) - float64(baseline)
		delta := 0.2 / float64(scale)

		base := renderAt(exactX, exactY)
		yPos := renderAt(exactX, exactY+delta)
		yNeg := renderAt(exactX, exactY-delta)
		xPos := renderAt(exactX+delta, exactY)
		xNeg := renderAt(exactX-delta, exactY)

		if !bytes.Equal(base, yPos) {
			t.Errorf("scale=%v: +0.2px Y did not snap identically", scale)
		}
		if !bytes.Equal(base, yNeg) {
			t.Errorf("scale=%v: -0.2px Y did not snap identically", scale)
		}
		if !bytes.Equal(base, xPos) {
			t.Errorf("scale=%v: +0.2px X did not snap identically", scale)
		}
		if !bytes.Equal(base, xNeg) {
			t.Errorf("scale=%v: -0.2px X did not snap identically", scale)
		}

		// Verify grayscale antialiasing: zero colored ClearType fringe pixels.
		darkPixels, coloredPixels := 0, 0
		for i := 0; i+3 < len(base); i += 4 {
			b, gr, r := int(base[i]), int(base[i+1]), int(base[i+2])
			if r < 200 || gr < 200 || b < 200 {
				darkPixels++
			}
			hi := max(r, max(gr, b))
			lo := min(r, min(gr, b))
			if hi-lo > 25 {
				coloredPixels++
			}
		}
		if darkPixels == 0 {
			t.Errorf("scale=%v: rendered image has zero text pixels", scale)
		}
		if coloredPixels != 0 {
			t.Errorf("scale=%v: found %d colored ClearType fringe pixels, want 0", scale, coloredPixels)
		}
	}
}
