//go:build ios

package ios

import (
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Scroll targets (View.ScrollTarget): a view laid over a scroll view, not
// in it, gets a vertical pan recognizer of its own that moves the
// target's content as the finger goes, stretching past its edges as
// UIScrollView does, and lets it glide on at UIKit's normal deceleration,
// all on the main thread without a trip through the core. Once the pan
// begins, UIKit cancels the touches of the views under the finger. A
// display link asking for the screen's full rate runs from the drag's start
// to the glide's end: a ProMotion screen otherwise shows the moves at 60 Hz,
// where a scroll view's own drag goes at 120.

var (
	selHandScroll = sel("nsgoHandScroll:")
	selHandGlide  = sel("nsgoHandGlide:")
)

// handScroll is a view's hand off of the scrolls that begin on it.
type handScroll struct {
	pan    objc.ID // its UIPanGestureRecognizer
	target *view   // the scroll view the drag or glide moves
	from   float64 // the target's offset as the drag began
	link   objc.ID // the CADisplayLink of the drag and glide, retained
	glides bool    // whether the link steps a glide
	speed  float64 // the glide's, in points per second
	last   float64 // the glide's last frame timestamp
}

func handScrollMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: selHandScroll, Fn: handScrolled},
		{Cmd: selHandGlide, Fn: handGlided},
	}
}

// setScrollTarget adds or removes v's pan for its ScrollTarget.
func (v *view) setScrollTarget(target driver.NodeID) {
	switch {
	case target != 0 && v.hand == nil:
		r := ffi.GetIDOfIDSel(ffi.GetID(objc.ID(apple.Class("UIPanGestureRecognizer")), selAlloc), sel("initWithTarget:action:"), v.native, selHandScroll)
		ffi.SendID(r, selSetDeleg, v.native)
		ffi.SendID(v.native, sel("addGestureRecognizer:"), r)
		ffi.Send(r, selRelease)
		v.hand = &handScroll{pan: r}
	case target == 0 && v.hand != nil:
		v.hand.stopGlide(false)
		ffi.SendID(v.native, sel("removeGestureRecognizer:"), v.hand.pan)
		v.hand = nil
	}
}

// scrollTarget returns the live scrollable vertical view v hands its scrolls to, or nil.
func (v *view) scrollTarget() *view {
	t := v.surface.viewOf(v.props.ScrollTarget)
	if t == nil || t.sc == nil || t.sc.config.Horizontal || !ffi.GetBool(t.native, sel("isScrollEnabled")) {
		return nil
	}
	return t
}

// handShouldBegin lets the pan begin on a drag that goes more up or down
// than sideways, while v has a target.
func handShouldBegin(v *view, r objc.ID) bool {
	if v.scrollTarget() == nil {
		return false
	}
	d := ffi.GetPointOfID(r, selVelocity, v.native)
	return handShouldBeginDelta(d.X, d.Y)
}

func handScrolled(self objc.ID, _ objc.SEL, r objc.ID) {
	v := views[self]
	if v == nil || v.hand == nil {
		return
	}
	h := v.hand
	switch ffi.GetInt(r, selState) {
	case stateBegan:
		t := v.scrollTarget()
		h.stopGlide(t != nil && h.target == t)
		if t == nil {
			return
		}
		h.target = t
		at := ffi.GetPoint(t.native, selContentOffset)
		if ffi.GetBool(t.native, sel("isDecelerating")) {
			// Caught while gliding: stop where it is.
			ffi.SendPointBool(t.native, sel("setContentOffset:animated:"), at, false)
			t.scrollEvent(driver.EventMomentumEnd)
		}
		h.from = at.Y
		h.run(v)
		t.scrollEvent(driver.EventScrollDragStart)
	case stateChanged:
		if t := h.live(); t != nil {
			d := ffi.GetPointOfID(r, selTranslation, v.surface.native)
			h.place(stretched(t.native, h.from-d.Y))
		}
	case stateEnded, stateCancelled, stateFailed:
		t := h.live()
		if t == nil {
			h.stopLink()
			return
		}
		t.scrollEvent(driver.EventScrollDragEnd)
		start, end := scrollLimits(t.native)
		at := ffi.GetPoint(t.native, selContentOffset)
		if at.Y < start.Y || at.Y > end.Y {
			// Stretched past an edge: spring back, which UIKit reports as
			// scrollViewDidEndScrollingAnimation.
			at.Y = min(max(at.Y, start.Y), end.Y)
			h.stopLink()
			h.target = nil
			ffi.SendPointBool(t.native, sel("setContentOffset:animated:"), at, true)
			return
		}
		speed := -ffi.GetPointOfID(r, selVelocity, v.surface.native).Y
		if math.Abs(speed) < 20 {
			h.stopLink()
			h.target = nil
			t.scrollEvent(driver.EventScrollEnd)
			return
		}
		h.glides, h.speed, h.last = true, speed, 0
		t.scrollEvent(driver.EventMomentumStart)
	}
}

