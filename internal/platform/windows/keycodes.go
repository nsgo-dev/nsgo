//go:build windows

package windows

import (
	"strings"
	"syscall"
	"unicode"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	activeKeyboardLayout = user32.NewProc("GetKeyboardLayout")
	keyCodeVirtualKey    = user32.NewProc("MapVirtualKeyExW")
	keyCodeUnicode       = user32.NewProc("ToUnicodeEx")
	getKeyboardState     = user32.NewProc("GetKeyboardState")
)

// altGraphTypes reports whether virtual key vk, its message's lParam
// giving the scan code, types a character from the layout's AltGr level, as
// the DOM's getModifierState("AltGraph") reports: Windows sends AltGr as
// Left Control and Right Alt, so Right Alt is down and the key translates
// to a character with the keys held. A Ctrl+Alt shortcut with Left Alt, or
// on a key with no AltGr character, is no AltGr.
func altGraphTypes(vk, lParam uintptr) bool {
	if !keyDown(0xA5) {
		return false
	}
	var state [256]byte
	if ok, _, _ := getKeyboardState.Call(uintptr(unsafe.Pointer(&state[0]))); ok == 0 {
		return false
	}
	layout, _, _ := activeKeyboardLayout.Call(0)
	var chars [8]uint16
	const keepKeyboardState = 4
	n, _, _ := keyCodeUnicode.Call(vk, (lParam>>16)&0x1ff, uintptr(unsafe.Pointer(&state[0])), uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)), keepKeyboardState, layout)
	return int32(n) > 0 && unicode.IsPrint(rune(chars[0]))
}

func (w *window) keyboardCodeNames() map[string]string {
	if !w.heldKeys {
		return nil
	}
	layout, _, _ := activeKeyboardLayout.Call(0)
	if w.keyLayout == layout && w.env.KeyCodeNames != nil {
		return w.env.KeyCodeNames
	}
	w.keyLayout = layout
	return layoutCodeNames(layout)
}

// layoutCodeNames names the physical keys of a keyboard layout as heldName names them: a key by the character it types without modifiers, and another, such as a modifier or an arrow, by its virtual key's name.
func layoutCodeNames(layout uintptr) map[string]string {
	names := map[string]string{}
	for _, prefix := range []uint16{0, 0xe000} {
		for code := range uint16(128) {
			scan := prefix | code
			position := driver.WinKeyCode(scan)
			if position == "" {
				continue
			}
			const scanToVirtualKey = 3
			vk, _, _ := keyCodeVirtualKey.Call(uintptr(scan), scanToVirtualKey, layout)
			if unsided, ok := unsidedKeys[vk]; ok {
				vk = unsided
			}
			if char := layoutChar(vk, uintptr(scan), layout); char != "" {
				names[position] = char
			} else if name, _ := heldName(vk); name != "" {
				names[position] = name
			}
		}
	}
	return names
}

// layoutChar returns what virtual key vk, at scan code scan or 0 when unknown, types on a keyboard layout without modifiers, in lower case, or "" for nothing, a space or a dead key.
func layoutChar(vk, scan, layout uintptr) string {
	var state [256]byte
	var chars [8]uint16
	const keepKeyboardState = 4
	n, _, _ := keyCodeUnicode.Call(vk, scan, uintptr(unsafe.Pointer(&state[0])), uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)), keepKeyboardState, layout)
	if signed := int32(n); signed > 0 && signed <= int32(len(chars)) && unicode.IsPrint(rune(chars[0])) && chars[0] != ' ' {
		return strings.ToLower(syscall.UTF16ToString(chars[:signed]))
	}
	return ""
}

// unsidedKeys are the virtual keys a key message carries for each side's virtual key of a modifier, which MapVirtualKeyEx gives a modifier's scan code.
var unsidedKeys = map[uintptr]uintptr{vkLShift: vkShift, vkRShift: vkShift, 0xA2: vkControl, 0xA3: vkControl, 0xA4: vkMenu, 0xA5: vkMenu}
