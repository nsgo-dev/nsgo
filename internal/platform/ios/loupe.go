//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// loupeSession holds the surface's active UITextLoupeSession (iOS 17+),
// shared between native selection areas (selection.go) and custom text
// controls driving ItemTextLoupe (Ref.ShowTextLoupe / Ref.HideTextLoupe).
type loupeSession struct {
	session objc.ID // retained UITextLoupeSession
	owner   *view
	inView  objc.ID
}

var (
	selRetainLoupe     = sel("retain")
	selBeginLoupe      = sel("beginLoupeSessionAtPoint:fromSelectionWidgetView:inView:")
	selMoveLoupe       = sel("moveToPoint:withCaretRect:trackingCaret:")
	selInvalidateLoupe = sel("invalidate")
)

// loupeTestHook, when non-nil in iOS tests, observes loupe lifecycle transitions
// ("begin", "move", "end") on the main thread.
var loupeTestHook func(phase string)

// loupeTestMoveHook, when non-nil in iOS tests, observes the view, point and
// caret rect passed to UITextLoupeSession on each move.
var loupeTestMoveHook func(inView objc.ID, point driver.Point, caret driver.Bounds)

// showLoupe starts or updates the surface's UITextLoupeSession in inView's
// coordinate space for owner. Passing a zero-height caret tracks point
// directly; otherwise UIKit tracks caret. Safe no-op on tvOS and iOS < 17.
func (s *surface) showLoupe(owner *view, inView, widget objc.ID, point driver.Point, caret driver.Bounds) {
	if s == nil || onTV() || owner == nil || inView == 0 {
		return
	}
	class := apple.Class("UITextLoupeSession")
	if class == 0 || !viewVisibleInWindow(owner.native) || inView.Send(sel("window")) == 0 {
		return
	}
	u := planLoupeUpdate(point, caret)
	pt := apple.CGPoint{X: u.pointX, Y: u.pointY}
	rect := apple.Rect(u.caretX, u.caretY, u.caretW, u.caretH)
	if s.loupe.session != 0 && (s.loupe.owner != owner || s.loupe.inView != inView) {
		s.endLoupe(nil)
	}
	if s.loupe.session == 0 {
		sess := objc.Send[objc.ID](objc.ID(class), selBeginLoupe, pt, widget, inView)
		if sess == 0 {
			return
		}
		sess.Send(selRetainLoupe)
		s.loupe = loupeSession{session: sess, owner: owner, inView: inView}
		if loupeTestHook != nil {
			loupeTestHook("begin")
		}
	}
	s.loupe.session.Send(selMoveLoupe, pt, rect, u.trackingCaret)
	if loupeTestMoveHook != nil {
		loupeTestMoveHook(inView, point, caret)
	}
	if loupeTestHook != nil {
		loupeTestHook("move")
	}
}

// endLoupe invalidates and releases the active UITextLoupeSession. When owner
// is non-nil, only a session owned by owner is ended.
func (s *surface) endLoupe(owner *view) {
	if s == nil || s.loupe.session == 0 {
		return
	}
	if owner != nil && s.loupe.owner != owner {
		return
	}
	sess := s.loupe.session
	s.loupe = loupeSession{}
	sess.Send(selInvalidateLoupe)
	sess.Send(selRelease)
	if loupeTestHook != nil {
		loupeTestHook("end")
	}
}

// pruneLoupe dismisses the active loupe when its owner was removed, hidden or
// detached from a window.
func (s *surface) pruneLoupe() {
	if s == nil || s.loupe.session == 0 {
		return
	}
	v := s.loupe.owner
	if v == nil || int(v.id) >= len(s.views) || s.views[v.id] != v || !viewVisibleInWindow(v.native) {
		s.endLoupe(nil)
	}
}

// viewVisibleInWindow reports whether UIView n is attached to a window and
// neither it nor any ancestor is hidden.
func viewVisibleInWindow(n objc.ID) bool {
	if n == 0 || n.Send(sel("window")) == 0 {
		return false
	}
	for cur := n; cur != 0; cur = cur.Send(selSuperview) {
		if objc.Send[bool](cur, sel("isHidden")) {
			return false
		}
	}
	return true
}

// rootView returns v's modal root when inside a modal, else the surface root:
// the coordinate space of PagePosition and Ref.Bounds().
func (v *view) rootView() objc.ID {
	root := v.surface.native
	for n := v.native; n != 0 && n != root; n = n.Send(selSuperview) {
		if m := views[n]; m != nil && m.native == n && m.kind == driver.KindModal {
			return n
		}
	}
	return root
}

// showTextLoupe handles ItemTextLoupe with On true for v.
func (v *view) showTextLoupe(point driver.Point, caret driver.Bounds) {
	v.surface.showLoupe(v, v.rootView(), 0, point, caret)
}
