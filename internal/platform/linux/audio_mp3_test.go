//go:build linux && !android

package linux

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag/mp3tagtest"
)

// leftChannel is the left channel of decoded stereo PCM.
func leftChannel(pcm []byte) []float32 {
	samples := make([]float32, len(pcm)/soundFrameBytes)
	for i := range samples {
		samples[i] = *(*float32)(unsafe.Pointer(&pcm[i*soundFrameBytes]))
	}
	return samples
}

func checkLag(t *testing.T, what string, pcm []byte, from time.Duration, f mp3tagtest.File) {
	t.Helper()
	// Within a frame of the file, which can be several of the output's, and one of rounding.
	if lag := mp3tagtest.Lag(leftChannel(pcm), soundRate, from); math.Abs(lag) > 1+float64(soundRate)/float64(f.Rate) {
		t.Errorf("%s is %.2f frames late at %d Hz", what, lag, soundRate)
	}
}

func decodeMP3(t *testing.T, data []byte) []byte {
	t.Helper()
	pcm, cut, large, message := decodeSound(context.Background(), data, driver.MaxSoundDuration, driver.MaxDecodedBytes)
	if message != "" || cut || large {
		t.Fatalf("decodeSound: cut %v, large %v, %s", cut, large, message)
	}
	return pcm
}

// TestLinuxAudioMP3sPlayWithoutTheirEncodersDelay decodes MP3s as sounds, streams them as looping players do and opens them in playbin: ffmpeg's, whose header GStreamer does not go by, and the same as LAME writes them, which must not be trimmed twice.
func TestLinuxAudioMP3sPlayWithoutTheirEncodersDelay(t *testing.T) {
	if !loadSound() {
		t.Skip("GStreamer is unavailable")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: t.Name(), Width: 200, Height: 100})
	const frames = int(mp3tagtest.Length * soundRate / time.Second)
	const loopStart, loopEnd = 100 * time.Millisecond, 300 * time.Millisecond
	from, to := driver.AudioLoopFrames(loopStart, loopEnd, frames, soundRate)
	for _, f := range mp3tagtest.Files {
		for encoder, data := range map[string][]byte{"ffmpeg": f.Data, "LAME": f.LAME()} {
			t.Run(f.Name+" by "+encoder, func(t *testing.T) {
				pcm := decodeMP3(t, data)
				if got := len(pcm) / soundFrameBytes; got < frames-soundRate/f.Rate-1 || got > frames+soundRate/f.Rate+1 {
					t.Errorf("decoded %d frames, want %d", got, frames)
				}
				checkLag(t, "the sound", pcm, 0, f)
				checkLag(t, "the sound's loop", pcm[from*soundFrameBytes:to*soundFrameBytes], loopStart, f)

				path := filepath.Join(t.TempDir(), "track.mp3")
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				for name, src := range map[string]driver.ImageSource{"bytes": {Data: data}, "a file": {URI: path}} {
					p := &linuxPlayer{owner: w, audio: &linuxAudio{root: w}, source: src, volume: 1}
					d, message := openTrackDecoder(p.trackSourceURI(src))
					if d == nil {
						t.Fatal(message)
					}
					for _, at := range []int{0, from} {
						var got []byte
						for deadline := time.Now().Add(5 * time.Second); len(got) < (to-from)*soundFrameBytes && time.Now().Before(deadline); {
							pcm, end, ok := d.frames(at+len(got)/soundFrameBytes, to-from-len(got)/soundFrameBytes)
							if end || !ok {
								t.Fatalf("a track of %s ended at frame %d: %v", name, at+len(got)/soundFrameBytes, ok)
							}
							if len(pcm) == 0 {
								time.Sleep(time.Millisecond)
							}
							got = append(got, pcm...)
						}
						if len(got) != (to-from)*soundFrameBytes {
							t.Fatalf("a track of %s gave %d frames", name, len(got)/soundFrameBytes)
						}
						checkLag(t, "a track of "+name+" from "+trackTime(int64(at)).String(), got, trackTime(int64(at)), f)
					}
					d.close()
					p.file.close()

					w.onLoop(t, func() { p = &linuxPlayer{owner: w, audio: &linuxAudio{root: w}, source: src, volume: 1}; p.prepare() })
					var loaded bool
					for deadline := time.Now().Add(5 * time.Second); !loaded && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
						w.onLoop(t, func() {
							p.tick(time.Now())
							loaded = p.loaded
						})
					}
					var duration time.Duration
					w.onLoop(t, func() {
						duration = p.duration
						p.close()
					})
					if (duration - mp3tagtest.Length).Abs() > time.Millisecond {
						t.Errorf("a player of %s is %v long, want %v", name, duration, mp3tagtest.Length)
					}
				}
			})
		}
	}
}

// TestLinuxAudioMP3WithoutAHeaderPlaysAsItIs keeps the delay of a file that does not tell it.
func TestLinuxAudioMP3WithoutAHeaderPlaysAsItIs(t *testing.T) {
	if !loadSound() {
		t.Skip("GStreamer is unavailable")
	}
	pcm := decodeMP3(t, mp3tagtest.NoHeader.Data)
	if lag := mp3tagtest.Lag(leftChannel(pcm), soundRate, 0); lag < 500 {
		t.Errorf("the sound is %.2f frames late, want its encoder's delay", lag)
	}
}
