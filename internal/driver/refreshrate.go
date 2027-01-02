package driver

import (
	"math"
	"slices"
	"time"
)

const (
	refreshRateIntervals  = 12
	refreshRateMaxFrames  = refreshRateIntervals * 2
	refreshRateMinSamples = 4
	refreshRateMaxDelta   = 100 * time.Millisecond
)

// RefreshRateSampler estimates a display's refresh rate in Hz from a short
// burst of display-clock timestamps, taking the rounded median interval so
// idle surfaces stop ticking once sampled.
type RefreshRateSampler struct {
	active  bool
	frames  int
	last    time.Duration
	samples []time.Duration
}

// Start resets any in-flight measurement and marks the sampler active.
func (s *RefreshRateSampler) Start() {
	s.active = true
	s.frames = 0
	s.last = 0
	s.samples = s.samples[:0]
}

// Stop cancels any in-flight measurement.
func (s *RefreshRateSampler) Stop() {
	s.active = false
	s.frames = 0
	s.last = 0
	s.samples = s.samples[:0]
}

// Active reports whether the sampler still needs display frames.
func (s *RefreshRateSampler) Active() bool { return s.active }

// Sample records a frame timestamp. When enough frames have arrived, it stops
// the sampler and returns the rounded median rate in Hz (or 0 when too few
// valid intervals were observed) with done set to true.
func (s *RefreshRateSampler) Sample(at time.Duration) (rate float64, done bool) {
	if !s.active {
		return 0, false
	}
	if delta := at - s.last; s.frames > 0 && delta > 0 && delta <= refreshRateMaxDelta {
		s.samples = append(s.samples, delta)
	}
	s.last = at
	s.frames++
	if len(s.samples) < refreshRateIntervals && s.frames < refreshRateMaxFrames {
		return 0, false
	}
	s.active = false
	if len(s.samples) < refreshRateMinSamples {
		return 0, true
	}
	slices.Sort(s.samples)
	median := s.samples[len(s.samples)/2]
	return math.Round(float64(time.Second) / float64(median)), true
}
