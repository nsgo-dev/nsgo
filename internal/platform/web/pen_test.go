//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPointerEventsNameTheirDeviceAndAPensState(t *testing.T) {
	ptr := func(init map[string]any) js.Value {
		return js.Global().Get("PointerEvent").New("pointermove", init)
	}
	for _, c := range []struct {
		name string
		e    js.Value
		want driver.PointerState
	}{
		{"pen", ptr(map[string]any{"pointerType": "pen", "pressure": 0.25, "tiltX": 30, "tiltY": -20, "buttons": 1}),
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.25, TiltX: 30, TiltY: -20}},
		{"barrel", ptr(map[string]any{"pointerType": "pen", "pressure": 0.5, "buttons": 3}),
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.5, Barrel: true}},
		{"eraser", ptr(map[string]any{"pointerType": "pen", "pressure": 0.75, "buttons": 32, "button": 5}),
			driver.PointerState{Pointer: driver.PointerPen, Pressure: 0.75, Eraser: true}},
		{"finger", ptr(map[string]any{"pointerType": "touch", "pressure": 0.5, "tiltX": 10}),
			driver.PointerState{Pointer: driver.PointerTouch, Pressure: 0.5}},
		{"mouse", ptr(map[string]any{"pointerType": "mouse", "buttons": 2, "pressure": 0.5}),
			driver.PointerState{Pointer: driver.PointerMouse, Pressure: 0.5}},
		{"mouse event", js.Global().Get("MouseEvent").New("mousedown", map[string]any{"buttons": 1}),
			driver.PointerState{Pointer: driver.PointerMouse, Pressure: 0.5}},
	} {
		if got := pointerStateOf(c.e); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestPointerMovesKeepTheSamplesTheBrowserMerged(t *testing.T) {
	sample := func(x, y, pressure, ms float64) js.Value {
		return js.ValueOf(map[string]any{"pointerType": "pen", "clientX": x, "clientY": y, "pressure": pressure,
			"tiltX": 5, "tiltY": 0, "buttons": 1, "button": -1, "timeStamp": ms})
	}
	list := js.ValueOf([]any{sample(110, 120, 0.2, 1), sample(112, 121, 0.3, 2), sample(114, 122, 0.4, 3)})
	get := js.FuncOf(func(js.Value, []js.Value) any { return list })
	defer get.Release()
	e := js.ValueOf(map[string]any{})
	e.Set("getCoalescedEvents", get)
	got := coalescedOf(e, 100, 100)
	want := []driver.PointerSample{
		{PagePosition: driver.Point{X: 10, Y: 20}, Pressure: 0.2, TiltX: 5, Time: time.Millisecond},
		{PagePosition: driver.Point{X: 12, Y: 21}, Pressure: 0.3, TiltX: 5, Time: 2 * time.Millisecond},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("coalesced = %+v, want %+v (the last is the event itself)", got, want)
	}
	if coalescedOf(js.ValueOf(map[string]any{}), 0, 0) != nil {
		t.Fatal("a browser without getCoalescedEvents merged samples")
	}
}
