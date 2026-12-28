//go:build windows

package windows

import (
	"encoding/binary"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// unknownEndpoint has the form of the IDs audio.OutputDevices lists, and names no device.
const unknownEndpoint = "{0.0.0.00000000}.{01234567-89ab-cdef-0123-456789abcdef}"

// playedFrames lists the frames XAudio2 plays of buffers of mono float samples, at most n, as each buffer's data and index.
func playedFrames(buffers []xaBuffer, n int) (frames []uintptr) {
	for _, b := range buffers {
		var f [5]int
		for i := range f {
			f[i] = int(binary.LittleEndian.Uint32(b.tail[4*i:]))
		}
		begin, length, loopBegin, loopLength, loops := f[0], f[1], f[2], f[3], f[4]
		total := int(b.size) / 4
		if length == 0 {
			length = total - begin
		}
		add := func(from, to int) {
			for i := from; i < to && len(frames) < n; i++ {
				frames = append(frames, uintptr(b.data)+uintptr(4*i))
			}
		}
		if loops == 0 {
			add(begin, begin+length)
			continue
		}
		if loopLength == 0 {
			loopLength = total - loopBegin
		}
		add(begin, loopBegin+loopLength)
		for len(frames) < n {
			add(loopBegin, loopBegin+loopLength)
		}
	}
	return frames
}

// TestWindowsRemainingBuffersGoOnWhereAPlaybackIs moves each kind of playback to another output after every number of frames: what is left must be exactly what the first output had still to play.
func TestWindowsRemainingBuffersGoOnWhereAPlaybackIs(t *testing.T) {
	const total, rate = 20, 1000
	pcm := make([]float32, total)
	sound := &winSound{format: soundFormat{channels: 1, rate: rate}, data: unsafe.Pointer(&pcm[0]), size: total * 4}
	ms := time.Millisecond
	for _, c := range []struct {
		name string
		r    driver.AudioRequest
	}{
		{"whole", driver.AudioRequest{}},
		{"from an offset", driver.AudioRequest{Position: 7 * ms}},
		{"looping", driver.AudioRequest{Loop: true}},
		{"looping from an offset", driver.AudioRequest{Loop: true, Position: 7 * ms}},
		{"looping a region", driver.AudioRequest{Loop: true, LoopStart: 5 * ms, LoopEnd: 12 * ms}},
		{"looping a region from inside it", driver.AudioRequest{Loop: true, LoopStart: 5 * ms, LoopEnd: 12 * ms, Position: 8 * ms}},
		{"fading in", driver.AudioRequest{Rate: 1, FadeIn: 6 * ms}},
		{"fading in over all of it", driver.AudioRequest{Rate: 1, FadeIn: 40 * ms}},
		{"fading into a loop", driver.AudioRequest{Rate: 1, FadeIn: 6 * ms, Loop: true, LoopStart: 9 * ms, LoopEnd: 15 * ms}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var v soundVoice
			defer v.freeHead()
			buffers, ok := v.buffersFor(sound, &c.r)
			if !ok {
				t.Fatal("no buffers")
			}
			const horizon = 100
			all := playedFrames(buffers, horizon)
			for played := range 70 {
				left := remainingBuffers(buffers, 1, uint64(played))
				want := all[min(played, len(all)):]
				got := playedFrames(left, len(want))
				if !slices.Equal(got, want) {
					t.Fatalf("after %d frames, %d are left that differ from the %d the playback had to play", played, len(got), len(want))
				}
				if len(want) == 0 && len(left) != 0 {
					t.Fatalf("after its last frame, %d buffers are left", len(left))
				}
				for _, b := range left {
					begin, length := binary.LittleEndian.Uint32(b.tail[0:]), binary.LittleEndian.Uint32(b.tail[4:])
					if begin+length > b.size/4 {
						t.Fatalf("after %d frames, a buffer plays %d frames from %d of its %d, which XAudio2 refuses", played, length, begin, b.size/4)
					}
				}
			}
		})
	}
}

