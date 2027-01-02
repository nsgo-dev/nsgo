//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const wlOutputMaxVersion uint32 = 4

var wlOut struct {
	iface          *wlInterface
	registryEvents [2]uintptr
	outputEvents   [6]uintptr

	getMonitorType  func() uintptr
	getManufacturer func(uintptr) uintptr
	getModel        func(uintptr) uintptr
	getWidthMm      func(uintptr) int32
	getHeightMm     func(uintptr) int32
}

var (
	bindWaylandOutputOnce sync.Once
	bindWaylandOutputVal  bool
)

func bindWaylandOutput() bool {
	bindWaylandOutputOnce.Do(func() { bindWaylandOutputVal = loadWaylandOutput() })
	return bindWaylandOutputVal
}

func loadWaylandOutput() bool {
	if gtkLib == 0 || !bindWaylandClient() {
		return false
	}
	sym, err := purego.Dlsym(gtkLib, "gdk_wayland_monitor_get_type")
	if err != nil {
		return false
	}
	purego.RegisterFunc(&wlOut.getMonitorType, sym)
	for name, fn := range map[string]any{
		"gdk_monitor_get_manufacturer": &wlOut.getManufacturer,
		"gdk_monitor_get_model":        &wlOut.getModel,
		"gdk_monitor_get_width_mm":     &wlOut.getWidthMm,
		"gdk_monitor_get_height_mm":    &wlOut.getHeightMm,
	} {
		if sym, err := purego.Dlsym(gtkLib, name); err == nil {
			purego.RegisterFunc(fn, sym)
		}
	}
	outputAddr, err := purego.Dlsym(wlClient.lib, "wl_output_interface")
	if err != nil {
		return false
	}
	wlOut.iface = (*wlInterface)(cPointer(outputAddr))
	wlOut.registryEvents = [2]uintptr{newCallback(wlOutGlobal), newCallback(wlOutGlobalRemoved)}
	wlOut.outputEvents = [6]uintptr{
		newCallback(wlOutGeometry),
		newCallback(wlOutMode),
		newCallback(wlOutDone),
		newCallback(wlOutScale),
		newCallback(wlOutName),
		newCallback(wlOutDescription),
	}
	return true
}

type wlOutputServer struct {
	display, queue, registry uintptr
	outputs                  map[uint32]*wlOutputInfo
	byProxy                  map[uintptr]*wlOutputInfo
	pendingNew               bool
}

var (
	wlOutServer     *wlOutputServer
	wlOutChecked    bool
	wlOutRegistries = map[uintptr]*wlOutputServer{}
	wlOutByProxy    = map[uintptr]*wlOutputInfo{}
	wlOutDirty      bool
)

func ensureWaylandOutputServer() *wlOutputServer {
	gdk := gdkDisplayGetDefault()
	if gdk == 0 {
		return nil
	}
	if wlOutChecked {
		return wlOutServer
	}
	wlOutChecked = true
	if !bindWaylandOutput() || gTypeIsA(gdk, wlClient.getDisplayType()) == 0 {
		return nil
	}
	display := wlClient.getDisplay(gdk)
	if display == 0 {
		return nil
	}
	s := &wlOutputServer{
		display: display,
		outputs: map[uint32]*wlOutputInfo{},
		byProxy: map[uintptr]*wlOutputInfo{},
	}
	s.queue = wlClient.createQueue(s.display)
	if s.queue == 0 {
		return nil
	}
	s.registry = wlClient.marshal(s.display, 1, wlClient.registry, 1, 0, unsafe.SliceData([]uintptr{0}))
	if s.registry == 0 {
		wlClient.destroyQueue(s.queue)
		return nil
	}
	wlClient.setQueue(s.registry, s.queue)
	wlOutRegistries[s.registry] = s
	if wlClient.addListener(s.registry, &wlOut.registryEvents[0], 0) != 0 ||
		wlClient.roundtrip(s.display, s.queue) < 0 ||
		wlClient.roundtrip(s.display, s.queue) < 0 {
		s.close()
		return nil
	}
	s.pendingNew = false
	for _, o := range s.outputs {
		o.initialized = true
		o.changed = false
	}
	wlOutServer = s
	pollWaylandQueuesForHost()
	return s
}

func (s *wlOutputServer) close() {
	if s == nil {
		return
	}
	delete(wlOutRegistries, s.registry)
	for _, o := range s.outputs {
		delete(wlOutByProxy, o.proxy)
		destroyWaylandOutput(o)
	}
	if s.registry != 0 {
		wlClient.destroy(s.registry)
	}
	if s.queue != 0 {
		wlClient.destroyQueue(s.queue)
	}
}

func destroyWaylandOutput(o *wlOutputInfo) {
	if o == nil || o.proxy == 0 {
		return
	}
	if o.version >= 3 {
		// wl_output::release (opcode 0, WL_MARSHAL_FLAG_DESTROY = 1).
		wlClient.marshal(o.proxy, 0, nil, o.version, 1, nil)
	} else {
		wlClient.destroy(o.proxy)
	}
	o.proxy = 0
}

