package engine

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// asyncMountPlatform simulates a native backend whose Mount returns immediately
// after enqueueing a batch for asynchronous main-thread apply & screen presentation.
type asyncMountPlatform struct {
	core.ApproxTextEngine
	mu      sync.Mutex
	surface uint32
	eng     *Engine
	queued  []queuedBatch
	applied []string
}

type queuedBatch struct {
	seq   uint64
	batch *driver.MountBatch
}

func (p *asyncMountPlatform) Mount(b *driver.MountBatch) {
	p.mu.Lock()
	var seq uint64
	if p.eng != nil {
		seq = p.eng.SurfaceCommitSeq(p.surface)
	}
	p.queued = append(p.queued, queuedBatch{seq: seq, batch: b})
	p.mu.Unlock()
}

func (p *asyncMountPlatform) BarrierCapabilities() BarrierCapabilities {
	return BarrierCapabilities{Applied: true, Presented: true}
}

func (p *asyncMountPlatform) RequestFrame()             {}
func (p *asyncMountPlatform) SubmitGPU(driver.GPUFrame) {}

func (p *asyncMountPlatform) latestSeq() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.queued) == 0 {
		return 0
	}
	return p.queued[len(p.queued)-1].seq
}

func (p *asyncMountPlatform) applyAll() uint64 {
	p.mu.Lock()
	items := slices.Clone(p.queued)
	var maxSeq uint64
	for _, q := range items {
		maxSeq = max(maxSeq, q.seq)
		for _, it := range q.batch.Items {
			if it.Kind == driver.ItemText {
				p.applied = append(p.applied, it.Text.Text)
			}
		}
	}
	eng := p.eng
	surf := p.surface
	p.mu.Unlock()
	if eng != nil && maxSeq > 0 {
		eng.MarkApplied(surf, maxSeq)
	}
	return maxSeq
}

func (p *asyncMountPlatform) presentThrough(seq uint64) {
	p.mu.Lock()
	eng := p.eng
	surf := p.surface
	p.mu.Unlock()
	if eng != nil && seq > 0 {
		eng.MarkPresented(surf, seq)
	}
}

func (p *asyncMountPlatform) hasAppliedText(want string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Contains(p.applied, want)
}

type sequencedRecorder struct {
	recorder
	seqMu sync.Mutex
	seqs  []uint64
}

func (s *sequencedRecorder) MountCommit(seq uint64, b *driver.MountBatch) {
	s.seqMu.Lock()
	s.seqs = append(s.seqs, seq)
	s.seqMu.Unlock()
	s.recorder.Mount(b)
}

func (s *sequencedRecorder) lastSeq() uint64 {
	s.seqMu.Lock()
	defer s.seqMu.Unlock()
	if len(s.seqs) == 0 {
		return 0
	}
	return s.seqs[len(s.seqs)-1]
}

type sharedRecorder struct {
	recorder
	presented bool
}

func (*sharedRecorder) MountsAtOnce() {}

func (s *sharedRecorder) BarrierCapabilities() BarrierCapabilities {
	return BarrierCapabilities{Applied: true, Presented: s.presented}
}

