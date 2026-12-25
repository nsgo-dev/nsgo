package microphone

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// pcmChunkTag marks a binary PCM capture report over driver.ReportRecording:
// [pcmChunkTag (1 byte)][stream ID (8 bytes big-endian)][16-bit LE mono PCM samples...].
// JSON reports always begin with '{', so a leading 0x01 unambiguously identifies binary PCM.
const (
	pcmChunkTag          = 0x01
	captureQueueCapacity = 16
)

// The recorder is what records for RecordWAV: Android's runtime, which the backend connects through internal/driver, or nsgotest's fake microphone. Its messages and reports are JSON; RecordingService.java and nsgotest/microphone.go speak them too.

// command is a message to the recorder.
type command struct {
	Op       string `json:"op"` // start, stop, authorize or taken
	ID       uint64 `json:"id"`
	Name     string `json:"name,omitempty"`
	Device   string `json:"device,omitempty"` // the ID of the input a start records from, empty for the default
	Rate     int    `json:"rate,omitempty"`
	Channels int    `json:"channels,omitempty"`
	// Level is the level interval in milliseconds, 0 for no levels.
	Level int64 `json:"level,omitempty"`
	Pause bool  `json:"pause,omitempty"`
	// Path is the file of the earlier recording a taken command says Earlier returned, whose record the recorder then lets go of.
	Path string `json:"path,omitempty"`
}

// reportDevice is a Device as the recorder reports it.
type reportDevice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

// report is what the recorder reports: its state, as it connects and as it changes; a recording's start, levels, interruption and end, and the frames it wrote about once a second when it reports no levels; an earlier run's recording; and the answer to an authorize.
type report struct {
	Type      string  `json:"type"` // state, started, level, written, interrupted, ended, earlier or authorized
	ID        uint64  `json:"id"`
	Supported bool    `json:"supported"`
	Allowed   bool    `json:"allowed"`
	Path      string  `json:"path"`
	Rate      int     `json:"rate"`
	Channels  int     `json:"channels"`
	Frames    int64   `json:"frames"`
	Peak      float32 `json:"peak"`
	RMS       float32 `json:"rms"`
	Silenced  bool    `json:"silenced"`
	// Devices are the inputs a state lists, none where the recorder cannot choose one, as on Android.
	Devices []reportDevice `json:"devices"`
	// Error is why a recording ended or a start or authorize failed, a code below; empty for none.
	Error  string `json:"error"`
	Detail string `json:"detail"`
}

var recorder struct {
	once       sync.Once
	mu         sync.Mutex
	nextID     uint64
	supported  bool
	allowed    bool
	devices    []Device
	recordings map[uint64]*Recording
	captures   map[uint64]*recorderStream
	asks       map[uint64]chan error
	earlier    []*Recording
}

// recorderStream holds one live CaptureFrom stream over the recorder bridge
// (Android's runtime or nsgotest's fake microphone) with a bounded head-drop
// sample queue so a slow callback never blocks the backend reader or grows memory.
type recorderStream struct {
	id            uint64
	requestedRate int
	actualRate    int
	samples       func([]int16)
	started       chan struct{}
	ended         chan struct{}
	delivered     chan struct{}
	queue         chan []int16
	stopped       atomic.Bool
	startOnce     sync.Once
	endOnce       sync.Once
	mu            sync.Mutex
	err           error
}

// reachable says a recorder is or will be connected: always on Android, whose backend connects as the app starts, and elsewhere while nsgotest's fake is.
func reachable() bool { return runtime.GOOS == "android" || driver.RecordingsConnected() }

// listen hears the recorder's reports from now on.
func listen() {
	recorder.once.Do(func() {
		recorder.mu.Lock()
		recorder.recordings = map[uint64]*Recording{}
		recorder.captures = map[uint64]*recorderStream{}
		recorder.asks = map[uint64]chan error{}
		recorder.mu.Unlock()
		driver.HearRecordings(hear)
	})
}

func send(c command) {
	msg, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}
	driver.SendRecording(msg)
}

