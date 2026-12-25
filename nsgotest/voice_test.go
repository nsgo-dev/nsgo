package nsgotest_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/audio/voice"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestVoiceDuplexLifecycleAndCallbacks(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	if !voice.Supported(scope) {
		t.Fatal("expected voice.Supported to be true in headless nsgotest")
	}

	var captured [][]float32
	var interrupts []error
	var routeChanges []voice.RouteChange
	renderCalls := 0

	sess, err := voice.Open(scope, voice.Config{
		SampleRate:    48000,
		Channels:      1,
		FrameDuration: 20 * time.Millisecond,
		Route:         voice.RouteSpeaker,
		OnCapture: func(samples []float32) {
			captured = append(captured, slices.Clone(samples))
		},
		OnRender: func(buf []float32) int {
			renderCalls++
			if renderCalls == 1 {
				for i := range buf {
					buf[i] = 0.25
				}
				return len(buf)
			}
			// Partial write triggers zero-fill and underrun count.
			buf[0] = 0.5
			return 1
		},
		OnInterrupt: func(err error) {
			interrupts = append(interrupts, err)
		},
		OnRouteChange: func(rc voice.RouteChange) {
			routeChanges = append(routeChanges, rc)
		},
	})
	if err != nil {
		t.Fatalf("voice.Open: %v", err)
	}
	defer sess.Close()

	if !app.VoiceOpen() || app.VoiceActive() {
		t.Fatalf("after Open: open=%v active=%v, want true/false", app.VoiceOpen(), app.VoiceActive())
	}
	f := sess.Format()
	if f.SampleRate != 48000 || f.Channels != 1 || f.FrameSize != 960 {
		t.Fatalf("unexpected format: %+v", f)
	}
	if f.Processing != voice.Full3A() {
		t.Fatalf("expected Full3A processing, got %+v", f.Processing)
	}
	if app.VoiceOutputRoute() != voice.RouteSpeaker {
		t.Fatalf("route = %v, want speaker", app.VoiceOutputRoute())
	}

	if err := sess.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !app.VoiceActive() {
		t.Fatal("expected VoiceActive after Start")
	}

	// Capture + render while unmuted.
	app.EmitVoiceCapture([]float32{0.1, 0.2, 0.3, 0.4})
	if len(captured) != 1 || !slices.Equal(captured[0], []float32{0.1, 0.2, 0.3, 0.4}) {
		t.Fatalf("captured = %v, want [[0.1 0.2 0.3 0.4]]", captured)
	}

	out1 := app.PullVoiceRender(4)
	if !slices.Equal(out1, []float32{0.25, 0.25, 0.25, 0.25}) {
		t.Fatalf("render 1 = %v", out1)
	}
	out2 := app.PullVoiceRender(4)
	if !slices.Equal(out2, []float32{0.5, 0, 0, 0}) {
		t.Fatalf("render 2 (short write) = %v, want [0.5 0 0 0]", out2)
	}

	// Mute zeros capture while keeping playback running.
	sess.SetMuted(true)
	if !sess.Muted() || !app.VoiceMuted() {
		t.Fatal("expected muted state")
	}
	app.EmitVoiceCapture([]float32{0.9, -0.9})
	if len(captured) != 2 || !slices.Equal(captured[1], []float32{0, 0}) {
		t.Fatalf("muted capture = %v, want silence", captured[1])
	}

	stats := sess.Stats()
	if stats.CaptureFrames != 6 || stats.RenderFrames != 8 || stats.RenderUnderruns != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// Route control + route change events.
	if err := sess.SetOutputRoute(voice.RouteEarpiece); err != nil {
		t.Fatalf("SetOutputRoute: %v", err)
	}
	if app.VoiceOutputRoute() != voice.RouteEarpiece {
		t.Fatalf("route = %v, want earpiece", app.VoiceOutputRoute())
	}
	app.ChangeVoiceRoute(voice.RouteDeviceUnavailable)
	if !slices.Equal(routeChanges, []voice.RouteChange{voice.RouteDeviceUnavailable}) {
		t.Fatalf("routeChanges = %v", routeChanges)
	}

	// Interruption pauses the session and delivers OnInterrupt; Start resumes.
	app.InterruptVoice(nil)
	if app.VoiceActive() {
		t.Fatal("expected session paused after interruption")
	}
	if len(interrupts) != 1 || !errors.Is(interrupts[0], voice.ErrInterrupted) {
		t.Fatalf("interrupts = %v, want [ErrInterrupted]", interrupts)
	}
	if err := sess.Start(); err != nil {
		t.Fatalf("resume Start: %v", err)
	}
	if !app.VoiceActive() {
		t.Fatal("expected active after resume Start")
	}

	sess.Pause()
	if app.VoiceActive() || !app.VoiceOpen() {
		t.Fatalf("after Pause: open=%v active=%v", app.VoiceOpen(), app.VoiceActive())
	}

	sess.Close()
	if app.VoiceOpen() {
		t.Fatal("expected VoiceOpen false after Close")
	}
	if err := sess.Start(); !errors.Is(err, voice.ErrClosed) {
		t.Fatalf("Start after Close = %v, want ErrClosed", err)
	}
}

