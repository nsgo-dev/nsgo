//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// Trusted web view input on Linux: WebKitGTK 6.0 runs on GTK 4, which has no
// synthetic GdkEvent constructor, so trusted clicks and key events go through
// X11's XTest extension into the window's X11 surface (on Xorg, Xvfb and
// Xwayland), producing real XInput2 events that GTK 4 delivers to the
// WebKitWebView as trusted DOM events with user activation. Characters absent
// from the active XKB keymap fall back to WebKit's InsertText editing command.
var xWebInput = struct {
	ready bool
}{}

var bindX11WebInputOnce sync.Once

func bindX11WebInput() {
	bindX11WebInputOnce.Do(func() {
		if bindX11Panels(); !x11PanelsReady {
			return
		}
		for _, sym := range []string{"gdk_x11_display_error_trap_push", "gdk_x11_display_error_trap_pop", "gdk_display_map_keyval"} {
			if _, err := purego.Dlsym(gtkLib, sym); err != nil {
				return
			}
		}
		x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			if x11, err = purego.Dlopen("libX11.so", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return
			}
		}
		xtst, err := purego.Dlopen("libXtst.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			if xtst, err = purego.Dlopen("libXtst.so", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return
			}
		}
		for _, sym := range []string{"XDefaultRootWindow", "XTranslateCoordinates", "XWarpPointer", "XGetInputFocus", "XSetInputFocus", "XKeysymToKeycode", "XSync"} {
			if _, err := purego.Dlsym(x11, sym); err != nil {
				return
			}
		}
		for _, sym := range []string{"XTestQueryExtension", "XTestFakeMotionEvent", "XTestFakeButtonEvent", "XTestFakeKeyEvent"} {
			if _, err := purego.Dlsym(xtst, sym); err != nil {
				return
			}
		}
		bindSym(&ffi.Sym.GdkX11DisplayErrorTrapPush, gtkLib, "gdk_x11_display_error_trap_push")
		bindSym(&ffi.Sym.GdkX11DisplayErrorTrapPop, gtkLib, "gdk_x11_display_error_trap_pop")
		bindSym(&ffi.Sym.GdkDisplayMapKeyval, gtkLib, "gdk_display_map_keyval")
		bindSym(&ffi.Sym.XDefaultRootWindow, x11, "XDefaultRootWindow")
		bindSym(&ffi.Sym.XTranslateCoordinates, x11, "XTranslateCoordinates")
		bindSym(&ffi.Sym.XWarpPointer, x11, "XWarpPointer")
		bindSym(&ffi.Sym.XGetInputFocus, x11, "XGetInputFocus")
		bindSym(&ffi.Sym.XSetInputFocus, x11, "XSetInputFocus")
		bindSym(&ffi.Sym.XKeysymToKeycode, x11, "XKeysymToKeycode")
		bindSym(&ffi.Sym.XSync, x11, "XSync")
		bindSym(&ffi.Sym.XTestQueryExtension, xtst, "XTestQueryExtension")
		bindSym(&ffi.Sym.XTestFakeMotionEvent, xtst, "XTestFakeMotionEvent")
		bindSym(&ffi.Sym.XTestFakeButtonEvent, xtst, "XTestFakeButtonEvent")
		bindSym(&ffi.Sym.XTestFakeKeyEvent, xtst, "XTestFakeKeyEvent")
		xWebInput.ready = true
	})
}

// canSendWebInput reports whether GDK draws on X11 with the XTest extension,
// where sendWebInput can deliver trusted pointer and key input to WebKitGTK.
func (w *window) canSendWebInput() bool {
	if bindX11WebInput(); !xWebInput.ready {
		return false
	}
	gdk := ffi.GdkDisplayGetDefault()
	if gdk == 0 || ffi.GTypeCheckInstanceIsA(gdk, ffi.GdkX11DisplayGetType()) == 0 {
		return false
	}
	display := ffi.GdkX11DisplayGetXdisplay(gdk)
	if display == 0 {
		return false
	}
	var ev, errBase, major, minor int32
	return ffi.XTestQueryExtension(display, &ev, &errBase, &major, &minor) != 0
}

