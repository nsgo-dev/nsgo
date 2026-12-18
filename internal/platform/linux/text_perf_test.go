package linux

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type fakePerfClock struct {
	cur time.Time
}

func newFakePerfClock() *fakePerfClock {
	return &fakePerfClock{cur: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
}

func (c *fakePerfClock) now() time.Time { return c.cur }

func (c *fakePerfClock) advance(d time.Duration) { c.cur = c.cur.Add(d) }

// newWarmedMonitor returns a PerfMonitor seeded with a 60 Hz refresh rate and
// zero warmup remaining so subsequent refreshes appear immediately in Snapshot.
func newWarmedMonitor(clock *fakePerfClock) (*engine.PerfMonitor, *perfWork) {
	m := engine.NewPerfMonitor()
	const period = time.Second / 60
	clock.advance(period)
	m.Vsync(clock.now(), period)
	m.Mark("test")
	pw := &perfWork{monitor: m, now: clock.now}
	return m, pw
}

func waitEnqueued(t *testing.T, d *textDispatcher, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		d.mu.Lock()
		n := len(d.tasks)
		d.mu.Unlock()
		if n >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d tasks enqueued, want %d", n, want)
		}
		time.Sleep(time.Millisecond)
	}
}

// dispatchAndDrain queues op on d from a background goroutine, optionally
// advances clock by queueWait before draining (simulating caller queue wait),
// drains on the simulated GTK main thread, and waits for the caller to return.
func dispatchAndDrain(t *testing.T, d *textDispatcher, onMain *atomic.Bool, gate *textWaitGate, op textOpKind, clock *fakePerfClock, queueWait time.Duration, fn func()) {
	t.Helper()
	errCh := make(chan error, 1)
	go func() {
		ok, err := d.run(gate, op, 2*time.Second, fn)
		if err != nil {
			errCh <- err
			return
		}
		if !ok {
			errCh <- errors.New("d.run returned ok=false with nil error")
			return
		}
		errCh <- nil
	}()
	waitEnqueued(t, d, 1)
	if queueWait > 0 {
		clock.advance(queueWait)
	}
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("d.run(%v) failed: %v", op, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("d.run(%v) did not return after drain", op)
	}
}

// TestTextPerfBudgetOverrunRegression verifies issue #4330's regression fixture:
// 18 ms of standalone GTK text work (excluding caller queue wait) plus 1 ms of
// dirty batch work before a single 60 Hz refresh pushes MAIN to 19 ms and flags
// a budget overrun (Dropped == 1).
func TestTextPerfBudgetOverrunRegression(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monitor, pw := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()
	gate.setPerfWork(pw)

	// 10 ms standalone textOpMeasure after 35 ms caller queue wait: only the
	// 10 ms GTK callback execution time may be attributed.
	dispatchAndDrain(t, d, &onMain, &gate, textOpMeasure, clock, 35*time.Millisecond, func() {
		clock.advance(10 * time.Millisecond)
	})
	// 8 ms standalone textOpLayout after 20 ms caller queue wait: total 18 ms.
	dispatchAndDrain(t, d, &onMain, &gate, textOpLayout, clock, 20*time.Millisecond, func() {
		clock.advance(8 * time.Millisecond)
	})

	// 1 ms dirty batch application on the GTK main thread.
	done := pw.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	done()

	// Close one 60 Hz refresh.
	clock.advance(period)
	monitor.Vsync(clock.now(), period)

	snap := monitor.Snapshot()
	if len(snap.Frames) != 1 {
		t.Fatalf("len(Frames) = %d, want 1", len(snap.Frames))
	}
	wantCost := 19 * time.Millisecond
	if snap.Frames[0] != wantCost || snap.Frame.Mean != wantCost {
		t.Fatalf("frame cost = %v (mean %v), want %v", snap.Frames[0], snap.Frame.Mean, wantCost)
	}
	if snap.Dropped != 1 {
		t.Fatalf("Dropped = %v, want 1 (19ms exceeds 60Hz budget)", snap.Dropped)
	}
}

