//go:build linux && !android

package linux

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var (
	linuxSystemWake linuxWakeState

	wakeWatchMu      sync.Mutex
	wakeWatchRefs    int
	wakeWatchGen     uintptr
	wakeDBusCancel   uintptr
	wakeDBusProxy    uintptr
	wakeDBusHandler  uint64
	bindSystemWakeDB = sync.OnceFunc(func() {
		bindTimeZoneDBus()
		bindSym(&ffi.Sym.GVariantGetBoolean, glibLib, "g_variant_get_boolean")
	})

	cbSystemWakeReady  = sync.OnceValue(func() uintptr { return ffi.SystemWakeProxyReady(systemWakeProxyReady) })
	cbSystemWakeSignal = sync.OnceValue(func() uintptr { return ffi.SystemWakeProxySignal(systemWakeProxySignal) })
)

// acquireSystemWakeWatcher subscribes to systemd-logind's PrepareForSleep
// signal on the system bus when the first standalone window or embedded view
// opens.
func acquireSystemWakeWatcher() {
	wakeWatchMu.Lock()
	wakeWatchRefs++
	if wakeWatchRefs > 1 {
		wakeWatchMu.Unlock()
		return
	}
	wakeWatchGen++
	gen := wakeWatchGen
	wakeWatchMu.Unlock()

	if gioLib == 0 || gobjectLib == 0 || glibLib == 0 {
		return
	}
	bindSystemWakeDB()
	cancel := ffi.GCancellableNew()
	const (
		systemBus             = 1
		doNotLoadProperties   = 1 << 0
		doNotAutoStartService = 1 << 2
	)
	ffi.GDbusProxyNewForBus(
		systemBus,
		doNotLoadProperties|doNotAutoStartService,
		0,
		cstr(logindBusName),
		cstr(logindObjPath),
		cstr(logindInterface),
		cancel,
		cbSystemWakeReady(),
		gen,
	)

	wakeWatchMu.Lock()
	if wakeWatchGen == gen && wakeWatchRefs > 0 {
		wakeDBusCancel = cancel
		wakeWatchMu.Unlock()
		return
	}
	wakeWatchMu.Unlock()

	if cancel != 0 {
		ffi.GCancellableCancel(cancel)
		gObjectUnref(cancel)
	}
}

// releaseSystemWakeWatcher unsubscribes from systemd-logind when the last
// window or embedded view closes.
func releaseSystemWakeWatcher() {
	wakeWatchMu.Lock()
	if wakeWatchRefs == 0 {
		wakeWatchMu.Unlock()
		return
	}
	wakeWatchRefs--
	if wakeWatchRefs > 0 {
		wakeWatchMu.Unlock()
		return
	}
	wakeWatchGen++
	cancel := wakeDBusCancel
	proxy := wakeDBusProxy
	handler := wakeDBusHandler
	wakeDBusCancel = 0
	wakeDBusProxy = 0
	wakeDBusHandler = 0
	wakeWatchMu.Unlock()

	if cancel != 0 {
		ffi.GCancellableCancel(cancel)
		gObjectUnref(cancel)
	}
	if proxy != 0 {
		if handler != 0 {
			ffi.GSignalHandlerDisconnect(proxy, handler)
		}
		gObjectUnref(proxy)
	}
}

func systemWakeProxyReady(source, result, gen uintptr) {
	var err uintptr
	proxy := ffi.GDbusProxyNewForBusFinish(result, &err)
	if err != 0 {
		ffi.GErrorFree(err)
	}
	if proxy == 0 {
		return
	}
	wakeWatchMu.Lock()
	if gen != wakeWatchGen || wakeWatchRefs == 0 {
		wakeWatchMu.Unlock()
		gObjectUnref(proxy)
		return
	}
	wakeDBusProxy = proxy
	wakeDBusHandler = gSignalConnect(proxy, "g-signal", cbSystemWakeSignal(), 0)
	wakeWatchMu.Unlock()
}

func systemWakeProxySignal(proxy, sender, signalName, parameters, data uintptr) {
	name := goString(signalName)
	var hasArg, goingToSleep bool
	if parameters != 0 && ffi.GVariantNChildren(parameters) >= 1 {
		child := ffi.GVariantGetChildValue(parameters, 0)
		if child != 0 {
			if goString(ffi.GVariantGetTypeString(child)) == "b" {
				hasArg = true
				goingToSleep = ffi.GVariantGetBoolean(child) != 0
			}
			ffi.GVariantUnref(child)
		}
	}
	if linuxSystemWake.handlePrepareForSleep(name, hasArg, goingToSleep, time.Now()) {
		dispatchLinuxSystemWake()
	}
}

func dispatchLinuxSystemWake() {
	windowHandles.Range(func(_, v any) bool {
		w := v.(*window)
		if w.opener != nil || w.closing.Load() {
			return true
		}
		if eng := w.surfaceEngine(); eng != nil {
			eng.Dispatch(driver.Event{Kind: driver.EventSystemWake})
		}
		return true
	})
}
