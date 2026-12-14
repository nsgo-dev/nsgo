package core

import (
	goruntime "runtime"
	"slices"
	"testing"
	"time"
	"weak"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A frame callback runs once, with the frame's time, and not again.
func TestRequestAnimationFrameRunsOnce(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	h.clock.Advance(5 * time.Millisecond)
	var runs int
	var at time.Time
	h.root.RequestAnimationFrame(func(when time.Time) { runs++; at = when })

	h.frame()
	if runs != 1 {
		t.Fatalf("the callback ran %d times, want once", runs)
	}
	if want := h.clock.Now(); !at.Equal(want) {
		t.Fatalf("frame time = %v, want the clock's %v", at, want)
	}
	h.clock.Advance(driver.FrameInterval)
	h.frame()
	if runs != 1 {
		t.Fatalf("an uncancelled callback ran again: %d times", runs)
	}
}

// stop cancels the wait, and so does disposing the owner that registered
// it: a screen that goes takes its frame callbacks with it.
func TestRequestAnimationFrameStops(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, nil)
	runs := 0
	stop := h.root.RequestAnimationFrame(func(time.Time) { runs++ })
	stop()
	h.frame()
	if runs != 0 {
		t.Fatalf("a stopped callback ran %d times", runs)
	}

	child := h.root.Child()
	child.RequestAnimationFrame(func(time.Time) { runs++ })
	child.Dispose()
	h.frame()
	if runs != 0 {
		t.Fatalf("a disposed owner's callback ran %d times", runs)
	}
}

// The host is asked for one frame at a time, however many callbacks wait,
// and again only when one of them waits for the next.
func TestRequestAnimationFrameAsksOncePerFrame(t *testing.T) {
	requests := 0
	root := testRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() { requests++ },
	})
	root.RequestAnimationFrame(func(time.Time) {})
	root.RequestAnimationFrame(func(time.Time) {})
	if requests != 1 {
		t.Fatalf("the host was asked %d times for one frame, want once", requests)
	}
	root.RunFrame()
	if requests != 1 {
		t.Fatalf("the host was asked again with nothing waiting: %d", requests)
	}

	var loop func(time.Time)
	loop = func(time.Time) { root.RequestAnimationFrame(loop) }
	root.RequestAnimationFrame(loop)
	if requests != 2 {
		t.Fatalf("registering a callback did not ask for a frame: %d requests", requests)
	}
	root.RunFrame()
	if requests != 3 {
		t.Fatalf("a callback waiting again did not ask for the next frame: %d requests", requests)
	}
}

// A callback that registers another during a frame waits for the next
// one, and a callback stopped during a frame does not come back in it.
func TestRequestAnimationFrameChangesDuringAFrame(t *testing.T) {
	root := testRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	var later, stopped int
	var stop func()
	root.RequestAnimationFrame(func(time.Time) {
		root.RequestAnimationFrame(func(time.Time) { later++ })
		stop()
	})
	stop = root.RequestAnimationFrame(func(time.Time) { stopped++ })

	root.RunFrame()
	if later != 0 {
		t.Fatalf("a callback registered during a frame ran in it: %d times", later)
	}
	if stopped != 0 {
		t.Fatalf("a callback stopped during a frame ran %d times in it, want never", stopped)
	}
	root.RunFrame()
	if later != 1 {
		t.Fatalf("a callback registered during a frame ran %d times, want once", later)
	}
	if stopped != 0 {
		t.Fatalf("a callback stopped during a frame ran %d times: it came back", stopped)
	}
}