func TestSyncVsWaitAppliedAndPresentedWithDelayedMount(t *testing.T) {
	p := &asyncMountPlatform{surface: 0}
	var scope *core.Scope
	var label *core.Signal[string]
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		label = core.NewSignal(cx, "initial")
		return core.Text{ContentFunc: label.Get}
	}, Options{Size: driver.Size{Width: 120, Height: 80}})
	t.Cleanup(e.Close)

	p.mu.Lock()
	p.eng = e
	p.mu.Unlock()

	// Sync returns immediately after engine hands initial batch to Platform.Mount,
	// even though native apply and presentation have NOT happened yet!
	e.Sync()
	initSeq := e.CommitSeq()
	if initSeq == 0 {
		t.Fatal("CommitSeq() == 0 after initial Sync")
	}
	if p.hasAppliedText("initial") {
		t.Fatal("expected delayed native apply not to have run yet")
	}

	// Post a state change and Sync: Sync succeeds immediately upon handoff,
	// while WaitApplied and WaitPresented must block until platform signals them.
	scope.Post(func() { label.Set("updated") })
	e.Sync()
	updatedSeq := e.CommitSeq()
	if updatedSeq <= initSeq {
		t.Fatalf("CommitSeq() did not advance: init=%d updated=%d", initSeq, updatedSeq)
	}
	if p.latestSeq() != updatedSeq {
		t.Fatalf("platform observed seq %d inside Mount, want %d", p.latestSeq(), updatedSeq)
	}
	if p.hasAppliedText("updated") {
		t.Fatal("Sync conflated handoff with native apply")
	}

	appliedDone := make(chan error, 1)
	go func() {
		appliedDone <- e.WaitApplied(context.Background(), 0)
	}()
	presentedDone := make(chan error, 1)
	go func() {
		presentedDone <- e.WaitPresented(context.Background(), 0)
	}()

	// Neither WaitApplied nor WaitPresented may return before native apply runs.
	select {
	case err := <-appliedDone:
		t.Fatalf("WaitApplied returned early before MarkApplied: %v", err)
	case err := <-presentedDone:
		t.Fatalf("WaitPresented returned early before MarkPresented: %v", err)
	case <-time.After(40 * time.Millisecond):
	}

	// Complete native apply -> WaitApplied unblocks, WaitPresented STILL waits!
	seq := p.applyAll()
	if seq != updatedSeq {
		t.Fatalf("applied seq = %d, want %d", seq, updatedSeq)
	}
	select {
	case err := <-appliedDone:
		if err != nil {
			t.Fatalf("WaitApplied returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitApplied did not unblock after MarkApplied")
	}
	if !p.hasAppliedText("updated") {
		t.Fatal("native view was not updated when WaitApplied returned")
	}

	select {
	case err := <-presentedDone:
		t.Fatalf("WaitPresented returned before MarkPresented: %v", err)
	case <-time.After(40 * time.Millisecond):
	}

	// Complete on-screen presentation -> WaitPresented unblocks!
	p.presentThrough(seq)
	select {
	case err := <-presentedDone:
		if err != nil {
			t.Fatalf("WaitPresented returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitPresented did not unblock after MarkPresented")
	}
}

func TestSequencedMounterMultiSurfaceAndSharedMounterBarriers(t *testing.T) {
	// 1. SharedMounter automatically marks commits applied upon Mount return,
	// while still keeping WaitPresented explicit when supported.
	sp := &sharedRecorder{presented: true}
	var sharedSig *core.Signal[string]
	var sharedScope *core.Scope
	se := Start(sp, func(cx *core.Scope) core.Node {
		sharedScope = cx
		sharedSig = core.NewSignal(cx, "a")
		return core.Text{ContentFunc: sharedSig.Get}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	t.Cleanup(se.Close)
	se.Sync()

	sharedScope.Post(func() { sharedSig.Set("b") })
	if err := se.WaitApplied(context.Background(), 0); err != nil {
		t.Fatalf("SharedMounter WaitApplied error: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := se.WaitPresented(ctx, 0); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("SharedMounter WaitPresented without MarkPresented = %v, want DeadlineExceeded", err)
	}
	se.MarkPresented(0, se.CommitSeq())
	if err := se.WaitPresented(context.Background(), 0); err != nil {
		t.Fatalf("SharedMounter WaitPresented after MarkPresented = %v, want nil", err)
	}

	// 2. Multi-surface SequencedMounter tracks each surface independently.
	app := &recorder{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	var msg *core.Signal[string]
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		msg = core.NewSignal(cx, "v1")
		view := func(*core.Scope) core.Node { return core.Text{ContentFunc: msg.Get} }
		cx.SetMainView(view)
		cx.OpenWindow(core.WindowOptions{Width: 200, Height: 100}, view)
	}), Options{Windows: &core.WindowOptions{Width: 200, Height: 100}})
	t.Cleanup(e.Close)

	app.wait(t, "two surfaces to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) == 2
	})
	var ids []uint32
	for _, it := range app.items(driver.ItemOpenSurface) {
		ids = append(ids, it.Surface().ID)
	}
	p1 := &sequencedRecorder{}
	p2 := &sequencedRecorder{}
	w1 := e.Attach(ids[0], p1)
	w2 := e.Attach(ids[1], p2)
	e.Sync()

	// Post a change without calling Sync first: WaitApplied must fence first!
	scope.Post(func() { msg.Set("v2") })
	w1Done := make(chan error, 1)
	w2Done := make(chan error, 1)
	go func() { w1Done <- e.WaitApplied(context.Background(), ids[0]) }()
	go func() { w2Done <- e.WaitApplied(context.Background(), ids[1]) }()

	// Wait until the new commit reaches both SequencedMounters.
	e.Sync()
	if p1.lastSeq() != w1.CommitSeq() || p2.lastSeq() != w2.CommitSeq() {
		t.Fatalf("SequencedMounter seqs = (%d, %d), CommitSeq = (%d, %d)", p1.lastSeq(), p2.lastSeq(), w1.CommitSeq(), w2.CommitSeq())
	}

	// Mark ONLY surface 1 applied: surface 1 unblocks while surface 2 stays blocked.
	e.MarkApplied(ids[0], p1.lastSeq())
	select {
	case err := <-w1Done:
		if err != nil {
			t.Fatalf("surface 1 WaitApplied error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("surface 1 WaitApplied did not unblock")
	}
	select {
	case err := <-w2Done:
		t.Fatalf("surface 2 WaitApplied unblocked when only surface 1 was marked: %v", err)
	case <-time.After(30 * time.Millisecond):
	}

	e.MarkApplied(ids[1], p2.lastSeq())
	select {
	case err := <-w2Done:
		if err != nil {
			t.Fatalf("surface 2 WaitApplied error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("surface 2 WaitApplied did not unblock")
	}
}

type barrierRecorder struct {
	recorder
	caps BarrierCapabilities
}

func (b *barrierRecorder) BarrierCapabilities() BarrierCapabilities { return b.caps }

func TestWaitAppliedAndPresentedCancelAndLifecycle(t *testing.T) {
	app := &barrierRecorder{
		mounted: make(chan struct{}, 8),
		caps:    BarrierCapabilities{Applied: true, Presented: true},
	}
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "win1"} })
	}), Options{Windows: &core.WindowOptions{Width: 200, Height: 100}})

	app.wait(t, "surface to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) == 1
	})
	id := app.items(driver.ItemOpenSurface)[0].Surface().ID
	w1 := e.Attach(id, &barrierRecorder{caps: BarrierCapabilities{Applied: true, Presented: true}})
	e.Sync()

	// 1. Context timeout returns DeadlineExceeded cleanly.
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	if err := e.WaitApplied(ctx, id); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitApplied timeout = %v, want DeadlineExceeded", err)
	}

	// 2. Detaching surface unblocks WaitPresented with ErrSurfaceClosed.
	presDone := make(chan error, 1)
	go func() {
		presDone <- e.WaitPresented(context.Background(), id)
	}()
	time.Sleep(20 * time.Millisecond)
	w1.Close() // detaches opened surface
	select {
	case err := <-presDone:
		if !errors.Is(err, ErrSurfaceClosed) {
			t.Fatalf("WaitPresented after surface detach = %v, want ErrSurfaceClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitPresented remained blocked after surface detach")
	}

	// 3. Closing engine unblocks WaitApplied on surface 0 with ErrEngineStopped.
	appDone := make(chan error, 1)
	go func() {
		appDone <- e.WaitApplied(context.Background(), 0)
	}()
	time.Sleep(20 * time.Millisecond)
	e.Close()
	select {
	case err := <-appDone:
		if !errors.Is(err, ErrEngineStopped) {
			t.Fatalf("WaitApplied after engine close = %v, want ErrEngineStopped", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitApplied remained blocked after engine close")
	}
	if err := e.WaitApplied(context.Background(), 0); !errors.Is(err, ErrEngineStopped) {
		t.Fatalf("post-close WaitApplied = %v, want ErrEngineStopped", err)
	}
}

// TestWaitSurfaceReopenInWakeWindow: a waiter woken by its surface
// closing must not succeed when the surface reopens before the waiter
// rechecks, even if the new incarnation commits and applies the same
// sequence number: the original incarnation closed without applying it.
// Holding mu across close, reopen, and the new incarnation's commit/apply
// forces that legal schedule.
func TestWaitSurfaceReopenInWakeWindow(t *testing.T) {
	tr := &commitTracker{}
	tr.openSurface(9, BarrierCapabilities{Applied: true})
	tr.recordCommit(9) // committed 1, applied 0: the waiter's target is unmet
	done := make(chan error, 1)
	go func() { done <- tr.wait(context.Background(), 9, false, make(chan struct{})) }()

	deadline := time.Now().Add(2 * time.Second)
	for {
		tr.mu.Lock()
		n := len(tr.surfaces[9].appliedWaiters)
		tr.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiter never registered")
		}
		time.Sleep(time.Millisecond)
	}

	tr.mu.Lock()
	tr.closeSurfaceLocked(9)
	tr.openSurfaceLocked(9, BarrierCapabilities{Applied: true})
	seq := tr.recordCommitLocked(9)
	tr.markAppliedLocked(9, seq) // new incarnation reaches seq 1 before waiter resumes
	tr.mu.Unlock()

	select {
	case err := <-done:
		if !errors.Is(err, ErrSurfaceClosed) {
			t.Fatalf("wait after close-and-reopen = %v, want ErrSurfaceClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter did not return after close and reopen")
	}
}

type plainSharedRecorder struct {
	recorder
}

func (*plainSharedRecorder) MountsAtOnce() {}

type sequencedFalliblePlatform struct {
	recorder
	mu       sync.Mutex
	eng      *Engine
	failErr  error
	lastSeq  uint64
	bindSeen bool
}

func (p *sequencedFalliblePlatform) BindEngine(e *Engine) {
	p.mu.Lock()
	p.eng = e
	p.bindSeen = true
	p.mu.Unlock()
}

func (p *sequencedFalliblePlatform) BarrierCapabilities() BarrierCapabilities {
	return BarrierCapabilities{Applied: true, Presented: true}
}

func (p *sequencedFalliblePlatform) MountCommitErr(seq uint64, b *driver.MountBatch) error {
	p.mu.Lock()
	err := p.failErr
	eng := p.eng
	p.lastSeq = seq
	p.mu.Unlock()
	if err != nil {
		return err
	}
	p.recorder.Mount(b)
	if eng != nil && seq > 0 {
		eng.MarkApplied(eng.SurfaceID(), seq)
		eng.MarkPresented(eng.SurfaceID(), seq)
	}
	return nil
}

func TestWaitBarriersReturnUnsupportedInsteadOfBlocking(t *testing.T) {
	// 1. Plain Platform (neither SequencedMounter, SharedMounter, nor BarrierReporter):
	// both WaitApplied and WaitPresented fail fast with ErrBarrierUnsupported.
	plain := &recorder{}
	ePlain := Start(plain, func(*core.Scope) core.Node { return core.Text{Content: "plain"} }, Options{Size: driver.Size{Width: 100, Height: 80}})
	t.Cleanup(ePlain.Close)
	if err := ePlain.WaitApplied(context.Background(), 0); !errors.Is(err, ErrBarrierUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("plain Platform WaitApplied = %v, want ErrBarrierUnsupported", err)
	}
	if err := ePlain.WaitPresented(context.Background(), 0); !errors.Is(err, ErrBarrierUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("plain Platform WaitPresented = %v, want ErrBarrierUnsupported", err)
	}

	// 2. SharedMounter without BarrierReporter supports WaitApplied and fails fast on WaitPresented.
	shared := &plainSharedRecorder{}
	eShared := Start(shared, func(*core.Scope) core.Node { return core.Text{Content: "shared"} }, Options{Size: driver.Size{Width: 100, Height: 80}})
	t.Cleanup(eShared.Close)
	if err := eShared.WaitApplied(context.Background(), 0); err != nil {
		t.Fatalf("SharedMounter WaitApplied = %v, want nil", err)
	}
	if err := eShared.WaitPresented(context.Background(), 0); !errors.Is(err, ErrBarrierUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("SharedMounter WaitPresented = %v, want ErrBarrierUnsupported", err)
	}

	// 3. SequencedMounter without BarrierReporter supports WaitApplied and fails fast on WaitPresented.
	seqRec := &sequencedRecorder{}
	eSeq := Start(seqRec, func(*core.Scope) core.Node { return core.Text{Content: "seq"} }, Options{Size: driver.Size{Width: 100, Height: 80}})
	t.Cleanup(eSeq.Close)
	eSeq.Sync()
	if err := eSeq.WaitPresented(context.Background(), 0); !errors.Is(err, ErrBarrierUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("SequencedMounter WaitPresented = %v, want ErrBarrierUnsupported", err)
	}
	eSeq.MarkApplied(0, seqRec.lastSeq())
	if err := eSeq.WaitApplied(context.Background(), 0); err != nil {
		t.Fatalf("SequencedMounter WaitApplied = %v, want nil", err)
	}
}

func TestEngineBinderAndSequencedFallibleMounter(t *testing.T) {
	app := &sequencedFalliblePlatform{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	var label *core.Signal[string]
	errorsSeen := make(chan error, 4)
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		label = core.NewSignal(cx, "v1")
		view := func(*core.Scope) core.Node { return core.Text{ContentFunc: label.Get} }
		cx.SetMainView(view)
		cx.OpenWindow(core.WindowOptions{Width: 200, Height: 100}, view)
	}), Options{
		Windows: &core.WindowOptions{Width: 200, Height: 100},
		Host: HostOptions{
			Channel: NewHost(),
			OnError: func(err error) { errorsSeen <- err },
		},
	})
	t.Cleanup(e.Close)

	app.wait(t, "two surfaces to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) == 2
	})
	var ids []uint32
	for _, it := range app.items(driver.ItemOpenSurface) {
		ids = append(ids, it.Surface().ID)
	}
	p1 := &sequencedFalliblePlatform{mounted: make(chan struct{}, 8)}
	p2 := &sequencedFalliblePlatform{mounted: make(chan struct{}, 8)}
	w1 := e.Attach(ids[0], p1)
	w2 := e.Attach(ids[1], p2)
	w1.Resize(driver.Size{Width: 200, Height: 100}, driver.Geometry{})
	w2.Resize(driver.Size{Width: 200, Height: 100}, driver.Geometry{})

	if err := e.WaitPresented(context.Background(), ids[0]); err != nil {
		t.Fatalf("surface 1 WaitPresented = %v, want nil", err)
	}
	if err := e.WaitPresented(context.Background(), ids[1]); err != nil {
		t.Fatalf("surface 2 WaitPresented = %v, want nil", err)
	}
	p1.mu.Lock()
	bound1 := p1.bindSeen
	p1.mu.Unlock()
	if !bound1 {
		t.Fatal("BindEngine was not called before first commit on attached surface")
	}

	// Inject a recoverable mount error on surface 1: only surface 1 isolates, surface 2 keeps presenting.
	p1.mu.Lock()
	p1.failErr = errors.New("lost native window")
	p1.mu.Unlock()
	scope.Post(func() { label.Set("v2") })
	if err := e.WaitPresented(context.Background(), ids[1]); err != nil {
		t.Fatalf("sibling surface WaitPresented after peer fault = %v, want nil", err)
	}
	if err := e.WaitApplied(context.Background(), ids[0]); !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("isolated surface WaitApplied = %v, want ErrSurfaceClosed", err)
	}
	select {
	case err := <-errorsSeen:
		var sf *SurfaceFault
		if !errors.As(err, &sf) || sf.Surface != ids[0] {
			t.Fatalf("OnError got %v, want *SurfaceFault for surface %d", err, ids[0])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected SurfaceFault on OnError")
	}
}

