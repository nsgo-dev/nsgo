//go:build darwin && !ios

package apple

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/videoalpha/clips"
)

func countVideoReadyObservers(v *Video) int {
	n := 0
	videoReadyObservers.Range(func(_, raw any) bool {
		if obs, ok := raw.(videoReadyObserver); ok && obs.video == v {
			n++
		}
		return true
	})
	return n
}

func writeSilenceWAV(t *testing.T, path string, d time.Duration) {
	t.Helper()
	const rate = 8000
	samples := int(d.Seconds() * rate)
	b := make([]byte, 44+2*samples)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+2*samples))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], rate)
	binary.LittleEndian.PutUint32(b[28:], 2*rate)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*samples))
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeOffscreenWindow(width, height float64) (win, holder objc.ID) {
	const (
		borderless = 0
		buffered   = 2
	)
	win = ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), Rect(-2000, -2000, width, height), uint(borderless), uint(buffered), false)
	ffi.SendBool(win, sel("setReleasedWhenClosed:"), false)
	holder = ffi.GetIDOfRect(ffi.GetID(objc.ID(Class("NSView")), sel("alloc")), sel("initWithFrame:"), Rect(0, 0, width, height))
	ffi.SendBool(holder, sel("setWantsLayer:"), true)
	// Match the opacity-0 reveal pattern from #4670.
	ffi.SendFloat(holder, sel("setAlphaValue:"), float64(0))
	ffi.SendID(win, sel("setContentView:"), holder)
	ffi.SendID(win, sel("orderBack:"), objc.ID(0))
	return win, holder
}

func TestVideoFirstFrameReadyForDisplayAndSourceChange(t *testing.T) {
	dir := t.TempDir()
	clip1 := filepath.Join(dir, "clip1.mov")
	clip2 := filepath.Join(dir, "clip2.mov")
	if err := os.WriteFile(clip1, clips.HEVC, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clip2, clips.HEVCAlpha, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(holdMainLoop())

	var mu sync.Mutex
	var events []string
	var readyAtFirstFrame []bool
	var loadErr string
	var win, holder objc.ID
	var video *Video

	onMain(func() {
		if !loadAVFoundation() {
			return
		}
		win, holder = makeOffscreenWindow(160, 120)
		video = NewVideo(holder)
		video.Dispatch = func(ev driver.Event) {
			mu.Lock()
			defer mu.Unlock()
			switch ev.Kind {
			case driver.EventLoad:
				events = append(events, "load")
			case driver.EventFirstFrame:
				events = append(events, "first-frame")
				ready := video.layer != 0 && ffi.GetBool(video.layer, sel("isReadyForDisplay"))
				readyAtFirstFrame = append(readyAtFirstFrame, ready)
			case driver.EventError:
				loadErr = ev.Text
			}
		}
		video.Configure(&driver.VideoConfig{
			Source:           clip1,
			Paused:           false,
			Muted:            true,
			Repeat:           true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 50 * time.Millisecond,
		})
	})
	defer onMain(func() {
		if video != nil {
			video.Close()
		}
		if win != 0 {
			ffi.Send(win, sel("close"))
			ffi.Send(win, sel("release"))
		}
		if holder != 0 {
			ffi.Send(holder, sel("release"))
		}
	})
	if video == nil {
		t.Skip("AVFoundation unavailable")
	}

	waitFor := func(want []string) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			got := slices.Clone(events)
			errText := loadErr
			mu.Unlock()
			if errText != "" {
				t.Fatalf("video error: %s", errText)
			}
			if slices.Equal(got, want) {
				return
			}
		}
		mu.Lock()
		got := slices.Clone(events)
		mu.Unlock()
		t.Fatalf("timed out waiting for %v, got %v", want, got)
	}

	// First source (playing, opacity 0): load then first-frame.
	waitFor([]string{"load", "first-frame"})
	if got := countVideoReadyObservers(video); got != 0 {
		t.Fatalf("observer count after first frame = %d, want 0", got)
	}

	// Unrelated config change must not emit EventFirstFrame again.
	onMain(func() {
		video.Configure(&driver.VideoConfig{
			Source:           clip1,
			Paused:           false,
			Muted:            true,
			Volume:           0.5,
			Repeat:           true,
			Rate:             1,
			ResizeMode:       driver.Cover,
			ProgressInterval: 50 * time.Millisecond,
		})
	})
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	if got := slices.Clone(events); !slices.Equal(got, []string{"load", "first-frame"}) {
		mu.Unlock()
		t.Fatalf("unrelated config emitted extra events: %v", got)
	}
	mu.Unlock()

	// Source change (paused): must reset and emit load then first-frame again.
	onMain(func() {
		video.Configure(&driver.VideoConfig{
			Source:           clip2,
			Paused:           true,
			Muted:            true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 50 * time.Millisecond,
		})
	})
	waitFor([]string{"load", "first-frame", "load", "first-frame"})

	mu.Lock()
	ready := slices.Clone(readyAtFirstFrame)
	mu.Unlock()
	if !slices.Equal(ready, []bool{true, true}) {
		t.Fatalf("AVPlayerLayer.isReadyForDisplay at EventFirstFrame = %v, want [true true]", ready)
	}

	closed := video
	onMain(func() {
		video.Close()
		video = nil
	})
	if got := countVideoReadyObservers(closed); got != 0 {
		t.Errorf("leaked KVO observers after Close() = %d, want 0", got)
	}
}

