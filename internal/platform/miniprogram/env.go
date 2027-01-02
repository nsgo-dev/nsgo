package miniprogram

import (
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// deviceInfo is the plain-Go snapshot read from the mini program runtime's device bridge and API surface.
type deviceInfo struct {
	Width, Height             driver.Points
	ScreenWidth, ScreenHeight driver.Points
	RefreshRate               float64
	MaxRefreshRate            float64
	RefreshRateEstimated      bool
	SafeArea                  driver.Edges
	// MenuButton is the frame of the host's menu and close buttons over a mini game's screen, zero where the runtime reports none (a mini program's, or a host without getMenuButtonBoundingClientRect).
	MenuButton   driver.Bounds
	Dark         bool
	PixelRatio   float32
	FontScale    float32
	Language     string
	OS           string
	OSVersion    string
	Tablet       bool
	HasCameraAPI bool
	CanSpeak     bool
	DeviceModel  string
	// SecureRandom says the runtime seeded crypto.getRandomValues from the host's secure source (the bridge's secureRandom, random.js).
	SecureRandom bool
	// Pointer is the runtime's pointer precision, "coarse" for a mini game's touchscreen, "" where it says none.
	Pointer string
	// Audio says the host plays audio files (a mini game's createInnerAudioContext) and WebAudio that it has a WebAudioContext for sounds, their schedule and their playbacks. A mini program's runtime reports neither: its backend routes no audio.
	Audio, WebAudio bool
	// Network is the host's last reported connectivity, nil while it cannot say.
	Network *driver.Network
}

// deviceOS sets the OS the runtime reports, the device's, as a mini program has it: Simulated, as none of that OS's native parts are there, so the app's own views stand in for its system header and tab bar and a stack's pages show their Header; and Apple's keys on iOS and macOS, which Simulated alone would turn off.
func deviceOS(env *driver.Environment, os string) {
	env.OS = driver.OS(os)
	env.Simulated = true
	env.AppleKeyboard = env.OS == driver.OSIOS || env.OS == driver.OSMacOS
}

// buildEnvironment updates prev from the mini program runtime's device snapshot.
func buildEnvironment(env driver.Environment, d deviceInfo) driver.Environment {
	env.SafeArea = d.SafeArea
	env.MenuButton = d.MenuButton
	env.Dark = d.Dark
	env.PixelRatio = d.PixelRatio
	env.Displays, env.DisplayID = buildDisplay(d)
	env.FontScale = d.FontScale
	env.Locale = strings.ReplaceAll(d.Language, "_", "-")
	deviceOS(&env, d.OS)
	env.OSVersion = osVersion(d.OSVersion)
	env.DeviceModel = d.DeviceModel
	env.Network = d.Network
	// Canvases play on the host's CanvasRenderingContext2D (canvas2d.Player), a mini game's on a 2D canvas even when WebGL composites its screen.
	env.CanvasBackend = driver.CanvasBackendCanvas2D
	env.Idiom = driver.IdiomPhone
	if d.Tablet {
		env.Idiom = driver.IdiomTablet
	}
	// Mobile mini programs open the camera through chooseMedia / chooseImage (ItemTakePhoto); desktop mini program hosts do not.
	env.Camera = d.HasCameraAPI && (env.OS == driver.OSIOS || env.OS == driver.OSAndroid)
	// setClipboardData reports success and fail across WeChat, QQ, Douyin and Alipay (and fails cleanly if absent).
	env.ClipboardWriteResult = true
	env.Audio = d.Audio
	env.AudioSchedule = d.Audio && d.WebAudio
	env.AudioPlaybackControls = d.Audio && d.WebAudio
	env.Speak = d.CanSpeak
	env.Speech = false
	env.ScanCode = false
	env.HasWebView = false
	env.CustomCursor = false
	env.WeakRandom = !d.SecureRandom
	if d.Pointer == "coarse" {
		env.Pointer = driver.PointerCoarse
	}
	return env
}

// buildDisplay describes the host's single screen in logical points. Frame is
// the full screen (falling back to the window size) and VisibleFrame is the
// window size when positive.
func buildDisplay(d deviceInfo) ([]driver.DisplayInfo, string) {
	frameW, frameH := d.ScreenWidth, d.ScreenHeight
	if frameW <= 0 || frameH <= 0 {
		frameW, frameH = d.Width, d.Height
	}
	if frameW <= 0 || frameH <= 0 {
		return nil, ""
	}
	frame := driver.Bounds{Size: driver.Size{Width: frameW, Height: frameH}}
	visible := frame
	if d.Width > 0 && d.Height > 0 {
		visible = driver.Bounds{Size: driver.Size{Width: d.Width, Height: d.Height}}
	}
	rate := d.RefreshRate
	if rate < 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		rate = 0
	}
	maximum := d.MaxRefreshRate
	if maximum < 0 || math.IsNaN(maximum) || math.IsInf(maximum, 0) {
		maximum = 0
	}
	if maximum > 0 && maximum < rate {
		maximum = rate
	}
	const id = "0"
	return []driver.DisplayInfo{{
		ID:                   id,
		Frame:                frame,
		VisibleFrame:         visible,
		Scale:                d.PixelRatio,
		Main:                 true,
		RefreshRate:          rate,
		MaxRefreshRate:       maximum,
		RefreshRateEstimated: d.RefreshRateEstimated && rate > 0 && maximum == 0,
	}}, id
}

// osVersion reads "17.4.1" as 17.4.
func osVersion(v string) driver.OSVersion {
	var out driver.OSVersion
	parts := strings.SplitN(v, ".", 3)
	for i, p := range parts[:min(len(parts), 2)] {
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		if i == 0 {
			out.Major = n
		} else {
			out.Minor = n
		}
	}
	return out
}
