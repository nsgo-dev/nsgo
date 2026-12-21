//go:build darwin

package ffi

// MediaAccessibility's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type mediaAccessibilityCalls interface {
	//c0:fn symMACaptionAppearanceGetDisplayType
	MACaptionAppearanceGetDisplayType(domain int) int
	//c0:fn symMADimFlashingLightsEnabled
	optMADimFlashingLightsEnabled() bool
}

// HasMADimFlashingLightsEnabled reports whether MADimFlashingLightsEnabled exists, once LoadMediaAccessibility has run.
func HasMADimFlashingLightsEnabled() bool { return symMADimFlashingLightsEnabled != 0 }

// MADimFlashingLightsEnabled calls the function of that name, which only some systems have, as macOS 13.3 and iOS 16.4 have it: ask HasMADimFlashingLightsEnabled first.
func MADimFlashingLightsEnabled() bool {
	need(symMADimFlashingLightsEnabled, "MADimFlashingLightsEnabled")
	return optMADimFlashingLightsEnabled()
}

var (
	symMACaptionAppearanceGetDisplayType uintptr
	symMADimFlashingLightsEnabled        uintptr
)

func init() {
	mediaAccessibilityLib.bind(&symMACaptionAppearanceGetDisplayType, "MACaptionAppearanceGetDisplayType")
	mediaAccessibilityLib.bind(&symMADimFlashingLightsEnabled, "MADimFlashingLightsEnabled")
}