func TestCommitTrackerClosedSurfacesBounded(t *testing.T) {
	var tracker commitTracker
	exited := make(chan struct{})
	for id := uint32(1); id <= 10000; id++ {
		tracker.openSurface(id, BarrierCapabilities{Applied: true, Presented: true})
		// A live surface with no commits yet satisfies waits immediately.
		if err := tracker.wait(context.Background(), id, false, exited); err != nil {
			t.Fatalf("live uncommitted surface %d WaitApplied = %v, want nil", id, err)
		}
		if err := tracker.wait(context.Background(), id, true, exited); err != nil {
			t.Fatalf("live uncommitted surface %d WaitPresented = %v, want nil", id, err)
		}
		seq := tracker.recordCommit(id)
		tracker.markApplied(id, seq)
		tracker.markPresented(id, seq)
		tracker.closeSurface(id)
	}

	tracker.mu.Lock()
	retained := len(tracker.surfaces)
	tracker.mu.Unlock()
	if retained != 0 {
		t.Fatalf("retained=%d after closing 10000 surfaces, want 0", retained)
	}

	// Retired and unknown IDs report ErrSurfaceClosed and 0 commit seq,
	// distinct from a live surface with no commit (which returns nil).
	for _, id := range []uint32{1, 5000, 10000, 99999} {
		if seq := tracker.commitSeq(id); seq != 0 {
			t.Fatalf("commitSeq(%d) after close = %d, want 0", id, seq)
		}
		if err := tracker.wait(context.Background(), id, false, exited); !errors.Is(err, ErrSurfaceClosed) {
			t.Fatalf("wait applied on retired/unknown id %d = %v, want ErrSurfaceClosed", id, err)
		}
		if err := tracker.wait(context.Background(), id, true, exited); !errors.Is(err, ErrSurfaceClosed) {
			t.Fatalf("wait presented on retired/unknown id %d = %v, want ErrSurfaceClosed", id, err)
		}
		// Late acknowledgements and duplicate closes cannot revive retired entries.
		tracker.markApplied(id, 42)
		tracker.markPresented(id, 42)
		tracker.closeSurface(id)
	}

	tracker.mu.Lock()
	retained = len(tracker.surfaces)
	tracker.mu.Unlock()
	if retained != 0 {
		t.Fatalf("retained=%d after late acknowledgements, want 0", retained)
	}
}

