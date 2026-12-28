//go:build windows

package windows

import (
	"encoding/binary"
	"errors"
	"runtime"
	"slices"
	"sync"
	"unsafe"
)

// audio.SetOutputDevice on Windows: sounds play through an XAudio2 mastering voice opened on the chosen endpoint, and each player's media engine is given the endpoint before its source. Neither can change its endpoint while it plays, so what plays when the choice changes goes on in a new voice or engine from where it was.

// iidMediaEngineAudioEndpointID is IMFMediaEngineAudioEndpointId, which Microsoft's reference leaves out: mfmediaengine.h declares it, with SetAudioEndpointId and GetAudioEndpointId after IUnknown's methods.
var iidMediaEngineAudioEndpointID = parseGUID("7a3bac98-0e76-49fb-8c20-8a86fd98eaf2")

const (
	meSetAudioEndpointID = 3
	meGetAudioEndpointID = 4
)

var errNoEndpointChoice = errors.New("nsgo: audio: Media Foundation cannot play to a chosen output on this version of Windows")

// audioEndpointChoice opens a media engine, once, to see whether it takes an endpoint. XAudio2 always does.
var audioEndpointChoice = sync.OnceValue(func() error {
	if err := mfStarted(); err != nil {
		return err
	}
	media, err := newAudioEngine(func(_, _, _ uintptr) {})
	if err != nil {
		return err
	}
	defer media.close()
	err = errNoEndpointChoice
	media.do(func(o *comObject) {
		if ext := o.query(&iidMediaEngineAudioEndpointID); ext != nil {
			ext.release()
			err = nil
		}
	})
	return err
})

// CheckAudioOutputChoice implements driver.AudioOutputChooser.
func (*window) CheckAudioOutputChoice() error { return audioEndpointChoice() }

// setAudioEndpoint has media play its next source to the endpoint device.
func setAudioEndpoint(media *mediaEngine, device string) error {
	err := hresultError("cannot choose the audio output", mediaEngineHung)
	media.do(func(o *comObject) {
		ext := o.query(&iidMediaEngineAudioEndpointID)
		if ext == nil {
			err = errNoEndpointChoice
			return
		}
		defer ext.release()
		id := wide(device)
		hr := ext.call(meSetAudioEndpointID, uintptr(unsafe.Pointer(id)))
		runtime.KeepAlive(id)
		err = nil
		if failed(hr) {
			err = hresultError("cannot choose the audio output", hr)
		}
	})
	return err
}

// setDevice plays the sounds and players to device, or to the system's default output with "", those already playing from where they are.
func (a *windowAudio) setDevice(device string) {
	a.chosen = device
	if device != "" {
		// The route watch tells when the endpoint goes and comes back.
		a.watchRoute()
	}
	a.applyDevice()
}

// applyDevice moves what plays elsewhere to the chosen output, or to the default one while the chosen one is unplugged or disabled.
func (a *windowAudio) applyDevice() {
	device := a.chosen
	if device != "" && !a.endpointActive(device) {
		device = ""
	}
	if a.device != device {
		a.device = device
		a.moveOutput()
	}
	for _, p := range a.players {
		if p.media != nil && p.device != device {
			p.reopen()
		}
	}
}

// endpointActive reports whether the endpoint device can play. Without an enumerator to ask, it is taken to.
func (a *windowAudio) endpointActive(device string) bool {
	if a.routeEnum == nil {
		return true
	}
	id := wide(device)
	var dev *comObject
	hr := a.routeEnum.call(mmEnumGetDevice, uintptr(unsafe.Pointer(id)), uintptr(unsafe.Pointer(&dev)))
	runtime.KeepAlive(id)
	if failed(hr) || dev == nil {
		return false
	}
	defer dev.release()
	var state uint32
	return !failed(dev.call(mmDeviceGetState, uintptr(unsafe.Pointer(&state)))) && state == mmDeviceStateActive
}