// Stopping itself, stopping twice, stopping a newly registered callback
// during the same frame, stopping before a panic, and stopping across
// surfaces in the same RunFrameAt all hold, and stopped callbacks release
// their closure and owner references.
func TestRequestAnimationFrameStopEdgeCases(t *testing.T) {
	var reported []error
	root := testRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
		Report:       func(err error) { reported = append(reported, err) },
	})

	// Self-stop, double-stop, and register-then-stop during the same frame.
	var selfRuns, cancelledNew int
	var stopSelf func()
	stopSelf = root.RequestAnimationFrame(func(time.Time) {
		selfRuns++
		stopSelf()
		stopSelf()
		stopNew := root.RequestAnimationFrame(func(time.Time) { cancelledNew++ })
		stopNew()
		stopNew()
	})

	// Callback A stops B and panics; B must stay skipped while D still runs.
	var bRuns, dRuns int
	var stopB func()
	root.RequestAnimationFrame(func(time.Time) {
		stopB()
		panic("boom")
	})
	stopB = root.RequestAnimationFrame(func(time.Time) { bRuns++ })
	root.RequestAnimationFrame(func(time.Time) { dRuns++ })

	root.RunFrame()
	root.RunFrame()

	if selfRuns != 1 {
		t.Fatalf("self-stopping callback ran %d times, want 1", selfRuns)
	}
	if cancelledNew != 0 {
		t.Fatalf("callback registered and stopped in the same frame ran %d times, want 0", cancelledNew)
	}
	if len(reported) != 1 {
		t.Fatalf("reported %d panics, want 1", len(reported))
	}
	if bRuns != 0 {
		t.Fatalf("callback stopped before panic ran %d times, want 0", bRuns)
	}
	if dRuns != 1 {
		t.Fatalf("callback after panicked callback ran %d times, want 1", dRuns)
	}

	// Cross-surface stop within one shared RunFrameAt.
	second := &Tree{rt: root.rt, id: 1}
	secondScope := root.Child()
	secondScope.surf = second
	root.rt.surfaces = append(root.rt.surfaces, second)

	var crossRuns int
	var stopCross func()
	root.RequestAnimationFrame(func(time.Time) { stopCross() })
	stopCross = secondScope.RequestAnimationFrame(func(time.Time) { crossRuns++ })
	root.RunFrame()
	if crossRuns != 0 {
		t.Fatalf("cross-surface stopped callback ran %d times, want 0", crossRuns)
	}

	// Stopping before a frame clears the callback references and zeroes the
	// vacated backing slot in q.waiting.
	stop1 := root.RequestAnimationFrame(func(time.Time) {})
	stop2 := root.RequestAnimationFrame(func(time.Time) {})
	q := &root.rt.firstFrames
	cb1 := q.waiting[0]
	full := q.waiting[:cap(q.waiting)]
	stop1()
	if !cb1.stopped || cb1.fn != nil || cb1.owner != nil {
		t.Fatalf("stopped callback retained state: stopped=%v fn=%v owner=%v", cb1.stopped, cb1.fn != nil, cb1.owner != nil)
	}
	if full[1] != nil {
		t.Fatalf("q.waiting backing slot was not cleared after stop")
	}
	stop2()
}

