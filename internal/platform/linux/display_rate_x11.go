//go:build linux && !android

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// C ABI layouts from <X11/extensions/Xrandr.h>.
// XID, Time, RROutput, RRCrtc, RRMode, XRRModeFlags and unsigned long are
// pointer-sized on Linux (LP64 and ILP32); Connection, SubpixelOrder and
// Rotation are unsigned short.
type xrrScreenResources struct {
	timestamp       uintptr
	configTimestamp uintptr
	ncrtc           int32
	crtcs           *uintptr
	noutput         int32
	outputs         *uintptr
	nmode           int32
	modes           *xrrModeInfo
}

type xrrOutputInfo struct {
	timestamp     uintptr
	crtc          uintptr
	name          *byte
	nameLen       int32
	mmWidth       uintptr
	mmHeight      uintptr
	connection    uint16
	subpixelOrder uint16
	ncrtc         int32
	crtcs         *uintptr
	nclone        int32
	clones        *uintptr
	nmode         int32
	npreferred    int32
	modes         *uintptr
}

type xrrCrtcInfo struct {
	timestamp uintptr
	x, y      int32
	width     uint32
	height    uint32
	mode      uintptr
	rotation  uint16
	noutput   int32
	outputs   *uintptr
	rotations uint16
	npossible int32
	possible  *uintptr
}

type xrrModeInfo struct {
	id         uintptr
	width      uint32
	height     uint32
	dotClock   uintptr
	hSyncStart uint32
	hSyncEnd   uint32
	hTotal     uint32
	hSkew      uint32
	vSyncStart uint32
	vSyncEnd   uint32
	vTotal     uint32
	name       *byte
	nameLength uint32
	modeFlags  uintptr
}

var xrr struct {
	defaultRootWindow   func(display uintptr) uintptr
	queryExtension      func(display uintptr, eventBase, errorBase *int32) int32
	queryVersion        func(display uintptr, major, minor *int32) int32
	getResourcesCurrent func(display, window uintptr) *xrrScreenResources
	getResources        func(display, window uintptr) *xrrScreenResources
	freeResources       func(res *xrrScreenResources)
	getOutputInfo       func(display uintptr, res *xrrScreenResources, output uintptr) *xrrOutputInfo
	freeOutputInfo      func(info *xrrOutputInfo)
	getCrtcInfo         func(display uintptr, res *xrrScreenResources, crtc uintptr) *xrrCrtcInfo
	freeCrtcInfo        func(info *xrrCrtcInfo)

	getDisplayType  func() uintptr
	getXDisplay     func(uintptr) uintptr
	errorTrapPush   func(uintptr)
	errorTrapPop    func(uintptr) int32
	getMonitorType  func() uintptr
	getMonitorOutID func(uintptr) uintptr
}

var (
	bindXRandROnce sync.Once
	bindXRandRVal  bool
)

func bindXRandR() bool {
	bindXRandROnce.Do(func() {
		bindXRandRVal = loadXRandR()
	})
	return bindXRandRVal
}

