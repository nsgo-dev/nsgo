package driver

import (
	"math"
	"testing"
	"time"
)

func TestAnimatorOverwriteAndReleaseClearActiveSnaps(t *testing.T) {
	a := NewAnimator(func(Event) {})
	a.Apply([]AnimationOp{
		{Kind: AnimCreateValue, Node: 1, Value: 0},
		{Kind: AnimCreateDiffClamp, Node: 2, Input: 1, Min: 0, Max: 40, Snap: true},
		{Kind: AnimCreateDiffClamp, Node: 3, Input: 1, Min: 0, Max: 40, Snap: true},
		{Kind: AnimBindScroll, View: 9, Y: 1},
		{Kind: AnimBind, View: 10, Prop: PropTranslateY, Node: 2},
		{Kind: AnimBind, View: 11, Prop: PropTranslateY, Node: 3},
	})
	a.Value(2)
	a.Value(3)
	a.Scroll(9, Point{Y: 20})
	a.Value(2)
	a.Value(3)
	a.Settle(9)
	if !a.Running() || !a.Ending() {
		t.Fatalf("expected active snaps: running=%v ending=%v", a.Running(), a.Ending())
	}
	epoch1 := a.DriversEpoch()

	// Overwriting node 2 clears its active snap while keeping node 3 settling.
	a.Apply([]AnimationOp{{Kind: AnimCreateDiffClamp, Node: 2, Input: 1, Min: 0, Max: 40, Snap: true}})
	if a.DriversEpoch() == epoch1 {
		t.Fatal("overwriting an active snap did not advance DriversEpoch")
	}
	if !a.Running() {
		t.Fatal("node 3 snap should still be active")
	}
	epoch2 := a.DriversEpoch()

	// Releasing node 3 clears the last active snap and leaves no deadline or frame demand.
	a.Apply([]AnimationOp{{Kind: AnimRelease, Node: 3}})
	if a.DriversEpoch() == epoch2 {
		t.Fatal("releasing an active snap did not advance DriversEpoch")
	}
	if a.Running() || a.Ending() {
		t.Fatalf("expected idle after releasing all snaps: running=%v ending=%v", a.Running(), a.Ending())
	}
	if _, ok := a.Deadline(time.Second); ok {
		t.Fatal("expected no deadline after all snaps cleared")
	}
	if a.WantsFrames(func(NodeID) bool { return true }) {
		t.Fatal("expected WantsFrames=false after all snaps cleared")
	}
}

func TestAnimatorDependsOnBoundedLinearAndCycleSafe(t *testing.T) {
	// 63-layer diamond Math DAG: exponential O(2^63) under recursive DFS, linear under BFS.
	a := NewAnimator(func(Event) {})
	ops := []AnimationOp{{Kind: AnimCreateValue, Node: 1, Value: 0}}
	for i := uint32(2); i <= 64; i++ {
		prev := i - 1
		ops = append(ops, AnimationOp{
			Kind: AnimCreateMath,
			Node: i,
			Math: MathAdd,
			A:    Operand{Node: prev},
			B:    Operand{Node: prev},
		})
	}
	// Node 65 is a snapping diffClamp reading node 64 (63 edges from node 1, within 65-edge bound).
	ops = append(ops,
		AnimationOp{Kind: AnimCreateDiffClamp, Node: 65, Input: 64, Min: 0, Max: 100, Snap: true},
		AnimationOp{Kind: AnimBindScroll, View: 7, Y: 1},
	)
	a.Apply(ops)
	if !a.dependsOn(64, [2]uint32{0, 1}) {
		t.Fatal("expected 63-layer diamond to reach scroll source node 1")
	}

	// Chain exceeding maxDependsDepth+1 (65) edges is bounded and returns false.
	deep := NewAnimator(func(Event) {})
	deepOps := []AnimationOp{{Kind: AnimCreateValue, Node: 1, Value: 0}}
	for i := uint32(2); i <= 70; i++ {
		deepOps = append(deepOps, AnimationOp{
			Kind:  AnimCreateInterpolate,
			Node:  i,
			Input: i - 1,
			Interpolation: &Interpolation{
				Input:  []float64{0, 1},
				Output: []float64{0, 1},
			},
		})
	}
	deep.Apply(deepOps)
	if !deep.dependsOn(66, [2]uint32{0, 1}) {
		t.Fatal("expected 65-edge chain (node 66 -> 1) to be reachable")
	}
	if deep.dependsOn(67, [2]uint32{0, 1}) {
		t.Fatal("expected 66-edge chain (node 67 -> 1) to exceed depth bound")
	}

	// Cycle in Math nodes must terminate cleanly without recursing infinitely.
	cyc := NewAnimator(func(Event) {})
	cyc.Apply([]AnimationOp{
		{Kind: AnimCreateMath, Node: 10, Math: MathAdd, A: Operand{Node: 11}, B: Operand{Const: 1}},
		{Kind: AnimCreateMath, Node: 11, Math: MathAdd, A: Operand{Node: 10}, B: Operand{Const: 1}},
	})
	if cyc.dependsOn(10, [2]uint32{0, 99}) {
		t.Fatal("cycle should not match unrelated source")
	}
}