func wlOutGlobal(_, registry uintptr, name uint32, iface *byte, version uint32) {
	s := wlOutRegistries[registry]
	if s == nil || iface == nil || goString(uintptr(unsafe.Pointer(iface))) != "wl_output" {
		return
	}
	ver := min(version, wlOutputMaxVersion)
	if ver == 0 {
		return
	}
	args := []uintptr{uintptr(name), uintptr(unsafe.Pointer(wlOut.iface.name)), uintptr(ver), 0}
	proxy := wlClient.marshal(registry, 0, wlOut.iface, ver, 0, unsafe.SliceData(args))
	if proxy == 0 {
		return
	}
	wlClient.setQueue(proxy, s.queue)
	info := &wlOutputInfo{global: name, proxy: proxy, version: ver}
	s.outputs[name] = info
	s.byProxy[proxy] = info
	wlOutByProxy[proxy] = info
	if wlClient.addListener(proxy, &wlOut.outputEvents[0], 0) != 0 {
		delete(s.outputs, name)
		delete(s.byProxy, proxy)
		delete(wlOutByProxy, proxy)
		destroyWaylandOutput(info)
		return
	}
	s.pendingNew = true
}

func wlOutGlobalRemoved(_, registry uintptr, name uint32) {
	s := wlOutRegistries[registry]
	if s == nil {
		return
	}
	info, ok := s.outputs[name]
	if !ok {
		return
	}
	delete(s.outputs, name)
	delete(s.byProxy, info.proxy)
	delete(wlOutByProxy, info.proxy)
	destroyWaylandOutput(info)
	wlOutDirty = true
}

func wlOutGeometry(_, proxy uintptr, _, _, physW, physH, _ int32, makePtr, modelPtr *byte, _ int32) {
	o := wlOutByProxy[proxy]
	if o == nil {
		return
	}
	o.physW, o.physH = physW, physH
	if makePtr != nil {
		o.make = goString(uintptr(unsafe.Pointer(makePtr)))
	}
	if modelPtr != nil {
		o.model = goString(uintptr(unsafe.Pointer(modelPtr)))
	}
}

func wlOutMode(_, proxy uintptr, flags uint32, width, height, refresh int32) {
	o := wlOutByProxy[proxy]
	if o == nil {
		return
	}
	o.recordMode(flags, width, height, refresh)
	if o.initialized && o.version < 2 && o.changed {
		o.changed = false
		wlOutDirty = true
	}
}

func wlOutDone(_, proxy uintptr) {
	o := wlOutByProxy[proxy]
	if o == nil {
		return
	}
	if o.initialized && o.changed {
		o.changed = false
		wlOutDirty = true
	}
	o.initialized = true
}

func wlOutScale(_, _ uintptr, _ int32) {}

func wlOutName(_, proxy uintptr, namePtr *byte) {
	o := wlOutByProxy[proxy]
	if o == nil || namePtr == nil {
		return
	}
	o.name = goString(uintptr(unsafe.Pointer(namePtr)))
}

func wlOutDescription(_, _ uintptr, _ *byte) {}

// dispatchWaylandOutputs dispatches pending wl_output mode/hotplug events on
// the private queue and notifies windows when modes change.
func dispatchWaylandOutputs() {
	s := wlOutServer
	if s == nil {
		return
	}
	wlClient.dispatch(s.display, s.queue)
	if wlOutDirty {
		wlOutDirty = false
		displaysChangedCallback(0, 0, 0, 0)
	}
}

// queryWaylandMonitorMaxRefreshRate returns the highest exposed wl_output mode
// refresh rate at the output's current pixel resolution, falling back cleanly
// to fallback (or 0 when unknown).
func queryWaylandMonitorMaxRefreshRate(monitor uintptr, monitorCount int, fallback float64) float64 {
	best := max(0, fallback)
	s := ensureWaylandOutputServer()
	if s == nil || monitor == 0 || gTypeIsA(monitor, wlOut.getMonitorType()) == 0 {
		return best
	}
	wlClient.dispatch(s.display, s.queue)
	if s.pendingNew {
		s.pendingNew = false
		wlClient.roundtrip(s.display, s.queue)
		for _, o := range s.outputs {
			o.initialized = true
			o.changed = false
		}
	}
	var connector, makeName, modelName string
	if p := gdkMonitorGetConnector(monitor); p != 0 {
		connector = goString(p)
	}
	if wlOut.getManufacturer != nil {
		if p := wlOut.getManufacturer(monitor); p != 0 {
			makeName = goString(p)
		}
	}
	if wlOut.getModel != nil {
		if p := wlOut.getModel(monitor); p != 0 {
			modelName = goString(p)
		}
	}
	var physW, physH int32
	if wlOut.getWidthMm != nil {
		physW = wlOut.getWidthMm(monitor)
	}
	if wlOut.getHeightMm != nil {
		physH = wlOut.getHeightMm(monitor)
	}
	outputs := make([]*wlOutputInfo, 0, len(s.outputs))
	for _, o := range s.outputs {
		outputs = append(outputs, o)
	}
	matched := matchWaylandOutput(outputs, monitorCount, connector, makeName, modelName, physW, physH)
	return matched.maxRefreshRate(best)
}
