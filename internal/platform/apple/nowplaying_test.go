//go:build darwin && !ios

package apple

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/videoalpha/clips"
)

func TestNowPlayingElapsedAndArtworkMatch(t *testing.T) {
	at := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	playing := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Position: 4 * time.Second,
			Duration: time.Minute,
			Rate:     2,
		},
	}
	if got := nowPlayingElapsed(playing, at.Add(3*time.Second)); got != 10 {
		t.Errorf("playing elapsed = %v, want 10", got)
	}
	if got := nowPlayingElapsed(playing, at.Add(time.Minute)); got != 60 {
		t.Errorf("clamped elapsed = %v, want 60", got)
	}
	paused := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Position: 15 * time.Second,
			Duration: time.Minute,
			Rate:     0,
		},
	}
	if got := nowPlayingElapsed(paused, at.Add(20*time.Second)); got != 15 {
		t.Errorf("paused elapsed = %v, want 15", got)
	}
	live := &driver.NowPlayingUpdate{
		At: at,
		Info: driver.NowPlaying{
			Position: 5 * time.Second,
			Duration: 0,
			Rate:     1,
		},
	}
	if got := nowPlayingElapsed(live, at.Add(100*time.Second)); got != 105 {
		t.Errorf("live elapsed = %v, want 105", got)
	}

	pixA := image.NewRGBA(image.Rect(0, 0, 4, 4))
	pixB := image.NewRGBA(image.Rect(0, 0, 4, 4))
	pixC := image.NewRGBA(image.Rect(0, 0, 4, 4))
	pixC.Pix[0] = 99
	if !sameArtworkSource(nil, nil) {
		t.Error("nil artwork sources should match")
	}
	if sameArtworkSource(nil, &driver.ImageSource{URI: "a"}) {
		t.Error("nil and non-nil artwork sources should not match")
	}
	if !sameArtworkSource(&driver.ImageSource{Pixels: pixA}, &driver.ImageSource{Pixels: pixB}) {
		t.Error("identical pixel artwork sources should match")
	}
	if sameArtworkSource(&driver.ImageSource{Pixels: pixA}, &driver.ImageSource{Pixels: pixC}) {
		t.Error("different pixel artwork sources should not match")
	}
	if !sameArtworkSource(&driver.ImageSource{URI: "a", Data: []byte{1, 2}}, &driver.ImageSource{URI: "a", Data: []byte{1, 2}}) {
		t.Error("identical URI/Data artwork sources should match")
	}
	if sameArtworkSource(&driver.ImageSource{URI: "a", Data: []byte{1, 2}}, &driver.ImageSource{URI: "a", Data: []byte{1, 3}}) {
		t.Error("different Data artwork sources should not match")
	}
	if !sameArtworkSource(
		&driver.ImageSource{URI: "https://example.com/a.png", Headers: map[string]string{"authorization": "Bearer 1"}},
		&driver.ImageSource{URI: "https://example.com/a.png", Headers: map[string]string{"Authorization": " Bearer 1 "}},
	) {
		t.Error("equivalent normalized Header artwork sources should match")
	}
	if sameArtworkSource(
		&driver.ImageSource{URI: "https://example.com/a.png", Headers: map[string]string{"Authorization": "Bearer 1"}},
		&driver.ImageSource{URI: "https://example.com/a.png", Headers: map[string]string{"Authorization": "Bearer 2"}},
	) {
		t.Error("different Header artwork sources should not match")
	}
}

