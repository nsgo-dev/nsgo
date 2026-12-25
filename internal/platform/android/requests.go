//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

// processRequests are the waits of one kind of request for the runtime's replies, by ID. Such a request belongs to no view, so it goes through the last surface to connect.
type processRequests[T any] struct {
	surface atomic.Pointer[surface]
	mu      sync.Mutex
	next    uint32
	waiting map[uint32]chan T
}

// errRuntimeLacks is ask's error before a runtime connects or for one that did not negotiate the request's feature.
var errRuntimeLacks = errors.New("the Android runtime does not take this request")

// ask sends a request of the extended kind ext, its ID and then the payload body writes, to a runtime that negotiated feature, and waits for its reply or ctx.
func (p *processRequests[T]) ask(ctx context.Context, feature uint64, ext byte, body func(*writer)) (T, error) {
	var zero T
	s := p.surface.Load()
	if s == nil || s.protocolFeatures.Load()&feature == 0 {
		return zero, errRuntimeLacks
	}
	reply := make(chan T, 1)
	p.mu.Lock()
	p.next++
	id := p.next
	if p.waiting == nil {
		p.waiting = map[uint32]chan T{}
	}
	p.waiting[id] = reply
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.waiting, id)
		p.mu.Unlock()
	}()
	if err := s.sendExtended(ext, func(w *writer) {
		w.u32(id)
		body(w)
	}); err != nil {
		return zero, err
	}
	select {
	case r := <-reply:
		return r, nil
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

// deliver hands the reply to request id to its wait, and drops one whose request gave up.
func (p *processRequests[T]) deliver(id uint32, r T) {
	p.mu.Lock()
	reply := p.waiting[id]
	delete(p.waiting, id)
	p.mu.Unlock()
	if reply != nil {
		reply <- r
	}
}
