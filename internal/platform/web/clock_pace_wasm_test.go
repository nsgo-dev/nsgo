//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestWebClockDemandPacingAndPromotion(t *testing.T) {
	root := &view{id: 1, style: &driver.ViewStyle{Opacity: 1}}
	box := &view{id: 2, parent: root, style: &driver.ViewStyle{Opacity: 1}}
	s := &surface{
		animator: driver.NewAnimator(func(driver.Event) {}),
		root:     root,
		views:    []*view{nil, root, box},
	}
	s.watch.refreshRate = 60

	if mode, delay := s.clockDemand(0); mode != clockStopped || delay != 0 {
		t.Fatalf("idle clockDemand = (%v, %v), want (clockStopped, 0)", mode, delay)
	}

	s.animator.Apply([]driver.AnimationOp{
		{Kind: driver.AnimCreateValue, Node: 1, Value: 0},
		{Kind: driver.AnimBind, View: 2, Prop: driver.PropTranslateX, Node: 1},
		{Kind: driver.AnimStart, ID: 1, Endless: true, Animation: &driver.Animation{
			Kind: driver.AnimationTiming, Value: 1, To: 100,
			Timing: driver.TimingConfig{Duration: time.Second}, FrameRate: 10,
		}},
	})
	if mode, delay := s.clockDemand(0); mode != clockPaced || delay != 0 {
		t.Fatalf("new capped run clockDemand = (%v, %v), want (clockPaced, 0)", mode, delay)
	}
	s.animator.Step(0)
	if mode, delay := s.clockDemand(0); mode != clockPaced || delay != 100*time.Millisecond {
		t.Fatalf("after first step clockDemand = (%v, %v), want (clockPaced, 100ms)", mode, delay)
	}

	// RequestFrame promotes to display clock.
	s.frameWanted = true
	if mode, _ := s.clockDemand(0); mode != clockDisplay {
		t.Fatalf("with frameWanted clockDemand = %v, want clockDisplay", mode)
	}
	s.frameWanted = false

	// Perf monitor keeps capped runs on requestAnimationFrame, but does not demand frames when idle.
	s.perf = engine.NewPerfMonitor()
	if mode, _ := s.clockDemand(0); mode != clockDisplay {
		t.Fatalf("with perf monitor clockDemand = %v, want clockDisplay", mode)
	}
	s.perf = nil

	// Uncapped run promotes to display clock; stopping it demotes back to paced.
	s.animator.Apply([]driver.AnimationOp{
		{Kind: driver.AnimCreateValue, Node: 2, Value: 0},
		{Kind: driver.AnimBind, View: 2, Prop: driver.PropOpacity, Node: 2},
		{Kind: driver.AnimStart, ID: 2, Animation: &driver.Animation{
			Kind: driver.AnimationTiming, Value: 2, To: 0.5,
			Timing: driver.TimingConfig{Duration: 200 * time.Millisecond},
		}},
	})
	if mode, _ := s.clockDemand(0); mode != clockDisplay {
		t.Fatalf("with uncapped run clockDemand = %v, want clockDisplay", mode)
	}
	s.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimStop, ID: 2}})
	if mode, _ := s.clockDemand(0); mode != clockPaced {
		t.Fatalf("after stopping uncapped run clockDemand = %v, want clockPaced", mode)
	}

	// Stopping the last animation stops the clock.
	s.animator.Apply([]driver.AnimationOp{{Kind: driver.AnimStop, ID: 1}})
	if mode, _ := s.clockDemand(0); mode != clockStopped {
		t.Fatalf("after stopping all runs clockDemand = %v, want clockStopped", mode)
	}
}

func TestWebCappedAnimationPacesIdleClockAndPromotes(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-capped-clock-pace")
	setStyle(mount, map[string]string{"width": "240px", "height": "160px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	var (
		scope     *core.Scope
		cappedRun *core.AnimationRun
		frameAt   = make(chan time.Time, 1)
	)
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		x := core.NewAnimatedValue(cx, 0)
		anim := core.Loop(core.Timing(x, 100, core.TimingConfig{Duration: time.Second}), 0)
		cappedRun = cx.StartAnimation(core.AtFrameRate(anim, 4), nil) // 250 ms period
		return core.View{
			Style: core.Style{
				Width:      core.Pt(40),
				Height:     core.Pt(40),
				Background: core.RGB(0x2266ff),
				Animated:   &core.AnimatedStyle{TranslateX: x},
			},
		}
	}, Options{Mount: "#nsgo-capped-clock-pace"}, nil)
	defer s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
	defer s.engine.Close()

	waitState := func(what string, check func() bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(15 * time.Millisecond) {
			if check() {
				return
			}
		}
		t.Fatalf("%s: ticking=%v paced=%v running=%v", what, s.ticking, s.pacedID.Truthy(), s.animator.Running())
	}

	// Only a 4 Hz capped animation runs: rAF is parked and the paced timer is armed.
	waitState("capped animation should pace without rAF", func() bool {
		return !s.ticking && s.pacedID.Truthy() && s.animatorWantsFrames()
	})

	// RequestAnimationFrame promotes to rAF immediately without waiting for the 250 ms timer.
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

	// After the one-shot display frame completes, the surface demotes back to the paced timer.
	waitState("clock should demote back to paced timer", func() bool {
		return !s.ticking && s.pacedID.Truthy() && s.animatorWantsFrames()
	})

	// Stopping the animation stops both rAF and the paced timer.
	scope.Post(func() { cappedRun.Stop() })
	waitState("stopping all animations should stop clock and paced timer", func() bool {
		return !s.ticking && !s.pacedID.Truthy() && !s.animator.Running()
	})
}