// moveOutput hands the playbacks of the XAudio2 output to one on the output that now applies. If that does not open they end, as every playback does when its output fails.
func (a *windowAudio) moveOutput() {
	old := a.output
	if old == nil {
		return
	}
	old.reap()
	a.unwatchVoices()
	a.output = nil
	if slices.ContainsFunc(old.voices, func(v soundVoice) bool { return v.sound != 0 }) {
		a.openOutput()
	}
	if a.output != nil {
		old.handOver(a.output)
	}
	old.close()
	a.watchVoices()
}

// handOver starts what s plays in next, from the frame each voice has reached, and leaves s the voices that have ended or did not start.
func (s *soundOutput) handOver(next *soundOutput) {
	kept := s.voices[:0]
	for _, v := range s.voices {
		if v.sound == 0 {
			kept = append(kept, v)
			continue
		}
		v.voice.call(xaVoiceStop, 0, 0)
		moved := next.newVoice(v.format)
		if moved.voice == nil {
			kept = append(kept, v)
			continue
		}
		native, matrix := moved.voice, moved.matrix
		moved = v
		moved.voice, moved.matrix = native, matrix
		moved.buffers = remainingBuffers(v.buffers, int(v.format.channels), v.played())
		if len(moved.buffers) == 0 || !next.start(moved) {
			native.call(xaVoiceDestroy)
			kept = append(kept, v)
			continue
		}
		// The new voice plays the head from now on.
		v.voice.call(xaVoiceDestroy)
		next.voices = append(next.voices, moved)
	}
	s.voices = kept
}

// played is how many of its buffers' frames the voice has played, each time around a loop counted.
func (v soundVoice) played() uint64 {
	const pointerBytes = unsafe.Sizeof(uintptr(0))
	var state [pointerBytes + 12]byte
	v.voice.call(xaVoiceState, uintptr(unsafe.Pointer(&state)), 0)
	return binary.LittleEndian.Uint64(state[pointerBytes+4:])
}

// remainingBuffers is what is left to play of buffers, of channels float samples a frame, once played frames of them have: none once all have played. A looping buffer, always the last, goes on inside its loop.
func remainingBuffers(buffers []xaBuffer, channels int, played uint64) []xaBuffer {
	for i, b := range buffers {
		total := uint64(b.size) / uint64(4*max(1, channels))
		field := func(at int) uint64 { return uint64(binary.LittleEndian.Uint32(b.tail[at:])) }
		begin, length, loopBegin, loopLength := field(0), field(4), field(8), field(12)
		if length == 0 {
			length = total - begin
		}
		if looping := field(16) != 0; looping {
			if loopLength == 0 {
				loopLength = total - loopBegin
			}
			if loopLength == 0 {
				return nil
			}
			at := begin + played
			if end := loopBegin + loopLength; at >= end {
				at = loopBegin + (at-end)%loopLength
			}
			binary.LittleEndian.PutUint32(b.tail[12:], uint32(loopLength))
			begin, length, played = at, total-at, 0
		} else if played >= length {
			played -= length
			continue
		} else {
			begin, length = begin+played, length-played
		}
		binary.LittleEndian.PutUint32(b.tail[0:], uint32(begin))
		binary.LittleEndian.PutUint32(b.tail[4:], uint32(length))
		return append([]xaBuffer{b}, buffers[i+1:]...)
	}
	return nil
}

// reopen starts the player's engine again on the output that now applies, from where it is. A source that cannot seek, such as a live one, starts over.
func (p *winAudioPlayer) reopen() {
	if p.opened {
		if !p.seekQueued && !p.seeking && !p.ended {
			// An engine whose output is gone may no longer say; the last progress then stands.
			if at := seconds(finite(p.media.getDouble(meGetCurrentTime))); at > 0 {
				p.position = at
			}
		}
		p.seekQueued = !p.ended && (p.seekQueued || p.seeking || p.position > 0)
		p.reopening = true
	}
	p.dropEngine()
	p.setBuffering(p.wanted)
	p.preload()
}
