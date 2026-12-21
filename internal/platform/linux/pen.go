//go:build linux && !android

package linux

import (
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// A tablet's pen drives the pointer, and its button and motion events carry
// the tool and its axes: the views hear it as the mouse with the pen's
// pressure, tilt, eraser end and barrel buttons, and a move with the
// samples GDK merged into it (gdk_event_get_history).

var (
	gdkEventGetDeviceTool    func(uintptr) uintptr
	gdkDeviceToolGetToolType func(uintptr) int32
	gdkEventGetAxis          func(uintptr, int32, *float64) bool
)

func bindPen() {
	bindSym(&ffi.Sym.GdkEventGetDeviceTool, gtkLib, "gdk_event_get_device_tool")
	gdkEventGetDeviceTool = ffi.GdkEventGetDeviceTool
	bindSym(&ffi.Sym.GdkDeviceToolGetToolType, gtkLib, "gdk_device_tool_get_tool_type")
	gdkDeviceToolGetToolType = ffi.GdkDeviceToolGetToolType
	bindSym(&ffi.Sym.GdkEventGetAxis, gtkLib, "gdk_event_get_axis")
	gdkEventGetAxis = func(a0 uintptr, a1 int32, a2 *float64) bool { return ffi.GdkEventGetAxis(a0, a1, a2) != 0 }
	bindSym(&ffi.Sym.GdkEventGetHistory, gtkLib, "gdk_event_get_history")
}

// GdkDeviceToolType and GdkAxisUse values.
const (
	gdkToolPen    = 1
	gdkToolEraser = 2
	gdkToolBrush  = 3
	gdkToolPencil = 4

	gdkAxisX        = 1
	gdkAxisY        = 2
	gdkAxisPressure = 5
	gdkAxisXTilt    = 6
	gdkAxisYTilt    = 7
	gdkAxisLast     = 12
)

// gdkTimeCoord is GdkTimeCoord.
type gdkTimeCoord struct {
	time  uint32
	flags uint32
	axes  [gdkAxisLast]float64
}

// penTool reports whether a GDK tool type is a pen's end.
func penTool(kind int32) bool {
	return kind == gdkToolPen || kind == gdkToolEraser || kind == gdkToolBrush || kind == gdkToolPencil
}

// penState is a pen's device from its tool type, its axes as GDK gives
// them (pressure 0 to 1, tilt -1 to 1, hasPressure false for a pen
// without it) and the modifier state, whose second and third buttons are
// its barrel buttons.
func penState(tool int32, pressure float64, hasPressure bool, xtilt, ytilt float64, state uint32) driver.PointerState {
	st := driver.PointerState{Pointer: driver.PointerPen,
		Pressure: float32(min(max(pressure, 0), 1)),
		TiltX:    float32(min(max(xtilt, -1), 1) * 90),
		TiltY:    float32(min(max(ytilt, -1), 1) * 90),
		Eraser:   tool == gdkToolEraser,
		Barrel:   state&(gdkButton2|gdkButton3) != 0}
	if !hasPressure {
		st.Pressure = driver.DefaultPressure(state&gdkButtonsMask != 0)
	}
	return st
}

// noteDevice reads the device behind the GDK event the views are about to
// hear as the mouse, at surface point at: a pen's state, and for a motion
// the samples GDK merged into it. Any other device is the mouse.
func (w *window) noteDevice(event uintptr, at driver.Point) {
	w.device, w.deviceSamples = driver.PointerState{}, nil
	w.fingers.Mouse, w.fingers.Samples = driver.PointerState{}, nil
	// Only a tablet's events carry a tool: GTK 4 names a pen's device
	// GDK_SOURCE_PEN, whichever end touches.
	if event == 0 {
		return
	}
	if dev := gdkEventGetDevice(event); dev == 0 || gdkDeviceGetSource(dev) != gdkSourcePen {
		return
	}
	tool := gdkEventGetDeviceTool(event)
	if tool == 0 {
		return
	}
	kind := gdkDeviceToolGetToolType(tool)
	if !penTool(kind) {
		return
	}
	axis := func(a int32) (float64, bool) {
		var v float64
		ok := gdkEventGetAxis(event, a, &v)
		return v, ok
	}
	state := gdkEventGetModifierState(event)
	pressure, hasPressure := axis(gdkAxisPressure)
	xt, _ := axis(gdkAxisXTilt)
	yt, _ := axis(gdkAxisYTilt)
	w.device = penState(kind, pressure, hasPressure, xt, yt, state)
	if gdkEventGetEventType(event) == gdkMotionNotify {
		w.deviceSamples = w.penHistory(event, kind, hasPressure, state, at)
	}
	w.fingers.Mouse, w.fingers.Samples = w.device, w.deviceSamples
}

// penHistory is the samples GDK merged into motion event, oldest first,
// without the event's own, placed by the event's offset from surface point
// at.
func (w *window) penHistory(event uintptr, tool int32, hasPressure bool, state uint32, at driver.Point) []driver.PointerSample {
	var n uint32
	p := ffi.GdkEventGetHistory(event, &n)
	if p == 0 {
		return nil
	}
	defer gFree(p)
	var ex, ey float64
	gdkEventGetPosition(event, &ex, &ey)
	dx, dy := float64(at.X)-ex, float64(at.Y)-ey
	coords := unsafe.Slice((*gdkTimeCoord)(cPointer(p)), n)
	out := make([]driver.PointerSample, 0, n)
	for _, c := range coords {
		st := penState(tool, c.axes[gdkAxisPressure], hasPressure, c.axes[gdkAxisXTilt], c.axes[gdkAxisYTilt], state)
		out = append(out, st.Sample(driver.Point{X: driver.Points(c.axes[gdkAxisX] + dx), Y: driver.Points(c.axes[gdkAxisY] + dy)},
			time.Duration(c.time)*time.Millisecond))
	}
	return out
}

// releasedDevice is the device behind a button coming up, pressing nothing.
func (w *window) releasedDevice() driver.PointerState {
	st := w.device
	st.Pressure = 0
	return st
}
