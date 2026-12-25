package linux

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	mprisObjectPath      = "/org/mpris/MediaPlayer2"
	mprisRootInterface   = "org.mpris.MediaPlayer2"
	mprisPlayerInterface = "org.mpris.MediaPlayer2.Player"
	mprisBusPrefix       = "org.mpris.MediaPlayer2."
	mprisNoTrackPath     = "/org/mpris/MediaPlayer2/TrackList/NoTrack"
	mprisTrackPrefix     = "/org/nsgo/nowplaying/track/"
)

// mprisCaps holds the boolean capability properties exposed on
// org.mpris.MediaPlayer2.Player.
type mprisCaps struct {
	CanControl    bool
	CanPlay       bool
	CanPause      bool
	CanGoNext     bool
	CanGoPrevious bool
	CanSeek       bool
}

// mprisBusName builds a valid MPRIS 2 well-known bus name of the form
// org.mpris.MediaPlayer2.<app>.instance<pid> (with a _<instance> suffix when
// instance > 0 so multiple surfaces in the same process remain distinct).
func mprisBusName(appID string, pid int, instance uint64) string {
	var b strings.Builder
	for i := 0; i < len(appID); i++ {
		c := appID[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '_', c == '-':
			b.WriteByte(c)
		default:
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "_-")
	if name == "" {
		name = "nsgo"
	} else if !('a' <= name[0] && name[0] <= 'z' || 'A' <= name[0] && name[0] <= 'Z' || name[0] == '_') {
		name = "nsgo_" + name
	}
	if pid < 0 {
		pid = 0
	}
	if instance > 0 {
		return fmt.Sprintf("%s%s.instance%d_%d", mprisBusPrefix, name, pid, instance)
	}
	return fmt.Sprintf("%s%s.instance%d", mprisBusPrefix, name, pid)
}

func mprisIdentity(title, appID string) string {
	if title != "" {
		return title
	}
	if appID != "" {
		return appID
	}
	return "NSGo"
}

func mprisPlaybackStatus(update *driver.NowPlayingUpdate) string {
	if update == nil {
		return "Stopped"
	}
	if update.Info.Rate != 0 {
		return "Playing"
	}
	return "Paused"
}

// mprisRate returns MPRIS Rate, MinimumRate and MaximumRate. Per the MPRIS 2
// specification Rate must not be 0.0 (paused playback is signaled via
// PlaybackStatus) and must stay within [MinimumRate, MaximumRate].
func mprisRate(update *driver.NowPlayingUpdate) (rate, minRate, maxRate float64) {
	if update != nil && update.Info.Rate > 0 && !math.IsNaN(float64(update.Info.Rate)) && !math.IsInf(float64(update.Info.Rate), 0) {
		rate = float64(update.Info.Rate)
		return rate, min(1.0, rate), max(1.0, rate)
	}
	return 1.0, 1.0, 1.0
}

func mprisPosition(update *driver.NowPlayingUpdate, now time.Time) time.Duration {
	if update == nil {
		return 0
	}
	elapsed := float64(update.Info.Position)
	if !update.At.IsZero() && update.Info.Rate != 0 {
		delta := now.Sub(update.At)
		if delta > 0 {
			elapsed += float64(delta) * float64(update.Info.Rate)
		}
	}
	if math.IsNaN(elapsed) || math.IsInf(elapsed, 0) || elapsed <= 0 {
		return 0
	}
	if update.Info.Duration > 0 && elapsed >= float64(update.Info.Duration) {
		return update.Info.Duration
	}
	if elapsed >= float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(elapsed)
}

func mprisPositionUS(update *driver.NowPlayingUpdate, now time.Time) int64 {
	return mprisPosition(update, now).Microseconds()
}

func mprisHasCommand(update *driver.NowPlayingUpdate, kind driver.MediaCommandKind) bool {
	return update != nil && update.HandlesCommands && slices.Contains(update.Info.Commands, kind)
}

func mprisCapabilities(update *driver.NowPlayingUpdate) mprisCaps {
	if update == nil || !update.HandlesCommands {
		return mprisCaps{}
	}
	canPlay := mprisHasCommand(update, driver.MediaPlay) || mprisHasCommand(update, driver.MediaTogglePlayPause)
	canPause := mprisHasCommand(update, driver.MediaPause) || mprisHasCommand(update, driver.MediaTogglePlayPause)
	canSeek := (update.Info.Duration > 0 && mprisHasCommand(update, driver.MediaSeek)) ||
		mprisHasCommand(update, driver.MediaSkipForward) ||
		mprisHasCommand(update, driver.MediaSkipBackward)
	return mprisCaps{
		CanControl:    len(update.Info.Commands) > 0,
		CanPlay:       canPlay,
		CanPause:      canPause,
		CanGoNext:     mprisHasCommand(update, driver.MediaNext),
		CanGoPrevious: mprisHasCommand(update, driver.MediaPrevious),
		CanSeek:       canSeek,
	}
}

// mprisResolveMethod translates an org.mpris.MediaPlayer2.Player method call
// into a driver.MediaCommand when the active publication allows it.
func mprisResolveMethod(update *driver.NowPlayingUpdate, method, currentTrackID, trackID string, offsetOrPosUS int64, now time.Time) (driver.MediaCommand, bool) {
	if update == nil || !update.HandlesCommands {
		return driver.MediaCommand{}, false
	}
	switch method {
	case "Play":
		if mprisHasCommand(update, driver.MediaPlay) {
			return driver.MediaCommand{Kind: driver.MediaPlay}, true
		}
		if mprisHasCommand(update, driver.MediaTogglePlayPause) {
			return driver.MediaCommand{Kind: driver.MediaTogglePlayPause}, true
		}
	case "Pause":
		if mprisHasCommand(update, driver.MediaPause) {
			return driver.MediaCommand{Kind: driver.MediaPause}, true
		}
		if mprisHasCommand(update, driver.MediaTogglePlayPause) {
			return driver.MediaCommand{Kind: driver.MediaTogglePlayPause}, true
		}
	case "PlayPause":
		if mprisHasCommand(update, driver.MediaTogglePlayPause) {
			return driver.MediaCommand{Kind: driver.MediaTogglePlayPause}, true
		}
		if update.Info.Rate != 0 && mprisHasCommand(update, driver.MediaPause) {
			return driver.MediaCommand{Kind: driver.MediaPause}, true
		}
		if update.Info.Rate == 0 && mprisHasCommand(update, driver.MediaPlay) {
			return driver.MediaCommand{Kind: driver.MediaPlay}, true
		}
	case "Stop":
		if mprisHasCommand(update, driver.MediaStop) {
			return driver.MediaCommand{Kind: driver.MediaStop}, true
		}
	case "Next":
		if mprisHasCommand(update, driver.MediaNext) {
			return driver.MediaCommand{Kind: driver.MediaNext}, true
		}
	case "Previous":
		if mprisHasCommand(update, driver.MediaPrevious) {
			return driver.MediaCommand{Kind: driver.MediaPrevious}, true
		}
	case "Seek":
		if update.Info.Duration > 0 && mprisHasCommand(update, driver.MediaSeek) {
			cur := mprisPosition(update, now)
			target := float64(cur) + float64(offsetOrPosUS)*float64(time.Microsecond)
			if target < 0 {
				target = 0
			}
			if target > float64(update.Info.Duration) {
				target = float64(update.Info.Duration)
			}
			return driver.MediaCommand{Kind: driver.MediaSeek, Position: time.Duration(target)}, true
		}
		if offsetOrPosUS > 0 && mprisHasCommand(update, driver.MediaSkipForward) {
			return driver.MediaCommand{Kind: driver.MediaSkipForward}, true
		}
		if offsetOrPosUS < 0 && mprisHasCommand(update, driver.MediaSkipBackward) {
			return driver.MediaCommand{Kind: driver.MediaSkipBackward}, true
		}
	case "SetPosition":
		if trackID == "" || trackID != currentTrackID || offsetOrPosUS < 0 || update.Info.Duration <= 0 || !mprisHasCommand(update, driver.MediaSeek) {
			return driver.MediaCommand{}, false
		}
		const maxUS = math.MaxInt64 / int64(time.Microsecond)
		if offsetOrPosUS > maxUS {
			return driver.MediaCommand{}, false
		}
		pos := time.Duration(offsetOrPosUS) * time.Microsecond
		if pos > update.Info.Duration {
			return driver.MediaCommand{}, false
		}
		return driver.MediaCommand{Kind: driver.MediaSeek, Position: pos}, true
	}
	return driver.MediaCommand{}, false
}

func sameMPRISArtwork(a, b *driver.ImageSource) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Pixels != nil || b.Pixels != nil {
		return a.Pixels != nil && b.Pixels != nil && a.Pixels.Rect == b.Pixels.Rect && bytes.Equal(a.Pixels.Pix, b.Pixels.Pix)
	}
	return a.URI == b.URI && driver.SameImageHeaders(a.Headers, b.Headers) && bytes.Equal(a.Data, b.Data)
}

func sameMPRISTrack(a, b *driver.NowPlayingUpdate) bool {
	if a == nil || b == nil {
		return false
	}
	return a.Info.Title == b.Info.Title &&
		a.Info.Artist == b.Info.Artist &&
		a.Info.Album == b.Info.Album &&
		a.Info.Duration == b.Info.Duration
}

// mprisShouldEmitSeeked reports whether next represents a discontinuous
// position jump on the same track that MPRIS clients should hear via Seeked.
func mprisShouldEmitSeeked(prev, next *driver.NowPlayingUpdate) bool {
	if !sameMPRISTrack(prev, next) {
		return false
	}
	expected := mprisPosition(prev, next.At)
	diff := next.Info.Position - expected
	if diff < 0 {
		diff = -diff
	}
	return diff >= 500*time.Millisecond
}