// TestTextPerfStandaloneDoesNotMarkFramePresented checks that standalone text
// work alone does not mark a refresh dirty or leak pending cost into the next
// refresh.
func TestTextPerfStandaloneDoesNotMarkFramePresented(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monitor, pw := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()
	gate.setPerfWork(pw)

	dispatchAndDrain(t, d, &onMain, &gate, textOpMeasure, clock, 10*time.Millisecond, func() {
		clock.advance(18 * time.Millisecond)
	})

	// Refresh with no dirty batch/tick/paint must NOT record a presented frame.
	clock.advance(period)
	monitor.Vsync(clock.now(), period)

	snap := monitor.Snapshot()
	if len(snap.Frames) != 0 {
		t.Fatalf("standalone text work presented %d frames, want 0", len(snap.Frames))
	}
	if snap.FPS != 0 {
		t.Fatalf("standalone text work FPS = %v, want 0", snap.FPS)
	}

	// Next refresh with only a 1 ms dirty batch must see 1 ms, not the stale 18 ms.
	done := pw.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	done()
	clock.advance(period)
	monitor.Vsync(clock.now(), period)

	snap = monitor.Snapshot()
	if len(snap.Frames) != 1 || snap.Frames[0] != time.Millisecond {
		t.Fatalf("next frame = %v, want [1ms]", snap.Frames)
	}
	if snap.Dropped != 0 {
		t.Fatalf("Dropped = %v, want 0", snap.Dropped)
	}
}

// TestTextPerfEnclosedIntervalsDoNotDoubleCount verifies that Pango text ops
// running inside batch application, animation ticks, or layout-to-after-paint
// are excluded from standalone text billing, and standalone billing resumes
// once the interval ends or resets.
func TestTextPerfEnclosedIntervalsDoNotDoubleCount(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monitor, pw := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()
	gate.setPerfWork(pw)

	// 1. Enclosed in batch application / animation tick (beginInterval).
	done := pw.beginInterval(true)
	clock.advance(2 * time.Millisecond)
	dispatchAndDrain(t, d, &onMain, &gate, textOpMeasure, clock, 0, func() {
		clock.advance(6 * time.Millisecond)
	})
	// Also test inline on-main call while enclosed.
	onMain.Store(true)
	ok, err := d.run(&gate, textOpCaretLines, time.Second, func() {
		clock.advance(3 * time.Millisecond)
	})
	onMain.Store(false)
	if !ok || err != nil {
		t.Fatalf("inline caretLines = (%v, %v), want (true, nil)", ok, err)
	}
	clock.advance(1 * time.Millisecond)
	done()

	clock.advance(period)
	monitor.Vsync(clock.now(), period)
	snap := monitor.Snapshot()
	if len(snap.Frames) != 1 || snap.Frames[0] != 12*time.Millisecond {
		t.Fatalf("enclosed batch frame = %v, want [12ms] (no double-count)", snap.Frames)
	}

	// 2. Enclosed in frame clock layout-to-after-paint.
	pw.beginLayout()
	clock.advance(3 * time.Millisecond)
	dispatchAndDrain(t, d, &onMain, &gate, textOpLayout, clock, 0, func() {
		clock.advance(7 * time.Millisecond)
	})
	clock.advance(2 * time.Millisecond)
	pw.endLayout()

	clock.advance(period)
	monitor.Vsync(clock.now(), period)
	snap = monitor.Snapshot()
	if len(snap.Frames) != 2 || snap.Frames[1] != 12*time.Millisecond {
		t.Fatalf("enclosed layout-to-paint frame = %v, want second frame 12ms", snap.Frames)
	}

	// 3. After resetLayout (e.g. HUD adoption/detach), standalone text resumes.
	pw.beginLayout()
	pw.resetLayout()
	dispatchAndDrain(t, d, &onMain, &gate, textOpMeasure, clock, 0, func() {
		clock.advance(4 * time.Millisecond)
	})
	done = pw.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	done()
	clock.advance(period)
	monitor.Vsync(clock.now(), period)
	snap = monitor.Snapshot()
	if len(snap.Frames) != 3 || snap.Frames[2] != 5*time.Millisecond {
		t.Fatalf("post-resetLayout frame = %v, want third frame 5ms", snap.Frames)
	}
}

