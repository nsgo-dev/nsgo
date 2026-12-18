//go:build (android || nsgoandroidhost) && !nsgotui

package voice

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// Wire tags over EXT_VOICE (Go -> Java) and VOICE_REPORT (Java -> Go).
	androidVoiceTagControl = 0x00 // [0x00][utf8 json]
	androidVoiceTagCapture = 0x01 // Java -> Go: [0x01][id:8 BE][frames:4 BE][f32le...]
	androidVoiceTagRender  = 0x02 // Go -> Java: [0x02][id:8 BE][frames:4 BE][f32le...]

	androidCaptureQueueCap = 16 // bounded ~320 ms at 20 ms frames; head-drop oldest on overflow
)

type androidVoiceCmd struct {
	Op           string `json:"op"`
	ID           uint64 `json:"id"`
	Req          uint64 `json:"req,omitempty"`
	Rate         int    `json:"rate,omitempty"`
	Channels     int    `json:"channels,omitempty"`
	FrameSize    int    `json:"frameSize,omitempty"`
	InputDevice  string `json:"inputDevice,omitempty"`
	OutputDevice string `json:"outputDevice,omitempty"`
	Route        int    `json:"route,omitempty"`
	AEC          bool   `json:"aec,omitempty"`
	NS           bool   `json:"ns,omitempty"`
	AGC          bool   `json:"agc,omitempty"`
	Muted        bool   `json:"muted,omitempty"`
}

type androidVoiceReport struct {
	Type      string `json:"type"`
	ID        uint64 `json:"id"`
	Req       uint64 `json:"req"`
	Rate      int    `json:"rate"`
	Channels  int    `json:"channels"`
	FrameSize int    `json:"frameSize"`
	AEC       bool   `json:"aec"`
	NS        bool   `json:"ns"`
	AGC       bool   `json:"agc"`
	LatencyMs int    `json:"latencyMs"`
	Change    int    `json:"change"`
	Error     string `json:"error"`
	Detail    string `json:"detail"`
}

var androidVoiceHub struct {
	once     sync.Once
	mu       sync.Mutex
	nextID   uint64
	nextReq  uint64
	sessions map[uint64]*androidVoiceSession
}

func listenAndroidVoice() {
	androidVoiceHub.once.Do(func() {
		androidVoiceHub.sessions = map[uint64]*androidVoiceSession{}
		driver.HearVoice(handleAndroidVoiceReport)
	})
}

func sendAndroidVoiceJSON(cmd androidVoiceCmd) {
	data, err := json.Marshal(cmd)
	if err != nil {
		return
	}
	payload := make([]byte, 1+len(data))
	payload[0] = androidVoiceTagControl
	copy(payload[1:], data)
	driver.SendVoice(payload)
}

func sendAndroidVoiceRender(id uint64, frames int, samples []float32) {
	n := len(samples)
	payload := make([]byte, 1+8+4+n*4)
	payload[0] = androidVoiceTagRender
	binary.BigEndian.PutUint64(payload[1:9], id)
	binary.BigEndian.PutUint32(payload[9:13], uint32(frames))
	encodeFloat32LE(payload[13:], samples)
	driver.SendVoice(payload)
}

func mapAndroidError(code, detail string) error {
	if code == "" {
		return nil
	}
	var base error
	switch code {
	case "denied":
		base = ErrDenied
	case "busy":
		base = ErrBusy
	case "nodevice":
		base = ErrNoDevice
	case "unsupported":
		base = ErrUnsupported
	case "route_unsupported":
		base = ErrRouteUnsupported
	case "interrupted":
		base = ErrInterrupted
	default:
		base = ErrUnavailable
	}
	if detail != "" {
		return fmt.Errorf("%w: %s", base, detail)
	}
	return base
}

