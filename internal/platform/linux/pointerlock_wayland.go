//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var wlPointer struct {
	relativeManager, constraintsManager, relative, locked *wlInterface
	registryEvents                                        [2]uintptr
	relativeEvents                                        [1]uintptr
	lockedEvents                                          [2]uintptr
	poll                                                  uintptr
}

var (
	bindWaylandPointerOnce sync.Once
	bindWaylandPointerVal  bool
)

func bindWaylandPointer() bool {
	bindWaylandPointerOnce.Do(func() {
		bindWaylandPointerVal = func() bool {
			if !bindWaylandClient() {
				return false
			}
			for name, fn := range map[string]*uintptr{
				"gdk_wayland_surface_get_wl_surface": &ffi.Sym.GdkWaylandSurfaceGetWlSurface,
				"gdk_wayland_device_get_wl_pointer":  &ffi.Sym.GdkWaylandDeviceGetWlPointer,
				"gdk_display_get_default_seat":       &ffi.Sym.GdkDisplayGetDefaultSeat,
				"gdk_seat_get_pointer":               &ffi.Sym.GdkSeatGetPointer,
				"gdk_device_get_surface_at_position": &ffi.Sym.GdkDeviceGetSurfaceAtPosition,
				"gdk_cursor_new_from_name":           &ffi.Sym.GdkCursorNewFromName,
				"gdk_surface_get_cursor":             &ffi.Sym.GdkSurfaceGetCursor,
				"gdk_surface_set_cursor":             &ffi.Sym.GdkSurfaceSetCursor,
			} {
				symbol, err := purego.Dlsym(gtkLib, name)
				if err != nil {
					return false
				}
				*fn = symbol
			}
			var pointer, surface, region *wlInterface
			for name, into := range map[string]**wlInterface{
				"wl_pointer_interface": &pointer,
				"wl_surface_interface": &surface,
				"wl_region_interface":  &region,
			} {
				address, err := purego.Dlsym(wlClient.lib, name)
				if err != nil {
					return false
				}
				*into = (*wlInterface)(cPointer(address))
			}
			bindSym(&ffi.Sym.GObjectRef, gobjectLib, "g_object_ref")
			// Version 1 of the two Wayland pointer extensions. The type table
			// includes every wire argument, with nil entries for scalars.
			destroy := newWLMessage("destroy", "")
			wlPointer.relative = newWLInterface("zwp_relative_pointer_v1", 1,
				[]wlMessage{destroy},
				[]wlMessage{newWLMessage("relative_motion", "uuffff", nil, nil, nil, nil, nil, nil)})
			wlPointer.locked = newWLInterface("zwp_locked_pointer_v1", 1,
				[]wlMessage{destroy},
				[]wlMessage{newWLMessage("locked", ""), newWLMessage("unlocked", "")})
			wlPointer.relativeManager = newWLInterface("zwp_relative_pointer_manager_v1", 1,
				[]wlMessage{destroy, newWLMessage("get_relative_pointer", "no", wlPointer.relative, pointer)}, nil)
			wlPointer.constraintsManager = newWLInterface("zwp_pointer_constraints_v1", 1,
				[]wlMessage{destroy, newWLMessage("lock_pointer", "noo?ou", wlPointer.locked, surface, pointer, region, nil)}, nil)
			wlPointer.registryEvents = [2]uintptr{ffi.WlPointerGlobal(wlPointerGlobal), ffi.WlPointerGlobalRemoved(wlPointerGlobalRemoved)}
			wlPointer.relativeEvents = [1]uintptr{ffi.WlPointerMotion(wlPointerMotion)}
			wlPointer.lockedEvents = [2]uintptr{ffi.WlPointerLocked(wlPointerLocked), ffi.WlPointerUnlocked(wlPointerUnlocked)}
			wlPointer.poll = ffi.WlPointerPoll(wlPointerPoll)
			return true
		}()
	})
	return bindWaylandPointerVal
}

