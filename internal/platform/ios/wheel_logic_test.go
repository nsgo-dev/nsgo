package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollTypeMaskConstants(t *testing.T) {
	// UIKit's UIPanGestureRecognizer.h defines:
	//   UIScrollTypeDiscrete = 0 -> UIScrollTypeMaskDiscrete = 1 << 0 (1)
	//   UIScrollTypeContinuous = 1 -> UIScrollTypeMaskContinuous = 1 << 1 (2)
	if scrollTypeMaskDiscrete != 1 {
		t.Fatalf("scrollTypeMaskDiscrete = %d, want 1", scrollTypeMaskDiscrete)
	}
	if scrollTypeMaskContinuous != 2 {
		t.Fatalf("scrollTypeMaskContinuous = %d, want 2", scrollTypeMaskContinuous)
	}
}

func TestWheelGestureEventContinuousAndDiscrete(t *testing.T) {
	at := driver.Point{X: 42, Y: 77}
	page := driver.Point{X: 142, Y: 177}
	mods := driver.Modifiers{Shift: true, Platform: true}

	// Continuous trackpad: Began -> Changed -> Ended (with Velocity) / Cancelled (zero Velocity).
	ev, ok := wheelGestureEvent(stateBegan, true, at, page, driver.Point{X: 5, Y: -8}, driver.Point{X: 99, Y: 99}, mods)
	if !ok {
		t.Fatal("continuous stateBegan dropped")
	}
	if ev.Kind != driver.EventWheel || ev.Phase != driver.GestureBegan || !ev.Precise {
		t.Errorf("continuous began = %+v, want EventWheel GestureBegan Precise=true", ev)
	}
	if ev.Point != at || ev.Page != page || ev.Delta != (driver.Point{X: 5, Y: -8}) || ev.Modifiers != mods {
		t.Errorf("continuous began fields = %+v", ev)
	}
	if ev.Velocity != (driver.Point{}) {
		t.Errorf("continuous began Velocity = %+v, want zero", ev.Velocity)
	}

	ev, ok = wheelGestureEvent(stateEnded, true, at, page, driver.Point{}, driver.Point{X: 320, Y: -480}, mods)
	if !ok {
		t.Fatal("continuous stateEnded dropped")
	}
	if ev.Phase != driver.GestureEnded || !ev.Precise || ev.Velocity != (driver.Point{X: 320, Y: -480}) {
		t.Errorf("continuous ended = %+v, want GestureEnded with Velocity (320, -480)", ev)
	}

	ev, ok = wheelGestureEvent(stateCancelled, true, at, page, driver.Point{}, driver.Point{X: 500, Y: 500}, mods)
	if !ok {
		t.Fatal("continuous stateCancelled dropped")
	}
	if ev.Phase != driver.GestureCancelled || ev.Velocity != (driver.Point{}) {
		t.Errorf("continuous cancelled = %+v, want GestureCancelled with zero Velocity", ev)
	}

	// Discrete mouse wheel: Began reports GestureChanged, zero-delta Ended is ignored, non-zero Ended reports GestureChanged.
	ev, ok = wheelGestureEvent(stateBegan, false, at, page, driver.Point{Y: 120}, driver.Point{}, driver.Modifiers{Control: true})
	if !ok || ev.Phase != driver.GestureChanged || ev.Precise || ev.Delta.Y != 120 || !ev.Modifiers.Control {
		t.Errorf("discrete began = (%+v, %v), want GestureChanged Precise=false Delta.Y=120 Control", ev, ok)
	}
	if _, ok := wheelGestureEvent(stateEnded, false, at, page, driver.Point{}, driver.Point{}, driver.Modifiers{}); ok {
		t.Error("discrete zero-delta stateEnded should not report")
	}
	ev, ok = wheelGestureEvent(stateEnded, false, at, page, driver.Point{Y: -40}, driver.Point{}, driver.Modifiers{})
	if !ok || ev.Phase != driver.GestureChanged || ev.Delta.Y != -40 {
		t.Errorf("discrete non-zero stateEnded = (%+v, %v), want GestureChanged Delta.Y=-40", ev, ok)
	}
	if _, ok := wheelGestureEvent(stateCancelled, false, at, page, driver.Point{Y: 10}, driver.Point{}, driver.Modifiers{}); ok {
		t.Error("discrete stateCancelled should not report")
	}
}