func TestAnimatorIncrementalConsumersAndWantsFrames(t *testing.T) {
	var events []Event
	a := NewAnimator(func(e Event) { events = append(events, e) })
	ops := []AnimationOp{
		{Kind: AnimCreateValue, Node: 1, Value: 0},
		{Kind: AnimCreateValue, Node: 2, Value: 10},
		{Kind: AnimCreateMath, Node: 3, Math: MathMul, A: Operand{Node: 1}, B: Operand{Const: 2}},
		{Kind: AnimBind, View: 1, Prop: PropTranslateX, Node: 3},
	}
	for i := NodeID(2); i <= 200; i++ {
		ops = append(ops, AnimationOp{Kind: AnimBind, View: i, Prop: PropOpacity, Node: 2})
	}
	a.Apply(ops)
	// Drain initial bind changes.
	a.Changed(func(NodeID, AnimatedValues) {})

	// Start a finite timing on node 1 while view 1 is hidden.
	a.Apply([]AnimationOp{{
		Kind: AnimStart,
		ID:   1,
		Animation: &Animation{
			Kind:   AnimationTiming,
			Value:  1,
			To:     100,
			Timing: TimingConfig{Duration: 200 * time.Millisecond},
		},
	}})

	visible := false
	checks := 0
	visFn := func(id NodeID) bool {
		checks++
		return id == 1 && visible
	}
	if a.WantsFrames(visFn) {
		t.Fatal("hidden animated consumer should not ask for frames")
	}
	checksAfterFirst := checks
	// Second call hits the epoch cache with zero visibility queries.
	if a.WantsFrames(visFn) {
		t.Fatal("cached hidden consumer should stay false")
	}
	if checks != checksAfterFirst {
		t.Fatalf("expected epoch cache hit, visibility queried %d extra times", checks-checksAfterFirst)
	}
	if !a.Running() || !a.Ending() {
		t.Fatal("hidden finite animation must remain Running and Ending")
	}
	// Deadline is reported for hidden finite animation.
	if _, ok := a.Deadline(0); !ok {
		t.Fatal("expected finite deadline for suppressed timing animation")
	}

	// Step only touches view 1, not the 199 idle views bound to node 2.
	a.Step(0)
	a.Step(100 * time.Millisecond)
	var notified []NodeID
	a.Changed(func(id NodeID, _ AnimatedValues) { notified = append(notified, id) })
	if len(notified) != 1 || notified[0] != 1 {
		t.Fatalf("incremental Changed notified %v, want only [1]", notified)
	}

	// Reveal view 1: InvalidateVisibility + MarkBoundDirty refreshes view 1.
	visible = true
	a.InvalidateVisibility()
	if !a.WantsFrames(visFn) {
		t.Fatal("revealed consumer must ask for frames")
	}
	a.MarkBoundDirty()
	if !a.HasPending() {
		t.Fatal("MarkBoundDirty should mark pending changes")
	}

	// Finish finite timing and verify endless loop reports no deadline.
	a.Step(250 * time.Millisecond)
	if len(events) != 1 || !events[0].Finished {
		t.Fatalf("expected finite timing to finish, events=%+v", events)
	}
	a.Apply([]AnimationOp{{
		Kind: AnimStart,
		ID:   2,
		Animation: &Animation{
			Kind: AnimationLoop,
			Steps: []*Animation{{
				Kind:   AnimationTiming,
				Value:  1,
				To:     1,
				Timing: TimingConfig{Duration: time.Second},
			}},
		},
	}})
	visible = false
	a.InvalidateVisibility()
	if a.WantsFrames(visFn) {
		t.Fatal("hidden endless loop must not ask for frames")
	}
	if _, ok := a.Deadline(time.Second); ok {
		t.Fatal("hidden endless loop must not schedule a deadline timer")
	}

	// Visible sticky scroll view bound to node 3 asks for frames.
	a.BindSticky(50, []uint32{3})
	if !a.WantsFrames(func(id NodeID) bool { return id == 50 }) {
		t.Fatal("visible sticky scroll view bound to animating node must ask for frames")
	}
	a.Forget(50)
	if a.WantsFrames(func(id NodeID) bool { return id == 50 }) {
		t.Fatal("forgotten sticky scroll view must not ask for frames")
	}
}