// sendWebInput gives v's WebKitWebView trusted input, taking keyboard focus
// first as a click does.
func (w *window) sendWebInput(v *view, in driver.WebInput) {
	if v == nil || v.web == nil || v.web.widget == 0 || !w.canSendWebInput() {
		return
	}
	page := v.web.widget
	ffi.GtkWidgetGrabFocus(page)
	display, xid, ok := w.x11Window()
	if !ok {
		return
	}
	if w.opts.test != nil && !prepareTestWebInput(display) {
		return
	}
	gdk := ffi.GdkDisplayGetDefault()
	switch in.Kind {
	case driver.WebInputClick, driver.WebInputMove, driver.WebInputDown, driver.WebInputUp, driver.WebInputWheel:
		w.sendWebPointer(v, page, gdk, display, xid, in)
	case driver.WebInputText:
		w.focusWebX11(gdk, display, xid)
		shiftCode := uint32(ffi.XKeysymToKeycode(display, uintptr(webKeyShiftL)))
		for _, step := range webInputTextSteps(in.Text) {
			if code, shift, ok := mapWebKeyval(gdk, display, step.keyval, false); ok {
				sendX11Key(gdk, display, code, shift, shiftCode, nil)
				continue
			}
			if step.text != "" {
				ffi.WebkitWebViewExecuteEditingCommandWithArgument(page, cstr("InsertText"), cstr(step.text))
			}
		}
	case driver.WebInputKey:
		kv, ok := webKeyvalForName(in.Key)
		if !ok {
			logging.Warnf("nsgo: Linux web views have no key %q", in.Key)
			return
		}
		w.focusWebX11(gdk, display, xid)
		shiftCode := uint32(ffi.XKeysymToKeycode(display, uintptr(webKeyShiftL)))
		if code, shift, ok := mapWebKeyval(gdk, display, kv, true); ok {
			sendX11Key(gdk, display, code, shift && !in.Modifiers.Shift, shiftCode, x11ModifierCodes(display, in.Modifiers))
		}
	}
}

// x11ModifierCodes are the keycodes of the keys m holds.
func x11ModifierCodes(display uintptr, m driver.Modifiers) []uint32 {
	var codes []uint32
	for _, keysym := range webModifierKeysyms(m) {
		if code := uint32(ffi.XKeysymToKeycode(display, uintptr(keysym))); code != 0 {
			codes = append(codes, code)
		}
	}
	return codes
}

// fakeX11Keys presses or releases codes, releasing in reverse.
func fakeX11Keys(display uintptr, codes []uint32, press bool) {
	for i := range codes {
		code, down := codes[i], int32(1)
		if !press {
			code, down = codes[len(codes)-1-i], 0
		}
		recordTestWebInput(display)
		ffi.XTestFakeKeyEvent(display, code, down, 0)
	}
}

// fakeX11Button presses or releases button.
func fakeX11Button(display uintptr, button uint32, press bool) {
	var down int32
	if press {
		down = 1
	}
	recordTestWebInput(display)
	ffi.XTestFakeButtonEvent(display, button, down, 0)
}

