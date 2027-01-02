package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// embeddedBackgroundAudio tracks an embedded NSGoView host's opt-in for
// continuing long audio players (audio.Player) while the app is in the
// background.
type embeddedBackgroundAudio struct {
	enabled bool
}

// set updates the host's opt-in and reports whether active players should be
// paused now (because the opt-in was turned off while already in the
// background) and whether enabling it lacks UIBackgroundModes "audio".
func (b *embeddedBackgroundAudio) set(enabled, declared bool, lifecycle driver.Lifecycle) (pauseNow, warnMissingMode bool) {
	if b.enabled == enabled {
		return false, false
	}
	b.enabled = enabled
	if enabled {
		return false, !declared
	}
	return lifecycle == driver.LifecycleBackground, false
}

// shouldPauseAudioOnBackground reports whether entering the background should
// pause audio.Player instances on a surface. Standalone surfaces and embedded
// views without both the host opt-in and UIBackgroundModes "audio" pause as
// before.
func shouldPauseAudioOnBackground(embedded, optedIn, declared bool) bool {
	return !(embedded && optedIn && declared)
}
