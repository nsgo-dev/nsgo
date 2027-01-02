package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestShouldPauseAudioOnBackground(t *testing.T) {
	for _, tc := range []struct {
		name     string
		embedded bool
		optedIn  bool
		declared bool
		want     bool
	}{
		{"standalone default", false, false, false, true},
		{"standalone with background audio mode", false, false, true, true},
		{"standalone never uses embedded opt-in", false, true, true, true},
		{"embedded default without mode", true, false, false, true},
		{"embedded default with mode", true, false, true, true},
		{"embedded opted in without UIBackgroundModes audio", true, true, false, true},
		{"embedded opted in with UIBackgroundModes audio", true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldPauseAudioOnBackground(tc.embedded, tc.optedIn, tc.declared); got != tc.want {
				t.Fatalf("shouldPauseAudioOnBackground(embedded=%v, optedIn=%v, declared=%v) = %v, want %v",
					tc.embedded, tc.optedIn, tc.declared, got, tc.want)
			}
		})
	}
}

func TestEmbeddedBackgroundAudioSet(t *testing.T) {
	var state embeddedBackgroundAudio
	if state.enabled {
		t.Fatal("default enabled = true, want false")
	}

	// Redundant disable is a no-op even in background.
	if pauseNow, warn := state.set(false, false, driver.LifecycleBackground); pauseNow || warn {
		t.Fatalf("redundant false: got pauseNow=%v warn=%v, want false, false", pauseNow, warn)
	}

	// Enabling without UIBackgroundModes "audio" warns once.
	if pauseNow, warn := state.set(true, false, driver.LifecycleActive); pauseNow || !warn || !state.enabled {
		t.Fatalf("enable without mode: got pauseNow=%v warn=%v enabled=%v, want false, true, true", pauseNow, warn, state.enabled)
	}
	if pauseNow, warn := state.set(true, false, driver.LifecycleActive); pauseNow || warn {
		t.Fatalf("redundant enable: got pauseNow=%v warn=%v, want false, false", pauseNow, warn)
	}

	// Disabling in the foreground does not pause immediately.
	if pauseNow, warn := state.set(false, true, driver.LifecycleActive); pauseNow || warn || state.enabled {
		t.Fatalf("disable in foreground: got pauseNow=%v warn=%v enabled=%v, want false, false, false", pauseNow, warn, state.enabled)
	}

	// Enabling with UIBackgroundModes "audio" produces no warning.
	if pauseNow, warn := state.set(true, true, driver.LifecycleActive); pauseNow || warn || !state.enabled {
		t.Fatalf("enable with mode: got pauseNow=%v warn=%v enabled=%v, want false, false, true", pauseNow, warn, state.enabled)
	}

	// Disabling while already in the background pauses active players immediately.
	if pauseNow, warn := state.set(false, true, driver.LifecycleBackground); !pauseNow || warn || state.enabled {
		t.Fatalf("disable in background: got pauseNow=%v warn=%v enabled=%v, want true, false, false", pauseNow, warn, state.enabled)
	}
}