func TestVideoFirstFrameAudioOnlyAndEarlyCloseDetachObserver(t *testing.T) {
	dir := t.TempDir()
	wav := filepath.Join(dir, "silence.wav")
	writeSilenceWAV(t, wav, 500*time.Millisecond)
	clip := filepath.Join(dir, "clip.mov")
	if err := os.WriteFile(clip, clips.HEVC, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(holdMainLoop())

	var mu sync.Mutex
	var loaded, firstFrames int
	var win, holder objc.ID
	var video *Video

	onMain(func() {
		if !loadAVFoundation() {
			return
		}
		win, holder = makeOffscreenWindow(120, 90)
		video = NewVideo(holder)
		video.Dispatch = func(ev driver.Event) {
			mu.Lock()
			defer mu.Unlock()
			switch ev.Kind {
			case driver.EventLoad:
				loaded++
			case driver.EventFirstFrame:
				firstFrames++
			}
		}
		video.Configure(&driver.VideoConfig{
			Source:           wav,
			Paused:           true,
			Muted:            true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 50 * time.Millisecond,
		})
	})
	defer onMain(func() {
		if video != nil {
			video.Close()
		}
		if win != 0 {
			ffi.Send(win, sel("close"))
			ffi.Send(win, sel("release"))
		}
		if holder != 0 {
			ffi.Send(holder, sel("release"))
		}
	})
	if video == nil {
		t.Skip("AVFoundation unavailable")
	}

	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		n := loaded
		mu.Unlock()
		if n > 0 {
			break
		}
	}
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	gotLoaded, gotFirst := loaded, firstFrames
	mu.Unlock()
	if gotLoaded != 1 || gotFirst != 0 {
		t.Fatalf("audio-only: loaded=%d firstFrames=%d, want 1, 0", gotLoaded, gotFirst)
	}

	// Switching to a video and closing immediately before first frame arrives must detach KVO cleanly.
	var closedVideo *Video
	onMain(func() {
		video.Configure(&driver.VideoConfig{
			Source:           clip,
			Paused:           true,
			Muted:            true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 50 * time.Millisecond,
		})
		closedVideo = video
		video.Close()
		video = nil
	})
	if got := countVideoReadyObservers(closedVideo); got != 0 {
		t.Fatalf("leaked KVO observers after Close() = %d, want 0", got)
	}
}

func TestVideoFirstFrameWithControls(t *testing.T) {
	clip := filepath.Join(t.TempDir(), "clip.mov")
	if err := os.WriteFile(clip, clips.HEVC, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(holdMainLoop())

	var mu sync.Mutex
	var events []string
	var readyAtFirstFrame bool
	var win, holder objc.ID
	var video *Video

	onMain(func() {
		if !loadAVFoundation() || !loadAVKit() {
			return
		}
		win, holder = makeOffscreenWindow(240, 160)
		video = NewVideo(holder)
		video.Dispatch = func(ev driver.Event) {
			mu.Lock()
			defer mu.Unlock()
			switch ev.Kind {
			case driver.EventLoad:
				events = append(events, "load")
			case driver.EventFirstFrame:
				events = append(events, "first-frame")
				readyAtFirstFrame = video.shown != 0 && ffi.GetBool(video.shown, sel("isReadyForDisplay"))
			}
		}
		video.Configure(&driver.VideoConfig{
			Source:           clip,
			Paused:           true,
			Muted:            true,
			Controls:         true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 50 * time.Millisecond,
		})
	})
	defer onMain(func() {
		if video != nil {
			video.Close()
		}
		if win != 0 {
			ffi.Send(win, sel("close"))
			ffi.Send(win, sel("release"))
		}
		if holder != 0 {
			ffi.Send(holder, sel("release"))
		}
	})
	if video == nil {
		t.Skip("AVFoundation/AVKit unavailable")
	}

	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		done := slices.Equal(events, []string{"load", "first-frame"})
		mu.Unlock()
		if done {
			break
		}
	}
	mu.Lock()
	got, ready := slices.Clone(events), readyAtFirstFrame
	mu.Unlock()
	if !slices.Equal(got, []string{"load", "first-frame"}) {
		t.Fatalf("controlled video events = %v, want [load first-frame]", got)
	}
	if !ready {
		t.Fatal("AVPlayerView.isReadyForDisplay = false at EventFirstFrame, want true")
	}

	closed := video
	onMain(func() {
		video.Close()
		video = nil
	})
	if got := countVideoReadyObservers(closed); got != 0 {
		t.Fatalf("leaked KVO observers after Close() = %d, want 0", got)
	}
}