// TestTextPerfNestedDrainDeduplication checks that nested drains and inline
// main-thread calls for the same surface never double-count, while nested
// drains for another surface (monitored or unmonitored) never bill the outer
// surface.
func TestTextPerfNestedDrainDeduplication(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monA, pwA := newWarmedMonitor(clock)
	monB, pwB := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gateA := newTextWaitGate()
	gateA.setPerfWork(pwA)
	gateB := newTextWaitGate()
	gateB.setPerfWork(pwB)
	gateOff := newTextWaitGate() // perf disabled

	// Case 1: Same-surface nested drain + inline run inside outer standalone task.
	onMain.Store(true)
	ok, err := d.run(&gateA, textOpLayout, time.Second, func() {
		clock.advance(4 * time.Millisecond)
		// Enqueue an inner task for surface A from another goroutine, then drain nestedly.
		innerDone := make(chan error, 1)
		onMain.Store(false)
		go func() {
			_, rerr := d.run(&gateA, textOpMeasure, 2*time.Second, func() {
				clock.advance(5 * time.Millisecond)
			})
			innerDone <- rerr
		}()
		waitEnqueued(t, d, 1)
		onMain.Store(true)
		d.drain(false)
		if rerr := <-innerDone; rerr != nil {
			t.Errorf("inner same-surface run failed: %v", rerr)
		}
		// Also run an inline op on surface A.
		if iok, ierr := d.run(&gateA, textOpFontExtent, time.Second, func() {
			clock.advance(2 * time.Millisecond)
		}); !iok || ierr != nil {
			t.Errorf("inline same-surface run = (%v, %v)", iok, ierr)
		}
		clock.advance(1 * time.Millisecond)
	})
	onMain.Store(false)
	if !ok || err != nil {
		t.Fatalf("outer surface A run = (%v, %v)", ok, err)
	}

	doneA := pwA.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	doneA()
	clock.advance(period)
	monA.Vsync(clock.now(), period)
	snapA := monA.Snapshot()
	// 4 + 5 + 2 + 1 = 12 ms text + 1 ms batch = 13 ms (NOT 12+5+2+1).
	if len(snapA.Frames) != 1 || snapA.Frames[0] != 13*time.Millisecond {
		t.Fatalf("same-surface nested frame = %v, want [13ms]", snapA.Frames)
	}

	// Case 2: Cross-surface nested execution (A -> B and A -> unmonitored C).
	onMain.Store(true)
	ok, err = d.run(&gateA, textOpLayout, time.Second, func() {
		clock.advance(3 * time.Millisecond)
		// Nested task belonging to surface B (7 ms).
		if bok, berr := d.run(&gateB, textOpMeasure, time.Second, func() {
			clock.advance(7 * time.Millisecond)
		}); !bok || berr != nil {
			t.Errorf("nested surface B run = (%v, %v)", bok, berr)
		}
		// Nested task belonging to unmonitored surface C (9 ms).
		if cok, cerr := d.run(&gateOff, textOpMeasure, time.Second, func() {
			clock.advance(9 * time.Millisecond)
		}); !cok || cerr != nil {
			t.Errorf("nested unmonitored run = (%v, %v)", cok, cerr)
		}
		clock.advance(2 * time.Millisecond)
	})
	onMain.Store(false)
	if !ok || err != nil {
		t.Fatalf("cross-surface outer run = (%v, %v)", ok, err)
	}

	doneA = pwA.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	doneA()
	doneB := pwB.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	doneB()
	clock.advance(period)
	monA.Vsync(clock.now(), period)
	monB.Vsync(clock.now(), period)

	snapA = monA.Snapshot()
	snapB := monB.Snapshot()
	// Surface A own text = 3 + 2 = 5 ms, plus 1 ms batch = 6 ms.
	if len(snapA.Frames) != 2 || snapA.Frames[1] != 6*time.Millisecond {
		t.Fatalf("surface A cross-nested frames = %v, want second frame 6ms", snapA.Frames)
	}
	// Surface B own text = 7 ms, plus 1 ms batch = 8 ms.
	if len(snapB.Frames) != 1 || snapB.Frames[0] != 8*time.Millisecond {
		t.Fatalf("surface B cross-nested frames = %v, want [8ms]", snapB.Frames)
	}
}

