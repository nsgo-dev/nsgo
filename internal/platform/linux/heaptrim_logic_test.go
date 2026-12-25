package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeHeapTrimTimer struct {
	delay   time.Duration
	fn      func()
	stopped bool
}

func (f *fakeHeapTrimTimer) Stop() bool {
	if f.stopped {
		return false
	}
	f.stopped = true
	return true
}

type fakeHeapClock struct {
	now    time.Time
	timers []*fakeHeapTrimTimer
}

func newFakeHeapClock() *fakeHeapClock {
	return &fakeHeapClock{now: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeHeapClock) Now() time.Time { return c.now }

func (c *fakeHeapClock) AfterFunc(d time.Duration, fn func()) heapTrimTimer {
	t := &fakeHeapTrimTimer{delay: d, fn: fn}
	c.timers = append(c.timers, t)
	return t
}

func (c *fakeHeapClock) latest() *fakeHeapTrimTimer {
	if len(c.timers) == 0 {
		return nil
	}
	return c.timers[len(c.timers)-1]
}

func newTestHeapTrimmer(c *fakeHeapClock, trim func() bool) *heapTrimmer {
	return &heapTrimmer{
		now:       c.Now,
		afterFunc: c.AfterFunc,
		trim:      trim,
		threshold: 16,
		quiet:     500 * time.Millisecond,
		maxWait:   2 * time.Second,
		cooldown:  2 * time.Second,
	}
}

func TestViewDestroyWeight(t *testing.T) {
	heavy := []driver.ViewKind{
		driver.KindCanvas,
		driver.KindWeb,
		driver.KindVideo,
		driver.KindNative,
		driver.KindShader,
		driver.KindGPU,
		driver.KindImage,
		driver.KindModal,
	}
	for _, k := range heavy {
		if got := viewDestroyWeight(k); got != heapTrimThreshold {
			t.Errorf("viewDestroyWeight(%v) = %d, want %d", k, got, heapTrimThreshold)
		}
	}
	light := []driver.ViewKind{
		driver.KindView,
		driver.KindText,
		driver.KindInput,
		driver.KindScroll,
	}
	for _, k := range light {
		if got := viewDestroyWeight(k); got != 1 {
			t.Errorf("viewDestroyWeight(%v) = %d, want 1", k, got)
		}
	}
}

func TestHeapTrimmerThresholdAndAccumulation(t *testing.T) {
	clk := newFakeHeapClock()
	calls := 0
	tr := newTestHeapTrimmer(clk, func() bool {
		calls++
		return true
	})

	for range 15 {
		tr.recordViews(1)
	}
	if len(clk.timers) != 0 {
		t.Fatalf("scheduled %d timers below threshold, want 0", len(clk.timers))
	}

	tr.recordViews(1)
	if len(clk.timers) != 1 {
		t.Fatalf("scheduled %d timers at threshold, want 1", len(clk.timers))
	}
	if got := clk.latest().delay; got != 500*time.Millisecond {
		t.Fatalf("initial delay = %v, want 500ms", got)
	}

	clk.now = clk.now.Add(500 * time.Millisecond)
	clk.latest().fn()
	if calls != 1 {
		t.Fatalf("trim calls = %d, want 1", calls)
	}
}

func TestHeapTrimmerCoalescesBurstAndIgnoresStaleTimers(t *testing.T) {
	clk := newFakeHeapClock()
	calls := 0
	tr := newTestHeapTrimmer(clk, func() bool {
		calls++
		return true
	})

	// Five tab closes over 400ms should coalesce into a single trim 500ms after the last.
	for i := range 5 {
		tr.recordViews(viewDestroyWeight(driver.KindCanvas))
		if i < 4 {
			clk.now = clk.now.Add(100 * time.Millisecond)
		}
	}
	if len(clk.timers) != 5 {
		t.Fatalf("timers created = %d, want 5", len(clk.timers))
	}
	for i := range 4 {
		if !clk.timers[i].stopped {
			t.Fatalf("timer %d was not stopped on reschedule", i)
		}
		// Simulate a race where an already-stopped timer's callback still runs.
		clk.timers[i].fn()
	}
	if calls != 0 {
		t.Fatalf("stale timers triggered %d trims, want 0", calls)
	}
	if got := clk.latest().delay; got != 500*time.Millisecond {
		t.Fatalf("coalesced delay = %v, want 500ms", got)
	}

	clk.now = clk.now.Add(500 * time.Millisecond)
	clk.latest().fn()
	if calls != 1 {
		t.Fatalf("trim calls = %d, want 1", calls)
	}
}

func TestHeapTrimmerBoundsDeferralUnderContinuousChurn(t *testing.T) {
	clk := newFakeHeapClock()
	calls := 0
	tr := newTestHeapTrimmer(clk, func() bool {
		calls++
		return true
	})

	// Destroy every 400ms (faster than 500ms quiet) up to t=1.6s: maxWait (2s) caps the 5th delay to 400ms.
	for range 5 {
		tr.recordViews(16)
		clk.now = clk.now.Add(400 * time.Millisecond)
	}
	capped := clk.latest()
	if got := capped.delay; got != 400*time.Millisecond {
		t.Fatalf("capped delay at 1.6s = %v, want 400ms", got)
	}
	timersAtCap := len(clk.timers)

	// Continued churn at t=2.0s and t=2.1s must not cancel or invalidate the already-due maxWait timer.
	tr.recordViews(16)
	clk.now = clk.now.Add(100 * time.Millisecond)
	tr.recordViews(16)
	if len(clk.timers) != timersAtCap {
		t.Fatalf("timers created after hitting maxWait = %d, want %d", len(clk.timers), timersAtCap)
	}
	if capped.stopped {
		t.Fatal("maxWait timer was stopped by continued churn")
	}

	capped.fn()
	if calls != 1 {
		t.Fatalf("trim calls = %d, want 1", calls)
	}
}

func TestHeapTrimmerRespectsCooldown(t *testing.T) {
	clk := newFakeHeapClock()
	calls := 0
	tr := newTestHeapTrimmer(clk, func() bool {
		calls++
		return true
	})

	tr.recordSurfaceDestroy()
	clk.now = clk.now.Add(500 * time.Millisecond)
	clk.latest().fn()
	if calls != 1 {
		t.Fatalf("first trim calls = %d, want 1", calls)
	}

	// Another destroy 100ms later must wait for the remaining 1.9s of cooldown, not 500ms.
	clk.now = clk.now.Add(100 * time.Millisecond)
	tr.recordSurfaceDestroy()
	cooldownTimer := clk.latest()
	if got := cooldownTimer.delay; got != 1900*time.Millisecond {
		t.Fatalf("cooldown delay = %v, want 1.9s", got)
	}

	// Further destroys while pinned to the cooldown deadline must keep the active timer untouched.
	timersBefore := len(clk.timers)
	clk.now = clk.now.Add(400 * time.Millisecond)
	tr.recordViews(16)
	if len(clk.timers) != timersBefore || cooldownTimer.stopped {
		t.Fatalf("cooldown timer churned: timers=%d (want %d), stopped=%v", len(clk.timers), timersBefore, cooldownTimer.stopped)
	}

	clk.now = clk.now.Add(1500 * time.Millisecond)
	cooldownTimer.fn()
	if calls != 2 {
		t.Fatalf("second trim calls = %d, want 2", calls)
	}
}

func TestHeapTrimmerTrimNowCancelsPendingAndUpdatesCooldown(t *testing.T) {
	clk := newFakeHeapClock()
	calls := 0
	tr := newTestHeapTrimmer(clk, func() bool {
		calls++
		return true
	})

	tr.recordViews(16)
	pending := clk.latest()
	if pending == nil || pending.stopped {
		t.Fatal("expected active pending timer")
	}

	clk.now = clk.now.Add(100 * time.Millisecond)
	if !tr.trimNow() {
		t.Fatal("trimNow() = false, want true")
	}
	if !pending.stopped {
		t.Fatal("trimNow did not stop pending timer")
	}
	if calls != 1 {
		t.Fatalf("trim calls = %d, want 1", calls)
	}
	// Late callback from cancelled timer must be ignored.
	pending.fn()
	if calls != 1 {
		t.Fatalf("stale callback ran after trimNow: calls = %d, want 1", calls)
	}

	// Subsequent destroy respects cooldown from trimNow.
	clk.now = clk.now.Add(200 * time.Millisecond)
	tr.recordViews(16)
	if got := clk.latest().delay; got != 1800*time.Millisecond {
		t.Fatalf("post-trimNow delay = %v, want 1.8s", got)
	}
}

func TestHeapTrimmerNoOpsOnNilOrNonPositive(t *testing.T) {
	clk := newFakeHeapClock()
	tr := newTestHeapTrimmer(clk, nil)
	tr.recordViews(100)
	tr.recordSurfaceDestroy()
	if tr.trimNow() {
		t.Fatal("trimNow with nil trim = true, want false")
	}
	if len(clk.timers) != 0 {
		t.Fatalf("scheduled %d timers with nil trim, want 0", len(clk.timers))
	}

	tr2 := newTestHeapTrimmer(clk, func() bool { return true })
	tr2.recordViews(0)
	tr2.recordViews(-5)
	if len(clk.timers) != 0 {
		t.Fatalf("scheduled %d timers for non-positive weights, want 0", len(clk.timers))
	}
}
