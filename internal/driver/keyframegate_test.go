package driver

import (
	"testing"
	"time"
	"unsafe"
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

// Every view of the web, macOS and iOS backends has a gate, so it takes one word, and only reduced motion makes it hold more.
func TestKeyframeGateIsSmall(t *testing.T) {
	var g KeyframeGate
	if got, word := unsafe.Sizeof(g), unsafe.Sizeof(uintptr(0)); got != word {
		t.Errorf("a gate takes %d bytes, want %d", got, word)
	}
	loop := KeyframeAnimation{Keyframes: KeyframesPing, Duration: time.Second}
	if n := testing.AllocsPerRun(100, func() { g.Pass(loop, false) }); n != 0 {
		t.Errorf("passing keyframes through allocates %v times, want none", n)
	}
	g.Pass(loop, true)
	if n := testing.AllocsPerRun(100, func() { g.Pass(loop, true) }); n != 0 {
		t.Errorf("holding the same keyframes again allocates %v times, want none", n)
	}
}
