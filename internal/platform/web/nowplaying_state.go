package web

import (
	"bytes"
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mediaSessionActions lists the W3C Media Session actions managed by NSGo.
var mediaSessionActions = [...]string{
	"play",
	"pause",
	"stop",
	"previoustrack",
	"nexttrack",
	"seekbackward",
	"seekforward",
	"seekto",
}

func mediaSessionPlaybackState(update *driver.NowPlayingUpdate) string {
	if update == nil {
		return "none"
	}
	if update.Info.Rate != 0 {
		return "playing"
	}
	return "paused"
}

// mediaSessionPositionState computes the arguments for
// navigator.mediaSession.setPositionState. Per the W3C Media Session spec,
// duration must be finite and non-negative, playbackRate must be strictly
// positive (never 0), and position must lie in [0, duration]. Live streams
// (Duration <= 0) return ok=false so callers clear the position state instead.
func mediaSessionPositionState(update *driver.NowPlayingUpdate, now time.Time) (duration, position, rate float64, ok bool) {
	if update == nil || update.Info.Duration <= 0 {
		return 0, 0, 0, false
	}
	duration = update.Info.Duration.Seconds()
	if math.IsNaN(duration) || math.IsInf(duration, 0) || duration <= 0 {
		return 0, 0, 0, false
	}
	position = update.Info.Position.Seconds()
	if !update.At.IsZero() && update.Info.Rate != 0 {
		delta := now.Sub(update.At).Seconds()
		if delta > 0 {
			position += delta * float64(update.Info.Rate)
		}
	}
	if math.IsNaN(position) || math.IsInf(position, 0) || position < 0 {
		position = 0
	}
	if position > duration {
		position = duration
	}
	rate = 1.0
	if update.Info.Rate > 0 && !math.IsNaN(float64(update.Info.Rate)) && !math.IsInf(float64(update.Info.Rate), 0) {
		rate = float64(update.Info.Rate)
	}
	return duration, position, rate, true
}

func mediaSessionHasCommand(update *driver.NowPlayingUpdate, kind driver.MediaCommandKind) bool {
	return update != nil && update.HandlesCommands && slices.Contains(update.Info.Commands, kind)
}

func mediaSessionEnabledActions(update *driver.NowPlayingUpdate) map[string]bool {
	enabled := make(map[string]bool, len(mediaSessionActions))
	if update == nil || !update.HandlesCommands {
		return enabled
	}
	enabled["play"] = mediaSessionHasCommand(update, driver.MediaPlay) || mediaSessionHasCommand(update, driver.MediaTogglePlayPause)
	enabled["pause"] = mediaSessionHasCommand(update, driver.MediaPause) || mediaSessionHasCommand(update, driver.MediaTogglePlayPause)
	enabled["stop"] = mediaSessionHasCommand(update, driver.MediaStop)
	enabled["previoustrack"] = mediaSessionHasCommand(update, driver.MediaPrevious)
	enabled["nexttrack"] = mediaSessionHasCommand(update, driver.MediaNext)
	enabled["seekbackward"] = mediaSessionHasCommand(update, driver.MediaSkipBackward)
	enabled["seekforward"] = mediaSessionHasCommand(update, driver.MediaSkipForward)
	enabled["seekto"] = update.Info.Duration > 0 && mediaSessionHasCommand(update, driver.MediaSeek)
	return enabled
}

// mediaSessionActionCommand maps a browser Media Session action event to a
// driver.MediaCommand when the active publication permits it.
func mediaSessionActionCommand(
	update *driver.NowPlayingUpdate,
	action string,
	seekTime float64,
	hasSeekTime bool,
	seekOffset float64,
	hasSeekOffset bool,
	now time.Time,
) (driver.MediaCommand, bool) {
	if update == nil || !update.HandlesCommands {
		return driver.MediaCommand{}, false
	}
	switch action {
	case "play":
		if mediaSessionHasCommand(update, driver.MediaPlay) {
			return driver.MediaCommand{Kind: driver.MediaPlay}, true
		}
		if mediaSessionHasCommand(update, driver.MediaTogglePlayPause) {
			return driver.MediaCommand{Kind: driver.MediaTogglePlayPause}, true
		}
	case "pause":
		if mediaSessionHasCommand(update, driver.MediaPause) {
			return driver.MediaCommand{Kind: driver.MediaPause}, true
		}
		if mediaSessionHasCommand(update, driver.MediaTogglePlayPause) {
			return driver.MediaCommand{Kind: driver.MediaTogglePlayPause}, true
		}
	case "stop":
		if mediaSessionHasCommand(update, driver.MediaStop) {
			return driver.MediaCommand{Kind: driver.MediaStop}, true
		}
	case "previoustrack":
		if mediaSessionHasCommand(update, driver.MediaPrevious) {
			return driver.MediaCommand{Kind: driver.MediaPrevious}, true
		}
	case "nexttrack":
		if mediaSessionHasCommand(update, driver.MediaNext) {
			return driver.MediaCommand{Kind: driver.MediaNext}, true
		}
	case "seekbackward":
		if mediaSessionHasCommand(update, driver.MediaSkipBackward) {
			return driver.MediaCommand{Kind: driver.MediaSkipBackward}, true
		}
		if update.Info.Duration > 0 && mediaSessionHasCommand(update, driver.MediaSeek) {
			offset := 10.0
			if hasSeekOffset && !math.IsNaN(seekOffset) && !math.IsInf(seekOffset, 0) && seekOffset > 0 {
				offset = seekOffset
			}
			_, cur, _, ok := mediaSessionPositionState(update, now)
			if ok {
				target := max(0, cur-offset)
				return driver.MediaCommand{Kind: driver.MediaSeek, Position: time.Duration(target * float64(time.Second))}, true
			}
		}
	case "seekforward":
		if mediaSessionHasCommand(update, driver.MediaSkipForward) {
			return driver.MediaCommand{Kind: driver.MediaSkipForward}, true
		}
		if update.Info.Duration > 0 && mediaSessionHasCommand(update, driver.MediaSeek) {
			offset := 10.0
			if hasSeekOffset && !math.IsNaN(seekOffset) && !math.IsInf(seekOffset, 0) && seekOffset > 0 {
				offset = seekOffset
			}
			dur, cur, _, ok := mediaSessionPositionState(update, now)
			if ok {
				target := min(dur, cur+offset)
				return driver.MediaCommand{Kind: driver.MediaSeek, Position: time.Duration(target * float64(time.Second))}, true
			}
		}
	case "seekto":
		if !hasSeekTime || math.IsNaN(seekTime) || math.IsInf(seekTime, 0) || seekTime < 0 || update.Info.Duration <= 0 || !mediaSessionHasCommand(update, driver.MediaSeek) {
			return driver.MediaCommand{}, false
		}
		dur := update.Info.Duration.Seconds()
		if seekTime > dur {
			seekTime = dur
		}
		return driver.MediaCommand{
			Kind:     driver.MediaSeek,
			Position: time.Duration(seekTime * float64(time.Second)),
		}, true
	}
	return driver.MediaCommand{}, false
}

func sameWebNowPlayingArtwork(a, b *driver.ImageSource) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Pixels != nil || b.Pixels != nil {
		return a.Pixels != nil && b.Pixels != nil && a.Pixels.Rect == b.Pixels.Rect && bytes.Equal(a.Pixels.Pix, b.Pixels.Pix)
	}
	return a.URI == b.URI && driver.SameImageHeaders(a.Headers, b.Headers) && bytes.Equal(a.Data, b.Data)
}

func sniffArtworkMIME(src driver.ImageSource) string {
	if driver.IsSVGSource(src) {
		return "image/svg+xml"
	}
	d := src.Data
	switch {
	case len(d) >= 8 && bytes.Equal(d[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "image/png"
	case len(d) >= 3 && d[0] == 0xff && d[1] == 0xd8 && d[2] == 0xff:
		return "image/jpeg"
	case len(d) >= 12 && bytes.Equal(d[:4], []byte("RIFF")) && bytes.Equal(d[8:12], []byte("WEBP")):
		return "image/webp"
	case len(d) >= 6 && (bytes.HasPrefix(d, []byte("GIF87a")) || bytes.HasPrefix(d, []byte("GIF89a"))):
		return "image/gif"
	case len(d) > 0 && bytes.Contains(d[:min(len(d), 512)], []byte("<svg")):
		return "image/svg+xml"
	default:
		return ""
	}
}
