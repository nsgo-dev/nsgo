//go:build !ios

package audiosession

// applySession does nothing outside iOS, whose systems play every app's audio together with no session to set.
func applySession(from, to Level) error { return nil }

// applyOutputRoute does nothing outside iOS.
func applyOutputRoute(applied Level, route OutputRoute) error { return nil }

// OtherAudioPlaying reports false outside iOS.
func OtherAudioPlaying() bool { return false }
