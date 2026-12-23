package linux

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMPRISBusNameSanitization(t *testing.T) {
	cases := []struct {
		appID    string
		pid      int
		instance uint64
		want     string
	}{
		{"dev.oneo.player", 1234, 0, "org.mpris.MediaPlayer2.dev_oneo_player.instance1234"},
		{"", 42, 0, "org.mpris.MediaPlayer2.nsgo.instance42"},
		{"123app", 99, 0, "org.mpris.MediaPlayer2.nsgo_123app.instance99"},
		{"my-app", 7, 2, "org.mpris.MediaPlayer2.my-app.instance7_2"},
	}
	for _, tc := range cases {
		got := mprisBusName(tc.appID, tc.pid, tc.instance)
		if got != tc.want {
			t.Errorf("mprisBusName(%q, %d, %d) = %q, want %q", tc.appID, tc.pid, tc.instance, got, tc.want)
		}
		if !strings.HasPrefix(got, mprisBusPrefix) {
			t.Errorf("%q missing MPRIS prefix", got)
		}
	}
}

func TestMPRISStateRateAndPosition(t *testing.T) {
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	if got := mprisPlaybackStatus(nil); got != "Stopped" {
		t.Fatalf("nil status = %q, want Stopped", got)
	}
	paused := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Duration: time.Minute,
			Position: 10 * time.Second,
			Rate:     0,
		},
	}
	if got := mprisPlaybackStatus(paused); got != "Paused" {
		t.Errorf("paused status = %q, want Paused", got)
	}
	rate, minRate, maxRate := mprisRate(paused)
	if rate != 1.0 || minRate != 1.0 || maxRate != 1.0 {
		t.Errorf("paused rate = (%v, %v, %v), want (1, 1, 1)", rate, minRate, maxRate)
	}
	if got := mprisPosition(paused, at.Add(20*time.Second)); got != 10*time.Second {
		t.Errorf("paused position = %v, want 10s", got)
	}

	playing := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Duration: time.Minute,
			Position: 10 * time.Second,
			Rate:     1.5,
		},
	}
	if got := mprisPlaybackStatus(playing); got != "Playing" {
		t.Errorf("playing status = %q, want Playing", got)
	}
	rate, minRate, maxRate = mprisRate(playing)
	if rate != 1.5 || minRate != 1.0 || maxRate != 1.5 {
		t.Errorf("playing rate = (%v, %v, %v), want (1.5, 1, 1.5)", rate, minRate, maxRate)
	}
	if got := mprisPosition(playing, at.Add(10*time.Second)); got != 25*time.Second {
		t.Errorf("playing position = %v, want 25s", got)
	}
	if got := mprisPosition(playing, at.Add(time.Minute)); got != time.Minute {
		t.Errorf("clamped position = %v, want 1m", got)
	}
}

