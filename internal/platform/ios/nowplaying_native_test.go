//go:build ios && nsgotest

package ios

import (
	"image"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestNativeNowPlayingMediaPlayer(t *testing.T) {
	onMainSync(func() {
		owner, other := new(int), new(int)
		defer apple.ClearNowPlaying(owner)
		defer apple.ClearNowPlaying(other)

		var gotEvents []driver.Event
		dispatch := func(ev driver.Event) { gotEvents = append(gotEvents, ev) }
		update := &driver.NowPlayingUpdate{
			At:              time.Now().Add(-3 * time.Second),
			HandlesCommands: true,
			Info: driver.NowPlaying{
				Title:    "iOS Track",
				Artist:   "iOS Artist",
				Album:    "iOS Album",
				Rate:     2,
				Position: 4 * time.Second,
				Duration: time.Minute,
				Artwork:  &driver.ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 16, 9))},
				Commands: []driver.MediaCommandKind{driver.MediaPlay, driver.MediaSeek},
			},
		}
		apple.SetNowPlaying(owner, 1, update, dispatch)
		apple.ClearNowPlaying(other)

		center := ffi.GetID(objc.ID(apple.Class("MPNowPlayingInfoCenter")), sel("defaultCenter"))
		if center == 0 {
			t.Fatal("MPNowPlayingInfoCenter.defaultCenter is unavailable")
		}
		commands := ffi.GetID(objc.ID(apple.Class("MPRemoteCommandCenter")), sel("sharedCommandCenter"))
		if commands == 0 {
			t.Fatal("MPRemoteCommandCenter.sharedCommandCenter is unavailable")
		}
		mpPath := "/System/Library/Frameworks/MediaPlayer.framework/MediaPlayer"
		key := func(name string) objc.ID { return apple.Global(mpPath, name) }
		info := func(k objc.ID) objc.ID {
			return ffi.GetIDOfID(ffi.GetID(center, sel("nowPlayingInfo")), sel("objectForKey:"), k)
		}

		for k, want := range map[objc.ID]string{
			key("MPMediaItemPropertyTitle"):      "iOS Track",
			key("MPMediaItemPropertyArtist"):     "iOS Artist",
			key("MPMediaItemPropertyAlbumTitle"): "iOS Album",
		} {
			if got := apple.GoString(info(k)); got != want {
				t.Errorf("metadata = %q, want %q", got, want)
			}
		}
		if got := ffi.GetFloat(info(key("MPNowPlayingInfoPropertyElapsedPlaybackTime")), sel("doubleValue")); got < 10 || got > 4+2*time.Since(update.At).Seconds() {
			t.Errorf("elapsed playback time = %.2f, want >= 10", got)
		}
		if !ffi.GetBool(ffi.GetID(commands, sel("playCommand")), sel("isEnabled")) {
			t.Error("playCommand was not enabled")
		}
		if ffi.GetBool(ffi.GetID(commands, sel("pauseCommand")), sel("isEnabled")) {
			t.Error("pauseCommand was unexpectedly enabled")
		}
		if !apple.SendMediaCommand(owner, 1, driver.MediaCommand{Kind: driver.MediaSeek, Position: 12 * time.Second}) {
			t.Error("active owner did not deliver media command")
		}
		if len(gotEvents) != 1 || gotEvents[0].Kind != driver.EventMediaCommand || gotEvents[0].Count != 1 {
			t.Errorf("events = %+v, want one EventMediaCommand", gotEvents)
		}

		// Wait for asynchronous artwork decoding to attach MPMediaItemArtwork.
		loop := ffi.GetID(objc.ID(apple.Class("NSRunLoop")), sel("currentRunLoop"))
		artKey := key("MPMediaItemPropertyArtwork")
		for until := time.Now().Add(3 * time.Second); info(artKey) == 0 && time.Now().Before(until); {
			date := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			ffi.SendID(loop, sel("runUntilDate:"), date)
		}
		art := info(artKey)
		if art == 0 {
			t.Fatal("MPNowPlayingInfoCenter never received artwork")
		}
		img := ffi.GetIDOfSize(art, sel("imageWithSize:"), apple.CGSize{Width: 16, Height: 9})
		if img == 0 {
			t.Error("MPMediaItemArtwork returned nil UIImage")
		}

		// Verify live stream publication clears artwork and duration.
		live := *update
		live.At = time.Now()
		live.Info = driver.CloneNowPlaying(update.Info)
		live.Info.Rate, live.Info.Duration, live.Info.Artwork = 0, 0, nil
		live.HandlesCommands = false
		apple.SetNowPlaying(other, 1, &live, dispatch)
		apple.ClearNowPlaying(owner)
		if info(key("MPMediaItemPropertyPlaybackDuration")) != 0 ||
			!ffi.GetBool(info(key("MPNowPlayingInfoPropertyIsLiveStream")), sel("boolValue")) {
			t.Error("live publication did not set IsLiveStream or clear duration")
		}
		if info(artKey) != 0 {
			t.Error("publication without artwork kept previous artwork")
		}
		if ffi.GetBool(ffi.GetID(commands, sel("playCommand")), sel("isEnabled")) {
			t.Error("playCommand stayed enabled without a handler")
		}

		apple.ClearNowPlaying(other)
		if ffi.GetID(center, sel("nowPlayingInfo")) != 0 {
			t.Error("ClearNowPlaying left nowPlayingInfo set")
		}
	})
}
