package driver

import (
	"math"
	"slices"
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

func TestSoundFadeFrames(t *testing.T) {
	for _, tc := range []struct {
		fade time.Duration
		rate float32
		want int
	}{
		{10 * time.Millisecond, 1, 480},
		{10 * time.Millisecond, 2, 960},
		{10 * time.Millisecond, 0.25, 120},
		{0, 1, 0},
		{-time.Millisecond, 1, 0},
	} {
		if got := SoundFadeFrames(tc.fade, 48000, tc.rate); got != tc.want {
			t.Errorf("SoundFadeFrames(%v, 48000, %v) = %d, want %d", tc.fade, tc.rate, got, tc.want)
		}
	}
}

func TestSoundFadeHeadRampsLinearlyFromSilence(t *testing.T) {
	// A stereo sound of 6 frames, left 1 and right -0.5 throughout.
	pcm := make([]float32, 12)
	for i := range 6 {
		pcm[2*i], pcm[2*i+1] = 1, -0.5
	}
	for _, tc := range []struct {
		name string
		n    int
		loop bool
		rest int
		// left is the head's left channel, which the right follows at -0.5 times.
		left []float32
	}{
		{"within the sound", 4, false, 4, []float32{0, 0.25, 0.5, 0.75}},
		{"past the end", 8, false, 6, []float32{0, 0.125, 0.25, 0.375, 0.5, 0.625}},
		{"looping within the sound", 4, true, 4, []float32{0, 0.25, 0.5, 0.75}},
		{"looping past the end", 8, true, 2, []float32{0, 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875}},
		{"looping over whole sounds", 12, true, 0, []float32{0, 1. / 12, 2. / 12, 3. / 12, 4. / 12, 5. / 12, 6. / 12, 7. / 12, 8. / 12, 9. / 12, 10. / 12, 11. / 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head, rest := SoundFadeHead(pcm, 2, tc.n, tc.loop, 0, 6)
			if rest != tc.rest || len(head) != 2*len(tc.left) {
				t.Fatalf("head of %d frames going on from %d, want %d from %d", len(head)/2, rest, len(tc.left), tc.rest)
			}
			for i, want := range tc.left {
				if math.Abs(float64(head[2*i]-want)) > 1e-6 || math.Abs(float64(head[2*i+1]+want/2)) > 1e-6 {
					t.Errorf("frame %d = (%v, %v), want (%v, %v)", i, head[2*i], head[2*i+1], want, -want/2)
				}
			}
		})
	}
	if pcm[0] != 1 || pcm[1] != -0.5 {
		t.Fatalf("the sound itself changed: %v", pcm[:2])
	}
	if head, _ := SoundFadeHead(pcm, 2, 0, false, 0, 6); head != nil {
		t.Fatalf("no fade made a head of %d samples", len(head))
	}
}

// TestSoundFadeHeadPlaysOnThroughALoopRegion fades a mono sound whose frames hold their index, looping frames 2 to 5 after a first pass from 0.
func TestSoundFadeHeadPlaysOnThroughALoopRegion(t *testing.T) {
	pcm := []float32{0, 1, 2, 3, 4, 5, 6, 7}
	for _, tc := range []struct {
		name     string
		n        int
		from, to int
		// frames are the frames of pcm the head holds, and rest where it goes on.
		frames []int
		rest   int
	}{
		{"ending in the first pass", 3, 2, 5, []int{0, 1, 2}, 3},
		{"ending at the region's start", 2, 2, 5, []int{0, 1}, 2},
		{"ending at the region's end", 5, 2, 5, []int{0, 1, 2, 3, 4}, 2},
		{"around the region", 9, 2, 5, []int{0, 1, 2, 3, 4, 2, 3, 4, 2}, 3},
		{"no region of the sound", 10, 5, 2, []int{0, 1, 2, 3, 4, 5, 6, 7, 0, 1}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head, rest := SoundFadeHead(pcm, 1, tc.n, true, tc.from, tc.to)
			if rest != tc.rest || len(head) != len(tc.frames) {
				t.Fatalf("head of %d frames going on from %d, want %d from %d", len(head), rest, len(tc.frames), tc.rest)
			}
			for i, f := range tc.frames {
				if want := float32(f) * float32(i) / float32(tc.n); math.Abs(float64(head[i]-want)) > 1e-6 {
					t.Errorf("frame %d = %v, want frame %d at %d/%d, %v", i, head[i], f, i, tc.n, want)
				}
			}
		})
	}
}

func TestSoundFadeTail(t *testing.T) {
	for _, tc := range []struct {
		rest             int
		loop             bool
		from, to         int
		wantFrom, wantTo int
	}{
		{3, false, 0, 8, 3, 8},
		{8, false, 0, 8, 8, 8},
		{1, true, 2, 5, 1, 2},
		{2, true, 2, 5, 2, 2},
		{3, true, 2, 5, 3, 5},
		{3, true, 0, 8, 3, 8},
		{0, true, 0, 8, 0, 0},
		{3, true, 5, 2, 3, 8},
	} {
		if from, to := SoundFadeTail(tc.rest, 8, tc.loop, tc.from, tc.to); from != tc.wantFrom || to != tc.wantTo {
			t.Errorf("SoundFadeTail(%d, 8, %v, %d, %d) = %d, %d, want %d, %d", tc.rest, tc.loop, tc.from, tc.to, from, to, tc.wantFrom, tc.wantTo)
		}
	}
}

func TestFadeSoundInContinuesARamp(t *testing.T) {
	pcm := []float32{1, 1, 1, 1}
	FadeSoundIn(pcm, 1, 2, 4)
	if want := []float32{0.5, 0.75, 1, 1}; !slices.Equal(pcm, want) {
		t.Fatalf("frames 2 to 5 of a 4-frame ramp = %v, want %v", pcm, want)
	}
}
