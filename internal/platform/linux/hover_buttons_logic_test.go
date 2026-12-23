package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/hover"
)

func TestLinuxScriptedHeldButtonMask(t *testing.T) {
	var held uint32
	for _, b := range []driver.MouseButton{
		driver.MouseButtonLeft,
		driver.MouseButtonRight,
		driver.MouseButtonMiddle,
		driver.MouseButtonBack,
		driver.MouseButtonForward,
	} {
		var ok bool
		held, ok = updateScriptedButtonMask(held, b, true)
		if !ok {
			t.Fatalf("updateScriptedButtonMask(%v, true) = !ok", b)
		}
		state := scriptedMotionState(0, held)
		if got := hover.Pressed(state, mouseButtons); got != b {
			t.Fatalf("after down %v: Pressed(0x%x) = %v, want %v", b, state, got, b)
		}
		held, ok = updateScriptedButtonMask(held, b, false)
		if !ok {
			t.Fatalf("updateScriptedButtonMask(%v, false) = !ok", b)
		}
		if held != 0 {
			t.Fatalf("after up %v: held = 0x%x, want 0", b, held)
		}
	}

	// Simultaneous multi-button hold reports the lowest-ordered button until released.
	held, _ = updateScriptedButtonMask(0, driver.MouseButtonForward, true)
	held, _ = updateScriptedButtonMask(held, driver.MouseButtonMiddle, true)
	if got := hover.Pressed(scriptedMotionState(0, held), mouseButtons); got != driver.MouseButtonMiddle {
		t.Fatalf("Forward+Middle held: Pressed = %v, want Middle", got)
	}
	held, _ = updateScriptedButtonMask(held, driver.MouseButtonMiddle, false)
	if got := hover.Pressed(scriptedMotionState(0, held), mouseButtons); got != driver.MouseButtonForward {
		t.Fatalf("after releasing Middle while Forward held: Pressed = %v, want Forward", got)
	}

	// Held keyboard modifier bits combine cleanly with held button bits.
	const modBits = uint32(1<<0 | 1<<2) // Shift | Control
	state := scriptedMotionState(modBits, held)
	if state&modBits != modBits {
		t.Fatalf("scriptedMotionState(0x%x, 0x%x) = 0x%x, lost modifier bits", modBits, held, state)
	}
	if got := hover.Pressed(state, mouseButtons); got != driver.MouseButtonForward {
		t.Fatalf("Pressed with modifiers = %v, want Forward", got)
	}

	// Unsupported buttons are rejected without mutating held state.
	if next, ok := updateScriptedButtonMask(held, driver.MouseButtonNone, true); ok || next != held {
		t.Fatalf("unsupported button: got (0x%x, %v), want (0x%x, false)", next, ok, held)
	}
}
