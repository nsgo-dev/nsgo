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
	env := buildEnvironment(size, 2, safe, flags, "en-US", false, driver.LocaleSettings{Region: "US"},
		driver.OSVersion{Major: 11, Minor: 2}, driver.LifecycleActive, 60, true)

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
	wantBounds := driver.Bounds{Size: size}
	wantDisplay := driver.DisplayInfo{
		ID: "0", Frame: wantBounds, VisibleFrame: wantBounds, Scale: 2, Main: true,
		RefreshRate: 60, RefreshRateEstimated: true,
	}
	if env.DisplayID != "0" || len(env.Displays) != 1 || env.Displays[0] != wantDisplay {
		t.Errorf("displays = %+v (id %q), want [%+v] (id %q)", env.Displays, env.DisplayID, wantDisplay, "0")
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

// watchOS has no system accent color a user picks, so the environment leaves it 0 and apps keep their own.
func TestBuildEnvironmentWatchOSHasNoAccent(t *testing.T) {
	env := buildEnvironment(driver.Size{Width: 198, Height: 242}, 2, driver.Edges{}, 1, "en-US", false, driver.LocaleSettings{}, driver.OSVersion{Major: 11}, driver.LifecycleActive, 0, false)
	if env.AccentColor != 0 {
		t.Fatalf("AccentColor = %#x, want 0", uint32(env.AccentColor))
	}
}

func TestBuildDisplayWatchOS(t *testing.T) {
	// Zero screen size reports no display.
	if ds, id := buildDisplay(driver.Size{}, 2, 60, true); len(ds) != 0 || id != "" {
		t.Fatalf("zero size = %+v, %q; want empty", ds, id)
	}
	// Before frame measurement finishes, RefreshRate is 0 and RefreshRateEstimated is false.
	ds, id := buildDisplay(driver.Size{Width: 205, Height: 251}, 2, 0, true)
	if id != "0" || len(ds) != 1 || ds[0].RefreshRate != 0 || ds[0].RefreshRateEstimated || ds[0].MaxRefreshRate != 0 {
		t.Fatalf("unmeasured display = %+v, %q", ds, id)
	}
	// Measured rate is marked estimated and leaves MaxRefreshRate 0.
	ds, id = buildDisplay(driver.Size{Width: 205, Height: 251}, 2, 60, true)
	if id != "0" || len(ds) != 1 || ds[0].RefreshRate != 60 || !ds[0].RefreshRateEstimated || ds[0].MaxRefreshRate != 0 {
		t.Fatalf("measured display = %+v, %q", ds, id)
	}
}
