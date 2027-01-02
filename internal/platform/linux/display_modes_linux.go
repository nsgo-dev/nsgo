//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	mutterDisplayConfigName  = "org.gnome.Mutter.DisplayConfig"
	mutterDisplayConfigPath  = "/org/gnome/Mutter/DisplayConfig"
	mutterDisplayConfigIface = "org.gnome.Mutter.DisplayConfig"
	mutterDisplayTimeoutMs   = 500
	xrrConnected             = 0
)

type displayModeRates struct {
	byOutput    map[uint64]float64
	byConnector map[string]float64
}

var (
	cachedDisplayModesDisplay uintptr
	cachedDisplayModesValid   bool
	cachedDisplayModesVal     displayModeRates
)

// resetDisplayMaxRefreshRates drops the cached mode list when GDK reports any
// monitor addition, removal, geometry, scale, or refresh-rate change.
func resetDisplayMaxRefreshRates() {
	cachedDisplayModesValid = false
	cachedDisplayModesVal = displayModeRates{}
}

// displayMaxRefreshRates returns the panel maximum refresh rate per display for
// gdk, cached until the monitor list or a monitor property changes.
func displayMaxRefreshRates(gdk uintptr) displayModeRates {
	if gdk == 0 {
		return displayModeRates{}
	}
	if cachedDisplayModesValid && cachedDisplayModesDisplay == gdk {
		return cachedDisplayModesVal
	}
	rates := queryDisplayMaxRefreshRates(gdk)
	cachedDisplayModesDisplay = gdk
	cachedDisplayModesVal = rates
	cachedDisplayModesValid = true
	return rates
}

// monitorMaxRefreshRate resolves monitor's maximum refresh rate from rates,
// returning 0 when the compositor does not expose display modes.
func monitorMaxRefreshRate(gdk, monitor uintptr, connector string, activeRate float64, rates displayModeRates) float64 {
	var modeMax float64
	if monitor != 0 && len(rates.byOutput) > 0 && bindXRandR() && xrrAPI.monitorType != nil && xrrAPI.monitorOutput != nil && gTypeIsA(monitor, xrrAPI.monitorType()) != 0 {
		modeMax = rates.byOutput[xrrAPI.monitorOutput(monitor)]
	}
	if modeMax <= 0 && connector != "" {
		modeMax = rates.byConnector[connector]
	}
	return displayMaxRefreshRate(activeRate, modeMax)
}

func queryDisplayMaxRefreshRates(gdk uintptr) displayModeRates {
	if gdkX11DisplayType != nil && gTypeIsA(gdk, gdkX11DisplayType()) != 0 {
		return queryXRandRMaxRefreshRates(gdk)
	}
	if bindWaylandClient() && gTypeIsA(gdk, wlClient.getDisplayType()) != 0 {
		if waylandGlobalVersion(ProtoWlrOutputManager) >= MinVersionWlrOutputManager {
			if rates := queryWlrOutputMaxRefreshRates(gdk); len(rates.byConnector) > 0 {
				return rates
			}
		}
		if waylandGlobalVersion(ProtoKDEOutputDeviceV2) >= MinVersionKDEOutputDeviceV2 {
			if rates := queryKDEOutputMaxRefreshRates(gdk); len(rates.byConnector) > 0 {
				return rates
			}
		}
		if rates := queryMutterDisplayMaxRefreshRates(); len(rates.byConnector) > 0 {
			return rates
		}
	}
	return displayModeRates{}
}

// --- X11 / XWayland via libXrandr ---

// XRandR 1.2+ LP64 struct layouts matching <X11/extensions/Xrandr.h>.
type xrrScreenResources struct {
	timestamp       uint64
	configTimestamp uint64
	ncrtc           int32
	_               int32
	crtcs           uintptr
	noutput         int32
	_               int32
	outputs         uintptr
	nmode           int32
	_               int32
	modes           uintptr
}

type xrrModeInfo struct {
	id         uint64
	width      uint32
	height     uint32
	dotClock   uint64
	hSyncStart uint32
	hSyncEnd   uint32
	hTotal     uint32
	hSkew      uint32
	vSyncStart uint32
	vSyncEnd   uint32
	vTotal     uint32
	_          uint32
	name       uintptr
	nameLength uint32
	_          uint32
	modeFlags  uint64
}

