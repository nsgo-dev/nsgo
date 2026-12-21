//go:build darwin && !ios

package apple

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// KeyEvent makes an AppKit key event of kind (NSEventTypeKeyDown or NSEventTypeKeyUp) for window, typing chars and ignoring without modifiers. AppKit must be loaded.
//
// isARepeat and keyCode are the selector's last arguments and go on the stack, past the integer registers, where Apple's arm64 ABI packs them by their natural size and x86-64's gives each a word; the binding declares them as BOOL and unsigned short, so c0 places them as each ABI does.
func KeyEvent(kind, flags uint, timestamp float64, window int, chars, ignoring string, repeat bool, code uint16) objc.ID {
	return ffi.GetIDOfUintPointUintFloatIntIDIDIDBool8Uint16(objc.ID(Class("NSEvent")),
		Sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
		kind, CGPoint{}, flags, timestamp, window, 0, NSString(chars), NSString(ignoring), repeat, code)
}
