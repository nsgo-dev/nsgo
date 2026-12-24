package driver

import (
	"math"
	"testing"
	"time"
)

// TestAudioClockSchedulesOnTheRunningClock schedules two starts 500 ms apart, the second 70 ms later, on contexts whose clock runs, starts late or stands still across a suspension, and checks that each lands where the context's clock reaches its time, so they stay 500 ms apart.
func TestAudioClockSchedulesOnTheRunningClock(t *testing.T) {
	const quantum = 128.0 / 48000
	t0 := time.Unix(1000, 0)
	since := func(w time.Time, d time.Duration) float64 { return w.Sub(t0.Add(d)).Seconds() }
	for _, tc := range []struct {
		name string
		// clock is the context's time at w on the Go clock, before render callbacks step it, and whether the context reports running.
		clock func(w time.Time) (float64, bool)
	}{
		{"a running clock", func(w time.Time) (float64, bool) { return 3 + since(w, 0), true }},
		// A context reports running before its first render, which Chrome holds back until a source plays.
		{"a clock that starts late", func(w time.Time) (float64, bool) { return max(since(w, 100*time.Millisecond), 0), true }},
		// The clock stops at 5 s when the context is suspended, before the first start; the context reports running again at 120 ms and renders from 150 ms.
		{"a clock resumed after a suspension", func(w time.Time) (float64, bool) {
			if w.Before(t0.Add(-10 * time.Millisecond)) {
				return 5 + since(w, -10*time.Millisecond), true
			}
			return 5 + max(since(w, 150*time.Millisecond), 0), !w.Before(t0.Add(120 * time.Millisecond))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c AudioClock
			update := func(w time.Time) bool {
				exact, running := tc.clock(w)
				return c.Update(w, math.Floor(exact/quantum)*quantum, running)
			}
			// A start keeps its context time unless it was scheduled on a pending anchor, which moves it once the clock runs, as the backends move their sources.
			type start struct {
				at      time.Time
				when    float64
				pending bool
			}
			var starts []*start
			step := func(w time.Time) {
				if update(w) {
					for _, s := range starts {
						if s.pending {
							s.when, s.pending = c.Time(s.at), false
						}
					}
				}
			}
			schedule := func(w, at time.Time) {
				step(w)
				starts = append(starts, &start{at: at, when: c.Time(at), pending: c.Pending()})
			}
			// The context ran before, so the clock has an anchor from a running clock.
			step(t0.Add(-500 * time.Millisecond))
			first := t0.Add(600 * time.Millisecond)
			schedule(t0, first)
			for d := 5 * time.Millisecond; d < 70*time.Millisecond; d += 5 * time.Millisecond {
				step(t0.Add(d))
			}
			schedule(t0.Add(70*time.Millisecond), first.Add(500*time.Millisecond))
			for d := 75 * time.Millisecond; d < 300*time.Millisecond; d += 5 * time.Millisecond {
				step(t0.Add(d))
			}
			if c.Pending() {
				t.Fatal("the anchor is still pending on a running clock")
			}
			for i, s := range starts {
				if want, _ := tc.clock(s.at); math.Abs(s.when-want) > quantum {
					t.Errorf("start %d at context time %.4f, where the context's clock reaches its time at %.4f", i, s.when, want)
				}
			}
			if gap := starts[1].when - starts[0].when; math.Abs(gap-0.5) > 1e-9 {
				t.Errorf("starts %.4fs apart, want 0.5s", gap)
			}
		})
	}
}
