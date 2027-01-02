package watchos

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBuildEnvironmentWatchOSCapabilities(t *testing.T) {
	// dark (1) | reduceMotion (2) | voiceOver (4) | contrast (8) | differentiateWithoutColor (16) | switchControl (32) | step +1 (129 << 8)
	flags := uint32(1 | 2 | 4 | 8 | 16 | 32 | (129 << 8))
	safe := driver.Edges{Top: 18, Bottom: 12}
	size := driver.Size{Width: 198, Height: 242}
	screen := watchDisplay{Bounds: driver.Bounds{Size: size}, Scale: 2}
	env := buildEnvironment(size, 2, screen, safe, flags, "en-US", false, driver.LocaleSettings{Region: "US"},
		driver.OSVersion{Major: 11, Minor: 2}, driver.LifecycleActive)

	if env.OS != driver.OSIOS || env.Idiom != driver.IdiomWatch || env.Simulated {
		t.Fatalf("identity = OS %q Idiom %v Simulated %v, want ios / IdiomWatch / false", env.OS, env.Idiom, env.Simulated)
	}
	if env.CanvasBackend != driver.CanvasBackendCoreGraphics {
		t.Errorf("CanvasBackend = %q, want %q", env.CanvasBackend, driver.CanvasBackendCoreGraphics)
	}
	if !env.Dark || !env.ReduceMotion || !env.ScreenReader || !env.IncreaseContrast || !env.DifferentiateWithoutColor || !env.SwitchControl {
		t.Errorf("traits = dark:%v reduce:%v reader:%v contrast:%v diffColor:%v switch:%v, want all true",
			env.Dark, env.ReduceMotion, env.ScreenReader, env.IncreaseContrast, env.DifferentiateWithoutColor, env.SwitchControl)
	}
	if env.Captions || env.MonoAudio || env.DimFlashingLights {
		t.Errorf("unsupported watchOS accessibility flags set: captions:%v mono:%v dimFlash:%v",
			env.Captions, env.MonoAudio, env.DimFlashingLights)
	}
	if math.Abs(float64(env.FontScale)-1.1) > 1e-5 {
		t.Errorf("FontScale = %v, want 1.1", env.FontScale)
	}
	if env.PixelRatio != 2 || env.SafeArea != safe || env.Locale != "en-US" {
		t.Errorf("display/locale = ratio:%v safe:%+v locale:%q", env.PixelRatio, env.SafeArea, env.Locale)
	}
	if !env.Speak {
		t.Errorf("watchOS Speak = false, want true")
	}
	if !env.ClipboardWriteResult {
		t.Errorf("watchOS ClipboardWriteResult = false, want true (it refuses every write, having no clipboard)")
	}
	// watchOS has no audio playback, speech recognition, camera, code scanner, WebKit, StoreKit/Apple sign-in bridge, scheduled notifications, or custom cursors.
	if env.Audio || env.Speech || env.Camera || env.ScanCode ||
		env.HasWebView || env.SignInWithApple || env.Purchases || env.ScheduledNotifications ||
		env.CustomCursor || env.HardwareKeyboard || env.ScreenColor || env.CanSendInput ||
		env.CanSetWindowLevel || env.CanPlaceWindows || env.CanSetWindowWorkspaces {
		t.Errorf("watchOS reported unsupported capabilities as true: %+v", env)
	}
}

// watchOS reports the current Apple Watch screen from WKInterfaceDevice's
// public screenBounds and screenScale, falling back to the SwiftUI surface
// size/scale when absent, and leaves refresh rates zero because watchOS
// exposes no public refresh-rate API.
func TestBuildEnvironmentWatchOSDisplay(t *testing.T) {
	bounds := driver.Bounds{Size: driver.Size{Width: 205, Height: 251}}
	env := buildEnvironment(driver.Size{Width: 198, Height: 242}, 2, watchDisplay{Bounds: bounds, Scale: 2},
		driver.Edges{}, 0, "en-US", false, driver.LocaleSettings{}, driver.OSVersion{Major: 11}, driver.LifecycleActive)
	want := driver.DisplayInfo{ID: "0", Frame: bounds, VisibleFrame: bounds, Scale: 2, Main: true}
	if env.DisplayID != "0" || len(env.Displays) != 1 || env.Displays[0] != want {
		t.Fatalf("WKInterfaceDevice display = ID %q %+v, want %q and %+v", env.DisplayID, env.Displays, "0", want)
	}
	if env.Displays[0].RefreshRate != 0 || env.Displays[0].MaxRefreshRate != 0 {
		t.Fatalf("watchOS fabricated refresh rates: %+v", env.Displays[0])
	}

	// Missing WKInterfaceDevice readings fall back to SwiftUI's surface size and scale.
	fallbackSize := driver.Size{Width: 198, Height: 242}
	fallbackBounds := driver.Bounds{Size: fallbackSize}
	env = buildEnvironment(fallbackSize, 2, watchDisplay{}, driver.Edges{}, 0, "en-US", false,
		driver.LocaleSettings{}, driver.OSVersion{Major: 11}, driver.LifecycleActive)
	wantFallback := driver.DisplayInfo{ID: "0", Frame: fallbackBounds, VisibleFrame: fallbackBounds, Scale: 2, Main: true}
	if env.DisplayID != "0" || len(env.Displays) != 1 || env.Displays[0] != wantFallback {
		t.Fatalf("fallback display = ID %q %+v, want %q and %+v", env.DisplayID, env.Displays, "0", wantFallback)
	}

	// Zero bounds on both WKInterfaceDevice and surface report no display.
	env = buildEnvironment(driver.Size{}, 2, watchDisplay{}, driver.Edges{}, 0, "en-US", false,
		driver.LocaleSettings{}, driver.OSVersion{Major: 11}, driver.LifecycleActive)
	if env.DisplayID != "" || env.Displays != nil {
		t.Fatalf("empty display = ID %q %+v, want empty", env.DisplayID, env.Displays)
	}
}

// watchOS has no system accent color a user picks, so the environment leaves it 0 and apps keep their own.
func TestBuildEnvironmentWatchOSHasNoAccent(t *testing.T) {
	env := buildEnvironment(driver.Size{Width: 198, Height: 242}, 2, watchDisplay{}, driver.Edges{}, 1, "en-US", false, driver.LocaleSettings{}, driver.OSVersion{Major: 11}, driver.LifecycleActive)
	if env.AccentColor != 0 {
		t.Fatalf("AccentColor = %#x, want 0", uint32(env.AccentColor))
	}
}
