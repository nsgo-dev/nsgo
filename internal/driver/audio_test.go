package driver

import (
	"math"
	"testing"
	"time"
)

func TestAudioType(t *testing.T) {
	for _, tc := range []struct {
		data string
		want string
	}{
		{"RIFF\x24\x00\x00\x00WAVEfmt ", "audio/wav"},
		{"FORM\x00\x00\x00\x00AIFC", "audio/aiff"},
		{"caff\x00\x01", "audio/x-caf"},
		{"fLaC\x00", "audio/flac"},
		{"OggS\x00\x02", "audio/ogg"},
		{"\x00\x00\x00\x20ftypM4A ", "audio/mp4"},
		{"ID3\x04\x00", "audio/mpeg"},
		{"\xFF\xFB\x90\x64", "audio/mpeg"},
		{"\xFF\xF1\x50\x80", "audio/aac"},
		{"\xFF\x00", "application/octet-stream"},
		{"RIFF", "application/octet-stream"},
		{"", "application/octet-stream"},
	} {
		if got := AudioType([]byte(tc.data)); got != tc.want {
			t.Errorf("AudioType(%q) = %s, want %s", tc.data, got, tc.want)
		}
	}
}

func TestAudioPanGains(t *testing.T) {
	half := float32(math.Sqrt2 / 2)
	for _, tc := range []struct {
		pan         float32
		left, right float32
	}{
		{0, 1, 1},
		{float32(math.Copysign(0, -1)), 1, 1},
		{float32(math.NaN()), 1, 1},
		{-1, 1, 0},
		{-2, 1, 0},
		{float32(math.Inf(-1)), 1, 0},
		{1, 0, 1},
		{2, 0, 1},
		{float32(math.Inf(1)), 0, 1},
		{-0.5, 1, half},
		{0.5, half, 1},
	} {
		l, r := AudioPanGains(tc.pan)
		if math.Abs(float64(l-tc.left)) > 1e-6 || math.Abs(float64(r-tc.right)) > 1e-6 {
			t.Errorf("AudioPanGains(%v) = (%v, %v), want (%v, %v)", tc.pan, l, r, tc.left, tc.right)
		}
	}
}

// TestAudioLoopFrames keeps a sound's loop region inside its buffer of 48000 frames a second as a player's loop is kept inside its track: zero values, a start at or past the end, and an end at or before the start or at or past the end fall back to the buffer's start and end.
func TestAudioLoopFrames(t *testing.T) {
	const total, rate = 48000, 48000
	for _, c := range []struct {
		start, end time.Duration
		from, to   int
	}{
		{0, 0, 0, total},
		{0, 500 * time.Millisecond, 0, 24000},
		{250 * time.Millisecond, 750 * time.Millisecond, 12000, 36000},
		{250 * time.Millisecond, 0, 12000, total},
		{250 * time.Millisecond, 250 * time.Millisecond, 12000, total},
		{250 * time.Millisecond, 100 * time.Millisecond, 12000, total},
		{250 * time.Millisecond, time.Second, 12000, total},
		{250 * time.Millisecond, 2 * time.Second, 12000, total},
		{time.Second, 500 * time.Millisecond, 0, 24000},
		{-time.Second, -time.Second, 0, total},
		// A region shorter than a frame rounds to none and loops the rest of the buffer.
		{250 * time.Millisecond, 250*time.Millisecond + time.Microsecond, 12000, total},
		{time.Hour, time.Hour + time.Second, 0, total},
	} {
		if from, to := AudioLoopFrames(c.start, c.end, total, rate); from != c.from || to != c.to {
			t.Errorf("AudioLoopFrames(%v, %v) = %d, %d, want %d, %d", c.start, c.end, from, to, c.from, c.to)
		}
	}
}

// TestAudioLoopAt plays a loop from 0 through its first pass, then around its region.
func TestAudioLoopAt(t *testing.T) {
	for _, c := range []struct{ pos, start, end, want float64 }{
		{0.1, 0.25, 0.75, 0.1},
		{0.5, 0.25, 0.75, 0.5},
		{0.75, 0.25, 0.75, 0.25},
		{1.1, 0.25, 0.75, 0.6},
		{1.6, 0, 0.5, 0.1},
		{36000, 12000, 36000, 12000},
		{36000 + 24000*3 + 7, 12000, 36000, 12007},
		{2, 0.5, 0.5, 0.5},
	} {
		if got := AudioLoopAt(c.pos, c.start, c.end); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("AudioLoopAt(%v, %v, %v) = %v, want %v", c.pos, c.start, c.end, got, c.want)
		}
	}
}