// hear takes one of the recorder's reports, on the goroutine that reports, which it never holds up: the Android backend's, which serves the app's views too.
func hear(data []byte) {
	if len(data) >= 9 && data[0] == pcmChunkTag {
		hearCapturePCM(data)
		return
	}
	var m report
	if json.Unmarshal(data, &m) != nil {
		return
	}
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	switch m.Type {
	case "state":
		recorder.supported, recorder.allowed = m.Supported, m.Allowed
		var devices []Device
		for _, d := range m.Devices {
			devices = append(devices, Device{ID: d.ID, Name: d.Name, Default: d.Default})
		}
		if !slices.Equal(recorder.devices, devices) {
			recorder.devices = devices
			devicesChanged()
		}
	case "authorized":
		if ask, ok := recorder.asks[m.ID]; ok {
			delete(recorder.asks, m.ID)
			ask <- reportError(m)
		}
	case "capture_started":
		if c := recorder.captures[m.ID]; c != nil {
			c.startOnce.Do(func() {
				c.mu.Lock()
				c.actualRate = m.Rate
				c.mu.Unlock()
				close(c.started)
			})
		}
	case "capture_ended":
		if c := recorder.captures[m.ID]; c != nil {
			delete(recorder.captures, m.ID)
			c.mu.Lock()
			c.err = reportError(m)
			c.mu.Unlock()
			c.endOnce.Do(func() { close(c.ended) })
		}
	case "earlier":
		r := &Recording{started: make(chan struct{}), ended: make(chan struct{})}
		r.update(m)
		r.err = reportError(m)
		close(r.started)
		close(r.ended)
		// The recorder keeps a record until Earlier takes it, so a newer record of the same file, such as its repair after the record of its abandonment, replaces the older one.
		recorder.earlier = slices.DeleteFunc(recorder.earlier, func(e *Recording) bool { return e.file.Path == m.Path })
		recorder.earlier = append(recorder.earlier, r)
	default:
		r := recorder.recordings[m.ID]
		if r == nil {
			return
		}
		switch m.Type {
		case "started":
			// A recorder retry may report started again for the
			// same recording; the first report stands, frames
			// and all, and later duplicates change nothing.
			r.startOnce.Do(func() {
				r.mu.Lock()
				r.update(m)
				r.mu.Unlock()
				close(r.started)
			})
		case "level":
			r.mu.Lock()
			r.frames, r.pending = max(r.frames, m.Frames), Level{Peak: m.Peak, RMS: m.RMS}
			r.mu.Unlock()
			if r.levels != nil {
				select {
				case r.levels <- struct{}{}:
				default:
				}
			}
		case "written":
			r.mu.Lock()
			r.frames = max(r.frames, m.Frames)
			r.mu.Unlock()
		case "interrupted":
			r.mu.Lock()
			r.interrupted = m.Silenced
			r.mu.Unlock()
		case "ended":
			delete(recorder.recordings, m.ID)
			r.mu.Lock()
			if m.Path != "" {
				r.update(m)
			}
			r.err, r.interrupted = reportError(m), false
			r.mu.Unlock()
			close(r.ended)
		}
	}
}

// update takes the file a report describes; r.mu is held or r not shared yet.
func (r *Recording) update(m report) {
	r.file = File{Path: m.Path, Rate: m.Rate, Channels: m.Channels}
	r.frames = m.Frames
}

// reportError is the error a report's code stands for.
func reportError(m report) error {
	var err error
	switch m.Error {
	case "":
		return nil
	case "denied":
		err = ErrDenied
	case "unavailable":
		err = ErrUnavailable
	case "busy":
		err = ErrBusy
	case "interrupted":
		err = ErrInterrupted
	case "full":
		err = ErrFull
	case "space":
		err = ErrNoSpace
	case "abandoned":
		err = ErrAbandoned
	case "partial":
		err = ErrPartial
	case "nodevice":
		err = ErrNoDevice
	case "exists":
		return &fs.PathError{Op: "record", Path: m.Path, Err: fs.ErrExist}
	default:
		if m.Detail == "" {
			return errors.New("microphone: the recording failed")
		}
		return errors.New("microphone: " + m.Detail)
	}
	if m.Detail != "" {
		return fmt.Errorf("%w: %s", err, m.Detail)
	}
	return err
}

// recorderAllowed and the rest answer Allowed, Supported and Authorize through the recorder.
func recorderAllowed() bool {
	listen()
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	return recorder.allowed
}

func recorderDevices() []Device {
	listen()
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	return slices.Clone(recorder.devices)
}

