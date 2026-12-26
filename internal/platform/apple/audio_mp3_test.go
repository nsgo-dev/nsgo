//go:build darwin && !ios

package apple

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag/mp3tagtest"
)

// firstChannel is the first channel of buffer.
func firstChannel(buffer objc.ID) []float32 {
	frames, stride := int(objc.Send[uint32](buffer, sel("frameLength"))), int(objc.Send[uint](buffer, sel("stride")))
	data := unsafe.Slice(*objc.Send[**float32](buffer, sel("floatChannelData")), frames*stride)
	samples := make([]float32, frames)
	for i := range samples {
		samples[i] = data[i*stride]
	}
	return samples
}

// checkMP3Sound checks that sound holds what was encoded in f and nothing around it, and that a loop over part of it repeats that part.
func checkMP3Sound(t *testing.T, sound *decodedSound, f mp3tagtest.File) {
	t.Helper()
	samples := firstChannel(sound.buffer)
	if want := int(mp3tagtest.Length.Seconds() * float64(f.Rate)); len(samples) != want {
		t.Errorf("decoded %d frames, want %d", len(samples), want)
	}
	if lag := mp3tagtest.Lag(samples, f.Rate, 0); math.Abs(lag) > 1 {
		t.Errorf("the sound is %.2f frames late", lag)
	}
	const start, end = 100 * time.Millisecond, 300 * time.Millisecond
	from, to := driver.AudioLoopFrames(start, end, len(samples), f.Rate)
	intro, loop := playBuffers(sound.buffer, 0, from, to, true)
	defer loop.Send(sel("release"))
	defer intro.Send(sel("release"))
	if lag := mp3tagtest.Lag(firstChannel(loop), f.Rate, start); math.Abs(lag) > 1.5 {
		t.Errorf("the loop is %.2f frames late", lag)
	}
}

func readMP3(t *testing.T, src driver.ImageSource) *decodedSound {
	t.Helper()
	sound, _, code, message := readSound(driver.AudioRequest{Source: src, MaxBytes: driver.MaxSoundBytes, MaxDuration: driver.MaxSoundDuration})
	if code != "" {
		t.Fatalf("%s: %s", code, message)
	}
	t.Cleanup(func() {
		sound.buffer.Send(sel("release"))
		sound.format.Send(sel("release"))
	})
	return sound
}

// TestMP3sPlayWithoutTheirEncodersDelay decodes MP3s as sounds and opens them as players: ffmpeg's, whose header Core Audio does not always go by, and the same as LAME writes them, which must not be trimmed twice.
func TestMP3sPlayWithoutTheirEncodersDelay(t *testing.T) {
	ta := newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	id := uint32(0)
	for _, f := range mp3tagtest.Files {
		for encoder, data := range map[string][]byte{"ffmpeg": f.Data, "LAME": f.LAME()} {
			t.Run(f.Name+" by "+encoder, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "sound.mp3")
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				for from, src := range map[string]driver.ImageSource{"bytes": {Data: data}, "a file": {URI: path}} {
					checkMP3Sound(t, readMP3(t, src), f)

					id++
					openPlayer(ta, id, src, false)
					ta.send(id, driver.AudioRequest{Command: driver.AudioPreload})
					if d := ta.wait(id, driver.AudioOpened, 10*time.Second, nil).Duration; (d - mp3tagtest.Length).Abs() > time.Millisecond {
						t.Errorf("a player of %s opened %v long, want %v", from, d, mp3tagtest.Length)
					}
					var file string
					onMain(func() { file = ta.audio.players[id].file })
					if file != "" {
						// What the player plays decodes to the audio alone too.
						withPool(func() {
							sound, _, code, message := decodeSound(file, time.Minute, driver.MaxDecodedBytes)
							if code != "" {
								t.Errorf("a player of %s: %s: %s", from, code, message)
								return
							}
							checkMP3Sound(t, sound, f)
							sound.buffer.Send(sel("release"))
							sound.format.Send(sel("release"))
						})
					} else if from == "bytes" || encoder == "ffmpeg" {
						t.Errorf("a player of %s plays no file of its own", from)
					}
					ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
					if _, err := os.Stat(file); file != "" && !os.IsNotExist(err) {
						t.Errorf("closing the player left its file: %v", err)
					}
				}
			})
		}
	}
}

// TestAnMP3WithoutAHeaderPlaysAsItIs keeps the delay of a file that does not tell it.
func TestAnMP3WithoutAHeaderPlaysAsItIs(t *testing.T) {
	newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	f := mp3tagtest.NoHeader
	samples := firstChannel(readMP3(t, driver.ImageSource{Data: f.Data}).buffer)
	if len(samples)%1152 != 0 {
		t.Errorf("decoded %d frames, want whole MPEG frames", len(samples))
	}
	if lag := mp3tagtest.Lag(samples, f.Rate, 0); lag < 500 {
		t.Errorf("the sound is %.2f frames late, want its encoder's delay", lag)
	}
}
