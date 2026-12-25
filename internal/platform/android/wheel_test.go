package android

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Keep the Android device/emulator test entry points visible to host-side test
// discovery; their bodies require the Android test host and skip elsewhere.
func TestWheelAndTouchpadMomentumNative(t *testing.T) { wheelAndTouchpadMomentumNative(t) }
func TestTouchpadSwipeNative(t *testing.T)            { touchpadSwipeNative(t) }
func TestTouchpadPinchNative(t *testing.T)            { touchpadPinchNative(t) }
func TestPinchPositionNative(t *testing.T)            { pinchPositionNative(t) }
func TestPinchStaysActiveBelowMinimumSpanNative(t *testing.T) {
	pinchStaysActiveBelowMinimumSpanNative(t)
}

type javaWheelEvent struct {
	nodeID   uint32
	phase    driver.GesturePhase
	x, y     float32
	pageX    float32
	pageY    float32
	dx, dy   float32
	vx, vy   float32
	touchpad bool
	mods     byte
}

func runWheelScrollJava(t *testing.T, writeOps func(w *writer) int) []javaWheelEvent {
	t.Helper()
	var ops writer
	count := writeOps(&ops)
	var input writer
	input.u32(uint32(count))
	input.buf = append(input.buf, ops.buf...)
	out := runJavaAlgorithm(t, "wheel", "WheelCheck", input.buf, "Protocol", "WheelScroll")
	r := reader{out}
	n := int(r.u32())
	got := make([]javaWheelEvent, 0, n)
	for range n {
		got = append(got, javaWheelEvent{
			nodeID:   r.u32(),
			phase:    driver.GesturePhase(r.byte()),
			x:        r.float(),
			y:        r.float(),
			pageX:    r.float(),
			pageY:    r.float(),
			dx:       r.float(),
			dy:       r.float(),
			vx:       r.float(),
			vy:       r.float(),
			touchpad: r.byte() != 0,
			mods:     r.byte(),
		})
	}
	return got
}

func writeWheelScrollOp(w *writer, nodeID uint32, touchpad bool, h, v, x, y, pageX, pageY float32, mods byte, timeMs uint64) {
	writeWheelScrollOpActivation(w, nodeID, touchpad, driver.WheelActivation{}, h, v, x, y, pageX, pageY, mods, timeMs)
}

// writeWheelScrollOpActivation writes a scroll over a node with the given WheelActivation.
func writeWheelScrollOpActivation(w *writer, nodeID uint32, touchpad bool, act driver.WheelActivation, h, v, x, y, pageX, pageY float32, mods byte, timeMs uint64) {
	w.byte(1) // OP_SCROLL
	w.u32(nodeID)
	w.flags(touchpad)
	w.byte(byte(act.Source))
	w.float(act.MinHorizontalRatio)
	w.floats(h, v, x, y, pageX, pageY)
	w.byte(mods)
	w.u64(timeMs)
}

func writeWheelEndOp(w *writer) {
	w.byte(2) // OP_END
}

func writeWheelCancelOp(w *writer, nodeID uint32) {
	w.byte(3) // OP_CANCEL
	w.u32(nodeID)
}

