package web

import (
	goimage "image"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMediaSessionPlaybackAndPositionState(t *testing.T) {
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	if got := mediaSessionPlaybackState(nil); got != "none" {
		t.Fatalf("nil playbackState = %q, want none", got)
	}
	paused := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Duration: time.Minute,
			Position: 12 * time.Second,
			Rate:     0,
		},
	}
	if got := mediaSessionPlaybackState(paused); got != "paused" {
		t.Errorf("paused playbackState = %q, want paused", got)
	}
	dur, pos, rate, ok := mediaSessionPositionState(paused, at.Add(15*time.Second))
	if !ok || dur != 60 || pos != 12 || rate != 1 {
		t.Errorf("paused positionState = (%v, %v, %v, %v), want (60, 12, 1, true)", dur, pos, rate, ok)
	}

	playing := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Duration: time.Minute,
			Position: 10 * time.Second,
			Rate:     2,
		},
	}
	if got := mediaSessionPlaybackState(playing); got != "playing" {
		t.Errorf("playing playbackState = %q, want playing", got)
	}
	dur, pos, rate, ok = mediaSessionPositionState(playing, at.Add(10*time.Second))
	if !ok || dur != 60 || pos != 30 || rate != 2 {
		t.Errorf("playing positionState = (%v, %v, %v, %v), want (60, 30, 2, true)", dur, pos, rate, ok)
	}
	_, pos, _, ok = mediaSessionPositionState(playing, at.Add(time.Minute))
	if !ok || pos != 60 {
		t.Errorf("clamped position = (%v, %v), want (60, true)", pos, ok)
	}

	live := &driver.NowPlayingUpdate{
		At:   at,
		Info: driver.NowPlaying{Duration: 0, Position: 5 * time.Second, Rate: 1},
	}
	if _, _, _, ok := mediaSessionPositionState(live, at); ok {
		t.Error("live stream should not produce a finite positionState")
	}
}

func TestMediaSessionActionMappingAndEnabling(t *testing.T) {
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	update := &driver.NowPlayingUpdate{
		At:              at,
		HandlesCommands: true,
		Info: driver.NowPlaying{
			Duration: 2 * time.Minute,
			Position: 30 * time.Second,
			Rate:     1,
			Commands: []driver.MediaCommandKind{
				driver.MediaTogglePlayPause,
				driver.MediaStop,
				driver.MediaPrevious,
				driver.MediaNext,
				driver.MediaSkipBackward,
				driver.MediaSkipForward,
				driver.MediaSeek,
			},
		},
	}
	enabled := mediaSessionEnabledActions(update)
	for _, action := range mediaSessionActions {
		if !enabled[action] {
			t.Errorf("action %q disabled, want enabled", action)
		}
	}

	// Play and Pause fall back to MediaTogglePlayPause when only Toggle is listed.
	for _, action := range []string{"play", "pause"} {
		cmd, ok := mediaSessionActionCommand(update, action, 0, false, 0, false, at)
		if !ok || cmd.Kind != driver.MediaTogglePlayPause {
			t.Errorf("%s -> (%+v, %v), want MediaTogglePlayPause", action, cmd, ok)
		}
	}
	cases := []struct {
		action string
		want   driver.MediaCommandKind
	}{
		{"stop", driver.MediaStop},
		{"previoustrack", driver.MediaPrevious},
		{"nexttrack", driver.MediaNext},
		{"seekbackward", driver.MediaSkipBackward},
		{"seekforward", driver.MediaSkipForward},
	}
	for _, tc := range cases {
		cmd, ok := mediaSessionActionCommand(update, tc.action, 0, false, 0, false, at)
		if !ok || cmd.Kind != tc.want {
			t.Errorf("%s -> (%+v, %v), want %v", tc.action, cmd, ok, tc.want)
		}
	}
	// seekto clamps to duration and rejects negative values.
	if _, ok := mediaSessionActionCommand(update, "seekto", -5, true, 0, false, at); ok {
		t.Error("negative seekto should be ignored")
	}
	cmd, ok := mediaSessionActionCommand(update, "seekto", 45, true, 0, false, at)
	if !ok || cmd.Kind != driver.MediaSeek || cmd.Position != 45*time.Second {
		t.Errorf("seekto(45) -> (%+v, %v), want Seek 45s", cmd, ok)
	}
	cmd, ok = mediaSessionActionCommand(update, "seekto", 500, true, 0, false, at)
	if !ok || cmd.Kind != driver.MediaSeek || cmd.Position != 2*time.Minute {
		t.Errorf("seekto(500) -> (%+v, %v), want Seek 2m", cmd, ok)
	}

	// Without HandlesCommands, every action is disabled.
	noHandlers := *update
	noHandlers.HandlesCommands = false
	for _, action := range mediaSessionActions {
		if mediaSessionEnabledActions(&noHandlers)[action] {
			t.Errorf("action %q enabled without handlers", action)
		}
	}
}

func TestWebNowPlayingArtworkEqualityAndMIME(t *testing.T) {
	px1 := goimage.NewRGBA(goimage.Rect(0, 0, 2, 2))
	px2 := goimage.NewRGBA(goimage.Rect(0, 0, 2, 2))
	px1.Pix[0], px2.Pix[0] = 10, 10
	if !sameWebNowPlayingArtwork(&driver.ImageSource{Pixels: px1}, &driver.ImageSource{Pixels: px2}) {
		t.Error("identical pixels should compare equal")
	}
	px2.Pix[0] = 20
	if sameWebNowPlayingArtwork(&driver.ImageSource{Pixels: px1}, &driver.ImageSource{Pixels: px2}) {
		t.Error("distinct pixels should not compare equal")
	}

	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0}
	if got := sniffArtworkMIME(driver.ImageSource{Data: pngBytes}); got != "image/png" {
		t.Errorf("PNG MIME = %q, want image/png", got)
	}
	if got := sniffArtworkMIME(driver.ImageSource{Data: []byte{0xff, 0xd8, 0xff, 0xe0}}); got != "image/jpeg" {
		t.Errorf("JPEG MIME = %q, want image/jpeg", got)
	}
	if got := sniffArtworkMIME(driver.ImageSource{Data: []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")}); got != "image/svg+xml" {
		t.Errorf("SVG MIME = %q, want image/svg+xml", got)
	}
}
