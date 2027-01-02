package harmonyos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBuildEnvironmentHarmonyOSCapabilities(t *testing.T) {
	phone := buildEnvironment(driver.Environment{}, deviceData{
		Width: 420, Height: 912, SafeTop: 36, SafeBottom: 24,
		Dark: true, PixelRatio: 3, FontScale: 1, OSMajor: 6, OSMinor: 1,
	})
	if phone.OS != driver.OSAndroid || phone.Idiom != driver.IdiomPhone || phone.Simulated {
		t.Fatalf("phone identity = OS %q Idiom %v Simulated %v, want android / IdiomPhone / false",
			phone.OS, phone.Idiom, phone.Simulated)
	}
	if phone.OSVersion != (driver.OSVersion{}) {
		t.Fatalf("HarmonyOS phone OSVersion = %+v, want zero under OSAndroid", phone.OSVersion)
	}
	if phone.Locale != "zh-Hans" {
		t.Errorf("default Locale = %q, want zh-Hans", phone.Locale)
	}
	if phone.HeaderHeight != 44 {
		t.Errorf("HeaderHeight = %v, want 44", phone.HeaderHeight)
	}
	if !phone.HasWebView {
		t.Error("HarmonyOS: HasWebView = false, want true (ArkWeb hosts WebView)")
	}
	if phone.HasIsolatedWebDataStore || phone.WebViewCapabilities != (driver.WebViewCapabilities{FilterNavigation: true}) {
		t.Errorf("HarmonyOS: WebView caps = (isolated=%v, %+v), want (false, {FilterNavigation:true})",
			phone.HasIsolatedWebDataStore, phone.WebViewCapabilities)
	}
	if !phone.Camera {
		t.Error("HarmonyOS: Camera = false, want true")
	}
	if !phone.ClipboardWriteResult {
		t.Error("HarmonyOS: ClipboardWriteResult = false, want true")
	}
	if !phone.AccessibilityDocuments {
		t.Error("HarmonyOS: AccessibilityDocuments = false, want true")
	}
	if phone.CanvasBackend != driver.CanvasBackendCanvas2D {
		t.Errorf("HarmonyOS: CanvasBackend = %q, want %q (ArkUI's 2D context)", phone.CanvasBackend, driver.CanvasBackendCanvas2D)
	}
	if phone.Audio || phone.Speak || phone.Speech || phone.ScanCode ||
		phone.CustomCursor || phone.SignInWithApple || phone.Purchases ||
		phone.ScheduledNotifications || phone.CanSendInput {
		t.Errorf("HarmonyOS reported unsupported capabilities as true: %+v", phone)
	}

	tablet := buildEnvironment(driver.Environment{}, deviceData{
		Tablet: true, Language: "en-US", PixelRatio: 2,
	})
	if tablet.Idiom != driver.IdiomTablet || tablet.Locale != "en-US" {
		t.Errorf("tablet = Idiom %v Locale %q, want IdiomTablet / en-US", tablet.Idiom, tablet.Locale)
	}
}

// TestBuildEnvironmentDisplay checks that the display the host reports becomes the environment's only display, with its rates, and that a host which reports none leaves the display unknown.
func TestBuildEnvironmentDisplay(t *testing.T) {
	env := buildEnvironment(driver.Environment{}, deviceData{PixelRatio: 3,
		Display: &displayData{ID: 2, Width: 360, Height: 802, Main: false, RefreshRate: 90, MaxRefreshRate: 120}})
	frame := driver.Bounds{Size: driver.Size{Width: 360, Height: 802}}
	want := driver.DisplayInfo{ID: "2", Frame: frame, VisibleFrame: frame, Scale: 3, RefreshRate: 90, MaxRefreshRate: 120}
	if env.DisplayID != "2" || len(env.Displays) != 1 || env.Displays[0] != want {
		t.Fatalf("display = %q %+v, want 2 and %+v", env.DisplayID, env.Displays, want)
	}
	env = buildEnvironment(env, deviceData{PixelRatio: 3})
	if env.DisplayID != "" || env.Displays != nil {
		t.Fatalf("a host without a display left %q %+v", env.DisplayID, env.Displays)
	}
}

func TestBuildEnvironmentHarmonyOS5ReportsZeroOSVersion(t *testing.T) {
	prev := driver.Environment{OSVersion: driver.OSVersion{Major: 34, Minor: 0}}
	env := buildEnvironment(prev, deviceData{
		Width: 420, Height: 912, PixelRatio: 3,
		OS: "harmonyos", OSMajor: 5, OSMinor: 0,
	})
	if env.OS != driver.OSAndroid {
		t.Fatalf("OS = %q, want %q", env.OS, driver.OSAndroid)
	}
	if env.OSVersion != (driver.OSVersion{}) {
		t.Fatalf("OSVersion = %+v, want zero under OSAndroid for HarmonyOS 5", env.OSVersion)
	}
}

// TestBuildEnvironmentAccent checks that the theme's brand color the host reads becomes the accent, alpha included, and that a host which reports none leaves it 0.
func TestBuildEnvironmentAccent(t *testing.T) {
	for _, c := range []struct {
		accent int64
		want   driver.Color
	}{
		{0xff0a59f7, driver.RGB(0x0a59f7)},
		{0x800a59f7, 0x0a59f780},
		{-0xf5a609, driver.RGB(0x0a59f7)}, // a signed 0xff0a59f7
		{0, 0},
	} {
		env := buildEnvironment(driver.Environment{AccentColor: driver.RGB(0x123456)}, deviceData{Accent: c.accent})
		if env.AccentColor != c.want {
			t.Errorf("Accent %#x: AccentColor = %#08x, want %#08x", c.accent, uint32(env.AccentColor), uint32(c.want))
		}
	}
}
