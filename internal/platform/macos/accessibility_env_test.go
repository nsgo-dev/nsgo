//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestMacOSAccessibilityEnvironmentPreferences(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		ws := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
		wantDiff := ffi.GetBool(ws, sel("accessibilityDisplayShouldDifferentiateWithoutColor"))
		wantSwitch := ffi.GetBool(ws, sel("isSwitchControlEnabled"))
		wantCaptions := apple.CaptionsEnabled()
		wantDim := apple.DimFlashingLightsEnabled()

		s := &surface{}
		env := s.environment()
		if env.DifferentiateWithoutColor != wantDiff {
			t.Errorf("DifferentiateWithoutColor = %v, want %v", env.DifferentiateWithoutColor, wantDiff)
		}
		if env.SwitchControl != wantSwitch {
			t.Errorf("SwitchControl = %v, want %v", env.SwitchControl, wantSwitch)
		}
		if env.Captions != wantCaptions {
			t.Errorf("Captions = %v, want %v", env.Captions, wantCaptions)
		}
		if env.DimFlashingLights != wantDim {
			t.Errorf("DimFlashingLights = %v, want %v", env.DimFlashingLights, wantDim)
		}
		if env.MonoAudio {
			t.Errorf("MonoAudio = true on macOS, want false (no public API)")
		}
	})
}