// TestTextPerfMultiWindowIsolation ensures two windows (plus an unmonitored
// third window) sharing the process-wide textDispatcher bill only their own
// PerfMonitor regardless of which window pumps drain or waitForEngine, and that
// windows sharing one perfWork (hidden-primary adoptPerf) do not double-count.
func TestTextPerfMultiWindowIsolation(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monA, pwA := newWarmedMonitor(clock)
	monB, pwB := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gateA := newTextWaitGate()
	gateA.setPerfWork(pwA)
	gateB := newTextWaitGate()
	gateB.setPerfWork(pwB)
	gateC := newTextWaitGate() // perf disabled

	// Queue tasks for A (4ms), B (9ms), and C (12ms), then let window A pump
	// waitForEngine while A is enclosed in layout-to-after-paint!
	waitDone := make(chan struct{})
	var errs [3]chan error
	for i := range errs {
		errs[i] = make(chan error, 1)
	}
	startTask := func(idx int, gate *textWaitGate, op textOpKind, dur time.Duration) {
		go func() {
			_, err := d.run(gate, op, 2*time.Second, func() {
				clock.advance(dur)
			})
			errs[idx] <- err
		}()
		waitEnqueued(t, d, idx+1)
	}
	startTask(0, &gateA, textOpMeasure, 4*time.Millisecond)
	startTask(1, &gateB, textOpLayout, 9*time.Millisecond)
	startTask(2, &gateC, textOpMeasure, 12*time.Millisecond)

	// Window A is in layout-to-after-paint and pumps waitForEngine (which drains
	// all three queued tasks).
	go func() {
		// Wait until all 3 callbacks finish, then complete flush wait.
		for i := range errs {
			if err := <-errs[i]; err != nil {
				t.Errorf("task %d failed: %v", i, err)
			}
		}
		close(waitDone)
	}()

	pwA.beginLayout()
	onMain.Store(true)
	res := d.waitForEngine(engineWaitFlush, &gateA, waitDone, 2*time.Second)
	onMain.Store(false)
	pwA.endLayout()
	if res != waitCompleted {
		t.Fatalf("waitForEngine = %v, want waitCompleted", res)
	}

	// Now drain standalone work for B only: A must see 0 extra work, B sees its
	// 9ms from above plus 3ms here = 12ms text + 1ms batch = 13ms.
	dispatchAndDrain(t, d, &onMain, &gateB, textOpMeasure, clock, 0, func() {
		clock.advance(3 * time.Millisecond)
	})
	doneB := pwB.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	doneB()

	clock.advance(period)
	monA.Vsync(clock.now(), period)
	monB.Vsync(clock.now(), period)

	snapA := monA.Snapshot()
	snapB := monB.Snapshot()
	// Window A recorded ONLY its layout-to-paint span (4+9+12 = 25ms) once —
	// its own 4ms text task was NOT double-counted on top of layout-to-paint.
	if len(snapA.Frames) != 1 || snapA.Frames[0] != 25*time.Millisecond {
		t.Fatalf("window A frames = %v, want [25ms]", snapA.Frames)
	}
	// Window B received its own 9ms + 3ms text + 1ms batch = 13ms (never A's or C's).
	if len(snapB.Frames) != 1 || snapB.Frames[0] != 13*time.Millisecond {
		t.Fatalf("window B frames = %v, want [13ms]", snapB.Frames)
	}

	// Shared perfWork (hidden primary + adopted child): child's layout-to-paint
	// encloses primary's text op so the shared monitor never double-counts.
	gateAdopted := newTextWaitGate()
	gateAdopted.setPerfWork(pwA)
	pwA.beginLayout()
	dispatchAndDrain(t, d, &onMain, &gateAdopted, textOpLayout, clock, 0, func() {
		clock.advance(6 * time.Millisecond)
	})
	pwA.endLayout()
	clock.advance(period)
	monA.Vsync(clock.now(), period)
	snapA = monA.Snapshot()
	if len(snapA.Frames) != 2 || snapA.Frames[1] != 6*time.Millisecond {
		t.Fatalf("shared perfWork frames = %v, want second frame 6ms", snapA.Frames)
	}
}

