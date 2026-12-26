//go:build darwin && !ios

package apple

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag/mp3tagtest"
)

// tapped is what the item tapItem taps plays since it last jumped, from about its time start on, at rate, with the silence around it. AVFoundation taps at the output's rate or the file's.
var tapped struct {
	sync.Mutex
	prepare, process uintptr
	rate             int
	start, end       time.Duration
	samples          []float32
	// played is the range of the last frames, here as AVFoundation fills it by an address that a goroutine's stack could leave.
	played cmTimeRange
}

func prepareTap(_ uintptr, _ int64, format *float64) uintptr {
	tapped.Lock()
	defer tapped.Unlock()
	tapped.rate = int(*format) // AudioStreamBasicDescription starts with the rate.
	return 0
}

func recordTap(tap uintptr, frames int64, _ uint32, list unsafe.Pointer, framesOut *int64, flags *uint32) uintptr {
	tapped.Lock()
	defer tapped.Unlock()
	if mtTap.getSource(tap, frames, list, flags, uintptr(unsafe.Pointer(&tapped.played)), framesOut) != 0 {
		return 0
	}
	buffer := (*mtAudioBuffer)(unsafe.Add(list, 8))
	channels, n := int(buffer.channels), int(*framesOut)
	at, length := tapped.played.Start.duration(), tapped.played.Duration.duration()
	if n <= 0 || length <= 0 || buffer.data == nil {
		return 0 // before the item starts, and well after it ended
	}
	if len(tapped.samples) == 0 || (at-tapped.end).Abs() > 5*time.Millisecond {
		tapped.start, tapped.samples = at, nil
	}
	// The range is what AVFoundation's time stretching read, 81 or 93 ms at 48 kHz for each 4096 frames it gave, and it goes on after the end. So every frame counts, and the silence around the sound tells where that starts and ends.
	samples := unsafe.Slice((*float32)(buffer.data), n*channels)
	for i := range n {
		tapped.samples = append(tapped.samples, samples[i*channels])
	}
	tapped.end = at + length
	return 0
}

// tapItem has the loaded item record what it plays.
func tapItem(t *testing.T, item objc.ID) {
	t.Helper()
	if !loadMonoAudioTap() {
		t.Skip("MediaToolbox is not available")
	}
	if tapped.process == 0 {
		tapped.prepare, tapped.process = purego.NewCallback(prepareTap), purego.NewCallback(recordTap)
	}
	tapped.Lock()
	tapped.start, tapped.end, tapped.samples = 0, 0, nil
	tapped.Unlock()
	onMain(func() {
		tracks := item.Send(sel("asset")).Send(sel("tracksWithMediaType:"), avName("AVMediaTypeAudio"))
		params := objc.ID(Class("AVMutableAudioMixInputParameters")).Send(sel("audioMixInputParametersWithTrack:"), tracks.Send(sel("firstObject")))
		// MTAudioProcessingTapCallbacks, as applyItemMono fills it.
		var callbacks [52]byte
		binary.LittleEndian.PutUint64(callbacks[28:], uint64(tapped.prepare))
		binary.LittleEndian.PutUint64(callbacks[44:], uint64(tapped.process))
		var tap uintptr
		if mtTap.create(0, &callbacks, 1<<1, &tap) != 0 {
			return
		}
		params.Send(sel("setAudioTapProcessor:"), objc.ID(tap))
		Release(tap)
		mix := objc.ID(Class("AVMutableAudioMix")).Send(sel("audioMix"))
		mix.Send(sel("setInputParameters:"), objc.ID(Class("NSArray")).Send(sel("arrayWithObject:"), params))
		item.Send(sel("setAudioMix:"), mix)
	})
}

// tapPlayer has the loaded player id record what it plays.
func tapPlayer(ta *testAudio, id uint32) {
	ta.t.Helper()
	var item objc.ID
	onMain(func() { item = ta.audio.players[id].item })
	tapItem(ta.t, item)
}