func recorderSupported() bool {
	listen()
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	return recorder.supported
}

func recorderAuthorize() error {
	listen()
	answer := make(chan error, 1)
	recorder.mu.Lock()
	recorder.nextID++
	id := recorder.nextID
	recorder.asks[id] = answer
	recorder.mu.Unlock()
	send(command{Op: "authorize", ID: id})
	return <-answer
}

// hearCapturePCM decodes one binary PCM frame and enqueues it on the capture
// stream's bounded channel, dropping the oldest queued chunk on overflow so
// the backend reader goroutine never blocks.
func hearCapturePCM(data []byte) {
	id := binary.BigEndian.Uint64(data[1:9])
	pcmBytes := data[9:]
	n := len(pcmBytes) / 2
	if n == 0 {
		return
	}
	recorder.mu.Lock()
	c := recorder.captures[id]
	recorder.mu.Unlock()
	if c == nil || c.stopped.Load() {
		return
	}
	chunk := make([]int16, n)
	for i := range n {
		chunk[i] = int16(binary.LittleEndian.Uint16(pcmBytes[2*i:]))
	}
	select {
	case c.queue <- chunk:
	default:
		// Bounded back-pressure: drop the oldest queued chunk to preserve low-latency voice audio.
		select {
		case <-c.queue:
		default:
		}
		select {
		case c.queue <- chunk:
		default:
		}
	}
}

// recorderCapture opens a bounded real-time 16-bit mono PCM stream over the
// recorder bridge (Android's runtime or nsgotest's fake microphone).
func recorderCapture(device string, rate int, samples func([]int16)) (*Stream, error) {
	if rate <= 0 {
		return nil, errors.New("microphone: sample rate must be positive")
	}
	listen()
	if device != "" && !slices.ContainsFunc(recorderDevices(), func(d Device) bool { return d.ID == device }) {
		return nil, ErrNoDevice
	}
	c := &recorderStream{
		requestedRate: rate,
		samples:       samples,
		started:       make(chan struct{}),
		ended:         make(chan struct{}),
		delivered:     make(chan struct{}),
		queue:         make(chan []int16, captureQueueCapacity),
	}
	recorder.mu.Lock()
	recorder.nextID++
	c.id = recorder.nextID
	recorder.captures[c.id] = c
	recorder.mu.Unlock()
	send(command{Op: "capture_start", ID: c.id, Device: device, Rate: rate, Channels: 1})
	select {
	case <-c.started:
	case <-c.ended:
		select {
		case <-c.started:
		default:
			c.mu.Lock()
			err := c.err
			c.mu.Unlock()
			if err == nil {
				err = ErrUnavailable
			}
			return nil, err
		}
	}
	c.mu.Lock()
	actualRate := c.actualRate
	c.mu.Unlock()
	var conv *pcmConverter
	if actualRate > 0 && actualRate != rate {
		conv = newPCMConverter(waveFormat{
			encoding:      pcmInt16,
			channels:      1,
			sampleRate:    actualRate,
			bitsPerSample: 16,
			blockAlign:    2,
		}, rate, 1)
	}
	go func() {
		defer close(c.delivered)
		var raw []byte
		for {
			select {
			case chunk := <-c.queue:
				if c.stopped.Load() || samples == nil || len(chunk) == 0 {
					continue
				}
				if conv != nil {
					need := len(chunk) * 2
					if cap(raw) < need {
						raw = make([]byte, need)
					} else {
						raw = raw[:need]
					}
					for i, s := range chunk {
						binary.LittleEndian.PutUint16(raw[2*i:], uint16(s))
					}
					if out := conv.convert(raw, len(chunk), false); len(out) > 0 && !c.stopped.Load() {
						samples(out)
					}
				} else {
					samples(chunk)
				}
			case <-c.ended:
				return
			}
		}
	}()
	stop := sync.OnceFunc(func() {
		c.stopped.Store(true)
		recorder.mu.Lock()
		delete(recorder.captures, c.id)
		recorder.mu.Unlock()
		send(command{Op: "capture_stop", ID: c.id})
		c.endOnce.Do(func() { close(c.ended) })
		<-c.delivered
	})
	return &Stream{stop: stop, ended: c.ended}, nil
}