type xrrOutputInfo struct {
	timestamp     uint64
	crtc          uint64
	name          uintptr
	nameLen       int32
	_             int32
	mmWidth       uint64
	mmHeight      uint64
	connection    uint16
	subpixelOrder uint16
	ncrtc         int32
	crtcs         uintptr
	nclone        int32
	_             int32
	clones        uintptr
	nmode         int32
	npreferred    int32
	modes         uintptr
}

type xrrCrtcInfo struct {
	timestamp uint64
	x         int32
	y         int32
	width     uint32
	height    uint32
	mode      uint64
	rotation  uint16
	_         uint16
	noutput   int32
	outputs   uintptr
	rotations uint16
	_         uint16
	npossible int32
	possible  uintptr
}

var xrrAPI struct {
	once          sync.Once
	ready         bool
	getXDisplay   func(uintptr) uintptr
	errorTrapPush func(uintptr)
	errorTrapPop  func(uintptr) int32
	monitorType   func() uintptr
	monitorOutput func(uintptr) uint64
	defaultRoot   func(uintptr) uintptr
	getResources  func(uintptr, uintptr) uintptr
	freeResources func(uintptr)
	getOutputInfo func(uintptr, uintptr, uint64) uintptr
	freeOutput    func(uintptr)
	getCrtcInfo   func(uintptr, uintptr, uint64) uintptr
	freeCrtc      func(uintptr)
}

func bindXRandR() bool {
	xrrAPI.once.Do(func() {
		for name, fn := range map[string]any{
			"gdk_x11_display_get_xdisplay":    &xrrAPI.getXDisplay,
			"gdk_x11_display_error_trap_push": &xrrAPI.errorTrapPush,
			"gdk_x11_display_error_trap_pop":  &xrrAPI.errorTrapPop,
		} {
			sym, err := purego.Dlsym(gtkLib, name)
			if err != nil {
				return
			}
			purego.RegisterFunc(fn, sym)
		}
		if symType, err := purego.Dlsym(gtkLib, "gdk_x11_monitor_get_type"); err == nil {
			if symOut, err := purego.Dlsym(gtkLib, "gdk_x11_monitor_get_output"); err == nil {
				purego.RegisterFunc(&xrrAPI.monitorType, symType)
				purego.RegisterFunc(&xrrAPI.monitorOutput, symOut)
			}
		}
		x11Lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			if x11Lib, err = purego.Dlopen("libX11.so", purego.RTLD_NOW|purego.RTLD_LOCAL); err != nil {
				return
			}
		}
		if sym, err := purego.Dlsym(x11Lib, "XDefaultRootWindow"); err != nil {
			return
		} else {
			purego.RegisterFunc(&xrrAPI.defaultRoot, sym)
		}
		xrrLib, err := purego.Dlopen("libXrandr.so.2", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			if xrrLib, err = purego.Dlopen("libXrandr.so", purego.RTLD_NOW|purego.RTLD_LOCAL); err != nil {
				return
			}
		}
		for name, fn := range map[string]any{
			"XRRGetScreenResourcesCurrent": &xrrAPI.getResources,
			"XRRFreeScreenResources":       &xrrAPI.freeResources,
			"XRRGetOutputInfo":             &xrrAPI.getOutputInfo,
			"XRRFreeOutputInfo":            &xrrAPI.freeOutput,
			"XRRGetCrtcInfo":               &xrrAPI.getCrtcInfo,
			"XRRFreeCrtcInfo":              &xrrAPI.freeCrtc,
		} {
			sym, err := purego.Dlsym(xrrLib, name)
			if err != nil {
				return
			}
			purego.RegisterFunc(fn, sym)
		}
		xrrAPI.ready = true
	})
	return xrrAPI.ready
}

