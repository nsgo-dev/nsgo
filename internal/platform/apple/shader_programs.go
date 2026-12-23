package apple

import (
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// metalPipelineEntry tracks one compiled Metal shader program shared by active
// ShaderLayer views and effects for a single Metal device generation.
//
// Ownership and synchronization:
//   - All mutations and handle reads go through metalPipelinePool under its
//     mutex so async compile completions, Metal device rotations, and
//     main-thread view updates stay race-free.
//   - Callers always release returned GPU handles outside the lock.
type metalPipelineEntry[H comparable, L comparable] struct {
	program  *driver.ShaderProgram
	gen      uint64
	handle   H
	ready    bool
	released bool
	refs     int
	waiting  []L

	offsets  []int
	types    []shaderir.BasicType
	size     int
	textures int
}

// metalPipelinePool manages reference-counted compiled Metal shader pipelines.
type metalPipelinePool[H comparable, L comparable] struct {
	mu      sync.Mutex
	entries map[*driver.ShaderProgram]*metalPipelineEntry[H, L]
}

// swap transitions layer from old to prog on Metal device generation gen.
// It returns the newly acquired entry, whether the caller must kick off an
// async compilation for next, and any released GPU handle from old when old's
// reference count dropped to zero.
func (p *metalPipelinePool[H, L]) swap(
	old *metalPipelineEntry[H, L],
	prog *driver.ShaderProgram,
	gen uint64,
	layer L,
	initMeta func(*metalPipelineEntry[H, L]),
) (next *metalPipelineEntry[H, L], startCompile bool, drop H, hasDrop bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if prog != nil && old != nil && old.program == prog && old.gen == gen && !old.released {
		return old, false, drop, false
	}

	if prog != nil {
		cur := p.entries[prog]
		if cur != nil && cur.gen == gen && !cur.released {
			cur.refs++
			if !cur.ready && !slices.Contains(cur.waiting, layer) {
				cur.waiting = append(cur.waiting, layer)
			}
			next = cur
		} else {
			e := &metalPipelineEntry[H, L]{
				program: prog,
				gen:     gen,
				refs:    1,
				waiting: []L{layer},
			}
			if initMeta != nil {
				initMeta(e)
			}
			if p.entries == nil {
				p.entries = map[*driver.ShaderProgram]*metalPipelineEntry[H, L]{}
			}
			p.entries[prog] = e
			next = e
			startCompile = true
		}
	}

	if old != nil {
		drop, hasDrop = p.releaseLocked(old, layer)
	}
	return next, startCompile, drop, hasDrop
}

// release detaches layer from e and returns e's handle to be released once e
// has no remaining references.
func (p *metalPipelinePool[H, L]) release(e *metalPipelineEntry[H, L], layer L) (drop H, hasDrop bool) {
	if e == nil {
		return drop, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.releaseLocked(e, layer)
}

func (p *metalPipelinePool[H, L]) releaseLocked(e *metalPipelineEntry[H, L], layer L) (drop H, hasDrop bool) {
	for i, w := range e.waiting {
		if w == layer {
			e.waiting = append(e.waiting[:i], e.waiting[i+1:]...)
			break
		}
	}
	if e.refs > 0 {
		e.refs--
	}
	if e.refs == 0 && !e.released {
		e.released = true
		e.waiting = nil
		if p.entries[e.program] == e {
			delete(p.entries, e.program)
		}
		var zero H
		if e.handle != zero {
			drop = e.handle
			e.handle = zero
			hasDrop = true
		}
	}
	return drop, hasDrop
}

// complete installs handle into e after async compilation finishes.
// If e was already released while compiling, complete does not retain handle
// and returns it in drop so the caller releases it immediately.
func (p *metalPipelinePool[H, L]) complete(e *metalPipelineEntry[H, L], handle H, compiledGen uint64) (waiting []L, drop H, hasDrop bool) {
	if e == nil {
		var zero H
		return nil, handle, handle != zero
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	var zero H
	if e.released {
		return nil, handle, handle != zero
	}
	if compiledGen != 0 {
		e.gen = compiledGen
	}
	e.handle = handle
	e.ready = true
	waiting = e.waiting
	e.waiting = nil
	return waiting, zero, false
}

// invalidate detaches cached entries from earlier Metal device generations so
// subsequent views compile for gen. Existing views holding old entries keep
// their references until they swap or release, avoiding premature handle frees.
func (p *metalPipelinePool[H, L]) invalidate(gen uint64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for prog, e := range p.entries {
		if e.gen != gen {
			delete(p.entries, prog)
		}
	}
}

// state returns e's compiled handle, or the zero handle while compiling, after
// compilation failed, or after release.
func (p *metalPipelinePool[H, L]) state(e *metalPipelineEntry[H, L]) H {
	var zero H
	if e == nil {
		return zero
	}
	p.mu.Lock()
	h := e.handle
	p.mu.Unlock()
	return h
}

func (p *metalPipelinePool[H, L]) len() int {
	p.mu.Lock()
	n := len(p.entries)
	p.mu.Unlock()
	return n
}

func (p *metalPipelinePool[H, L]) refsOf(prog *driver.ShaderProgram) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e := p.entries[prog]; e != nil {
		return e.refs
	}
	return 0
}
