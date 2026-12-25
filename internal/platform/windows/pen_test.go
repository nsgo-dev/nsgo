//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPenInfoBecomesThePointersState(t *testing.T) {
	info := func(flags, mask, pressure uint32, x, y int32, contact bool) pointerPenInfo {
		var p pointerPenInfo
		p.penFlags, p.penMask, p.pressure, p.tiltX, p.tiltY = flags, mask, pressure, x, y
		if contact {
			p.pointerFlags = pointerFlagInContact
		}
		return p
	}
	all := uint32(penMaskPressure | penMaskTiltX | penMaskTiltY)
	for _, c := range []struct {
		name string
		info pointerPenInfo
		want driver.PointerState
	}{
		{"pressing", info(0, all, 256, 30, -20, true), driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.25, TiltX: 30, TiltY: -20}},
		{"barrel", info(penFlagBarrel, all, 1024, 0, 0, true), driver.PointerState{Pointer: driver.PointerPen, Pressure: 1, Barrel: true}},
		{"inverted", info(penFlagInverted, all, 512, 0, 0, true), driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.5, Eraser: true}},
		{"eraser", info(penFlagEraser, all, 0, 0, 0, false), driver.PointerState{Pointer: driver.PointerPen, Eraser: true}},
		{"no pressure sensor", info(0, 0, 0, 45, 45, true), driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.5}},
		{"hovering", info(0, 0, 0, 0, 0, false), driver.PointerState{Pointer: driver.PointerPen}},
	} {
		if got := penStateOf(c.info); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
