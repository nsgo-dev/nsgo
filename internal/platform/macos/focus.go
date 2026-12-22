//go:build darwin && !ios

package macos

import (
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Keyboard focus for pressable views, as NSH's macOS backend gives it: a
// view that takes presses or is Focusable is in AppKit's key view loop
// with the text fields, unless it is disabled, hidden, NoFocus or under a
// newer modal;
// a click presses it without focusing it, and Return or Space press it
// once while it has the focus. A modal remembers what had the focus as it
// came and gives it back when it goes, if the focus fell to the window.

// focusMethods are the views' first responder methods.
func focusMethods() []objc.MethodDef {
	return []objc.MethodDef{
		// Only the view itself takes the focus: the holder of its children (an effect's or a clip's container) is no second Tab stop.
		{Cmd: sel("acceptsFirstResponder"), Fn: func(self objc.ID, _ objc.SEL) bool {
			v := views[self]
			return v != nil && v.native == self && v.focusable() && (v.surface.focusRequest || !v.surface.clicking())
		}},
		{Cmd: sel("canBecomeKeyView"), Fn: func(self objc.ID, _ objc.SEL) bool {
			v := views[self]
			return v != nil && v.native == self && v.focusable()
		}},
		{Cmd: sel("becomeFirstResponder"), Fn: func(self objc.ID, cmd objc.SEL) bool {
			if v := views[self]; v != nil {
				v.dispatch(driver.EventFocus)
			}
			return true
		}},
		{Cmd: sel("resignFirstResponder"), Fn: func(self objc.ID, cmd objc.SEL) bool {
			// A component moving the focus into its own views keeps the element's (nativefocus.go).
			if v := views[self]; v != nil && v.surface.nativeHanding != v {
				v.dispatch(driver.EventBlur)
			}
			return true
		}},
		{Cmd: sel("keyDown:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) {
			v := views[self]
			const tab, shift = 48, 1 << 17
			if v != nil && uint16(ffi.GetUint(event, sel("keyCode"))) == tab {
				// The surface around takes the keys that reach it; Tab moves
				// the focus here.
				back := ffi.GetUint(event, sel("modifierFlags"))&shift != 0
				if v.surface.tabInFocusScope(v, back) {
					return
				}
				if back {
					ffi.SendID(v.surface.window, sel("selectPreviousKeyView:"), self)
				} else {
					ffi.SendID(v.surface.window, sel("selectNextKeyView:"), self)
				}
				return
			}
			if v == nil || !v.pressable() || !activates(event) {
				apple.SuperID(self, cmd, event)
				return
			}
			if !ffi.GetBool(event, sel("isARepeat")) {
				mods := apple.Modifiers(ffi.GetUint(event, sel("modifierFlags")))
				for _, k := range []driver.EventKind{driver.EventPressDown, driver.EventPressUp, driver.EventPress} {
					v.report(driver.Event{Kind: k, Index: -1, Count: 1, Modifiers: mods})
				}
			}
		}},
		{Cmd: sel("keyUp:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) {
			if v := views[self]; v == nil || !v.pressable() || !activates(event) {
				apple.SuperID(self, cmd, event)
			}
		}},
	}
}

// activates reports whether a key event is Return, the keypad's Enter or Space, with any modifiers: the keymap has already had the key.
func activates(event objc.ID) bool {
	code := uint16(ffi.GetUint(event, sel("keyCode")))
	return code == 36 || code == 76 || code == 49
}

// focusable reports whether v may take the keyboard focus.
func (v *view) focusable() bool {
	return v.kind != driver.KindInput && v.viewProps().FocusStop(v.events) && v.inFocusScope()
}

func (v *view) inFocusScope() bool {
	if v.native == 0 || ffi.GetBool(v.native, sel("isHiddenOrHasHiddenAncestor")) || ffi.GetID(v.native, selWindow) == 0 {
		return false
	}
	if n := len(v.surface.modals); n > 0 {
		top := v.surface.modals[n-1]
		return ffi.GetBoolOfID(v.native, sel("isDescendantOf:"), top.native)
	}
	return true
}

func (v *view) isTabStop() bool {
	if v.input != nil {
		return !v.viewProps().Disabled && !v.input.fs.Config.Disabled && !v.input.fs.Config.Readonly && v.inFocusScope()
	}
	return v.focusable()
}

// focusScopeOf returns the innermost visible FocusScope ancestor of v within the topmost modal (or surface root), along with whether any ancestor above that scope is disabled, or nil when v is not inside one or is outside the topmost modal.
func (s *surface) focusScopeOf(v *view) (*view, bool) {
	if v == nil || v.native == 0 {
		return nil, false
	}
	var modal *view
	if n := len(s.modals); n > 0 {
		modal = s.modals[n-1]
	}
	var scope *view
	ancestorDisabled := false
	for p := v; p != nil; p = p.up {
		if p.native == 0 || ffi.GetBool(p.native, sel("isHidden")) {
			return nil, false
		}
		if scope != nil && p.viewProps().Disabled {
			ancestorDisabled = true
		}
		if scope == nil && p.viewProps().FocusScope {
			scope = p
		}
		if modal != nil && p == modal {
			return scope, ancestorDisabled
		}
	}
	if modal != nil {
		return nil, false
	}
	return scope, ancestorDisabled
}

// tabInFocusScope confines Tab and Shift+Tab to the innermost enclosing FocusScope around current when one exists, returning false to leave Tab to AppKit's normal key view loop otherwise.
func (s *surface) tabInFocusScope(current *view, backward bool) bool {
	scope, ancestorDisabled := s.focusScopeOf(current)
	if scope == nil {
		return false
	}
	var stops []*view
	var collect func(nsView objc.ID, disabled bool)
	collect = func(nsView objc.ID, disabled bool) {
		if nsView == 0 || ffi.GetBool(nsView, sel("isHidden")) {
			return
		}
		dis := disabled
		if v := views[nsView]; v != nil && v.native == nsView {
			if v != scope && v.kind == driver.KindModal {
				return
			}
			dis = dis || v.viewProps().Disabled
			if !dis && v.isTabStop() {
				stops = append(stops, v)
			}
		}
		subs := ffi.GetID(nsView, selSubviews)
		n := ffi.GetUint(subs, sel("count"))
		for i := range n {
			collect(ffi.GetIDOfUint(subs, sel("objectAtIndex:"), i), dis)
		}
	}
	collect(scope.native, ancestorDisabled)
	if len(stops) == 0 {
		return true
	}
	next := 0
	if backward {
		next = len(stops) - 1
	}
	if i := slices.Index(stops, current); i >= 0 {
		if backward {
			next = (i + len(stops) - 1) % len(stops)
		} else {
			next = (i + 1) % len(stops)
		}
	}
	stops[next].focus()
	return true
}

// tabFromSurface enters AppKit's key view loop from the app's root. The content view can hold a text selection but is no Tab stop; clearing it to the window and selecting next would select that content view again.
func (s *surface) tabFromSurface(backward bool) {
	root := s.views[s.root]
	if root == nil {
		return
	}
	// AppKit may not yet have recalculated a background window's loop.
	ffi.Send(s.window, sel("recalculateKeyViewLoop"))
	if !backward && root.focusable() {
		ffi.SendID(s.window, sel("makeFirstResponder:"), root.native)
		return
	}
	action := "selectKeyViewFollowingView:"
	if backward {
		action = "selectKeyViewPrecedingView:"
	}
	ffi.SendID(s.window, sel(action), root.native)
}

// focus moves the first responder to a field or a keyboard stop. Clearing the field editor first also lets a command issued by a mouse press move focus: acceptsFirstResponder otherwise keeps that click in the editor.
func (v *view) focus() {
	if !v.inFocusScope() {
		return
	}
	if v.input != nil {
		if !v.viewProps().Disabled && !v.input.fs.Config.Disabled {
			v.input.focus()
		}
		return
	}
	if !v.focusable() {
		return
	}
	w := ffi.GetID(v.native, selWindow)
	s := v.surface
	if ffi.GetID(w, sel("firstResponder")) == v.native && w == s.focusWindow() {
		return
	}
	if len(overlayPanels) != 0 && s.owns(w) {
		// In an overlay's panel or back from one.
		s.focusRequest = true
		defer func() { s.focusRequest = false }()
		s.makeFirstResponder(v.native)
		return
	}
	ffi.SendID(w, selMakeFirstResponer, objc.ID(0))
	s.focusRequest = true
	defer func() { s.focusRequest = false }()
	ffi.SendID(w, selMakeFirstResponer, v.native)
}

// blur takes focus only from this view, leaving another responder alone.
func (v *view) blur() {
	if v.input != nil {
		v.input.unfocus()
	} else if w := ffi.GetID(v.native, selWindow); w != 0 && ffi.GetID(w, sel("firstResponder")) == v.native {
		ffi.SendID(w, selMakeFirstResponer, objc.ID(0))
		if p := overlayPanelOfWindow(w); p != nil && p.focused {
			// The keyboard focus goes back to the window.
			p.focused = false
		}
	}
}

// clicking reports whether the window is handling a mouse press, which
// presses a view without focusing it.
func (s *surface) clicking() bool {
	const leftDown, rightDown, otherDown = 1, 3, 25
	e := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication")), sel("currentEvent"))
	if e == 0 {
		return false
	}
	t := ffi.GetUint(e, sel("type"))
	return t == leftDown || t == rightDown || t == otherDown
}

// focusKeyUse returns the keys the view with the keyboard focus uses itself, which the keymap's bindings that yield them leave it (driver.FindKey): a field's or a page's editing keys, a pressable view's Return and Space, a slider's or a tab bar's arrows.
func (s *surface) focusKeyUse() driver.KeyUse {
	if s.editing() {
		return driver.KeyUseText
	}
	v := views[s.firstResponder()]
	if v == nil || v.surface != s {
		return 0
	}
	return driver.FocusKeyUse(v.kind, v.viewProps().Role, v.pressable())
}

// observeResponder follows NSWindow's KVO-compliant firstResponder, including WebKit's descendants, native components' own views and windows belonging to an embedding host.
func (s *surface) observeResponder() {
	if s.stopResponder != nil {
		s.stopResponder()
		s.stopResponder = nil
	}
	w := s.window
	if w == 0 {
		s.responderChanged()
		return
	}
	key := ffi.GetID(apple.NSString("firstResponder"), sel("retain"))
	context := uintptr(s.native)
	ffi.SendIDIDUintUintptr(w, sel("addObserver:forKeyPath:options:context:"), appObserver, key, uint(0), context)
	s.stopResponder = func() {
		ffi.SendIDIDUintptr(w, sel("removeObserver:forKeyPath:context:"), appObserver, key, context)
		ffi.Send(key, selRelease)
	}
	s.responderChanged()
}

func (s *surface) reportWebFocus() {
	var focused *view
	for n := s.firstResponder(); n != 0 && ffi.GetBoolOfClass(n, sel("isKindOfClass:"), apple.Class("NSView")); n = ffi.GetID(n, selSuperview) {
		if v := views[n]; v != nil && v.surface == s && v.kind == driver.KindWeb {
			focused = v
			break
		}
	}
	if focused == s.webFocus {
		return
	}
	old := s.webFocus
	s.webFocus = focused
	if old != nil {
		old.dispatch(driver.EventBlur)
	}
	if focused != nil {
		focused.dispatch(driver.EventFocus)
	}
}

// modalCame remembers what had the focus as modal v came: a field's
// NSTextField rather than the shared field editor it edits in.
func (s *surface) modalCame(v *view) {
	first := s.firstResponder()
	if ffi.GetBoolOfClass(first, sel("isKindOfClass:"), apple.Class("NSTextView")) &&
		ffi.GetBool(first, sel("isFieldEditor")) {
		first = ffi.GetID(first, sel("delegate"))
	}
	// A window, including an overlay's panel, can be its own first responder.
	if first != 0 && ffi.GetBoolOfClass(first, sel("isKindOfClass:"), apple.Class("NSView")) {
		v.focusBefore = ffi.GetID(first, sel("retain"))
	}
	s.modals = append(s.modals, v)
}

// modalGone gives the focus back to what had it as modal v came, if it
// fell to the window or the surface meanwhile and that can still take it.
func (s *surface) modalGone(v *view) {
	i := slices.Index(s.modals, v)
	if i < 0 {
		return
	}
	s.modals = slices.Delete(s.modals, i, i+1)
	back := v.focusBefore
	v.focusBefore = 0
	if back == 0 {
		return
	}
	defer ffi.Send(back, selRelease)
	// A newer modal that remembered a view of v remembers v's instead.
	for _, m := range s.modals[i:] {
		if m.focusBefore != 0 && ffi.GetBoolOfID(m.focusBefore, sel("isDescendantOf:"), v.native) {
			ffi.Send(m.focusBefore, selRelease)
			m.focusBefore = ffi.GetID(back, sel("retain"))
			return
		}
	}
	first := s.firstResponder()
	if first != 0 && first != s.window && first != s.native && first != s.focusWindow() {
		return
	}
	if ffi.GetID(back, selWindow) != s.window || !ffi.GetBool(back, sel("acceptsFirstResponder")) {
		return
	}
	s.makeFirstResponder(back)
	// A field comes back with the caret at the end, its text unselected.
	if !ffi.GetBoolOfSel(back, sel("respondsToSelector:"), sel("currentEditor")) {
		return
	}
	if editor := ffi.GetID(back, sel("currentEditor")); editor != 0 {
		n := ffi.GetUint(ffi.GetID(editor, sel("string")), sel("length"))
		ffi.SendRange(editor, sel("setSelectedRange:"), apple.NSRange{Location: n})
	}
}
