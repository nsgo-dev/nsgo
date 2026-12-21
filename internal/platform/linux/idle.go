//go:build linux && !android

package linux

import (
	"os"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The session's idle time comes from the first of these the session offers: GNOME's Mutter IdleMonitor, on X11 and Wayland alike; the X server's XScreenSaver extension in an X11 session, whose count under Xwayland would hear only X clients' input; and org.freedesktop.ScreenSaver's GetSessionIdleTime, which KDE Plasma serves and GNOME's proxy for the interface refuses. Other Wayland compositors offer only ext-idle-notify-v1, which says when a fixed timeout passes rather than how long the session has been idle, and report none.

const (
	mutterIdleName  = "org.gnome.Mutter.IdleMonitor"
	mutterIdlePath  = "/org/gnome/Mutter/IdleMonitor/Core"
	mutterIdleIface = "org.gnome.Mutter.IdleMonitor"
)

// idleSource is where idleTime reads the session's idle time.
type idleSource int

const (
	idleNone idleSource = iota
	idleMutter
	idleX11
	idleScreenSaver
)

// x11ScreenSaverInfo is libXss's XScreenSaverInfo, with Go laying out its fields as C does.
type x11ScreenSaverInfo struct {
	window      uintptr
	state, kind int32
	tilOrSince  uint
	idle        uint
	eventMask   uint
}

var (
	xssReady bool
	bindIdle = sync.OnceFunc(func() {
		bindInputSources()
		bindSym(&ffi.Sym.GVariantGetUint32, glibLib, "g_variant_get_uint32")
		bindSym(&ffi.Sym.GVariantGetUint64, glibLib, "g_variant_get_uint64")
		lib, err := purego.Dlopen("libXss.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		bindSym(&ffi.Sym.XScreenSaverQueryExtension, lib, "XScreenSaverQueryExtension")
		bindSym(&ffi.Sym.XScreenSaverQueryInfo, lib, "XScreenSaverQueryInfo")
		xssReady = true
	})
)

// idleBackend probes the session once, on the main thread, as GDK's X display is used there.
var (
	idleBackendOnce sync.Once
	idleBackendVal  idleSource
)

func dbusHasMutterIdle() bool {
	bindIdle()
	bus := sessionBus()
	return bus != 0 && hasNameOwner(bus, mutterIdleName)
}

func x11HasScreenSaver() bool {
	bindIdle()
	if !xssReady || waylandSession() || !drawsOnX11() {
		return false
	}
	display := ffi.GdkX11DisplayGetXdisplay(ffi.GdkDisplayGetDefault())
	if display == 0 {
		return false
	}
	var events, errors int32
	return ffi.XScreenSaverQueryExtension(display, &events, &errors) != 0
}

func dbusHasScreenSaverIdle() bool {
	bindIdle()
	bus := sessionBus()
	if bus == 0 || !hasNameOwner(bus, screenSaverName) {
		return false
	}
	reply, err := dbusTry(bus, screenSaverName, screenSaverPath, screenSaverIface, "GetSessionIdleTime")
	if err != nil {
		return false
	}
	ffi.GVariantUnref(reply)
	return true
}

func idleBackend() idleSource {
	idleBackendOnce.Do(func() {
		idleBackendVal = func() idleSource {
			if dbusHasMutterIdle() {
				return idleMutter
			}
			if x11HasScreenSaver() {
				return idleX11
			}
			if dbusHasScreenSaverIdle() {
				return idleScreenSaver
			}
			return idleNone
		}()
	})
	return idleBackendVal
}

func waylandSession() bool {
	return os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("XDG_SESSION_TYPE") == "wayland"
}

// canReadIdleTime reports whether the session offers its idle time.
func canReadIdleTime() bool { return idleBackend() != idleNone }

// idleTimeItem answers ItemIdleTime Count: at once from the X server, whose display GDK uses on this thread, and from a bus service off it, so a slow service holds up no frame.
func (w *window) idleTimeItem(count uint32) {
	answer := func(d time.Duration, ok bool) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventIdleTime, Count: count, Duration: d, Finished: ok})
	}
	switch source := idleBackend(); source {
	case idleX11:
		answer(x11IdleTime())
	case idleMutter, idleScreenSaver:
		go func() {
			d, ok := busIdleTime(source)
			w.post(func() {
				if !w.closing.Load() {
					answer(d, ok)
				}
			})
		}()
	default:
		answer(0, false)
	}
}

func x11IdleTime() (time.Duration, bool) {
	display := ffi.GdkX11DisplayGetXdisplay(ffi.GdkDisplayGetDefault())
	if display == 0 {
		return 0, false
	}
	var info x11ScreenSaverInfo
	if xssQueryInfo(display, ffi.XDefaultRootWindow(display), &info) == 0 {
		return 0, false
	}
	return time.Duration(info.idle) * time.Millisecond, true
}

// busIdleTime asks Mutter for its uint64 or the screen saver for its uint32 of milliseconds.
func busIdleTime(source idleSource) (time.Duration, bool) {
	bus := sessionBus()
	if bus == 0 {
		return 0, false
	}
	if source == idleMutter {
		reply := dbusCall(bus, mutterIdleName, mutterIdlePath, mutterIdleIface, "GetIdletime")
		if reply == 0 {
			return 0, false
		}
		defer ffi.GVariantUnref(reply)
		child := ffi.GVariantGetChildValue(reply, 0)
		defer ffi.GVariantUnref(child)
		if goString(ffi.GVariantGetTypeString(child)) != "t" {
			return 0, false
		}
		return time.Duration(ffi.GVariantGetUint64(child)) * time.Millisecond, true
	}
	reply := dbusCall(bus, screenSaverName, screenSaverPath, screenSaverIface, "GetSessionIdleTime")
	if reply == 0 {
		return 0, false
	}
	defer ffi.GVariantUnref(reply)
	child := ffi.GVariantGetChildValue(reply, 0)
	defer ffi.GVariantUnref(child)
	if goString(ffi.GVariantGetTypeString(child)) != "u" {
		return 0, false
	}
	return time.Duration(ffi.GVariantGetUint32(child)) * time.Millisecond, true
}

func xssQueryInfo(display uintptr, drawable uintptr, info *x11ScreenSaverInfo) int32 {
	return ffi.XScreenSaverQueryInfo(display, drawable, unsafe.Pointer(info))
}
