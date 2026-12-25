package nsgotest

import (
	"math"
	"slices"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/audio/voice"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeVoiceSession struct {
	owner         *fakeVoice
	cfg           voice.Config
	fmt           voice.Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	mu              sync.Mutex
	active          bool
	closed          bool
	muted           bool
	route           voice.OutputRoute
	captureFrames   int64
	renderFrames    int64
	captureDrops    int64
	renderUnderruns int64
	latency         time.Duration
}

func (s *fakeVoiceSession) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return voice.ErrClosed
	}
	s.active = true
	return nil
}

func (s *fakeVoiceSession) Pause() {
	s.mu.Lock()
	s.active = false
	s.mu.Unlock()
}

func (s *fakeVoiceSession) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.active = false
	s.mu.Unlock()

	s.owner.mu.Lock()
	if s.owner.session == s {
		s.owner.session = nil
	}
	s.owner.mu.Unlock()
}

func (s *fakeVoiceSession) Format() voice.Format { return s.fmt }

func (s *fakeVoiceSession) SetMuted(muted bool) {
	s.mu.Lock()
	s.muted = muted
	s.mu.Unlock()
}

func (s *fakeVoiceSession) Muted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.muted
}

func (s *fakeVoiceSession) SetOutputRoute(route voice.OutputRoute) error {
	s.owner.mu.Lock()
	routeSupported := s.owner.routeSupported
	s.owner.mu.Unlock()
	if !routeSupported {
		return voice.ErrRouteUnsupported
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return voice.ErrClosed
	}
	s.route = route
	s.mu.Unlock()

	s.owner.mu.Lock()
	s.owner.route = route
	s.owner.mu.Unlock()
	return nil
}

func (s *fakeVoiceSession) Stats() voice.Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return voice.Stats{
		CaptureFrames:   s.captureFrames,
		RenderFrames:    s.renderFrames,
		CaptureDrops:    s.captureDrops,
		RenderUnderruns: s.renderUnderruns,
		Latency:         s.latency,
	}
}

type fakeVoice struct {
	mu             sync.Mutex
	supported      bool
	denied         bool
	openErr        error
	processing     voice.Processing
	routeSupported bool
	inputDevices   []string
	outputDevices  []string
	hasDeviceLists bool
	session        *fakeVoiceSession
	route          voice.OutputRoute
	hasConfig      bool
	lastConfig     voice.Config
}

func newFakeVoice() *fakeVoice {
	return &fakeVoice{
		supported:      true,
		processing:     voice.Full3A(),
		routeSupported: true,
	}
}

func (f *fakeVoice) host() *driver.VoiceTest[voice.Config, voice.Format, voice.Stats, voice.OutputRoute] {
	return &driver.VoiceTest[voice.Config, voice.Format, voice.Stats, voice.OutputRoute]{
		Supported: f.isSupported,
		Open:      f.open,
	}
}

func (f *fakeVoice) isSupported() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.supported
}

func (f *fakeVoice) open(cfg voice.Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (driver.VoiceSessionTest[voice.Format, voice.Stats, voice.OutputRoute], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.supported {
		return nil, voice.ErrUnsupported
	}
	if f.denied {
		return nil, voice.ErrDenied
	}
	if f.openErr != nil {
		return nil, f.openErr
	}
	if f.session != nil {
		return nil, voice.ErrBusy
	}
	if f.hasDeviceLists {
		if cfg.InputDevice != "" && !slices.Contains(f.inputDevices, cfg.InputDevice) {
			return nil, voice.ErrNoDevice
		}
		if cfg.OutputDevice != "" && !slices.Contains(f.outputDevices, cfg.OutputDevice) {
			return nil, voice.ErrNoDevice
		}
	}

	frameSize := max(64, int(math.Round(float64(cfg.SampleRate)*cfg.FrameDuration.Seconds())))
	actualProc := voice.Processing{
		EchoCancellation: f.processing.EchoCancellation && !cfg.DisableEchoCancellation,
		NoiseSuppression: f.processing.NoiseSuppression && !cfg.DisableNoiseSuppression,
		AutoGainControl:  f.processing.AutoGainControl && !cfg.DisableAutoGainControl,
	}
	s := &fakeVoiceSession{
		owner:         f,
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		route:         cfg.Route,
		latency:       cfg.FrameDuration,
		fmt: voice.Format{
			SampleRate: cfg.SampleRate,
			Channels:   cfg.Channels,
			FrameSize:  frameSize,
			Processing: actualProc,
			Backend:    "fake",
		},
	}
	f.session = s
	f.route = cfg.Route
	f.lastConfig = cfg
	f.hasConfig = true
	return s, nil
}

func (a *App) voiceRoot() *App {
	if a.owner != nil {
		return a.owner
	}
	return a
}

// SetVoiceSupported controls whether this app's fake voice backend reports
// support (true by default in headless tests). When false, voice.Supported
// returns false and voice.Open fails with voice.ErrUnsupported.
func (a *App) SetVoiceSupported(supported bool) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.supported = supported
	r.voice.mu.Unlock()
}

// SetVoiceDenied controls whether this app's fake voice backend refuses
// microphone access with voice.ErrDenied (false by default).
func (a *App) SetVoiceDenied(denied bool) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.denied = denied
	r.voice.mu.Unlock()
}

