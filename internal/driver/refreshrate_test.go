package driver

import (
	"testing"
	"time"
)

func TestRefreshRateSamplerEstimatesMedian(t *testing.T) {
	for _, tc := range []struct {
		name     string
		interval time.Duration
		want     float64
	}{
		{"60Hz", time.Second / 60, 60},
		{"120Hz", time.Second / 120, 120},
		{"90Hz", time.Second / 90, 90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s RefreshRateSampler
			s.Start()
			if !s.Active() {
				t.Fatal("sampler not active after Start")
			}
			var got float64
			var done bool
			now := time.Second
			for range 20 {
				got, done = s.Sample(now)
				if done {
					break
				}
				now += tc.interval
			}
			if !done || s.Active() {
				t.Fatalf("done=%v active=%v, want done=true active=false", done, s.Active())
			}
			if got != tc.want {
				t.Fatalf("rate = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRefreshRateSamplerSkipsStallsAndStops(t *testing.T) {
	var s RefreshRateSampler
	s.Start()
	now := time.Second
	// Feed stalled gaps (>100ms) for the entire frame cap: no valid intervals -> 0 Hz.
	var got float64
	var done bool
	for range 30 {
		got, done = s.Sample(now)
		if done {
			break
		}
		now += 200 * time.Millisecond
	}
	if !done || got != 0 || s.Active() {
		t.Fatalf("stalled frames: rate=%v done=%v active=%v, want 0, true, false", got, done, s.Active())
	}

	// Restarting with a couple of stalled frames mixed into 60 Hz frames still estimates 60 Hz.
	s.Start()
	now = time.Second
	for i := range 24 {
		got, done = s.Sample(now)
		if done {
			break
		}
		if i == 2 || i == 7 {
			now += 150 * time.Millisecond
		} else {
			now += time.Second / 60
		}
	}
	if !done || got != 60 {
		t.Fatalf("mixed stalls: rate=%v done=%v, want 60, true", got, done)
	}

	// Stop cancels an active measurement without producing a rate.
	s.Start()
	s.Sample(time.Second)
	s.Stop()
	if s.Active() {
		t.Fatal("active after Stop")
	}
	if r, d := s.Sample(2 * time.Second); r != 0 || d {
		t.Fatalf("Sample after Stop = (%v, %v), want (0, false)", r, d)
	}
}
