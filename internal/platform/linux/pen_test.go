//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestGDKPenAxesBecomeThePointersState(t *testing.T) {
	for _, c := range []struct {
		name         string
		tool         int32
		pressure     float64
		hasPressure  bool
		xtilt, ytilt float64
		state        uint32
		want         driver.PointerState
	}{
		{"pen", gdkToolPen, 0.4, true, 0.5, -0.25, gdkButton1,
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.4, TiltX: 45, TiltY: -22.5}},
		{"barrel", gdkToolPen, 0.5, true, 0, 0, gdkButton1 | gdkButton2,
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.5, Barrel: true}},
		{"eraser", gdkToolEraser, 1.5, true, 2, 0, gdkButton1,
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 1, TiltX: 90, Eraser: true}},
		{"no pressure, down", gdkToolPencil, 0, false, 0, 0, gdkButton1,
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.5}},
		{"no pressure, hovering", gdkToolBrush, 0, false, 0, 0, 0,
			driver.PointerState{Pointer: driver.PointerPen}},
	} {
		if got := penState(c.tool, c.pressure, c.hasPressure, c.xtilt, c.ytilt, c.state); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if penTool(0) || penTool(5) || !penTool(gdkToolPen) || !penTool(gdkToolEraser) {
		t.Error("only a pen's ends are pens")
	}
}

func TestOnlyAPensEventsAreReadForItsTool(t *testing.T) {
	prevDevice, prevSource, prevTool, prevType, prevAxis := gdkEventGetDevice, gdkDeviceGetSource, gdkEventGetDeviceTool, gdkDeviceToolGetToolType, gdkEventGetAxis
	prevState, prevEventType := gdkEventGetModifierState, gdkEventGetEventType
	t.Cleanup(func() {
		gdkEventGetDevice, gdkDeviceGetSource, gdkEventGetDeviceTool, gdkDeviceToolGetToolType, gdkEventGetAxis = prevDevice, prevSource, prevTool, prevType, prevAxis
		gdkEventGetModifierState, gdkEventGetEventType = prevState, prevEventType
	})
	source := int32(gdkSourceTouchscreen + 1) // a mouse
	gdkEventGetDevice = func(uintptr) uintptr { return 7 }
	gdkDeviceGetSource = func(uintptr) int32 { return source }
	asked := false
	gdkEventGetDeviceTool = func(uintptr) uintptr { asked = true; return 9 }
	gdkDeviceToolGetToolType = func(uintptr) int32 { return gdkToolEraser }
	gdkEventGetAxis = func(_ uintptr, axis int32, v *float64) bool {
		switch axis {
		case gdkAxisPressure:
			*v = 0.6
		case gdkAxisXTilt:
			*v = -0.5
		default:
			return false
		}
		return true
	}
	gdkEventGetModifierState = func(uintptr) uint32 { return gdkButton1 }
	gdkEventGetEventType = func(uintptr) int32 { return gdkButtonPress }
	w := &window{}
	w.noteDevice(1, driver.Point{})
	if asked || w.device != (driver.PointerState{}) {
		t.Fatalf("a mouse's event was read for a tool: %+v", w.device)
	}
	source = gdkSourcePen
	w.noteDevice(1, driver.Point{})
	want := driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.6, TiltX: -45, Eraser: true}
	if w.device != want || w.fingers.Mouse != want {
		t.Fatalf("a pen's event = %+v, finger %+v, want %+v", w.device, w.fingers.Mouse, want)
	}
}