// TestWindowsSoundOutputOpensTheChosenEndpoint has XAudio2 refuse a malformed endpoint ID as an invalid argument, which it can only do if the ID reaches it, on a machine with no endpoint too.
func TestWindowsSoundOutputOpensTheChosenEndpoint(t *testing.T) {
	if xaCreateWithVersion.Find() != nil && xaCreate.Find() != nil {
		t.Skip("XAudio2 is unavailable")
	}
	output, err := openSoundOutput("not an endpoint")
	if err == nil {
		output.close()
		t.Fatal("a malformed endpoint opened, so the ID did not reach XAudio2")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "80070057") {
		t.Fatalf("a malformed endpoint failed with %v, want E_INVALIDARG", err)
	}
	if output, err := openSoundOutput(unknownEndpoint); err == nil {
		output.close()
		t.Fatal("an endpoint that does not exist opened")
	}
}

func TestWindowsAudioOutputChoice(t *testing.T) {
	if err := mfStarted(); err != nil {
		t.Skip(err)
	}
	if err := (*window)(nil).CheckAudioOutputChoice(); err != nil {
		t.Fatal(err)
	}
}

// TestWindowsPlayersOpenOnTheChosenEndpoint checks, inside one turn of the window's thread so that no event of an engine without an output interferes, that a player's engine is given the endpoint that applies, that a change reopens it where it was, and that a chosen endpoint that is gone leaves the default one in use.
func TestWindowsPlayersOpenOnTheChosenEndpoint(t *testing.T) {
	if err := mfStarted(); err != nil {
		t.Skip(err)
	}
	hwnd := startWith(t, func(cx *core.Scope) core.Node { return core.View{} }, Options{Title: "windowsaudio|device"})
	onMain(t, hwnd, func(w *window) {
		const id = 4000
		w.audioCommand(id, &driver.AudioRequest{Command: driver.AudioOpen, Source: driver.ImageSource{Data: audioTestWAV(2 * time.Second)}, Volume: 0.1, Rate: 1})
		a := w.audio
		p := a.players[id]
		defer func() {
			delete(a.players, id)
			p.close()
		}()

		a.chosen, a.device = unknownEndpoint, unknownEndpoint
		p.open("file:///nsgo-audio.wav", audioTestWAV(2*time.Second), p.serial)
		if p.media == nil {
			t.Error("the player did not open")
			return
		}
		if got := audioEndpointOf(p.media); got != unknownEndpoint {
			t.Errorf("the player's engine plays to %q, want %q", got, unknownEndpoint)
		}

		p.opened, p.wanted, p.playing, p.position = true, true, true, 700*time.Millisecond
		first := p.media
		w.audioCommand(0, &driver.AudioRequest{Command: driver.AudioSetOutputDevice, Device: ""})
		if p.media == first || p.cancel == nil {
			t.Error("the player did not leave the output that no longer applies")
		}
		if !p.wanted || !p.seekQueued || p.position != 700*time.Millisecond || !p.reopening || p.opened || p.playing {
			t.Errorf("the reopened player is wanted %v, to seek %v to %v, reopening %v, opened %v, playing %v", p.wanted, p.seekQueued, p.position, p.reopening, p.opened, p.playing)
		}

		w.audioCommand(0, &driver.AudioRequest{Command: driver.AudioSetOutputDevice, Device: unknownEndpoint})
		if a.routeEnum == nil {
			t.Log("no device enumerator to ask about the endpoint")
		} else if a.chosen != unknownEndpoint || a.device != "" {
			t.Errorf("with a chosen endpoint that is gone, %q applies, want the default one", a.device)
		}
	})
}

func audioEndpointOf(media *mediaEngine) (id string) {
	media.do(func(o *comObject) {
		ext := o.query(&iidMediaEngineAudioEndpointID)
		if ext == nil {
			return
		}
		defer ext.release()
		var p *uint16
		if hr := ext.call(meGetAudioEndpointID, uintptr(unsafe.Pointer(&p))); !failed(hr) && p != nil {
			id = wideString(p)
			coTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
		}
	})
	return id
}
