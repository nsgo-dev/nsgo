//go:build linux && !android

package linux

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestCappedAnimationPacesIdleClockAndPromotes verifies on a live GTK window
// that a capped AtFrameRate animation runs on a paced timer instead of the
// display GdkFrameClock, promotes immediately when RequestAnimationFrame
// arrives, demotes back once display-rate work finishes, and stops completely
// when all animations stop.
func TestCappedAnimationPacesIdleClockAndPromotes(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const title = "nsgo-capped-clock-pace"
	var (
		scope     *core.Scope
		cappedRun *core.AnimationRun
		boxX      *core.AnimatedValue
		frameAt   = make(chan time.Time, 1)
		ready     atomic.Bool
	)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		scope = cx
		boxX = core.NewAnimatedValue(cx, 0)
		anim := core.Loop(core.Timing(boxX, 100, core.TimingConfig{Duration: time.Second}), 0)
		cappedRun = cx.StartAnimation(core.AtFrameRate(anim, 4), nil) // 250 ms period
		ready.Store(true)
		cx.SetTitle(title + "|ready")
		return core.View{
			Style: core.Style{
				Width:      core.Pt(40),
				Height:     core.Pt(40),
				Background: core.RGB(0x2266ff),
				Animated:   &core.AnimatedStyle{TranslateX: boxX},
			},
		}
	}, Options{Title: title, Width: 200, Height: 200})
	waitForTitle(t, w, title+"|ready")

	waitState := func(what string, check func() bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(15 * time.Millisecond) {
			var ok bool
			w.onLoop(t, func() { ok = check() })
			if ok {
				return
			}
		}
		var ticking, clockOn bool
		var pacedID uint32
		w.onLoop(t, func() { ticking, clockOn, pacedID = w.ticking, w.clockOn.Load(), w.pacedID })
		t.Fatalf("%s: ticking=%v clockOn=%v pacedID=%d", what, ticking, clockOn, pacedID)
	}

	// Only a 4 Hz capped animation is active: GdkFrameClock stays parked while the paced timer runs.
	waitState("capped animation should pace without GdkFrameClock", func() bool {
		return !w.ticking && !w.clockOn.Load() && w.pacedID != 0 && w.animatorWantsFrames()
	})

	// RequestAnimationFrame promotes immediately without waiting for the 250 ms capped period.
	reqStart := time.Now()
	scope.Post(func() {
		scope.RequestAnimationFrame(func(at time.Time) {
			select {
			case frameAt <- at:
			default:
			}
		})
	})
	select {
	case <-frameAt:
		if took := time.Since(reqStart); took > 180*time.Millisecond {
			t.Fatalf("RequestAnimationFrame waited %v behind 250ms capped timer", took)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RequestAnimationFrame did not fire")
	}

	// Once the one-shot display frame finishes, the clock demotes back to the paced timer.
	waitState("clock should demote back to paced timer", func() bool {
		return !w.ticking && !w.clockOn.Load() && w.pacedID != 0 && w.animatorWantsFrames()
	})

	// Stopping the capped animation stops both the display clock and the paced timer.
	scope.Post(func() { cappedRun.Stop() })
	waitState("stopping all animations should stop clock and paced timer", func() bool {
		return !w.ticking && !w.clockOn.Load() && w.pacedID == 0 && !w.animator.Running()
	})
}
