//go:build windows

package windows

import (
	"image"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func absDiffByte(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func imageDiffStats(a, b *image.RGBA) (maxDelta int, meanDelta float64, diffPixels int) {
	bounds := a.Bounds()
	var sum int64
	total := (bounds.Max.X - bounds.Min.X) * (bounds.Max.Y - bounds.Min.Y)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ca := a.RGBAAt(x, y)
			cb := b.RGBAAt(x, y)
			d := max(absDiffByte(ca.R, cb.R), absDiffByte(ca.G, cb.G), absDiffByte(ca.B, cb.B), absDiffByte(ca.A, cb.A))
			if d > 0 {
				diffPixels++
				sum += int64(d)
				if d > maxDelta {
					maxDelta = d
				}
			}
		}
	}
	if total > 0 {
		meanDelta = float64(sum) / float64(total)
	}
	return maxDelta, meanDelta, diffPixels
}

func countNonWhite(img *image.RGBA) int {
	bounds := img.Bounds()
	n := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R < 250 || c.G < 250 || c.B < 250 {
				n++
			}
		}
	}
	return n
}

// TestEmojiAtlasPixelParity checks that pure color-emoji text rendered through
// the GPU emoji atlas matches direct Direct2D DrawTextLayout output across
// alignments, skin tones, ZWJ sequences, flags, and cached reuses.
func TestEmojiAtlasPixelParity(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	g.emojis().release()

	w := &window{scale: 2, animator: driver.NewAnimator(nil)}
	samples := []string{"😀", "👨‍👩‍👧‍👦", "👍🏽", "🏳️‍🌈", "🇺🇸", "❤️", "✈️", "⚽", "1️⃣", "©️"}

	for _, align := range []driver.TextAlign{driver.TextAlignStart, driver.TextAlignCenter} {
		for _, em := range samples {
			p := w.Prepare(&driver.AttributedText{
				Text: em,
				Style: driver.TextStyle{
					Font:  driver.Font{Size: 20, Language: "zh-Hans"},
					Align: align,
					Color: driver.RGB(0x111111),
				},
			})
			sz := p.Measure(driver.Points(40))
			l := p.Layout(driver.Size{Width: 40, Height: sz.Height}).(*textLayout)
			p.Release()
			if !l.emojiOnly {
				l.Release()
				t.Fatalf("expected %q to be marked emojiOnly", em)
			}

			// Reference: bypass atlas via direct DrawTextLayout.
			ref := drawImage(t, g, 48, 40, func(pt *painter) {
				ffi.RTDrawTextLayout(pt.dc.ptr(), ffi.Point2F{X: 4, Y: 4}, l.layout.ptr(), pt.solid(l.color).ptr(), d2dDrawTextEnableColorFont)
			}, w)

			// First draw via l.draw: bakes into the atlas (or hits from the other alignment!) and blits.
			got := drawImage(t, g, 48, 40, func(pt *painter) {
				l.draw(pt, 4, 4)
			}, w)

			// Second draw via l.draw: guaranteed atlas cache hit.
			hit := drawImage(t, g, 48, 40, func(pt *painter) {
				l.draw(pt, 4, 4)
			}, w)
			l.Release()

			if countNonWhite(ref) == 0 {
				t.Fatalf("reference image for %q (align=%v) drew no pixels", em, align)
			}
			// Start alignment lands on whole device pixels (exact parity); Center
			// alignment reuses the same tile at a fractional m.left subpixel phase,
			// so bilinear resampling only differs slightly on 1px silhouette edges.
			maxD, meanD, _ := imageDiffStats(ref, got)
			if align == driver.TextAlignStart && maxD > 4 {
				t.Errorf("emoji %q align=start atlas vs direct maxD=%d meanD=%.3f (want maxD <= 4)", em, maxD, meanD)
			}
			if align == driver.TextAlignCenter && meanD > 3.0 {
				t.Errorf("emoji %q align=center atlas vs direct maxD=%d meanD=%.3f (want meanD <= 3.0)", em, maxD, meanD)
			}
			if hitMaxD, _, hitDiff := imageDiffStats(got, hit); hitMaxD != 0 || hitDiff != 0 {
				t.Errorf("emoji %q align=%v atlas hit differed from first draw: maxD=%d diff=%d", em, align, hitMaxD, hitDiff)
			}
		}
	}
}

