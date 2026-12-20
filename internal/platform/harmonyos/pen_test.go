package harmonyos

import (
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHarmonyTouchesNameAPenWithItsPressureAndTilt(t *testing.T) {
	d := touchDevices{}
	pen := reportedTouch{ID: 3, Changed: true, Kind: int(driver.PointerPen), Press: 0.4, TiltX: 30, TiltY: -120}
	if got, want := d.state(pen, false), (driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.4, TiltX: 30, TiltY: -90}); got != want {
		t.Fatalf("pen down = %+v, want %+v", got, want)
	}
	// A finger goes down beside it: the event is about the finger, and the
	// pen keeps its device.
	finger := reportedTouch{ID: 4, Changed: true, Kind: int(driver.PointerTouch)}
	if got, want := d.state(finger, false), (driver.PointerState{Pointer: driver.PointerTouch, Pressure: 0.5}); got != want {
		t.Fatalf("finger down = %+v, want %+v", got, want)
	}
	if got := d.state(reportedTouch{ID: 3}, false); got.Pointer != driver.PointerPen || got.Pressure != 0.4 {
		t.Fatalf("pen in the finger's event = %+v", got)
	}
	// The pen lifts: it stays a pen at no pressure and is forgotten.
	up := reportedTouch{ID: 3, Changed: true, Kind: int(driver.PointerPen), TiltX: 10}
	if got, want := d.state(up, true), (driver.PointerState{Pointer: driver.PointerPen, TiltX: 10}); got != want {
		t.Fatalf("pen up = %+v, want %+v", got, want)
	}
	if _, ok := d[3]; ok {
		t.Fatal("a lifted pen is remembered")
	}
}

func TestHarmonyTouchesWithoutADeviceAreLeftToTheCore(t *testing.T) {
	d := touchDevices{}
	if got := d.state(reportedTouch{ID: 1, Changed: true}, false); got != (driver.PointerState{}) {
		t.Fatalf("unknown tool = %+v, want the zero state", got)
	}
	if got := d.state(reportedTouch{ID: 1, Changed: true, Kind: 9}, false); got != (driver.PointerState{}) {
		t.Fatalf("out of range kind = %+v, want the zero state", got)
	}
}

func TestHarmonyTouchesReadTheHostsDeviceFields(t *testing.T) {
	var got []reportedTouch
	if err := json.Unmarshal([]byte(`[{"i":1,"x":2,"y":3,"c":true,"k":3,"p":0.75,"tx":-20,"ty":35},{"i":2,"x":4,"y":5,"c":false}]`), &got); err != nil {
		t.Fatal(err)
	}
	want := []reportedTouch{{ID: 1, X: 2, Y: 3, Changed: true, Kind: 3, Press: 0.75, TiltX: -20, TiltY: 35}, {ID: 2, X: 4, Y: 5}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("touches = %+v, want %+v", got, want)
	}
}
