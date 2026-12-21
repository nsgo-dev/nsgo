//go:build ios

package ios

import (
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Nested scroll views: a drag scrolls the innermost scroll view that can
// move its content the way the finger goes. One at its edge that way lets
// its pan fail, so the scroll views around it take the drag, and those
// wait for the pans of the scroll views inside them to fail, so two never
// scroll together. A drag keeps the scroll view it began with.

var (
	selPanRecognizer = sel("panGestureRecognizer")
	selTranslation   = sel("translationInView:")
	selVelocity      = sel("velocityInView:")
	selIsKindOf      = sel("isKindOfClass:")
	selIsDescendant  = sel("isDescendantOfView:")
)

var classZoomPanYield objc.Class

func registerScrollGestures() {
	no := func(objc.ID, objc.SEL, objc.ID) bool { return false }
	classZoomPanYield = register("NsgoZoomPanYield", apple.Class("UIPanGestureRecognizer"),
		[]*objc.Protocol{ffi.GetProtocol("UIGestureRecognizerDelegate")}, []objc.MethodDef{
			{Cmd: sel("shouldBeRequiredToFailByGestureRecognizer:"), Fn: zoomPanYieldRequired},
			{Cmd: sel("gestureRecognizerShouldBegin:"), Fn: zoomPanYieldShouldBegin},
			{Cmd: sel("canPreventGestureRecognizer:"), Fn: no},
			{Cmd: sel("canBePreventedByGestureRecognizer:"), Fn: no},
		})
}

// A zooming UIScrollView's pan can stay possible until lift rather than
// ask to begin when it can't move along the drag. Its ancestors would
// wait for it the entire time. A plain pan knows the direction at its
// own native slop, even when the scroll pan never asks. It recognizes
// only to fail its own scroll pan, never to scroll or cancel touches.
func addZoomPanYield(scroll objc.ID) objc.ID {
	r := ffi.GetIDOfIDSel(ffi.GetID(objc.ID(classZoomPanYield), selAlloc), sel("initWithTarget:action:"), objc.ID(0), objc.SEL(0))
	ffi.SendID(r, selSetDeleg, r)
	ffi.SendInt(r, sel("setMaximumNumberOfTouches:"), 1)
	ffi.SendBool(r, sel("setCancelsTouchesInView:"), false)
	ffi.SendBool(r, sel("setDelaysTouchesEnded:"), false)
	ffi.SendID(scroll, sel("addGestureRecognizer:"), r)
	ffi.Send(r, selRelease)
	return r
}

func zoomPanYieldRequired(self objc.ID, _ objc.SEL, other objc.ID) bool {
	// UIKit can establish failure dependencies before either recognizer
	// has a translation. Link the two pans without deciding who wins yet.
	s := ffi.GetID(self, selView)
	return s != 0 && other == ffi.GetID(s, selPanRecognizer) && anyScrollableAncestor(s, nil)
}

func zoomPanYieldShouldBegin(self objc.ID, _ objc.SEL, r objc.ID) bool {
	return scrollPanYields(ffi.GetID(self, selView), r, true)
}

func scrollMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("gestureRecognizerShouldBegin:"), Fn: scrollPanShouldBegin},
		{Cmd: sel("gestureRecognizer:shouldRequireFailureOfGestureRecognizer:"), Fn: scrollPanWaits},
		{Cmd: selCanBecomeFocused, Fn: scrollCanBecomeFocused},
		{Cmd: sel("didUpdateFocusInContext:withAnimationCoordinator:"), Fn: scrollDidUpdateFocus},
	}
}

// scrollPanShouldBegin lets a scroll view's pan begin unless the drag
// goes past its edge and a scroll view around it can move that way.
func scrollPanShouldBegin(self objc.ID, cmd objc.SEL, r objc.ID) bool {
	if r != ffi.GetID(self, selPanRecognizer) {
		return apple.SuperGetBoolOfID(self, cmd, r)
	}
	if v := scrollView(self); v != nil && v.handleBlocksPan(r) {
		return false
	}
	return !scrollPanYields(self, r, false) && apple.SuperGetBoolOfID(self, cmd, r)
}

func scrollPanYields(s, r objc.ID, horizontalOnly bool) bool {
	d := ffi.GetPointOfID(r, selTranslation, s)
	if d == (apple.CGPoint{}) {
		d = ffi.GetPointOfID(r, selVelocity, s)
	}
	if math.Abs(d.Y) > math.Abs(d.X) && !canScroll(s, false, d.Y) {
		for parent := ffi.GetID(s, selSuperview); parent != 0; parent = ffi.GetID(parent, selSuperview) {
			if overlay := views[parent]; overlay != nil && overlay.hand != nil && overlay.scrollTarget() != nil {
				return true
			}
		}
	}
	return panYieldsToAncestor(d.X, d.Y, horizontalOnly, func(horizontal bool, delta float64) bool {
		return canScroll(s, horizontal, delta)
	}, func(horizontal bool, delta float64) bool {
		return anyScrollableAncestor(s, func(p objc.ID) bool { return canScroll(p, horizontal, delta) })
	})
}

func anyScrollableAncestor(s objc.ID, accepts func(objc.ID) bool) bool {
	scrollClass := apple.Class("UIScrollView")
	for p := ffi.GetID(s, selSuperview); p != 0; p = ffi.GetID(p, selSuperview) {
		if ffi.GetBoolOfClass(p, selIsKindOf, scrollClass) && ffi.GetBool(p, sel("isScrollEnabled")) &&
			(accepts == nil || accepts(p)) {
			return true
		}
	}
	return false
}

// scrollPanWaits makes a scroll view's pan wait for the pans of the
// scroll views inside it, and for the swipe back of the screen around it,
// which fails at once away from the screen's edge: an edge drag goes back
// instead of scrolling.
func scrollPanWaits(self objc.ID, cmd objc.SEL, r, other objc.ID) bool {
	if r == ffi.GetID(self, selPanRecognizer) {
		if v := scrollView(self); v != nil && v.sc.handle.gesture != 0 && other == v.sc.handle.gesture {
			return true
		}
		inner := ffi.GetID(other, selView)
		if inner != 0 && inner != self && ffi.GetBoolOfClass(inner, selIsKindOf, apple.Class("UIScrollView")) &&
			ffi.GetID(inner, selPanRecognizer) == other && ffi.GetBoolOfID(inner, selIsDescendant, self) {
			return true
		}
		if inner != 0 && ffi.GetBoolOfClass(other, selIsKindOf, apple.Class("UIScreenEdgePanGestureRecognizer")) &&
			ffi.GetBoolOfID(self, selIsDescendant, inner) {
			return true
		}
	}
	if ffi.GetBoolOfSel(objc.ID(apple.Class("UIScrollView")), sel("instancesRespondToSelector:"), cmd) {
		return apple.SuperGetBoolOfIDID(self, cmd, r, other)
	}
	return false
}

// canScroll reports whether s can move its content as a finger moves by
// delta along the chosen axis.
func canScroll(s objc.ID, horizontal bool, delta float64) bool {
	at := ffi.GetPoint(s, selContentOffset)
	size := ffi.GetSize(s, sel("contentSize"))
	in := getEdgeInsets(s, sel("adjustedContentInset"))
	seen := ffi.GetRect(s, selBounds).Size
	if horizontal {
		return scrollAxisCanMove(at.X, -in.Left, size.Width+in.Right-seen.Width, delta)
	}
	return scrollAxisCanMove(at.Y, -in.Top, size.Height+in.Bottom-seen.Height, delta)
}
