package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	// ErrEngineStopped is returned when a bounded wait cannot complete because
	// the engine stopped or exited first.
	ErrEngineStopped = errors.New("engine: stopped")
	// ErrSurfaceClosed is returned when a surface barrier cannot complete
	// because the surface is not attached or closed, detached, or was
	// fault-isolated before reaching the requested sequence.
	ErrSurfaceClosed = errors.New("engine: surface closed")
	// ErrBarrierUnsupported is returned by WaitApplied or WaitPresented when
	// the surface's platform does not report that barrier stage. It wraps
	// errors.ErrUnsupported so callers outside internal/engine can check it.
	ErrBarrierUnsupported = fmt.Errorf("engine: barrier unsupported: %w", errors.ErrUnsupported)
)

// BarrierCapabilities reports which commit-progress barriers a Platform
// signals via Engine.MarkApplied and Engine.MarkPresented.
type BarrierCapabilities struct {
	Applied   bool
	Presented bool
}

// BarrierReporter is an optional Platform interface declaring which commit
// barriers the backend reports. Platforms implementing SharedMounter,
// SequencedMounter, or SequencedFallibleMounter default to Applied: true and
// Presented: false unless they declare otherwise here. Platforms that cannot
// observe presentation (or neither stage) fail fast with ErrBarrierUnsupported
// instead of blocking WaitApplied / WaitPresented until timeout.
type BarrierReporter interface {
	Platform
	BarrierCapabilities() BarrierCapabilities
}

// EngineBinder is an optional Platform interface invoked synchronously before
// the engine goroutine starts (in Start) or before an opened surface attaches
// (in Attach). Backends use it to retain the surface's *Engine handle without
// racing against Start/Attach return assignment on the first commit.
type EngineBinder interface {
	Platform
	BindEngine(e *Engine)
}

// SequencedMounter is an optional Platform interface that receives each
// commit's monotonically increasing per-surface sequence number alongside its
// MountBatch. Asynchronous backends can use the sequence number to call
// Engine.MarkApplied and Engine.MarkPresented once native mounting and on-screen
// presentation complete.
type SequencedMounter interface {
	Platform
	MountCommit(seq uint64, batch *driver.MountBatch)
}

func platformBarrierCapabilities(p Platform) BarrierCapabilities {
	p = unwrapPlatform(p)
	if br, ok := p.(BarrierReporter); ok {
		return br.BarrierCapabilities()
	}
	var caps BarrierCapabilities
	if _, ok := p.(SharedMounter); ok {
		caps.Applied = true
	}
	if _, ok := p.(SequencedMounter); ok {
		caps.Applied = true
	}
	if _, ok := p.(SequencedFallibleMounter); ok {
		caps.Applied = true
	}
	return caps
}

type seqWaiter struct {
	seq  uint64
	done chan struct{}
	err  error
}

func (w *seqWaiter) complete(err error) {
	w.err = err
	close(w.done)
}

type surfaceProgress struct {
	committed         uint64
	applied           uint64
	presented         uint64
	supportsApplied   bool
	supportsPresented bool
	appliedWaiters    []*seqWaiter
	presentedWaiters  []*seqWaiter
}

// commitTracker records per-surface commit, native-apply, and screen-presentation
// sequence numbers for live (currently attached) surfaces and coordinates
// WaitApplied / WaitPresented barriers.
//
// Surface progress entries are removed on closeSurface and closeAll so retired
// surfaces do not accumulate metadata. Waiters carry their own completion result
// once woken, queries for retired or unattached surface IDs return
// ErrSurfaceClosed (or ErrEngineStopped once stopped), and late acknowledgements
// for non-live surfaces are ignored without recreating map entries.
type commitTracker struct {
	mu       sync.Mutex
	stopped  bool
	surfaces map[uint32]*surfaceProgress
}

func (t *commitTracker) openSurface(id uint32, caps BarrierCapabilities) {
	t.mu.Lock()
	t.openSurfaceLocked(id, caps)
	t.mu.Unlock()
}

func (t *commitTracker) openSurfaceLocked(id uint32, caps BarrierCapabilities) {
	if t.stopped {
		return
	}
	if t.surfaces == nil {
		t.surfaces = make(map[uint32]*surfaceProgress, 2)
	}
	if prev := t.surfaces[id]; prev != nil {
		completeSurfaceWaiters(prev, ErrSurfaceClosed)
	}
	t.surfaces[id] = &surfaceProgress{
		supportsApplied:   caps.Applied,
		supportsPresented: caps.Presented,
	}
}

func (t *commitTracker) recordCommit(id uint32) uint64 {
	t.mu.Lock()
	seq := t.recordCommitLocked(id)
	t.mu.Unlock()
	return seq
}