func handleAndroidVoiceReport(payload []byte) {
	if len(payload) == 0 {
		return
	}
	if payload[0] == androidVoiceTagCapture {
		if len(payload) < 13 {
			return
		}
		id := binary.BigEndian.Uint64(payload[1:9])
		frames := int(binary.BigEndian.Uint32(payload[9:13]))
		raw := payload[13:]
		androidVoiceHub.mu.Lock()
		s := androidVoiceHub.sessions[id]
		androidVoiceHub.mu.Unlock()
		if s == nil || !s.active.Load() {
			return
		}
		pcm := make([]float32, len(raw)/4)
		decodeFloat32LE(pcm, raw)
		s.enqueueCapture(frames, pcm)
		return
	}
	data := payload
	if payload[0] == androidVoiceTagControl {
		data = payload[1:]
	}
	var rep androidVoiceReport
	if err := json.Unmarshal(data, &rep); err != nil {
		return
	}
	androidVoiceHub.mu.Lock()
	s := androidVoiceHub.sessions[rep.ID]
	androidVoiceHub.mu.Unlock()
	if s == nil {
		return
	}
	switch rep.Type {
	case "opened":
		select {
		case s.openCh <- rep:
		default:
		}
	case "started":
		select {
		case s.startCh <- rep:
		default:
		}
	case "route_reply":
		s.replyRoute(rep.Req, mapAndroidError(rep.Error, rep.Detail))
	case "interrupted":
		wasActive := s.active.Swap(false)
		if wasActive && s.onInterrupt != nil {
			go s.onInterrupt(mapAndroidError(rep.Error, rep.Detail))
		}
	case "route_changed":
		if s.onRouteChange != nil {
			ch := driver.AudioRouteNewDevice
			if rep.Change == int(driver.AudioRouteDeviceUnavailable) {
				ch = driver.AudioRouteDeviceUnavailable
			}
			go s.onRouteChange(ch)
		}
	}
}

func platformSupported() bool {
	return driver.VoiceConnected()
}

type androidCapturePacket struct {
	frames  int
	samples []float32
}

type androidVoiceSession struct {
	id            uint64
	cfg           Config
	fmt           Format
	onInterrupt   func(error)
	onRouteChange func(driver.AudioRouteChange)

	openCh  chan androidVoiceReport
	startCh chan androidVoiceReport

	mu       sync.Mutex
	closed   bool
	routeReq map[uint64]chan error
	active   atomic.Bool
	muted    atomic.Bool

	capQueue chan androidCapturePacket
	stopCh   chan struct{}
	done     chan struct{}
	stats    voiceStats
}

func platformOpen(cfg Config, onInterrupt func(error), onRouteChange func(driver.AudioRouteChange)) (voiceBackend, error) {
	if !driver.VoiceConnected() {
		return nil, ErrUnavailable
	}
	listenAndroidVoice()

	frameSize := frameSizeFor(cfg.SampleRate, cfg.FrameDuration)
	s := &androidVoiceSession{
		cfg:           cfg,
		onInterrupt:   onInterrupt,
		onRouteChange: onRouteChange,
		openCh:        make(chan androidVoiceReport, 1),
		startCh:       make(chan androidVoiceReport, 1),
		routeReq:      map[uint64]chan error{},
		capQueue:      make(chan androidCapturePacket, androidCaptureQueueCap),
		stopCh:        make(chan struct{}),
		done:          make(chan struct{}),
	}

	androidVoiceHub.mu.Lock()
	androidVoiceHub.nextID++
	s.id = androidVoiceHub.nextID
	androidVoiceHub.sessions[s.id] = s
	androidVoiceHub.mu.Unlock()

	req := cfg.requestedProcessing()
	sendAndroidVoiceJSON(androidVoiceCmd{
		Op:           "open",
		ID:           s.id,
		Rate:         cfg.SampleRate,
		Channels:     cfg.Channels,
		FrameSize:    frameSize,
		InputDevice:  cfg.InputDevice,
		OutputDevice: cfg.OutputDevice,
		Route:        int(cfg.Route),
		AEC:          req.EchoCancellation,
		NS:           req.NoiseSuppression,
		AGC:          req.AutoGainControl,
	})

	rep := <-s.openCh
	if err := mapAndroidError(rep.Error, rep.Detail); err != nil {
		androidVoiceHub.mu.Lock()
		delete(androidVoiceHub.sessions, s.id)
		androidVoiceHub.mu.Unlock()
		close(s.done)
		return nil, err
	}

	rate := rep.Rate
	if rate <= 0 {
		rate = cfg.SampleRate
	}
	ch := rep.Channels
	if ch <= 0 {
		ch = cfg.Channels
	}
	fs := rep.FrameSize
	if fs <= 0 {
		fs = frameSizeFor(rate, cfg.FrameDuration)
	}
	s.fmt = Format{
		SampleRate: rate,
		Channels:   ch,
		FrameSize:  fs,
		Processing: Processing{
			EchoCancellation: rep.AEC,
			NoiseSuppression: rep.NS,
			AutoGainControl:  rep.AGC,
		},
		Backend: "android-voice",
	}
	if rep.LatencyMs > 0 {
		s.stats.latencyNanos.Store(int64(time.Duration(rep.LatencyMs) * time.Millisecond))
	} else {
		s.stats.latencyNanos.Store(int64(time.Duration(fs*2) * time.Second / time.Duration(rate)))
	}

	go s.deliverLoop()
	return s, nil
}

