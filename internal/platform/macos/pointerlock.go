//go:build darwin && !ios

package macos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Quartz's cursor association is process-wide. AppKit's main thread
// owns the one lock, shared by the app's own and embedded windows.
var lockedPointer struct {
	owner   *surface
	token   driver.PointerLock
	start   apple.CGPoint
	display uint32
}

func (s *surface) pointerLock(it *driver.MountItem) {
	token := driver.PointerLock{ID: it.ID, Count: it.Count}
	if !it.On {
		if lockedPointer.owner == s && lockedPointer.token == token {
			s.releasePointer(false)
		}
		return
	}
	if s.closed || token.ID == 0 || s.window == 0 || !s.canHoldPointer() {
		s.engine.Dispatch(token.Unlocked())
		return
	}
	if owner := lockedPointer.owner; owner != nil {
		if owner == s {
			lockedPointer.token = token
			return
		}
		owner.releasePointer(true)
	}
	ffi.LoadCoreGraphics()
	if !ffi.HasCGAssociateMouseAndMouseCursorPosition() {
		s.engine.Dispatch(token.Unlocked())
		return
	}
	event := ffi.CGEventCreate(0)
	if event == 0 {
		s.engine.Dispatch(token.Unlocked())
		return
	}
	start := ffi.CGEventGetLocation(event)
	apple.Release(event)
	if ffi.CGAssociateMouseAndMouseCursorPosition(0) != 0 {
		s.engine.Dispatch(token.Unlocked())
		return
	}
	display := ffi.CGMainDisplayID()
	if ffi.CGDisplayHideCursor(display) != 0 {
		ffi.CGAssociateMouseAndMouseCursorPosition(1)
		s.engine.Dispatch(token.Unlocked())
		return
	}
	lockedPointer.owner, lockedPointer.token, lockedPointer.start, lockedPointer.display = s, token, start, display
}

func (s *surface) canHoldPointer() bool {
	return ffi.GetBool(s.window, sel("isKeyWindow")) &&
		ffi.GetBool(nsApp(), sel("isActive"))
}

func (s *surface) releasePointer(report bool) {
	if lockedPointer.owner != s {
		return
	}
	ffi.LoadCoreGraphics()
	lock := lockedPointer
	lockedPointer.owner = nil
	ffi.CGAssociateMouseAndMouseCursorPosition(1)
	ffi.CGWarpMouseCursorPosition(lock.start)
	ffi.CGDisplayShowCursor(lock.display)
	if report && s.engine != nil {
		s.engine.Dispatch(lock.token.Unlocked())
	}
}

func (s *surface) pointerMotion(dx, dy float64) {
	if lockedPointer.owner == s && (dx != 0 || dy != 0) {
		s.engine.Dispatch(lockedPointer.token.Motion(dx, dy))
	}
}
