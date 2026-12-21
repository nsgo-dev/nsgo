//go:build linux && !android

package linux

import (
	"strings"
	"sync"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// bindKeyLayout finds the GDK functions that read the keyboard's layouts,
// gdk_device_get_active_layout_index only where GDK has it.
var bindKeyLayout = sync.OnceFunc(func() {
	bindSym(&ffi.Sym.GdkDisplayGetDefaultSeat, gtkLib, "gdk_display_get_default_seat")
	bindSym(&ffi.Sym.GdkSeatGetKeyboard, gtkLib, "gdk_seat_get_keyboard")
	tryBindSym(&ffi.Sym.GdkDeviceGetActiveLayoutIndex, gtkLib, "gdk_device_get_active_layout_index")
	bindSym(&ffi.Sym.GdkKeyEventGetLayout, gtkLib, "gdk_key_event_get_layout")
	bindSym(&ffi.Sym.GdkDisplayTranslateKey, gtkLib, "gdk_display_translate_key")
	bindSym(&ffi.Sym.GdkKeyvalToUnicode, gtkLib, "gdk_keyval_to_unicode")
})

func (w *window) keyLayoutChanged(controller uintptr) {
	if !w.heldKeys || controller == 0 {
		return
	}
	if event := ffi.GtkEventControllerGetCurrentEvent(controller); event != 0 {
		bindKeyLayout()
		if group := int32(ffi.GdkKeyEventGetLayout(event)); group != w.keyLayoutGroup {
			w.keyLayoutGroup = group
			w.updateEnvironment()
		}
	}
}

func (w *window) keyboardCodeNames() map[string]string {
	if !w.heldKeys {
		return nil
	}
	display := ffi.GdkDisplayGetDefault()
	if display == 0 {
		return nil
	}
	bindKeyLayout()
	group := w.layoutGroup(display)
	names := map[string]string{}
	for code := range uint16(256) {
		position := driver.XKBKeyCode(code)
		if position == "" {
			continue
		}
		var value uint32
		if ffi.GdkDisplayTranslateKey(display, uint32(code), 0, group, &value, nil, nil, nil) == 0 {
			continue
		}
		if modifier, ok := modifierKeyvals[value]; ok {
			names[position] = modifier.name
		} else if ch := rune(ffi.GdkKeyvalToUnicode(value)); unicode.IsPrint(ch) && ch != ' ' {
			names[position] = strings.ToLower(string(ch))
		} else if name := keyName(value, false); name != "" {
			names[position] = name
		}
	}
	return names
}

// layoutGroup is the index of the keyboard's active layout, or the one its last key went by where GDK cannot tell.
func (w *window) layoutGroup(display uintptr) int32 {
	bindKeyLayout()
	if ffi.Sym.GdkDeviceGetActiveLayoutIndex != 0 {
		if seat := ffi.GdkDisplayGetDefaultSeat(display); seat != 0 {
			if keyboard := ffi.GdkSeatGetKeyboard(seat); keyboard != 0 {
				return ffi.GdkDeviceGetActiveLayoutIndex(keyboard)
			}
		}
	}
	return w.keyLayoutGroup
}

// layoutKeyval returns the keyval the active keyboard layout gives a hardware keycode without modifiers, as a real key's press carries, or 0 for none.
func (w *window) layoutKeyval(keycode uint32) uint32 {
	display := ffi.GdkDisplayGetDefault()
	if display == 0 {
		return 0
	}
	var keyval uint32
	bindKeyLayout()
	if ffi.GdkDisplayTranslateKey(display, keycode, 0, w.layoutGroup(display), &keyval, nil, nil, nil) == 0 {
		return 0
	}
	return keyval
}

// keyCode returns the position for a hardware keycode. The test host uses synthetic identities outside this range for its layout-dependent presses.
func keyCode(code uint32) string {
	if code > 0xffff {
		return ""
	}
	return driver.XKBKeyCode(uint16(code))
}