func (s *androidVoiceSession) enqueueCapture(frames int, samples []float32) {
	pkt := androidCapturePacket{frames: frames, samples: samples}
	select {
	case s.capQueue <- pkt:
	default:
		// Head-drop oldest frame so the pipe reader never blocks.
		select {
		case old := <-s.capQueue:
			s.stats.captureDrops.Add(int64(old.frames))
		default:
		}
		select {
		case s.capQueue <- pkt:
		default:
			s.stats.captureDrops.Add(int64(frames))
		}
	}
}

func (s *androidVoiceSession) deliverLoop() {
	defer close(s.done)
	ch := s.fmt.Channels
	renderBuf := make([]float32, s.fmt.FrameSize*ch)
	for {
		select {
		case <-s.stopCh:
			return
		case pkt := <-s.capQueue:
			if !s.active.Load() {
				continue
			}
			deliverCapture(s.cfg.OnCapture, pkt.samples, pkt.frames, ch, s.muted.Load(), &s.stats)
			// Synchronized duplex tick: pull the matching playback block and send to Java's AudioTrack.
			if s.active.Load() {
				renderInto(s.cfg.OnRender, renderBuf, s.fmt.FrameSize, ch, &s.stats)
				sendAndroidVoiceRender(s.id, s.fmt.FrameSize, renderBuf)
			}
		}
	}
}

func (s *androidVoiceSession) Start() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.active.Load() {
		s.mu.Unlock()
		return nil
	}
	// Drain any stale start reply.
	select {
	case <-s.startCh:
	default:
	}
	s.mu.Unlock()

	sendAndroidVoiceJSON(androidVoiceCmd{Op: "start", ID: s.id})
	var rep androidVoiceReport
	select {
	case rep = <-s.startCh:
	case <-s.stopCh:
		return ErrClosed
	}
	if err := mapAndroidError(rep.Error, rep.Detail); err != nil {
		return err
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.active.Load() {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	// Prime two render blocks before setting active so deliverLoop cannot
	// invoke OnRender concurrently with startup priming.
	renderBuf := make([]float32, s.fmt.FrameSize*s.fmt.Channels)
	for range 2 {
		renderInto(s.cfg.OnRender, renderBuf, s.fmt.FrameSize, s.fmt.Channels, &s.stats)
		sendAndroidVoiceRender(s.id, s.fmt.FrameSize, renderBuf)
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	s.active.Store(true)
	s.mu.Unlock()
	return nil
}

func (s *androidVoiceSession) Pause() {
	s.mu.Lock()
	if s.closed || !s.active.Swap(false) {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	sendAndroidVoiceJSON(androidVoiceCmd{Op: "pause", ID: s.id})
}

func (s *androidVoiceSession) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.active.Store(false)
	for req, ch := range s.routeReq {
		delete(s.routeReq, req)
		ch <- ErrClosed
	}
	close(s.stopCh)
	s.mu.Unlock()

	sendAndroidVoiceJSON(androidVoiceCmd{Op: "close", ID: s.id})
	<-s.done

	androidVoiceHub.mu.Lock()
	delete(androidVoiceHub.sessions, s.id)
	androidVoiceHub.mu.Unlock()
}

func (s *androidVoiceSession) Format() Format { return s.fmt }

func (s *androidVoiceSession) SetMuted(muted bool) {
	s.muted.Store(muted)
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if !closed {
		sendAndroidVoiceJSON(androidVoiceCmd{Op: "mute", ID: s.id, Muted: muted})
	}
}

func (s *androidVoiceSession) Muted() bool { return s.muted.Load() }

func (s *androidVoiceSession) SetOutputRoute(route OutputRoute) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	androidVoiceHub.mu.Lock()
	androidVoiceHub.nextReq++
	req := androidVoiceHub.nextReq
	androidVoiceHub.mu.Unlock()
	ch := make(chan error, 1)
	s.routeReq[req] = ch
	s.mu.Unlock()

	sendAndroidVoiceJSON(androidVoiceCmd{Op: "route", ID: s.id, Req: req, Route: int(route)})
	return <-ch
}

func (s *androidVoiceSession) replyRoute(req uint64, err error) {
	s.mu.Lock()
	ch := s.routeReq[req]
	delete(s.routeReq, req)
	s.mu.Unlock()
	if ch != nil {
		ch <- err
	}
}

func (s *androidVoiceSession) Stats() Stats { return s.stats.snapshot() }