func TestCommitTrackerWaiterResultAcrossCloseAndShutdown(t *testing.T) {
	waitForCount := func(tr *commitTracker, id uint32, presented bool, want int) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for {
			tr.mu.Lock()
			var n int
			if sp := tr.surfaces[id]; sp != nil {
				if presented {
					n = len(sp.presentedWaiters)
				} else {
					n = len(sp.appliedWaiters)
				}
			}
			tr.mu.Unlock()
			if n == want {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %d waiters on surface %d (got %d)", want, id, n)
			}
			time.Sleep(time.Millisecond)
		}
	}

	// 1. Reached sequence before close returns nil, while unmet sequence returns ErrSurfaceClosed.
	tr := &commitTracker{}
	exited := make(chan struct{})
	tr.openSurface(1, BarrierCapabilities{Applied: true, Presented: true})
	seq1 := tr.recordCommit(1)
	done1 := make(chan error, 1)
	go func() { done1 <- tr.wait(context.Background(), 1, false, exited) }()
	waitForCount(tr, 1, false, 1)

	seq2 := tr.recordCommit(1)
	if seq2 != seq1+1 {
		t.Fatalf("seq2=%d, want %d", seq2, seq1+1)
	}
	done2 := make(chan error, 1)
	go func() { done2 <- tr.wait(context.Background(), 1, false, exited) }()
	waitForCount(tr, 1, false, 2)

	// Hold mu across markApplied(seq1) and closeSurface(1) so neither waiter
	// resumes until the surface entry has already been deleted.
	tr.mu.Lock()
	tr.markAppliedLocked(1, seq1)
	tr.closeSurfaceLocked(1)
	tr.mu.Unlock()

	if err := <-done1; err != nil {
		t.Fatalf("waiter for reached seq1 got %v, want nil", err)
	}
	if err := <-done2; !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("waiter for unmet seq2 got %v, want ErrSurfaceClosed", err)
	}
	tr.mu.Lock()
	retained := len(tr.surfaces)
	tr.mu.Unlock()
	if retained != 0 {
		t.Fatalf("retained=%d after close, want 0", retained)
	}

	// 2. Reached sequence right before closeAll + close(exited) still returns nil,
	// while unmet sequence returns ErrEngineStopped, and shutdown clears all entries.
	tr2 := &commitTracker{}
	exited2 := make(chan struct{})
	tr2.openSurface(2, BarrierCapabilities{Applied: true, Presented: true})
	pSeq1 := tr2.recordCommit(2)
	pDone1 := make(chan error, 1)
	go func() { pDone1 <- tr2.wait(context.Background(), 2, true, exited2) }()
	waitForCount(tr2, 2, true, 1)

	_ = tr2.recordCommit(2)
	pDone2 := make(chan error, 1)
	go func() { pDone2 <- tr2.wait(context.Background(), 2, true, exited2) }()
	waitForCount(tr2, 2, true, 2)

	tr2.mu.Lock()
	tr2.markPresentedLocked(2, pSeq1)
	tr2.closeAllLocked()
	tr2.mu.Unlock()
	close(exited2)

	if err := <-pDone1; err != nil {
		t.Fatalf("presented waiter for reached seq1 before shutdown got %v, want nil", err)
	}
	if err := <-pDone2; !errors.Is(err, ErrEngineStopped) {
		t.Fatalf("presented waiter for unmet seq2 on shutdown got %v, want ErrEngineStopped", err)
	}

	// Late acknowledgements and openSurface calls after shutdown cannot revive entries.
	tr2.markApplied(2, 10)
	tr2.markPresented(2, 10)
	tr2.openSurface(3, BarrierCapabilities{Applied: true, Presented: true})
	tr2.mu.Lock()
	retained = len(tr2.surfaces)
	tr2.mu.Unlock()
	if retained != 0 {
		t.Fatalf("retained=%d after shutdown and late acks, want 0", retained)
	}
}

