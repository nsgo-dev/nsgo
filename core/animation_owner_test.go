package core

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A press can start an animation and remove the view it was pressed in; the
// run lives with the value it moves, though its callback is silent.
func TestStartAnimationOutlivesStartingOwner(t *testing.T) {
	var shown *Signal[bool]
	var v *AnimatedValue
	var done []bool
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		shown = NewSignal(cx, true)
		v = NewAnimatedValue(cx, 0)
		return Show{When: shown.Get, Then: func(cx *Scope) Node {
			return View{
				TestID: "pill",
				Style:  Style{Width: Pt(50), Height: Pt(50)},
				OnPress: func(PressEvent) {
					cx.StartAnimation(Timing(v, 100, TimingConfig{Duration: time.Second}), func(finished bool) {
						done = append(done, finished)
					})
					shown.Set(false)
				},
			}
		}}
	})
	anim := driver.NewAnimator(func(e driver.Event) { h.tree.Dispatch(e) })
	commitAnimations(h, anim)
	btn := h.find("pill")
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: btn.id})
	commitAnimations(h, anim)
	if !anim.Running() {
		t.Fatal("removing the pressed view stopped the run")
	}
	anim.Step(0)
	anim.Step(time.Second)
	anim.Step(2 * time.Second)
	if got, _, ok := anim.Value(v.AnimatedNodeID()); !ok || got != 100 {
		t.Fatalf("value = %v (ok=%v), want 100", got, ok)
	}
	if anim.Running() {
		t.Fatal("finished run still runs")
	}
	if len(done) != 0 {
		t.Fatalf("done = %v, want none after the starting owner went", done)
	}
}

// Disposing the owner of any value a run moves stops the whole run, without
// calling done, even when the owner that started it lives.
func TestStartAnimationStopsWithValueOwner(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node { return View{} })
	anim := driver.NewAnimator(func(e driver.Event) { h.tree.Dispatch(e) })
	ownerA, ownerB := h.root.Child(), h.root.Child()
	v1, v2 := NewAnimatedValue(ownerA, 0), NewAnimatedValue(ownerB, 0)
	var done []bool
	h.root.StartAnimation(Parallel(
		Timing(v1, 10, TimingConfig{Duration: time.Second}),
		Timing(v2, 20, TimingConfig{Duration: time.Second}),
	), func(finished bool) { done = append(done, finished) })
	commitAnimations(h, anim)
	if !anim.Running() {
		t.Fatal("run did not start")
	}
	anim.Step(time.Second)
	ownerA.Dispose()
	commitAnimations(h, anim)
	if anim.Running() {
		t.Fatal("disposing a value's owner did not stop the run")
	}
	for _, v := range []*AnimatedValue{v1, v2} {
		if got, _, _ := anim.Value(v.AnimatedNodeID()); got != 0 {
			t.Errorf("value = %v after its owner went, want 0", got)
		}
	}
	if len(done) != 0 {
		t.Fatalf("done = %v, want none after a value's owner went", done)
	}
	ownerB.Dispose()
	commitAnimations(h, anim)
	if len(done) != 0 {
		t.Fatalf("done = %v after the other value's owner went, want none", done)
	}
}

// An effect running again keeps the run it started before, as it does not own the value, but not that run's done.
func TestStartAnimationEffectRunsAgain(t *testing.T) {
	var restart *Signal[int]
	var v *AnimatedValue
	var done []int
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		restart = NewSignal(cx, 0)
		v = NewAnimatedValue(cx, 0)
		cx.Effect(func() {
			n := restart.Get()
			if n == 1 {
				return
			}
			cx.StartAnimation(Timing(v, 100, TimingConfig{Duration: time.Second}), func(bool) { done = append(done, n) })
		})
		return View{}
	})
	anim := driver.NewAnimator(func(e driver.Event) { h.tree.Dispatch(e) })
	commitAnimations(h, anim)
	restart.Set(1)
	commitAnimations(h, anim)
	if !anim.Running() {
		t.Fatal("the effect running again stopped the run")
	}
	restart.Set(2)
	commitAnimations(h, anim)
	anim.Step(0)
	anim.Step(2 * time.Second)
	if len(done) != 1 || done[0] != 2 {
		t.Fatalf("done = %v, want only the last start's", done)
	}
}

// An endless run whose starting view went still stops while the list cell that owns its value is spare.
func TestListSpareCellsSuspendLoopWithoutItsStarter(t *testing.T) {
	var items *Signal[int]
	var shown *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
		items = NewSignal(cx, 2)
		shown = NewSignal(cx, true)
		return List{Count: items.Get, Style: Style{FlexGrow: 1}, Row: func(cx *Scope, row ListRow) Node {
			if row.Index() == 0 {
				return View{Style: Style{Height: Pt(30)}}
			}
			v := NewAnimatedValue(cx, 0)
			return View{Style: Style{Height: Pt(30)}, Children: []Node{Show{When: shown.Get, Then: func(cx *Scope) Node {
				cx.StartAnimation(Loop(Timing(v, 1, TimingConfig{Duration: time.Second}), 0), nil)
				return View{}
			}}}}
		}}
	})
	anim := driver.NewAnimator(func(e driver.Event) { h.tree.Dispatch(e) })
	commitAnimations(h, anim)
	shown.Set(false)
	commitAnimations(h, anim)
	if !anim.Running() {
		t.Fatal("the starting view going stopped the loop")
	}
	items.Set(1)
	commitAnimations(h, anim)
	if anim.Running() {
		t.Fatal("the loop runs on in a spare cell")
	}
	items.Set(2)
	commitAnimations(h, anim)
	if !anim.Running() {
		t.Fatal("the loop did not start over as the cell showed a row again")
	}
}