func TestVoice3AFallbackErrorsAndScopeCleanup(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	// Raw-duplex fallback platform (no OS 3A).
	app.SetVoiceProcessing(voice.Processing{})
	app.SetVoiceRouteSupported(false)
	app.SetVoiceDevices([]string{"mic-1"}, []string{"spk-1"})

	if _, err := voice.Open(scope, voice.Config{InputDevice: "missing"}); !errors.Is(err, voice.ErrNoDevice) {
		t.Fatalf("unknown input device = %v, want ErrNoDevice", err)
	}
	if _, err := voice.Open(scope, voice.Config{OutputDevice: "missing"}); !errors.Is(err, voice.ErrNoDevice) {
		t.Fatalf("unknown output device = %v, want ErrNoDevice", err)
	}

	sess, err := voice.Open(scope, voice.Config{InputDevice: "mic-1", OutputDevice: "spk-1"})
	if err != nil {
		t.Fatalf("Open raw duplex: %v", err)
	}
	if sess.Format().Processing.Any() {
		t.Fatalf("expected raw duplex (Processing.Any() == false), got %+v", sess.Format().Processing)
	}
	if err := sess.SetOutputRoute(voice.RouteSpeaker); !errors.Is(err, voice.ErrRouteUnsupported) {
		t.Fatalf("SetOutputRoute on desktop/web = %v, want ErrRouteUnsupported", err)
	}

	// Opening a second concurrent session fails with ErrBusy.
	if _, err := voice.Open(scope, voice.Config{}); !errors.Is(err, voice.ErrBusy) {
		t.Fatalf("second concurrent Open = %v, want ErrBusy", err)
	}
	sess.Close()

	// Permission denied.
	app.SetVoiceDenied(true)
	if _, err := voice.Open(scope, voice.Config{}); !errors.Is(err, voice.ErrDenied) {
		t.Fatalf("denied Open = %v, want ErrDenied", err)
	}
	app.SetVoiceDenied(false)

	// Custom open error.
	app.SetVoiceOpenError(voice.ErrNoUsageDescription)
	if _, err := voice.Open(scope, voice.Config{}); !errors.Is(err, voice.ErrNoUsageDescription) {
		t.Fatalf("custom error = %v, want ErrNoUsageDescription", err)
	}
	app.SetVoiceOpenError(nil)

	// Unsupported target.
	app.SetVoiceSupported(false)
	if voice.Supported(scope) {
		t.Fatal("expected Supported false")
	}
	if _, err := voice.Open(scope, voice.Config{}); !errors.Is(err, voice.ErrUnsupported) {
		t.Fatalf("unsupported Open = %v, want ErrUnsupported", err)
	}
	app.SetVoiceSupported(true)

	// Partial 3A disable via Config flags.
	app.SetVoiceProcessing(voice.Full3A())
	child := scope.Child()
	var lateInterrupt bool
	s2, err := voice.Open(child, voice.Config{
		DisableAutoGainControl: true,
		OnInterrupt:            func(error) { lateInterrupt = true },
	})
	if err != nil {
		t.Fatalf("Open on child scope: %v", err)
	}
	if want := (voice.Processing{EchoCancellation: true, NoiseSuppression: true, AutoGainControl: false}); s2.Format().Processing != want {
		t.Fatalf("processing = %+v, want %+v", s2.Format().Processing, want)
	}
	if err := s2.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// Disposing the child scope automatically closes the session and blocks late callbacks.
	child.Dispose()
	if app.VoiceOpen() {
		t.Fatal("expected child scope disposal to close voice session")
	}
	app.InterruptVoice(voice.ErrInterrupted)
	if lateInterrupt {
		t.Fatal("OnInterrupt must not fire after scope disposal")
	}
}
