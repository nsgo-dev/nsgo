//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCoalescerRunsOncePerTurn checks that requests arriving before the main queue's next turn run the refresh once, and that a refresh run directly in between satisfies them.
func TestCoalescerRunsOncePerTurn(t *testing.T) {
	var queue []func()
	post := func(fn func()) { queue = append(queue, fn) }
	turn := func() {
		fns := queue
		queue = nil
		for _, fn := range fns {
			fn()
		}
	}
	runs := 0
	run := func() { runs++ }
	var c coalescer
	for range 120 {
		c.request(post, run)
	}
	if len(queue) != 1 {
		t.Fatalf("120 requests posted %d turns, want 1", len(queue))
	}
	turn()
	if runs != 1 {
		t.Fatalf("ran %d times, want 1", runs)
	}
	c.request(post, run)
	c.request(post, run)
	c.done() // a direct refresh ran before the turn
	turn()
	if runs != 1 {
		t.Fatalf("ran %d times after a direct refresh satisfied the requests, want still 1", runs)
	}
	c.request(post, run)
	turn()
	if runs != 2 {
		t.Fatalf("ran %d times, want 2", runs)
	}
}

func headroomEnv(headroom ...float32) driver.Environment {
	env := driver.Environment{OS: driver.OSMacOS, PixelRatio: 2, DisplayID: "1"}
	for i, h := range headroom {
		env.Displays = append(env.Displays, driver.DisplayInfo{ID: string(rune('1' + i)), Scale: 2, HDRSupported: true, HDR: h > 1, HDRHeadroom: h,
			Frame: driver.Bounds{Size: driver.Size{Width: 1512, Height: 982}}})
	}
	return env
}

// TestHeadroomOnlyChange checks which environment changes count as a brightness step: a change of displays' headroom alone, never one that changes anything else as well.
func TestHeadroomOnlyChange(t *testing.T) {
	prev := headroomEnv(2, 1)
	if headroomOnly(prev, prev) {
		t.Error("equal environments count as a headroom change")
	}
	if !headroomOnly(prev, headroomEnv(2.1, 1)) {
		t.Error("a headroom step does not count as a headroom change")
	}
	moved := headroomEnv(2.1, 1)
	moved.Displays[0].Frame.Size.Width = 1800
	if headroomOnly(prev, moved) {
		t.Error("a resized display counts as a headroom change")
	}
	dark := headroomEnv(2.1, 1)
	dark.Dark = true
	if headroomOnly(prev, dark) {
		t.Error("an appearance change counts as a headroom change")
	}
	if headroomOnly(prev, headroomEnv(2)) {
		t.Error("a removed display counts as a headroom change")
	}
	if headroomOnly(prev, headroomEnv(1, 1)) {
		t.Error("leaving HDR counts as a headroom change")
	}
}

// TestHeadroomGateLimitsARamp checks that a brightness ramp stepping the headroom every frame at 120 Hz for a second publishes a few environments rather than one per frame, and that the value it settles at is published.
func TestHeadroomGateLimitsARamp(t *testing.T) {
	var g headroomGate
	start := time.Unix(1000, 0)
	published := headroomEnv(1.5)
	publishes := 0
	var trailing time.Time // when the scheduled refresh runs; zero when none is
	refresh := func(now time.Time, next driver.Environment) {
		if next.Equal(published) {
			return
		}
		wait, schedule := g.hold(published, next, now)
		if wait > 0 {
			if schedule {
				trailing = now.Add(wait)
			}
			return
		}
		published = next
		publishes++
	}
	const frames = 120
	var last driver.Environment
	for i := range frames {
		now := start.Add(time.Duration(i) * time.Second / frames)
		if !trailing.IsZero() && !now.Before(trailing) {
			trailing = time.Time{}
			g.fired()
			refresh(now, last)
		}
		last = headroomEnv(1.5 + float32(i+1)/frames*2.5)
		refresh(now, last)
	}
	if publishes > 1+int(time.Second/headroomInterval) {
		t.Errorf("a 1 s ramp at 120 Hz published %d environments, want at most %d", publishes, 1+int(time.Second/headroomInterval))
	}
	if trailing.IsZero() {
		t.Fatal("no refresh scheduled for the settled value")
	}
	g.fired()
	refresh(trailing, last)
	if !published.Equal(last) {
		t.Errorf("settled at headroom %g, published %g", last.Displays[0].HDRHeadroom, published.Displays[0].HDRHeadroom)
	}

	// Any other change goes through at once.
	dark := last
	dark.Dark = true
	if wait, _ := g.hold(last, dark, trailing.Add(time.Millisecond)); wait != 0 {
		t.Errorf("an appearance change waits %v, want none", wait)
	}
}