func TestNowPlayingMediaPlayer(t *testing.T) {
	src := filepath.Join(t.TempDir(), "clip.mov")
	if err := os.WriteFile(src, clips.HEVCAlpha, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(holdMainLoop())

	onMain(func() {
		if _, err := loadOptional("/System/Library/Frameworks/AppKit.framework/AppKit"); err != nil {
			t.Fatalf("load AppKit: %v", err)
		}
		pool := ffi.GetID(objc.ID(Class("NSAutoreleasePool")), sel("new"))
		defer ffi.Send(pool, sel("drain"))
		p := loadMediaPlayer()
		if p.info == 0 || p.commands == 0 {
			t.Fatal("MediaPlayer centers are unavailable")
		}
		owner, other := new(int), new(int)
		defer ClearNowPlaying(owner)
		defer ClearNowPlaying(other)
		makeVideo := func() (*Video, func()) {
			holder := ffi.GetID(objc.ID(Class("NSView")), sel("new"))
			video := NewVideo(holder)
			video.Dispatch = func(driver.Event) {}
			video.Configure(&driver.VideoConfig{Source: src, Controls: true, Paused: true, Rate: 1, ProgressInterval: time.Second})
			if video.View() == 0 {
				ffi.Send(holder, selRelease)
				t.Fatal("no AVPlayerView for controlled video")
			}
			return video, func() { video.Close(); ffi.Send(holder, selRelease) }
		}
		before, closeBefore := makeVideo()
		defer closeBefore()
		updates := func(v *Video) bool {
			return ffi.GetBool(v.View(), sel("updatesNowPlayingInfoCenter"))
		}
		if !updates(before) {
			t.Fatal("a controlled video initially cannot publish")
		}
		var gotEvents []driver.Event
		dispatch := func(ev driver.Event) { gotEvents = append(gotEvents, ev) }
		update := &driver.NowPlayingUpdate{
			At: time.Now().Add(-3 * time.Second), HandlesCommands: true,
			Info: driver.NowPlaying{
				Title: "Test Track", Artist: "Test Artist", Album: "Test Album", Rate: 2,
				Position: 4 * time.Second, Duration: time.Minute,
				Artwork:  &driver.ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 16, 9))},
				Commands: []driver.MediaCommandKind{driver.MediaPlay, driver.MediaSeek},
			},
		}
		SetNowPlaying(nil, 1, update, dispatch)
		ClearNowPlaying(nil)
		if nowPlaying.owner != nil || manualNowPlaying {
			t.Error("nil owner mutated Now Playing state")
		}
		SetNowPlaying(owner, 1, update, dispatch)
		after, closeAfter := makeVideo()
		defer closeAfter()
		if updates(before) || updates(after) {
			t.Error("a controlled video can overwrite the manual publication")
		}
		ClearNowPlaying(other)
		info := func(key objc.ID) objc.ID {
			return ffi.GetIDOfID(ffi.GetID(p.info, sel("nowPlayingInfo")), sel("objectForKey:"), key)
		}
		for key, want := range map[objc.ID]string{p.key.title: "Test Track", p.key.artist: "Test Artist", p.key.album: "Test Album"} {
			if got := GoString(info(key)); got != want {
				t.Errorf("metadata = %q, want %q", got, want)
			}
		}
		if got := ffi.GetFloat(info(p.key.elapsed), sel("doubleValue")); got < 10 || got > 4+2*time.Since(update.At).Seconds() {
			t.Errorf("elapsed playback time did not advance from its four-second starting position: %.2f", got)
		}
		if got := ffi.GetUint(p.info, sel("playbackState")); got != playbackPlaying {
			t.Errorf("playbackState = %d, want playing", got)
		}
		for _, control := range nowPlaying.controls {
			want := control.kind == driver.MediaPlay || control.kind == driver.MediaSeek
			if enabled := ffi.GetBool(control.command, sel("isEnabled")); enabled != want || (control.token != 0) != want {
				t.Errorf("command %d enabled = %t, want %t", control.kind, enabled, want)
			}
		}
		if SendMediaCommand(other, 1, driver.MediaCommand{Kind: driver.MediaPlay}) {
			t.Error("non-owner delivered a media command")
		}
		if SendMediaCommand(owner, 99, driver.MediaCommand{Kind: driver.MediaPlay}) {
			t.Error("stale revision delivered a media command")
		}
		if !SendMediaCommand(owner, 1, driver.MediaCommand{Kind: driver.MediaSeek, Position: 12 * time.Second}) {
			t.Error("active owner did not deliver a matching media command")
		}
		if len(gotEvents) != 1 || gotEvents[0].Kind != driver.EventMediaCommand || gotEvents[0].Count != 1 {
			t.Errorf("dispatched events = %+v, want one EventMediaCommand rev 1", gotEvents)
		}
		loop := ffi.GetID(objc.ID(Class("NSRunLoop")), sel("currentRunLoop"))
		for until := time.Now().Add(3 * time.Second); info(p.key.artwork) == 0 && time.Now().Before(until); {
			date := ffi.GetIDOfFloat(objc.ID(Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			ffi.SendID(loop, sel("runUntilDate:"), date)
		}
		art := info(p.key.artwork)
		if art == 0 {
			t.Fatal("the native info center never received artwork")
		}
		ffi.Send(art, sel("retain"))
		defer ffi.Send(art, selRelease)
		paused := *update
		paused.At = time.Now()
		paused.Info = driver.CloneNowPlaying(update.Info)
		paused.Info.Rate = 0
		paused.Info.Position = 15 * time.Second
		SetNowPlaying(owner, 2, &paused, dispatch)
		if got := info(p.key.artwork); got != art {
			t.Errorf("changing playback replaced the artwork: got %v, want %v", got, art)
		}
		if got := ffi.GetFloat(info(p.key.elapsed), sel("doubleValue")); got != 15 {
			t.Errorf("updated elapsed time = %v, want 15", got)
		}
		changed := *update
		changed.At = time.Now()
		changed.Info.Rate, changed.Info.Duration, changed.Info.Artwork = 0, 0, nil
		changed.HandlesCommands = false
		SetNowPlaying(other, 1, &changed, dispatch)
		ClearNowPlaying(owner)
		if got := ffi.GetUint(p.info, sel("playbackState")); got != playbackPaused {
			t.Errorf("playbackState = %d, want paused", got)
		}
		if info(p.key.duration) != 0 || !ffi.GetBool(info(p.key.live), sel("boolValue")) {
			t.Error("the new publication did not describe a live stream")
		}
		if info(p.key.artwork) != 0 {
			t.Error("a new publication without artwork kept the old image")
		}
		for _, control := range nowPlaying.controls {
			if control.token != 0 || ffi.GetBool(control.command, sel("isEnabled")) {
				t.Errorf("command %d is enabled without a handler", control.kind)
			}
		}
		requested := CGSize{Width: 8, Height: 4}
		img := ffi.GetIDOfSize(art, sel("imageWithSize:"), requested)
		if size := ffi.GetSize(img, sel("size")); img == 0 || size != requested {
			t.Errorf("retained artwork returned image %v size %v, want %v", img, size, requested)
		}
		ClearNowPlaying(other)
		if ffi.GetID(p.info, sel("nowPlayingInfo")) != 0 || ffi.GetUint(p.info, sel("playbackState")) != playbackStopped {
			t.Error("clearing left native metadata or the playback state")
		}
		if !updates(before) || !updates(after) {
			t.Error("clearing did not restore automatic video publication")
		}
	})
}