func TestWheelScrollJavaMouseAndTouchpadMomentum(t *testing.T) {
	events := runWheelScrollJava(t, func(w *writer) int {
		n := 0
		// 1. Mouse wheel vertical (+1 notch away from user -> content moves down +99) and horizontal (+1 right -> content moves left -99).
		writeWheelScrollOp(w, 7, false, 1, 1, 25, 35, 125, 135, 1, 1000)
		n++
		// 2. Touchpad swipe: 4 events 16ms apart, moving content (-8, +12) each step -> (-500, +750) pt/s!
		writeWheelScrollOp(w, 7, true, 8, 12, 30, 40, 130, 140, 4, 2000)
		n++
		writeWheelScrollOp(w, 7, true, 8, 12, 30, 40, 130, 140, 4, 2016)
		n++
		writeWheelScrollOp(w, 7, true, 8, 12, 30, 40, 130, 140, 4, 2032)
		n++
		writeWheelScrollOp(w, 7, true, 8, 12, 30, 40, 130, 140, 4, 2048)
		n++
		writeWheelEndOp(w)
		n++
		// 3. Touchpad pause before lift: gap > 100ms drops old samples, leaving 1 sample -> velocity (0, 0).
		writeWheelScrollOp(w, 9, true, 0, 20, 10, 20, 10, 20, 0, 3000)
		n++
		writeWheelScrollOp(w, 9, true, 0, 1, 10, 20, 10, 20, 0, 3200)
		n++
		writeWheelEndOp(w)
		n++
		// 4. Touchpad interrupted by node deletion (cancel) emits no GestureEnded.
		writeWheelScrollOp(w, 11, true, 0, 15, 5, 5, 5, 5, 0, 4000)
		n++
		writeWheelScrollOp(w, 11, true, 0, 15, 5, 5, 5, 5, 0, 4016)
		n++
		writeWheelCancelOp(w, 11)
		n++
		writeWheelEndOp(w)
		n++
		return n
	})

	if len(events) != 11 {
		t.Fatalf("got %d events, want 11: %+v", len(events), events)
	}

	// 1. Mouse wheel.
	m := events[0]
	if m.nodeID != 7 || m.phase != driver.GestureChanged || m.touchpad || m.dx != -99 || m.dy != 99 || m.vx != 0 || m.vy != 0 || m.mods != 1 {
		t.Errorf("mouse wheel event = %+v, want node 7 GestureChanged touchpad=false d=(-99, 99) v=(0,0) mods=1", m)
	}

	// 2. Touchpad swipe: Began -> Changed -> Changed -> Changed -> Ended with release velocity (-500, +750) pt/s.
	if events[1].phase != driver.GestureBegan || !events[1].touchpad || events[1].dx != -8 || events[1].dy != 12 {
		t.Errorf("touchpad began = %+v", events[1])
	}
	for i := 2; i <= 4; i++ {
		if events[i].phase != driver.GestureChanged || !events[i].touchpad || events[i].dx != -8 || events[i].dy != 12 {
			t.Errorf("touchpad changed[%d] = %+v", i, events[i])
		}
	}
	end := events[5]
	if end.phase != driver.GestureEnded || !end.touchpad || end.dx != 0 || end.dy != 0 {
		t.Errorf("touchpad ended = %+v", end)
	}
	if math.Abs(float64(end.vx+500)) > 1 || math.Abs(float64(end.vy-750)) > 1 {
		t.Errorf("touchpad momentum release velocity = (%v, %v), want (-500, 750) pt/s", end.vx, end.vy)
	}
	if end.x != 30 || end.y != 40 || end.pageX != 130 || end.pageY != 140 || end.mods != 4 {
		t.Errorf("touchpad ended coords/mods = %+v", end)
	}

	// 3. Paused touchpad ends with zero velocity.
	pausedEnd := events[8]
	if pausedEnd.nodeID != 9 || pausedEnd.phase != driver.GestureEnded || pausedEnd.vx != 0 || pausedEnd.vy != 0 {
		t.Errorf("paused touchpad ended = %+v, want zero velocity", pausedEnd)
	}

	// 4. Cancelled node emitted only Began + Changed, no Ended.
	if events[9].nodeID != 11 || events[9].phase != driver.GestureBegan || events[10].phase != driver.GestureChanged {
		t.Errorf("cancelled touchpad events = %+v, %+v", events[9], events[10])
	}
}

// TestWheelScrollJavaSwipe checks that a two-finger swipe begins with its first move, not with fingers that only rest, moves the content as its finger goes however long it pauses, and ends as the fingers lift with the velocity they had.
func TestWheelScrollJavaSwipe(t *testing.T) {
	swipe := func(w *writer, nodeID uint32, dx, dy float32) {
		w.byte(4) // OP_SWIPE
		w.u32(nodeID)
		w.floats(dx, dy, 30, 40, 130, 140)
		w.byte(4)
	}
	lift := func(w *writer, vx, vy float32) {
		w.byte(5) // OP_LIFT
		w.floats(vx, vy)
	}
	events := runWheelScrollJava(t, func(w *writer) int {
		swipe(w, 7, 0, 0) // The fingers rest and lift: nothing.
		lift(w, 0, 0)
		swipe(w, 7, -8, 12)
		swipe(w, 7, 3, -5)
		lift(w, -500, 750)
		swipe(w, 7, 0, 6)
		lift(w, 4, 4) // Too slow to glide.
		return 7
	})
	at := func(phase driver.GesturePhase, dx, dy, vx, vy float32) javaWheelEvent {
		return javaWheelEvent{nodeID: 7, phase: phase, x: 30, y: 40, pageX: 130, pageY: 140, dx: dx, dy: dy, vx: vx, vy: vy, touchpad: true, mods: 4}
	}
	want := []javaWheelEvent{
		at(driver.GestureBegan, -8, 12, 0, 0),
		at(driver.GestureChanged, 3, -5, 0, 0),
		at(driver.GestureEnded, 0, 0, -500, 750),
		at(driver.GestureBegan, 0, 6, 0, 0),
		at(driver.GestureEnded, 0, 0, 0, 0),
	}
	if !slices.Equal(events, want) {
		t.Errorf("swipe events = %+v, want %+v", events, want)
	}
}

