package core

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func waitClosed(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
		t.Fatalf("timed out waiting for %s", what)
	}
}

func TestManualClockWallTimeKeepsSetLocation(t *testing.T) {
	clock := NewManualClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	tokyo := time.FixedZone("JST", 9*60*60)
	want := time.Date(2026, 11, 16, 8, 0, 0, 0, tokyo)

	clock.SetWallTime(want)
	got := clock.WallTime()
	if !got.Equal(want) || got.Location() != tokyo {
		t.Fatalf("WallTime() = %v (%v), want %v (%v)", got, got.Location(), want, want.Location())
	}

	clock.Advance(2 * time.Hour)
	want = want.Add(2 * time.Hour)
	got = clock.WallTime()
	if !got.Equal(want) || got.Location() != tokyo {
		t.Fatalf("WallTime() after Advance = %v (%v), want %v (%v)", got, got.Location(), want, want.Location())
	}

	clock.Jump(24 * time.Hour)
	want = want.Add(24 * time.Hour)
	got = clock.WallTime()
	if !got.Equal(want) || got.Location() != tokyo {
		t.Fatalf("WallTime() after Jump = %v (%v), want %v (%v)", got, got.Location(), want, want.Location())
	}
}

func TestManualClockOverlappingAdvance(t *testing.T) {
	start := time.Unix(0, 0)
	c := NewManualClock(start)

	entered := make(chan struct{})
	release := make(chan struct{})
	done1 := make(chan struct{})
	done2 := make(chan struct{})

	var t1Calls, t2Calls, t3Calls, t4Calls atomic.Int32
	var t1At, t2At, t3At, t4At atomic.Int64

	c.AfterFunc(time.Second, func() {
		t1Calls.Add(1)
		t1At.Store(c.Now().UnixNano())
		c.AfterFunc(200*time.Millisecond, func() {
			t4Calls.Add(1)
			t4At.Store(c.Now().UnixNano())
		})
		close(entered)
		<-release
	})
	c.AfterFunc(1500*time.Millisecond, func() {
		t2Calls.Add(1)
		t2At.Store(c.Now().UnixNano())
	})
	c.AfterFunc(5*time.Second, func() {
		t3Calls.Add(1)
		t3At.Store(c.Now().UnixNano())
	})

	go func() {
		defer close(done1)
		c.Advance(2 * time.Second)
	}()
	waitClosed(t, entered, "first Advance callback entry")

	go func() {
		defer close(done2)
		c.Advance(10 * time.Second)
	}()

	overlapWait := time.NewTimer(100 * time.Millisecond)
	defer overlapWait.Stop()
	select {
	case <-done2:
		before := c.Now()
		close(release)
		waitClosed(t, done1, "first Advance completion")
		after := c.Now()
		if after.Before(before) {
			t.Fatalf("clock rewound from %v to %v when first Advance resumed", before.Sub(start), after.Sub(start))
		}
	case <-overlapWait.C:
		// Moves may be serialized; release the paused callback so both can complete.
		close(release)
		waitClosed(t, done1, "first Advance completion")
		waitClosed(t, done2, "second Advance completion")
	}

	if got := c.Now().Sub(start); got < 11*time.Second {
		t.Fatalf("final clock offset = %v, want at least 11s", got)
	}
	for name, count := range map[string]int32{
		"t1": t1Calls.Load(),
		"t2": t2Calls.Load(),
		"t3": t3Calls.Load(),
		"t4": t4Calls.Load(),
	} {
		if count != 1 {
			t.Fatalf("timer %s fired %d times, want 1", name, count)
		}
	}
	times := []int64{t1At.Load(), t4At.Load(), t2At.Load(), t3At.Load(), c.Now().UnixNano()}
	for i := 1; i < len(times); i++ {
		if times[i] < times[i-1] {
			t.Fatalf("observed times moved backward: %v", times)
		}
	}
}

