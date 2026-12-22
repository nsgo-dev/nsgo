//go:build darwin && !ios

package macos

import (
	"sync/atomic"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Keyboard focus for native components (driver.NativeFocuser), as NSH's
// macOS backend gives it. A Focusable component's view is a stop of
// AppKit's key view loop like any focusable view; when the first
// responder lands on it, its component may move the focus into a view of
// its own, and the element keeps the engine's focus until the first
// responder leaves the component's view and the views in it. The window's
// firstResponder, which the surface follows through key-value observing,
// tells where the focus went, however it moved: Tab in AppKit's loop, a
// click, the component's own code.

// nativeFocusers is set once a surface has a component that takes the
// keyboard focus: every surface then follows its first responder.
var nativeFocusers atomic.Bool

// followsResponder reports whether the surface watches its window's first
// responder: for its web views or its native components.
func (s *surface) followsResponder() bool {
	return webViews.Load() != nil || nativeFocusers.Load()
}

// tabDirection is the direction of the Tab being handled now, from the
// surface's key filter, or a programmatic move otherwise.
func (s *surface) tabDirection() driver.NativeFocusDirection {
	switch s.tabbing {
	case 1:
		return driver.NativeFocusForward
	case 2:
		return driver.NativeFocusBackward
	}
	return driver.NativeFocusProgrammatic
}

// noteTab marks a Tab key going down, backward for Shift+Tab, until the
// main queue's next turn, as the moves of the focus it makes happen while
// it is handled.
func (s *surface) noteTab(event objc.ID) {
	const tab, shift = 48, 1 << 17
	if uint16(ffi.GetUint(event, sel("keyCode"))) != tab {
		return
	}
	s.tabbing = 1
	if ffi.GetUint(event, sel("modifierFlags"))&shift != 0 {
		s.tabbing = 2
	}
	apple.OnMain(func() { s.tabbing = 0 })
}

// nativeFocuser returns the component of v, a native view, when it takes
// the keyboard focus.
func (v *view) nativeFocuser() driver.NativeFocuser {
	if v == nil || v.kind != driver.KindNative || v.component == nil {
		return nil
	}
	f, _ := v.component.(driver.NativeFocuser)
	return f
}

// nativeHost returns the Focusable native view whose component holds
// responder n in a view of its own, or nil.
func (s *surface) nativeHost(n objc.ID) *view {
	for p := n; p != 0 && ffi.GetBoolOfClass(p, sel("isKindOfClass:"), apple.Class("NSView")); p = ffi.GetID(p, selSuperview) {
		if v := views[p]; v != nil && v.native == p && v.surface == s {
			if p == n || v.nativeFocuser() == nil || !v.focusable() {
				return nil
			}
			return v
		}
	}
	return nil
}

// responderChanged follows a change of the window's first responder: the
// page holding it, and the native component it reached or left.
func (s *surface) responderChanged() {
	if wh := webViews.Load(); wh != nil {
		wh.reportFocus(s)
	}
	if !nativeFocusers.Load() {
		return
	}
	to := s.responderView()
	if to == 0 && s.nativeFocus != nil {
		// AppKit passes the first responder through the window as a field
		// takes it again: whether it left shows on the next turn.
		apple.OnMain(func() {
			if !s.closed {
				s.nativeFocusMoved(s.responderView())
			}
		})
	} else {
		s.nativeFocusMoved(to)
	}
	dir := s.tabDirection()
	if v := views[to]; v != nil && v.native == to && v.surface == s && v.nativeFocuser() != nil {
		if s.nativeFocus == v && s.nativeHanded && dir != driver.NativeFocusProgrammatic {
			// Tab came back from the component's own views to its view, as
			// AppKit's loop may order them: on past it.
			s.focusBeside(v, dir == driver.NativeFocusBackward)
			return
		}
		if s.nativeHanding != v {
			s.nativeFocus, s.nativeHanded = v, false
			s.handNativeFocus(v, dir)
		}
		return
	}
	if v := s.nativeHost(to); v != nil && s.nativeFocus != v {
		// Tab, a click or the component's own code reached a view of the
		// component, passing its view by: the element takes the focus.
		s.nativeFocus, s.nativeHanded = v, true
		v.dispatch(driver.EventFocus)
		if dir != driver.NativeFocusProgrammatic {
			s.handNativeFocus(v, dir)
		}
	}
}

// responderView returns the first responder when it is a view, or 0.
func (s *surface) responderView() objc.ID {
	to := s.firstResponder()
	if to != 0 && !ffi.GetBoolOfClass(to, sel("isKindOfClass:"), apple.Class("NSView")) {
		return 0
	}
	return to
}

// handNativeFocus asks v's component, on the main queue's next turn, to
// move the focus into a view of its own, if the focus is still v's then.
// KVO reports the first responder while AppKit is still moving it.
func (s *surface) handNativeFocus(v *view, dir driver.NativeFocusDirection) {
	apple.OnMain(func() {
		f := v.nativeFocuser()
		if s.closed || s.nativeFocus != v || f == nil {
			return
		}
		first := s.firstResponder()
		if first != v.native && s.nativeHost(first) != v {
			return
		}
		was := s.nativeHanding
		s.nativeHanding = v
		f.Focus(dir)
		s.nativeHanding = was
		// What the first responder is now decides, whatever Focus returned.
		if s.nativeFocus == v {
			s.nativeHanded = s.nativeHost(s.firstResponder()) == v
		}
	})
}

// nativeFocusMoved blurs the component holding the focus when the first
// responder, now to, is neither its view nor in it. Its view, which kept
// the engine's focus while the component's own views had it, reports the
// blur then.
func (s *surface) nativeFocusMoved(to objc.ID) {
	v := s.nativeFocus
	if v == nil || to != 0 && (to == v.native || ffi.GetBoolOfID(to, sel("isDescendantOf:"), v.native)) {
		return
	}
	handed := s.nativeHanded
	s.nativeFocus, s.nativeHanded = nil, false
	if f := v.nativeFocuser(); f != nil {
		f.Blur()
	}
	if handed {
		v.dispatch(driver.EventBlur)
	}
}

// nativeGone blurs v's component, which goes, if it holds the focus.
func (s *surface) nativeGone(v *view) {
	if s.nativeFocus != v {
		return
	}
	s.nativeFocus, s.nativeHanded = nil, false
	if f := v.nativeFocuser(); f != nil {
		f.Blur()
	}
}

// focusBeside moves the focus to the key view after v's, or with backward
// before it, past the views in it (NativeContext.FocusNext and
// FocusPrevious).
func (s *surface) focusBeside(v *view, backward bool) {
	w := ffi.GetID(v.native, selWindow)
	if s.closed || w == 0 {
		return
	}
	step := sel("nextValidKeyView")
	if backward {
		step = sel("previousValidKeyView")
	}
	if ffi.GetBool(w, sel("autorecalculatesKeyViewLoop")) {
		ffi.Send(w, sel("recalculateKeyViewLoop"))
	}
	to := objc.ID(0)
	for n, i := ffi.GetID(v.native, step), 0; n != 0 && n != v.native && i < 4096; n, i = ffi.GetID(n, step), i+1 {
		if !ffi.GetBoolOfID(n, sel("isDescendantOf:"), v.native) {
			to = n
			break
		}
	}
	s.makeFirstResponder(to)
}

// setNativeFocusBeside gives a component's context its FocusNext and
// FocusPrevious, on the main queue's next turn: a component may call them
// from any thread, and from its own callbacks.
func (s *surface) setNativeFocusBeside(c *driver.NativeContext, id driver.NodeID) {
	driver.SetNativeFocusBeside(c, func(backward bool) {
		apple.OnMain(func() {
			if v := s.views[id]; v != nil && !s.closed && v.native != 0 {
				s.focusBeside(v, backward)
			}
		})
	})
}
