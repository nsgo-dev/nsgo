package watchos

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system so tests can verify the watchOS environment capability contract without the SwiftUI watchOS runtime.

// buildEnvironment constructs the watchOS Environment from the SwiftUI host's display traits and Apple's locale/version readings.
func buildEnvironment(size driver.Size, scale float64, safe driver.Edges, flags uint32, locale string, rtl bool, settings driver.LocaleSettings, version driver.OSVersion, lifecycle driver.Lifecycle, refreshRate float64, refreshEstimated bool) driver.Environment {
	steps := int(flags>>8) - 128
	displays, displayID := buildDisplay(size, scale, refreshRate, refreshEstimated)
	return driver.Environment{
		SafeArea:                  safe,
		Dark:                      flags&1 != 0,
		ReduceMotion:              flags&2 != 0,
		IncreaseContrast:          flags&8 != 0,
		ScreenReader:              flags&4 != 0,
		DifferentiateWithoutColor: flags&16 != 0,
		SwitchControl:             flags&32 != 0,
		FontScale:                 fontScale(steps),
		RTL:                       rtl,
		PixelRatio:                float32(scale),
		Displays:                  displays,
		DisplayID:                 displayID,
		Locale:                    locale,
		LocaleSettings:            settings,
		OS:                        driver.OSIOS,
		OSVersion:                 version,
		Idiom:                     driver.IdiomWatch,
		CanvasBackend:             driver.CanvasBackendCoreGraphics,
		Lifecycle:                 lifecycle,
		Speak:                     true,
		// watchOS has no clipboard, so it answers every write as refused.
		ClipboardWriteResult: true,
	}
}

// buildDisplay describes Apple Watch's single screen in points, matching iOS's
// DisplayInfo layout. watchOS exposes no public panel refresh-rate API, so
// RefreshRate comes from a short TimelineView(.animation) sample marked
// RefreshRateEstimated and MaxRefreshRate stays 0.
func buildDisplay(size driver.Size, scale, refreshRate float64, refreshEstimated bool) ([]driver.DisplayInfo, string) {
	if size.Width <= 0 || size.Height <= 0 {
		return nil, ""
	}
	if refreshRate < 0 {
		refreshRate = 0
	}
	bounds := driver.Bounds{Size: size}
	const id = "0"
	return []driver.DisplayInfo{{
		ID:                   id,
		Frame:                bounds,
		VisibleFrame:         bounds,
		Scale:                float32(scale),
		Main:                 true,
		RefreshRate:          refreshRate,
		RefreshRateEstimated: refreshEstimated && refreshRate > 0,
	}}, id
}

// fontScale is the text size multiplier steps from the default dynamic type size, as watchOS's body sizes grow.
func fontScale(steps int) float32 {
	return float32(math.Pow(1.1, float64(steps)))
}