func TestStepFrameStallProtectionForValuesLayoutAndTransitions(t *testing.T) {
	// 1. Animated value via Animator.StepFrame vs Step.
	a := NewAnimator(func(Event) {})
	a.Apply([]AnimationOp{
		{Kind: AnimCreateValue, Node: 1, Value: 0},
		{Kind: AnimStart, ID: 1, Animation: &Animation{
			Kind:   AnimationTiming,
			Value:  1,
			To:     100,
			Timing: TimingConfig{Duration: 200 * time.Millisecond},
		}},
	})
	a.StepFrame(0)
	// Stalled 100ms before next display frame -> shifts start so it's 1 frame (~16.67ms) along.
	a.StepFrame(100 * time.Millisecond)
	oneFrame := (time.Second / 60).Seconds()
	wantVal := 100.0 * oneFrame / 0.2
	if got, _, _ := a.Value(1); math.Abs(got-wantVal) > 0.5 {
		t.Fatalf("stalled StepFrame value = %v, want ~%v", got, wantVal)
	}

	// 2. LayoutMotion.StepFrame vs Step (deadline step never shifts start).
	from := Bounds{Origin: Point{X: 0}, Size: Size{Width: 100, Height: 50}}
	to := Bounds{Origin: Point{X: 100}, Size: Size{Width: 100, Height: 50}}
	tr := LayoutTransition{Curve: LayoutLinear, Duration: 200 * time.Millisecond}

	for _, stall := range []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 500 * time.Millisecond} {
		m := StartLayoutMotion(from, to, tr, 0)
		m.StepFrame(0)
		shown, done := m.StepFrame(stall)
		if done {
			t.Fatalf("stall %v finished motion prematurely", stall)
		}
		if math.Abs(float64(shown.Origin.X)-wantVal) > 0.5 {
			t.Fatalf("stall %v: shown.X = %v, want ~%v", stall, shown.Origin.X, wantVal)
		}
	}
	// Normal frame on time (16ms) shifts nothing.
	mNormal := StartLayoutMotion(from, to, tr, 0)
	mNormal.StepFrame(0)
	mNormal.StepFrame(16 * time.Millisecond)
	shown, _ := mNormal.StepFrame(100 * time.Millisecond)
	if math.Abs(float64(shown.Origin.X)-50) > 0.1 {
		t.Fatalf("on-time frame at 100ms: shown.X = %v, want 50", shown.Origin.X)
	}
	// Deadline Step (not StepFrame) keeps real time and subsequent StepFrame follows the clock.
	mDead := StartLayoutMotion(from, to, LayoutTransition{Curve: LayoutLinear, Duration: 300 * time.Millisecond}, 0)
	mDead.StepFrame(0)
	shown, _ = mDead.Step(101 * time.Millisecond)
	if math.Abs(float64(shown.Origin.X)-100.0*101.0/300.0) > 0.2 {
		t.Fatalf("deadline step at 101ms: shown.X = %v", shown.Origin.X)
	}
	shown, _ = mDead.StepFrame(150 * time.Millisecond)
	if math.Abs(float64(shown.Origin.X)-50) > 0.2 {
		t.Fatalf("post-deadline StepFrame at 150ms: shown.X = %v, want 50", shown.Origin.X)
	}

	// 3. LayoutPhase.StepFrame vs Step.
	ph := StartLayoutPhase(LayoutTransition{Curve: LayoutLinear, Duration: 200 * time.Millisecond}, 0)
	ph.StepFrame(0)
	p, done := ph.StepFrame(250 * time.Millisecond)
	if done || math.Abs(p-oneFrame/0.2) > 0.01 {
		t.Fatalf("stalled LayoutPhase: p=%v done=%v, want ~%v false", p, done, oneFrame/0.2)
	}

	// 4. StyleTransition.StepFrame vs At.
	st := StartStyleTransition(nil,
		ViewStyle{Opacity: 0},
		ViewStyle{Opacity: 1, Transition: Transition{Duration: 200 * time.Millisecond, Properties: TransitionOpacity}},
		0, TransitionOpacity, AnimatedValues{},
	)
	st.StepFrame(0)
	vs, done := st.StepFrame(250 * time.Millisecond)
	if done || math.Abs(float64(vs.Opacity)-oneFrame/0.2) > 0.01 {
		t.Fatalf("stalled StyleTransition: opacity=%v done=%v", vs.Opacity, done)
	}

	// 5. LayoutAnimation.End accounts for all configured phases' delays and durations.
	la := LayoutAnimation{
		Create: &LayoutTransition{Curve: LayoutLinear, Delay: 100 * time.Millisecond, Duration: 150 * time.Millisecond},
		Update: &LayoutTransition{Curve: LayoutLinear, Delay: 400 * time.Millisecond, Duration: 500 * time.Millisecond},
		Delete: &LayoutTransition{Curve: LayoutLinear, Duration: 200 * time.Millisecond},
	}
	if got := la.End(); got != 900*time.Millisecond {
		t.Fatalf("LayoutAnimation.End() = %v, want 900ms", got)
	}
	// KeyframeAnimation.TotalDuration & StyleSettleTime.
	fin := KeyframeAnimation{Keyframes: KeyframesSpin, Delay: 50 * time.Millisecond, Duration: 200 * time.Millisecond, Iterations: 2}
	if got := fin.TotalDuration(); got != 450*time.Millisecond {
		t.Fatalf("finite keyframe TotalDuration = %v, want 450ms", got)
	}
	endless := KeyframeAnimation{Keyframes: KeyframesSpin, Delay: 50 * time.Millisecond, Duration: 200 * time.Millisecond, Iterations: 0}
	if got := endless.TotalDuration(); got != 0 {
		t.Fatalf("endless keyframe TotalDuration = %v, want 0", got)
	}
	if got := StyleSettleTime(&ViewStyle{
		Transition: Transition{Duration: 100 * time.Millisecond},
		Animation:  fin,
	}); got != 450*time.Millisecond {
		t.Fatalf("StyleSettleTime = %v, want 450ms", got)
	}
}