func TestEngineCommitTrackerRetentionAcrossCloseDetachFaultAndShutdown(t *testing.T) {
	app := &barrierRecorder{
		mounted: make(chan struct{}, 16),
		caps:    BarrierCapabilities{Applied: true, Presented: true},
	}
	var scope *core.Scope
	var label *core.Signal[string]
	errorsSeen := make(chan error, 8)
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		label = core.NewSignal(cx, "v0")
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{ContentFunc: label.Get} })
	}), Options{
		Windows: &core.WindowOptions{Width: 200, Height: 100},
		Host: HostOptions{
			Channel: NewHost(),
			OnError: func(err error) { errorsSeen <- err },
		},
	})

	app.wait(t, "main surface to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) >= 1
	})
	mainID := app.items(driver.ItemOpenSurface)[0].Surface().ID
	mainPlat := &barrierRecorder{caps: BarrierCapabilities{Applied: true, Presented: true}}
	mainWin := e.Attach(mainID, mainPlat)
	mainWin.Resize(driver.Size{Width: 200, Height: 100}, driver.Geometry{})
	e.Sync()

	trackedCount := func() int {
		e.commits.mu.Lock()
		defer e.commits.mu.Unlock()
		return len(e.commits.surfaces)
	}
	if got := trackedCount(); got != 2 {
		t.Fatalf("tracked surfaces with app + main = %d, want 2", got)
	}

	openTransient := func() (*core.Window, uint32, *Engine) {
		t.Helper()
		before := len(app.items(driver.ItemOpenSurface))
		winCh := make(chan *core.Window, 1)
		scope.Post(func() {
			w := scope.OpenWindow(core.WindowOptions{Width: 160, Height: 80}, func(*core.Scope) core.Node {
				return core.Text{ContentFunc: label.Get}
			})
			winCh <- w
		})
		app.wait(t, "transient surface to open", func() bool {
			return len(app.items(driver.ItemOpenSurface)) > before
		})
		w := <-winCh
		id := app.items(driver.ItemOpenSurface)[before].Surface().ID
		sub := e.Attach(id, &barrierRecorder{caps: BarrierCapabilities{Applied: true, Presented: true}})
		sub.Resize(driver.Size{Width: 160, Height: 80}, driver.Geometry{})
		e.Sync()
		return w, id, sub
	}

	// 1. Repeated ordinary closes keep metadata bounded and ignore late acks.
	for i := range 20 {
		w, id, _ := openTransient()
		seq := e.SurfaceCommitSeq(id)
		if seq == 0 {
			t.Fatalf("iter %d: SurfaceCommitSeq(%d) = 0", i, id)
		}
		e.MarkApplied(id, seq)
		e.MarkPresented(id, seq)
		if err := e.WaitPresented(context.Background(), id); err != nil {
			t.Fatalf("iter %d: WaitPresented(%d) = %v, want nil", i, id, err)
		}
		scope.Post(w.Close)
		e.Sync()
		if got := trackedCount(); got != 2 {
			t.Fatalf("iter %d: tracked surfaces after close = %d, want 2", i, got)
		}
		e.MarkApplied(id, seq+10)
		e.MarkPresented(id, seq+10)
		if got := trackedCount(); got != 2 {
			t.Fatalf("iter %d: late ack revived retired surface %d (tracked=%d)", i, id, got)
		}
		if err := e.WaitApplied(context.Background(), id); !errors.Is(err, ErrSurfaceClosed) {
			t.Fatalf("iter %d: WaitApplied on closed surface %d = %v, want ErrSurfaceClosed", i, id, err)
		}
	}

	// 2. Ordinary close with an unmet pending barrier returns ErrSurfaceClosed.
	closeWin, closeID, _ := openTransient()
	unmetClose := make(chan error, 1)
	go func() { unmetClose <- e.WaitPresented(context.Background(), closeID) }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		e.commits.mu.Lock()
		sp := e.commits.surfaces[closeID]
		ready := sp != nil && len(sp.presentedWaiters) == 1
		e.commits.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiter on closing window never registered")
		}
		time.Sleep(time.Millisecond)
	}
	scope.Post(closeWin.Close)
	if err := <-unmetClose; !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("WaitPresented on ordinary close = %v, want ErrSurfaceClosed", err)
	}
	e.Sync()
	if got := trackedCount(); got != 2 {
		t.Fatalf("tracked surfaces after unmet close = %d, want 2", got)
	}

	// 3. Detach removes progress, wakes pending waiter, and rejects late acks.
	_, detachID, detachSub := openTransient()
	detachWait := make(chan error, 1)
	go func() { detachWait <- e.WaitApplied(context.Background(), detachID) }()
	deadline = time.Now().Add(2 * time.Second)
	for {
		e.commits.mu.Lock()
		sp := e.commits.surfaces[detachID]
		ready := sp != nil && len(sp.appliedWaiters) == 1
		e.commits.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiter on detaching window never registered")
		}
		time.Sleep(time.Millisecond)
	}
	detachSub.Close()
	if err := <-detachWait; !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("WaitApplied on detach = %v, want ErrSurfaceClosed", err)
	}
	e.Sync()
	if got := trackedCount(); got != 2 {
		t.Fatalf("tracked surfaces after detach = %d, want 2", got)
	}
	e.MarkApplied(detachID, 99)
	e.MarkPresented(detachID, 99)
	if got := trackedCount(); got != 2 {
		t.Fatalf("late ack revived detached surface %d (tracked=%d)", detachID, got)
	}
	if err := e.WaitApplied(context.Background(), detachID); !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("WaitApplied after detach = %v, want ErrSurfaceClosed", err)
	}

	// 4. Fault isolation removes progress, wakes pending waiter, and rejects late acks.
	_, faultID, faultSub := openTransient()
	faultWait := make(chan error, 1)
	go func() { faultWait <- e.WaitPresented(context.Background(), faultID) }()
	deadline = time.Now().Add(2 * time.Second)
	for {
		e.commits.mu.Lock()
		sp := e.commits.surfaces[faultID]
		ready := sp != nil && len(sp.presentedWaiters) == 1
		e.commits.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("waiter on faulting window never registered")
		}
		time.Sleep(time.Millisecond)
	}
	faultSub.ReportSurfaceError(errors.New("lost window surface"))
	if err := <-faultWait; !errors.Is(err, ErrSurfaceClosed) {
		t.Fatalf("WaitPresented on fault isolation = %v, want ErrSurfaceClosed", err)
	}
	select {
	case <-errorsSeen:
	case <-time.After(2 * time.Second):
		t.Fatal("expected SurfaceFault on OnError")
	}
	e.Sync()
	if got := trackedCount(); got != 2 {
		t.Fatalf("tracked surfaces after fault isolation = %d, want 2", got)
	}
	e.MarkApplied(faultID, 99)
	e.MarkPresented(faultID, 99)
	if got := trackedCount(); got != 2 {
		t.Fatalf("late ack revived fault-isolated surface %d (tracked=%d)", faultID, got)
	}

	// 5. Engine shutdown clears remaining surface entries and rejects late acks.
	e.Close()
	if got := trackedCount(); got != 0 {
		t.Fatalf("tracked surfaces after engine shutdown = %d, want 0", got)
	}
	e.MarkApplied(0, 99)
	e.MarkPresented(0, 99)
	e.MarkApplied(mainID, 99)
	e.MarkPresented(mainID, 99)
	if got := trackedCount(); got != 0 {
		t.Fatalf("late ack revived entries after shutdown (tracked=%d)", got)
	}
	if err := e.WaitApplied(context.Background(), 0); !errors.Is(err, ErrEngineStopped) {
		t.Fatalf("WaitApplied after shutdown = %v, want ErrEngineStopped", err)
	}
}