// TestWheelScrollJavaNotchesOnlyLeavesTouchpads checks that a node with WheelNotches gets a mouse wheel's notches but none of a touchpad's scrolls, which go on to the scroll views around it, as driver.TakesWheel decides on the other targets.
func TestWheelScrollJavaNotchesOnlyLeavesTouchpads(t *testing.T) {
	notches := driver.WheelActivation{Source: driver.WheelNotches}
	events := runWheelScrollJava(t, func(w *writer) int {
		writeWheelScrollOpActivation(w, 5, true, notches, 0, 12, 10, 10, 10, 10, 0, 1000)
		writeWheelScrollOpActivation(w, 5, true, notches, 0, 12, 10, 10, 10, 10, 0, 1016)
		writeWheelEndOp(w)
		writeWheelScrollOpActivation(w, 5, false, notches, 0, -1, 10, 10, 10, 10, 0, 2000)
		return 4
	})
	if len(events) != 1 {
		t.Fatalf("got %d events, want only the notch's: %+v", len(events), events)
	}
	if e := events[0]; e.nodeID != 5 || e.phase != driver.GestureChanged || e.touchpad || e.dy != -99 {
		t.Errorf("notch event = %+v, want node 5 GestureChanged touchpad=false dy=-99", e)
	}
}

func TestWheelScrollJavaTouchpadRatioAndDeclinedLatch(t *testing.T) {
	swipe := driver.WheelActivation{Source: driver.WheelTouchpad, MinHorizontalRatio: 2.5}
	events := runWheelScrollJava(t, func(w *writer) int {
		n := 0
		// 1. Discrete mouse wheel horizontal notch is ignored when Source is WheelTouchpad.
		writeWheelScrollOpActivation(w, 5, false, swipe, 1, 0, 10, 10, 10, 10, 0, 1000)
		n++
		// 2. Undecided zero delta followed by vertical touchpad start declines and latches,
		// so a mid-gesture horizontal wobble within IDLE_MS does not hijack.
		writeWheelScrollOpActivation(w, 5, true, swipe, 0, 0, 10, 10, 10, 10, 0, 2000)
		n++
		writeWheelScrollOpActivation(w, 5, true, swipe, 0, 12, 10, 10, 10, 10, 0, 2008)
		n++
		writeWheelScrollOpActivation(w, 5, true, swipe, -18, 2, 10, 10, 10, 10, 0, 2024)
		n++
		// 3. After IDLE_MS expires, a fresh horizontal touchpad swipe claims node 5 and keeps vertical drift,
		// then moving onto node 9 vertically ends node 5 before declining node 9.
		writeWheelScrollOpActivation(w, 5, true, swipe, -15, 2, 10, 10, 10, 10, 0, 2200)
		n++
		writeWheelScrollOpActivation(w, 5, true, swipe, -1, 10, 10, 10, 10, 10, 0, 2216)
		n++
		writeWheelScrollOpActivation(w, 9, true, swipe, 0, 10, 10, 10, 10, 10, 0, 2232)
		n++
		return n
	})
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3 (began, changed, ended on node 5): %+v", len(events), events)
	}
	if events[0].nodeID != 5 || events[0].phase != driver.GestureBegan || events[0].dx != 15 || events[0].dy != 2 {
		t.Errorf("began = %+v", events[0])
	}
	if events[1].nodeID != 5 || events[1].phase != driver.GestureChanged || events[1].dx != 1 || events[1].dy != 10 {
		t.Errorf("changed = %+v", events[1])
	}
	if events[2].nodeID != 5 || events[2].phase != driver.GestureEnded {
		t.Errorf("ended = %+v", events[2])
	}
}