func queryXRandRMaxRefreshRates(gdk uintptr) displayModeRates {
	if !bindXRandR() {
		return displayModeRates{}
	}
	xdisplay := xrrAPI.getXDisplay(gdk)
	if xdisplay == 0 {
		return displayModeRates{}
	}
	root := xrrAPI.defaultRoot(xdisplay)
	if root == 0 {
		return displayModeRates{}
	}
	xrrAPI.errorTrapPush(gdk)
	defer func() { _ = xrrAPI.errorTrapPop(gdk) }()

	resPtr := xrrAPI.getResources(xdisplay, root)
	if resPtr == 0 {
		return displayModeRates{}
	}
	defer xrrAPI.freeResources(resPtr)

	res := (*xrrScreenResources)(cPointer(resPtr))
	if res.nmode <= 0 || res.modes == 0 || res.noutput <= 0 || res.outputs == 0 {
		return displayModeRates{}
	}
	rawModes := unsafe.Slice((*xrrModeInfo)(cPointer(res.modes)), res.nmode)
	modesByID := make(map[uint64]displayMode, len(rawModes))
	for _, m := range rawModes {
		modesByID[m.id] = displayMode{
			width:     int32(m.width),
			height:    int32(m.height),
			refreshHz: xrandrModeRefreshHz(m.dotClock, m.hTotal, m.vTotal, m.modeFlags),
		}
	}

	rates := displayModeRates{
		byOutput:    make(map[uint64]float64, res.noutput),
		byConnector: make(map[string]float64, res.noutput),
	}
	outputs := unsafe.Slice((*uint64)(cPointer(res.outputs)), res.noutput)
	for _, outID := range outputs {
		outPtr := xrrAPI.getOutputInfo(xdisplay, resPtr, outID)
		if outPtr == 0 {
			continue
		}
		outInfo := (*xrrOutputInfo)(cPointer(outPtr))
		if outInfo.connection == xrrConnected && outInfo.crtc != 0 && outInfo.nmode > 0 && outInfo.modes != 0 {
			if crtcPtr := xrrAPI.getCrtcInfo(xdisplay, resPtr, outInfo.crtc); crtcPtr != 0 {
				crtc := (*xrrCrtcInfo)(cPointer(crtcPtr))
				if active, ok := modesByID[crtc.mode]; ok {
					ids := unsafe.Slice((*uint64)(cPointer(outInfo.modes)), outInfo.nmode)
					candidates := make([]displayMode, 0, len(ids))
					for _, mid := range ids {
						if m, ok := modesByID[mid]; ok {
							candidates = append(candidates, m)
						}
					}
					if maxHz := maxRefreshRateForModes(active, candidates); maxHz > 0 {
						rates.byOutput[outID] = maxHz
						if outInfo.name != 0 && outInfo.nameLen > 0 {
							name := string(unsafe.Slice((*byte)(cPointer(outInfo.name)), outInfo.nameLen))
							rates.byConnector[name] = maxHz
						}
					}
				}
				xrrAPI.freeCrtc(crtcPtr)
			}
		}
		xrrAPI.freeOutput(outPtr)
	}
	return rates
}

// --- Wayland wlroots via zwlr_output_manager_v1 (v1) ---

var wlrOutputProto struct {
	once       sync.Once
	ready      bool
	manager    *wlInterface
	head       *wlInterface
	mode       *wlInterface
	registryEv [2]uintptr
	managerEv  [3]uintptr
	headEv     [10]uintptr
	modeEv     [4]uintptr
}

type wlrOutputQuery struct {
	queue   uintptr
	manager uintptr
	done    bool
	heads   map[uintptr]*wlrOutputHead
	modes   map[uintptr]*wlrOutputMode
}

type wlrOutputHead struct {
	query       *wlrOutputQuery
	proxy       uintptr
	name        string
	currentMode uintptr
	modes       []uintptr
}

type wlrOutputMode struct {
	proxy      uintptr
	width      int32
	height     int32
	refreshMHz int32
}

var (
	wlrOutputRegistries = map[uintptr]*wlrOutputQuery{}
	wlrOutputManagers   = map[uintptr]*wlrOutputQuery{}
	wlrOutputHeads      = map[uintptr]*wlrOutputHead{}
	wlrOutputModes      = map[uintptr]*wlrOutputMode{}
)