func TestManualClockOverlappingAdvanceAndJump(t *testing.T) {
	start := time.Unix(0, 0)
	c := NewManualClock(start)

	entered := make(chan struct{})
	release := make(chan struct{})
	done1 := make(chan struct{})
	done2 := make(chan struct{})

	var t1Calls, t2Calls, t3Calls, t4Calls atomic.Int32
	var t1At, t2At, t3At, t4At atomic.Int64

	c.AfterFunc(time.Second, func() {
		t1Calls.Add(1)
		t1At.Store(c.Now().UnixNano())
		c.AfterFunc(200*time.Millisecond, func() {
			t4Calls.Add(1)
			t4At.Store(c.Now().UnixNano())
		})
		close(entered)
		<-release
	})
	c.AfterFunc(1500*time.Millisecond, func() {
		t2Calls.Add(1)
		t2At.Store(c.Now().UnixNano())
	})
	c.AfterFunc(5*time.Second, func() {
		t3Calls.Add(1)
		t3At.Store(c.Now().UnixNano())
	})

	go func() {
		defer close(done1)
		c.Advance(2 * time.Second)
	}()
	waitClosed(t, entered, "Advance callback entry")

	go func() {
		defer close(done2)
		c.Jump(10 * time.Second)
	}()

	overlapWait := time.NewTimer(100 * time.Millisecond)
	defer overlapWait.Stop()
	select {
	case <-done2:
		before := c.Now()
		close(release)
		waitClosed(t, done1, "Advance completion")
		after := c.Now()
		if after.Before(before) {
			t.Fatalf("clock rewound from %v to %v after Jump when Advance resumed", before.Sub(start), after.Sub(start))
		}
	case <-overlapWait.C:
		close(release)
		waitClosed(t, done1, "Advance completion")
		waitClosed(t, done2, "Jump completion")
	}

	if got := c.Now().Sub(start); got < 11*time.Second {
		t.Fatalf("final clock offset = %v, want at least 11s", got)
	}
	for name, count := range map[string]int32{
		"t1": t1Calls.Load(),
		"t2": t2Calls.Load(),
		"t3": t3Calls.Load(),
		"t4": t4Calls.Load(),
	} {
		if count != 1 {
			t.Fatalf("timer %s fired %d times, want 1", name, count)
		}
	}
	times := []int64{t1At.Load(), t4At.Load(), t2At.Load(), t3At.Load(), c.Now().UnixNano()}
	for i := 1; i < len(times); i++ {
		if times[i] < times[i-1] {
			t.Fatalf("observed times moved backward: %v", times)
		}
	}
}

func TestManualClockOverlappingJumpAndAdvance(t *testing.T) {
	start := time.Unix(0, 0)
	c := NewManualClock(start)

	entered := make(chan struct{})
	release := make(chan struct{})
	done1 := make(chan struct{})
	done2 := make(chan struct{})

	var t1Calls, t2Calls, t3Calls atomic.Int32
	var t1At, t2At, t3At atomic.Int64

	c.AfterFunc(time.Second, func() {
		t1Calls.Add(1)
		t1At.Store(c.Now().UnixNano())
		close(entered)
		<-release
	})
	c.AfterFunc(5*time.Second, func() {
		t2Calls.Add(1)
		t2At.Store(c.Now().UnixNano())
	})
	c.AfterFunc(11*time.Second, func() {
		t3Calls.Add(1)
		t3At.Store(c.Now().UnixNano())
	})

	go func() {
		defer close(done1)
		c.Jump(10 * time.Second)
	}()
	waitClosed(t, entered, "Jump callback entry")

	go func() {
		defer close(done2)
		c.Advance(2 * time.Second)
	}()

	overlapWait := time.NewTimer(100 * time.Millisecond)
	defer overlapWait.Stop()
	select {
	case <-done2:
		before := c.Now()
		close(release)
		waitClosed(t, done1, "Jump completion")
		after := c.Now()
		if after.Before(before) {
			t.Fatalf("clock rewound from %v to %v when Jump resumed", before.Sub(start), after.Sub(start))
		}
	case <-overlapWait.C:
		close(release)
		waitClosed(t, done1, "Jump completion")
		waitClosed(t, done2, "Advance completion")
	}

	if got := c.Now().Sub(start); got != 12*time.Second {
		t.Fatalf("final clock offset = %v, want 12s", got)
	}
	for name, count := range map[string]int32{
		"t1": t1Calls.Load(),
		"t2": t2Calls.Load(),
		"t3": t3Calls.Load(),
	} {
		if count != 1 {
			t.Fatalf("timer %s fired %d times, want 1", name, count)
		}
	}
	if t2At.Load() < t1At.Load() {
		t.Fatalf("second Jump callback observed earlier time (%v) than first (%v)", time.Unix(0, t2At.Load()).Sub(start), time.Unix(0, t1At.Load()).Sub(start))
	}
	if t3At.Load() < start.Add(11*time.Second).UnixNano() {
		t.Fatalf("timer during Advance observed %v, want >= 11s", time.Unix(0, t3At.Load()).Sub(start))
	}
}

