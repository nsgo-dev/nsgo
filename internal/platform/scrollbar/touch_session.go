package scrollbar

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TouchView is the state needed to arbitrate and move a desktop touch drag.
type TouchView struct {
	Config          *driver.ScrollConfig
	Offset          driver.Point
	Frame, Content  driver.Size
	Zoom            float64 // the zoom scale of a view that zooms
	Deleted, Moving bool
	Refreshing      bool
}

// limits returns the offsets v rests within along one axis.
func (v *TouchView) limits(horizontal bool) (lo, hi driver.Points) {
	if v.Config.Zooms() {
		return ZoomAxisLimits(v.Config, v.Frame, v.Content, v.Zoom, horizontal)
	}
	if horizontal != v.Config.Horizontal {
		at := v.Offset.Y
		if horizontal {
			at = v.Offset.X
		}
		return at, at
	}
	return Limits(v.Config, v.Frame, v.Content, v.Refreshing)
}

// crosses reports whether v, scrolling along the other axis, also has room
// along this one, as a zooming view does once its content is wider than it.
func (v *TouchView) crosses(horizontal bool) bool {
	lo, hi := v.limits(horizontal)
	return v.Config.Zooms() && hi > lo
}

// drag returns where v shows a finger's offset raw along one axis.
func (v *TouchView) drag(raw driver.Points, horizontal bool) driver.Points {
	lo, hi := v.limits(horizontal)
	if horizontal != v.Config.Horizontal && lo == hi {
		return lo
	}
	return Dragged(raw, lo, hi, v.viewport(horizontal), !v.Config.Behavior.NoBounces)
}

// undrag returns the finger's offset that shows as at along one axis.
func (v *TouchView) undrag(at driver.Points, horizontal bool) driver.Points {
	lo, hi := v.limits(horizontal)
	switch dim := v.viewport(horizontal); {
	case v.Config.Behavior.NoBounces:
	case at < lo:
		return lo - unrubber(lo-at, dim)
	case at > hi:
		return hi + unrubber(at-hi, dim)
	}
	return at
}

func (v *TouchView) viewport(horizontal bool) driver.Points {
	if horizontal {
		return v.Frame.Width
	}
	return v.Frame.Height
}

// Release returns how v comes to rest let go at velocity, in points per
// millisecond: along its axis as Release has it, and along the other too
// when it zooms. Hidden (Unlaid), it stays where it is.
func (v TouchView) Release(velocity driver.Point, now time.Time) Motion {
	if Unlaid(v.Frame) {
		return Motion{}
	}
	c := v.Config
	lo, hi := v.limits(c.Horizontal)
	m := Release(c, v.Frame, v.Content, v.Offset, float32(Along(c, velocity)), lo, hi, now)
	if c.Zooms() {
		// The snap points lie along the view's axis.
		other := *c
		other.Horizontal = !c.Horizontal
		other.Behavior.Paging, other.Behavior.SnapToInterval, other.Behavior.SnapToOffsets = false, 0, nil
		lo, hi = v.limits(other.Horizontal)
		if cross := Release(&other, v.Frame, v.Content, v.Offset, float32(Along(&other, velocity)), lo, hi, now); cross.Moves() {
			m.cross = &cross
		}
	}
	return m
}

// TouchHost keeps native press cancellation, scrolling and indicators in
// the backend while TouchSession owns which scroll view takes a finger.
type TouchHost[V comparable] struct {
	State     func(V) TouchView
	Interrupt func(V)
	Begin     func(V, bool)
	Move      func(V, driver.Point)
	Show      func(V)
	// End reports that the finger let go of the view it dragged, which
	// refreshes when refresh says so.
	End func(v V, refresh bool)
	// Glide moves a let go view on, or a stopped one back to an edge or a
	// snap point; Rest reports that a let go view stays where it is.
	Glide   func(V, Motion)
	Rest    func(V)
	Blocked bool
	// Still has a released view settle without gliding on, for people who turned motion off.
	Still bool
}

// TouchSession follows the scroll views under one finger, innermost first.
type TouchSession[V comparable] struct {
	views  []V
	drags  []*TouchDrag
	braked []V // the views whose motion the finger stopped
	ended  bool
	Taken  V
	Drag   *TouchDrag
	Braked bool
}