func bindWlrOutputProto() bool {
	wlrOutputProto.once.Do(func() {
		if !bindWaylandClient() {
			return
		}
		wlrOutputProto.mode = newWLInterface("zwlr_output_mode_v1", 1,
			nil,
			[]wlMessage{
				newWLMessage("size", "ii", nil, nil),
				newWLMessage("refresh", "i", nil),
				newWLMessage("preferred", ""),
				newWLMessage("finished", ""),
			})
		wlrOutputProto.head = newWLInterface("zwlr_output_head_v1", 1,
			nil,
			[]wlMessage{
				newWLMessage("name", "s", nil),
				newWLMessage("description", "s", nil),
				newWLMessage("physical_size", "ii", nil, nil),
				newWLMessage("mode", "n", wlrOutputProto.mode),
				newWLMessage("enabled", "i", nil),
				newWLMessage("current_mode", "o", wlrOutputProto.mode),
				newWLMessage("position", "ii", nil, nil),
				newWLMessage("transform", "i", nil),
				newWLMessage("scale", "f", nil),
				newWLMessage("finished", ""),
			})
		wlrOutputProto.manager = newWLInterface("zwlr_output_manager_v1", 1,
			[]wlMessage{
				newWLMessage("create_configuration", "nu", nil, nil),
				newWLMessage("stop", ""),
			},
			[]wlMessage{
				newWLMessage("head", "n", wlrOutputProto.head),
				newWLMessage("done", "u", nil),
				newWLMessage("finished", ""),
			})
		wlrOutputProto.registryEv = [2]uintptr{newCallback(wlrOutRegistryGlobal), newCallback(wlrOutIgnoredU)}
		wlrOutputProto.managerEv = [3]uintptr{
			newCallback(wlrOutManagerHead),
			newCallback(wlrOutManagerDone),
			newCallback(wlrOutIgnored),
		}
		wlrOutputProto.headEv = [10]uintptr{
			newCallback(wlrOutHeadName),
			newCallback(wlrOutIgnoredS),
			newCallback(wlrOutIgnoredII),
			newCallback(wlrOutHeadMode),
			newCallback(wlrOutIgnoredI),
			newCallback(wlrOutHeadCurrentMode),
			newCallback(wlrOutIgnoredII),
			newCallback(wlrOutIgnoredI),
			newCallback(wlrOutIgnoredI),
			newCallback(wlrOutIgnored),
		}
		wlrOutputProto.modeEv = [4]uintptr{
			newCallback(wlrOutModeSize),
			newCallback(wlrOutModeRefresh),
			newCallback(wlrOutIgnored),
			newCallback(wlrOutIgnored),
		}
		wlrOutputProto.ready = true
	})
	return wlrOutputProto.ready
}

func wlrOutIgnored(_, _ uintptr)               {}
func wlrOutIgnoredU(_, _ uintptr, _ uint32)    {}
func wlrOutIgnoredI(_, _ uintptr, _ int32)     {}
func wlrOutIgnoredII(_, _ uintptr, _, _ int32) {}
func wlrOutIgnoredS(_, _ uintptr, _ *byte)     {}

func wlrOutRegistryGlobal(_, registry uintptr, name uint32, iface *byte, version uint32) {
	q := wlrOutputRegistries[registry]
	if q == nil || q.manager != 0 || iface == nil || goString(uintptr(unsafe.Pointer(iface))) != ProtoWlrOutputManager || version < MinVersionWlrOutputManager {
		return
	}
	args := []uintptr{uintptr(name), uintptr(unsafe.Pointer(wlrOutputProto.manager.name)), 1, 0}
	q.manager = wlClient.marshal(registry, 0, wlrOutputProto.manager, 1, 0, unsafe.SliceData(args))
	if q.manager == 0 {
		return
	}
	wlClient.setQueue(q.manager, q.queue)
	wlrOutputManagers[q.manager] = q
	wlClient.addListener(q.manager, &wlrOutputProto.managerEv[0], 0)
}

func wlrOutManagerHead(_, manager, head uintptr) {
	q := wlrOutputManagers[manager]
	if q == nil || head == 0 {
		return
	}
	h := &wlrOutputHead{query: q, proxy: head}
	q.heads[head] = h
	wlrOutputHeads[head] = h
	wlClient.addListener(head, &wlrOutputProto.headEv[0], 0)
}

func wlrOutManagerDone(_, manager uintptr, _ uint32) {
	if q := wlrOutputManagers[manager]; q != nil {
		q.done = true
	}
}

func wlrOutHeadName(_, head uintptr, name *byte) {
	if h := wlrOutputHeads[head]; h != nil && name != nil {
		h.name = goString(uintptr(unsafe.Pointer(name)))
	}
}

