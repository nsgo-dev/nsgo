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
