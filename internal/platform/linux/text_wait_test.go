package linux

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextWaitAllowlistAndReentrancyGuards(t *testing.T) {
	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()

	// Unknown Direction 1 operation must be rejected without running fn.
	called := false
	ok, err := d.run(&gate, textOpInvalid, time.Second, func() { called = true })
	if ok || !errors.Is(err, errTextOpDisallowed) || called {
		t.Fatalf("invalid textOpKind = (%v, %v, called=%v), want (false, errTextOpDisallowed, false)", ok, err, called)
	}

	// Unknown Direction 2 wait kind must be rejected immediately.
	done := make(chan struct{})
	if res := d.waitForEngine(engineWaitInvalid, &gate, done, time.Second); res != waitRejected {
		t.Fatalf("invalid engineWaitKind = %v, want waitRejected", res)
	}
	boolDone := make(chan bool)
	if consumed, res := d.waitForEngineBool(engineWaitInvalid, &gate, boolDone, time.Second); consumed || res != waitRejected {
		t.Fatalf("invalid engineWaitKind bool = (%v, %v), want (false, waitRejected)", consumed, res)
	}

	// Re-entering a GTK->engine synchronous wait from inside a pure text drain
	// violates the bidirectional wait contract and must be rejected instead of deadlocking.
	errCh := make(chan error, 1)
	go func() {
		_, runErr := d.run(&gate, textOpMeasure, 2*time.Second, func() {
			if res := d.waitForEngine(engineWaitResize, &gate, done, time.Second); res != waitRejected {
				errCh <- fmt.Errorf("reentrant waitForEngine = %v, want waitRejected", res)
				return
			}
			if consumed, res := d.waitForEngineBool(engineWaitKeyDown, &gate, boolDone, time.Second); consumed || res != waitRejected {
				errCh <- fmt.Errorf("reentrant waitForEngineBool = (%v, %v), want (false, waitRejected)", consumed, res)
				return
			}
			errCh <- nil
		})
		if runErr != nil {
			errCh <- runErr
		}
	}()

	// Wait for the task to enqueue, then drain on the simulated main thread.
	deadline := time.Now().Add(2 * time.Second)
	for d.stats().Dispatched == 0 {
		if time.Now().After(deadline) {
			t.Fatal("task was not enqueued")
		}
		time.Sleep(time.Millisecond)
	}
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reentrancy test timed out")
	}

	if got := d.stats().ReentrancyRejects; got < 4 {
		t.Fatalf("ReentrancyRejects = %d, want >= 4", got)
	}
}

func TestTextWaitTimeoutInjectionAndAtomicCancellation(t *testing.T) {
	d := newTextDispatcher(func() bool { return false }, nil)
	gate := newTextWaitGate()

	var executed atomic.Int32
	start := time.Now()
	ok, err := d.run(&gate, textOpLayout, 20*time.Millisecond, func() {
		executed.Add(1)
	})
	elapsed := time.Since(start)
	if ok || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed-out run = (%v, %v), want (false, DeadlineExceeded)", ok, err)
	}
	if elapsed > time.Second {
		t.Fatalf("timed-out run waited %v, want bounded timeout", elapsed)
	}

	// Draining later must skip the atomically cancelled closure.
	d.drain(true)
	if got := executed.Load(); got != 0 {
		t.Fatalf("cancelled closure executed %d times, want 0", got)
	}
	stats := d.stats()
	if stats.Cancelled == 0 || stats.TimedOut == 0 {
		t.Fatalf("unexpected stats after timeout injection: %+v", stats)
	}
}

