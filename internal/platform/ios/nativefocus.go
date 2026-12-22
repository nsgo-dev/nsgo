//go:build ios

package ios

import (
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Keyboard focus for native components (driver.NativeFocuser) on iPhone
// and iPad, as NSH's iOS backend gives it. A Focusable component's view
// takes the first responder like any focusable view; its component may
// then make a view of its own the first responder, and the element keeps
// the engine's focus until another of the surface's views or fields takes
// it, Ref.Blur blurs it, or the element goes. FocusNext and FocusPrevious
// move to the stops beside the component's view in the order the views
// are in.

// nativeFocuser returns the component of v when it takes the keyboard
// focus.
func (v *view) nativeFocuser() driver.NativeFocuser {
	if v == nil || v.kind != driver.KindNative || v.component == nil {
		return nil
	}
	f, _ := v.component.(driver.NativeFocuser)
	return f
}

// nativeFocusCame follows v, a view or a field, taking the keyboard focus:
// a component that held it in its own views blurs, and v's component is
// asked, on the main queue's next turn, to move the focus into a view of
// its own.
func (s *surface) nativeFocusCame(v *view) {
	if s.nativeFocus != nil && s.nativeFocus != v {
		s.nativeFocusLeft()
	}
	if v.nativeFocuser() == nil || s.nativeFocus == v {
		return
	}
	s.nativeFocus, s.nativeHanded = v, false
	apple.OnMain(func() {
		f := v.nativeFocuser()
		if f == nil || s.nativeFocus != v || s.views[v.id] != v || !ffi.GetBool(v.native, sel("isFirstResponder")) {
			return
		}
		was := s.nativeHanding
		s.nativeHanding = v
		moved := f.Focus(driver.NativeFocusProgrammatic)
		s.nativeHanding = was
		if s.nativeFocus == v {
			s.nativeHanded = moved && !ffi.GetBool(v.native, sel("isFirstResponder"))
		}
	})
}

// nativeFocusLeft blurs the component holding the focus. Its view, which
// kept the engine's focus while the component's own views had it, reports
// the blur then.
func (s *surface) nativeFocusLeft() {
	v := s.nativeFocus
	if v == nil {
		return
	}
	handed := s.nativeHanded
	s.nativeFocus, s.nativeHanded = nil, false
	if f := v.nativeFocuser(); f != nil {
		f.Blur()
	}
	if handed {
		if s.focused == v {
			s.focused = nil
		}
		v.dispatch(driver.EventBlur)
	}
}

// blurNative takes the focus from v's component's own views (Ref.Blur),
// reporting whether they had it.
func (s *surface) blurNative(v *view) bool {
	if s.nativeFocus != v || !s.nativeHanded {
		return false
	}
	s.nativeFocusLeft()
	if v.componentView != 0 {
		ffi.SendBool(v.componentView, sel("endEditing:"), true)
	}
	ffi.Send(s.viewController(), selBecomeFirst)
	return true
}

// nativeGone blurs v's component, which goes, if it holds the focus.
func (s *surface) nativeGone(v *view) {
	if s.nativeFocus == v {
		s.nativeFocus, s.nativeHanded = nil, false
		if f := v.nativeFocuser(); f != nil {
			f.Blur()
		}
	}
}

// focusBeside moves the focus to the stop after v, or with back before
// it, in the order the views are in (NativeContext.FocusNext and
// FocusPrevious); with no other stop, the component's views give it up.
func (s *surface) focusBeside(v *view, back bool) {
	scope := s.topFocusScope()
	root := s.native
	if scope != nil {
		root = scope.native
	}
	var stops []*view
	var collect func(n objc.ID)
	collect = func(n objc.ID) {
		if n == 0 || ffi.GetBool(n, sel("isHidden")) {
			return
		}
		if o := views[n]; o != nil && o.native == n && o.surface == s {
			if o == v || o.focusable() || o.input != nil && !o.input.fs.Config.Disabled && !o.input.fs.Config.Readonly && !o.viewProps().Disabled {
				stops = append(stops, o)
			}
			if o == v {
				return
			}
		}
		subs := ffi.GetID(n, sel("subviews"))
		for i := range ffi.GetUint(subs, sel("count")) {
			collect(ffi.GetIDOfUint(subs, sel("objectAtIndex:"), i))
		}
	}
	collect(root)
	i := slices.Index(stops, v)
	if i < 0 || len(stops) < 2 {
		if !s.blurNative(v) && s.focused == v {
			ffi.Send(v.native, selResign)
			ffi.Send(s.viewController(), selBecomeFirst)
		}
		return
	}
	next := (i + 1) % len(stops)
	if back {
		next = (i + len(stops) - 1) % len(stops)
	}
	to := stops[next]
	if to.input != nil {
		s.clearSelection()
		ffi.Send(to.input.field, selBecomeFirst)
	} else {
		s.focusView(to)
	}
}
