//go:build linux && !android

package linux

import (
	"slices"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// The X11 translator retains the provenance GTK's GdkEvent omits: the XI2 source device and the request serial. Match only NSGo's own XTest requests, then retain their GDK events so every controller admits the same event. All state belongs to the GTK thread; ordinary apps never install this hook.
var testWebInput struct {
	display      uintptr
	sources      map[int32]bool
	requests     [128]uintptr
	requestNext  int
	events       []testWebEvent
	approved     [64]uintptr
	approvedNext int
}

type xInputCookie struct {
	kind             int32
	serial           uintptr
	send             int32
	display          uintptr
	extension, event int32
	cookie           uint32
	data             unsafe.Pointer
}

type xInputDeviceEvent struct {
	kind                   int32
	serial                 uintptr
	send                   int32
	display                uintptr
	extension, event       int32
	time                   uintptr
	device, source, detail int32
	root, window, child    uintptr
}

type xiDeviceInfo struct {
	id                                int32
	name                              uintptr
	use, attachment, enabled, classes int32
	classList                         uintptr
}

type testWebEvent struct {
	kind         int32
	time, detail uint32
	window       uintptr
	trusted      bool
}

func prepareTestWebInput(display uintptr) bool {
	if testWebInput.display != 0 {
		return testWebInput.display == display
	}
	xi, err := purego.Dlopen("libXi.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	bindSym(&ffi.Sym.XIQueryDevice, xi, "XIQueryDevice")
	bindSym(&ffi.Sym.XIFreeDeviceInfo, xi, "XIFreeDeviceInfo")
	var count int32
	devices := xIQueryDevice(display, 0, &count)
	testWebInput.sources = map[int32]bool{}
	if devices != nil {
		for _, device := range unsafe.Slice(devices, count) {
			name := goString(device.name)
			if strings.HasSuffix(name, " XTEST pointer") || strings.HasSuffix(name, " XTEST keyboard") {
				testWebInput.sources[device.id] = true
			}
		}
		xIFreeDeviceInfo(devices)
	}
	if len(testWebInput.sources) == 0 {
		return false
	}
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	bindSym(&ffi.Sym.XQueryExtension, x11, "XQueryExtension")
	bindSym(&ffi.Sym.XESetWireToEventCookie, x11, "XESetWireToEventCookie")
	bindSym(&ffi.Sym.XNextRequest, x11, "XNextRequest")
	bindSym(&ffi.Sym.GdkEventRef, gtkLib, "gdk_event_ref")
	bindSym(&ffi.Sym.GdkEventUnref, gtkLib, "gdk_event_unref")
	bindSym(&ffi.Sym.GdkEventGetSurface, gtkLib, "gdk_event_get_surface")
	bindSym(&ffi.Sym.GdkKeyEventGetKeycode, gtkLib, "gdk_key_event_get_keycode")
	var opcode, firstEvent, firstError int32
	if xQueryExtension(display, "XInputExtension", &opcode, &firstEvent, &firstError) == 0 {
		return false
	}
	callback := ffi.TestWebInputWireToEvent(func(d uintptr, p unsafe.Pointer, wire uintptr) int32 {
		cookie := (*xInputCookie)(p)
		result := previousWireToEvent(d, cookie, wire)
		if result == 0 || cookie.data == nil || cookie.event < 2 || cookie.event > 6 {
			return result
		}
		e := (*xInputDeviceEvent)(cookie.data)
		rememberTestWebInput(*e)
		return result
	})
	previous := ffi.XESetWireToEventCookie(display, opcode, callback)
	if previous == 0 {
		ffi.XESetWireToEventCookie(display, opcode, previous)
		return false
	}
	ffi.Sym.PreviousWireToEvent = previous
	testWebInput.display = display
	return true
}

func recordTestWebInput(display uintptr) {
	if testWebInput.display != display {
		return
	}
	i := testWebInput.requestNext % len(testWebInput.requests)
	testWebInput.requests[i] = ffi.XNextRequest(display)
	testWebInput.requestNext++
}

func isTestWebInputEvent(event uintptr) bool {
	if event == 0 || testWebInput.display == 0 {
		return false
	}
	if slices.Contains(testWebInput.approved[:], event) {
		return true
	}
	kind := gdkEventGetEventType(event)
	var detail uint32
	switch kind {
	case 2, 3:
		detail = gdkButtonEventGetButton(event)
	case 4, 5:
		detail = ffi.GdkKeyEventGetKeycode(event)
	case 15:
		// GDK makes a scroll of the press of a wheel button, 4 to 7 for up, down, left and right.
		dir := ffi.GdkScrollEventGetDirection(event)
		if dir < 0 || dir > 3 {
			return false
		}
		kind, detail = 2, uint32(4+dir)
	case 1:
	default:
		return false
	}
	tm := ffi.GdkEventGetTime(event)
	surface := ffi.GdkEventGetSurface(event)
	if surface == 0 {
		return false
	}
	window := ffi.GdkX11SurfaceGetXid(surface)
	// Wire events are queued in dispatch order. Include rejected physical events so one with the same millisecond and detail cannot borrow the approval of the following scripted event.
	for n, e := range testWebInput.events {
		if e.kind != kind || e.time != tm || e.detail != detail || e.window != window {
			continue
		}
		testWebInput.events = testWebInput.events[n+1:]
		if len(testWebInput.events) == 0 {
			testWebInput.events = nil
		}
		if !e.trusted {
			return false
		}
		i := testWebInput.approvedNext % len(testWebInput.approved)
		if old := testWebInput.approved[i]; old != 0 {
			ffi.GdkEventUnref(old)
		}
		testWebInput.approved[i] = ffi.GdkEventRef(event)
		testWebInput.approvedNext++
		return true
	}
	return false
}

func rememberTestWebInput(e xInputDeviceEvent) {
	kind := int32(0)
	switch e.event {
	case 2:
		kind = 4
	case 3:
		kind = 5
	case 4:
		kind = 2
	case 5:
		kind = 3
	case 6:
		kind = 1
	}
	trusted := false
	if testWebInput.sources[e.source] {
		for _, serial := range testWebInput.requests {
			if serial != 0 && serial == e.serial {
				trusted = true
				break
			}
		}
	}
	detail := uint32(e.detail)
	if kind == 1 {
		detail = 0
	}
	testWebInput.events = append(testWebInput.events, testWebEvent{kind: kind, time: uint32(e.time), detail: detail, window: e.window, trusted: trusted})
}

func xIQueryDevice(a0 uintptr, a1 int32, a2 *int32) *xiDeviceInfo {
	return (*xiDeviceInfo)(ffi.XIQueryDevice(a0, a1, a2))
}

func xIFreeDeviceInfo(a0 *xiDeviceInfo) { ffi.XIFreeDeviceInfo(unsafe.Pointer(a0)) }

func xQueryExtension(a0 uintptr, a1 string, a2 *int32, a3 *int32, a4 *int32) int32 {
	return ffi.XQueryExtension(a0, cstr(a1), a2, a3, a4)
}

func previousWireToEvent(a0 uintptr, a1 *xInputCookie, a2 uintptr) int32 {
	return ffi.PreviousWireToEvent(a0, unsafe.Pointer(a1), a2)
}
