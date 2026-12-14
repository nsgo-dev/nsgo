package driver

import (
	"sync"
)

// VoiceSessionTest is the handle returned by VoiceTest.Open for headless
// nsgotest runs, keeping audio/voice's public API free of test-only types.
type VoiceSessionTest[Format, Stats, Route any] interface {
	Start() error
	Pause()
	Close()
	Format() Format
	SetMuted(bool)
	Muted() bool
	SetOutputRoute(Route) error
	Stats() Stats
}

// VoiceTest holds per-root hooks for package audio/voice during headless
// nsgotest runs, keeping parallel tests isolated.
type VoiceTest[Config, Format, Stats, Route any] struct {
	Supported func() bool
	Open      func(cfg Config, onInterrupt func(error), onRouteChange func(AudioRouteChange)) (VoiceSessionTest[Format, Stats, Route], error)
}

var boundVoice sync.Map // map[any]any

// BindVoice binds a per-root synthetic voice host for nsgotest to key (a root
// *core.Scope) and returns a function that removes the binding.
func BindVoice[B any](key any, host B) func() {
	if key == nil {
		return func() {}
	}
	boundVoice.Store(key, host)
	return func() { boundVoice.Delete(key) }
}

// VoiceFor returns the voice host bound to key, or the zero value of B when
// none is bound.
func VoiceFor[B any](key any) B {
	var zero B
	if key == nil {
		return zero
	}
	v, ok := boundVoice.Load(key)
	if !ok {
		return zero
	}
	b, _ := v.(B)
	return b
}

// voiceBridge carries full-duplex voice control messages and binary PCM frames
// between package audio/voice and the Android Java runtime (VoiceSession.java)
// outside any single view.
var voiceBridge serviceBridge

// SendVoice sends package audio/voice's payload to the Android runtime once connected.
func SendVoice(msg []byte) {
	voiceBridge.commands.push(msg)
}

// ConnectVoice connects the Android runtime's sender for package audio/voice's messages.
// Passing nil disconnects the runtime.
func ConnectVoice(send func([]byte)) {
	voiceBridge.commands.set(send)
}

// VoiceConnected reports whether an Android voice runtime bridge is connected.
func VoiceConnected() bool {
	return voiceBridge.commands.connected()
}

// HearVoice registers package audio/voice's handler for reports and captured PCM frames
// from the Android runtime.
func HearVoice(fn func([]byte)) {
	voiceBridge.reports.set(fn)
}

// ReportVoice delivers a report or captured PCM frame from the Android runtime to audio/voice.
func ReportVoice(report []byte) {
	voiceBridge.reports.push(report)
}
