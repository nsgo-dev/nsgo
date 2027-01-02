package miniprogram

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A mini program runs on its device's OS without its native parts: the environment reports that OS as Simulated, so core mounts a stack page's Header, with Apple's keys on Apple's systems.
func TestDeviceOSIsSimulated(t *testing.T) {
	for _, tc := range []struct {
		os    string
		apple bool
	}{{"ios", true}, {"android", false}, {"macos", true}} {
		var env driver.Environment
		deviceOS(&env, tc.os)
		if env.OS != driver.OS(tc.os) || !env.Simulated || env.AppleKeyboard != tc.apple {
			t.Errorf("%s: OS %q, Simulated %v, AppleKeyboard %v", tc.os, env.OS, env.Simulated, env.AppleKeyboard)
		}
	}
}

// A host that cannot report the network leaves it out, and one that can replaces it.
func TestBuildEnvironmentNetwork(t *testing.T) {
	env := buildEnvironment(driver.Environment{}, deviceInfo{})
	if env.Network != nil {
		t.Fatalf("network without a report = %+v", env.Network)
	}
	reported := driver.Network{Online: true, Expensive: true}
	env = buildEnvironment(env, deviceInfo{Network: &reported})
	if env.Network == nil || *env.Network != reported {
		t.Fatalf("reported network = %+v", env.Network)
	}
}

func TestBuildEnvironmentCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name         string
		info         deviceInfo
		wantOS       driver.OS
		wantIdiom    driver.Idiom
		wantAppleKey bool
		wantCamera   bool
	}{
		{
			name:         "iOS phone with camera API",
			info:         deviceInfo{OS: "ios", OSVersion: "17.4.1", Language: "zh_CN", PixelRatio: 3, HasCameraAPI: true},
			wantOS:       driver.OSIOS,
			wantIdiom:    driver.IdiomPhone,
			wantAppleKey: true,
			wantCamera:   true,
		},
		{
			name:         "Android tablet with camera API",
			info:         deviceInfo{OS: "android", OSVersion: "14", Language: "en_US", PixelRatio: 2, Tablet: true, HasCameraAPI: true},
			wantOS:       driver.OSAndroid,
			wantIdiom:    driver.IdiomTablet,
			wantAppleKey: false,
			wantCamera:   true,
		},
		{
			name:         "iOS phone without camera API",
			info:         deviceInfo{OS: "ios", HasCameraAPI: false},
			wantOS:       driver.OSIOS,
			wantIdiom:    driver.IdiomPhone,
			wantAppleKey: true,
			wantCamera:   false,
		},
		{
			name:         "macOS desktop host",
			info:         deviceInfo{OS: "macos", OSVersion: "15.1", HasCameraAPI: true},
			wantOS:       driver.OSMacOS,
			wantIdiom:    driver.IdiomPhone,
			wantAppleKey: true,
			wantCamera:   false,
		},
		{
			name:         "Windows desktop host",
			info:         deviceInfo{OS: "windows", OSVersion: "11.0", HasCameraAPI: true},
			wantOS:       driver.OSWindows,
			wantIdiom:    driver.IdiomPhone,
			wantAppleKey: false,
			wantCamera:   false,
		},
	} {
		env := buildEnvironment(driver.Environment{}, tc.info)
		if env.OS != tc.wantOS || env.Idiom != tc.wantIdiom || !env.Simulated || env.AppleKeyboard != tc.wantAppleKey {
			t.Errorf("%s: identity = OS %q Idiom %v Simulated %v AppleKeyboard %v",
				tc.name, env.OS, env.Idiom, env.Simulated, env.AppleKeyboard)
		}
		if env.Camera != tc.wantCamera {
			t.Errorf("%s: Camera = %v, want %v", tc.name, env.Camera, tc.wantCamera)
		}
		if !env.ClipboardWriteResult {
			t.Errorf("%s: ClipboardWriteResult = false, want true", tc.name)
		}
		if env.CanvasBackend != driver.CanvasBackendCanvas2D {
			t.Errorf("%s: CanvasBackend = %q, want %q", tc.name, env.CanvasBackend, driver.CanvasBackendCanvas2D)
		}
		if env.Audio || env.Speak || env.Speech || env.ScanCode || env.HasWebView ||
			env.CustomCursor || env.SignInWithApple || env.Purchases || env.ScheduledNotifications {
			t.Errorf("%s: reported unsupported capabilities as true: %+v", tc.name, env)
		}
	}

	got := buildEnvironment(driver.Environment{}, deviceInfo{OS: "ios", OSVersion: "17.4.1", Language: "zh_CN"})
	if got.OSVersion != (driver.OSVersion{Major: 17, Minor: 4}) || got.Locale != "zh-CN" {
		t.Errorf("parsed version/locale = %v / %q, want 17.4 / zh-CN", got.OSVersion, got.Locale)
	}
}

