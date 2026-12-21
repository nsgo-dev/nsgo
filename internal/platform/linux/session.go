//go:build linux && !android

package linux

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const inhibitPortal = "org.freedesktop.portal.Inhibit"

var (
	bindSession = sync.OnceFunc(func() {
		bindGlobalHotKeys()
		bindSym(&ffi.Sym.GDbusConnectionCall, gioLib, "g_dbus_connection_call")
	})
	cbSessionState = sync.OnceValue(func() uintptr { return ffi.SessionStateChanged(sessionStateChanged) })
)

type sessionMonitor struct {
	bus           uintptr
	request, path string
	sub           uint32
}

// watchSession monitors the desktop session through the Inhibit portal when
// it is available. The monitor itself never inhibits logout or shutdown.
func (w *window) watchSession() {
	bindSession()
	portalQueue().enqueue(func() {
		bus := portalBus(w.opts.ID)
		if bus == 0 {
			return
		}
		token := portalToken("nsgo_session")
		request := portalRequestPath(bus, token)
		path := portalHandlePath(bus, "session", token)
		if path == "" {
			return
		}
		w.post(func() {
			if w.closing.Load() {
				return
			}
			w.session = &sessionMonitor{bus: bus, request: request, path: path}
			// Subscribe before CreateMonitor so even the first state change can
			// be matched against the session handle the portal will derive.
			w.session.sub = ffi.GDbusConnectionSignalSubscribe(bus, cstr(globalShortcutName),
				cstr(inhibitPortal), cstr("StateChanged"), cstr(globalShortcutPath), nil, 0, cbSessionState(), w.handle, 0)
			sessionCall(bus, globalShortcutPath, inhibitPortal, "CreateMonitor",
				ffi.GVariantNewString(cstr("")), portalCreateOptions(token))
		})
	})
}

func (w *window) unwatchSession() {
	m := w.session
	if m == nil {
		return
	}
	w.session = nil
	ffi.GDbusConnectionSignalUnsubscribe(m.bus, m.sub)
	sessionCall(m.bus, m.request, globalRequestIface, "Close")
	sessionCall(m.bus, m.path, globalSessionIface, "Close")
}

// sessionCall sends the portal request without holding up the GTK thread.
func sessionCall(bus uintptr, path, iface, method string, args ...uintptr) {
	var params uintptr
	if len(args) > 0 {
		params = ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	}
	ffi.GDbusConnectionCall(bus, cstr(globalShortcutName), cstr(path), cstr(iface), cstr(method),
		params, 0, 0, -1, 0, 0, 0)
}

func sessionStateChanged(conn, sender, path, iface, signal, params, data uintptr) {
	w := windowOf(data)
	if w == nil || w.session == nil || w.closing.Load() {
		return
	}
	m := w.session
	if portalTupleText(params, 0) != m.path {
		return
	}
	dict := ffi.GVariantGetChildValue(params, 1)
	state := ffi.GVariantLookupValue(dict, cstr("session-state"), 0)
	ffi.GVariantUnref(dict)
	if state == 0 {
		return
	}
	value := ffi.GVariantGetUint32(state)
	ffi.GVariantUnref(state)
	switch value {
	case 2: // Query End. Acknowledge immediately, since the desktop may still cancel logout.
		sessionCall(m.bus, globalShortcutPath, inhibitPortal, "QueryEndResponse", ffi.GVariantNewObjectPath(cstr(m.path)))
	case 3: // Ending. The app has its bounded OnQuit interval to save its state.
		w.shutdown(true)
	}
}