func (t *commitTracker) recordCommitLocked(id uint32) uint64 {
	if t.stopped {
		return 0
	}
	sp := t.surfaces[id]
	if sp == nil {
		return 0
	}
	sp.committed++
	return sp.committed
}

func (t *commitTracker) commitSeq(id uint32) uint64 {
	t.mu.Lock()
	var seq uint64
	if sp := t.surfaces[id]; sp != nil {
		seq = sp.committed
	}
	t.mu.Unlock()
	return seq
}

func (t *commitTracker) markApplied(id uint32, seq uint64) {
	t.mu.Lock()
	t.markAppliedLocked(id, seq)
	t.mu.Unlock()
}

func (t *commitTracker) markAppliedLocked(id uint32, seq uint64) {
	if t.stopped {
		return
	}
	sp := t.surfaces[id]
	if sp == nil {
		return
	}
	if seq > sp.applied {
		sp.applied = seq
		sp.appliedWaiters = wakeSeqWaiters(sp.appliedWaiters, sp.applied)
	}
}

func (t *commitTracker) markPresented(id uint32, seq uint64) {
	t.mu.Lock()
	t.markPresentedLocked(id, seq)
	t.mu.Unlock()
}

func (t *commitTracker) markPresentedLocked(id uint32, seq uint64) {
	if t.stopped {
		return
	}
	sp := t.surfaces[id]
	if sp == nil {
		return
	}
	if seq > sp.presented {
		sp.presented = seq
		sp.presentedWaiters = wakeSeqWaiters(sp.presentedWaiters, sp.presented)
	}
}

func (t *commitTracker) closeSurface(id uint32) {
	t.mu.Lock()
	t.closeSurfaceLocked(id)
	t.mu.Unlock()
}

func (t *commitTracker) closeSurfaceLocked(id uint32) {
	sp := t.surfaces[id]
	if sp == nil {
		return
	}
	delete(t.surfaces, id)
	completeSurfaceWaiters(sp, ErrSurfaceClosed)
}

func (t *commitTracker) closeAll() {
	t.mu.Lock()
	t.closeAllLocked()
	t.mu.Unlock()
}

func (t *commitTracker) closeAllLocked() {
	t.stopped = true
	for _, sp := range t.surfaces {
		completeSurfaceWaiters(sp, ErrEngineStopped)
	}
	t.surfaces = nil
}

func completeSurfaceWaiters(sp *surfaceProgress, closeErr error) {
	for _, w := range sp.appliedWaiters {
		if w.seq <= sp.applied {
			w.complete(nil)
		} else {
			w.complete(closeErr)
		}
	}
	sp.appliedWaiters = nil
	for _, w := range sp.presentedWaiters {
		if w.seq <= sp.presented {
			w.complete(nil)
		} else {
			w.complete(closeErr)
		}
	}
	sp.presentedWaiters = nil
}

func (t *commitTracker) removeWaiter(sp *surfaceProgress, presented bool, target *seqWaiter) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	waiters := &sp.appliedWaiters
	if presented {
		waiters = &sp.presentedWaiters
	}
	for i, w := range *waiters {
		if w == target {
			last := len(*waiters) - 1
			(*waiters)[i] = (*waiters)[last]
			(*waiters)[last] = nil
			*waiters = (*waiters)[:last]
			return true
		}
	}
	return false
}

func wakeSeqWaiters(waiters []*seqWaiter, reached uint64) []*seqWaiter {
	kept := waiters[:0]
	for _, w := range waiters {
		if w.seq <= reached {
			w.complete(nil)
		} else {
			kept = append(kept, w)
		}
	}
	clear(waiters[len(kept):])
	return kept
}

func (t *commitTracker) wait(ctx context.Context, id uint32, presented bool, exited <-chan struct{}) error {
	t.mu.Lock()
	if t.stopped {
		t.mu.Unlock()
		return ErrEngineStopped
	}
	sp := t.surfaces[id]
	if sp == nil {
		t.mu.Unlock()
		return ErrSurfaceClosed
	}
	if presented && !sp.supportsPresented {
		t.mu.Unlock()
		return ErrBarrierUnsupported
	}
	if !presented && !sp.supportsApplied {
		t.mu.Unlock()
		return ErrBarrierUnsupported
	}
	target := sp.committed
	if target == 0 {
		t.mu.Unlock()
		return nil
	}
	cur := sp.applied
	if presented {
		cur = sp.presented
	}
	if cur >= target {
		t.mu.Unlock()
		return nil
	}
	w := &seqWaiter{seq: target, done: make(chan struct{})}
	if presented {
		sp.presentedWaiters = append(sp.presentedWaiters, w)
	} else {
		sp.appliedWaiters = append(sp.appliedWaiters, w)
	}
	t.mu.Unlock()

	select {
	case <-w.done:
		return w.err
	case <-ctx.Done():
		t.removeWaiter(sp, presented, w)
		return ctx.Err()
	case <-exited:
		if !t.removeWaiter(sp, presented, w) {
			<-w.done
			return w.err
		}
		return ErrEngineStopped
	}
}

