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
					checkMP3Track(t, w, name, src, f, 0, from)
					checkMP3Player(t, w, name, src)
				}
			})
		}
	}
}

// checkMP3Track streams src as a looping player does, from each of the frames froms in turn, and checks that it plays f's audio from there on.
func checkMP3Track(t *testing.T, w *window, name string, src driver.ImageSource, f mp3tagtest.File, froms ...int) {
	t.Helper()
	const want = soundRate / 5
	p := &linuxPlayer{owner: w, audio: &linuxAudio{root: w}, source: src, volume: 1}
	defer p.file.close()
	d, message := openTrackDecoder(p.trackSourceURI(src))
	if d == nil {
		t.Fatalf("a track of %s: %s", name, message)
	}
	defer d.close()
	for _, at := range froms {
		var got []byte
		for deadline := time.Now().Add(5 * time.Second); len(got) < want*soundFrameBytes && time.Now().Before(deadline); {
			pcm, end, ok := d.frames(at+len(got)/soundFrameBytes, want-len(got)/soundFrameBytes)
			if end || !ok {
				t.Fatalf("a track of %s ended at frame %d: %v", name, at+len(got)/soundFrameBytes, ok)
			}
			if len(pcm) == 0 {
				time.Sleep(time.Millisecond)
			}
			got = append(got, pcm...)
		}
		if len(got) != want*soundFrameBytes {
			t.Fatalf("a track of %s gave %d frames", name, len(got)/soundFrameBytes)
		}
		checkLag(t, "a track of "+name+" from "+trackTime(int64(at)).String(), got, trackTime(int64(at))%mp3tagtest.RepeatPeriod, f)
	}
}

// loadMP3Player opens src in playbin.
func loadMP3Player(t *testing.T, w *window, name string, src driver.ImageSource) *linuxPlayer {
	t.Helper()
	var p *linuxPlayer
	w.onLoop(t, func() {
		p = &linuxPlayer{owner: w, audio: &linuxAudio{root: w}, source: src, volume: 1}
		p.prepare()
	})
	t.Cleanup(func() { w.onLoop(t, p.close) })
	awaitMP3Player(t, w, p, "load "+name, func() bool { return p.loaded })
	return p
}

func awaitMP3Player(t *testing.T, w *window, p *linuxPlayer, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var ok bool
		w.onLoop(t, func() {
			p.tick(time.Now())
			ok = done()
		})
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("a player did not %s", what)
		}
	}
}

func checkMP3Player(t *testing.T, w *window, name string, src driver.ImageSource) {
	t.Helper()
	p := loadMP3Player(t, w, name, src)
	var duration time.Duration
	w.onLoop(t, func() { duration = p.duration })
	if (duration - mp3tagtest.Length).Abs() > time.Millisecond {
		t.Errorf("a player of %s is %v long, want %v", name, duration, mp3tagtest.Length)
	}
}

// TestLinuxAudioMP3StreamsPlayWithoutTheirEncodersDelay streams ffmpeg's MP3s from servers with and without ranges, and checks them like the local files.
func TestLinuxAudioMP3StreamsPlayWithoutTheirEncodersDelay(t *testing.T) {
	if !loadSound() || !gstFeature("souphttpsrc") {
		t.Skip("GStreamer or its HTTP source is unavailable")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: t.Name(), Width: 200, Height: 100})
	const from = soundRate / 10
	for i, f := range mp3tagtest.Files {
		for _, how := range mp3tagtest.Servings {
			if i > 0 && how != mp3tagtest.Ranges && how != mp3tagtest.NoRanges {
				continue
			}
			t.Run(f.Name+" with "+string(how), func(t *testing.T) {
				src := driver.ImageSource{URI: mp3tagtest.Serve(t, f.Data, how)}
				froms := []int{0, from, 0}
				if how == mp3tagtest.NoRanges {
					froms = froms[:1] // GStreamer cannot seek there.
				}
				checkMP3Track(t, w, string(how), src, f, froms...)
				checkMP3Player(t, w, string(how), src)
			})
		}
	}
	t.Run("a long one", func(t *testing.T) {
		const n = 400
		f := mp3tagtest.Repeated(n)
		src := driver.ImageSource{URI: mp3tagtest.Serve(t, f.Data, mp3tagtest.Ranges)}
		period := int(mp3tagtest.RepeatPeriod * soundRate / time.Second)
		checkMP3Track(t, w, "a long MP3", src, f, 0, 300*period+from, 0)
		p := loadMP3Player(t, w, "a long MP3", src)
		const at = 300*mp3tagtest.RepeatPeriod + 50*time.Millisecond
		w.onLoop(t, func() { p.command(&driver.AudioRequest{Command: driver.AudioSeek, Position: at}) })
		awaitMP3Player(t, w, p, "seek", func() bool { return p.appliedSeeks == p.seeks })
		w.onLoop(t, func() {
			if want := n*mp3tagtest.RepeatPeriod - (mp3tagtest.RepeatPeriod - mp3tagtest.Length); (p.duration - want).Abs() > time.Millisecond {
				t.Errorf("the player is %v long, want %v", p.duration, want)
			}
			if got := p.timestamp(); (got - at).Abs() > time.Millisecond {
				t.Errorf("sought to %v, want %v", got, at)
			}
		})
	})
}

// TestLinuxAudioLiveMP3PlaysOn plays an endless stream past the end of the file its header is from.
func TestLinuxAudioLiveMP3PlaysOn(t *testing.T) {
	if !loadSound() || !gstFeature("souphttpsrc") {
		t.Skip("GStreamer or its HTTP source is unavailable")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: t.Name(), Width: 200, Height: 100})
	d, message := openTrackDecoder(mp3tagtest.ServeLive(t, mp3tagtest.Files[0]))
	if d == nil {
		t.Fatal(message)
	}
	defer d.close()
	var got []byte
	for deadline := time.Now().Add(10 * time.Second); len(got) < soundRate*soundFrameBytes && time.Now().Before(deadline); {
		pcm, end, ok := d.frames(len(got)/soundFrameBytes, soundRate/10)
		if end || !ok {
			t.Fatalf("the stream ended after %d frames: %v", len(got)/soundFrameBytes, ok)
		}
		if len(pcm) == 0 {
			time.Sleep(time.Millisecond)
		}
		got = append(got, pcm...)
	}
	if len(got) < soundRate*soundFrameBytes {
		t.Fatalf("the stream gave %d frames", len(got)/soundFrameBytes)
	}
	var sum float64
	last := leftChannel(got[len(got)/2:])
	for _, s := range last {
		sum += float64(s) * float64(s)
	}
	if math.Sqrt(sum/float64(len(last))) < 0.01 {
		t.Error("the stream went silent")
	}
	loadMP3Player(t, w, "a live stream", driver.ImageSource{URI: mp3tagtest.ServeLive(t, mp3tagtest.Files[0])})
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
