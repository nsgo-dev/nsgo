package driver

import "math"

// PressSlop is how far a mouse button may move between going down and
// coming up and still click: a press that moves farther is a drag.
const PressSlop Points = 10

// AuxClicks follows the presses of mouse buttons other than the primary
// one toward EventAuxClick, each button on its own, so overlapping
// buttons never end each other's clicks. A backend records a press that
// no action of its own took and that a view around hears (Press), moves
// the pointer (Move), cancels what the platform ends (Cancel: a lost
// capture, the window deactivated, a menu opened) and completes the
// release (Release). Crossing PressSlop ends a press for good, so coming
// back near where it went down does not revive it. The zero value tracks
// nothing.
type AuxClicks struct {
	presses []auxPress
}

type auxPress struct {
	button MouseButton
	native uint32
	at     Point
	id     NodeID
}

// Active reports whether any press is followed, so a backend can skip the
// work of following moves while none is.
func (a *AuxClicks) Active() bool { return len(a.presses) > 0 }

// Press records button going down at at (in the surface's points), native
// the platform's number for a MouseButtonOther, on view id, the innermost
// view under the pointer, replacing a press of the same button still
// recorded. MouseButtonLeft and MouseButtonNone record nothing.
func (a *AuxClicks) Press(button MouseButton, native uint32, at Point, id NodeID) {
	a.CancelButton(button, native)
	if button == MouseButtonLeft || button == MouseButtonNone || id == 0 {
		return
	}
	a.presses = append(a.presses, auxPress{button: button, native: native, at: at, id: id})
}

// Move ends every press the pointer, now at at, has moved PressSlop away
// from.
func (a *AuxClicks) Move(at Point) {
	if len(a.presses) == 0 {
		return
	}
	kept := a.presses[:0]
	for _, p := range a.presses {
		if withinPressSlop(p.at, at) {
			kept = append(kept, p)
		}
	}
	clear(a.presses[len(kept):])
	a.presses = kept
}

// Cancel ends every press.
func (a *AuxClicks) Cancel() {
	clear(a.presses)
	a.presses = a.presses[:0]
}

// CancelButton ends the press of button (native for a MouseButtonOther), as
// when an action of the platform's takes its release: a context menu, a
// link's middle click or back navigation.
func (a *AuxClicks) CancelButton(button MouseButton, native uint32) {
	for i, p := range a.presses {
		if p.button == button && (button != MouseButtonOther || p.native == native) {
			a.presses = append(a.presses[:i], a.presses[i+1:]...)
			return
		}
	}
}

// Release ends the press of button, coming up at at over view id, the
// innermost view under the pointer, and returns the EventAuxClick the
// backend sends after the release's EventMouseUp, when the button was
// pressed, moved no farther than PressSlop and id is a view.
func (a *AuxClicks) Release(button MouseButton, native uint32, at Point, id NodeID, mods Modifiers) (Event, bool) {
	for i, p := range a.presses {
		if p.button != button || button == MouseButtonOther && p.native != native {
			continue
		}
		a.presses = append(a.presses[:i], a.presses[i+1:]...)
		if id == 0 || !withinPressSlop(p.at, at) {
			return Event{}, false
		}
		ev := Event{Kind: EventAuxClick, ID: id, Index: int(p.id), Page: at, Button: button, Modifiers: mods}
		if button == MouseButtonOther {
			ev.Count = native
		}
		return ev, true
	}
	return Event{}, false
}

// withinPressSlop reports whether at is no farther than PressSlop from
// start.
func withinPressSlop(start, at Point) bool {
	return math.Hypot(float64(at.X-start.X), float64(at.Y-start.Y)) <= float64(PressSlop)
}
