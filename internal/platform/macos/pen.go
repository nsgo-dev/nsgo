//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A tablet's pen drives the pointer: AppKit sends its mouse events with the
// tablet-point subtype, carrying its pressure, tilt and side buttons, and
// says which end of the pen is near the tablet only in proximity events.

// NSEvent's types and subtypes, NSPointingDeviceType's eraser and the pen's
// side buttons in buttonMask.
const (
	nsLeftMouseDown       = 1
	nsLeftMouseUp         = 2
	nsRightMouseDown      = 3
	nsRightMouseUp        = 4
	nsMouseMoved          = 5
	nsLeftMouseDragged    = 6
	nsRightMouseDragged   = 7
	nsTabletPoint         = 23
	nsTabletProximity     = 24
	nsOtherMouseDown      = 25
	nsOtherMouseUp        = 26
	nsOtherMouseDragged   = 27
	nsSubtypeTabletPoint  = 1
	nsSubtypeProximity    = 2
	nsPointingEraser      = 3
	nsPenSideButtonsMask  = 2 | 4 // NSPenLowerSideMask | NSPenUpperSideMask
	nsMouseButtonsPressed = 1
)

// penEraser is whether the pen near the tablet is its eraser end, as the
// last proximity event said.
var penEraser bool

// mouseEventType reports whether an NSEvent type is a mouse event's, which
// has a subtype.
func mouseEventType(t int) bool {
	switch t {
	case nsLeftMouseDown, nsLeftMouseUp, nsRightMouseDown, nsRightMouseUp, nsMouseMoved, nsLeftMouseDragged,
		nsRightMouseDragged, nsOtherMouseDown, nsOtherMouseUp, nsOtherMouseDragged:
		return true
	}
	return false
}

// tabletProximity follows which end of the pen a proximity event, or a
// mouse event of that subtype, brought near the tablet.
func tabletProximity(event objc.ID) {
	penEraser = objc.Send[bool](event, sel("isEnteringProximity")) &&
		objc.Send[uint](event, sel("pointingDeviceType")) == nsPointingEraser
}

// eventDevice is the device behind mouse event: a pen with its pressure,
// tilt, eraser end and side buttons when a tablet sent it, else the mouse,
// pressing while a button is down.
func eventDevice(event objc.ID) driver.PointerState {
	if event == 0 {
		return driver.PointerState{}
	}
	t := objc.Send[int](event, sel("type"))
	if t == nsTabletProximity {
		tabletProximity(event)
		return driver.PointerState{}
	}
	if !mouseEventType(t) && t != nsTabletPoint {
		return driver.PointerState{}
	}
	if t != nsTabletPoint {
		switch objc.Send[int](event, sel("subtype")) {
		case nsSubtypeProximity:
			tabletProximity(event)
			return driver.PointerState{}
		case nsSubtypeTabletPoint:
		default:
			return driver.PointerState{}
		}
	}
	tilt := objc.Send[apple.CGPoint](event, sel("tilt"))
	return penState(objc.Send[float32](event, sel("pressure")), tilt.X, tilt.Y, penEraser,
		objc.Send[uint](event, sel("buttonMask")))
}

// penState is a pen's device from AppKit's pressure (0 to 1), tilt (-1 to 1,
// positive y toward the bottom), eraser end and button mask.
func penState(pressure float32, tiltX, tiltY float64, eraser bool, buttons uint) driver.PointerState {
	return driver.PointerState{Pointer: driver.PointerPen,
		Pressure: min(max(pressure, 0), 1),
		TiltX:    float32(min(max(tiltX, -1), 1) * 90),
		TiltY:    float32(min(max(tiltY, -1), 1) * 90),
		Eraser:   eraser,
		Barrel:   buttons&nsPenSideButtonsMask != 0}
}

// released is st coming up, pressing nothing.
func released(st driver.PointerState) driver.PointerState {
	st.Pressure = 0
	return st
}