func wlrOutHeadMode(_, head, mode uintptr) {
	h := wlrOutputHeads[head]
	if h == nil || mode == 0 {
		return
	}
	m := &wlrOutputMode{proxy: mode}
	h.modes = append(h.modes, mode)
	h.query.modes[mode] = m
	wlrOutputModes[mode] = m
	wlClient.addListener(mode, &wlrOutputProto.modeEv[0], 0)
}

func wlrOutHeadCurrentMode(_, head, mode uintptr) {
	if h := wlrOutputHeads[head]; h != nil {
		h.currentMode = mode
	}
}

func wlrOutModeSize(_, mode uintptr, w, h int32) {
	if m := wlrOutputModes[mode]; m != nil {
		m.width, m.height = w, h
	}
}

func wlrOutModeRefresh(_, mode uintptr, mhz int32) {
	if m := wlrOutputModes[mode]; m != nil {
		m.refreshMHz = mhz
	}
}

func queryWlrOutputMaxRefreshRates(gdk uintptr) displayModeRates {
	if !bindWlrOutputProto() {
		return displayModeRates{}
	}
	display := wlClient.getDisplay(gdk)
	if display == 0 {
		return displayModeRates{}
	}
	queue := wlClient.createQueue(display)
	if queue == 0 {
		return displayModeRates{}
	}
	defer wlClient.destroyQueue(queue)

	registry := wlClient.marshal(display, 1, wlClient.registry, 1, 0, unsafe.SliceData([]uintptr{0}))
	if registry == 0 {
		return displayModeRates{}
	}
	wlClient.setQueue(registry, queue)

	q := &wlrOutputQuery{
		queue: queue,
		heads: map[uintptr]*wlrOutputHead{},
		modes: map[uintptr]*wlrOutputMode{},
	}
	wlrOutputRegistries[registry] = q
	defer func() {
		delete(wlrOutputRegistries, registry)
		if q.manager != 0 {
			delete(wlrOutputManagers, q.manager)
			wlClient.marshal(q.manager, 1, nil, 1, 0, nil) // stop
			wlClient.flush(display)
			wlClient.destroy(q.manager)
		}
		for proxy := range q.modes {
			delete(wlrOutputModes, proxy)
			wlClient.destroy(proxy)
		}
		for proxy := range q.heads {
			delete(wlrOutputHeads, proxy)
			wlClient.destroy(proxy)
		}
		wlClient.destroy(registry)
	}()

	if wlClient.addListener(registry, &wlrOutputProto.registryEv[0], 0) != 0 ||
		wlClient.roundtrip(display, queue) < 0 || q.manager == 0 ||
		wlClient.roundtrip(display, queue) < 0 {
		return displayModeRates{}
	}

	rates := displayModeRates{byConnector: make(map[string]float64, len(q.heads))}
	for _, h := range q.heads {
		if h.name == "" || h.currentMode == 0 {
			continue
		}
		cur := q.modes[h.currentMode]
		if cur == nil {
			continue
		}
		active := displayMode{width: cur.width, height: cur.height, refreshHz: float64(max(0, cur.refreshMHz)) / 1000}
		candidates := make([]displayMode, 0, len(h.modes))
		for _, mp := range h.modes {
			if m := q.modes[mp]; m != nil {
				candidates = append(candidates, displayMode{
					width:     m.width,
					height:    m.height,
					refreshHz: float64(max(0, m.refreshMHz)) / 1000,
				})
			}
		}
		if maxHz := maxRefreshRateForModes(active, candidates); maxHz > 0 {
			rates.byConnector[h.name] = maxHz
		}
	}
	return rates
}

// --- Wayland KDE Plasma / KWin via kde_output_device_v2 (pinned at v2) ---

var kdeOutputProto struct {
	once       sync.Once
	ready      bool
	device     *wlInterface
	mode       *wlInterface
	registryEv [2]uintptr
	deviceEv   [15]uintptr
	modeEv     [4]uintptr
}

type kdeOutputQuery struct {
	queue   uintptr
	devices map[uintptr]*kdeOutputDevice
	modes   map[uintptr]*wlrOutputMode
}

type kdeOutputDevice struct {
	query       *kdeOutputQuery
	proxy       uintptr
	name        string
	currentMode uintptr
	modes       []uintptr
}

var (
	kdeOutputRegistries = map[uintptr]*kdeOutputQuery{}
	kdeOutputDevices    = map[uintptr]*kdeOutputDevice{}
	kdeOutputModes      = map[uintptr]*wlrOutputMode{}
)

