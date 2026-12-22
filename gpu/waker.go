package gpu

import "sync/atomic"

type wakerState struct {
	gen    atomic.Uint64
	closed atomic.Bool
	dirty  atomic.Bool
	posted atomic.Bool
	post   func(func())
	onWake func()
}

// Waker schedules a single frame on a gpu.View from any goroutine without
// keeping the view's display loop continuously running at 60/120 Hz.
//
// Obtain a Waker from Device.Waker(). Multiple Wake calls before the next
// frame coalesce into one engine wake-up and one OnFrame pass. A Waker
// holds no reference to the Device or its GPU resources and becomes a no-op
// once the device is lost, replaced, or its view unmounts.
type Waker struct {
	state *wakerState
	gen   uint64
}

// Wake schedules a frame for the owning GPU view. Safe to call concurrently
// from any goroutine; a no-op on a nil, detached, or stale Waker.
func (w *Waker) Wake() {
	if w == nil || w.state == nil {
		return
	}
	s := w.state
	if s.closed.Load() || s.gen.Load() != w.gen {
		return
	}
	s.dirty.Store(true)
	if s.posted.CompareAndSwap(false, true) {
		if s.closed.Load() || s.gen.Load() != w.gen || s.post == nil {
			s.posted.Store(false)
			return
		}
		s.post(s.onWake)
	}
}
