//go:build android || nsgoandroidhost

package android

import (
	"bytes"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAudioPlayCarriesOffsetAndLoopRegion reads AudioPlay as Audio.java's PLAY does: after the volumes, rate and loop flag come the offset and the loop region in nanoseconds, which the runtime needs to choose and place a static AudioTrack.
func TestAudioPlayCarriesOffsetAndLoopRegion(t *testing.T) {
	var w writer
	writeAudio(&w, 7, &driver.AudioRequest{Command: driver.AudioPlay, Playback: 3, Volume: .5, Rate: 1.5, Loop: true,
		Position: 1500*time.Millisecond + 1, LoopStart: 250 * time.Millisecond, LoopEnd: 750 * time.Millisecond})
	r := reader{buf: w.buf}
	if id, command, playback := r.u32(), r.byte(), r.u32(); id != 7 || driver.AudioCommand(command) != driver.AudioPlay || playback != 3 {
		t.Fatalf("header = %d, %d, %d", id, command, playback)
	}
	if volume, _, _, rate := r.float(), r.float(), r.float(), r.float(); volume != .5 || rate != 1.5 {
		t.Fatalf("volume, rate = %v, %v", volume, rate)
	}
	if loop := r.byte(); loop != 1 {
		t.Fatalf("loop flags = %d", loop)
	}
	if offset, start, end := int64(r.u64()), int64(r.u64()), int64(r.u64()); offset != int64(1500*time.Millisecond+1) || start != int64(250*time.Millisecond) || end != int64(750*time.Millisecond) {
		t.Fatalf("offset, loop region = %d, %d, %d", offset, start, end)
	}
	if len(r.buf) != 0 {
		t.Fatalf("%d bytes left after AudioPlay", len(r.buf))
	}
}

// TestAudioPlayWithoutSoundRegion writes AudioPlay as a runtime without featSoundRegion, such as a classes.dex built before it, reads it: nothing after the loop flag, which it would take for the batch's next item.
func TestAudioPlayWithoutSoundRegion(t *testing.T) {
	r := driver.AudioRequest{Command: driver.AudioPlay, Playback: 3, Volume: .5, Rate: 1, Loop: true, Position: time.Second, LoopEnd: 2 * time.Second}
	var without, with writer
	writeAudioWith(&without, 7, &r, false)
	writeAudioWith(&with, 7, &r, true)
	if len(with.buf) != len(without.buf)+24 || !bytes.Equal(with.buf[:len(without.buf)], without.buf) {
		t.Fatalf("without the region % x, with it % x", without.buf, with.buf)
	}
}
