//go:build windows

package windows

import (
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A pen's state for the mouse messages Windows makes from it: WM_POINTER
// messages carry a pen's pressure, tilt and buttons (POINTER_PEN_INFO) and
// the samples merged into a move (its history), and the mouse messages
// that follow, which carry the pen's signature, take them, as the views
// hear a pen as the mouse.

var getPointerPenInfoHistory = user32.NewProc("GetPointerPenInfoHistory")

// POINTER_PEN_INFO's flags and mask.
const (
	penFlagBarrel   = 0x1
	penFlagInverted = 0x2
	penFlagEraser   = 0x4
	penMaskPressure = 0x1
	penMaskTiltX    = 0x4
	penMaskTiltY    = 0x8
)

// penState follows the pen the last WM_POINTER messages were about.
type penState struct {
	state   driver.PointerState
	samples []driver.PointerSample
}

// penPointer reads the pen pointer message is about, if it is one, for
// the mouse messages Windows makes from it.
func (w *window) penPointer(message uint32, wParam uintptr) {
	id := uint32(wParam & 0xffff)
	var kind uint32
	if r, _, _ := getPointerType.Call(uintptr(id), uintptr(unsafe.Pointer(&kind))); r == 0 || kind != ptPen {
		return
	}
	var latest pointerPenInfo
	count := uint32(1)
	if r, _, _ := getPointerPenInfoHistory.Call(uintptr(id), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&latest))); r == 0 {
		return
	}
	history := []pointerPenInfo{latest}
	if n := latest.historyCount; n > 1 && message == wmPointerUpdate {
		history = make([]pointerPenInfo, n)
		count = n
		if r, _, _ := getPointerPenInfoHistory.Call(uintptr(id), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&history[0]))); r == 0 {
			history = history[:1]
			history[0] = latest
		} else {
			history = history[:count]
		}
	}
	// The history is newest first; the newest is the message's own.
	w.pen.state = penStateOf(history[0])
	if message != wmPointerUpdate {
		w.pen.samples = nil
	}
	for i := len(history) - 1; i >= 1; i-- {
		info := history[i]
		at := info.pixelLocation
		screenToClient.Call(w.hwnd, uintptr(unsafe.Pointer(&at)))
		w.pen.samples = append(w.pen.samples, penStateOf(info).Sample(w.point(at.X, at.Y), time.Duration(info.time)*time.Millisecond))
	}
	if len(w.pen.samples) > 256 {
		w.pen.samples = w.pen.samples[len(w.pen.samples)-256:]
	}
}

// penStateOf is a POINTER_PEN_INFO's device: pressure from 0 to 1024, tilt
// in degrees, and the eraser end (an inverted pen) and barrel button.
func penStateOf(info pointerPenInfo) driver.PointerState {
	st := driver.PointerState{Pointer: driver.PointerPen,
		Eraser: info.penFlags&(penFlagInverted|penFlagEraser) != 0,
		Barrel: info.penFlags&penFlagBarrel != 0}
	switch {
	case info.penMask&penMaskPressure != 0:
		st.Pressure = min(float32(info.pressure)/1024, 1)
	case info.pointerFlags&pointerFlagInContact != 0:
		st.Pressure = driver.DefaultPressure(true)
	}
	if info.penMask&penMaskTiltX != 0 {
		st.TiltX = float32(info.tiltX)
	}
	if info.penMask&penMaskTiltY != 0 {
		st.TiltY = float32(info.tiltY)
	}
	return st
}

// mouseDevice is the device behind the mouse message being handled: the
// pen the last pointer messages were about when it carries the pen's
// signature, a finger when a touch's, else the mouse. down says whether a
// button is held.
func (w *window) mouseDevice(down bool) driver.PointerState {
	switch mousePointerKind() {
	case driver.PointerPen:
		if w.pen.state.Pointer == driver.PointerPen {
			return w.pen.state
		}
		return driver.PointerState{Pointer: driver.PointerPen, Pressure: driver.DefaultPressure(down)}
	case driver.PointerTouch:
		return driver.PointerState{Pointer: driver.PointerTouch, Pressure: driver.DefaultPressure(down)}
	}
	return driver.PointerState{Pointer: driver.PointerMouse, Pressure: driver.DefaultPressure(down)}
}

// mouseMessage readies the mouse finger and the mouse events for the mouse
// message being handled with the device behind it, handing a pen's merged
// samples to the move.
func (w *window) mouseMessage(message uint32, wParam uintptr) {
	down := wParam&(mkLButton|mkRButton|mkMButton|mkXButton1|mkXButton2) != 0
	w.device = w.mouseDevice(down)
	w.fingers.Mouse = w.device
	w.fingers.Samples = nil
	w.deviceSamples = nil
	if message == wmMouseMove && w.device.Pointer == driver.PointerPen {
		w.fingers.Samples, w.deviceSamples = w.pen.samples, w.pen.samples
	}
	w.pen.samples = nil
}

// releasedDevice is the device behind a button coming up, pressing nothing.
func (w *window) releasedDevice() driver.PointerState {
	st := w.device
	if st.Pointer != driver.PointerUnknown {
		st.Pressure = 0
	}
	return st
}
