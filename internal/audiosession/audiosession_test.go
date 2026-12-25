package audiosession

import (
	"slices"
	"sync"
	"testing"
	"time"
)

// move is one call of apply.
type move struct{ from, to Level }

// recordMoves has apply record its moves and the deactivation wait after, restoring both when the test ends, which waits for the session to be back at none.
func recordMoves(t *testing.T, after time.Duration, block func(move)) func() []move {
	t.Helper()
	var mu sync.Mutex
	var moves []move
	oldApply, oldAfter := apply, deactivateAfter
	apply = func(from, to Level) error {
		if block != nil {
			block(move{from, to})
		}
		mu.Lock()
		moves = append(moves, move{from, to})
		mu.Unlock()
		return nil
	}
	deactivateAfter = after
	t.Cleanup(func() {
		waitFor(t, func() bool { return holders.applied == 0 && holders.deactivation == nil })
		apply, deactivateAfter = oldApply, oldAfter
	})
	return func() []move {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(moves)
	}
}

func level() Level {
	holders.Lock()
	defer holders.Unlock()
	return holders.applied
}

func waitFor(t *testing.T, done func() bool) {
	t.Helper()
	for range 500 {
		holders.Lock()
		ok := done()
		holders.Unlock()
		if ok {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("the session did not settle")
}

// The highest level held sets the session, and releasing the last goes back to none once the deactivation runs.
func TestHighestHolderWins(t *testing.T) {
	moves := recordMoves(t, time.Millisecond, nil)
	var applied []Level
	video, err := Hold(Playback)
	if err != nil {
		t.Fatal(err)
	}
	applied = append(applied, level())
	record, _ := Hold(Recording)
	applied = append(applied, level())
	sound, _ := Hold(Ambient)
	applied = append(applied, level())
	record()
	record()
	applied = append(applied, level())
	video()
	applied = append(applied, level())
	kept, _ := Hold(Kept)
	sound()
	applied = append(applied, level())
	kept()
	waitFor(t, func() bool { return holders.applied == 0 })
	want := []Level{Playback, Recording, Recording, Playback, Ambient, Kept}
	if !slices.Equal(applied, want) {
		t.Fatalf("applied %v, want %v", applied, want)
	}
	if got, want := moves(), []move{{0, Playback}, {Playback, Recording}, {Recording, Playback}, {Playback, Ambient}, {Ambient, Kept}, {Kept, 0}}; !slices.Equal(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
}

// The last release does not deactivate the session on its caller's thread, and a hold of the same level before the deactivation runs keeps the session as it is, with no move at all.
func TestReleaseDefersDeactivation(t *testing.T) {
	moves := recordMoves(t, time.Hour, nil)
	release, _ := Hold(Playback)
	release()
	if level() != Playback {
		t.Fatalf("the session went to %v at the release, want it kept at Playback", level())
	}
	again, _ := Hold(Playback)
	holders.Lock()
	arranged := holders.deactivation != nil
	holders.Unlock()
	if arranged {
		t.Fatal("a hold left the deactivation arranged")
	}
	if got, want := moves(), []move{{0, Playback}}; !slices.Equal(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
	deactivateAfter = time.Millisecond
	again()
	waitFor(t, func() bool { return holders.applied == 0 })
	if got, want := moves(), []move{{0, Playback}, {Playback, 0}}; !slices.Equal(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
}

func TestVoiceChatArbitrationAndRoute(t *testing.T) {
	moves := recordMoves(t, time.Millisecond, nil)
	var routeMoves []struct {
		level Level
		route OutputRoute
	}
	oldApplyRoute := applyRoute
	applyRoute = func(applied Level, route OutputRoute) error {
		routeMoves = append(routeMoves, struct {
			level Level
			route OutputRoute
		}{applied, route})
		return nil
	}
	t.Cleanup(func() {
		holders.Lock()
		holders.route = RouteDefault
		holders.Unlock()
		applyRoute = oldApplyRoute
	})

	// Setting a route while inactive stores it and applies it once a session activates.
	if err := SetOutputRoute(RouteSpeaker); err != nil {
		t.Fatalf("SetOutputRoute(Speaker) inactive = %v", err)
	}
	if CurrentOutputRoute() != RouteSpeaker {
		t.Fatalf("CurrentOutputRoute = %v, want RouteSpeaker", CurrentOutputRoute())
	}
	if len(routeMoves) != 0 {
		t.Fatalf("route applied while inactive: %+v", routeMoves)
	}

	// Recording + VoiceChat -> VoiceChat wins (keeping AEC/VoiceChat active while mic records).
	rec, err := Hold(Recording)
	if err != nil {
		t.Fatal(err)
	}
	vc, err := Hold(VoiceChat)
	if err != nil {
		t.Fatal(err)
	}
	if got := level(); got != VoiceChat {
		t.Fatalf("level with Recording+VoiceChat = %v, want VoiceChat", got)
	}
	if err := SetOutputRoute(RouteEarpiece); err != nil {
		t.Fatalf("SetOutputRoute(Earpiece) = %v", err)
	}
	if err := SetOutputRoute(RouteBluetooth); err != nil {
		t.Fatalf("SetOutputRoute(Bluetooth) = %v", err)
	}
	// Dictation still beats VoiceChat.
	dict, err := Hold(Dictation)
	if err != nil {
		t.Fatal(err)
	}
	if got := level(); got != Dictation {
		t.Fatalf("level with Dictation+VoiceChat = %v, want Dictation", got)
	}
	dict()
	vc()
	rec()
	waitFor(t, func() bool { return holders.applied == 0 })

	wantMoves := []move{{0, Recording}, {Recording, VoiceChat}, {VoiceChat, Dictation}, {Dictation, VoiceChat}, {VoiceChat, Recording}, {Recording, 0}}
	if got := moves(); !slices.Equal(got, wantMoves) {
		t.Fatalf("moves = %v, want %v", got, wantMoves)
	}
	if len(routeMoves) < 3 || routeMoves[0].route != RouteSpeaker || routeMoves[len(routeMoves)-2].route != RouteBluetooth {
		t.Fatalf("unexpected route moves: %+v", routeMoves)
	}
}

// A hold of another level before the deactivation runs moves the session from the level it still has.
func TestHoldBeforeDeactivationMovesAcross(t *testing.T) {
	moves := recordMoves(t, time.Hour, nil)
	release, _ := Hold(Playback)
	release()
	mixing, _ := Hold(Mixing)
	deactivateAfter = time.Millisecond
	mixing()
	waitFor(t, func() bool { return holders.applied == 0 })
	if got, want := moves(), []move{{0, Playback}, {Playback, Mixing}, {Mixing, 0}}; !slices.Equal(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
}

// A hold that comes while the deactivation runs waits for it, then activates the session again, so the two never overlap.
func TestHoldWaitsForDeactivation(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	var first sync.Once
	moves := recordMoves(t, time.Millisecond, func(m move) {
		if m.to == 0 {
			first.Do(func() {
				close(started)
				<-finish
			})
		}
	})
	release, _ := Hold(Ambient)
	release()
	<-started
	held := make(chan func())
	go func() {
		again, _ := Hold(Ambient)
		held <- again
	}()
	select {
	case <-held:
		t.Fatal("a hold went ahead of the deactivation running")
	case <-time.After(20 * time.Millisecond):
	}
	close(finish)
	again := <-held
	if level() != Ambient {
		t.Fatalf("the session is at %v after the hold, want Ambient", level())
	}
	again()
	waitFor(t, func() bool { return holders.applied == 0 })
	if got, want := moves(), []move{{0, Ambient}, {Ambient, 0}, {0, Ambient}, {Ambient, 0}}; !slices.Equal(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
}

// MarkInterrupted forces the next Hold to re-apply and reactivate AVAudioSession
// even when want == applied within the deferred-deactivation grace window.
func TestMarkInterruptedForcesReactivation(t *testing.T) {
	moves := recordMoves(t, time.Hour, nil)
	release, err := Hold(Dictation)
	if err != nil {
		t.Fatal(err)
	}
	MarkInterrupted()
	release()
	// Within the deferred deactivation window, applied is still Dictation, but
	// interrupted is set so a new recording must re-apply and reactivate.
	again, err := Hold(Dictation)
	if err != nil {
		t.Fatal(err)
	}
	// Once reactivated, a nested Hold at the same level does not re-apply again.
	extra, err := Hold(Dictation)
	if err != nil {
		t.Fatal(err)
	}
	extra()
	deactivateAfter = time.Millisecond
	again()
	waitFor(t, func() bool { return holders.applied == 0 })
	want := []move{{0, Dictation}, {Dictation, Dictation}, {Dictation, 0}}
	if got := moves(); !slices.Equal(got, want) {
		t.Fatalf("moves = %v, want %v", got, want)
	}
}