func loadXRandR() bool {
	if gtkLib == 0 {
		return false
	}
	for name, fn := range map[string]any{
		"gdk_x11_display_get_type":        &xrr.getDisplayType,
		"gdk_x11_display_get_xdisplay":    &xrr.getXDisplay,
		"gdk_x11_display_error_trap_push": &xrr.errorTrapPush,
		"gdk_x11_display_error_trap_pop":  &xrr.errorTrapPop,
		"gdk_x11_monitor_get_type":        &xrr.getMonitorType,
		"gdk_x11_monitor_get_output":      &xrr.getMonitorOutID,
	} {
		sym, err := purego.Dlsym(gtkLib, name)
		if err != nil {
			return false
		}
		purego.RegisterFunc(fn, sym)
	}
	x11Lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	rootSym, err := purego.Dlsym(x11Lib, "XDefaultRootWindow")
	if err != nil {
		purego.Dlclose(x11Lib)
		return false
	}
	purego.RegisterFunc(&xrr.defaultRootWindow, rootSym)

	rrLib, err := purego.Dlopen("libXrandr.so.2", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	for name, fn := range map[string]any{
		"XRRQueryExtension":      &xrr.queryExtension,
		"XRRQueryVersion":        &xrr.queryVersion,
		"XRRGetScreenResources":  &xrr.getResources,
		"XRRFreeScreenResources": &xrr.freeResources,
		"XRRGetOutputInfo":       &xrr.getOutputInfo,
		"XRRFreeOutputInfo":      &xrr.freeOutputInfo,
		"XRRGetCrtcInfo":         &xrr.getCrtcInfo,
		"XRRFreeCrtcInfo":        &xrr.freeCrtcInfo,
	} {
		sym, err := purego.Dlsym(rrLib, name)
		if err != nil {
			return false
		}
		purego.RegisterFunc(fn, sym)
	}
	if sym, err := purego.Dlsym(rrLib, "XRRGetScreenResourcesCurrent"); err == nil {
		purego.RegisterFunc(&xrr.getResourcesCurrent, sym)
	}
	return true
}

type xrrSnapshot struct {
	gdkDisplay uintptr
	xdisplay   uintptr
	res        *xrrScreenResources
	modes      []xrrModeTiming
}

func beginXRRSnapshot(gdkDisplay uintptr) *xrrSnapshot {
	if gdkDisplay == 0 || !bindXRandR() || gTypeIsA(gdkDisplay, xrr.getDisplayType()) == 0 {
		return nil
	}
	xdisplay := xrr.getXDisplay(gdkDisplay)
	if xdisplay == 0 {
		return nil
	}
	xrr.errorTrapPush(gdkDisplay)
	defer xrr.errorTrapPop(gdkDisplay)

	var evBase, errBase, major, minor int32
	if xrr.queryExtension(xdisplay, &evBase, &errBase) == 0 ||
		xrr.queryVersion(xdisplay, &major, &minor) == 0 ||
		major < 1 || (major == 1 && minor < 2) {
		return nil
	}
	root := xrr.defaultRootWindow(xdisplay)
	if root == 0 {
		return nil
	}
	var res *xrrScreenResources
	if xrr.getResourcesCurrent != nil {
		res = xrr.getResourcesCurrent(xdisplay, root)
	} else {
		res = xrr.getResources(xdisplay, root)
	}
	if res == nil {
		return nil
	}
	var modes []xrrModeTiming
	if res.nmode > 0 && res.modes != nil {
		raw := unsafe.Slice(res.modes, res.nmode)
		modes = make([]xrrModeTiming, len(raw))
		for i, m := range raw {
			modes[i] = xrrModeTiming{
				id:       m.id,
				width:    m.width,
				height:   m.height,
				dotClock: m.dotClock,
				hTotal:   m.hTotal,
				vTotal:   m.vTotal,
				flags:    m.modeFlags,
			}
		}
	}
	return &xrrSnapshot{gdkDisplay: gdkDisplay, xdisplay: xdisplay, res: res, modes: modes}
}

func (s *xrrSnapshot) close() {
	if s == nil || s.res == nil {
		return
	}
	xrr.errorTrapPush(s.gdkDisplay)
	xrr.freeResources(s.res)
	xrr.errorTrapPop(s.gdkDisplay)
	s.res = nil
}

func (s *xrrSnapshot) maxRefreshRate(monitor uintptr, fallback float64) float64 {
	best := max(0, fallback)
	if s == nil || s.res == nil || monitor == 0 || gTypeIsA(monitor, xrr.getMonitorType()) == 0 {
		return best
	}
	output := xrr.getMonitorOutID(monitor)
	if output == 0 {
		return best
	}
	xrr.errorTrapPush(s.gdkDisplay)
	defer xrr.errorTrapPop(s.gdkDisplay)

	outInfo := xrr.getOutputInfo(s.xdisplay, s.res, output)
	if outInfo == nil {
		return best
	}
	defer xrr.freeOutputInfo(outInfo)
	if outInfo.crtc == 0 {
		return best
	}
	crtcInfo := xrr.getCrtcInfo(s.xdisplay, s.res, outInfo.crtc)
	if crtcInfo == nil {
		return best
	}
	defer xrr.freeCrtcInfo(crtcInfo)

	var outputModes []uintptr
	if outInfo.nmode > 0 && outInfo.modes != nil {
		outputModes = unsafe.Slice(outInfo.modes, outInfo.nmode)
	}
	return xrrOutputMaxRefreshRate(crtcInfo.mode, outputModes, s.modes, best)
}
