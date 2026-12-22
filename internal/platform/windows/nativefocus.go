//go:build windows

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// Keyboard focus for native components (driver.NativeFocuser), as NSH's
// Windows backend gives it. A Focusable component's view is a stop of the
// backend's own Tab, like any focusable view; when the focus lands on it,
// its component may give a control in its window the native focus, as
// WinUI's NavigateFocus does for an island. Keys then go to that window,
// which the window's message loop never sees, so the component moves on
// with NativeContext.FocusNext when Tab leaves its last control. The view
// keeps the backend's focus until another view takes it; its component
// then hears Blur, and the window takes the native focus back.

// focusComponent asks the component of v, a native view that just took
// the focus, to give a control of its own the native focus.
func (w *window) focusComponent(v *view, dir driver.NativeFocusDirection) {
	f := v.nativeFocuser()
	if f == nil {
		return
	}
	w.nativeFocus = v
	if !w.adoptingFocus {
		f.Focus(dir)
	}
}

// blurComponent tells the component of v, a native view that lost the
// focus, and takes the native focus back from its window.
func (w *window) blurComponent(v *view) {
	if w.nativeFocus != v {
		return
	}
	w.nativeFocus = nil
	if f := v.nativeFocuser(); f != nil {
		f.Blur()
	}
	if v.component != nil && w.componentHolds(v.component.hwnd, focusedWindow()) {
		ffi.SetFocus(w.hwnd)
	}
}

// nativeFocuser returns the component of v when it takes the keyboard
// focus.
func (v *view) nativeFocuser() driver.NativeFocuser {
	if v == nil || v.kind != driver.KindNative || v.component == nil || v.component.c == nil {
		return nil
	}
	f, _ := v.component.c.(driver.NativeFocuser)
	return f
}

// focusedWindow returns the window with the native focus on this thread.
func focusedWindow() uintptr {
	return ffi.GetFocus()
}

// componentHolds reports whether hwnd, a component's window, or one in it
// is focus.
func (w *window) componentHolds(hwnd, focus uintptr) bool {
	if hwnd == 0 || focus == 0 {
		return false
	}
	if focus == hwnd {
		return true
	}
	child := ffi.IsChild(hwnd, focus)
	return child != 0
}

// componentTookFocus follows the native focus going to window to, from a
// click in a component's window or its own code: the component's view
// takes the backend's focus without its component being asked.
func (w *window) componentTookFocus(to uintptr) {
	for c := range w.hosts {
		if !w.componentHolds(c.hwnd, to) {
			continue
		}
		for _, v := range w.views {
			if v != nil && v.component == c {
				if w.focusedView() != v && w.focusableView(v) && v.nativeFocuser() != nil {
					w.adoptingFocus = true
					w.focusView(v)
					w.adoptingFocus = false
				}
				return
			}
		}
		return
	}
}

// focusBeside moves the focus to the stop after v, or with back before
// it, as Tab from it does (NativeContext.FocusNext and FocusPrevious).
func (w *window) focusBeside(v *view, back bool) {
	if v.deleted {
		return
	}
	w.tabFrom(v, back, driver.NativeFocusProgrammatic)
}