func TestMPRISResolveMethodAndCapabilities(t *testing.T) {
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	trackID := "/org/nsgo/nowplaying/track/1"

	// Toggle-only player maps Play, Pause, and PlayPause to MediaTogglePlayPause.
	toggleOnly := &driver.NowPlayingUpdate{
		At:              at,
		HandlesCommands: true,
		Info: driver.NowPlaying{
			Duration: time.Minute,
			Position: 15 * time.Second,
			Commands: []driver.MediaCommandKind{driver.MediaTogglePlayPause, driver.MediaSeek},
		},
	}
	caps := mprisCapabilities(toggleOnly)
	if !caps.CanControl || !caps.CanPlay || !caps.CanPause || !caps.CanSeek || caps.CanGoNext || caps.CanGoPrevious {
		t.Fatalf("toggleOnly caps = %+v", caps)
	}
	for _, method := range []string{"Play", "Pause", "PlayPause"} {
		cmd, ok := mprisResolveMethod(toggleOnly, method, trackID, "", 0, at)
		if !ok || cmd.Kind != driver.MediaTogglePlayPause {
			t.Errorf("%s -> (%+v, %v), want MediaTogglePlayPause", method, cmd, ok)
		}
	}

	// Relative Seek clamps to [0, Duration].
	cmd, ok := mprisResolveMethod(toggleOnly, "Seek", trackID, "", (10 * time.Second).Microseconds(), at)
	if !ok || cmd.Kind != driver.MediaSeek || cmd.Position != 25*time.Second {
		t.Errorf("Seek(+10s) -> (%+v, %v), want Seek 25s", cmd, ok)
	}
	cmd, ok = mprisResolveMethod(toggleOnly, "Seek", trackID, "", (-30 * time.Second).Microseconds(), at)
	if !ok || cmd.Kind != driver.MediaSeek || cmd.Position != 0 {
		t.Errorf("Seek(-30s) -> (%+v, %v), want Seek 0", cmd, ok)
	}

	// SetPosition requires matching TrackId and in-bounds position.
	if _, ok := mprisResolveMethod(toggleOnly, "SetPosition", trackID, "/other/track", (20 * time.Second).Microseconds(), at); ok {
		t.Error("SetPosition with mismatched trackID should be ignored")
	}
	if _, ok := mprisResolveMethod(toggleOnly, "SetPosition", trackID, trackID, -1, at); ok {
		t.Error("SetPosition with negative position should be ignored")
	}
	if _, ok := mprisResolveMethod(toggleOnly, "SetPosition", trackID, trackID, (2 * time.Minute).Microseconds(), at); ok {
		t.Error("SetPosition past duration should be ignored")
	}
	cmd, ok = mprisResolveMethod(toggleOnly, "SetPosition", trackID, trackID, (42 * time.Second).Microseconds(), at)
	if !ok || cmd.Kind != driver.MediaSeek || cmd.Position != 42*time.Second {
		t.Errorf("SetPosition(42s) -> (%+v, %v), want Seek 42s", cmd, ok)
	}

	// Skip-only fallback on Seek when MediaSeek is not listed.
	skipOnly := &driver.NowPlayingUpdate{
		At:              at,
		HandlesCommands: true,
		Info: driver.NowPlaying{
			Rate:     1,
			Commands: []driver.MediaCommandKind{driver.MediaPlay, driver.MediaPause, driver.MediaSkipForward, driver.MediaSkipBackward},
		},
	}
	if cmd, ok := mprisResolveMethod(skipOnly, "PlayPause", trackID, "", 0, at); !ok || cmd.Kind != driver.MediaPause {
		t.Errorf("PlayPause while playing -> (%+v, %v), want MediaPause", cmd, ok)
	}
	if cmd, ok := mprisResolveMethod(skipOnly, "Seek", trackID, "", 15_000_000, at); !ok || cmd.Kind != driver.MediaSkipForward {
		t.Errorf("Seek(+15s) skip fallback -> (%+v, %v), want MediaSkipForward", cmd, ok)
	}
	if cmd, ok := mprisResolveMethod(skipOnly, "Seek", trackID, "", -15_000_000, at); !ok || cmd.Kind != driver.MediaSkipBackward {
		t.Errorf("Seek(-15s) skip fallback -> (%+v, %v), want MediaSkipBackward", cmd, ok)
	}

	// Without HandlesCommands, nothing is advertised or dispatched.
	noHandlers := *toggleOnly
	noHandlers.HandlesCommands = false
	if c := mprisCapabilities(&noHandlers); c != (mprisCaps{}) {
		t.Errorf("without handlers caps = %+v, want all false", c)
	}
	if _, ok := mprisResolveMethod(&noHandlers, "Play", trackID, "", 0, at); ok {
		t.Error("Play should not dispatch without handlers")
	}
}

func TestMPRISArtworkEqualityAndSeeked(t *testing.T) {
	px1 := image.NewRGBA(image.Rect(0, 0, 2, 2))
	px1.Pix[0] = 42
	px2 := image.NewRGBA(image.Rect(0, 0, 2, 2))
	px2.Pix[0] = 42
	if !sameMPRISArtwork(&driver.ImageSource{Pixels: px1}, &driver.ImageSource{Pixels: px2}) {
		t.Error("identical pixel buffers should compare equal")
	}
	px2.Pix[0] = 99
	if sameMPRISArtwork(&driver.ImageSource{Pixels: px1}, &driver.ImageSource{Pixels: px2}) {
		t.Error("different pixel buffers should not compare equal")
	}

	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	u1 := &driver.NowPlayingUpdate{At: at, Info: driver.NowPlaying{Title: "A", Duration: time.Minute, Position: 10 * time.Second, Rate: 1}}
	u2 := &driver.NowPlayingUpdate{At: at.Add(2 * time.Second), Info: driver.NowPlaying{Title: "A", Duration: time.Minute, Position: 12 * time.Second, Rate: 1}}
	if mprisShouldEmitSeeked(u1, u2) {
		t.Error("continuous playback should not emit Seeked")
	}
	u3 := &driver.NowPlayingUpdate{At: at.Add(2 * time.Second), Info: driver.NowPlaying{Title: "A", Duration: time.Minute, Position: 30 * time.Second, Rate: 1}}
	if !mprisShouldEmitSeeked(u1, u3) {
		t.Error("discontinuous seek on same track should emit Seeked")
	}
}
