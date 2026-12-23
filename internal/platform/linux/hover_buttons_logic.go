package linux

import "github.com/nsgo-dev/nsgo/internal/driver"

// GDK button modifier bits (GDK_BUTTON1..3_MASK) plus synthetic bits outside
// GdkModifierType (which defines bits up to bit 28) for Back and Forward.
const (
	gdkButtonLeftBit    uint32 = 1 << 8  // GDK_BUTTON1_MASK
	gdkButtonMiddleBit  uint32 = 1 << 9  // GDK_BUTTON2_MASK
	gdkButtonRightBit   uint32 = 1 << 10 // GDK_BUTTON3_MASK
	gdkButtonBackBit    uint32 = 1 << 29
	gdkButtonForwardBit uint32 = 1 << 30

	linuxAllMouseButtonBits = gdkButtonLeftBit | gdkButtonRightBit | gdkButtonMiddleBit | gdkButtonBackBit | gdkButtonForwardBit
)

// mouseButtons are a pointer state's button bits in driver.MouseButton order
// (Left, Right, Middle, Back, Forward): GDK's second button is middle and its
// modifier mask has no bits for back and forward, so those use synthetic bits.
var mouseButtons = [5]uint32{gdkButtonLeftBit, gdkButtonRightBit, gdkButtonMiddleBit, gdkButtonBackBit, gdkButtonForwardBit}

// scriptedButtonBit maps a driver.MouseButton to its Linux pointer-state bit.
func scriptedButtonBit(button driver.MouseButton) (uint32, bool) {
	switch button {
	case driver.MouseButtonLeft:
		return gdkButtonLeftBit, true
	case driver.MouseButtonRight:
		return gdkButtonRightBit, true
	case driver.MouseButtonMiddle:
		return gdkButtonMiddleBit, true
	case driver.MouseButtonBack:
		return gdkButtonBackBit, true
	case driver.MouseButtonForward:
		return gdkButtonForwardBit, true
	default:
		return 0, false
	}
}

// updateScriptedButtonMask sets or clears button's bit in held.
func updateScriptedButtonMask(held uint32, button driver.MouseButton, down bool) (uint32, bool) {
	bit, ok := scriptedButtonBit(button)
	if !ok {
		return held, false
	}
	if down {
		return held | bit, true
	}
	return held &^ bit, true
}

// scriptedMotionState combines held keyboard modifier bits with held mouse button bits.
func scriptedMotionState(mods, heldButtons uint32) uint32 {
	return mods | (heldButtons & linuxAllMouseButtonBits)
}