func bindKDEOutputProto() bool {
	kdeOutputProto.once.Do(func() {
		if !bindWaylandClient() {
			return
		}
		kdeOutputProto.mode = newWLInterface("kde_output_device_mode_v2", 2,
			nil,
			[]wlMessage{
				newWLMessage("size", "ii", nil, nil),
				newWLMessage("refresh", "i", nil),
				newWLMessage("preferred", ""),
				newWLMessage("removed", ""),
			})
		// Bind at version 2 so KWin sends only events 0..14 (including name).
		kdeOutputProto.device = newWLInterface("kde_output_device_v2", 2,
			nil,
			[]wlMessage{
				newWLMessage("geometry", "iiiiissi", nil, nil, nil, nil, nil, nil, nil, nil),
				newWLMessage("current_mode", "o", kdeOutputProto.mode),
				newWLMessage("mode", "n", kdeOutputProto.mode),
				newWLMessage("done", ""),
				newWLMessage("scale", "f", nil),
				newWLMessage("edid", "s", nil),
				newWLMessage("enabled", "i", nil),
				newWLMessage("uuid", "s", nil),
				newWLMessage("serial_number", "s", nil),
				newWLMessage("eisa_id", "s", nil),
				newWLMessage("capabilities", "u", nil),
				newWLMessage("overscan", "u", nil),
				newWLMessage("vrr_policy", "u", nil),
				newWLMessage("rgb_range", "u", nil),
				newWLMessage("name", "s", nil),
			})
		kdeOutputProto.registryEv = [2]uintptr{newCallback(kdeOutRegistryGlobal), newCallback(wlrOutIgnoredU)}
		kdeOutputProto.deviceEv = [15]uintptr{
			newCallback(kdeOutIgnoredGeometry),
			newCallback(kdeOutDeviceCurrentMode),
			newCallback(kdeOutDeviceMode),
			newCallback(wlrOutIgnored),
			newCallback(wlrOutIgnoredI),
			newCallback(wlrOutIgnoredS),
			newCallback(wlrOutIgnoredI),
			newCallback(wlrOutIgnoredS),
			newCallback(wlrOutIgnoredS),
			newCallback(wlrOutIgnoredS),
			newCallback(wlrOutIgnoredU),
			newCallback(wlrOutIgnoredU),
			newCallback(wlrOutIgnoredU),
			newCallback(wlrOutIgnoredU),
			newCallback(kdeOutDeviceName),
		}
		kdeOutputProto.modeEv = [4]uintptr{
			newCallback(kdeOutModeSize),
			newCallback(kdeOutModeRefresh),
			newCallback(wlrOutIgnored),
			newCallback(wlrOutIgnored),
		}
		kdeOutputProto.ready = true
	})
	return kdeOutputProto.ready
}

func kdeOutIgnoredGeometry(_, _ uintptr, _, _, _, _, _ int32, _, _ *byte, _ int32) {}

func kdeOutRegistryGlobal(_, registry uintptr, name uint32, iface *byte, version uint32) {
	q := kdeOutputRegistries[registry]
	if q == nil || iface == nil || goString(uintptr(unsafe.Pointer(iface))) != ProtoKDEOutputDeviceV2 || version < MinVersionKDEOutputDeviceV2 {
		return
	}
	args := []uintptr{uintptr(name), uintptr(unsafe.Pointer(kdeOutputProto.device.name)), uintptr(MinVersionKDEOutputDeviceV2), 0}
	devProxy := wlClient.marshal(registry, 0, kdeOutputProto.device, MinVersionKDEOutputDeviceV2, 0, unsafe.SliceData(args))
	if devProxy == 0 {
		return
	}
	wlClient.setQueue(devProxy, q.queue)
	d := &kdeOutputDevice{query: q, proxy: devProxy}
	q.devices[devProxy] = d
	kdeOutputDevices[devProxy] = d
	wlClient.addListener(devProxy, &kdeOutputProto.deviceEv[0], 0)
}

func kdeOutDeviceCurrentMode(_, dev, mode uintptr) {
	if d := kdeOutputDevices[dev]; d != nil {
		d.currentMode = mode
	}
}