// TestViewPropsCarryWheelActivation checks legacy prebuilt classes.dex bit-2 compatibility
// for WheelNotches and the 5-byte tail appended only when featWheelActivation is negotiated.
func TestViewPropsCarryWheelActivation(t *testing.T) {
	var off, on, touchpadLegacy writer
	writeViewProps(&off, &driver.ViewProps{TestID: "screen"})
	writeViewProps(&on, &driver.ViewProps{TestID: "screen", WheelActivation: driver.WheelActivation{Source: driver.WheelNotches}})
	writeViewProps(&touchpadLegacy, &driver.ViewProps{TestID: "screen", WheelActivation: driver.WheelActivation{Source: driver.WheelTouchpad, MinHorizontalRatio: 2.5}})
	if len(off.buf) != len(on.buf) || len(off.buf) != len(touchpadLegacy.buf) {
		t.Fatalf("legacy writeViewProps changed length: off=%d notches=%d touchpad=%d", len(off.buf), len(on.buf), len(touchpadLegacy.buf))
	}
	diff := -1
	for i := range off.buf {
		if off.buf[i] != on.buf[i] {
			if diff >= 0 {
				t.Fatalf("WheelNotches changed bytes %d and %d", diff, i)
			}
			diff = i
		}
	}
	if diff < 0 || on.buf[diff]^off.buf[diff] != 1<<2 {
		t.Fatalf("WheelNotches changed byte %d by %#x, want bit 2", diff, on.buf[max(diff, 0)]^off.buf[max(diff, 0)])
	}
	var invalid writer
	writeViewProps(&invalid, &driver.ViewProps{TestID: "screen", Invalid: true})
	if invalid.buf[diff]^off.buf[diff] != 1 {
		t.Fatalf("WheelNotches's byte %d is not Invalid's", diff)
	}
	var cont writer
	writeViewProps(&cont, &driver.ViewProps{TestID: "screen", ContinuesText: true})
	if len(cont.buf) != len(off.buf) || cont.buf[diff]^off.buf[diff] != 1<<3 {
		t.Fatalf("ContinuesText changed byte %d by %#x (len %d vs %d), want bit 3", diff, cont.buf[diff]^off.buf[diff], len(cont.buf), len(off.buf))
	}

	var modern writer
	props := driver.ViewProps{
		TestID:          "screen",
		WheelActivation: driver.WheelActivation{Source: driver.WheelTouchpad, MinHorizontalRatio: 2.5},
	}
	writeViewPropsWithFeatures(&modern, &props, false, false, false, false, true)
	if len(modern.buf) != len(off.buf)+5 {
		t.Fatalf("modern writeViewPropsWithFeatures len = %d, want legacy (%d) + 5", len(modern.buf), len(off.buf))
	}
	tail := reader{buf: modern.buf[len(off.buf):]}
	if src, ratio := driver.WheelSource(tail.byte()), tail.float(); src != driver.WheelTouchpad || ratio != 2.5 || len(tail.buf) != 0 {
		t.Fatalf("decoded WheelActivation tail = (source=%d, ratio=%v, rem=%d), want (WheelTouchpad, 2.5, 0)", src, ratio, len(tail.buf))
	}
}

func TestDecodeWheelEventCarriesDeltaAndMomentumVelocity(t *testing.T) {
	// Encode an EVENT_WHEEL exactly as NsgoView.emitWheel writes it, then
	// decode through readEvent + decodeWheelEvent.
	var w writer
	w.u32(0) // primary surface
	w.byte(byte(driver.EventWheel))
	w.u32(42)                         // node ID
	w.u32(0)                          // count
	w.points(18)                      // Point.X
	w.points(24)                      // Point.Y
	w.str("")                         // Text
	w.points(-500)                    // Size.Width -> Velocity.X
	w.points(750)                     // Size.Height -> Velocity.Y
	w.u32(0)                          // Index
	w.byte(byte(driver.GestureEnded)) // Phase
	w.points(0)                       // Velocity.X -> Delta.X
	w.points(0)                       // Velocity.Y -> Delta.Y
	w.float(1)                        // Value -> Precise = true
	w.byte(0)                         // Navigation flags (none)
	w.u64(0)                          // Time
	w.u64(0)                          // Duration
	w.byte(0)                         // Buffering
	w.str("")                         // Data
	w.byte(0)                         // Finished
	w.points(118)                     // Page.X
	w.points(124)                     // Page.Y
	w.points(0)                       // Position.X
	w.points(0)                       // Position.Y
	w.byte(5)                         // Modifiers: Control | Shift

	from, ev, _, _ := readEvent(&reader{w.buf}, nil)
	if from != 0 || ev.Kind != driver.EventWheel {
		t.Fatalf("readEvent = (from=%d, kind=%v)", from, ev.Kind)
	}
	decodeWheelEvent(&ev)
	if ev.ID != 42 || ev.Phase != driver.GestureEnded || !ev.Precise {
		t.Errorf("decoded header = %+v", ev)
	}
	if ev.Point != (driver.Point{X: 18, Y: 24}) || ev.Page != (driver.Point{X: 118, Y: 124}) {
		t.Errorf("decoded points = point:%+v page:%+v", ev.Point, ev.Page)
	}
	if ev.Delta != (driver.Point{}) || ev.Velocity != (driver.Point{X: -500, Y: 750}) || ev.Size != (driver.Size{}) || ev.Value != 0 {
		t.Errorf("decoded wheel motion = delta:%+v velocity:%+v size:%+v value:%v", ev.Delta, ev.Velocity, ev.Size, ev.Value)
	}
	if !ev.Modifiers.Control || !ev.Modifiers.Shift || ev.Modifiers.Alt || ev.Modifiers.Platform {
		t.Errorf("decoded modifiers = %+v", ev.Modifiers)
	}
}