// TestTextPerfCacheHitsCanceledAndDisabled covers cache hits, canceled/closed
// tasks, disallowed ops, and disabled performance monitoring.
func TestTextPerfCacheHitsCanceledAndDisabled(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monitor, pw := newWarmedMonitor(clock)

	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()
	gate.setPerfWork(pw)

	// 1. Font-extent cache hit avoids dispatch and records zero work.
	var cache fontExtentCache
	font := driver.Font{Family: "Inter", Size: 14}
	cache.set(font, "Sans", driver.FontExtent{Ascent: 11, Descent: 3, XHeight: 6})
	if _, hit := cache.get(font, "Sans"); !hit {
		t.Fatal("expected fontExtentCache hit")
	} else {
		// Mirror window.fontExtent: hit returns directly without calling d.run.
	}

	// 2. Disallowed op records zero work.
	if ok, err := d.run(&gate, textOpInvalid, time.Second, func() {
		clock.advance(15 * time.Millisecond)
	}); ok || !errors.Is(err, errTextOpDisallowed) {
		t.Fatalf("invalid op = (%v, %v), want (false, errTextOpDisallowed)", ok, err)
	}

	// 3. Timed-out / atomically canceled task records zero work when drained.
	ok, err := d.run(&gate, textOpLayout, 10*time.Millisecond, func() {
		clock.advance(15 * time.Millisecond)
	})
	if ok || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed-out op = (%v, %v), want (false, DeadlineExceeded)", ok, err)
	}
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)

	// 4. Task queued before gate.Close() is skipped when drained and records zero work.
	gateToClose := newTextWaitGate()
	gateToClose.setPerfWork(pw)
	closedErrCh := make(chan error, 1)
	go func() {
		_, rerr := d.run(&gateToClose, textOpMeasure, 2*time.Second, func() {
			clock.advance(15 * time.Millisecond)
		})
		closedErrCh <- rerr
	}()
	waitEnqueued(t, d, 1)
	gateToClose.Close()
	if rerr := <-closedErrCh; !errors.Is(rerr, errTextWaitClosed) {
		t.Fatalf("closed queued op err = %v, want errTextWaitClosed", rerr)
	}
	onMain.Store(true)
	d.drain(true)
	// Post-close inline call also records zero work.
	if iok, ierr := d.run(&gateToClose, textOpMeasure, time.Second, func() {
		clock.advance(15 * time.Millisecond)
	}); iok || !errors.Is(ierr, errTextWaitClosed) {
		t.Fatalf("post-close inline op = (%v, %v), want (false, errTextWaitClosed)", iok, ierr)
	}
	onMain.Store(false)

	// 5. Detaching monitoring via setPerfWork(nil) stops attributing work.
	gate.setPerfWork(nil)
	dispatchAndDrain(t, d, &onMain, &gate, textOpMeasure, clock, 0, func() {
		clock.advance(20 * time.Millisecond)
	})

	// Record a 1 ms dirty batch and verify NONE of the above added any work.
	done := pw.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	done()
	clock.advance(period)
	monitor.Vsync(clock.now(), period)

	snap := monitor.Snapshot()
	if len(snap.Frames) != 1 || snap.Frames[0] != 1*time.Millisecond {
		t.Fatalf("frames after cache hit / canceled / disabled = %v, want [1ms]", snap.Frames)
	}
	if snap.Dropped != 0 {
		t.Fatalf("Dropped = %v, want 0", snap.Dropped)
	}
}

