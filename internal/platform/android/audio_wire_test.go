//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSoundPoolVolumeStopsAtOne writes a sound playback's volume above 1 as 1, since the native AudioTrack under SoundPool refuses a louder gain and would keep the stream's earlier one, and a volume within 1 as it is.
func TestSoundPoolVolumeStopsAtOne(t *testing.T) {
	for _, c := range []struct {
		command      driver.AudioCommand
		volume, want float32
	}{
		{driver.AudioPlay, 1.3, 1},
		{driver.AudioPlay, 0.4, 0.4},
		{driver.AudioPlaybackSet, driver.MaxSoundVolume, 1},
		{driver.AudioPlaybackSet, 0, 0},
	} {
		var w writer
		writeAudio(&w, 7, &driver.AudioRequest{Command: c.command, Playback: 3, Volume: c.volume, Rate: 1})
		r := reader{buf: w.buf}
		if id, command, playback := r.u32(), driver.AudioCommand(r.byte()), r.u32(); id != 7 || command != c.command || playback != 3 {
			t.Fatalf("header = %d %d %d", id, command, playback)
		}
		if got := r.float(); got != c.want {
			t.Errorf("command %d at volume %g wrote %g, want %g", c.command, c.volume, got, c.want)
		}
	}
}
