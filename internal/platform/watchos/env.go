package watchos

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system so tests can verify the watchOS environment capability contract without the SwiftUI watchOS runtime.

// watchDisplay holds the current Apple Watch screen bounds and scale read from
// WKInterfaceDevice.current() (screenBounds and screenScale). watchOS exposes
// no public display refresh-rate API, so refresh rates stay zero.
type watchDisplay struct {
	Bounds driver.Bounds
	Scale  float64
}

// buildDisplay builds the single watchOS DisplayInfo from WKInterfaceDevice's
// screen bounds and scale, falling back to the SwiftUI surface size and scale
// when WKInterfaceDevice reports none.
func buildDisplay(size driver.Size, scale float64, screen watchDisplay) (string, []driver.DisplayInfo) {
	frame := screen.Bounds
	if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
		frame = driver.Bounds{Size: size}
	}
	if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
		return "", nil
	}
	displayScale := screen.Scale
	if math.IsNaN(displayScale) || math.IsInf(displayScale, 0) || displayScale <= 0 {
		displayScale = scale
	}
	if math.IsNaN(displayScale) || math.IsInf(displayScale, 0) || displayScale < 0 {
		displayScale = 0
	}
	const id = "0"
	return id, []driver.DisplayInfo{{
		ID:           id,
		Frame:        frame,
		VisibleFrame: frame,
		Scale:        float32(displayScale),
		Main:         true,
	}}
}

// buildEnvironment constructs the watchOS Environment from the SwiftUI host's display traits and Apple's locale/version readings.
func buildEnvironment(size driver.Size, scale float64, screen watchDisplay, safe driver.Edges, flags uint32, locale string, rtl bool, settings driver.LocaleSettings, version driver.OSVersion, lifecycle driver.Lifecycle) driver.Environment {
	steps := int(flags>>8) - 128
	displayID, displays := buildDisplay(size, scale, screen)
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

// fontScale is the text size multiplier steps from the default dynamic type size, as watchOS's body sizes grow.
func fontScale(steps int) float32 {
	return float32(math.Pow(1.1, float64(steps)))
}
