//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var (
	// bindDisplayMode loads CoreGraphics' display modes, reporting whether they loaded.
	bindDisplayMode = sync.OnceValue(ffi.LoadCoreGraphics)
)

// displayModeKey is a display at one pixel size, whose fastest mode displayModes keeps.
type displayModeKey struct {
	number        uint32
	width, height uintptr
}

var displayModes struct {
	sync.Mutex
	maximum map[displayModeKey]float64
}

func displayRates(screen objc.ID, number uint32) (rate, maximum float64) {
	// NSScreen's maximum is the selected mode's ceiling: 60 on a 120 Hz panel the user set to 60 Hz.
	if selector := sel("maximumFramesPerSecond"); ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), selector) {
		maximum = float64(max(0, ffi.GetInt(screen, selector)))
	}
	if bindDisplayMode() && number != 0 {
		if mode := ffi.CGDisplayCopyDisplayMode(number); mode != 0 {
			rate = ffi.CGDisplayModeGetRefreshRate(mode)
			maximum = max(maximum, fastestDisplayMode(displayModeKey{number, ffi.CGDisplayModeGetPixelWidth(mode), ffi.CGDisplayModeGetPixelHeight(mode)}))
			apple.Release(mode)
		}
	}
	if rate <= 0 {
		rate = maximum
	}
	return rate, max(rate, maximum)
}

// fastestDisplayMode returns the highest rate among key's display's modes at key's pixel size, as Windows reads the modes at the current resolution. The list includes the HiDPI modes, whose pixel size is the current mode's on a Retina panel.
func fastestDisplayMode(key displayModeKey) float64 {
	displayModes.Lock()
	defer displayModes.Unlock()
	if maximum, ok := displayModes.maximum[key]; ok {
		return maximum
	}
	options := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), ffi.GetIDOfBool(objc.ID(apple.Class("NSNumber")), sel("numberWithBool:"), true), apple.NSString("kCGDisplayShowDuplicateLowResolutionModes"))
	modes := ffi.CGDisplayCopyAllDisplayModes(key.number, uintptr(options))
	if modes == 0 {
		return 0
	}
	defer apple.Release(modes)
	maximum := 0.0
	list := objc.ID(modes)
	for i, count := uint(0), ffi.GetUint(list, sel("count")); i < count; i++ {
		mode := uintptr(ffi.GetIDOfUint(list, sel("objectAtIndex:"), i))
		if ffi.CGDisplayModeGetPixelWidth(mode) == key.width && ffi.CGDisplayModeGetPixelHeight(mode) == key.height {
			maximum = max(maximum, ffi.CGDisplayModeGetRefreshRate(mode))
		}
	}
	if displayModes.maximum == nil {
		displayModes.maximum = make(map[displayModeKey]float64)
	}
	displayModes.maximum[key] = maximum
	return maximum
}
