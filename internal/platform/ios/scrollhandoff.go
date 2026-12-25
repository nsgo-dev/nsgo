//go:build ios

package ios

import (
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Horizontal drag handoff on iOS: UIKit hands nested scroll drags over only for
// zoomable scroll views. A drag that starts at an inner horizontal scroll
// view's edge already yields in scrollPanShouldBegin, but a drag that reaches
// the edge mid-gesture rubber-bands the inner view and never turns an enclosing
// horizontal pager. Each scroll view's panGestureRecognizer also invokes
// nsgoScrollPanned: after UIKit's own move; while the drag moves past the inner
// edge, the inner view is held at its edge with bounces disabled and the outer
// horizontal scroll view tracks the finger via driver.ScrollHandoff, gliding to
// its snapped page on release with full drag/momentum lifecycle events.
//
// Vertical nesting is left to UIKit (pull-to-refresh, sheets, and keyboard
// dismissal depend on its vertical gestures).

var selScrollPanned = sel("nsgoScrollPanned:")

type dragHandoff struct {
	inner, outer driver.NodeID
	handoff      driver.ScrollHandoff
	// moved is the finger's last window-space x translation scaled into the
	// inner and outer scroll views' own x coordinates (handling mirrored/RTL views).
	moved [2]float64
	// savedBounces preserves inner.bounces while bounces is temporarily off.
	savedBounces bool
	hasBounces   bool
}

func scrollHorizontalRange(scroll objc.ID) driver.ScrollRange {
	in := objc.Send[edgeInsets](scroll, sel("adjustedContentInset"))
	size := objc.Send[apple.CGSize](scroll, sel("contentSize"))
	seen := objc.Send[apple.CGRect](scroll, selBounds).Size
	return driver.NewScrollRange(
		driver.Points(-in.Left),
		driver.Points(size.Width+in.Right-seen.Width),
	)
}

// panAlongX returns pan's horizontal translation measured in window coordinates
// and scaled into view's x direction. Reading translation in the scroll view
// itself would include the view's own scrolling bounds origin and feed back
// into the drag.
func panAlongX(pan, view objc.ID) float64 {
	from := objc.Send[apple.CGPoint](view, sel("convertPoint:fromView:"), apple.CGPoint{}, objc.ID(0))
	to := objc.Send[apple.CGPoint](view, sel("convertPoint:fromView:"), apple.CGPoint{X: 1}, objc.ID(0))
	return objc.Send[apple.CGPoint](pan, selTranslation, objc.ID(0)).X * (to.X - from.X)
}

func beginDragHandoff(pan objc.ID, inner, outer *view) *dragHandoff {
	inAt := objc.Send[apple.CGPoint](inner.native, selContentOffset)
	outAt := objc.Send[apple.CGPoint](outer.native, selContentOffset)
	return &dragHandoff{
		inner:   inner.id,
		outer:   outer.id,
		handoff: driver.NewScrollHandoff(driver.Points(inAt.X), driver.Points(outAt.X)),
		moved:   [2]float64{panAlongX(pan, inner.native), panAlongX(pan, outer.native)},
	}
}

func (h *dragHandoff) restoreBounces(inner objc.ID) {
	if h.hasBounces {
		inner.Send(sel("setBounces:"), h.savedBounces)
		h.hasBounces = false
	}
}

func handoffHeldAt(inner objc.ID) apple.CGPoint {
	at := objc.Send[apple.CGPoint](inner, selContentOffset)
	r := scrollHorizontalRange(inner)
	return apple.CGPoint{X: float64(r.Clamp(driver.Points(at.X))), Y: at.Y}
}

// handoffAround returns the nearest enclosing horizontal non-zooming scroll
// view that can take over drags past inner's edges, or nil.
func (s *surface) handoffAround(inner *view) *view {
	if inner == nil || inner.sc == nil || !inner.sc.config.Horizontal || inner.sc.config.Zooms() {
		return nil
	}
	for n := inner.native.Send(selSuperview); n != 0 && n != s.native; n = n.Send(selSuperview) {
		o := views[n]
		if o != nil && o.native == n && o.sc != nil &&
			o.sc.config.Horizontal && !o.sc.config.Zooms() &&
			objc.Send[bool](o.native, sel("isScrollEnabled")) {
			return o
		}
	}
	return nil
}

// handoffHolds returns the clamped edge offset for inner while an enclosing
// scroll view holds its drag, suppressing inner momentum on lift.
func (s *surface) handoffHolds(inner *view) (apple.CGPoint, bool) {
	if s.dragHandoff == nil || inner == nil || s.dragHandoff.inner != inner.id || !s.dragHandoff.handoff.HoldsOuter() {
		return apple.CGPoint{}, false
	}
	return handoffHeldAt(inner.native), true
}

// takeHandoffGlide clears and reports whether id was gliding to the target of
// a handed-off drag.
func (s *surface) takeHandoffGlide(id driver.NodeID) bool {
	if id != 0 && s.handoffGlide == id {
		s.handoffGlide = 0
		return true
	}
	return false
}

// clearDragHandoff drops any handoff state referencing deleted view v.
func (s *surface) clearDragHandoff(v *view) {
	if v == nil {
		return
	}
	if s.handoffGlide == v.id {
		s.handoffGlide = 0
	}
	if h := s.dragHandoff; h != nil && (h.inner == v.id || h.outer == v.id) {
		if inner := s.viewOf(h.inner); inner != nil && inner.native != 0 {
			h.restoreBounces(inner.native)
		}
		s.dragHandoff = nil
	}
}

func scrollPanned(self objc.ID, _ objc.SEL, pan objc.ID) {
	v := scrollView(self)
	if v == nil || v.surface == nil {
		return
	}
	s := v.surface
	const (
		stateBegan     = 1
		stateChanged   = 2
		stateEnded     = 3
		stateCancelled = 4
		stateFailed    = 5
	)
	state := objc.Send[int](pan, sel("state"))
	if state == stateBegan {
		if h := s.dragHandoff; h != nil {
			if prev := s.viewOf(h.inner); prev != nil && prev.native != 0 {
				h.restoreBounces(prev.native)
			}
			s.dragHandoff = nil
		}
		if outer := s.handoffAround(v); outer != nil {
			s.dragHandoff = beginDragHandoff(pan, v, outer)
		}
		return
	}
	h := s.dragHandoff
	if h == nil || h.inner != v.id {
		return
	}
	outer := s.viewOf(h.outer)
	if outer == nil || outer.sc == nil {
		h.restoreBounces(v.native)
		s.dragHandoff = nil
		return
	}
	if state == stateChanged {
		now := [2]float64{panAlongX(pan, v.native), panAlongX(pan, outer.native)}
		// Content moves opposite to the finger.
		by := [2]float64{h.moved[0] - now[0], h.moved[1] - now[1]}
		h.moved = now
		inAt := objc.Send[apple.CGPoint](v.native, selContentOffset)
		outAt := objc.Send[apple.CGPoint](outer.native, selContentOffset)
		m, ok := h.handoff.Moved(
			driver.Points(inAt.X),
			driver.Points(by[0]),
			driver.Points(by[1]),
			scrollHorizontalRange(v.native),
			driver.Points(outAt.X),
			scrollHorizontalRange(outer.native),
		)
		if !ok {
			return
		}
		if h.handoff.HoldsOuter() {
			if !h.hasBounces {
				h.savedBounces = objc.Send[bool](v.native, sel("bounces"))
				h.hasBounces = true
				v.native.Send(sel("setBounces:"), false)
			}
		} else {
			h.restoreBounces(v.native)
		}
		v.native.Send(sel("setContentOffset:animated:"), apple.CGPoint{X: float64(m.Inner), Y: inAt.Y}, false)
		outer.native.Send(sel("setContentOffset:animated:"), apple.CGPoint{X: float64(m.Outer), Y: outAt.Y}, false)
		if m.OuterBegan {
			outer.scrollEvent(driver.EventScrollDragStart)
		}
		return
	}
	if state != stateEnded && state != stateCancelled && state != stateFailed {
		return
	}
	s.dragHandoff = nil
	h.restoreBounces(v.native)
	if !h.handoff.MovedOuter() {
		return
	}
	cancelled := state != stateEnded
	var velocity float32
	if !cancelled {
		// UIKit velocity is points/sec; ScrollHandoff.Release expects points/ms
		// along the offset (opposite to the finger).
		velocity = float32(-objc.Send[apple.CGPoint](pan, selVelocity, outer.native).X / 1000.0)
	}
	at := objc.Send[apple.CGPoint](outer.native, selContentOffset)
	seen := objc.Send[apple.CGRect](outer.native, selBounds).Size
	content := objc.Send[apple.CGSize](outer.native, sel("contentSize"))
	b := &outer.sc.config.Behavior
	target := h.handoff.Release(
		driver.Points(at.X),
		velocity,
		scrollHorizontalRange(outer.native),
		b,
		driver.Points(seen.Width),
		driver.Points(content.Width)+b.ContentInset.Right,
	)
	outer.scrollEvent(driver.EventScrollDragEnd)
	if math.Abs(float64(target)-at.X) > 0.5 {
		s.handoffGlide = outer.id
		outer.native.Send(sel("setContentOffset:animated:"), apple.CGPoint{X: float64(target), Y: at.Y}, true)
		outer.scrollEvent(driver.EventMomentumStart)
	} else {
		outer.scrollEvent(driver.EventScrollEnd)
	}
}
