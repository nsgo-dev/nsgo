//go:build linux && !android

package linux

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// Keyboard focus for native components (driver.NativeFocuser), as NSH's
// Linux backend gives it. A Focusable component's view is a stop of the
// backend's own Tab, like any focusable view; when the focus lands on it,
// its component may grab the focus for a widget of its own, and the view
// keeps the backend's focus while the focus stays in the component's
// widget. A click in that widget gives the view the focus without asking
// the component; the focus leaving it blurs the view, and the component
// hears Blur.

// nativeFocuser returns the component of v when it takes the keyboard
// focus.
func (v *view) nativeFocuser() driver.NativeFocuser {
	if v == nil || v.native == nil || v.native.comp == nil {
		return nil
	}
	f, _ := v.native.comp.(driver.NativeFocuser)
	return f
}

// componentHolds reports whether the window's focus widget is in v's
// component's widget.
func (w *window) componentHolds(v *view) bool {
	if v.native == nil || v.native.child == 0 {
		return false
	}
	top := w.toplevel()
	if top == 0 {
		return false
	}
	return w.controlAt(gtkWindowGetFocus(top)) == v
}

// nativeFocusChanged follows the backend's focus going from old to v: the
// component that had it hears Blur, and one that took it is asked to
// grab the focus for a widget of its own, after the focus change that
// GTK is still making.
func (w *window) nativeFocusChanged(old, v *view) {
	if old != nil && w.nativeFocus == old {
		w.nativeFocus = nil
		if f := old.nativeFocuser(); f != nil {
			f.Blur()
		}
	}
	if v == nil || v.nativeFocuser() == nil {
		return
	}
	w.nativeFocus = v
	if w.adoptingFocus {
		return
	}
	dir := w.focusDir
	w.post(func() {
		if f := v.nativeFocuser(); f != nil && w.controlFocus == v && !v.deleted && !w.componentHolds(v) {
			f.Focus(dir)
		}
	})
}

// componentFocusInCallback follows the focus entering a component's
// widget, which a click or the component's own code gave it: its view
// takes the backend's focus.
func componentFocusInCallback(controller, data uintptr) {
	w, v := nativeOf(data, controller)
	if v == nil || v.native == nil || w.controlFocus == v || v.nativeFocuser() == nil || !w.focusableView(v) {
		return
	}
	w.adoptingFocus = true
	w.setControlFocus(v)
	w.adoptingFocus = false
}

// componentFocusOutCallback follows the focus leaving a component's
// widget for one that takes no focus of the backend's: its view blurs.
func componentFocusOutCallback(controller, data uintptr) {
	w, v := nativeOf(data, controller)
	if v == nil || w.controlFocus != v || w.componentHolds(v) {
		return
	}
	if top := w.toplevel(); top != 0 && gtkWindowGetFocus(top) == v.widget {
		return
	}
	w.setControlFocus(nil)
}

// watchComponentFocus follows the focus in v's component's widget.
func (w *window) watchComponentFocus(v *view, child uintptr) {
	focus := ffi.GtkEventControllerFocusNew()
	w.connect(v, focus, "enter", cbComponentFocusIn)
	w.connect(v, focus, "leave", cbComponentFocusOut)
	ffi.GtkWidgetAddController(child, focus)
}

// focusBeside moves the focus to the stop after v, or with back before
// it, as Tab from it does (NativeContext.FocusNext and FocusPrevious).
func (w *window) focusBeside(v *view, back bool) {
	if !v.deleted {
		w.tabFrom(v, back, driver.NativeFocusProgrammatic)
	}
}
