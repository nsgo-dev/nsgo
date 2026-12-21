//go:build darwin && !ios

package macos

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Global shortcuts are Carbon's hot keys, which fire whichever app has
// the focus and need no accessibility permission. Carbon reports each to
// the application's event target, which hands its ID to the surface that
// registered it.

var carbon struct {
	loaded, ok bool
}

// hotKey is a registered global shortcut and the surface it reports to.
type hotKey struct {
	ref   uintptr
	owner *surface
}

// registered are the hot keys by ID. Only the main thread uses them.
var registered = map[uint32]hotKey{}

// fourCC is a Carbon four-character code.
func fourCC(s string) uint32 {
	return uint32(s[0])<<24 | uint32(s[1])<<16 | uint32(s[2])<<8 | uint32(s[3])
}

// loadCarbon loads Carbon's hot key functions and installs the handler
// of their presses, once; it reports whether they are there.
func loadCarbon() bool {
	if carbon.loaded {
		return carbon.ok
	}
	carbon.loaded = true
	if !ffi.LoadCarbon() {
		return false
	}
	carbon.ok = true
	ffi.HotKeyPressed = func(next, event, data uintptr) uintptr {
		var id [2]uint32 // EventHotKeyID: its signature and ID
		ffi.GetEventParameter(event, fourCC("----"), fourCC("hkid"), 0, unsafe.Sizeof(id), 0, unsafe.Pointer(&id))
		if k, ok := registered[id[1]]; ok && k.owner.engine != nil && !k.owner.closed {
			k.owner.engine.Dispatch(driver.Event{Kind: driver.EventHotKey, Count: id[1]})
		}
		return 0
	}
	handler := ffi.HotKeyPressedCallback()
	const hotKeyPressed = 5
	spec := [2]uint32{fourCC("keyb"), hotKeyPressed}
	var ref uintptr
	ffi.InstallEventHandler(ffi.GetApplicationEventTarget(), handler, 1, unsafe.Pointer(&spec), 0, &ref)
	return true
}

// hotKeys registers keys as the app's global shortcuts in place of the
// ones before.
func (s *surface) hotKeys(keys []driver.KeyBinding) {
	if len(keys) == 0 && len(registered) == 0 {
		return
	}
	unregisterHotKeys()
	if !loadCarbon() {
		for _, k := range keys {
			s.hotKeyState(k.ID, driver.HotKeyUnsupported)
		}
		return
	}
	signature := uint64(fourCC("nsgo"))
	for _, k := range keys {
		code, mods, ok := carbonKey(k.Key)
		if !ok {
			s.hotKeyState(k.ID, driver.HotKeyUnsupported)
			continue
		}
		var ref uintptr
		// EventHotKeyID is its signature and the ID, passed in one register.
		// Carbon refuses a combination this app has registered, or another has registered exclusively, with eventHotKeyExistsErr; it does not see other apps' ordinary registrations.
		switch status := ffi.RegisterEventHotKey(code, mods, signature|uint64(k.ID)<<32, ffi.GetApplicationEventTarget(), 0, &ref); status {
		case 0:
			registered[k.ID] = hotKey{ref, s}
			s.hotKeyState(k.ID, driver.HotKeyRegistered)
		case eventHotKeyExistsErr:
			s.hotKeyState(k.ID, driver.HotKeyTaken)
		default:
			s.hotKeyState(k.ID, driver.HotKeyUnsupported)
		}
	}
}

func (s *surface) hotKeyState(id uint32, state driver.HotKeyState) {
	if s.engine != nil {
		s.engine.Dispatch(driver.Event{Kind: driver.EventHotKeyState, Count: id, Index: int(state)})
	}
}

// unregisterHotKeys unregisters every hot key.
func unregisterHotKeys() {
	for id, k := range registered {
		ffi.UnregisterEventHotKey(k.ref)
		delete(registered, id)
	}
}

// eventHotKeyExistsErr is RegisterEventHotKey's OSStatus for a combination already registered.
const eventHotKeyExistsErr = -9878

// Carbon's modifiers.
const carbonCmd, carbonShift, carbonOption, carbonControl = 1 << 8, 1 << 9, 1 << 11, 1 << 12

// carbonKey returns a normalized key's virtual key code and Carbon
// modifiers; mod is Command.
func carbonKey(key string) (code, mods uint32, ok bool) {
	modifiers, name := driver.SplitKeyStroke(key)
	for _, m := range modifiers {
		switch m {
		case "mod", "meta":
			mods |= carbonCmd
		case "ctrl":
			mods |= carbonControl
		case "alt":
			mods |= carbonOption
		case "shift":
			mods |= carbonShift
		}
	}
	c, ok := virtualKeys[name]
	return uint32(c), mods, ok
}

// virtualKeys are the ANSI keyboard's virtual key codes (kVK_*) of the
// keys driver.NormalizeKey names.
var virtualKeys = map[string]uint16{
	"a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8, "v": 9, "b": 11, "q": 12,
	"w": 13, "e": 14, "r": 15, "y": 16, "t": 17, "1": 18, "2": 19, "3": 20, "4": 21, "6": 22, "5": 23,
	"=": 24, "plus": 24, "9": 25, "7": 26, "-": 27, "minus": 27, "8": 28, "0": 29, "]": 30, "o": 31,
	"u": 32, "[": 33, "i": 34, "p": 35, "enter": 36, "l": 37, "j": 38, "'": 39, "k": 40, ";": 41,
	"\\": 42, ",": 43, "/": 44, "n": 45, "m": 46, ".": 47, "tab": 48, "space": 49, "`": 50,
	"+":         69, // kVK_ANSI_KeypadPlus
	"backspace": 51, "escape": 53, "f17": 64, "f18": 79, "f19": 80, "f20": 90, "f5": 96, "f6": 97,
	"f7": 98, "f3": 99, "f8": 100, "f9": 101, "f11": 103, "f13": 105, "printscreen": 105, "f16": 106, "f14": 107,
	"f10": 109, "f12": 111, "f15": 113, "home": 115, "pageup": 116, "delete": 117, "f4": 118,
	"end": 119, "f2": 120, "pagedown": 121, "f1": 122, "left": 123, "right": 124, "down": 125, "up": 126,
}