// SurfaceID returns the surface ID associated with this Engine handle (0 for
// the root/app surface, or the opened surface's ID for handles returned by Attach).
func (e *Engine) SurfaceID() uint32 {
	if e == nil {
		return 0
	}
	return e.surface
}

// CommitSeq returns the latest commit sequence number handed to the platform
// for this Engine's surface (0 before its first commit or once retired). Safe
// to call from any goroutine, including inside Platform.Mount.
func (e *Engine) CommitSeq() uint64 {
	if e == nil || e.runner == nil {
		return 0
	}
	return e.commits.commitSeq(e.surface)
}

// SurfaceCommitSeq returns the latest commit sequence number handed to the
// platform for surfaceID (0 before its first commit or once retired).
func (e *Engine) SurfaceCommitSeq(surfaceID uint32) uint64 {
	if e == nil || e.runner == nil {
		return 0
	}
	return e.commits.commitSeq(surfaceID)
}

// MarkApplied reports that surfaceID's platform finished applying commit batches
// through seq to its native views. Older sequence numbers and acknowledgements
// for closed, detached, or unknown surfaces are ignored. Safe to call from any
// goroutine.
func (e *Engine) MarkApplied(surfaceID uint32, seq uint64) {
	if e == nil || e.runner == nil || seq == 0 {
		return
	}
	e.commits.markApplied(surfaceID, seq)
}

// MarkPresented reports that surfaceID's platform presented commit batches
// through seq on screen. Older sequence numbers and acknowledgements for
// closed, detached, or unknown surfaces are ignored. Safe to call from any
// goroutine.
func (e *Engine) MarkPresented(surfaceID uint32, seq uint64) {
	if e == nil || e.runner == nil || seq == 0 {
		return
	}
	e.commits.markPresented(surfaceID, seq)
}

// SyncContext waits until the engine has processed all messages queued before
// the call and handed the resulting MountBatch commits to each surface's
// Platform.Mount, or until ctx is cancelled or the engine stops.
//
// Like Sync, SyncContext is a delivery barrier only: it does not wait for an
// asynchronous platform to apply native views or present them on screen. Use
// WaitApplied or WaitPresented for native-apply or presentation confirmation.
// It must not be called from the engine goroutine.
func (e *Engine) SyncContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	done := make(chan struct{})
	if !e.push(message{synced: done}) {
		return ErrEngineStopped
	}
	select {
	case <-done:
		if e.isStopped() {
			return ErrEngineStopped
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-e.exited:
		return ErrEngineStopped
	}
}

// WaitApplied waits until everything queued before the call has committed
// (as SyncContext does) and surfaceID's platform has reported MarkApplied
// through that surface's latest commit sequence number.
//
// Returns nil once satisfied (including when surfaceID is live and no commit
// has been issued for it), ErrBarrierUnsupported if surfaceID's platform does
// not report applied progress, ctx.Err() if ctx ends first, ErrSurfaceClosed
// if surfaceID is not attached or closed, detached, or fault-isolated before
// reaching that sequence, or ErrEngineStopped if the engine exited first. It
// must not be called from the engine goroutine.
func (e *Engine) WaitApplied(ctx context.Context, surfaceID uint32) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := e.SyncContext(ctx); err != nil {
		return err
	}
	return e.commits.wait(ctx, surfaceID, false, e.exited)
}

// WaitPresented waits until everything queued before the call has committed
// (as SyncContext does) and surfaceID's platform has reported MarkPresented
// through that surface's latest commit sequence number.
//
// Returns nil once satisfied (including when surfaceID is live and no commit
// has been issued for it), ErrBarrierUnsupported if surfaceID's platform cannot
// observe on-screen presentation (such as Android, HarmonyOS, page-based mini
// programs, or watchOS), ctx.Err() if ctx ends first, ErrSurfaceClosed if
// surfaceID is not attached or closed, detached, or fault-isolated before
// reaching that sequence, or ErrEngineStopped if the engine exited first. It
// must not be called from the engine goroutine.
func (e *Engine) WaitPresented(ctx context.Context, surfaceID uint32) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := e.SyncContext(ctx); err != nil {
		return err
	}
	return e.commits.wait(ctx, surfaceID, true, e.exited)
}
