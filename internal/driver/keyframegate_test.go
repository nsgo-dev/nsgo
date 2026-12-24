package driver

import (
	"testing"
	"time"
)

func TestKeyframeGate(t *testing.T) {
	loop := KeyframeAnimation{Keyframes: KeyframesSpin}
	once := KeyframeAnimation{Keyframes: KeyframesPing, Iterations: 1}
	var g KeyframeGate
	for i, step := range []struct {
		in      KeyframeAnimation
		reduced bool
		runs    bool
	}{
		{loop, false, true},
		{loop, true, false},
		{loop, false, true}, // an endless one resumes
		{once, false, true},
		{once, true, false},
		{once, false, false}, // a finite one is over
		{once, false, false},
		{KeyframeAnimation{}, false, false},
		{once, false, true}, // set again, it plays
		{once, true, false},
		{loop, false, true}, // as does another
	} {
		if got := g.Pass(step.in, step.reduced); got.Active() != step.runs {
			t.Errorf("step %d: runs %v, want %v", i, got.Active(), step.runs)
		}
	}

	// One that fills forwards is held at its last step.
	held := KeyframeAnimation{Keyframes: KeyframesPing, Iterations: 2, Delay: time.Second, Fill: FillForwards}
	g = KeyframeGate{}
	g.Pass(held, true)
	_, frames := held.Cycle()
	for range 2 {
		if k, running := g.Pass(held, false).At(0); running || k != frames[len(frames)-1] {
			t.Errorf("a forwards one is at %+v, running %v, want its last step", k, running)
		}
	}
}
