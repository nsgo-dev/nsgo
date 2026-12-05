//go:build android || nsgoandroidhost

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestNowPlayingItemEncode(t *testing.T) {
	art := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	batch := &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{
				Kind:  driver.ItemNowPlaying,
				Count: 7,
				NowPlaying: &driver.NowPlayingUpdate{
					HandlesCommands: true,
					Info: driver.NowPlaying{
						Title:    "Track One",
						Artist:   "Playlist A",
						Album:    "Album X",
						Duration: 125 * time.Second,
						Position: 42 * time.Second,
						Rate:     1.0,
						Commands: []driver.MediaCommandKind{driver.MediaPlay, driver.MediaPause, driver.MediaNext, driver.MediaSeek},
						Artwork:  &driver.ImageSource{Data: art},
					},
				},
			},
			{
				Kind:  driver.ItemNowPlaying,
				Count: 8,
			},
		},
	}

	var w writer
	encode(&w, batch, false, nil, nil, nil, nil)
	r := reader{w.buf}

	if got := r.u32(); got != 1 {
		t.Fatalf("root = %d, want 1", got)
	}
	if got := r.byte(); got != 0 {
		t.Fatalf("layoutAnim = %d, want 0", got)
	}
	if got := r.byte(); got != 0 {
		t.Fatalf("first = %d, want 0", got)
	}
	if got := r.u32(); got != 2 {
		t.Fatalf("item count = %d, want 2", got)
	}

	// Item 0: publish
	if kind := driver.MountKind(r.byte()); kind != driver.ItemNowPlaying {
		t.Fatalf("item 0 kind = %v, want ItemNowPlaying", kind)
	}
	_ = r.u32() // id
	if rev := r.u32(); rev != 7 {
		t.Fatalf("rev = %d, want 7", rev)
	}
	if flags := r.byte(); flags != 0b11 {
		t.Fatalf("flags = %#b, want 0b11", flags)
	}
	if title, artist, album := r.str(), r.str(), r.str(); title != "Track One" || artist != "Playlist A" || album != "Album X" {
		t.Fatalf("meta = (%q, %q, %q)", title, artist, album)
	}
	if dur, pos := r.u64(), r.u64(); dur != 125000 || pos != 42000 {
		t.Fatalf("times = (%d, %d), want (125000, 42000)", dur, pos)
	}
	if rate := r.float(); rate != 1.0 {
		t.Fatalf("rate = %v, want 1.0", rate)
	}
	if cmdCount := r.u32(); cmdCount != 4 {
		t.Fatalf("cmdCount = %d, want 4", cmdCount)
	}
	for i, want := range []driver.MediaCommandKind{driver.MediaPlay, driver.MediaPause, driver.MediaNext, driver.MediaSeek} {
		if got := driver.MediaCommandKind(r.byte()); got != want {
			t.Fatalf("cmd[%d] = %v, want %v", i, got, want)
		}
	}
	if gotArt := r.bytes(); len(gotArt) != len(art) {
		t.Fatalf("artwork len = %d, want %d", len(gotArt), len(art))
	}

	// Item 1: clear
	if kind := driver.MountKind(r.byte()); kind != driver.ItemNowPlaying {
		t.Fatalf("item 1 kind = %v, want ItemNowPlaying", kind)
	}
	_ = r.u32() // id
	if rev := r.u32(); rev != 8 {
		t.Fatalf("clear rev = %d, want 8", rev)
	}
	if flags := r.byte(); flags != 0 {
		t.Fatalf("clear flags = %#b, want 0", flags)
	}
}

func TestMediaCommandEventDecode(t *testing.T) {
	var w writer
	w.u32(0) // surface
	w.byte(byte(driver.EventMediaCommand))
	w.u32(0) // id
	w.u32(9) // revision
	w.points(0)
	w.points(0)
	w.str("")
	w.points(0)
	w.points(0)
	w.u32(uint32(driver.MediaSeek))
	w.byte(0)
	w.points(0)
	w.points(0)
	w.float(0)
	w.byte(0)      // no navigation
	w.u64(31500)   // position ms
	w.u64(0)       // duration ms
	w.byte(0)      // buffering
	w.str("")      // data
	w.byte(0)      // finished
	w.points(0)
	w.points(0)
	w.points(0)
	w.points(0)
	w.byte(0) // mods
	w.byte(0) // button

	r := reader{w.buf}
	_, ev, _ := readEvent(&r)
	if ev.Kind != driver.EventMediaCommand || ev.Count != 9 {
		t.Fatalf("ev = %+v", ev)
	}
	cmd, ok := ev.Data.(driver.MediaCommand)
	if !ok {
		t.Fatalf("ev.Data type = %T, want driver.MediaCommand", ev.Data)
	}
	if cmd.Kind != driver.MediaSeek || cmd.Position != 31500*time.Millisecond {
		t.Fatalf("cmd = %+v, want MediaSeek@31.5s", cmd)
	}
}

func TestShowNotificationCompatWithoutNotifExtras(t *testing.T) {
	batch := &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{
				Kind:  driver.ItemShowNotification,
				Count: 3,
				Notification: &driver.Notification{
					ID:     "n1",
					Title:  "Hello",
					Body:   "World",
					Silent: true,
					Actions: []driver.NotificationAction{
						{ID: "pause", Title: "Pause"},
					},
				},
			},
		},
	}

	var legacy, modern writer
	encodeWithNotifExtras(&legacy, batch, false, nil, nil, nil, nil, false)
	encodeWithNotifExtras(&modern, batch, false, nil, nil, nil, nil, true)
	if len(legacy.buf) >= len(modern.buf) {
		t.Fatalf("legacy len (%d) should be shorter than modern len (%d)", len(legacy.buf), len(modern.buf))
	}
}
