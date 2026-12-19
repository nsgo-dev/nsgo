//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAppKitPenValuesBecomeThePointersState(t *testing.T) {
	if got := penState(0.4, 0.5, -0.25, false, 1); got != (driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.4, TiltX: 45, TiltY: -22.5}) {
		t.Errorf("a pen = %+v", got)
	}
	if got := penState(1.5, 2, 0, true, 1|2); got != (driver.PointerState{Pointer: driver.PointerPen, Pressure: 1, TiltX: 90, Eraser: true, Barrel: true}) {
		t.Errorf("an eraser with its lower side button = %+v", got)
	}
	if got := penState(0, 0, 0, false, 4); !got.Barrel {
		t.Errorf("the upper side button = %+v", got)
	}
	if got := released(penState(0.7, 0, 0, false, 0)); got.Pressure != 0 || got.Pointer != driver.PointerPen {
		t.Errorf("a pen lifting = %+v", got)
	}
	if eventDevice(0) != (driver.PointerState{}) {
		t.Error("no event names a device")
	}
	if !mouseEventType(nsLeftMouseDragged) || mouseEventType(10) {
		t.Error("only mouse events have a subtype")
	}
}