func kdeOutDeviceMode(_, dev, mode uintptr) {
	d := kdeOutputDevices[dev]
	if d == nil || mode == 0 {
		return
	}
	m := &wlrOutputMode{proxy: mode}
	d.modes = append(d.modes, mode)
	d.query.modes[mode] = m
	kdeOutputModes[mode] = m
	wlClient.addListener(mode, &kdeOutputProto.modeEv[0], 0)
}

func kdeOutDeviceName(_, dev uintptr, name *byte) {
	if d := kdeOutputDevices[dev]; d != nil && name != nil {
		d.name = goString(uintptr(unsafe.Pointer(name)))
	}
}

func kdeOutModeSize(_, mode uintptr, w, h int32) {
	if m := kdeOutputModes[mode]; m != nil {
		m.width, m.height = w, h
	}
}

func kdeOutModeRefresh(_, mode uintptr, mhz int32) {
	if m := kdeOutputModes[mode]; m != nil {
		m.refreshMHz = mhz
	}
}

func queryKDEOutputMaxRefreshRates(gdk uintptr) displayModeRates {
	if !bindKDEOutputProto() {
		return displayModeRates{}
	}
	display := wlClient.getDisplay(gdk)
	if display == 0 {
		return displayModeRates{}
	}
	queue := wlClient.createQueue(display)
	if queue == 0 {
		return displayModeRates{}
	}
	defer wlClient.destroyQueue(queue)

	registry := wlClient.marshal(display, 1, wlClient.registry, 1, 0, unsafe.SliceData([]uintptr{0}))
	if registry == 0 {
		return displayModeRates{}
	}
	wlClient.setQueue(registry, queue)

	q := &kdeOutputQuery{
		queue:   queue,
		devices: map[uintptr]*kdeOutputDevice{},
		modes:   map[uintptr]*wlrOutputMode{},
	}
	kdeOutputRegistries[registry] = q
	defer func() {
		delete(kdeOutputRegistries, registry)
		for proxy := range q.modes {
			delete(kdeOutputModes, proxy)
			wlClient.destroy(proxy)
		}
		for proxy := range q.devices {
			delete(kdeOutputDevices, proxy)
			wlClient.destroy(proxy)
		}
		wlClient.destroy(registry)
	}()

	if wlClient.addListener(registry, &kdeOutputProto.registryEv[0], 0) != 0 ||
		wlClient.roundtrip(display, queue) < 0 || len(q.devices) == 0 ||
		wlClient.roundtrip(display, queue) < 0 {
		return displayModeRates{}
	}

	rates := displayModeRates{byConnector: make(map[string]float64, len(q.devices))}
	for _, d := range q.devices {
		if d.name == "" || d.currentMode == 0 {
			continue
		}
		cur := q.modes[d.currentMode]
		if cur == nil {
			continue
		}
		active := displayMode{width: cur.width, height: cur.height, refreshHz: float64(max(0, cur.refreshMHz)) / 1000}
		candidates := make([]displayMode, 0, len(d.modes))
		for _, mp := range d.modes {
			if m := q.modes[mp]; m != nil {
				candidates = append(candidates, displayMode{
					width:     m.width,
					height:    m.height,
					refreshHz: float64(max(0, m.refreshMHz)) / 1000,
				})
			}
		}
		if maxHz := maxRefreshRateForModes(active, candidates); maxHz > 0 {
			rates.byConnector[d.name] = maxHz
		}
	}
	return rates
}

// --- Wayland GNOME / Mutter via org.gnome.Mutter.DisplayConfig ---

var mutterDisplayAPI struct {
	once        sync.Once
	ready       bool
	getInt32    func(uintptr) int32
	getDouble   func(uintptr) float64
	getBool     func(uintptr) int32
	lookupValue func(uintptr, *byte, uintptr) uintptr
}

func bindMutterDisplayConfig() bool {
	mutterDisplayAPI.once.Do(func() {
		bindInputSources()
		if gDBusConnectionCallSync == nil || gVariantNChildren == nil || gVariantGetChildValue == nil || gVariantGetString == nil || gVariantGetTypeString == nil {
			return
		}
		for name, fn := range map[string]any{
			"g_variant_get_int32":    &mutterDisplayAPI.getInt32,
			"g_variant_get_double":   &mutterDisplayAPI.getDouble,
			"g_variant_get_boolean":  &mutterDisplayAPI.getBool,
			"g_variant_lookup_value": &mutterDisplayAPI.lookupValue,
		} {
			sym, err := purego.Dlsym(glibLib, name)
			if err != nil {
				return
			}
			purego.RegisterFunc(fn, sym)
		}
		mutterDisplayAPI.ready = true
	})
	return mutterDisplayAPI.ready
}

