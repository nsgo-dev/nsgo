package main

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestAudio plays each moment's sound, panned and in mono, and the player's
// track through to a pause.
func TestAudio(t *testing.T) {
	headless(t)
	env := desktopEnv
	env.Audio = true
	durations := map[string]time.Duration{string(tuneWAV()): 20 * time.Second}
	for _, m := range moments {
		durations[string(synthWAV(m.tones, false))] = 300 * time.Millisecond
	}
	app := startDesktop(t, nsgotest.Environment(env), func(a *nsgotest.App) { a.AudioDurations = durations })
	open(app, "Audio")
	app.Settle()
	if len(app.Sounds) != len(moments) {
		t.Fatalf("%d sounds decoded, want %d", len(app.Sounds), len(moments))
	}
	for _, m := range moments {
		app.Press("id:sound-" + m.name)
	}
	app.Press("id:sounds >> role:tab Right")
	app.Press("id:sound-tap")
	tap := string(synthWAV(moments[0].tones, false))
	for _, s := range app.Sounds {
		want := 1
		if string(s.Source.Data) == tap {
			want = 2
		}
		if len(s.Plays) != want {
			t.Fatalf("a sound played %d times, want %d", len(s.Plays), want)
		}
		if want == 2 && (s.Plays[0].Pan != 0 || s.Plays[1].Pan != 1) {
			t.Fatalf("the tap played %+v, the second panned right", s.Plays)
		}
	}
	app.Press("label:Mono output")
	if !app.AudioMono {
		t.Fatal("the switch left mono output off")
	}

	app.Press("id:audio-player >> label:Play")
	app.Advance(3 * time.Second)
	if len(app.Players) != 1 || !app.Players[0].Playing || app.Players[0].Position < 2*time.Second {
		t.Fatalf("players %+v", app.Players)
	}
	app.Press("id:audio-player >> role:tab 2×")
	app.Press("id:audio-player >> label:Loop")
	app.Press("id:audio-player >> label:Pause")
	if p := app.Players[0]; p.Playing || p.Rate != 2 || !p.Loop {
		t.Fatalf("player %+v after pausing at 2× with a loop", p)
	}

	// Mono output is the engine's, so leaving the page turns it off.
	open(app, "Video")
	app.Settle()
	if app.AudioMono {
		t.Fatal("mono output stayed on after leaving the page")
	}
}

// TestAudioSounds keeps the made sounds valid WAV files: the moments' mono and the player's track stereo, twenty seconds long.
func TestAudioSounds(t *testing.T) {
	check := func(data []byte, channels int) time.Duration {
		if string(data[:4]) != "RIFF" || string(data[8:16]) != "WAVEfmt " || string(data[36:40]) != "data" {
			t.Fatalf("not a WAV file: % x", data[:44])
		}
		if got := int(binary.LittleEndian.Uint16(data[22:])); got != channels {
			t.Fatalf("%d channels, want %d", got, channels)
		}
		size := binary.LittleEndian.Uint32(data[40:])
		if int(size) != len(data)-44 {
			t.Fatalf("data of %d bytes in a file of %d", size, len(data))
		}
		return time.Duration(size) * time.Second / time.Duration(audioRate*2*channels)
	}
	for _, m := range moments {
		if d := check(synthWAV(m.tones, false), 1); d <= 0 || d > time.Second {
			t.Fatalf("%s lasts %v", m.name, d)
		}
	}
	if d := check(tuneWAV(), 2); d < 19*time.Second || d > 21*time.Second {
		t.Fatalf("the track lasts %v", d)
	}
}
