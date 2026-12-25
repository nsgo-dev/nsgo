//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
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
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(220, 310, 600, 400), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer window.Send(selRelease)
		root := objc.ID(classView).Send(selAlloc).Send(sel("initWithFrame:"), apple.Rect(0, 0, 600, 400))
		window.Send(sel("setContentView:"), root)
		defer root.Send(selRelease)
		v := &view{kind: driver.KindScroll, native: objc.ID(classView).Send(selNew),
			frame: driver.Bounds{Origin: driver.Point{X: 30, Y: 20}, Size: driver.Size{Width: 300, Height: 120}},
			sc:    &scrollState{config: driver.ScrollConfig{Horizontal: true}, content: driver.Size{Width: 900, Height: 120}}}
		views[v.native] = v
		defer delete(views, v.native)
		defer v.native.Send(selRelease)
		defer v.releaseAXBar()
		root.Send(selAddSubview, v.native)
		v.native.Send(selSetFrame, apple.Rect(30, 20, 300, 120))
		// The view's bottom is 20+120 below the content's top at screen y 710.
		want := apple.Rect(250, 710-140, 300, axBarWidth)
		if got := objc.Send[apple.CGRect](v.axScrollBar(), sel("accessibilityFrame")); got != want {
			t.Errorf("frame %+v, want %+v", got, want)
		}
	})
}

func TestScrollBarAccessibilityFrame(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(100, 80, 360, 240), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer window.Send(selRelease)
		s := &surface{native: window.Send(sel("contentView")), directed: true, views: []*view{nil},
			animator: driver.NewAnimator(func(driver.Event) {})}
		defer func() {
			for _, v := range s.views {
				if v != nil {
					s.delete(v, false)
				}
			}
		}()

		origin := objc.Send[apple.CGRect](window, sel("convertRectToScreen:"), apple.CGRect{}).Origin
		mountBar := func(horizontal bool, attr string) (*view, objc.ID) {
			t.Helper()
			v := s.create(driver.KindScroll, driver.NodeID(len(s.views)))
			s.views = append(s.views, v)
			v.sc.config.Horizontal = horizontal
			v.frame.Size = driver.Size{Width: 140, Height: 90}
			v.native.Send(selSetFrame, apple.Rect(35, 45, 140, 90))
			s.native.Send(selAddSubview, v.native)
			el := v.native.Send(sel(attr))
			if el == 0 {
				t.Fatalf("missing %s", attr)
			}
			return v, el.Send(sel("retain"))
		}
		checkFrame := func(phase string, el objc.ID, want apple.CGRect) {
			t.Helper()
			if got := objc.Send[apple.CGRect](el, sel("accessibilityFrame")); got != want {
				t.Errorf("%s: accessibilityFrame = %+v, want %+v", phase, got, want)
			}
		}

		vertical, bar := mountBar(false, "accessibilityVerticalScrollBar")
		defer bar.Send(selRelease)
		checkFrame("LTR", bar, apple.Rect(origin.X+165, origin.Y+45, 10, 90))
		vertical.native.Send(selSetFrameSize, apple.CGSize{Width: 200, Height: 115})
		checkFrame("resized in LTR", bar, apple.Rect(origin.X+225, origin.Y+45, 10, 115))

		s.rtl = true
		s.directTree(s.native)
		checkFrame("same bar in RTL", bar, apple.Rect(origin.X+35, origin.Y+45, 10, 115))

		_, horizontal := mountBar(true, "accessibilityHorizontalScrollBar")
		defer horizontal.Send(selRelease)
		checkFrame("horizontal bottom edge", horizontal, apple.Rect(origin.X+35, origin.Y+45, 140, 10))

		vertical.native.Send(selRemoveFromSuperview)
		checkFrame("without a window", bar, apple.CGRect{})
		s.native.Send(selAddSubview, vertical.native)
		s.delete(vertical, false)
		checkFrame("after teardown", bar, apple.CGRect{})
	})
}
