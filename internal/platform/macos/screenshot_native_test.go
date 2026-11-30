//go:build darwin && !ios && nsgotest

package macos

import (
	"bytes"
	"image/png"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestBitmapRepIsAllZero(t *testing.T) {
	onMain(func() {
		loadAppKit()
		rep := objc.ID(apple.Class("NSBitmapImageRep")).Send(selAlloc).Send(
			sel("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:"),
			uintptr(0), 4, 4, 8, 4, true, false, apple.NSString("NSCalibratedRGBColorSpace"), 16, 32,
		)
		if rep == 0 {
			t.Fatal("failed to allocate NSBitmapImageRep")
		}
		defer rep.Send(selRelease)
		ptr := objc.Send[*byte](rep, sel("bitmapData"))
		buf := unsafe.Slice(ptr, 4*16)
		clear(buf)
		if !bitmapRepIsAllZero(rep) {
			t.Fatal("zeroed alpha bitmap reported non-zero")
		}
		// Pure opaque black (RGBA = 0,0,0,255) must not be treated as empty.
		buf[3] = 0xff
		if bitmapRepIsAllZero(rep) {
			t.Fatal("opaque black pixel reported all-zero")
		}
	})
}

func TestHiddenWindowSkipsCompositeAndUsesFallback(t *testing.T) {
	onMain(func() {
		loadAppKit()
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 120, 80), uint(styleTitled), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 120, Height: 80}, false)
		s.window = window
		window.Send(sel("setContentView:"), s.native)
		defer func() {
			s.close()
			window.Send(sel("close"))
			window.Send(selRelease)
		}()

		// An ordered-out window is not visible, so WindowServer cannot composite it.
		ts := &testSurface{s: s, own: s, fixed: true}
		bounds := objc.Send[apple.CGRect](s.native, selBounds)
		if data, retry := ts.compositedAttempt(bounds); data != nil || retry {
			t.Fatalf("hidden window compositedAttempt = (len=%d, retry=%v), want (nil, false)", len(data), retry)
		}
		fallbackPNG := ts.fallbackScreenshot()
		cfg, err := png.DecodeConfig(bytes.NewReader(fallbackPNG))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			t.Fatalf("fallback PNG invalid: cfg=%+v err=%v", cfg, err)
		}
	})
}

// A window partly off its screen, as one larger than the screen is when centred on it, is captured whole: the part off the screen shows the window's content, not transparency. https://github.com/nsgo-dev/nsgo/issues/2788
func TestOffscreenPartOfWindowIsCaptured(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		main := objc.ID(apple.Class("NSScreen")).Send(sel("screens")).Send(sel("objectAtIndex:"), uint(0))
		screen := objc.Send[apple.CGRect](main, sel("frame"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(screen.Origin.X-200, screen.Origin.Y+100, 300, 120), uint(styleTitled), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 300, Height: 120}, false)
		s.window = window
		window.Send(sel("setContentView:"), s.native)
		defer func() {
			s.close()
			window.Send(sel("close"))
			window.Send(selRelease)
		}()
		s.native.Send(selSetWantsLayer, true)
		red := apple.CGColor(driver.RGB(0xff0000))
		defer apple.Release(red)
		s.native.Send(selLayer).Send(sel("setBackgroundColor:"), red)
		window.Send(sel("orderFrontRegardless"))
		// AppKit keeps a titled window's title bar on the screen but lets its sides go off it; put it back where the test wants it.
		window.Send(sel("setFrameOrigin:"), apple.CGPoint{X: screen.Origin.X - 200, Y: screen.Origin.Y + 100})

		ts := &testSurface{s: s, own: s, fixed: true}
		bounds := objc.Send[apple.CGRect](s.native, selBounds)
		var data []byte
		for range 20 {
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.05))
			if data, _ = ts.compositedAttempt(bounds); data != nil {
				break
			}
		}
		if data == nil {
			t.Skip("WindowServer gives no picture of the window here, so the composited pixels are not checked")
		}
		if frame := objc.Send[apple.CGRect](window, sel("frame")); frame.Origin.X >= screen.Origin.X {
			t.Skipf("the window stayed on the screen at %v", frame)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		for _, x := range []int{b.Min.X + 2, b.Max.X - 3} {
			r, g, _, a := img.At(x, b.Min.Y+b.Dy()/2).RGBA()
			if a < 0xf000 || r < 0xc000 || g > 0x4000 {
				t.Errorf("the pixel at x=%d of a %v capture is rgba(%d,%d,…,%d), want the window's red", x, b, r>>8, g>>8, a>>8)
			}
		}
	})
}