// A frame the display timed runs its callbacks at the display's time, which may lie ahead of the clock, a frame without one at the clock's, and no frame's time precedes the one before: an app stepping by the difference between two frames sees the display's cadence and never a step back.
func TestRunFrameAtGivesTheDisplaysTime(t *testing.T) {
	clock := NewManualClock(time.Unix(100, 0))
	root := testRoot(RootOptions{Post: func(func()) {}, Clock: clock, RequestFrame: func() {}})
	var got []time.Time
	var loop func(time.Time)
	loop = func(at time.Time) {
		got = append(got, at)
		root.RequestAnimationFrame(loop)
	}
	root.RequestAnimationFrame(loop)

	shown := clock.Now().Add(driver.FrameInterval)
	root.RunFrameAt(shown)
	root.RunFrameAt(shown.Add(driver.FrameInterval))
	// A late frame from the clock, behind the display's last.
	clock.Advance(time.Millisecond)
	root.RunFrame()
	clock.Advance(time.Second)
	root.RunFrame()
	// A display time earlier than the frame before.
	root.RunFrameAt(shown)

	want := []time.Time{shown, shown.Add(driver.FrameInterval), shown.Add(driver.FrameInterval), clock.Now(), clock.Now()}
	if len(got) != len(want) {
		t.Fatalf("the loop ran %d times, want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("frame %d's time = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestPreferredFrameRateCadence(t *testing.T) {
	for _, display := range []int{60, 120} {
		clock := NewManualClock(time.Unix(100, 0))
		root := testRoot(RootOptions{Clock: clock, RequestFrame: func() {}})
		root.SetPreferredFrameRate(FrameRateRange{Preferred: 30})
		var times []time.Time
		var next func(time.Time)
		next = func(at time.Time) {
			times = append(times, at)
			root.RequestAnimationFrame(next)
		}
		root.RequestAnimationFrame(next)
		frame := time.Second / time.Duration(display)
		for i := range display {
			// Small timestamp differences should not turn every second
			// interval into a skipped frame on a 60 Hz display.
			jitter := time.Duration(i%3-1) * 130 * time.Microsecond
			root.RunFrameAt(clock.Now().Add(time.Duration(i)*frame + jitter))
		}
		if len(times) != 30 {
			t.Fatalf("%d Hz display: delivered %d frames, want 30", display, len(times))
		}
		for i := 1; i < len(times); i++ {
			if d := times[i].Sub(times[i-1]) - time.Second/30; d < -500*time.Microsecond || d > 500*time.Microsecond {
				t.Errorf("%d Hz display: gap %s after frame %d", display, times[i].Sub(times[i-1]), i-1)
			}
		}
		root.SetPreferredFrameRate(FrameRateRange{})
		for i := display; i < display+3; i++ {
			root.RunFrameAt(clock.Now().Add(time.Duration(i) * frame))
		}
		if len(times) != 33 {
			t.Errorf("%d Hz display: the cleared preference delivered %d more frames, want 3", display, len(times)-30)
		}
	}
}

func TestChangingFrameRateWaitsForADistinctFrame(t *testing.T) {
	start := time.Unix(100, 0)
	root := testRoot(RootOptions{Clock: NewManualClock(start), RequestFrame: func() {}})
	root.SetPreferredFrameRate(FrameRateRange{Preferred: 30})
	var frames []time.Time
	var next func(time.Time)
	next = func(at time.Time) {
		frames = append(frames, at)
		root.SetPreferredFrameRate(FrameRateRange{})
		root.RequestAnimationFrame(next)
	}
	root.RequestAnimationFrame(next)
	root.RunFrameAt(start)
	root.RunFrameAt(start.Add(125 * time.Nanosecond))
	root.RunFrameAt(start.Add(driver.FrameInterval))
	if len(frames) != 2 || !frames[1].Equal(start.Add(driver.FrameInterval)) {
		t.Errorf("retuning delivered frames at %v, want distinct display times", frames)
	}
}

type rafAuditPayload [65536]byte

func rafCountAlive[T any](ws []weak.Pointer[T]) int {
	goruntime.GC()
	goruntime.GC()
	n := 0
	for _, w := range ws {
		if w.Value() != nil {
			n++
		}
	}
	return n
}

func TestRequestAnimationFrameDisposedOwnersWithoutFrames(t *testing.T) {
	requests := 0
	root := testRoot(RootOptions{})
	defer root.Dispose()

	var scopeRefs []weak.Pointer[Scope]
	var payloadRefs []weak.Pointer[rafAuditPayload]
	for range 128 {
		child := root.Child()
		p := new(rafAuditPayload)
		scopeRefs = append(scopeRefs, weak.Make(child))
		payloadRefs = append(payloadRefs, weak.Make(p))
		child.RequestAnimationFrame(func(time.Time) { p[0]++ })
		child.Dispose()
	}

	_, q := root.frameQueue()
	if len(q.waiting) != 0 || q.removed != 0 {
		t.Fatalf("queue after disposing children without frames: len=%d removed=%d, want 0, 0", len(q.waiting), q.removed)
	}
	if alive := rafCountAlive(scopeRefs); alive != 0 {
		t.Fatalf("reachable disposed scopes without frames = %d, want 0", alive)
	}
	if alive := rafCountAlive(payloadRefs); alive != 0 {
		t.Fatalf("reachable captured payloads without frames = %d, want 0", alive)
	}
	goruntime.KeepAlive(root)

	// Registering on an already-disposed scope neither queues nor requests a frame.
	rootWithClock := testRoot(RootOptions{
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() { requests++ },
	})
	defer rootWithClock.Dispose()
	dead := rootWithClock.Child()
	dead.Dispose()
	p := new(rafAuditPayload)
	pw := weak.Make(p)
	stop := dead.RequestAnimationFrame(func(time.Time) { p[0]++ })
	p = nil
	stop()
	_, q2 := rootWithClock.frameQueue()
	if len(q2.waiting) != 0 || requests != 0 {
		t.Fatalf("disposed owner registration queued=%d requests=%d, want 0, 0", len(q2.waiting), requests)
	}
	if alive := rafCountAlive([]weak.Pointer[rafAuditPayload]{pw}); alive != 0 {
		t.Fatalf("disposed owner registration retained payload")
	}
	goruntime.KeepAlive(rootWithClock)
}

func TestRequestAnimationFramePausedSurface(t *testing.T) {
	clock := NewManualClock(time.Unix(100, 0))
	root := testRoot(RootOptions{
		Clock:               clock,
		RequestSurfaceFrame: func(uint32) {},
	})
	defer root.Dispose()

	second := &Tree{rt: root.rt, id: 1}
	secondScope := root.Child()
	secondScope.surf = second
	root.rt.surfaces = append(root.rt.surfaces, second)

	var scopeRefs []weak.Pointer[Scope]
	var payloadRefs []weak.Pointer[rafAuditPayload]
	var ran int
	for i := range 64 {
		child := secondScope.Child()
		p := new(rafAuditPayload)
		scopeRefs = append(scopeRefs, weak.Make(child))
		payloadRefs = append(payloadRefs, weak.Make(p))
		child.RequestAnimationFrame(func(time.Time) {
			p[0]++
			ran++
		})
		child.Dispose()
		// Surface 0 keeps ticking while surface 1 remains paused.
		if i%8 == 0 {
			clock.Advance(driver.FrameInterval)
			root.rt.runFrames(root.rt.takeFrame(0, &root.rt.firstFrames, clock.Now()))
		}
	}

	// Explicit forward and reverse stops on the paused surface.
	for _, rev := range []bool{true, false} {
		var stops []func()
		for range 16 {
			p := new(rafAuditPayload)
			payloadRefs = append(payloadRefs, weak.Make(p))
			stops = append(stops, secondScope.RequestAnimationFrame(func(time.Time) {
				p[0]++
				ran++
			}))
		}
		for i := range stops {
			if rev {
				stops[len(stops)-1-i]()
			} else {
				stops[i]()
			}
		}
	}

	q := second.frameQueue()
	if len(q.waiting) != 0 || q.removed != 0 {
		t.Fatalf("paused surface queue: len=%d removed=%d, want 0, 0", len(q.waiting), q.removed)
	}
	if got := liveCleanups(secondScope); got != 0 {
		t.Fatalf("paused surface live cleanups = %d, want 0", got)
	}
	if alive := rafCountAlive(scopeRefs); alive != 0 {
		t.Fatalf("paused surface retained %d disposed scopes", alive)
	}
	if alive := rafCountAlive(payloadRefs); alive != 0 {
		t.Fatalf("paused surface retained %d payloads", alive)
	}

	// Resuming the paused surface runs only live callbacks and clears cleanups.
	disposedChild := secondScope.Child()
	disposedChild.RequestAnimationFrame(func(time.Time) { ran += 100 })
	disposedChild.Dispose()
	stopped := secondScope.RequestAnimationFrame(func(time.Time) { ran += 10 })
	stopped()
	secondScope.RequestAnimationFrame(func(time.Time) { ran++ })

	clock.Advance(driver.FrameInterval)
	second.RunFrameAt(clock.Now())
	if ran != 1 {
		t.Fatalf("resumed paused surface ran=%d, want 1", ran)
	}
	if got := liveCleanups(secondScope); got != 0 {
		t.Fatalf("resumed paused surface live cleanups = %d, want 0", got)
	}
	goruntime.KeepAlive(root)
	goruntime.KeepAlive(second)
}

func TestRequestAnimationFrameExplicitCancelClearsBackingSlots(t *testing.T) {
	for _, rev := range []bool{true, false} {
		root := testRoot(RootOptions{})
		child := root.Child()

		var stops []func()
		var ws []weak.Pointer[rafAuditPayload]
		var ran int
		for range 32 {
			p := new(rafAuditPayload)
			ws = append(ws, weak.Make(p))
			stops = append(stops, child.RequestAnimationFrame(func(time.Time) {
				p[0]++
				ran++
			}))
		}
		_, q := root.frameQueue()
		full := q.waiting[:cap(q.waiting)]

		for i := range stops {
			if rev {
				stops[len(stops)-1-i]()
			} else {
				stops[i]()
			}
		}
		stops = nil

		// Before delivery, every vacated backing slot must already be nil.
		if len(q.waiting) != 0 || q.removed != 0 {
			t.Fatalf("reverse=%t before frame: len=%d removed=%d, want 0, 0", rev, len(q.waiting), q.removed)
		}
		for i, slot := range full {
			if slot != nil {
				t.Fatalf("reverse=%t before frame: backing slot %d was not cleared", rev, i)
			}
		}
		if got := liveCleanups(child); got != 0 {
			t.Fatalf("reverse=%t before frame: live cleanups=%d, want 0", rev, got)
		}
		if alive := rafCountAlive(ws); alive != 0 {
			t.Fatalf("reverse=%t before frame (owner live): reachable payloads=%d, want 0", rev, alive)
		}

		// Also verify after owner disposal and RunFrame.
		child.Dispose()
		root.RunFrame()
		if ran != 0 {
			t.Fatalf("reverse=%t canceled callbacks ran %d times", rev, ran)
		}
		if len(q.waiting) != 0 {
			t.Fatalf("reverse=%t queue nonempty after RunFrame: len=%d", rev, len(q.waiting))
		}
		if alive := rafCountAlive(ws); alive != 0 {
			t.Fatalf("reverse=%t after canceled frame: reachable payloads=%d, want 0", rev, alive)
		}
		goruntime.KeepAlive(root)
		root.Dispose()
	}

	// Partial cancellation in reverse and forward order clears vacated slots
	// while delivering remaining callbacks in FIFO order.
	for _, rev := range []bool{true, false} {
		root := testRoot(RootOptions{})
		var stops []func()
		var cancelled []weak.Pointer[rafAuditPayload]
		var order []int
		for i := range 32 {
			idx := i
			p := new(rafAuditPayload)
			if (rev && idx >= 16) || (!rev && idx < 16) {
				cancelled = append(cancelled, weak.Make(p))
			}
			stops = append(stops, root.RequestAnimationFrame(func(time.Time) {
				p[0]++
				order = append(order, idx)
			}))
		}
		_, q := root.frameQueue()
		full := q.waiting[:cap(q.waiting)]

		if rev {
			for i := 31; i >= 16; i-- {
				stops[i]()
			}
		} else {
			for i := range 16 {
				stops[i]()
			}
		}
		stops = nil

		for i := len(q.waiting); i < len(full); i++ {
			if full[i] != nil {
				t.Fatalf("partial reverse=%t before frame: vacated tail slot %d not cleared", rev, i)
			}
		}
		if alive := rafCountAlive(cancelled); alive != 0 {
			t.Fatalf("partial reverse=%t before frame: retained %d canceled payloads", rev, alive)
		}

		root.RunFrame()
		want := make([]int, 16)
		base := 0
		if !rev {
			base = 16
		}
		for i := range 16 {
			want[i] = base + i
		}
		if !slices.Equal(order, want) {
			t.Fatalf("partial reverse=%t order=%v, want %v", rev, order, want)
		}
		if got := liveCleanups(root); got != 0 {
			t.Fatalf("partial reverse=%t live cleanups after frame=%d, want 0", rev, got)
		}
		goruntime.KeepAlive(root)
		root.Dispose()
	}
}

func TestRequestAnimationFrameLoopBoundsCleanupsAndMidFrameDisposal(t *testing.T) {
	clock := NewManualClock(time.Unix(100, 0))
	root := testRoot(RootOptions{
		Clock:        clock,
		RequestFrame: func() {},
	})
	defer root.Dispose()

	baseline := liveCleanups(root)
	const frames = 500
	count := 0
	var loop func(time.Time)
	loop = func(time.Time) {
		count++
		if count < frames {
			root.RequestAnimationFrame(loop)
		}
	}
	root.RequestAnimationFrame(loop)
	for range frames {
		clock.Advance(driver.FrameInterval)
		root.RunFrame()
	}
	if count != frames {
		t.Fatalf("loop ran %d times, want %d", count, frames)
	}
	if got := liveCleanups(root); got != baseline {
		t.Fatalf("live cleanups after %d-frame loop = %d, want %d", frames, got, baseline)
	}
	if len(root.cleanups) > baseline+4 {
		t.Fatalf("root.cleanups backing slice grew to %d (baseline %d)", len(root.cleanups), baseline)
	}

	// Disposing another callback's owner mid-frame skips that callback without
	// disturbing callbacks newly queued for the next frame.
	childB := root.Child()
	var bRuns, cRuns int
	root.RequestAnimationFrame(func(time.Time) {
		root.RequestAnimationFrame(func(time.Time) { cRuns++ })
		childB.Dispose()
	})
	childB.RequestAnimationFrame(func(time.Time) { bRuns++ })

	root.RunFrame()
	if bRuns != 0 {
		t.Fatalf("mid-frame disposed owner callback ran %d times, want 0", bRuns)
	}
	if cRuns != 0 {
		t.Fatalf("next-frame callback ran too early: %d times", cRuns)
	}
	root.RunFrame()
	if cRuns != 1 {
		t.Fatalf("next-frame callback ran %d times, want 1", cRuns)
	}

	// Re-running an effect cancels its pending RAF immediately and does not accumulate cleanups.
	sig := NewSignal(root, 0)
	var seen []int
	root.Effect(func() {
		v := sig.Get()
		root.RequestAnimationFrame(func(time.Time) { seen = append(seen, v) })
	})
	sig.Set(1)
	sig.Set(2)
	root.RunFrame()
	if !slices.Equal(seen, []int{2}) {
		t.Fatalf("effect re-run RAF delivered %v, want [2]", seen)
	}
}

func TestRequestAnimationFrameMassTeardown(t *testing.T) {
	const n = 4096

	// 1. Disposing a parent with many child scopes (LIFO teardown).
	root := testRoot(RootOptions{})
	parent := root.Child()
	for range n {
		c := parent.Child()
		c.RequestAnimationFrame(func(time.Time) {})
	}
	parent.Dispose()
	_, q := root.frameQueue()
	if len(q.waiting) != 0 || q.removed != 0 {
		t.Fatalf("after parent mass teardown: len=%d removed=%d, want 0, 0", len(q.waiting), q.removed)
	}

	// 2. Disposing many child scopes in forward registration order.
	children := make([]*Scope, n)
	for i := range n {
		c := root.Child()
		c.RequestAnimationFrame(func(time.Time) {})
		children[i] = c
	}
	for _, c := range children {
		c.Dispose()
	}
	if len(q.waiting) != 0 || q.removed != 0 {
		t.Fatalf("after forward mass disposal: len=%d removed=%d, want 0, 0", len(q.waiting), q.removed)
	}

	// 3. Forward-order explicit cancellation of many callbacks on one scope.
	child := root.Child()
	stops := make([]func(), n)
	for i := range n {
		stops[i] = child.RequestAnimationFrame(func(time.Time) {})
	}
	for _, stop := range stops {
		stop()
	}
	if len(q.waiting) != 0 || q.removed != 0 {
		t.Fatalf("after forward mass stop: len=%d removed=%d, want 0, 0", len(q.waiting), q.removed)
	}
	if got := liveCleanups(child); got != 0 {
		t.Fatalf("after forward mass stop: live cleanups=%d, want 0", got)
	}
	root.Dispose()
}
