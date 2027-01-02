//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// writeAudio carries the engine's audio commands in the batch as Android
// applies them. Byte sources follow as paths so a large player source never
// fills the pipe or holds up the batch's mount.
func writeAudio(w *writer, id uint32, r *driver.AudioRequest) {
	writeAudioWith(w, id, r, true)
}

// writeAudioWith writes AudioPlay's offset and loop region only for a runtime that negotiated featSoundRegion: an older one would read them as the batch's next item.
func writeAudioWith(w *writer, id uint32, r *driver.AudioRequest, sendSoundRegion bool) {
	w.u32(id)
	w.byte(byte(r.Command))
	w.u32(r.Playback)
	switch r.Command {
	case driver.AudioLoad:
		writeAudioSource(w, r.Source)
		w.u64(uint64(r.MaxBytes))
		w.u64(uint64(r.MaxDuration.Microseconds()))
	case driver.AudioPlay:
		// SoundPool takes a volume per channel, so the pan splits the voice's volume between them.
		left, right := driver.AudioPanGains(r.Pan)
		// Keep the gains separate so changing a muted voice's volume preserves its pan.
		w.float(soundPoolVolume(r.Volume))
		w.float(left)
		w.float(right)
		w.float(r.Rate)
		w.flags(r.Loop)
		// In nanoseconds, so the runtime finds the frame driver.AudioStartFrame and driver.AudioLoopFrames would: SoundPool cannot start inside a sound or loop part of it, so a voice with an offset or a loop region plays through a static AudioTrack.
		if sendSoundRegion {
			w.u64(uint64(r.Position))
			w.u64(uint64(r.LoopStart))
			w.u64(uint64(r.LoopEnd))
		}
	case driver.AudioPlaybackSet:
		w.float(soundPoolVolume(r.Volume))
		left, right := driver.AudioPanGains(r.Pan)
		w.float(left)
		w.float(right)
		w.float(r.Rate)
	case driver.AudioPlaybackStop, driver.AudioPlaybackPause, driver.AudioPlaybackResume:
	case driver.AudioSetMono:
		w.flags(r.Mono)
	case driver.AudioSetOutputDevice:
		w.str(r.Device)
	case driver.AudioSetRoute:
		w.byte(byte(r.Route))
	case driver.AudioOpen:
		writeAudioSource(w, r.Source)
		w.float(r.Volume)
		w.float(r.Rate)
		w.flags(r.Loop)
		w.byte(byte(r.Session))
		w.u64(uint64(r.ProgressInterval.Milliseconds()))
		writeAudioTime(w, r.Position)
		writeAudioTime(w, r.LoopStart)
		writeAudioTime(w, r.LoopEnd)
	case driver.AudioSeek:
		writeAudioTime(w, r.Position)
	case driver.AudioSet:
		w.float(r.Volume)
		w.float(r.Rate)
		w.flags(r.Loop)
	}
}

// writeAudioTime writes a player's position or loop point, rounded to the nearest microsecond, or millisecond for a runtime without featAudioMicros.
func writeAudioTime(w *writer, d time.Duration) {
	unit := time.Millisecond
	if w.audioMicros {
		unit = time.Microsecond
	}
	w.u64(uint64(d.Round(unit) / unit))
}

// soundPoolVolume is a sound playback's volume as SoundPool plays it, at most 1: SoundPool hands its streams' volumes to the native AudioTrack::setVolume, which refuses a gain above 1 and leaves the stream at its earlier gain, so a louder playback plays at 1 rather than at whatever gain the stream had.
func soundPoolVolume(v float32) float32 { return min(v, 1) }

func audioNeedsFile(src driver.ImageSource) bool {
	return len(src.Data) > 0 || strings.HasPrefix(src.URI, "data:")
}

func writeAudioSource(w *writer, src driver.ImageSource) {
	staged := audioNeedsFile(src)
	w.flags(staged)
	if !staged {
		w.str(src.URI)
	}
}

type audioKey struct{ surface, id uint32 }

type audioFile struct {
	sound bool
	path  string
}

// audioFiles owns the files until a sound decodes or its tree or player
// closes. The worker can finish a write after the owner went away.
type audioFiles struct {
	mu     sync.Mutex
	open   map[audioKey]*audioFile
	closed bool
}

func (s *surface) stageAudio(from uint32, b *driver.MountBatch) {
	for _, it := range b.Items {
		if it.Kind != driver.ItemAudio {
			continue
		}
		key := audioKey{from, it.Count}
		r := it.Audio()
		switch r.Command {
		case driver.AudioLoad, driver.AudioOpen:
			if !audioNeedsFile(r.Source) {
				continue
			}
			file := &audioFile{sound: r.Command == driver.AudioLoad}
			files := &s.audioFiles
			files.mu.Lock()
			if !files.closed {
				if files.open == nil {
					files.open = map[audioKey]*audioFile{}
				}
				if old := files.open[key]; old != nil {
					files.remove(key, old)
				}
				files.open[key] = file
				go s.stageAudioFile(key, file, r.Source, r.MaxBytes)
			}
			files.mu.Unlock()
		case driver.AudioUnload, driver.AudioClose:
			s.audioFiles.drop(key, false)
		}
	}
}

