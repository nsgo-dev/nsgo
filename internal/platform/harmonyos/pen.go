package harmonyos

import "github.com/nsgo-dev/nsgo/internal/driver"

// reportedTouch is one touch the ArkTS host reports to nsgoTouches: its
// id, position and whether the event is about it, and for a touch the
// event is about, the device of ArkUI's TouchEvent: Kind as
// driver.PointerKind numbers it from the event's sourceTool (0 when the
// host did not say), its pressure and its tilt in degrees. The committed
// host does not send the device yet, which waits for a host rebuilt with
// the SDK (#5132), so its touches stay the core's fingers.
type reportedTouch struct {
	ID      int     `json:"i"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Changed bool    `json:"c"`
	Kind    int     `json:"k"`
	Press   float64 `json:"p"`
	TiltX   float64 `json:"tx"`
	TiltY   float64 `json:"ty"`
}

// touchDevices remembers each touch's device while it is down: ArkUI's
// TouchEvent describes the device of the touch it is about, so a touch
// the event is not about keeps the device its last event gave it.
type touchDevices map[int]driver.PointerState

// state is the device of f in an event whose phase lifted its changed
// touches or not; a touch whose device was never reported is left to
// the core, which makes it a finger at the default pressure.
func (d touchDevices) state(f reportedTouch, lifted bool) driver.PointerState {
	if !f.Changed {
		return d[f.ID]
	}
	if lifted {
		st := d[f.ID]
		delete(d, f.ID)
		if f.Kind != 0 {
			st = harmonyDevice(f, false)
		} else if st.Pointer != driver.PointerUnknown {
			st.Pressure = 0
		}
		return st
	}
	if f.Kind == 0 {
		return d[f.ID]
	}
	st := harmonyDevice(f, true)
	d[f.ID] = st
	return st
}

// harmonyDevice is the device ArkUI reported for a touch: a pen carries its
// tilt, and a device that senses no pressure the default.
func harmonyDevice(f reportedTouch, down bool) driver.PointerState {
	kind := driver.PointerKind(f.Kind)
	if kind < driver.PointerMouse || kind > driver.PointerTouchpad {
		return driver.PointerState{}
	}
	st := driver.PointerState{Pointer: kind, Pressure: driver.SensedPressure(f.Press, down)}
	if kind == driver.PointerPen {
		st.TiltX, st.TiltY = float32(max(min(f.TiltX, 90), -90)), float32(max(min(f.TiltY, 90), -90))
	}
	return st
}
