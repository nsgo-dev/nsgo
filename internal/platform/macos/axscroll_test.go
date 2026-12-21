//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// A scroll bar's value is where the view is scrolled to along its axis,
// from 0 at the content's start to 1 at its end.
func TestScrollBarValues(t *testing.T) {
	v := &view{kind: driver.KindScroll, frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 200}},
		sc: &scrollState{content: driver.Size{Width: 100, Height: 600}}}
	for _, c := range []struct {
		at   driver.Points
		want float64
	}{{0, 0}, {200, 0.5}, {400, 1}, {-30, 0}, {450, 1}} {
		v.sc.at.Y = c.at
		if got := v.axScrolled(); got != c.want {
			t.Errorf("at %v: %v, want %v", c.at, got, c.want)
		}
	}
	v.sc.config.Horizontal, v.sc.content = true, driver.Size{Width: 400, Height: 200}
	v.sc.at = driver.Point{X: 150}
	if got := v.axScrolled(); got != 0.5 {
		t.Errorf("horizontal: %v, want 0.5", got)
	}
	v.sc.content.Width = 50
	if got := v.axScrolled(); got != 0 {
		t.Errorf("content shorter than the view: %v", got)
	}
	if r, ok := v.axScrollRole(); !ok || r[0] != "AXScrollArea" {
		t.Errorf("role %v", r)
	}
}

// A horizontal scroll bar's frame lies along the scroll view's bottom edge on screen, where the view draws its indicator.
func TestHorizontalScrollBarFrame(t *testing.T) {
	onMain(func() {
		loadAppKit()
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(220, 310, 600, 400), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		defer ffi.Send(window, selRelease)
		root := ffi.GetIDOfRect(ffi.GetID(objc.ID(classView), selAlloc), sel("initWithFrame:"), apple.Rect(0, 0, 600, 400))
		ffi.SendID(window, sel("setContentView:"), root)
		defer ffi.Send(root, selRelease)
		v := &view{kind: driver.KindScroll, native: ffi.GetID(objc.ID(classView), selNew),
			frame: driver.Bounds{Origin: driver.Point{X: 30, Y: 20}, Size: driver.Size{Width: 300, Height: 120}},
			sc:    &scrollState{config: driver.ScrollConfig{Horizontal: true}, content: driver.Size{Width: 900, Height: 120}}}
		views[v.native] = v
		defer delete(views, v.native)
		defer ffi.Send(v.native, selRelease)
		defer v.releaseAXBar()
		ffi.SendID(root, selAddSubview, v.native)
		ffi.SendRect(v.native, selSetFrame, apple.Rect(30, 20, 300, 120))
		// The view's bottom is 20+120 below the content's top at screen y 710.
		want := apple.Rect(250, 710-140, 300, axBarWidth)
		if got := ffi.GetRect(v.axScrollBar(), sel("accessibilityFrame")); got != want {
			t.Errorf("frame %+v, want %+v", got, want)
		}
	})
}

func TestScrollBarAccessibilityFrame(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(100, 80, 360, 240), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		defer ffi.Send(window, selRelease)
		s := &surface{native: ffi.GetID(window, sel("contentView")), directed: true, views: []*view{nil},
			animator: driver.NewAnimator(func(driver.Event) {})}
		defer func() {
			for _, v := range s.views {
				if v != nil {
					s.delete(v, false)
				}
			}
		}()

		origin := ffi.GetRectOfRect(window, sel("convertRectToScreen:"), apple.CGRect{}).Origin
		mountBar := func(horizontal bool, attr string) (*view, objc.ID) {
			t.Helper()
			v := s.create(driver.KindScroll, driver.NodeID(len(s.views)))
			s.views = append(s.views, v)
			v.sc.config.Horizontal = horizontal
			v.frame.Size = driver.Size{Width: 140, Height: 90}
			ffi.SendRect(v.native, selSetFrame, apple.Rect(35, 45, 140, 90))
			ffi.SendID(s.native, selAddSubview, v.native)
			el := ffi.GetID(v.native, sel(attr))
			if el == 0 {
				t.Fatalf("missing %s", attr)
			}
			return v, ffi.GetID(el, sel("retain"))
		}
		checkFrame := func(phase string, el objc.ID, want apple.CGRect) {
			t.Helper()
			if got := ffi.GetRect(el, sel("accessibilityFrame")); got != want {
				t.Errorf("%s: accessibilityFrame = %+v, want %+v", phase, got, want)
			}
		}

		vertical, bar := mountBar(false, "accessibilityVerticalScrollBar")
		defer ffi.Send(bar, selRelease)
		checkFrame("LTR", bar, apple.Rect(origin.X+165, origin.Y+45, 10, 90))
		ffi.SendSize(vertical.native, selSetFrameSize, apple.CGSize{Width: 200, Height: 115})
		checkFrame("resized in LTR", bar, apple.Rect(origin.X+225, origin.Y+45, 10, 115))

		s.rtl = true
		s.directTree(s.native)
		checkFrame("same bar in RTL", bar, apple.Rect(origin.X+35, origin.Y+45, 10, 115))

		_, horizontal := mountBar(true, "accessibilityHorizontalScrollBar")
		defer ffi.Send(horizontal, selRelease)
		checkFrame("horizontal bottom edge", horizontal, apple.Rect(origin.X+35, origin.Y+45, 140, 10))

		ffi.Send(vertical.native, selRemoveFromSuperview)
		checkFrame("without a window", bar, apple.CGRect{})
		ffi.SendID(s.native, selAddSubview, vertical.native)
		s.delete(vertical, false)
		checkFrame("after teardown", bar, apple.CGRect{})
	})
}
