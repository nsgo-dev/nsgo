package linux

import "math"

// XRandR mode flags from <X11/extensions/randr.h>.
const (
	xrrFlagInterlace  uint64 = 0x10
	xrrFlagDoubleScan uint64 = 0x20
)

// displayMode is one hardware display mode's pixel size and refresh rate in Hz.
type displayMode struct {
	width, height int32
	refreshHz     float64
}

// xrandrModeRefreshHz computes a mode's vertical refresh rate in Hz from its
// XRandR timings, matching xrandr's mode_refresh formula.
func xrandrModeRefreshHz(dotClock uint64, hTotal, vTotal uint32, modeFlags uint64) float64 {
	if dotClock == 0 || hTotal == 0 || vTotal == 0 {
		return 0
	}
	v := float64(vTotal)
	if modeFlags&xrrFlagDoubleScan != 0 {
		v *= 2
	}
	if modeFlags&xrrFlagInterlace != 0 {
		v /= 2
	}
	if v <= 0 {
		return 0
	}
	rate := float64(dotClock) / (float64(hTotal) * v)
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return 0
	}
	return rate
}

// maxRefreshRateForModes returns the highest refresh rate among modes at
// active's pixel resolution, matching macOS and Windows. Returns 0 when the
// active resolution is unknown or no mode with a positive rate matches.
func maxRefreshRateForModes(active displayMode, modes []displayMode) float64 {
	if active.width <= 0 || active.height <= 0 {
		return 0
	}
	var best float64
	for _, m := range modes {
		if m.width == active.width && m.height == active.height && m.refreshHz > best {
			best = m.refreshHz
		}
	}
	if best <= 0 {
		return 0
	}
	return max(best, active.refreshHz)
}

// displayMaxRefreshRate combines GDK's active refresh rate with the maximum
// rate read from the display server's mode list. When the compositor does not
// expose modes (modeMax <= 0), it returns 0 rather than synthesizing a fallback.
func displayMaxRefreshRate(activeRate, modeMax float64) float64 {
	if modeMax <= 0 || math.IsNaN(modeMax) || math.IsInf(modeMax, 0) {
		return 0
	}
	return max(activeRate, modeMax)
}
