//go:build linux && !android

package linux

import (
	"maps"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// Each extension uses a private queue on GTK's Wayland connection, so a registry roundtrip cannot dispatch GTK callbacks inside an environment read. These are the public libwayland wire descriptors, built without C stubs.
type wlInterface struct {
	name                 *byte
	version, methodCount int32
	methods              *wlMessage
	eventCount           int32
	events               *wlMessage
}

type wlMessage struct {
	name, signature *byte
	types           **wlInterface
}

var wlClient struct {
	lib      uintptr
	dispatch func(uintptr, uintptr) int32
	registry *wlInterface
	pin      runtime.Pinner
}

var (
	bindWaylandClientOnce sync.Once
	bindWaylandClientVal  bool
)

func bindWaylandClient() bool {
	bindWaylandClientOnce.Do(func() {
		bindWaylandClientVal = func() bool {
			lib, err := purego.Dlopen("libwayland-client.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err != nil {
				return false
			}
			wlClient.lib = lib
			for name, fn := range map[string]*uintptr{
				"gdk_wayland_display_get_type":       &ffi.Sym.GdkWaylandDisplayGetType,
				"gdk_wayland_display_get_wl_display": &ffi.Sym.GdkWaylandDisplayGetWlDisplay,
			} {
				symbol, err := purego.Dlsym(gtkLib, name)
				if err != nil {
					return false
				}
				*fn = symbol
			}
			for name, fn := range map[string]*uintptr{
				"wl_display_create_queue":           &ffi.Sym.WlDisplayCreateQueue,
				"wl_event_queue_destroy":            &ffi.Sym.WlEventQueueDestroy,
				"wl_proxy_set_queue":                &ffi.Sym.WlProxySetQueue,
				"wl_display_roundtrip_queue":        &ffi.Sym.WlDisplayRoundtripQueue,
				"wl_display_dispatch_queue_pending": &ffi.Sym.WlDisplayDispatchQueuePending,
				"wl_display_flush":                  &ffi.Sym.WlDisplayFlush,
				"wl_proxy_destroy":                  &ffi.Sym.WlProxyDestroy,
				"wl_proxy_add_listener":             &ffi.Sym.WlProxyAddListener,
				"wl_proxy_marshal_array_flags":      &ffi.Sym.WlProxyMarshalArrayFlags,
			} {
				symbol, err := purego.Dlsym(lib, name)
				if err != nil {
					return false
				}
				*fn = symbol
			}
			wlClient.dispatch = ffi.WlDisplayDispatchQueuePending
			address, err := purego.Dlsym(lib, "wl_registry_interface")
			if err != nil {
				return false
			}
			wlClient.registry = (*wlInterface)(cPointer(address))
			return true
		}()
	})
	return bindWaylandClientVal
}

func pinnedWLString(s string) *byte {
	p := cstr(s)
	wlClient.pin.Pin(p)
	return p
}

func newWLMessage(name, signature string, types ...*wlInterface) wlMessage {
	m := wlMessage{name: pinnedWLString(name), signature: pinnedWLString(signature), types: unsafe.SliceData(types)}
	if m.types != nil {
		wlClient.pin.Pin(m.types)
	}
	return m
}

func newWLInterface(name string, version int32, methods, events []wlMessage) *wlInterface {
	i := &wlInterface{name: pinnedWLString(name), version: version, methodCount: int32(len(methods)), methods: unsafe.SliceData(methods), eventCount: int32(len(events)), events: unsafe.SliceData(events)}
	wlClient.pin.Pin(i)
	if i.methods != nil {
		wlClient.pin.Pin(i.methods)
	}
	if i.events != nil {
		wlClient.pin.Pin(i.events)
	}
	return i
}

var (
	wlProbeMu         sync.Mutex
	wlProbedGlobals   = map[uintptr]map[string]uint32{}
	wlProbeRegistries = map[uintptr]map[string]uint32{}
	wlProbeEventsOnce sync.Once
	wlProbeEvents     [2]uintptr
)

// probeWaylandGlobals performs a read-only registry roundtrip on a private
// Wayland event queue for the active GdkWaylandDisplay and returns a cloned
// map of advertised global interface names to their maximum advertised
// versions. Returns nil on X11, headless sessions, or when libwayland is
// unavailable. Must be called on the GTK main thread.
func probeWaylandGlobals() map[string]uint32 {
	gdk := ffi.GdkDisplayGetDefault()
	if gdk == 0 || !bindWaylandClient() || ffi.GTypeCheckInstanceIsA(gdk, ffi.GdkWaylandDisplayGetType()) == 0 {
		return nil
	}
	wlProbeMu.Lock()
	if cached, ok := wlProbedGlobals[gdk]; ok {
		out := maps.Clone(cached)
		wlProbeMu.Unlock()
		return out
	}
	wlProbeMu.Unlock()

	display := ffi.GdkWaylandDisplayGetWlDisplay(gdk)
	if display == 0 {
		return nil
	}
	queue := ffi.WlDisplayCreateQueue(display)
	if queue == 0 {
		return nil
	}
	defer ffi.WlEventQueueDestroy(queue)

	registry := wlProxyMarshalArrayFlags(display, 1, wlClient.registry, 1, 0, unsafe.SliceData([]uintptr{0}))
	if registry == 0 {
		return nil
	}
	defer ffi.WlProxyDestroy(registry)

	ffi.WlProxySetQueue(registry, queue)
	wlProbeEventsOnce.Do(func() {
		wlProbeEvents = [2]uintptr{ffi.WlProbeGlobal(wlProbeGlobal), ffi.WlProbeGlobalRemoved(wlProbeGlobalRemoved)}
	})

	globals := map[string]uint32{}
	wlProbeMu.Lock()
	wlProbeRegistries[registry] = globals
	wlProbeMu.Unlock()
	defer func() {
		wlProbeMu.Lock()
		delete(wlProbeRegistries, registry)
		wlProbeMu.Unlock()
	}()

	if ffi.WlProxyAddListener(registry, &wlProbeEvents[0], 0) != 0 || ffi.WlDisplayRoundtripQueue(display, queue) < 0 {
		return nil
	}
	wlProbeMu.Lock()
	wlProbedGlobals[gdk] = globals
	out := maps.Clone(globals)
	wlProbeMu.Unlock()
	return out
}

// dispatchWaylandQueues dispatches events GDK read onto the private queues.
// It runs after each main-loop turn, so events read outside the main loop's
// poll still reach the app, without a timer or a source of its own.
func dispatchWaylandQueues() {
	dispatchWaylandFrontmost()
	dispatchWaylandColor()
}

// hostLoop is set by NewView: a host never runs (*window).run, so
// hostDispatch polls the private queues instead.
var (
	hostLoop     bool
	hostDispatch uint32
)

// pollWaylandQueuesForHost starts the 50 ms poll of the private queues under a
// host's loop, once a queue exists; it runs while a queue exists.
func pollWaylandQueuesForHost() {
	if hostLoop && hostDispatch == 0 {
		hostDispatch = gTimeoutAdd(50, cbWaylandHostPoll, 0)
	}
}

// waylandHostPollCallback is the host poll's tick. It stops once no private
// queue is left, and the next server starts it again.
func waylandHostPollCallback(uintptr) int32 {
	if frontmostWayland == nil && wlCMServer == nil {
		hostDispatch = 0
		return 0
	}
	dispatchWaylandQueues()
	return 1
}

// waylandGlobalVersion returns the advertised Wayland registry version for
// iface on the active Wayland display, or 0 when absent or not on Wayland.
func waylandGlobalVersion(iface string) uint32 {
	globals := probeWaylandGlobals()
	if globals == nil {
		return 0
	}
	return globals[iface]
}

func wlProbeGlobal(_, registry uintptr, _ uint32, iface *byte, version uint32) {
	if iface == nil {
		return
	}
	name := goString(uintptr(unsafe.Pointer(iface)))
	if name == "" {
		return
	}
	wlProbeMu.Lock()
	if globals := wlProbeRegistries[registry]; globals != nil && version > globals[name] {
		globals[name] = version
	}
	wlProbeMu.Unlock()
}

func wlProbeGlobalRemoved(_, _ uintptr, _ uint32) {}

func wlProxyMarshalArrayFlags(a0 uintptr, a1 uint32, a2 *wlInterface, a3 uint32, a4 uint32, a5 *uintptr) uintptr {
	return ffi.WlProxyMarshalArrayFlags(a0, a1, unsafe.Pointer(a2), a3, a4, a5)
}
