//go:build windows && (amd64 || arm64)

package windows

import (
	"encoding/binary"
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
)

// toneWAV is audioTestWAV's silence replaced by a 440 Hz tone.
func toneWAV(duration time.Duration) []byte {
	b := audioTestWAV(duration)
	for i := 0; 44+2*i+2 <= len(b); i++ {
		binary.LittleEndian.PutUint16(b[44+2*i:], uint16(int16(8000*math.Sin(float64(i)*2*math.Pi*440/testAudioRate))))
	}
	return b
}

// TestWindowsPlayingAudioMovesToTheChosenOutput plays a sound, then a player, on a machine with two outputs and listens to both endpoints: audio.SetOutputDevice must move the tone from one to the other and back while it plays, and the player must go on from where it was. It is audible, and skips with fewer than two outputs.
func TestWindowsPlayingAudioMovesToTheChosenOutput(t *testing.T) {
	devices := (*window)(nil).AudioOutputDevices()
	if len(devices) < 2 {
		t.Skipf("needs two outputs, has %d", len(devices))
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initCOM(); err != nil {
		t.Fatal(err)
	}
	var captures [2]*loopbackCapture
	for i := range captures {
		captures[i] = openLoopbackCaptureOf(t, devices[i].ID)
		defer captures[i].close()
	}

	scopes := make(chan *core.Scope, 1)
	startWith(t, func(cx *core.Scope) core.Node {
		scopes <- cx
		return core.View{}
	}, Options{Title: "windowsaudio|move"})
	cx := waitAudioTest(t, scopes, "the audio test window")

	choose := func(i int) {
		t.Helper()
		done := make(chan error, 1)
		cx.Post(func() { done <- audio.SetOutputDevice(cx, devices[i].ID) })
		if err := waitAudioTest(t, done, "choosing the output"); err != nil {
			t.Fatal(err)
		}
	}
	playsOn := func(what string, i int) {
		t.Helper()
		if _, ok := captures[i].firstSound(time.Now().Add(3 * time.Second)); !ok {
			t.Fatalf("%s does not reach the chosen output %s", what, devices[i].Name)
		}
		captures[1-i].drain(t, 300*time.Millisecond)
		if _, ok := captures[i].firstSound(time.Now().Add(time.Second)); !ok {
			t.Fatalf("%s stopped on the chosen output %s", what, devices[i].Name)
		}
	}
	for i := range captures {
		captures[i].drain(t, 300*time.Millisecond)
	}

	choose(0)
	loaded := make(chan *audio.Sound, 1)
	failed := make(chan error, 4)
	cx.Post(func() {
		audio.LoadSound(cx, audio.Source{Data: toneWAV(time.Second)}, func(s *audio.Sound, err error) {
			if err != nil {
				failed <- err
				return
			}
			loaded <- s
		})
	})
	var sound *audio.Sound
	select {
	case sound = <-loaded:
	case err := <-failed:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("the sound did not load")
	}
	cx.Post(func() { sound.Play(audio.Voice{Loop: true}) })
	playsOn("a looping sound", 0)
	choose(1)
	playsOn("a looping sound", 1)
	choose(0)
	playsOn("a looping sound", 0)
	cx.Post(func() { sound.Stop() })
	captures[0].drain(t, 300*time.Millisecond)

	var player *audio.Player
	position := func() time.Duration {
		t.Helper()
		at := make(chan time.Duration, 1)
		cx.Post(func() { at <- player.Position() })
		return waitAudioTest(t, at, "the player's position")
	}
	made := make(chan struct{}, 1)
	cx.Post(func() {
		player = audio.NewPlayer(cx, audio.Source{Data: toneWAV(30 * time.Second)}, audio.PlayerOptions{OnError: func(err error) { failed <- err }})
		player.Play(nil)
		made <- struct{}{}
	})
	waitAudioTest(t, made, "the player")
	playsOn("a player", 0)
	for _, i := range []int{1, 0} {
		before := position()
		time.Sleep(time.Second)
		choose(i)
		playsOn("a player", i)
		if after := position(); after <= before {
			t.Fatalf("the player went from %v back to %v as its output changed", before, after)
		}
	}
	select {
	case err := <-failed:
		t.Fatal(err)
	default:
	}
}
