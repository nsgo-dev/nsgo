package linux

import "math"

// XRandR mode flags from <X11/extensions/randr.h>.
const (
	rrModeInterlace  uintptr = 0x10
	rrModeDoubleScan uintptr = 0x20
)

// Wayland wl_output::mode flags from wayland.xml.
const (
	wlOutputModeCurrent   uint32 = 1 << 0
	wlOutputModePreferred uint32 = 1 << 1
)

// xrrModeTiming holds the fields of XRRModeInfo needed to match resolutions
// and compute vertical refresh rates in Hz.
type xrrModeTiming struct {
	id       uintptr
	width    uint32
	height   uint32
	dotClock uintptr
	hTotal   uint32
	vTotal   uint32
	flags    uintptr
}

// xrrModeRefreshRate computes the vertical refresh rate in Hz for one XRandR
// mode, matching xrandr and GTK's millihertz rounding.
func xrrModeRefreshRate(dotClock uintptr, hTotal, vTotal uint32, flags uintptr) float64 {
	if dotClock == 0 || hTotal == 0 || vTotal == 0 {
		return 0
	}
	vt := float64(vTotal)
	if flags&rrModeDoubleScan != 0 {
		vt *= 2
	}
	if flags&rrModeInterlace != 0 {
		vt /= 2
	}
	if vt <= 0 {
		return 0
	}
	hz := float64(dotClock) / (float64(hTotal) * vt)
	if math.IsNaN(hz) || math.IsInf(hz, 0) || hz <= 0 {
		return 0
	}
	return math.Round(hz*1000) / 1000
}

// xrrOutputMaxRefreshRate returns the highest refresh rate in Hz among
// outputModes at activeMode's pixel dimensions, falling back cleanly to
// fallback (or 0 when unknown).
func xrrOutputMaxRefreshRate(activeMode uintptr, outputModes []uintptr, allModes []xrrModeTiming, fallback float64) float64 {
	best := max(0, fallback)
	if activeMode == 0 || len(allModes) == 0 {
		return best
	}
	byID := make(map[uintptr]xrrModeTiming, len(allModes))
	for _, m := range allModes {
		byID[m.id] = m
	}
	active, ok := byID[activeMode]
	if !ok || active.width == 0 || active.height == 0 {
		return best
	}
	best = max(best, xrrModeRefreshRate(active.dotClock, active.hTotal, active.vTotal, active.flags))
	for _, id := range outputModes {
		m, ok := byID[id]
		if !ok || m.width != active.width || m.height != active.height {
			continue
		}
		best = max(best, xrrModeRefreshRate(m.dotClock, m.hTotal, m.vTotal, m.flags))
	}
	return best
}

type wlOutputMode struct {
	width   int32
	height  int32
	refresh int32 // millihertz
	current bool
}

type wlOutputInfo struct {
	global         uint32
	proxy          uintptr
	version        uint32
	name           string
	make           string
	model          string
	physW, physH   int32
	modes          []wlOutputMode
	currentW       int32
	currentH       int32
	currentRefresh int32
	hasCurrent     bool
	initialized    bool
	changed        bool
}

func (o *wlOutputInfo) recordMode(flags uint32, width, height, refresh int32) {
	if width <= 0 || height <= 0 {
		return
	}
	isCurrent := flags&wlOutputModeCurrent != 0
	if isCurrent {
		for i := range o.modes {
			o.modes[i].current = false
		}
		if !o.hasCurrent || o.currentW != width || o.currentH != height || o.currentRefresh != refresh {
			o.changed = true
		}
		o.currentW = width
		o.currentH = height
		o.currentRefresh = refresh
		o.hasCurrent = true
	}
	for i := range o.modes {
		m := &o.modes[i]
		if m.width == width && m.height == height && m.refresh == refresh {
			m.current = isCurrent
			return
		}
	}
	o.modes = append(o.modes, wlOutputMode{width: width, height: height, refresh: refresh, current: isCurrent})
	o.changed = true
}

func (o *wlOutputInfo) maxRefreshRate(fallback float64) float64 {
	best := max(0, fallback)
	if o == nil || !o.hasCurrent {
		return best
	}
	for _, m := range o.modes {
		if m.width == o.currentW && m.height == o.currentH && m.refresh > 0 {
			best = max(best, float64(m.refresh)/1000)
		}
	}
	return best
}

// matchWaylandOutput locates the wl_output state corresponding to a GDK
// monitor. It prefers exact wl_output.name (v4+) connector matches, and falls
// back to a unique physical-identity match for compositors advertising
// wl_output below version 4.
func matchWaylandOutput(outputs []*wlOutputInfo, monitorCount int, connector, makeName, modelName string, physW, physH int32) *wlOutputInfo {
	if connector != "" {
		for _, o := range outputs {
			if o != nil && o.name == connector {
				return o
			}
		}
	}
	var unnamed []*wlOutputInfo
	for _, o := range outputs {
		if o != nil && o.name == "" {
			unnamed = append(unnamed, o)
		}
	}
	if len(unnamed) == 0 {
		return nil
	}
	if makeName != "" || modelName != "" || (physW > 0 && physH > 0) {
		var matched *wlOutputInfo
		matches := 0
		for _, o := range unnamed {
			if o.make == makeName && o.model == modelName && o.physW == physW && o.physH == physH {
				matched = o
				matches++
			}
		}
		if matches == 1 {
			return matched
		}
	}
	if len(outputs) == 1 && len(unnamed) == 1 && monitorCount == 1 {
		return unnamed[0]
	}
	return nil
}
