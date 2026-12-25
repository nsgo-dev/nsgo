//go:build darwin

package apple

import (
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func absDiffU8(a, b byte) byte {
	if a > b {
		return a - b
	}
	return b - a
}

func renderShadowBitmap(w, h int, path uintptr, blur float64, offset CGSize, shapeAlpha uint8, cached bool) []byte {
	ensureCanvasShadow()
	const bitmapInfo = 1 | (2 << 12) // PremultipliedLast | Order32Little -> RGBA
	bctx := cgShadowBitmapCreate(0, uintptr(w), uintptr(h), 8, uintptr(w*4), srgb, bitmapInfo)
	if bctx == 0 {
		panic("CGBitmapContextCreate failed")
	}
	defer Release(bctx)

	base := cgContextGetCTM(bctx)
	shapeColor := CGColor(driver.Color(uint32(0x3399e600) | uint32(shapeAlpha)))
	shadowColor := CGColor(driver.Color(0xff6619e6))
	defer Release(shapeColor)
	defer Release(shadowColor)

	cgContextSaveGState(bctx)
	drawn := cached && fillCachedShadow(bctx, path, base, false, shadowColor, shapeAlpha, blur, offset)
	if !drawn {
		cgContextSetShadowWithColor(bctx, offset, blur, shadowColor)
	}
	cgContextSetFillColor(bctx, shapeColor)
	cgContextBeginPath(bctx)
	cgContextAddPath(bctx, path)
	cgContextFillPath(bctx)
	cgContextRestoreGState(bctx)

	ptr := cgShadowBitmapData(bctx)
	row := int(cgShadowBitmapBytesPerRow(bctx))
	src := unsafe.Slice((*byte)(ptr), row*h)
	out := make([]byte, w*h*4)
	for y := range h {
		copy(out[y*w*4:y*w*4+w*4], src[y*row:y*row+w*4])
	}
	return out
}

func TestBandedCanvasShadowCacheMatchesCoreGraphics(t *testing.T) {
	ensureCanvasShadow()
	defer func() {
		shadowCache.mu.Lock()
		shadowCache.disabled = false
		shadowCache.noBands = false
		shadowCache.noExact = false
		shadowCache.masksAsImages = false
		shadowCache.clearLocked()
		shadowCache.mu.Unlock()
	}()

	const w, h = 220, 420
	for _, asImage := range []bool{false, true} {
		for _, allowExact := range []bool{true, false} {
			shadowCache.mu.Lock()
			shadowCache.masksAsImages = asImage
			shadowCache.noExact = !allowExact
			shadowCache.clearLocked()
			shadowCache.mu.Unlock()

			for _, blur := range []float64{3, 10, 30} {
				for _, tc := range []struct{ x, y, bh float64 }{
					{60, 50, 40},
					{60.3, 50.6, 151.2},
					{61.7, 52.1, 280.7},
				} {
					for _, offset := range []CGSize{{Width: 0, Height: 0}, {Width: 2.5, Height: -3.3}} {
						path := cgPathCreateWithRoundedRect(Rect(tc.x, tc.y, 60+tc.bh/50, tc.bh), 8, 8, 0)
						blurred := renderShadowBitmap(w, h, path, blur, offset, 255, false)
						for pass := range 2 {
							cached := renderShadowBitmap(w, h, path, blur, offset, 255, true)
							var worst byte
							var sum uint64
							for i := range blurred {
								d := absDiffU8(blurred[i], cached[i])
								if d > worst {
									worst = d
								}
								sum += uint64(d)
							}
							mean := float64(sum) / float64(len(blurred))
							if worst > 8 || mean >= 0.5 {
								Release(path)
								t.Fatalf("asImage=%v exact=%v pass=%d blur=%v h=%v offset=%+v: worst=%d mean=%.3f",
									asImage, allowExact, pass, blur, tc.bh, offset, worst, mean)
							}
						}
						Release(path)
					}
				}
			}
		}
	}
}

func TestBandedCanvasShadowCacheDedupTranslucentAndTrim(t *testing.T) {
	ensureCanvasShadow()
	TrimCanvasShadows()
	defer TrimCanvasShadows()

	const w, h = 220, 420
	// Multiple lengths of the same rounded rect share one blurred entry.
	for _, bh := range []float64{150, 210, 290, 330} {
		path := cgPathCreateWithRoundedRect(Rect(60, 40, 60, bh), 8, 8, 0)
		_ = renderShadowBitmap(w, h, path, 10, CGSize{}, 255, true)
		Release(path)
	}
	shadowCache.mu.Lock()
	entryCount := len(shadowCache.entries)
	exactCount := len(shadowCache.exact)
	shadowCache.mu.Unlock()
	if entryCount != 1 {
		t.Fatalf("expected 1 shared banded entry across 4 lengths, got %d", entryCount)
	}
	if exactCount != 4 {
		t.Fatalf("expected 4 exact-length masks, got %d", exactCount)
	}

	// Translucent shapes reuse the same coverage mask without adding entries.
	TrimCanvasShadows()
	path := cgPathCreateWithRoundedRect(Rect(60.3, 50.6, 63, 151.2), 8, 8, 0)
	defer Release(path)
	for _, alpha := range []uint8{128, 40} {
		blurred := renderShadowBitmap(w, h, path, 10, CGSize{}, alpha, false)
		cached := renderShadowBitmap(w, h, path, 10, CGSize{}, alpha, true)
		var worst byte
		for i := range blurred {
			if d := absDiffU8(blurred[i], cached[i]); d > worst {
				worst = d
			}
		}
		if worst > 8 {
			t.Fatalf("translucent alpha=%d worst diff = %d, want <= 8", alpha, worst)
		}
	}
	shadowCache.mu.Lock()
	if len(shadowCache.entries) != 1 {
		shadowCache.mu.Unlock()
		t.Fatalf("translucent alphas should share 1 entry, got %d", len(shadowCache.entries))
	}
	// Idle expiration drops entries after shadowIdle.
	shadowCache.expireLocked(time.Now().Add(shadowIdle + time.Millisecond))
	if len(shadowCache.entries) != 0 || len(shadowCache.exact) != 0 || shadowCache.pixels != 0 || shadowCache.exactPixels != 0 {
		shadowCache.mu.Unlock()
		t.Fatalf("expireLocked left entries=%d exact=%d pixels=%d exactPixels=%d",
			len(shadowCache.entries), len(shadowCache.exact), shadowCache.pixels, shadowCache.exactPixels)
	}
	shadowCache.mu.Unlock()

	// TrimCanvasShadows empties populated cache.
	_ = renderShadowBitmap(w, h, path, 10, CGSize{}, 255, true)
	TrimCanvasShadows()
	shadowCache.mu.Lock()
	left := len(shadowCache.entries) + len(shadowCache.exact)
	shadowCache.mu.Unlock()
	if left != 0 {
		t.Fatalf("TrimCanvasShadows left %d entries", left)
	}
}