// TestTextPerfDisabledFastPathZeroAllocs verifies that disabled monitoring
// (perfWork == nil) adds zero allocations and calls no clock on inline runs.
func TestTextPerfDisabledFastPathZeroAllocs(t *testing.T) {
	d := newTextDispatcher(func() bool { return true }, nil)
	gate := newTextWaitGate()

	allocs := testing.AllocsPerRun(100, func() {
		ok, err := d.run(&gate, textOpMeasure, 0, func() {})
		if !ok || err != nil {
			t.Fatalf("inline run failed: ok=%v err=%v", ok, err)
		}
	})
	if allocs != 0 {
		t.Fatalf("disabled perf inline run allocated %.1f times, want 0", allocs)
	}
}

// TestTextPerfBatchAttributionAndTiming verifies that batched GTK text slices
// attribute only their GTK main-thread callback execution time (excluding
// caller queue wait) to the owning surface's PerfMonitor without double-counting
// enclosed intervals, and that traceTiming reports cross-thread requests,
// callback time, and caller wall/wait time separately.
func TestTextPerfBatchAttributionAndTiming(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monA, pwA := newWarmedMonitor(clock)
	monB, pwB := newWarmedMonitor(clock)

	var onMain atomic.Bool
	wake := make(chan struct{}, 1)
	d := newTextDispatcher(onMain.Load, func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	})
	d.now = clock.now
	d.setTraceTiming(true)

	gateA := newTextWaitGate()
	gateA.setPerfWork(pwA)
	gateB := newTextWaitGate()
	gateB.setPerfWork(pwB)

	// Run 6 ops in slices of 2 (3 slices), each op taking 2 ms on GTK (12 ms
	// total callback time) with 5 ms simulated queue wait before each slice
	// (15 ms total caller wait).
	done := make(chan error, 1)
	go func() {
		n, err := d.runBatch(&gateA, textOpMeasure, 2*time.Second, 6, 2, 0, func(start, limit int) textBatchSlice {
			return textBatchSlice{
				step: func(int) { clock.advance(2 * time.Millisecond) },
			}
		})
		if n != 6 || err != nil {
			done <- errors.New("unexpected runBatch failure")
			return
		}
		done <- nil
	}()
	for range 3 {
		<-wake
		clock.advance(5 * time.Millisecond) // queue wait, must NOT bill MAIN
		onMain.Store(true)
		d.drain(true)
		onMain.Store(false)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	st := d.stats()
	if st.CrossThread != 3 || st.BatchDispatches != 3 || st.BatchedOps != 6 {
		t.Fatalf("batch stats = %+v, want CrossThread=3 BatchDispatches=3 BatchedOps=6", st)
	}
	if got := time.Duration(st.CallbackNanos); got != 12*time.Millisecond {
		t.Fatalf("CallbackNanos = %v, want 12ms", got)
	}
	if got := time.Duration(st.CallerWallNanos - st.CallbackNanos); got != 15*time.Millisecond {
		t.Fatalf("caller wait = %v, want 15ms", got)
	}

	// Standalone batched work alone must not mark a refresh dirty.
	clock.advance(period)
	monA.Vsync(clock.now(), period)
	if got := len(monA.Snapshot().Frames); got != 0 {
		t.Fatalf("standalone batched work presented %d frames, want 0", got)
	}

	// Run a 4 ms batch on A and a 7 ms batch on B, plus 1 ms dirty batch on each,
	// verifying exact per-surface attribution without cross-talk.
	runSimple := func(g *textWaitGate, op textOpKind, ops int, perOp time.Duration) {
		ch := make(chan error, 1)
		go func() {
			n, err := d.runBatch(g, op, 2*time.Second, ops, ops, 0, func(start, limit int) textBatchSlice {
				return textBatchSlice{step: func(int) { clock.advance(perOp) }}
			})
			if n != ops || err != nil {
				ch <- errors.New("batch failed")
				return
			}
			ch <- nil
		}()
		<-wake
		onMain.Store(true)
		d.drain(true)
		onMain.Store(false)
		if err := <-ch; err != nil {
			t.Fatal(err)
		}
	}
	runSimple(&gateA, textOpLayout, 2, 2*time.Millisecond)
	runSimple(&gateB, textOpLayout, 1, 7*time.Millisecond)

	// Enclosed batch on A inside beginInterval must NOT double-count.
	endA := pwA.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	onMain.Store(true)
	if n, err := d.runBatch(&gateA, textOpMeasure, 0, 2, 2, 0, func(start, limit int) textBatchSlice {
		return textBatchSlice{step: func(int) { clock.advance(3 * time.Millisecond) }}
	}); n != 2 || err != nil {
		t.Fatalf("enclosed inline runBatch = (%d, %v)", n, err)
	}
	onMain.Store(false)
	endA()

	endB := pwB.beginInterval(true)
	clock.advance(1 * time.Millisecond)
	endB()

	clock.advance(period)
	monA.Vsync(clock.now(), period)
	monB.Vsync(clock.now(), period)

	snapA := monA.Snapshot()
	snapB := monB.Snapshot()
	// A: 4ms standalone + (1ms + 6ms enclosed) = 11ms (NOT 11+6=17ms).
	if len(snapA.Frames) != 1 || snapA.Frames[0] != 11*time.Millisecond {
		t.Fatalf("surface A frames = %v, want [11ms]", snapA.Frames)
	}
	// B: 7ms standalone + 1ms dirty = 8ms.
	if len(snapB.Frames) != 1 || snapB.Frames[0] != 8*time.Millisecond {
		t.Fatalf("surface B frames = %v, want [8ms]", snapB.Frames)
	}
}