func TestPinchLocationKeepsTheCentreAsTouchesLift(t *testing.T) {
	last := driver.Point{X: 88, Y: 64}
	at := driver.Point{X: 90, Y: 66}
	if got := pinchLocation(stateChanged, 2, at, last); got != at {
		t.Fatalf("two touches changed = %+v, want %+v", got, at)
	}
	for _, state := range []int{stateChanged, stateEnded, stateCancelled} {
		if got := pinchLocation(state, 1, driver.Point{X: 120, Y: 30}, last); got != last {
			t.Fatalf("state %d with one remaining touch = %+v, want last %+v", state, got, last)
		}
	}
	for _, state := range []int{stateEnded, stateCancelled, stateFailed} {
		if got := pinchLocation(state, 0, driver.Point{}, last); got != last {
			t.Fatalf("state %d with no touches = %+v, want last %+v", state, got, last)
		}
	}
	// A trackpad pinch can report no touches throughout; its location is the
	// centre until it ends.
	centre := driver.Point{X: 150, Y: 80}
	if got := pinchLocation(stateBegan, 0, centre, last); got != centre {
		t.Fatalf("trackpad began = %+v, want %+v", got, centre)
	}
	moved := driver.Point{X: 160, Y: 90}
	if got := pinchLocation(stateChanged, 0, moved, centre); got != moved {
		t.Fatalf("trackpad changed = %+v, want %+v", got, moved)
	}
	if got := pinchLocation(stateEnded, 0, driver.Point{}, moved); got != moved {
		t.Fatalf("trackpad ended = %+v, want last %+v", got, moved)
	}
}

func TestWheelRecognizerSourceAndHorizontalRatio(t *testing.T) {
	events := driver.EventMask(1 << driver.EventWheel)
	swipe := &driver.ViewProps{WheelActivation: driver.WheelActivation{Source: driver.WheelTouchpad, MinHorizontalRatio: 2.5}}
	notches := &driver.ViewProps{WheelActivation: driver.WheelActivation{Source: driver.WheelNotches}}

	// Discrete recognizer (continuous=false) vs continuous recognizer (continuous=true).
	if driver.TakesWheel(events, swipe, false) || !driver.TakesWheel(events, swipe, true) {
		t.Fatal("WheelTouchpad recognizer source filtering mismatch")
	}
	if !driver.TakesWheel(events, notches, false) || driver.TakesWheel(events, notches, true) {
		t.Fatal("WheelNotches recognizer source filtering mismatch")
	}

	evSteep, ok := wheelGestureEvent(stateBegan, true, driver.Point{}, driver.Point{}, driver.Point{X: 4, Y: -12}, driver.Point{}, driver.Modifiers{})
	if !ok || swipe.WheelActivation.Matches(evSteep.Precise, float64(evSteep.Delta.X), float64(evSteep.Delta.Y)) {
		t.Fatalf("steep trackpad translation should fail MinHorizontalRatio: %+v", evSteep)
	}
	evHorizontal, ok := wheelGestureEvent(stateBegan, true, driver.Point{}, driver.Point{}, driver.Point{X: -20, Y: 4}, driver.Point{}, driver.Modifiers{})
	if !ok || !swipe.WheelActivation.Matches(evHorizontal.Precise, float64(evHorizontal.Delta.X), float64(evHorizontal.Delta.Y)) {
		t.Fatalf("shallow horizontal trackpad translation should pass MinHorizontalRatio: %+v", evHorizontal)
	}
}