// The bridge's secureRandom reaches the environment as WeakRandom's opposite, and core.Env.HasSecureRandom from there.
func TestBuildEnvironmentSecureRandom(t *testing.T) {
	for _, secure := range []bool{true, false} {
		env := buildEnvironment(driver.Environment{WeakRandom: secure}, deviceInfo{OS: "ios", SecureRandom: secure})
		if env.WeakRandom == secure {
			t.Errorf("SecureRandom %v: WeakRandom %v", secure, env.WeakRandom)
		}
	}
}

// A mini program's host reports no system accent color, so the environment leaves it 0 and apps keep their own.
func TestBuildEnvironmentHasNoAccent(t *testing.T) {
	if env := buildEnvironment(driver.Environment{}, deviceInfo{OS: "ios", PixelRatio: 3}); env.AccentColor != 0 {
		t.Fatalf("AccentColor = %#x, want 0", uint32(env.AccentColor))
	}
}

func TestBuildEnvironmentDisplayAndRefreshRate(t *testing.T) {
	// Mini program with full screen vs visible window area and no exposed refresh rate.
	env := buildEnvironment(driver.Environment{}, deviceInfo{
		OS:           "ios",
		Width:        390,
		Height:       756,
		ScreenWidth:  390,
		ScreenHeight: 844,
		PixelRatio:   3,
	})
	want := driver.DisplayInfo{
		ID:           "0",
		Frame:        driver.Bounds{Size: driver.Size{Width: 390, Height: 844}},
		VisibleFrame: driver.Bounds{Size: driver.Size{Width: 390, Height: 756}},
		Scale:        3,
		Main:         true,
	}
	if env.DisplayID != "0" || len(env.Displays) != 1 || env.Displays[0] != want {
		t.Fatalf("display = %+v (id %q), want [%+v] (id %q)", env.Displays, env.DisplayID, want, "0")
	}

	// Host reporting explicit refresh rate and panel maximum.
	env = buildEnvironment(driver.Environment{}, deviceInfo{
		OS:             "android",
		Width:          412,
		Height:         915,
		PixelRatio:     2.625,
		RefreshRate:    90,
		MaxRefreshRate: 120,
	})
	if len(env.Displays) != 1 || env.Displays[0].RefreshRate != 90 || env.Displays[0].MaxRefreshRate != 120 || env.Displays[0].RefreshRateEstimated {
		t.Fatalf("explicit rates = %+v", env.Displays)
	}
	if env.Displays[0].Frame != (driver.Bounds{Size: driver.Size{Width: 412, Height: 915}}) {
		t.Fatalf("fallback frame = %+v", env.Displays[0].Frame)
	}

	// Mini game with frame-callback estimated rate marks RefreshRateEstimated and keeps MaxRefreshRate 0.
	env = buildEnvironment(driver.Environment{}, deviceInfo{
		OS:                   "ios",
		Width:                390,
		Height:               844,
		PixelRatio:           3,
		RefreshRate:          60,
		RefreshRateEstimated: true,
	})
	if len(env.Displays) != 1 || env.Displays[0].RefreshRate != 60 || !env.Displays[0].RefreshRateEstimated || env.Displays[0].MaxRefreshRate != 0 {
		t.Fatalf("estimated rate = %+v", env.Displays)
	}

	// Missing screen dimensions report no display.
	env = buildEnvironment(driver.Environment{}, deviceInfo{OS: "ios", PixelRatio: 2})
	if len(env.Displays) != 0 || env.DisplayID != "" {
		t.Fatalf("zero-size display = %+v (id %q), want empty", env.Displays, env.DisplayID)
	}
}