// sendWebPointer moves the pointer to in's point over the page, holding its modifier keys, and presses, releases or turns the wheel there as it asks.
func (w *window) sendWebPointer(v *view, page, gdk, display, xid uintptr, in driver.WebInput) {
	zoom := ffi.WebkitWebViewGetZoomLevel(page)
	cx, cy := webCSSPoint(in.Point, zoom)
	native := gtkWidgetGetNative(page)
	if native == 0 {
		native = w.win
	}
	var out graphenePoint
	if native == 0 || gtkWidgetComputePoint(page, native, &graphenePoint{x: cx, y: cy}, &out) == 0 {
		at := w.frameAt(v)
		out = graphenePoint{x: float32(at.X) + cx, y: float32(at.Y) + cy}
	}
	var tx, ty float64
	if native != 0 {
		gtkNativeGetSurfaceTransform(native, &tx, &ty)
	}
	scale := 1.0
	if surface := gtkNativeGetSurface(native); surface != 0 {
		scale = ffi.GdkSurfaceGetScale(surface)
	} else if f := ffi.GtkWidgetGetScaleFactor(page); f > 0 {
		scale = float64(f)
	}
	px, py := webSurfacePixel(float64(out.x), float64(out.y), tx, ty, scale)
	mods := x11ModifierCodes(display, in.Modifiers)
	button := webX11Button(in.Button)
	ffi.GdkX11DisplayErrorTrapPush(gdk)
	fakeX11Keys(display, mods, true)
	var rx, ry int32
	var child uintptr
	if root := ffi.XDefaultRootWindow(display); root != 0 &&
		ffi.XTranslateCoordinates(display, xid, root, px, py, &rx, &ry, &child) != 0 {
		recordTestWebInput(display)
		ffi.XTestFakeMotionEvent(display, -1, rx, ry, 0)
	} else {
		ffi.XWarpPointer(display, 0, xid, 0, 0, 0, 0, px, py)
	}
	switch in.Kind {
	case driver.WebInputClick:
		// Presses in quick succession, which GTK counts as a double click.
		for range max(in.Clicks, 1) {
			fakeX11Button(display, button, true)
			fakeX11Button(display, button, false)
		}
	case driver.WebInputDown:
		fakeX11Button(display, button, true)
	case driver.WebInputUp:
		fakeX11Button(display, button, false)
	case driver.WebInputWheel:
		for _, notch := range webWheelButtons(in.Delta) {
			fakeX11Button(display, notch, true)
			fakeX11Button(display, notch, false)
		}
	}
	fakeX11Keys(display, mods, false)
	ffi.XSync(display, 0)
	_ = ffi.GdkX11DisplayErrorTrapPop(gdk)
}

func (w *window) focusWebX11(gdk, display, xid uintptr) {
	const revertToParent = 2
	ffi.GdkX11DisplayErrorTrapPush(gdk)
	var cur uintptr
	var revert int32
	ffi.XGetInputFocus(display, &cur, &revert)
	if cur != xid {
		ffi.XSetInputFocus(display, xid, revertToParent, 0)
		ffi.XSync(display, 0)
	}
	_ = ffi.GdkX11DisplayErrorTrapPop(gdk)
}

func mapWebKeyval(gdk, display uintptr, keyval uint32, allowDirect bool) (keycode uint32, shift, ok bool) {
	if keyval == 0 {
		return 0, false, false
	}
	var raw *gdkKeymapKey
	var n int32
	if gdkDisplayMapKeyval(gdk, keyval, &raw, &n) != 0 && raw != nil && n > 0 {
		defer gFree(uintptr(unsafe.Pointer(raw)))
		if code, s, found := chooseWebKeymapKey(unsafe.Slice(raw, int(n))); found {
			return code, s, true
		}
	}
	if allowDirect {
		if code := uint32(ffi.XKeysymToKeycode(display, uintptr(keyval))); code != 0 {
			return code, false, true
		}
	}
	return 0, false, false
}

// sendX11Key presses and releases keycode, with Shift when shift says so, holding the modifier keys mods.
func sendX11Key(gdk, display uintptr, keycode uint32, shift bool, shiftCode uint32, mods []uint32) {
	ffi.GdkX11DisplayErrorTrapPush(gdk)
	fakeX11Keys(display, mods, true)
	if shift && shiftCode != 0 {
		recordTestWebInput(display)
		ffi.XTestFakeKeyEvent(display, shiftCode, 1, 0)
	}
	recordTestWebInput(display)
	ffi.XTestFakeKeyEvent(display, keycode, 1, 0)
	recordTestWebInput(display)
	ffi.XTestFakeKeyEvent(display, keycode, 0, 0)
	if shift && shiftCode != 0 {
		recordTestWebInput(display)
		ffi.XTestFakeKeyEvent(display, shiftCode, 0, 0)
	}
	fakeX11Keys(display, mods, false)
	ffi.XSync(display, 0)
	_ = ffi.GdkX11DisplayErrorTrapPop(gdk)
}

func gdkDisplayMapKeyval(display uintptr, keyval uint32, keys **gdkKeymapKey, nKeys *int32) int32 {
	return ffi.GdkDisplayMapKeyval(display, keyval, unsafe.Pointer(keys), nKeys)
}
