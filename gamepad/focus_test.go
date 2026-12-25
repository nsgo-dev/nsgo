package gamepad

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFocusNavigationOptionsBackAndShoulders(t *testing.T) {
	clock := core.NewManualClock(time.Unix(0, 0))
	var posted []func()
	root := core.NewRoot(core.RootOptions{
		Clock: clock,
		Post:  func(fn func()) { posted = append(posted, fn) },
	})
	defer root.Dispose()

	src := &mockSource{
		pads: []driver.GamepadState{{ID: 0, Name: "Controller"}},
	}
	unbind := driver.BindGamepadSource(root, src)
	defer unbind()

	var events []string
	consumeBack := true
	stop := EnableFocusNavigation(
		root,
		WithOnBack(func() bool {
			events = append(events, "back")
			return consumeBack
		}),
		WithOnShoulder(
			func() { events = append(events, "lb") },
			func() { events = append(events, "rb") },
		),
	)
	defer stop()

	step := func() {
		clock.Advance(16 * time.Millisecond)
		root.RunFrame()
		for len(posted) > 0 {
			q := posted
			posted = nil
			for _, fn := range q {
				fn()
			}
		}
	}

	// Rising edge on LB and RB fire once each, not while held.
	src.pads[0].Buttons[ButtonLB] = 1
	step()
	step()
	src.pads[0].Buttons[ButtonLB] = 0
	src.pads[0].Buttons[ButtonRB] = 1
	step()
	step()
	src.pads[0].Buttons[ButtonRB] = 0
	step()

	// Rising edge on East fires WithOnBack once.
	src.pads[0].Buttons[ButtonEast] = 1
	step()
	step()
	src.pads[0].Buttons[ButtonEast] = 0
	step()

	// CaptureInput pauses callbacks and resuming with a held button does not misfire.
	release := CaptureInput(root)
	src.pads[0].Buttons[ButtonLB] = 1
	src.pads[0].Buttons[ButtonEast] = 1
	step()
	release()
	step()

	want := []string{"lb", "rb", "back"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestFocusNavigationOnBackCaptureStopsTriggerBack(t *testing.T) {
	clock := core.NewManualClock(time.Unix(0, 0))
	var posted []func()
	root := core.NewRoot(core.RootOptions{
		Clock: clock,
		Post:  func(fn func()) { posted = append(posted, fn) },
	})
	defer root.Dispose()

	src := &mockSource{
		pads: []driver.GamepadState{{ID: 0, Name: "Controller"}},
	}
	unbind := driver.BindGamepadSource(root, src)
	defer unbind()

	coreBack := 0
	root.OnBackPress(func() bool {
		coreBack++
		return true
	})

	var stop func()
	stop = EnableFocusNavigation(
		root,
		WithOnBack(func() bool {
			stop()
			return false
		}),
	)
	defer stop()

	src.pads[0].Buttons[ButtonEast] = 1
	clock.Advance(16 * time.Millisecond)
	root.RunFrame()
	for len(posted) > 0 {
		q := posted
		posted = nil
		for _, fn := range q {
			fn()
		}
	}
	if coreBack != 0 {
		t.Fatalf("coreBack = %d, want 0 when WithOnBack stopped navigation", coreBack)
	}
}