// tappedSound is what the item played between the silence before and after it, the length of that before it, and the length of the sound.
func tappedSound() (sound []float32, silence, length time.Duration) {
	tapped.Lock()
	defer tapped.Unlock()
	first, last := -1, -1
	for i, s := range tapped.samples {
		if s != 0 {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return nil, 0, 0
	}
	long := func(frames int) time.Duration {
		return time.Duration(float64(frames) / float64(tapped.rate) * float64(time.Second))
	}
	return tapped.samples[first : last+1], long(first), long(last + 1 - first)
}

// checkTapped checks that the player played the signal, which starts over every RepeatPeriod, in step with the times it gave, from at on.
func checkTapped(t *testing.T, at time.Duration) {
	t.Helper()
	sound, _, length := tappedSound()
	tapped.Lock()
	start, rate := tapped.start, tapped.rate
	tapped.Unlock()
	if length < 100*time.Millisecond || (start-at).Abs() > 60*time.Millisecond {
		t.Errorf("played %v from about %v, want the signal from %v", length, start, at)
		return
	}
	lag := mp3tagtest.Lag(sound[:min(len(sound), rate*300/1000)], rate, at%mp3tagtest.RepeatPeriod)
	if late := time.Duration(lag / float64(rate) * float64(time.Second)); late.Abs() > 2*time.Millisecond {
		t.Errorf("the player is %v late in the %v from %v", late, length, at)
	}
}

func streamed(ta *testAudio, id uint32) (changed bool) {
	onMain(func() { changed = ta.audio.players[id].resource != nil })
	return changed
}

// TestMP3StreamsPlayWithoutTheirEncodersDelay streams ffmpeg's MP3s from servers with and without ranges, and compares what plays with the signal and with the same file played locally.
func TestMP3StreamsPlayWithoutTheirEncodersDelay(t *testing.T) {
	ta := newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	id := uint32(0)
	for i, f := range mp3tagtest.Files {
		id++
		openPlayer(ta, id, driver.ImageSource{Data: f.Data}, false)
		ta.send(id, driver.AudioRequest{Command: driver.AudioPreload})
		ta.wait(id, driver.AudioOpened, 10*time.Second, nil)
		tapPlayer(ta, id)
		ta.send(id, driver.AudioRequest{Command: driver.AudioResume})
		ta.wait(id, driver.AudioEnded, 5*time.Second, nil)
		_, local, _ := tappedSound()
		ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
		for _, how := range mp3tagtest.Servings {
			if i > 0 && how != mp3tagtest.Ranges && how != mp3tagtest.NoRanges {
				continue
			}
			t.Run(f.Name+" with "+string(how), func(t *testing.T) {
				id++
				openPlayer(ta, id, driver.ImageSource{URI: mp3tagtest.Serve(t, f.Data, how)}, false)
				defer ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
				ta.send(id, driver.AudioRequest{Command: driver.AudioPreload})
				if d := ta.wait(id, driver.AudioOpened, 10*time.Second, nil).Duration; (d - mp3tagtest.Length).Abs() > time.Millisecond {
					t.Errorf("opened %v long, want %v", d, mp3tagtest.Length)
				}
				if !streamed(ta, id) {
					t.Error("plays the file as it is")
				}
				tapPlayer(ta, id)
				ta.send(id, driver.AudioRequest{Command: driver.AudioResume})
				var last time.Duration
				ta.wait(id, driver.AudioEnded, 5*time.Second, func(e driver.AudioEvent) { last = max(last, e.Position) })
				if last > mp3tagtest.Length {
					t.Errorf("reported %v, past its end", last)
				}
				checkTapped(t, 0)
				_, silence, length := tappedSound()
				if (length - mp3tagtest.Length).Abs() > 2*time.Millisecond {
					t.Errorf("played %v, want %v", length, mp3tagtest.Length)
				}
				if (silence - local).Abs() > 2*time.Millisecond {
					t.Errorf("started after %v of silence, the local file after %v", silence, local)
				}
			})
		}
	}
}

// TestAStreamedMP3OpensInAFreshProcess opens a stream before anything else: what the other tests load hides a delegate that AVFoundation cannot ask about its protocols.
func TestAStreamedMP3OpensInAFreshProcess(t *testing.T) {
	const stream = "^TestAStreamedMP3SeeksAcrossTheFile$/^ranges$"
	out, err := exec.Command(os.Args[0], "-test.run", stream, "-test.timeout", "1m").CombinedOutput()
	if err != nil {
		t.Errorf("%v: %s", err, out[:min(len(out), 2000)])
	}
}

// TestAStreamedMP3SeeksAcrossTheFile plays from the middle of a file too long to load at once.
func TestAStreamedMP3SeeksAcrossTheFile(t *testing.T) {
	ta := newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	const n, at = 2000, 1500*mp3tagtest.RepeatPeriod + 50*time.Millisecond
	f := mp3tagtest.Repeated(n)
	for i, how := range []mp3tagtest.Serving{mp3tagtest.Ranges, mp3tagtest.NoRanges} {
		t.Run(string(how), func(t *testing.T) {
			id := uint32(i + 1)
			openPlayer(ta, id, driver.ImageSource{URI: mp3tagtest.Serve(t, f.Data, how)}, false)
			defer ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
			ta.send(id, driver.AudioRequest{Command: driver.AudioPreload})
			want := n*mp3tagtest.RepeatPeriod - (mp3tagtest.RepeatPeriod - mp3tagtest.Length)
			if d := ta.wait(id, driver.AudioOpened, 10*time.Second, nil).Duration; (d - want).Abs() > time.Millisecond {
				t.Errorf("opened %v long, want %v", d, want)
			}
			tapPlayer(ta, id)
			ta.send(id, driver.AudioRequest{Command: driver.AudioSeek, Position: at})
			ta.send(id, driver.AudioRequest{Command: driver.AudioResume})
			for ta.wait(id, driver.AudioProgress, 10*time.Second, nil).Position < at+400*time.Millisecond {
			}
			checkTapped(t, at)
		})
	}
}

// TestAStreamedMP3LoopsAtItsLoopPoints repeats the region of a streamed MP3 that was authored, as TestAPlayerLoopsAtItsLoopEnd does a file's.
func TestAStreamedMP3LoopsAtItsLoopPoints(t *testing.T) {
	ta := newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	const start, end = 100 * time.Millisecond, 300 * time.Millisecond
	for i, how := range []mp3tagtest.Serving{mp3tagtest.Ranges, mp3tagtest.NoRanges} {
		id := uint32(i + 1)
		ta.send(id, driver.AudioRequest{Command: driver.AudioOpen, Source: driver.ImageSource{URI: mp3tagtest.Serve(t, mp3tagtest.Files[1].Data, how)},
			Loop: true, LoopStart: start, LoopEnd: end, Volume: 0.01, Rate: 1, ProgressInterval: 20 * time.Millisecond})
		ta.send(id, driver.AudioRequest{Command: driver.AudioResume})
		ta.wait(id, driver.AudioPlaying, 10*time.Second, nil)
		var last time.Duration
		for deadline, laps := time.Now().Add(5*time.Second), 0; laps < 3; {
			if time.Now().After(deadline) {
				t.Fatalf("%s: repeated %d times before the deadline", how, laps)
			}
			e := ta.wait(id, driver.AudioProgress, 5*time.Second, func(e driver.AudioEvent) {
				if e.Phase == driver.AudioEnded {
					t.Fatalf("%s: a looping player ended", how)
				}
			})
			if e.Position > end+20*time.Millisecond {
				t.Errorf("%s: played on to %v, past its loop end", how, e.Position)
			}
			if e.Position < last {
				if e.Position < start-20*time.Millisecond {
					t.Errorf("%s: a repeat started at %v", how, e.Position)
				}
				laps++
			}
			last = e.Position
		}
		ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
	}
}

// TestOtherStreamsPlayAsTheyAre leaves AVFoundation its own requests for what mp3tag does not change: a live stream, which has no length, LAME's file, one without a header and another format.
func TestOtherStreamsPlayAsTheyAre(t *testing.T) {
	ta := newTestAudio(t)
	if !loadAudio() {
		t.Skip("AVFoundation is not available")
	}
	id := uint32(0)
	for name, uri := range map[string]string{
		"a live stream": mp3tagtest.ServeLive(t, mp3tagtest.Files[0]),
		"LAME's file":   mp3tagtest.Serve(t, mp3tagtest.Files[0].LAME(), mp3tagtest.Ranges),
		"no header":     mp3tagtest.Serve(t, mp3tagtest.NoHeader.Data, mp3tagtest.Ranges),
		"no audio":      mp3tagtest.Serve(t, bytes.Repeat([]byte("ID3"), 100), mp3tagtest.Ranges),
	} {
		id++
		openPlayer(ta, id, driver.ImageSource{URI: uri}, false)
		ta.send(id, driver.AudioRequest{Command: driver.AudioResume})
		phase := driver.AudioPlaying
		if name == "no audio" {
			phase = driver.AudioFailure
		}
		e := ta.wait(id, phase, 15*time.Second, nil)
		if phase == driver.AudioFailure && e.Error != driver.AudioNetwork {
			t.Errorf("%s: failed with %s", name, e.Error)
		}
		if streamed(ta, id) {
			t.Errorf("%s: does not play as it is", name)
		}
		if name == "a live stream" {
			ta.wait(id, driver.AudioProgress, 5*time.Second, nil)
		}
		ta.send(id, driver.AudioRequest{Command: driver.AudioClose})
	}
}