// SetVoiceOpenError configures a custom error returned by voice.Open (such as
// voice.ErrBusy, voice.ErrUnavailable, or voice.ErrNoUsageDescription).
func (a *App) SetVoiceOpenError(err error) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.openErr = err
	r.voice.mu.Unlock()
}

// SetVoiceProcessing configures which OS 3A processors the fake platform
// supports (voice.Full3A() by default). Pass voice.Processing{} to simulate a
// raw-duplex fallback platform without OS 3A.
func (a *App) SetVoiceProcessing(p voice.Processing) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.processing = p
	r.voice.mu.Unlock()
}

// SetVoiceRouteSupported controls whether Session.SetOutputRoute succeeds
// (true by default, simulating iOS/Android) or returns voice.ErrRouteUnsupported
// (simulating desktop/web).
func (a *App) SetVoiceRouteSupported(supported bool) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.routeSupported = supported
	r.voice.mu.Unlock()
}

// SetVoiceDevices sets the allowed input and output device IDs for voice.Open
// in this test app. Non-empty device IDs outside these lists fail with
// voice.ErrNoDevice.
func (a *App) SetVoiceDevices(inputs, outputs []string) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	r.voice.inputDevices = slices.Clone(inputs)
	r.voice.outputDevices = slices.Clone(outputs)
	r.voice.hasDeviceLists = true
	r.voice.mu.Unlock()
}

// VoiceOpen reports whether a voice.Session is currently open on this app.
func (a *App) VoiceOpen() bool {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed
}

// VoiceActive reports whether a voice.Session is open and currently started.
func (a *App) VoiceActive() bool {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active && !s.closed
}

// VoiceMuted reports the mute state of the active voice session.
func (a *App) VoiceMuted() bool {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return false
	}
	return s.Muted()
}

// VoiceOutputRoute returns the most recent output route configured on this app's voice session.
func (a *App) VoiceOutputRoute() core.AudioOutputRoute {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	defer r.voice.mu.Unlock()
	return r.voice.route
}

// VoiceConfig returns the normalized Config of the active or most recently opened voice session.
func (a *App) VoiceConfig() (voice.Config, bool) {
	r := a.voiceRoot()
	r.voice.mu.Lock()
	defer r.voice.mu.Unlock()
	return r.voice.lastConfig, r.voice.hasConfig
}

// EmitVoiceCapture delivers captured Float32 PCM samples to the started voice
// session's OnCapture callback (zeroing them when muted) and settles.
func (a *App) EmitVoiceCapture(samples []float32) {
	a.t.Helper()
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	active := s.active && !s.closed
	muted := s.muted
	ch := s.fmt.Channels
	onCapture := s.cfg.OnCapture
	s.mu.Unlock()
	if !active || ch <= 0 || len(samples) < ch {
		return
	}
	frames := len(samples) / ch
	buf := slices.Clone(samples[:frames*ch])
	if muted {
		clear(buf)
	}
	if onCapture != nil {
		onCapture(buf)
	}
	s.mu.Lock()
	s.captureFrames += int64(frames)
	s.mu.Unlock()
	a.Settle()
}

// PullVoiceRender pulls frames from the started voice session's OnRender
// callback (zero-filling any short write and counting underruns), settles, and
// returns the rendered interleaved Float32 samples.
func (a *App) PullVoiceRender(frames int) []float32 {
	a.t.Helper()
	if frames <= 0 {
		return nil
	}
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return nil
	}
	s.mu.Lock()
	active := s.active && !s.closed
	ch := s.fmt.Channels
	onRender := s.cfg.OnRender
	s.mu.Unlock()
	if !active || ch <= 0 {
		return nil
	}
	buf := make([]float32, frames*ch)
	var underrun int64
	if onRender != nil {
		written := min(max(onRender(buf), 0), frames)
		if written < frames {
			clear(buf[written*ch:])
			underrun = 1
		}
	}
	s.mu.Lock()
	s.renderFrames += int64(frames)
	s.renderUnderruns += underrun
	s.mu.Unlock()
	a.Settle()
	return buf
}

// InterruptVoice simulates a system audio interruption on this app's active
// voice session: pauses the session, posts OnInterrupt with err (defaulting to
// voice.ErrInterrupted), and settles.
func (a *App) InterruptVoice(err error) {
	a.t.Helper()
	if err == nil {
		err = voice.ErrInterrupted
	}
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	wasActive := s.active && !s.closed
	s.active = false
	cb := s.onInterrupt
	s.mu.Unlock()
	if wasActive && cb != nil {
		cb(err)
	}
	a.Settle()
}

// ChangeVoiceRoute simulates an audio route change on this app's open voice
// session, posting OnRouteChange and settling.
func (a *App) ChangeVoiceRoute(change core.AudioRouteChange) {
	a.t.Helper()
	r := a.voiceRoot()
	r.voice.mu.Lock()
	s := r.voice.session
	r.voice.mu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	closed := s.closed
	cb := s.onRouteChange
	s.mu.Unlock()
	if !closed && cb != nil {
		cb(driver.AudioRouteChange(change))
	}
	a.Settle()
}
