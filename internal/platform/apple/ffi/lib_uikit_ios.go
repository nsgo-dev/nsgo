//go:build ios

package ffi

import (
	"github.com/ebitengine/purego/objc"
	"unsafe"
)

// UIKit's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type uiKitCallsIos interface {
	//c0:fn symUIAccessibilityDarkerSystemColorsEnabled
	UIAccessibilityDarkerSystemColorsEnabled() bool
	//c0:fn symUIAccessibilityIsClosedCaptioningEnabled
	UIAccessibilityIsClosedCaptioningEnabled() bool
	//c0:fn symUIAccessibilityIsMonoAudioEnabled
	UIAccessibilityIsMonoAudioEnabled() bool
	//c0:fn symUIAccessibilityIsReduceMotionEnabled
	UIAccessibilityIsReduceMotionEnabled() bool
	//c0:fn symUIAccessibilityIsSwitchControlRunning
	UIAccessibilityIsSwitchControlRunning() bool
	//c0:fn symUIAccessibilityIsVoiceOverRunning
	UIAccessibilityIsVoiceOverRunning() bool
	//c0:fn symUIAccessibilityPostNotification
	UIAccessibilityPostNotification(notification uint32, argument objc.ID)
	//c0:fn symUIAccessibilityShouldDifferentiateWithoutColor
	UIAccessibilityShouldDifferentiateWithoutColor() bool
	//c0:fn symUIApplicationMain
	UIApplicationMain(argc int, argv unsafe.Pointer, principal uintptr, delegate uintptr) int
	//c0:fn symUIGraphicsGetCurrentContext
	UIGraphicsGetCurrentContext() uintptr
	//c0:fn symUIImageJPEGRepresentation
	UIImageJPEGRepresentation(image objc.ID, quality float64) objc.ID
	//c0:fn symUIImagePNGRepresentation
	UIImagePNGRepresentation(image objc.ID) objc.ID
}

// HasUIGraphicsGetCurrentContext reports whether UIGraphicsGetCurrentContext exists, once LoadUIKit has run.
func HasUIGraphicsGetCurrentContext() bool { return symUIGraphicsGetCurrentContext != 0 }

// HasUIImageJPEGRepresentation reports whether UIImageJPEGRepresentation exists, once LoadUIKit has run.
func HasUIImageJPEGRepresentation() bool { return symUIImageJPEGRepresentation != 0 }

// HasUIImagePNGRepresentation reports whether UIImagePNGRepresentation exists, once LoadUIKit has run.
func HasUIImagePNGRepresentation() bool { return symUIImagePNGRepresentation != 0 }

var (
	symUIAccessibilityDarkerSystemColorsEnabled       uintptr
	symUIAccessibilityIsClosedCaptioningEnabled       uintptr
	symUIAccessibilityIsMonoAudioEnabled              uintptr
	symUIAccessibilityIsReduceMotionEnabled           uintptr
	symUIAccessibilityIsSwitchControlRunning          uintptr
	symUIAccessibilityIsVoiceOverRunning              uintptr
	symUIAccessibilityPostNotification                uintptr
	symUIAccessibilityShouldDifferentiateWithoutColor uintptr
	symUIApplicationMain                              uintptr
	symUIGraphicsGetCurrentContext                    uintptr
	symUIImageJPEGRepresentation                      uintptr
	symUIImagePNGRepresentation                       uintptr
)

func init() {
	uiKitLib.bind(&symUIAccessibilityDarkerSystemColorsEnabled, "UIAccessibilityDarkerSystemColorsEnabled")
	uiKitLib.bind(&symUIAccessibilityIsClosedCaptioningEnabled, "UIAccessibilityIsClosedCaptioningEnabled")
	uiKitLib.bind(&symUIAccessibilityIsMonoAudioEnabled, "UIAccessibilityIsMonoAudioEnabled")
	uiKitLib.bind(&symUIAccessibilityIsReduceMotionEnabled, "UIAccessibilityIsReduceMotionEnabled")
	uiKitLib.bind(&symUIAccessibilityIsSwitchControlRunning, "UIAccessibilityIsSwitchControlRunning")
	uiKitLib.bind(&symUIAccessibilityIsVoiceOverRunning, "UIAccessibilityIsVoiceOverRunning")
	uiKitLib.bind(&symUIAccessibilityPostNotification, "UIAccessibilityPostNotification")
	uiKitLib.bind(&symUIAccessibilityShouldDifferentiateWithoutColor, "UIAccessibilityShouldDifferentiateWithoutColor")
	uiKitLib.bind(&symUIApplicationMain, "UIApplicationMain")
	uiKitLib.bind(&symUIGraphicsGetCurrentContext, "UIGraphicsGetCurrentContext")
	uiKitLib.bind(&symUIImageJPEGRepresentation, "UIImageJPEGRepresentation")
	uiKitLib.bind(&symUIImagePNGRepresentation, "UIImagePNGRepresentation")
}