func (s *surface) stageAudioFile(key audioKey, file *audioFile, src driver.ImageSource, limit int64) {
	path, code, message := audioTempFile(src, limit)
	files := &s.audioFiles
	files.mu.Lock()
	pending := files.open[key] == file
	if pending {
		file.path = path
	}
	files.mu.Unlock()
	if !pending {
		if path != "" {
			os.Remove(path)
		}
		return
	}
	err := s.sendExtended(extAudioFile, func(w *writer) {
		w.u32(key.surface)
		w.u32(key.id)
		w.str(path)
		w.str(code)
		w.str(message)
	})
	if errors.Is(err, errNoExtendedMessages) {
		// A runtime that reads no extended messages cannot take the file, so the sound or player fails as audio unavailable; the pipe itself is fine.
		files.drop(key, false)
		s.dispatchTo(key.surface, driver.Event{Kind: driver.EventAudio, Count: key.id, Data: &driver.AudioEvent{
			Phase: driver.AudioFailure, Error: driver.AudioUnavailable, Message: "the Android runtime does not read staged audio files"}})
	}
}

func audioTempFile(src driver.ImageSource, limit int64) (path, code, message string) {
	if limit > 0 && len(src.Data) == 0 {
		_, payload, _ := strings.Cut(src.URI, ",")
		if int64(len(payload)) > 3*limit {
			return "", driver.AudioQuotaExceeded, fmt.Sprintf("the sound exceeds its limit of %d encoded bytes", limit)
		}
	}
	data, err := imageload.Load(context.Background(), src, nil)
	if err != nil {
		return "", driver.AudioNotSupported, err.Error()
	}
	if limit > 0 && int64(len(data)) > limit {
		return "", driver.AudioQuotaExceeded, fmt.Sprintf("the sound exceeds its limit of %d encoded bytes", limit)
	}
	f, err := os.CreateTemp("", "nsgo-audio-*")
	if err != nil {
		return "", driver.AudioFailed, err.Error()
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", driver.AudioFailed, err.Error()
	}
	return f.Name(), "", ""
}

func (f *audioFiles) drop(key audioKey, soundOnly bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if file := f.open[key]; file != nil && (!soundOnly || file.sound) {
		f.remove(key, file)
	}
}

func (f *audioFiles) closeSurface(id uint32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for key, file := range f.open {
		if key.surface == id {
			f.remove(key, file)
		}
	}
}

func (f *audioFiles) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	for key, file := range f.open {
		f.remove(key, file)
	}
}

func (f *audioFiles) remove(key audioKey, file *audioFile) {
	delete(f.open, key)
	if file.path != "" {
		os.Remove(file.path)
	}
}

func (s *surface) observeAudio(surface uint32) {
	if !s.audioEvents.Load() {
		return
	}
	_ = s.sendExtended(extAudioObserve, func(w *writer) {
		w.u32(surface)
	})
}

func (s *surface) audioReport(r *reader) {
	key := audioKey{r.u32(), r.u32()}
	report := &driver.AudioEvent{
		Playback:  r.u32(),
		Phase:     driver.AudioPhase(r.byte()),
		Duration:  time.Duration(r.u64()) * time.Microsecond,
		Position:  time.Duration(r.u64()) * time.Microsecond,
		Bytes:     int64(r.u64()),
		Seeks:     r.u32(),
		Laps:      r.u32(),
		Buffering: r.byte() != 0,
		Error:     r.str(),
		Message:   r.str(),
	}
	if len(r.buf) > 0 {
		extra := r.byte()
		switch report.Phase {
		case driver.AudioPaused:
			report.PauseReason = driver.AudioPauseReason(extra)
		case driver.AudioInterrupted:
			report.Interruption = driver.AudioInterruption{
				Kind:         driver.AudioInterruptionKind(extra & 0x7f),
				ShouldResume: extra&0x80 != 0,
			}
		case driver.AudioRouteChanged:
			report.RouteChange = driver.AudioRouteChange(extra)
		case driver.AudioOtherAudio:
			report.OtherAudio = extra != 0
		}
	}
	switch report.Phase {
	case driver.AudioLoaded, driver.AudioFailure:
		s.audioFiles.drop(key, true)
	case driver.AudioPlaybackEnded:
		s.soundVoices.ended(key.id, report.Playback)
	case driver.AudioOutputDevicesChanged:
		report.Devices = parseAndroidOutputDevices(report.Message)
		s.setOutputDevices(report.Devices)
	}
	s.dispatchTo(key.surface, driver.Event{Kind: driver.EventAudio, Count: key.id, Data: report})
}

func parseAndroidOutputDevices(encoded string) []driver.AudioOutputDevice {
	if encoded == "" {
		return nil
	}
	var out []driver.AudioOutputDevice
	for line := range strings.SplitSeq(encoded, "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 || parts[0] == "" {
			continue
		}
		def := len(parts) == 3 && parts[2] == "1"
		out = append(out, driver.AudioOutputDevice{ID: parts[0], Name: parts[1], Default: def})
	}
	return out
}

var androidOutputDevices struct {
	mu     sync.Mutex
	bySurf map[*surface][]driver.AudioOutputDevice
}

func (s *surface) setOutputDevices(devices []driver.AudioOutputDevice) {
	androidOutputDevices.mu.Lock()
	if androidOutputDevices.bySurf == nil {
		androidOutputDevices.bySurf = map[*surface][]driver.AudioOutputDevice{}
	}
	cp := make([]driver.AudioOutputDevice, len(devices))
	copy(cp, devices)
	androidOutputDevices.bySurf[s] = cp
	androidOutputDevices.mu.Unlock()
}

func (s *surface) getOutputDevices() []driver.AudioOutputDevice {
	androidOutputDevices.mu.Lock()
	list := androidOutputDevices.bySurf[s]
	androidOutputDevices.mu.Unlock()
	if len(list) == 0 {
		return nil
	}
	cp := make([]driver.AudioOutputDevice, len(list))
	copy(cp, list)
	return cp
}

func (s *surface) clearOutputDevices() {
	androidOutputDevices.mu.Lock()
	delete(androidOutputDevices.bySurf, s)
	androidOutputDevices.mu.Unlock()
}