type wlPointerServer struct {
	display, queue, registry      uintptr
	relative, constraints         uintptr
	relativeName, constraintsName uint32
}

var (
	wlPointerServers    = map[uintptr]*wlPointerServer{}
	wlPointerRegistries = map[uintptr]*wlPointerServer{}
)

func waylandPointerDisplay() *wlPointerServer {
	gdk := ffi.GdkDisplayGetDefault()
	if gdk == 0 || !bindWaylandPointer() || ffi.GTypeCheckInstanceIsA(gdk, ffi.GdkWaylandDisplayGetType()) == 0 {
		return nil
	}
	server, ok := wlPointerServers[gdk]
	if !ok {
		server = discoverWLPointer(gdk)
		wlPointerServers[gdk] = server
	}
	if server == nil || server.relative == 0 || server.constraints == 0 {
		return nil
	}
	return server
}

func discoverWLPointer(gdk uintptr) *wlPointerServer {
	display := ffi.GdkWaylandDisplayGetWlDisplay(gdk)
	if display == 0 {
		return nil
	}
	queue := ffi.WlDisplayCreateQueue(display)
	if queue == 0 {
		return nil
	}
	// wl_display.get_registry(new ID)
	registry := wlPointerRequest(display, 1, wlClient.registry, 0)
	if registry == 0 {
		ffi.WlEventQueueDestroy(queue)
		return nil
	}
	ffi.WlProxySetQueue(registry, queue)
	server := &wlPointerServer{display: display, queue: queue, registry: registry}
	wlPointerRegistries[registry] = server
	if ffi.WlProxyAddListener(registry, &wlPointer.registryEvents[0], 0) != 0 || ffi.WlDisplayRoundtripQueue(display, queue) < 0 {
		delete(wlPointerRegistries, registry)
		ffi.WlProxyDestroy(registry)
		ffi.WlEventQueueDestroy(queue)
		return nil
	}
	return server
}

func wlPointerGlobal(_ uintptr, registry uintptr, name uint32, iface *byte, _ uint32) {
	s := wlPointerRegistries[registry]
	if s == nil {
		return
	}
	var i *wlInterface
	switch goString(uintptr(unsafe.Pointer(iface))) {
	case "zwp_relative_pointer_manager_v1":
		i = wlPointer.relativeManager
	case "zwp_pointer_constraints_v1":
		i = wlPointer.constraintsManager
	default:
		return
	}
	// wl_registry.bind(name, interface name, version, new ID)
	proxy := wlPointerRequest(registry, 0, i, uintptr(name), uintptr(unsafe.Pointer(i.name)), 1, 0)
	if i == wlPointer.relativeManager {
		s.relative, s.relativeName = proxy, name
	} else {
		s.constraints, s.constraintsName = proxy, name
	}
}

func wlPointerGlobalRemoved(_ uintptr, registry uintptr, name uint32) {
	s := wlPointerRegistries[registry]
	if s == nil {
		return
	}
	if name == s.relativeName && s.relative != 0 {
		wlPointerDestroy(s.relative)
		s.relative = 0
	}
	if name == s.constraintsName && s.constraints != 0 {
		wlPointerDestroy(s.constraints)
		s.constraints = 0
	}
}

func wlPointerRequest(proxy uintptr, opcode uint32, iface *wlInterface, args ...uintptr) uintptr {
	return wlProxyMarshalArrayFlags(proxy, opcode, iface, 1, 0, unsafe.SliceData(args))
}

func wlPointerDestroy(proxy uintptr) {
	if proxy != 0 {
		const destroy = 1 // WL_MARSHAL_FLAG_DESTROY
		wlProxyMarshalArrayFlags(proxy, 0, nil, 1, destroy, nil)
	}
}

type wlLockedPointer struct {
	server                          *wlPointerServer
	surface, relative, lock, cursor uintptr
	timer                           uint32
	active                          bool
}