func queryMutterDisplayMaxRefreshRates() displayModeRates {
	if !bindMutterDisplayConfig() {
		return displayModeRates{}
	}
	bus := sessionBus()
	if bus == 0 || !hasNameOwner(bus, mutterDisplayConfigName) {
		return displayModeRates{}
	}
	var gerr uintptr
	reply := gDBusConnectionCallSync(bus,
		cstr(mutterDisplayConfigName), cstr(mutterDisplayConfigPath), cstr(mutterDisplayConfigIface),
		cstr("GetCurrentState"), 0, 0, 0, mutterDisplayTimeoutMs, 0, &gerr)
	if gerr != 0 {
		gErrorFree(gerr)
	}
	if reply == 0 {
		return displayModeRates{}
	}
	defer gVariantUnref(reply)

	if gVariantNChildren(reply) < 2 {
		return displayModeRates{}
	}
	monitors := gVariantGetChildValue(reply, 1)
	if monitors == 0 {
		return displayModeRates{}
	}
	defer gVariantUnref(monitors)

	count := gVariantNChildren(monitors)
	rates := displayModeRates{byConnector: make(map[string]float64, count)}
	for i := range count {
		mon := gVariantGetChildValue(monitors, i)
		if mon == 0 {
			continue
		}
		connector, maxHz := parseMutterMonitorModes(mon)
		gVariantUnref(mon)
		if connector != "" && maxHz > 0 {
			rates.byConnector[connector] = maxHz
		}
	}
	return rates
}

// parseMutterMonitorModes reads one entry of GetCurrentState's monitors array:
// ((connector, vendor, product, serial), [(id, w, h, rate, prefScale, scales, props)...], props).
func parseMutterMonitorModes(mon uintptr) (string, float64) {
	if gVariantNChildren(mon) < 2 {
		return "", 0
	}
	spec := gVariantGetChildValue(mon, 0)
	if spec == 0 {
		return "", 0
	}
	defer gVariantUnref(spec)
	if gVariantNChildren(spec) < 1 {
		return "", 0
	}
	connVar := gVariantGetChildValue(spec, 0)
	if connVar == 0 {
		return "", 0
	}
	connector := goString(gVariantGetString(connVar, 0))
	gVariantUnref(connVar)
	if connector == "" {
		return "", 0
	}

	modesVar := gVariantGetChildValue(mon, 1)
	if modesVar == 0 {
		return connector, 0
	}
	defer gVariantUnref(modesVar)

	n := gVariantNChildren(modesVar)
	modes := make([]displayMode, 0, n)
	var active displayMode
	for j := range n {
		entry := gVariantGetChildValue(modesVar, j)
		if entry == 0 {
			continue
		}
		if gVariantNChildren(entry) >= 7 {
			wVar := gVariantGetChildValue(entry, 1)
			hVar := gVariantGetChildValue(entry, 2)
			rVar := gVariantGetChildValue(entry, 3)
			pVar := gVariantGetChildValue(entry, 6)
			if wVar != 0 && hVar != 0 && rVar != 0 {
				m := displayMode{
					width:     mutterDisplayAPI.getInt32(wVar),
					height:    mutterDisplayAPI.getInt32(hVar),
					refreshHz: mutterDisplayAPI.getDouble(rVar),
				}
				modes = append(modes, m)
				if pVar != 0 {
					if cur := mutterDisplayAPI.lookupValue(pVar, cstr("is-current"), 0); cur != 0 {
						if goString(gVariantGetTypeString(cur)) == "b" && mutterDisplayAPI.getBool(cur) != 0 {
							active = m
						}
						gVariantUnref(cur)
					}
				}
			}
			gVariantUnrefNonZero(wVar)
			gVariantUnrefNonZero(hVar)
			gVariantUnrefNonZero(rVar)
			gVariantUnrefNonZero(pVar)
		}
		gVariantUnref(entry)
	}
	return connector, maxRefreshRateForModes(active, modes)
}
