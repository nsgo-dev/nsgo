//go:build windows

package windows

import "unsafe"

// surfaceWindow finds an opened window in this app, never an embedding host
// or a window of another engine sharing the thread.
func (w *window) surfaceWindow(id uint32) *window {
	if id == 0 {
		return nil
	}
	for _, other := range windows {
		if other.surfaceID == id && other.appWindow() == w.appWindow() && !other.destroying {
			return other
		}
	}
	return nil
}

func (w *window) parentHandle() uintptr {
	if w.parentWindow != nil {
		return w.parentWindow.hwnd
	}
	return 0
}

// parentPlacementRect returns the parent window's outer rect in virtual-desktop
// physical pixels and its monitor when w is an owned child window whose parent
// has a top-level frame to center over.
func (w *window) parentPlacementRect() (rect, uintptr, bool) {
	p := w.parentWindow
	if p == nil || p.hwnd == 0 || p.destroying || !p.showsOwnWindow() {
		return rect{}, 0, false
	}
	if isIconicWindow(p.hwnd) {
		if f := p.env.WindowFrame; f.Move && f.Width > 0 && f.Height > 0 {
			if placement, ok := placementForFrame(f); ok {
				x, y := placement.pixel(f.X, f.Y)
				r := rect{Left: x, Top: y, Right: x + placement.px(f.Width), Bottom: y + placement.px(f.Height)}
				return r, placement.monitor, true
			}
		}
		return rect{}, 0, false
	}
	monitor, _, _ := monitorFromWindow.Call(p.hwnd, monitorDefaultNear)
	if p.maximizeFirst {
		var mi monitorInfo
		mi.Size = uint32(unsafe.Sizeof(mi))
		if r, _, _ := getMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&mi))); r != 0 {
			return mi.Work, monitor, true
		}
	}
	var r rect
	if ok, _, _ := getWindowRect.Call(p.hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 || r.Right <= r.Left || r.Bottom <= r.Top {
		return rect{}, 0, false
	}
	return r, monitor, true
}

// parentVisible also checks ancestors: an app may ask to show a child while
// its owner is hidden or minimized. Keep that intent until the owner returns.
func (w *window) parentVisible() bool {
	for parent := w.parentWindow; parent != nil; parent = parent.parentWindow {
		if parent.hwnd == 0 || parent.destroying || isIconicWindow(parent.hwnd) {
			return false
		}
		if shown, _, _ := isWindowVisible.Call(parent.hwnd); shown == 0 {
			return false
		}
	}
	return true
}

// syncOwnedVisibility supplements native ownership, which keeps stacking and
// follows minimization but does not hide owned windows when the owner hides.
// visible is the app's intent, so a child hidden by the app stays hidden.
func (w *window) syncOwnedVisibility() {
	for _, child := range windows {
		if child.parentWindow != w || child.hwnd == 0 || child.destroying {
			continue
		}
		show := child.visible && child.parentVisible()
		shown, _, _ := isWindowVisible.Call(child.hwnd)
		if show != (shown != 0) {
			mode := uintptr(swHide)
			if show {
				mode = child.firstShowCommand(swShowNA)
			}
			showWindow.Call(child.hwnd, mode)
		}
		child.syncOwnedVisibility()
	}
}
