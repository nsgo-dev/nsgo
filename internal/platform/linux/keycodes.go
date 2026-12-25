//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	keyLayoutAPIOnce sync.Once
	keyLayoutAPIVal  struct {
		defaultSeat func(uintptr) uintptr
		keyboard    func(uintptr) uintptr
		active      func(uintptr) int32
		layout      func(uintptr) uint32
		translate   func(uintptr, uint32, uint32, int32, *uint32, *int32, *int32, *uint32) int32
		mapKeyval   func(uintptr, uint32, *uintptr, *int32) int32
	}
)

func keyLayoutAPI() struct {
	defaultSeat func(uintptr) uintptr
	keyboard    func(uintptr) uintptr
	active      func(uintptr) int32
	layout      func(uintptr) uint32
	translate   func(uintptr, uint32, uint32, int32, *uint32, *int32, *int32, *uint32) int32
	mapKeyval   func(uintptr, uint32, *uintptr, *int32) int32
} {
	keyLayoutAPIOnce.Do(func() {
		keyLayoutAPIVal = func() (api struct {
			defaultSeat func(uintptr) uintptr
			keyboard    func(uintptr) uintptr
			active      func(uintptr) int32
			layout      func(uintptr) uint32
			translate   func(uintptr, uint32, uint32, int32, *uint32, *int32, *int32, *uint32) int32
			mapKeyval   func(uintptr, uint32, *uintptr, *int32) int32
		}) {
			purego.RegisterLibFunc(&api.defaultSeat, gtkLib, "gdk_display_get_default_seat")
			purego.RegisterLibFunc(&api.keyboard, gtkLib, "gdk_seat_get_keyboard")
			if active, err := purego.Dlsym(gtkLib, "gdk_device_get_active_layout_index"); err == nil {
				purego.RegisterFunc(&api.active, active)
			}
			purego.RegisterLibFunc(&api.layout, gtkLib, "gdk_key_event_get_layout")
			purego.RegisterLibFunc(&api.translate, gtkLib, "gdk_display_translate_key")
			if mapKV, err := purego.Dlsym(gtkLib, "gdk_display_map_keyval"); err == nil {
				purego.RegisterFunc(&api.mapKeyval, mapKV)
			}
			return api
		}()
	})
	return keyLayoutAPIVal
}

func (w *window) keyLayoutChanged(controller uintptr) {
	if controller == 0 {
		return
	}
	if event := gtkEventControllerGetCurrentEvent(controller); event != 0 {
		if group := int32(keyLayoutAPI().layout(event)); group != w.keyLayoutGroup {
			w.keyLayoutGroup = group
			if w.heldKeys {
				w.updateEnvironment()
			}
		}
	}
}

func (w *window) keyboardCodeNames() map[string]string {
	if !w.heldKeys {
		return nil
	}
	display := gdkDisplayGetDefault()
	if display == 0 {
		return nil
	}
	api := keyLayoutAPI()
	group := w.layoutGroup(display)
	names := map[string]string{}
	for code := range uint16(256) {
		position := driver.XKBKeyCode(code)
		if position == "" {
			continue
		}
		var value uint32
		if api.translate(display, uint32(code), 0, group, &value, nil, nil, nil) == 0 {
			continue
		}
		if modifier, ok := modifierKeyvals[value]; ok {
			names[position] = modifier.name
		} else if name := keyName(value, false); name != "" {
			names[position] = name
		}
	}
	return names
}

// layoutGroup is the index of the keyboard's active layout, or the one its last key went by where GDK cannot tell.
func (w *window) layoutGroup(display uintptr) int32 {
	api := keyLayoutAPI()
	if api.active != nil {
		if seat := api.defaultSeat(display); seat != 0 {
			if keyboard := api.keyboard(seat); keyboard != 0 {
				return api.active(keyboard)
			}
		}
	}
	return w.keyLayoutGroup
}

// layoutKeyval returns the keyval the active keyboard layout gives a hardware keycode without modifiers, as a real key's press carries, or 0 for none.
func (w *window) layoutKeyval(keycode uint32) uint32 {
	if keycode == 0 || gdkDisplayGetDefault == nil {
		return 0
	}
	display := gdkDisplayGetDefault()
	if display == 0 {
		return 0
	}
	var keyval uint32
	if keyLayoutAPI().translate(display, keycode, 0, w.layoutGroup(display), &keyval, nil, nil, nil) == 0 {
		return 0
	}
	return keyval
}

// unshiftedKeyval returns the keyval the key at keycode gives without Shift, and whether the active layout knows: not when it gives another keyval than the press did with state, as for a key no keyboard sent or typed with AltGr. Tests replace it.
var unshiftedKeyval = func(w *window, keycode, keyval, state uint32) (uint32, bool) {
	if keyCode(keycode) == "" || gdkDisplayGetDefault == nil {
		return 0, false
	}
	display := gdkDisplayGetDefault()
	if display == 0 {
		return 0, false
	}
	const lock = 1 << 1
	var got uint32
	if keyLayoutAPI().translate(display, keycode, state&(gdkShift|lock), w.layoutGroup(display), &got, nil, nil, nil) == 0 || got != keyval {
		return 0, false
	}
	plain := w.layoutKeyval(keycode)
	return plain, plain != 0
}

// keyvalHasLevel0 reports whether keyval has an unshifted (level 0) mapping in
// the active keyboard layout on display.
func (w *window) keyvalHasLevel0(display uintptr, keyval uint32) bool {
	if display == 0 || keyval == 0 {
		return false
	}
	api := keyLayoutAPI()
	if api.mapKeyval == nil {
		return false
	}
	var keysPtr uintptr
	var nKeys int32
	if api.mapKeyval(display, keyval, &keysPtr, &nKeys) == 0 || keysPtr == 0 || nKeys <= 0 {
		return false
	}
	defer gFree(keysPtr)
	group := w.layoutGroup(display)
	keys := unsafe.Slice((*gdkKeymapKey)(cPointer(keysPtr)), int(nKeys))
	for _, k := range keys {
		if k.level == 0 && k.group == group {
			return true
		}
	}
	for _, k := range keys {
		if k.level == 0 {
			return true
		}
	}
	return false
}

// shortcutLayout returns a keyShiftLayout backed by GDK's default display when
// a real hardware keycode is present, or an unavailable layout for synthetic
// tests without a display or keycode.
func (w *window) shortcutLayout(keycode uint32) keyShiftLayout {
	if keyCode(keycode) == "" || gdkDisplayGetDefault == nil || gtkLib == 0 {
		return keyShiftLayout{}
	}
	display := gdkDisplayGetDefault()
	if display == 0 || keyLayoutAPI().mapKeyval == nil {
		return keyShiftLayout{}
	}
	return keyShiftLayout{
		available:  true,
		baseKeyval: w.layoutKeyval,
		hasLevel0:  func(kv uint32) bool { return w.keyvalHasLevel0(display, kv) },
	}
}

// keyCode returns the position for a hardware keycode. The test host uses synthetic identities outside this range for its layout-dependent presses.
func keyCode(code uint32) string {
	if code > 0xffff {
		return ""
	}
	return driver.XKBKeyCode(uint16(code))
}