// handGlided steps a glide one frame, until it slows to rest, meets an
// edge or the finger takes the scroll view; during the drag it only keeps
// the screen at its full rate.
func handGlided(self objc.ID, _ objc.SEL, link objc.ID) {
	v := views[self]
	if v == nil || v.hand == nil {
		ffi.Send(link, sel("invalidate"))
		return
	}
	h := v.hand
	if !h.glides {
		return
	}
	t := h.live()
	if t == nil {
		h.stopGlide(false)
		return
	}
	if ffi.GetBool(t.native, sel("isTracking")) {
		// Caught by the finger: the scroll view's own drag goes on from here.
		h.stopGlide(true)
		return
	}
	now := ffi.GetFloat(link, sel("targetTimestamp"))
	if h.last == 0 {
		h.last = ffi.GetFloat(link, selTimestamp)
	}
	dt := now - h.last
	h.last = now
	start, end := scrollLimits(t.native)
	at := ffi.GetPoint(t.native, selContentOffset)
	nextY, nextSpeed, step, done := handGlideStep(at.Y, h.speed, dt, start.Y, end.Y)
	if !step {
		return
	}
	h.speed = nextSpeed
	h.place(nextY)
	if done {
		h.stopGlide(false)
	}
}

// place moves the target's content to offset y.
func (h *handScroll) place(y float64) {
	at := ffi.GetPoint(h.target.native, selContentOffset)
	at.Y = y
	ffi.SendPoint(h.target.native, sel("setContentOffset:"), at)
}

// live returns the target of the drag or glide while it is alive.
func (h *handScroll) live() *view {
	t := h.target
	if t == nil || t.surface.viewOf(t.id) != t {
		h.target = nil
		return nil
	}
	return t
}

// run starts the display link on v, at the screen's full rate.
func (h *handScroll) run(v *view) { h.link = v.surface.fullRateLink(v.native, selHandGlide) }

// stopLink stops the display link.
func (h *handScroll) stopLink() {
	if h.link != 0 {
		stopLink(h.link)
		h.link = 0
	}
}

// stopGlide ends a drag or glide. When caught is true (a new drag took over),
// only EventMomentumEnd is emitted, matching UIKit's scroll-end contract.
func (h *handScroll) stopGlide(caught bool) {
	h.stopLink()
	if !h.glides {
		return
	}
	h.glides = false
	if t := h.live(); t != nil {
		t.scrollEvent(driver.EventMomentumEnd)
		if !caught {
			t.scrollEvent(driver.EventScrollEnd)
		}
	}
	h.target = nil
}

// stretched is where offset y shows scroll view n, past its edges giving
// way less the further it goes when bounces are enabled, as UIScrollView's
// rubber band.
func stretched(n objc.ID, y float64) float64 {
	start, end := scrollLimits(n)
	d := ffi.GetRect(n, selBounds).Size.Height
	bounces := ffi.GetBool(n, sel("bounces"))
	return handStretch(y, start.Y, end.Y, d, bounces)
}