func TestAnimatorNextStep(t *testing.T) {
	a := NewAnimator(func(Event) {})
	if _, ok := a.NextStep(0); ok {
		t.Fatal("idle NextStep = ok, want false")
	}

	a.Apply([]AnimationOp{
		{Kind: AnimCreateValue, Node: 1, Value: 0},
		{Kind: AnimCreateValue, Node: 2, Value: 0},
		{Kind: AnimStart, ID: 1, Endless: true, Animation: &Animation{
			Kind: AnimationTiming, Value: 1, To: 1,
			Timing: TimingConfig{Duration: time.Second}, FrameRate: 10,
		}},
	})
	// Unmoved capped run is due immediately.
	if rem, ok := a.NextStep(0); !ok || rem != 0 {
		t.Fatalf("unmoved capped NextStep = (%v, %v), want (0, true)", rem, ok)
	}
	a.Step(10 * time.Millisecond)
	if rem, ok := a.NextStep(10 * time.Millisecond); !ok || rem != 100*time.Millisecond {
		t.Fatalf("after first step NextStep = (%v, %v), want (100ms, true)", rem, ok)
	}
	if rem, ok := a.NextStep(40 * time.Millisecond); !ok || rem != 70*time.Millisecond {
		t.Fatalf("mid-period NextStep = (%v, %v), want (70ms, true)", rem, ok)
	}
	// Early wakeup before frameSlack keeps remaining time small instead of skipping a full period.
	a.Step(105 * time.Millisecond)
	if rem, ok := a.NextStep(105 * time.Millisecond); !ok || rem != 5*time.Millisecond {
		t.Fatalf("early-step NextStep = (%v, %v), want (5ms, true)", rem, ok)
	}

	// Adding a second capped run requests an immediate tick for its first step, then takes the minimum remaining.
	a.Apply([]AnimationOp{
		{Kind: AnimStart, ID: 2, Endless: true, Animation: &Animation{
			Kind: AnimationTiming, Value: 2, To: 1,
			Timing: TimingConfig{Duration: time.Second}, FrameRate: 20,
		}},
	})
	if rem, ok := a.NextStep(105 * time.Millisecond); !ok || rem != 0 {
		t.Fatalf("with new capped run NextStep = (%v, %v), want (0, true)", rem, ok)
	}
	a.Step(110 * time.Millisecond) // both run 1 (due at 110ms) and run 2 (unmoved) step
	if rem, ok := a.NextStep(110 * time.Millisecond); !ok || rem != 50*time.Millisecond {
		t.Fatalf("two capped runs NextStep = (%v, %v), want (50ms, true)", rem, ok)
	}

	// Adding an uncapped run drops pacing immediately.
	a.Apply([]AnimationOp{
		{Kind: AnimCreateValue, Node: 3, Value: 0},
		{Kind: AnimStart, ID: 3, Animation: &Animation{
			Kind: AnimationTiming, Value: 3, To: 1,
			Timing: TimingConfig{Duration: 200 * time.Millisecond},
		}},
	})
	if _, ok := a.NextStep(110 * time.Millisecond); ok {
		t.Fatal("with uncapped run NextStep = ok, want false")
	}
	// Stopping the uncapped run restores capped pacing.
	a.Apply([]AnimationOp{{Kind: AnimStop, ID: 3}})
	if rem, ok := a.NextStep(120 * time.Millisecond); !ok || rem != 40*time.Millisecond {
		t.Fatalf("after stopping uncapped NextStep = (%v, %v), want (40ms, true)", rem, ok)
	}
}
