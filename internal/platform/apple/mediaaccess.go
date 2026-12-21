//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const (
	mediaAccessibilityPath = "/System/Library/Frameworks/MediaAccessibility.framework/MediaAccessibility"

	maCaptionDomainUser        = 1 // kMACaptionAppearanceDomainUser
	maCaptionDisplayTypeAlways = 2 // kMACaptionAppearanceDisplayTypeAlwaysOn
)

// CaptionsEnabled reports whether the user asked MediaAccessibility to always show captions or subtitles.
func CaptionsEnabled() bool {
	ffi.LoadMediaAccessibility()
	if !ffi.HasMACaptionAppearanceGetDisplayType() {
		return false
	}
	return ffi.MACaptionAppearanceGetDisplayType(maCaptionDomainUser) == maCaptionDisplayTypeAlways
}

// DimFlashingLightsEnabled reports whether the user asked MediaAccessibility to dim flashing or strobing lights (macOS 13.3+, iOS/tvOS 16.4+).
func DimFlashingLightsEnabled() bool {
	ffi.LoadMediaAccessibility()
	if !ffi.HasMADimFlashingLightsEnabled() {
		return false
	}
	return ffi.MADimFlashingLightsEnabled()
}

// ObserveMediaAccessibility calls changed on the main thread whenever MediaAccessibility reports caption or flashing-light preference changes, until the returned function stops it.
func ObserveMediaAccessibility(changed func()) func() {
	ffi.LoadMediaAccessibility()
	center := ffi.GetID(objc.ID(Class("NSNotificationCenter")), sel("defaultCenter"))
	refresh := func(objc.ID) { changed() }
	stopCaptions := Observe(center, Global(mediaAccessibilityPath, "kMACaptionAppearanceSettingsChangedNotification"), refresh)
	stopFlashing := Observe(center, Global(mediaAccessibilityPath, "kMADimFlashingLightsChangedNotification"), refresh)
	return func() {
		stopCaptions()
		stopFlashing()
	}
}
