//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLinuxClockDemandPacingAndPromotion(t *testing.T) {
	epoch := time.Now()
	w := &window{
		epoch:    epoch,
		animator: driver.NewAnimator(func(driver.Event) {}),
		root:     1,
		env: driver.Environment{
			DisplayID: "dp-1",
			Displays:  []driver.DisplayInfo{{ID: "dp-1", RefreshRate: 60}},
		},
	}
	root := &view{id: 1, style: &driver.ViewStyle{Opacity: 1}}
	box := &view{id: 2, parent: root, style: &driver.ViewStyle{Opacity: 1}}
	w.views = []*view{nil, root, box}

	// Idle window needs no clock.
	if mode, delay := w.clockDemand(epoch); mode != clockStopped || delay != 0 {
		t.Fatalf("idle clockDemand = (%v, %v), want (clockStopped, 0)", mode, delay)
	}

	// A single 10 Hz capped animation paces the clock (immediate first tick, then 100ms).
	w.animator.Apply([]driver.AnimationOp{
		{Kind: driver.AnimCreateValue, Node: 1, Value: 0},
		{Kind: driver.AnimBind, View: 2, Prop: driver.PropTranslateX, Node: 1},
		{Kind: driver.AnimStart, ID: 1, Endless: true, Animation: &driver.Animation{
			Kind: driver.AnimationTiming, Value: 1, To: 100,
			Timing: driver.TimingConfig{Duration: time.Second}, FrameRate: 10,
		}},
	})
	if mode, delay := w.clockDemand(epoch); mode != clockPaced || delay != 0 {
		t.Fatalf("new capped run clockDemand = (%v, %v), want (clockPaced, 0)", mode, delay)
	}
	w.animator.Step(0)
	if mode, delay := w.clockDemand(epoch); mode != clockPaced || delay != 100*time.Millisecond {
		t.Fatalf("after first step clockDemand = (%v, %v), want (clockPaced, 100ms)", mode, delay)
	}

	// Adding a 60 Hz capped run (at refresh rate) promotes to the display clock.
	w.animator.Apply([]driver.AnimationOp{
		{Kind: driver.AnimCreateValue, Node: 2, Value: 0},
		{Kind: driver.AnimBind, View: 2, Prop: driver.PropTranslateY, Node: 2},
		{Kind: driver.AnimStart, ID: 2, Endless: true, Animation: &driver.Animation{
			Kind: driver.AnimationTiming, Value: 2, To: 100,
			Timing: driver.TimingConfig{Duration: time.Second}, FrameRate: 60,
		}},
	})
	if mode, _ := w.clockDemand(epoch); mode != clockDisplay {
		t.Fatalf("at-refresh capped run clockDemand = %v, want clockDisplay", mode)
	}
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimStop, ID: 2}})
	if mode, _ := w.clockDemand(epoch); mode != clockPaced {
		t.Fatalf("after stopping 60 Hz run clockDemand = %v, want clockPaced", mode)
	}

	// RequestFrame promotes immediately to display rate.
	w.frameWanted.Store(true)
	if mode, _ := w.clockDemand(epoch); mode != clockDisplay {
		t.Fatalf("with frameWanted clockDemand = %v, want clockDisplay", mode)
	}
	w.frameWanted.Store(false)

	// Uncapped animated run promotes immediately to display rate.
	w.animator.Apply([]driver.AnimationOp{
		{Kind: driver.AnimStart, ID: 3, Animation: &driver.Animation{
			Kind: driver.AnimationTiming, Value: 2, To: 50,
			Timing: driver.TimingConfig{Duration: 200 * time.Millisecond},
		}},
	})
	if mode, _ := w.clockDemand(epoch); mode != clockDisplay {
		t.Fatalf("with uncapped run clockDemand = %v, want clockDisplay", mode)
	}
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimStop, ID: 3}})
	if mode, _ := w.clockDemand(epoch); mode != clockPaced {
		t.Fatalf("after stopping uncapped run clockDemand = %v, want clockPaced", mode)
	}

	// Performance HUD keeps capped animations on the display clock, but does not wake an idle window.
	w.hud = &hud{}
	if mode, _ := w.clockDemand(epoch); mode != clockDisplay {
		t.Fatalf("with perf HUD and capped run clockDemand = %v, want clockDisplay", mode)
	}
	w.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimStop, ID: 1}})
	if mode, _ := w.clockDemand(epoch); mode != clockStopped {
		t.Fatalf("idle with perf HUD clockDemand = %v, want clockStopped", mode)
	}
	w.hud = nil

	// Capped KeyframeAnimation paces to its rate and clamps to its finite end.
	kf := driver.KeyframeAnimation{
		Keyframes:  driver.KeyframesSpin,
		Duration:   180 * time.Millisecond,
		Iterations: 1,
		FrameRate:  10,
	}
	box.style = &driver.ViewStyle{Opacity: 1, Animation: kf}
	box.keyframeStart = epoch
	w.animating = []*view{box}
	w.resetKeyframePacer(box, kf)
	if mode, delay := w.clockDemand(epoch); mode != clockPaced || delay != 0 {
		t.Fatalf("new capped keyframe clockDemand = (%v, %v), want (clockPaced, 0)", mode, delay)
	}
	w.stepKeyframe(box, kf, 0)
	if mode, delay := w.clockDemand(epoch); mode != clockPaced || delay != 100*time.Millisecond {
		t.Fatalf("capped keyframe period 0 clockDemand = (%v, %v), want (clockPaced, 100ms)", mode, delay)
	}
	w.stepKeyframe(box, kf, 100*time.Millisecond)
	if mode, delay := w.clockDemand(epoch.Add(100 * time.Millisecond)); mode != clockPaced || delay != 80*time.Millisecond {
		t.Fatalf("capped keyframe final period clockDemand = (%v, %v), want (clockPaced, 80ms)", mode, delay)
	}

	// A style transition on the same view promotes to display rate.
	box.transition = &transition{}
	if mode, _ := w.clockDemand(epoch.Add(100 * time.Millisecond)); mode != clockDisplay {
		t.Fatalf("with style transition clockDemand = %v, want clockDisplay", mode)
	}
}
