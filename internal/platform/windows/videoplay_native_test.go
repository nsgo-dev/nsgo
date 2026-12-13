//go:build windows

package windows

import (
	_ "embed"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// videoControlsClip has no audio, so media playback needs no sound endpoint. Regenerate with:
//
// ffmpeg -f lavfi -i testsrc2=size=32x24:rate=12:duration=8 -an -c:v libx264 -pix_fmt yuv420p -movflags +faststart testdata/video-controls.mp4
//
//go:embed testdata/video-controls.mp4
var videoControlsClip []byte

func TestVideoControlsReportAndHoldPlayback(t *testing.T) {
	source := filepath.Join(t.TempDir(), "controls.mp4")
	if err := os.WriteFile(source, videoControlsClip, 0600); err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 20)
	loads := make(chan struct{}, 1)
	ends := make(chan struct{}, 1)
	failures := make(chan error, 1)
	hwnd := startApp(t, "nsgo-video-controls-1358", func(cx *core.Scope) core.Node {
		return core.Video{Source: source, Muted: true, Controls: true, Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)}, OnLoad: func(core.VideoInfo) { signal(loads) }, OnPause: func(reason core.VideoPauseReason) {
			if reason != core.VideoPauseControls {
				events <- "wrong reason"
			} else {
				events <- "pause"
			}
		}, OnPlay: func() { events <- "play" }, OnEnd: func() { signal(ends) }, OnError: func(err error) {
			select {
			case failures <- err:
			default:
			}
		}}
	}, 320, 240)
	select {
	case <-loads:
	case err := <-failures:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("video did not load")
	}
	var vd *video
	onMain(t, hwnd, func(w *window) {
		for _, v := range w.views {
			if v != nil && v.video != nil {
				vd = v.video
				break
			}
		}
	})
	if vd == nil {
		t.Fatal("no native video")
	}
	const runThroughSkip = "Media Foundation ran the 8-second clip to its end at once: this session gives it no presentation clock"
	// Some sessions give Media Foundation no presentation clock, and it then runs a clip to its end as soon as it plays, before any control can pause it: an SSH session in session 0 of a VM without audio endpoints does, and so does the CI runner, where a virtual audio endpoint changes nothing. On a hosted runner the first play can also keep time and a later one run through, so a callback that does not come, or a play that is not playing, is checked against this too.
	ranThrough := func() bool {
		select {
		case <-ends:
			return true
		default:
		}
		var ended bool
		onMain(t, hwnd, func(*window) { ended = vd.engine != nil && uint32(vd.engine.call(meIsEnded)) != 0 })
		return ended
	}
	event := func(want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("event %s, want %s", got, want)
			}
		case <-time.After(3 * time.Second):
			if ranThrough() {
				t.Skip(runThroughSkip)
			}
			t.Fatalf("missing %s callback", want)
		}
	}
	quiet := func() {
		t.Helper()
		time.Sleep(100 * time.Millisecond)
		select {
		case got := <-events:
			t.Fatalf("unexpected callback %s", got)
		default:
		}
	}
	configure := func(change func(*driver.VideoConfig)) {
		onMain(t, hwnd, func(*window) { c := vd.config; change(&c); vd.configure(&c) })
	}
	check := func(playing bool) {
		t.Helper()
		var got bool
		onMain(t, hwnd, func(*window) { got = vd.playingNow() })
		if got != playing {
			if playing && ranThrough() {
				t.Skip(runThroughSkip)
			}
			t.Fatalf("playing=%v, want %v", got, playing)
		}
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var playing bool
		onMain(t, hwnd, func(*window) { playing = vd.playingNow() })
		if playing {
			break
		}
		if ranThrough() {
			t.Skip(runThroughSkip)
		}
		if time.Now().After(deadline) {
			t.Fatal("video did not start playing")
		}
	}
	time.Sleep(100 * time.Millisecond)
	if ranThrough() {
		t.Skip(runThroughSkip)
	}
	quiet()
	if ranThrough() {
		t.Skip(runThroughSkip)
	}
	click(t, hwnd, 20, 220)
	event("pause")
	configure(func(c *driver.VideoConfig) { c.Volume = .3 })
	quiet()
	check(false)
	click(t, hwnd, 20, 220)
	event("play")
	configure(func(c *driver.VideoConfig) { c.Paused = true })
	quiet()
	check(false)
	click(t, hwnd, 20, 220)
	event("play")
	configure(func(c *driver.VideoConfig) { c.Rate = 1.25 })
	quiet()
	check(true)
	configure(func(c *driver.VideoConfig) { c.Paused = false })
	quiet()
	configure(func(c *driver.VideoConfig) { c.Paused = true })
	quiet()
	check(false)
	if ranThrough() {
		t.Skip(runThroughSkip)
	}
	var target float64
	onMain(t, hwnd, func(*window) { _, duration := vd.times(); target = duration - .1; vd.seekTo(target, false) })
	configure(func(c *driver.VideoConfig) { c.Paused = false })
	select {
	case <-ends:
	case <-time.After(5 * time.Second):
		// A session with no display, such as one on a disconnected monitor, plays the clip with its clock standing still.
		var at float64
		onMain(t, hwnd, func(*window) { at, _ = vd.times() })
		if at <= target {
			t.Skip("Media Foundation's clock stood still at the seek: this session gives it no running presentation clock")
		}
		t.Fatal("video did not end")
	}
	quiet()
	click(t, hwnd, 20, 220)
	// The clip is already at its end before this click, so check only for a fresh End callback rather than meIsEnded, which would hide a broken replay.
	select {
	case got := <-events:
		if got != "play" {
			t.Fatalf("event %s, want play", got)
		}
	case <-time.After(3 * time.Second):
		select {
		case <-ends:
			t.Skip(runThroughSkip)
		default:
		}
		t.Fatalf("missing play callback")
	}
}

// signal sends on ch, a channel with room for one, without blocking: a callback runs on the engine's goroutine, and one that blocked would hold the engine, so the window could not close and the test could not end.
func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}
