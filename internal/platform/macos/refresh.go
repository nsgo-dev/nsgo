//go:build darwin && !ios

package macos

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// coalescer runs a refresh once per turn of the main queue however many notifications request it in that turn, as a display change can post several of them for each window at once (#2813).
type coalescer struct {
	pending bool
}

// request has post run run on the main queue's next turn, unless a request is already waiting or a direct refresh satisfies it first (done).
func (c *coalescer) request(post func(func()), run func()) {
	if c.pending {
		return
	}
	c.pending = true
	post(func() {
		if c.pending {
			c.pending = false
			run()
		}
	})
}

// done tells the coalescer that a refresh ran, which satisfies a request still waiting.
func (c *coalescer) done() { c.pending = false }

// headroomInterval is the least time between two environments that change only displays' HDR headroom.
const headroomInterval = 250 * time.Millisecond

// headroomGate rate-limits environments that change only displays' HDR headroom. The headroom follows the panel's brightness and steps on every frame of a brightness ramp, and each new environment updates every view that reads the environment (#2813). A held change is published by a refresh scheduled for when the interval ends, so the value the display settles at is always published.
type headroomGate struct {
	last    time.Time // when the last headroom change was published
	pending bool      // a refresh is scheduled for when the interval ends
}

// hold reports how long refresh should keep next from the engine, which already has prev: zero unless next changes only displays' headroom within headroomInterval of the last such change. schedule is whether the caller must refresh again after wait, false while a refresh is already scheduled.
func (g *headroomGate) hold(prev, next driver.Environment, now time.Time) (wait time.Duration, schedule bool) {
	if !headroomOnly(prev, next) {
		return 0, false
	}
	if wait = g.last.Add(headroomInterval).Sub(now); wait <= 0 {
		g.last = now
		return 0, false
	}
	schedule = !g.pending
	g.pending = true
	return wait, schedule
}

// fired tells the gate that the refresh it had scheduled runs.
func (g *headroomGate) fired() { g.pending = false }

// headroomOnly reports whether next differs from prev in displays' HDR headroom and nothing else, the same displays staying in HDR or out of it.
func headroomOnly(prev, next driver.Environment) bool {
	if len(prev.Displays) != len(next.Displays) || prev.Equal(next) {
		return false
	}
	same := next
	same.Displays = slices.Clone(next.Displays)
	for i := range same.Displays {
		same.Displays[i].HDRHeadroom = prev.Displays[i].HDRHeadroom
	}
	return same.Equal(prev)
}