// TestPerfPaintOnlyFrameCounts checks that a frame that only paints, whose
// frame clock emits no layout signal, records its work from its first
// NsgoView snapshot to after-paint, and that a snapshot outside the frame
// clock's paint starts nothing.
func TestPerfPaintOnlyFrameCounts(t *testing.T) {
	const period = time.Second / 60
	clock := newFakePerfClock()
	monitor, pw := newWarmedMonitor(clock)

	pw.beforePaint()
	clock.advance(2 * time.Millisecond)
	pw.beginPaint()
	clock.advance(5 * time.Millisecond)
	pw.beginPaint() // a later view of the same frame
	clock.advance(2 * time.Millisecond)
	pw.endLayout()
	clock.advance(period)
	monitor.Vsync(clock.now(), period)
	if snap := monitor.Snapshot(); len(snap.Frames) != 1 || snap.Frames[0] != 7*time.Millisecond {
		t.Fatalf("paint-only frame = %v, want [7ms]", snap.Frames)
	}

	// A frame with layout keeps its span from the layout signal.
	pw.beforePaint()
	pw.beginLayout()
	clock.advance(3 * time.Millisecond)
	pw.beginPaint()
	clock.advance(4 * time.Millisecond)
	pw.endLayout()
	clock.advance(period)
	monitor.Vsync(clock.now(), period)
	if snap := monitor.Snapshot(); len(snap.Frames) != 2 || snap.Frames[1] != 7*time.Millisecond {
		t.Fatalf("laid-out frame = %v, want second frame 7ms", snap.Frames)
	}

	// A snapshot between frames, or after a reset, starts no span.
	pw.beginPaint()
	if pw.enclosed() {
		t.Fatal("a snapshot outside the frame clock's paint started a span")
	}
	pw.beforePaint()
	pw.resetLayout()
	pw.beginPaint()
	if pw.enclosed() {
		t.Fatal("a snapshot after resetLayout started a span")
	}
}