func TestTextWaitShutdownOrderingDrainsOnQuitThenUnblocks(t *testing.T) {
	d := newTextDispatcher(func() bool { return false }, nil)
	gate := newTextWaitGate()

	// Simulate Engine.Close running OnQuit that calls MeasureText over Direction 1.
	var onQuitMeasured atomic.Bool
	engineClosed := make(chan struct{})
	go func() {
		defer close(engineClosed)
		ok, err := d.run(&gate, textOpMeasure, 2*time.Second, func() {
			onQuitMeasured.Store(true)
		})
		if !ok || err != nil {
			t.Errorf("OnQuit pure text dispatch failed during shutdown drain: ok=%v err=%v", ok, err)
		}
	}()

	// GTK main thread runs engineWaitShutdown: must drain OnQuit's text request.
	if res := d.waitForEngine(engineWaitShutdown, &gate, engineClosed, 2*time.Second); res != waitCompleted {
		t.Fatalf("engineWaitShutdown = %v, want waitCompleted", res)
	}
	if !onQuitMeasured.Load() {
		t.Fatal("OnQuit pure text request did not run during engineWaitShutdown")
	}

	// Now close the text wait gate and verify both Direction 1 and Direction 2
	// non-shutdown waits unblock immediately.
	inFlightDone := make(chan error, 1)
	go func() {
		_, err := d.run(&gate, textOpCaretLines, 5*time.Second, func() {})
		inFlightDone <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for d.stats().Dispatched < 2 {
		if time.Now().After(deadline) {
			t.Fatal("in-flight text task did not enqueue")
		}
		time.Sleep(time.Millisecond)
	}

	gate.Close()
	select {
	case err := <-inFlightDone:
		if !errors.Is(err, errTextWaitClosed) {
			t.Fatalf("in-flight run after gate.Close err = %v, want errTextWaitClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight run blocked after gate.Close")
	}

	never := make(chan struct{})
	if res := d.waitForEngine(engineWaitResize, &gate, never, 5*time.Second); res != waitClosed {
		t.Fatalf("waitForEngine(resize) after gate.Close = %v, want waitClosed", res)
	}
	neverBool := make(chan bool)
	if consumed, res := d.waitForEngineBool(engineWaitKeyDown, &gate, neverBool, 5*time.Second); consumed || res != waitClosed {
		t.Fatalf("waitForEngineBool(keydown) after gate.Close = (%v, %v), want (false, waitClosed)", consumed, res)
	}
	if ok, err := d.run(&gate, textOpRegisterFont, time.Second, func() {}); ok || !errors.Is(err, errTextWaitClosed) {
		t.Fatalf("post-close run = (%v, %v), want (false, errTextWaitClosed)", ok, err)
	}
}

// TestTextWaitConcurrentStressNoDeadlock exercises the full bidirectional
// GTK<->engine wait contract under -race: concurrent text layout, caret queries,
// dynamic font registration, deferred releases, synchronous resize & keyDown
// waits with injected timeouts, and repeated window shutdowns.
func TestTextWaitConcurrentStressNoDeadlock(t *testing.T) {
	const cycles = 4
	for cycle := range cycles {
		var (
			mainLoopTick = make(chan struct{}, 1)
			d            *textDispatcher
		)
		d = newTextDispatcher(func() bool { return false }, func() {
			select {
			case mainLoopTick <- struct{}{}:
			default:
			}
		})

		gate := newTextWaitGate()
		var cache fontExtentCache

		type engineMsg struct {
			kind    string
			slow    bool
			done    chan struct{}
			keyDone chan bool
		}
		engineCh := make(chan engineMsg, 128)
		stopEngine := make(chan struct{})
		engineExited := make(chan struct{})

		var (
			fontGen       atomic.Int64
			staleExecuted atomic.Int64
			released      atomic.Int64
			pangoOps      atomic.Int64
		)

		// Simulated engine goroutine handling resize, keyDown, and shutdown while
		// issuing Direction 1 Pango/Fontconfig requests back to the GTK main thread.
		go func() {
			defer close(engineExited)
			for {
				select {
				case <-stopEngine:
					// Exercise OnQuit calling MeasureText while closeEngine drains.
					_, _ = d.run(&gate, textOpMeasure, time.Second, func() {
						pangoOps.Add(1)
					})
					return
				case msg := <-engineCh:
					if msg.slow {
						// Inject a slow handler to trigger GTK wait timeouts.
						time.Sleep(12 * time.Millisecond)
					}
					switch msg.kind {
					case "resize":
						_, _ = d.run(&gate, textOpLayout, 250*time.Millisecond, func() {
							pangoOps.Add(1)
						})
						if msg.done != nil {
							close(msg.done)
						}
					case "keydown":
						ok, _ := d.run(&gate, textOpMeasure, 250*time.Millisecond, func() {
							pangoOps.Add(1)
						})
						if msg.keyDone != nil {
							msg.keyDone <- ok
						}
					}
				}
			}
		}()

		// Additional off-thread workers issuing concurrent text layout, caret
		// hit-tests, font registration, deferred releases, and timeout-injected waits.
		var workers sync.WaitGroup
		workerStop := make(chan struct{})
		for w := range 6 {
			id := w
			workers.Go(func() {
				font := driver.Font{Family: fmt.Sprintf("StressFont-%d", id), Size: driver.Points(12 + id)}
				for i := 0; ; i++ {
					select {
					case <-workerStop:
						return
					default:
					}
					switch (id + i) % 5 {
					case 0: // Measure / Layout
						_, _ = d.run(&gate, textOpMeasure, 200*time.Millisecond, func() {
							pangoOps.Add(1)
						})
					case 1: // Attachment font extent with cache fast path
						if _, hit := cache.get(font, "Sans"); !hit {
							var ext driver.FontExtent
							if ok, _ := d.run(&gate, textOpPrepareAttachment, 200*time.Millisecond, func() {
								ext = driver.FontExtent{Ascent: 12, Descent: 3}
								pangoOps.Add(1)
							}); ok {
								cache.set(font, "Sans", ext)
							}
						}
					case 2: // Dynamic RegisterFont invalidating cache
						_, _ = d.run(&gate, textOpRegisterFont, 200*time.Millisecond, func() {
							fontGen.Add(1)
							cache.clear()
							pangoOps.Add(1)
						})
					case 3: // Timeout-injected CaretLines probe
						var ran atomic.Bool
						ok, err := d.run(&gate, textOpCaretLines, 100*time.Microsecond, func() {
							ran.Store(true)
							pangoOps.Add(1)
						})
						if !ok && errors.Is(err, context.DeadlineExceeded) && ran.Load() {
							// If main thread claimed the task just as timeout fired,
							// ran may be true; this only checks no post-close run.
						}
					case 4: // Deferred GObject/GskRenderNode release
						d.deferRelease(func() {
							released.Add(1)
						})
					}
				}
			})
		}

		// Simulated GTK main thread running idle drains, synchronous resize waits,
		// synchronous keyDown waits (including slow/timed-out ones), and finally
		// ordered engine shutdown + gate.Close.
		mainDone := make(chan error, 1)
		go func() {
			for step := range 40 {
				// Drain scheduled idle work.
				select {
				case <-mainLoopTick:
					d.drain(true)
				default:
					d.drain(false)
				}

				if step%2 == 0 {
					done := make(chan struct{})
					select {
					case engineCh <- engineMsg{kind: "resize", slow: step%6 == 0, done: done}:
						res := d.waitForEngine(engineWaitResize, &gate, done, 5*time.Millisecond)
						if res == waitRejected {
							mainDone <- fmt.Errorf("cycle %d step %d: resize unexpectedly rejected", cycle, step)
							return
						}
					default:
					}
				} else {
					keyDone := make(chan bool, 1)
					select {
					case engineCh <- engineMsg{kind: "keydown", slow: step%7 == 0, keyDone: keyDone}:
						_, res := d.waitForEngineBool(engineWaitKeyDown, &gate, keyDone, 5*time.Millisecond)
						if res == waitRejected {
							mainDone <- fmt.Errorf("cycle %d step %d: keyDown unexpectedly rejected", cycle, step)
							return
						}
					default:
					}
				}
			}

			// Ordered shutdown: stop engine while continuing to drain OnQuit text work.
			close(stopEngine)
			if res := d.waitForEngine(engineWaitShutdown, &gate, engineExited, 5*time.Second); res != waitCompleted {
				mainDone <- fmt.Errorf("cycle %d: engineWaitShutdown = %v, want waitCompleted", cycle, res)
				return
			}

			// Close gate and drain any trailing tasks/releases.
			gate.Close()
			d.drain(true)
			mainDone <- nil
		}()

		select {
		case err := <-mainDone:
			close(workerStop)
			workers.Wait()
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			close(workerStop)
			gate.Close()
			t.Fatalf("cycle %d: bidirectional GTK<->engine stress deadlocked", cycle)
		}

		// Ensure no stale closures run after gate closed.
		gateClosedProbe := func() { staleExecuted.Add(1) }
		if ok, err := d.run(&gate, textOpMeasure, time.Second, gateClosedProbe); ok || !errors.Is(err, errTextWaitClosed) {
			t.Fatalf("cycle %d: post-close run = (%v, %v), want (false, errTextWaitClosed)", cycle, ok, err)
		}
		if staleExecuted.Load() != 0 {
			t.Fatalf("cycle %d: stale post-close closure executed", cycle)
		}
		if pangoOps.Load() == 0 {
			t.Fatalf("cycle %d: expected pure Pango operations to execute", cycle)
		}
	}
}

func TestFontExtentCacheAvoidsCrossThreadRoundTrips(t *testing.T) {
	var cache fontExtentCache
	f := driver.Font{Family: "Inter", Size: 14, Weight: 500}
	want := driver.FontExtent{Ascent: 11.5, Descent: 3.5, XHeight: 6.5}

	if _, ok := cache.get(f, "Sans"); ok {
		t.Fatal("empty cache returned hit")
	}
	cache.set(f, "Sans", want)
	got, ok := cache.get(f, "Sans")
	if !ok || got != want {
		t.Fatalf("cache.get = (%+v, %v), want (%+v, true)", got, ok, want)
	}
	// Different UI font must miss.
	if _, ok := cache.get(f, "Ubuntu"); ok {
		t.Fatal("different UI font unexpectedly hit cache")
	}

	// Clearing invalidates all entries.
	cache.clear()
	if _, ok := cache.get(f, "Sans"); ok {
		t.Fatal("cache returned hit after clear")
	}

	// Bounded eviction past maxFontExtentEntries never grows unboundedly.
	for i := range maxFontExtentEntries + 16 {
		cache.set(driver.Font{Family: fmt.Sprintf("F%d", i), Size: 12}, "Sans", want)
	}
	cache.mu.RLock()
	n := len(cache.entries)
	cache.mu.RUnlock()
	if n > maxFontExtentEntries {
		t.Fatalf("cache size = %d, exceeds bound %d", n, maxFontExtentEntries)
	}
}

func TestTextWaitBatchMaxOpsAndTimeBudget(t *testing.T) {
	clock := newFakePerfClock()
	var onMain atomic.Bool
	wake := make(chan struct{}, 1)
	d := newTextDispatcher(onMain.Load, func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	})
	d.now = clock.now
	gate := newTextWaitGate()

	// Disallowed op is rejected immediately without executing any step.
	called := 0
	if n, err := d.runBatch(&gate, textOpInvalid, time.Second, 5, 2, 0, func(start, limit int) textBatchSlice {
		return textBatchSlice{step: func(int) { called++ }}
	}); n != 0 || !errors.Is(err, errTextOpDisallowed) || called != 0 {
		t.Fatalf("invalid runBatch = (%d, %v, called=%d), want (0, errTextOpDisallowed, 0)", n, err, called)
	}

	// 1. maxOps cap splits 100 ops into exactly 4 cross-thread dispatches of 25.
	done := make(chan error, 1)
	var seen [100]int
	var committed int
	go func() {
		n, err := d.runBatch(&gate, textOpMeasure, 2*time.Second, 100, 25, 0, func(start, limit int) textBatchSlice {
			buf := make([]int, limit)
			return textBatchSlice{
				step: func(i int) { buf[i-start] = i + 1 },
				commit: func(ran int) {
					for j := range ran {
						seen[start+j] = buf[j]
					}
					committed += ran
				},
			}
		})
		if err != nil {
			done <- err
			return
		}
		if n != 100 {
			done <- fmt.Errorf("completed = %d, want 100", n)
			return
		}
		done <- nil
	}()
	for range 4 {
		select {
		case <-wake:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for batch slice")
		}
		onMain.Store(true)
		d.drain(true)
		onMain.Store(false)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if committed != 100 {
		t.Fatalf("committed = %d, want 100", committed)
	}
	for i, v := range seen {
		if v != i+1 {
			t.Fatalf("seen[%d] = %d, want %d", i, v, i+1)
		}
	}
	st := d.stats()
	if st.CrossThread != 4 || st.BatchDispatches != 4 || st.BatchedOps != 100 {
		t.Fatalf("maxOps stats = %+v, want CrossThread=4 BatchDispatches=4 BatchedOps=100", st)
	}

	// 2. timeBudget yields mid-slice when ops are slow (1.5 ms each, 2 ms budget
	// => 2 ops per slice, 5 ops => 3 slices), always completing at least 1 op.
	beforeCT := d.stats().CrossThread
	var sliceSizes []int
	done2 := make(chan error, 1)
	go func() {
		n, err := d.runBatch(&gate, textOpLayout, 2*time.Second, 5, 25, 2*time.Millisecond, func(start, limit int) textBatchSlice {
			return textBatchSlice{
				step:   func(int) { clock.advance(1500 * time.Microsecond) },
				commit: func(ran int) { sliceSizes = append(sliceSizes, ran) },
			}
		})
		if err != nil || n != 5 {
			done2 <- fmt.Errorf("timeBudget runBatch = (%d, %v), want (5, nil)", n, err)
			return
		}
		done2 <- nil
	}()
	for range 3 {
		select {
		case <-wake:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for time-budget slice")
		}
		onMain.Store(true)
		d.drain(true)
		onMain.Store(false)
	}
	if err := <-done2; err != nil {
		t.Fatal(err)
	}
	if got := d.stats().CrossThread - beforeCT; got != 3 {
		t.Fatalf("timeBudget CrossThread = %d, want 3", got)
	}
	if len(sliceSizes) != 3 || sliceSizes[0] != 2 || sliceSizes[1] != 2 || sliceSizes[2] != 1 {
		t.Fatalf("timeBudget sliceSizes = %v, want [2 2 1]", sliceSizes)
	}

	// 3. Inline on-main runBatch executes all ops in 1 dispatch without blocking.
	beforeCT = d.stats().CrossThread
	onMain.Store(true)
	inlineSum := 0
	n, err := d.runBatch(&gate, textOpMeasure, 0, 10, 4, time.Millisecond, func(start, limit int) textBatchSlice {
		return textBatchSlice{step: func(i int) { inlineSum += i }}
	})
	onMain.Store(false)
	if n != 10 || err != nil || inlineSum != 45 {
		t.Fatalf("inline runBatch = (%d, %v, sum=%d), want (10, nil, 45)", n, err, inlineSum)
	}
	if got := d.stats().CrossThread - beforeCT; got != 0 {
		t.Fatalf("inline runBatch incremented CrossThread by %d, want 0", got)
	}
}

func TestTextWaitBatchCancellationCloseAndDiscard(t *testing.T) {
	// 1. Gate close between slices stops remaining slices immediately.
	var onMain atomic.Bool
	wake := make(chan struct{}, 1)
	d := newTextDispatcher(onMain.Load, func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	})
	gate := newTextWaitGate()
	resCh := make(chan struct {
		n   int
		err error
	}, 1)
	go func() {
		n, err := d.runBatch(&gate, textOpMeasure, 2*time.Second, 20, 5, 0, func(start, limit int) textBatchSlice {
			return textBatchSlice{step: func(int) {}}
		})
		resCh <- struct {
			n   int
			err error
		}{n, err}
	}()
	<-wake
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)
	// Close gate before second slice drains.
	<-wake
	gate.Close()
	res := <-resCh
	if res.n != 5 || !errors.Is(res.err, errTextWaitClosed) {
		t.Fatalf("gate-closed mid-batch = (%d, %v), want (5, errTextWaitClosed)", res.n, res.err)
	}
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)

	// 2. Post-claim timeout invokes discard exactly once without data races.
	gate2 := newTextWaitGate()
	entered := make(chan struct{})
	release := make(chan struct{})
	var discarded atomic.Int32
	var committed atomic.Int32
	go func() {
		n, err := d.runBatch(&gate2, textOpLayout, 25*time.Millisecond, 6, 3, 0, func(start, limit int) textBatchSlice {
			return textBatchSlice{
				step: func(i int) {
					if i == 0 {
						close(entered)
						<-release
					}
				},
				commit:  func(ran int) { committed.Add(int32(ran)) },
				discard: func(ran int) { discarded.Add(int32(ran)) },
			}
		})
		resCh <- struct {
			n   int
			err error
		}{n, err}
	}()
	<-wake
	drainDone := make(chan struct{})
	go func() {
		onMain.Store(true)
		d.drain(true)
		onMain.Store(false)
		close(drainDone)
	}()
	<-entered
	// Wait for caller timeout while GTK main thread is mid-slice.
	res = <-resCh
	if res.n != 0 || !errors.Is(res.err, context.DeadlineExceeded) {
		t.Fatalf("post-claim timeout = (%d, %v), want (0, DeadlineExceeded)", res.n, res.err)
	}
	close(release)
	<-drainDone
	if committed.Load() != 0 {
		t.Fatalf("aborted slice committed %d items, want 0", committed.Load())
	}
	if got := discarded.Load(); got != 3 {
		t.Fatalf("aborted slice discarded %d items, want 3", got)
	}

	// 3. waitForEngine pumps queued batch slices cleanly without deadlock.
	gate3 := newTextWaitGate()
	engineDone := make(chan struct{})
	go func() {
		defer close(engineDone)
		n, err := d.runBatch(&gate3, textOpMeasure, 2*time.Second, 12, 4, 0, func(start, limit int) textBatchSlice {
			return textBatchSlice{step: func(int) {}}
		})
		if n != 12 || err != nil {
			t.Errorf("waitForEngine-pumped runBatch = (%d, %v), want (12, nil)", n, err)
		}
	}()
	onMain.Store(true)
	waitRes := d.waitForEngine(engineWaitResize, &gate3, engineDone, 2*time.Second)
	onMain.Store(false)
	if waitRes != waitCompleted {
		t.Fatalf("waitForEngine(resize) with batch = %v, want waitCompleted", waitRes)
	}
}