func (w *window) lockWaylandPointer() pointerCapture {
	server := waylandPointerDisplay()
	top := gtkNativeGetSurface(gtkWidgetGetNative(w.surface))
	if server == nil || top == 0 {
		return nil
	}
	seat := ffi.GdkDisplayGetDefaultSeat(ffi.GdkDisplayGetDefault())
	if seat == 0 {
		return nil
	}
	device := ffi.GdkSeatGetPointer(seat)
	var x, y float64
	if device == 0 || ffi.GdkDeviceGetSurfaceAtPosition(device, &x, &y) != top {
		return nil
	}
	pointer, surface := ffi.GdkWaylandDeviceGetWlPointer(device), ffi.GdkWaylandSurfaceGetWlSurface(top)
	if pointer == 0 || surface == 0 {
		return nil
	}

	p := &wlLockedPointer{server: server, surface: top}
	p.relative = wlPointerRequest(server.relative, 1, wlPointer.relative, 0, pointer)
	const oneshot = 1
	p.lock = wlPointerRequest(server.constraints, 1, wlPointer.locked, 0, surface, pointer, 0, oneshot)
	if p.relative == 0 || p.lock == 0 ||
		ffi.WlProxyAddListener(p.relative, &wlPointer.relativeEvents[0], w.handle) != 0 ||
		ffi.WlProxyAddListener(p.lock, &wlPointer.lockedEvents[0], w.handle) != 0 {
		p.close()
		return nil
	}
	// GTK reads this display's socket. Drain our queue even when a
	// relative motion has no corresponding GTK event.
	p.timer = gTimeoutAdd(4, wlPointer.poll, w.handle)
	ffi.WlDisplayFlush(server.display)
	return p
}

func (p *wlLockedPointer) close() {
	if p.timer != 0 {
		gSourceRemove(p.timer)
	}
	if p.active {
		ffi.GdkSurfaceSetCursor(p.surface, p.cursor)
		if p.cursor != 0 {
			gObjectUnref(p.cursor)
		}
	}
	wlPointerDestroy(p.relative)
	wlPointerDestroy(p.lock)
	ffi.WlDisplayFlush(p.server.display)
}

func wlCurrentPointer(data uintptr) (*window, *wlLockedPointer) {
	w := windowOf(data)
	if w == nil || lockedPointer.owner != w {
		return nil, nil
	}
	p, _ := lockedPointer.capture.(*wlLockedPointer)
	return w, p
}

func wlPointerPoll(data uintptr) int32 {
	w, p := wlCurrentPointer(data)
	if p == nil {
		return 0
	}
	if wlClient.dispatch(p.server.display, p.server.queue) < 0 {
		w.releasePointer(true)
		return 0
	}
	if lockedPointer.capture != p {
		return 0
	}
	return 1
}

func wlPointerLocked(data, proxy uintptr) {
	_, p := wlCurrentPointer(data)
	if p == nil || p.lock != proxy {
		return
	}
	if cursor := ffi.GdkSurfaceGetCursor(p.surface); cursor != 0 {
		p.cursor = ffi.GObjectRef(cursor)
	}
	hidden := ffi.GdkCursorNewFromName(cstr("none"), 0)
	ffi.GdkSurfaceSetCursor(p.surface, hidden)
	if hidden != 0 {
		gObjectUnref(hidden)
	}
	p.active = true
}

func wlPointerUnlocked(data, proxy uintptr) {
	w, p := wlCurrentPointer(data)
	if p != nil && p.lock == proxy {
		w.releasePointer(true)
	}
}

func wlPointerMotion(data, proxy uintptr, _, _ uint32, _, _, dx, dy int32) {
	w, p := wlCurrentPointer(data)
	if p != nil && p.relative == proxy && p.active {
		// wl_fixed_t is a signed 24.8 fixed-point number.
		w.pointerMotion(float64(dx)/256, float64(dy)/256)
	}
}
