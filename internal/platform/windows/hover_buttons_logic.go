package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// Win32 mouse message virtual-key state bits (MK_*), matching gesture.go and input.go.
const (
	winMKLButton  uintptr = 0x0001
	winMKRButton  uintptr = 0x0002
	winMKShift    uintptr = 0x0004
	winMKControl  uintptr = 0x0008
	winMKMButton  uintptr = 0x0010
	winMKXButton1 uintptr = 0x0020
	winMKXButton2 uintptr = 0x0040

	winAllMouseButtonBits = winMKLButton | winMKRButton | winMKMButton | winMKXButton1 | winMKXButton2
)

// winButtonBit maps a driver.MouseButton to its Win32 MK_* button bit.
func winButtonBit(button driver.MouseButton) (uintptr, bool) {
	switch button {
	case driver.MouseButtonLeft:
		return winMKLButton, true
	case driver.MouseButtonRight:
		return winMKRButton, true
	case driver.MouseButtonMiddle:
		return winMKMButton, true
	case driver.MouseButtonBack:
		return winMKXButton1, true
	case driver.MouseButtonForward:
		return winMKXButton2, true
	default:
		return 0, false
	}
}

// updateWinHeldButtons sets or clears button's MK_* bit in held.
func updateWinHeldButtons(held uintptr, button driver.MouseButton, down bool) (uintptr, bool) {
	bit, ok := winButtonBit(button)
	if !ok {
		return held, false
	}
	if down {
		return held | bit, true
	}
	return held &^ bit, true
}

// winMouseWParam builds a Win32 mouse message wParam from currently held mouse
// buttons, Shift/Control modifier state, and an optional high word (XBUTTON1/2).
func winMouseWParam(heldButtons uintptr, shift, ctrl bool, hiWord uint16) uintptr {
	wp := heldButtons & winAllMouseButtonBits
	if shift {
		wp |= winMKShift
	}
	if ctrl {
		wp |= winMKControl
	}
	return wp | uintptr(hiWord)<<16
}