func TestCommitTrackerConcurrentCloseAndLateAckRace(t *testing.T) {
	var tr commitTracker
	exited := make(chan struct{})
	const surfaces = 64

	var wg sync.WaitGroup
	for id := uint32(1); id <= surfaces; id++ {
		wg.Add(1)
		go func(id uint32) {
			defer wg.Done()
			tr.openSurface(id, BarrierCapabilities{Applied: true, Presented: true})
			seq1 := tr.recordCommit(id)
			seq2 := tr.recordCommit(id)

			var subWG sync.WaitGroup
			subWG.Add(3)
			go func() {
				defer subWG.Done()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
				defer cancel()
				_ = tr.wait(ctx, id, false, exited)
			}()
			go func() {
				defer subWG.Done()
				_ = tr.wait(context.Background(), id, true, exited)
			}()
			go func() {
				defer subWG.Done()
				tr.markApplied(id, seq1)
				tr.markPresented(id, seq1)
			}()

			tr.closeSurface(id)
			// Fire late acknowledgements concurrently with waiter wakeup.
			tr.markApplied(id, seq2)
			tr.markPresented(id, seq2)
			subWG.Wait()
		}(id)
	}
	wg.Wait()

	tr.mu.Lock()
	retained := len(tr.surfaces)
	tr.mu.Unlock()
	if retained != 0 {
		t.Fatalf("retained=%d after concurrent open/wait/close/late-ack, want 0", retained)
	}
}