// NewTouchSession brakes ongoing motion and skips views that cannot scroll.
// under is the outermost-first hit-test result.
func NewTouchSession[V comparable](under []V, at driver.Point, now time.Time, host TouchHost[V]) *TouchSession[V] {
	session := &TouchSession[V]{}
	for _, v := range slices.Backward(under) {
		state := host.State(v)
		if state.Config.Behavior.NoScroll {
			continue
		}
		if state.Moving {
			host.Interrupt(v)
			session.braked, session.Braked = append(session.braked, v), true
		}
		session.views = append(session.views, v)
		session.drags = append(session.drags, NewTouchDrag(at, now))
	}
	if len(session.views) == 0 {
		return nil
	}
	return session
}

// Holds reports whether the finger holds v where it is: it drags v, or stopped v's motion and did not lift yet.
func (session *TouchSession[V]) Holds(v V) bool {
	return session != nil && !session.ended && (session.Taken == v || slices.Contains(session.braked, v))
}

// Shift carries the finger's drag of v by, as an
// ItemScrollBy moves v's content under the finger.
func (session *TouchSession[V]) Shift(v V, by driver.Point) {
	if session == nil {
		return
	}
	for i, u := range session.views {
		if u == v {
			session.drags[i].Shift(by)
		}
	}
}

// Move returns whether the finger was handled and whether to keep its session.
// Braking makes the finger the scroll view's immediately; otherwise a pan
// may win before the drag crosses its slop.
func (session *TouchSession[V]) Move(at driver.Point, now time.Time, host TouchHost[V]) (handled, keep bool) {
	if session == nil {
		return false, false
	}
	if session.ended {
		return true, true
	}
	var zero V
	if session.Taken == zero {
		if !session.Braked && host.Blocked {
			return false, false
		}
		for i, v := range session.views {
			state := host.State(v)
			if !state.Deleted && !Unlaid(state.Frame) && !state.Config.Behavior.NoScroll && session.drags[i].Claims(&state, at) {
				session.Taken, session.Drag = v, session.drags[i]
				break
			}
		}
		if session.Taken == zero {
			return session.Braked, true
		}
		host.Begin(session.Taken, session.Braked)
	}
	v := session.Taken
	state := host.State(v)
	if state.Deleted {
		return true, false
	}
	if state.Config.Behavior.NoScroll {
		// The app stopped the view from scrolling: the finger lets it go but presses nothing.
		session.end(driver.Point{}, false, now, host)
		return true, true
	}
	if Unlaid(state.Frame) {
		return true, true // hidden under the finger, it keeps its offset
	}
	if host.Show != nil {
		host.Show(v)
	}
	host.Move(v, session.Drag.Move(&state, at, now))
	return true, true
}

// Release lets the finger go: the view it dragged glides, snaps or springs
// back, refreshing when pulled far enough, and the views it only stopped
// settle where they are, at an edge or a snap point. It reports whether a
// scroll view had the finger.
func (session *TouchSession[V]) Release(now time.Time, host TouchHost[V]) bool {
	if session == nil {
		return false
	}
	var velocity driver.Point
	if session.Drag != nil && !host.Still {
		velocity = session.Drag.Velocity(now)
	}
	return session.end(velocity, true, now, host)
}

// Cancel ends a finger the system took away: what it held settles, and nothing glides or refreshes.
func (session *TouchSession[V]) Cancel(now time.Time, host TouchHost[V]) {
	if session != nil {
		session.end(driver.Point{}, false, now, host)
	}
}

func (session *TouchSession[V]) end(velocity driver.Point, refresh bool, now time.Time, host TouchHost[V]) bool {
	var zero V
	v := session.Taken
	if session.ended {
		return true
	}
	session.ended = true
	if v != zero {
		if state := host.State(v); !state.Deleted {
			host.End(v, refresh && session.Drag.Refreshes(state.Config, state.Refreshing))
			if m := host.State(v).Release(velocity, now); m.Moves() {
				host.Glide(v, m)
			} else {
				host.Rest(v)
			}
		}
	}
	for _, u := range session.braked {
		state := host.State(u)
		if u == v || state.Deleted {
			continue
		}
		if m := state.Release(driver.Point{}, now); m.Moves() {
			host.Glide(u, m)
		}
	}
	return v != zero || session.Braked
}
