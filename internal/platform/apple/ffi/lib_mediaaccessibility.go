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
	MADimFlashingLightsEnabled() bool
}

// HasMACaptionAppearanceGetDisplayType reports whether MACaptionAppearanceGetDisplayType exists, once LoadMediaAccessibility has run.
func HasMACaptionAppearanceGetDisplayType() bool { return symMACaptionAppearanceGetDisplayType != 0 }

// HasMADimFlashingLightsEnabled reports whether MADimFlashingLightsEnabled exists, once LoadMediaAccessibility has run.
func HasMADimFlashingLightsEnabled() bool { return symMADimFlashingLightsEnabled != 0 }

var (
	symMACaptionAppearanceGetDisplayType uintptr
	symMADimFlashingLightsEnabled        uintptr
)

func init() {
	mediaAccessibilityLib.bind(&symMACaptionAppearanceGetDisplayType, "MACaptionAppearanceGetDisplayType")
	mediaAccessibilityLib.bind(&symMADimFlashingLightsEnabled, "MADimFlashingLightsEnabled")
}