// TestEmojiAtlasDeferredCOLRv0AndUpgrade verifies that scrolling deferral draws
// immediate visible pixels via fast COLRv0 without stalling on COLRv1 baking,
// and that a subsequent resting frame bakes the emoji into the GPU atlas.
func TestEmojiAtlasDeferredCOLRv0AndUpgrade(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	a := g.emojis()
	a.release()

	w := &window{scale: 2, animator: driver.NewAnimator(nil)}
	p := w.Prepare(&driver.AttributedText{
		Text: "🚀",
		Style: driver.TextStyle{
			Font:  driver.Font{Size: 20, Language: "en-US"},
			Align: driver.TextAlignCenter,
			Color: driver.RGB(0x111111),
		},
	})
	sz := p.Measure(driver.Points(40))
	l := p.Layout(driver.Size{Width: 40, Height: sz.Height}).(*textLayout)
	p.Release()
	defer l.Release()

	// Simulate an active scroll frame: must draw via COLRv0 without baking.
	colrv0 := drawImage(t, g, 48, 40, func(pt *painter) {
		pt.emojiBakeBudget = emojiBakeBudget
		pt.emojiScrolling = true
		l.draw(pt, 4, 4)
	}, w)
	if countNonWhite(colrv0) == 0 {
		t.Fatal("deferred COLRv0 fallback drew no pixels")
	}
	if len(a.index.entries) != 0 {
		t.Fatalf("scrolling frame should not bake into atlas, got %d entries", len(a.index.entries))
	}

	// Next resting frame: bakes COLRv1 into the atlas.
	colrv1 := drawImage(t, g, 48, 40, func(pt *painter) {
		pt.emojiBakeBudget = emojiBakeBudget
		pt.emojiScrolling = false
		l.draw(pt, 4, 4)
	}, w)
	if countNonWhite(colrv1) == 0 {
		t.Fatal("resting COLRv1 atlas draw drew no pixels")
	}
	if len(a.index.entries) != 1 {
		t.Fatalf("expected 1 baked atlas entry after resting frame, got %d", len(a.index.entries))
	}
}

// TestEmojiAtlasFontVersionInvalidation ensures dynamic font registration bumps
// invalidate cached atlas tiles cleanly on the main thread.
func TestEmojiAtlasFontVersionInvalidation(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	a := g.emojis()
	a.release()

	w := &window{scale: 2, animator: driver.NewAnimator(nil)}
	p := w.Prepare(&driver.AttributedText{
		Text: "🔥",
		Style: driver.TextStyle{
			Font:  driver.Font{Size: 20},
			Color: driver.RGB(0x111111),
		},
	})
	sz := p.Measure(driver.Points(36))
	l := p.Layout(driver.Size{Width: 36, Height: sz.Height}).(*textLayout)
	p.Release()
	defer l.Release()

	_ = drawImage(t, g, 40, 40, func(pt *painter) { l.draw(pt, 2, 2) }, w)
	if len(g.emojis().index.entries) != 1 {
		t.Fatalf("expected 1 cached entry, got %d", len(g.emojis().index.entries))
	}

	fontsVersion.Add(1)
	if len(g.emojis().index.entries) != 0 {
		t.Fatalf("expected atlas to clear after fontsVersion bump, got %d entries", len(g.emojis().index.entries))
	}
}

