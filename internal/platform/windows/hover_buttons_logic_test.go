package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/hover"
)

func TestWinHeldButtonMaskAndWParam(t *testing.T) {
	bits := [5]uint32{
		uint32(winMKLButton),
		uint32(winMKRButton),
		uint32(winMKMButton),
		uint32(winMKXButton1),
		uint32(winMKXButton2),
	}

	var held uintptr
	for _, b := range []driver.MouseButton{
		driver.MouseButtonLeft,
		driver.MouseButtonRight,
		driver.MouseButtonMiddle,
		driver.MouseButtonBack,
		driver.MouseButtonForward,
	} {
		var ok bool
		held, ok = updateWinHeldButtons(held, b, true)
		if !ok {
			t.Fatalf("updateWinHeldButtons(%v, true) = !ok", b)
		}
		wp := winMouseWParam(held, false, false, 0)
		if got := hover.Pressed(uint32(wp), bits); got != b {
			t.Fatalf("after down %v: Pressed(0x%x) = %v, want %v", b, wp, got, b)
		}
		held, ok = updateWinHeldButtons(held, b, false)
		if !ok {
			t.Fatalf("updateWinHeldButtons(%v, false) = !ok", b)
		}
		if held != 0 {
			t.Fatalf("after up %v: held = 0x%x, want 0", b, held)
		}
	}

	// Simultaneous multi-button hold keeps the remaining button active after partial release.
	held, _ = updateWinHeldButtons(0, driver.MouseButtonRight, true)
	held, _ = updateWinHeldButtons(held, driver.MouseButtonLeft, true)
	if got := hover.Pressed(uint32(winMouseWParam(held, false, false, 0)), bits); got != driver.MouseButtonLeft {
		t.Fatalf("Right+Left held: Pressed = %v, want Left", got)
	}
	held, _ = updateWinHeldButtons(held, driver.MouseButtonLeft, false)
	if got := hover.Pressed(uint32(winMouseWParam(held, false, false, 0)), bits); got != driver.MouseButtonRight {
		t.Fatalf("after releasing Left while Right held: Pressed = %v, want Right", got)
	}

	// Keyboard modifier bits and XBUTTON high word are preserved alongside held buttons.
	wp := winMouseWParam(held, true, true, 2)
	want := winMKRButton | winMKShift | winMKControl | (2 << 16)
	if wp != want {
		t.Fatalf("winMouseWParam = 0x%x, want 0x%x", wp, want)
	}

	// Unsupported buttons are rejected without mutating held state.
	if next, ok := updateWinHeldButtons(held, driver.MouseButtonNone, true); ok || next != held {
		t.Fatalf("unsupported button: got (0x%x, %v), want (0x%x, false)", next, ok, held)
	}
}