func TestManualClockReentrantAdvanceAndJump(t *testing.T) {
	t.Run("advance_beyond_outer", func(t *testing.T) {
		start := time.Unix(0, 0)
		c := NewManualClock(start)
		var t2Calls, t3Calls int
		var t2At, t3At time.Time

		c.AfterFunc(time.Second, func() {
			c.Advance(10 * time.Second)
		})
		c.AfterFunc(1500*time.Millisecond, func() {
			t2Calls++
			t2At = c.Now()
		})
		c.AfterFunc(5*time.Second, func() {
			t3Calls++
			t3At = c.Now()
		})

		c.Advance(2 * time.Second)

		if got := c.Now().Sub(start); got != 11*time.Second {
			t.Fatalf("Now() = +%v, want +11s", got)
		}
		if t2Calls != 1 || t3Calls != 1 {
			t.Fatalf("timer counts = (%d, %d), want (1, 1)", t2Calls, t3Calls)
		}
		if t2At.Sub(start) != 1500*time.Millisecond || t3At.Sub(start) != 5*time.Second {
			t.Fatalf("timer times = (%v, %v), want (1.5s, 5s)", t2At.Sub(start), t3At.Sub(start))
		}
	})

	t.Run("jump_beyond_outer", func(t *testing.T) {
		start := time.Unix(0, 0)
		c := NewManualClock(start)
		var t2Calls, t3Calls int
		var t2At, t3At time.Time

		c.AfterFunc(time.Second, func() {
			c.Jump(10 * time.Second)
		})
		c.AfterFunc(1500*time.Millisecond, func() {
			t2Calls++
			t2At = c.Now()
		})
		c.AfterFunc(5*time.Second, func() {
			t3Calls++
			t3At = c.Now()
		})

		c.Advance(2 * time.Second)

		if got := c.Now().Sub(start); got != 11*time.Second {
			t.Fatalf("Now() = +%v, want +11s", got)
		}
		if t2Calls != 1 || t3Calls != 1 {
			t.Fatalf("timer counts = (%d, %d), want (1, 1)", t2Calls, t3Calls)
		}
		if t2At.Sub(start) != 11*time.Second || t3At.Sub(start) != 11*time.Second {
			t.Fatalf("timer times = (%v, %v), want (11s, 11s)", t2At.Sub(start), t3At.Sub(start))
		}
	})

	t.Run("advance_within_outer", func(t *testing.T) {
		start := time.Unix(0, 0)
		c := NewManualClock(start)
		var order []string
		var observed []time.Duration

		c.AfterFunc(time.Second, func() {
			order = append(order, "t1-start")
			observed = append(observed, c.Now().Sub(start))
			c.AfterFunc(200*time.Millisecond, func() {
				order = append(order, "t2")
				observed = append(observed, c.Now().Sub(start))
			})
			c.AfterFunc(700*time.Millisecond, func() {
				order = append(order, "t3")
				observed = append(observed, c.Now().Sub(start))
			})
			c.Advance(500 * time.Millisecond)
			order = append(order, "t1-end")
			observed = append(observed, c.Now().Sub(start))
		})

		c.Advance(2 * time.Second)

		if got := c.Now().Sub(start); got != 2*time.Second {
			t.Fatalf("Now() = +%v, want +2s", got)
		}
		wantOrder := []string{"t1-start", "t2", "t1-end", "t3"}
		wantTimes := []time.Duration{time.Second, 1200 * time.Millisecond, 1500 * time.Millisecond, 1700 * time.Millisecond}
		if len(order) != len(wantOrder) {
			t.Fatalf("order = %v, want %v", order, wantOrder)
		}
		for i := range wantOrder {
			if order[i] != wantOrder[i] || observed[i] != wantTimes[i] {
				t.Fatalf("step %d = (%s, %v), want (%s, %v)", i, order[i], observed[i], wantOrder[i], wantTimes[i])
			}
		}
	})
}

func TestManualClockNegativeDurationsNeverRewind(t *testing.T) {
	start := time.Unix(100, 0)
	c := NewManualClock(start)

	var firedAt time.Time
	var calls int
	c.AfterFunc(-time.Second, func() {
		calls++
		firedAt = c.Now()
	})

	c.Advance(-time.Second)
	if !c.Now().Equal(start) {
		t.Fatalf("Advance(-1s) moved clock to %v, want %v", c.Now(), start)
	}
	c.Jump(-time.Second)
	if !c.Now().Equal(start) {
		t.Fatalf("Jump(-1s) moved clock to %v, want %v", c.Now(), start)
	}

	c.Advance(time.Second)
	if calls != 1 {
		t.Fatalf("negative-delay timer fired %d times, want 1", calls)
	}
	if firedAt.Before(start) {
		t.Fatalf("negative-delay timer observed rewound time %v < %v", firedAt, start)
	}
	if got := c.Now(); !got.Equal(start.Add(time.Second)) {
		t.Fatalf("Now() = %v, want %v", got, start.Add(time.Second))
	}
}

func TestManualClockConcurrentMovesMonotonic(t *testing.T) {
	start := time.Unix(0, 0)
	c := NewManualClock(start)

	const timers = 64
	counts := make([]atomic.Int32, timers)
	for i := range timers {
		idx := i
		stop := c.AfterFunc(time.Duration(i+1)*time.Millisecond, func() {
			counts[idx].Add(1)
			_ = c.Now()
		})
		if i%7 == 0 {
			stop()
		}
	}

	var wg sync.WaitGroup
	var rewound atomic.Bool
	for g := range 6 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			prev := c.Now()
			for i := range 25 {
				switch (id + i) % 4 {
				case 0:
					c.Advance(2 * time.Millisecond)
				case 1:
					c.Jump(3 * time.Millisecond)
				case 2:
					c.AfterFunc(time.Millisecond, func() {
						_ = c.WallTime()
					})
				case 3:
					_, _ = c.NextDue()
				}
				now := c.Now()
				if now.Before(prev) {
					rewound.Store(true)
				}
				prev = now
			}
		}(g)
	}
	wg.Wait()

	if rewound.Load() {
		t.Fatal("observed clock time moving backward during concurrent moves")
	}
	for i := range timers {
		if got := counts[i].Load(); got > 1 {
			t.Fatalf("timer %d fired %d times, want at most 1", i, got)
		}
	}
}