// BenchmarkDrawEmojiGrid compares drawing an 80-cell emoji grid through the GPU
// emoji atlas against uncached direct Direct2D DrawTextLayout calls.
func BenchmarkDrawEmojiGrid(b *testing.B) {
	g, err := devices()
	if err != nil {
		b.Skip(err)
	}
	w := &window{scale: 2, animator: driver.NewAnimator(nil)}
	emojis := []string{
		"😀", "😃", "😄", "😁", "😆", "😅", "🤣", "😂",
		"🙂", "🙃", "😉", "😊", "😇", "🥰", "😍", "🤩",
		"😘", "😗", "☺️", "😚", "😙", "🥲", "😋", "😛",
		"😜", "🤪", "😝", "🤑", "🤗", "🤭", "🤫", "🤔",
		"🤐", "🤨", "😐", "😑", "😶", "😏", "😒", "🙄",
		"😬", "🤥", "😌", "😔", "😪", "🤤", "😴", "😷",
		"🤒", "🤕", "🤢", "🤮", "🤧", "🥵", "🥶", "🥴",
		"😵", "🤯", "🤠", "🥳", "🥸", "😎", "🤓", "🧐",
		"😕", "😟", "🙁", "☹️", "😮", "😯", "😲", "😳",
		"🥺", "😦", "😧", "😨", "😰", "😥", "😢", "😭",
	}
	layouts := make([]*textLayout, len(emojis))
	for i, em := range emojis {
		p := w.Prepare(&driver.AttributedText{
			Text: em,
			Style: driver.TextStyle{
				Font:  driver.Font{Size: 20, Language: "zh-Hans"},
				Align: driver.TextAlignCenter,
				Color: driver.RGB(0x111111),
			},
		})
		sz := p.Measure(driver.Points(36))
		layouts[i] = p.Layout(driver.Size{Width: 36, Height: sz.Height}).(*textLayout)
		p.Release()
	}
	defer func() {
		for _, l := range layouts {
			l.Release()
		}
	}()

	const width, height = 320, 360
	props := bitmapProperties1{
		format:    dxgiFormatBGRA,
		alphaMode: d2dAlphaPremultiplied,
		dpiX:      96 * 2,
		dpiY:      96 * 2,
		options:   d2dBitmapTarget,
	}
	var target *comObject
	if failed(ffi.DCCreateBitmap(g.dc.ptr(), ffi.SizeU{Width: width * 2, Height: height * 2}, nil, 0, unsafe.Pointer(&props), unsafe.Pointer(&target))) {
		b.Fatal("no target bitmap")
	}
	defer target.release()

	run := func(b *testing.B, drawOne func(p *painter, l *textLayout, x, y float32)) {
		frame := func() {
			ffi.DCSetTarget(g.dc.ptr(), target.ptr())
			ffi.RTSetDpi(g.dc.ptr(), 96*2, 96*2)
			ffi.RTBeginDraw(g.dc.ptr())
			white := colorF{1, 1, 1, 1}
			ffi.RTClear(g.dc.ptr(), unsafe.Pointer(&white))
			p := newPainter(w, g)
			p.setTransform(identity)
			for i, l := range layouts {
				drawOne(p, l, float32(i%8)*36, float32(i/8)*36)
			}
			p.release()
			ffi.RTEndDraw(g.dc.ptr(), 0, 0)
			ffi.DCSetTarget(g.dc.ptr(), 0)
		}
		frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			frame()
		}
	}

	b.Run("atlas", func(b *testing.B) {
		g.emojis().release()
		run(b, func(p *painter, l *textLayout, x, y float32) {
			l.draw(p, x, y)
		})
	})

	b.Run("direct", func(b *testing.B) {
		run(b, func(p *painter, l *textLayout, x, y float32) {
			ffi.RTDrawTextLayout(p.dc.ptr(), ffi.Point2F{X: x, Y: y}, l.layout.ptr(), p.solid(l.color).ptr(), d2dDrawTextEnableColorFont)
		})
	})
}
