package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// d3dProgramEntry tracks one compiled Direct3D shader program shared by active
// shader views and effects. refs counts the shaderViews currently bound to
// program; once refs reaches zero, its COM resources are released and the entry
// is removed from the pool.
type d3dProgramEntry[R any] struct {
	program    *driver.ShaderProgram
	refs       int
	compiled   bool
	failed     bool
	generation uint64
	res        R
}

// d3dProgramPool manages reference-counted compiled Direct3D shader programs
// across all shader views and effects on the main thread.
type d3dProgramPool[R any] struct {
	entries map[*driver.ShaderProgram]*d3dProgramEntry[R]
	release func(*R)
}

// bind transitions a view from prev to prog, acquiring prog before releasing
// prev so re-binding the same program is a no-op and never drops its compiled
// resources transiently.
func (p *d3dProgramPool[R]) bind(prev *d3dProgramEntry[R], prog *driver.ShaderProgram) *d3dProgramEntry[R] {
	if prev != nil && prev.program == prog {
		return prev
	}
	if prog == nil {
		p.unbind(prev)
		return nil
	}
	if p.entries == nil {
		p.entries = map[*driver.ShaderProgram]*d3dProgramEntry[R]{}
	}
	next := p.entries[prog]
	if next == nil {
		next = &d3dProgramEntry[R]{program: prog}
		p.entries[prog] = next
	}
	next.refs++
	p.unbind(prev)
	return next
}

// unbind releases one view's reference to e, freeing its GPU resources and
// removing it from the pool once no view draws it.
func (p *d3dProgramPool[R]) unbind(e *d3dProgramEntry[R]) {
	if e == nil {
		return
	}
	if e.refs > 0 {
		e.refs--
	}
	if e.refs == 0 {
		if p.release != nil {
			p.release(&e.res)
		}
		e.compiled, e.failed, e.generation = false, false, 0
		if p.entries[e.program] == e {
			delete(p.entries, e.program)
		}
	}
}

// ensure returns e's compiled resources for generation, compiling them lazily
// on first draw or after a device-generation change.
func (p *d3dProgramPool[R]) ensure(
	e *d3dProgramEntry[R],
	generation uint64,
	compile func(*driver.ShaderProgram) (R, bool),
) (*R, bool) {
	if e == nil || e.program == nil {
		return nil, false
	}
	if e.generation == generation && (e.compiled || e.failed) {
		if e.failed {
			return nil, false
		}
		return &e.res, true
	}
	if p.release != nil {
		p.release(&e.res)
	}
	e.compiled, e.failed, e.generation = false, true, generation
	res, ok := compile(e.program)
	if !ok {
		if p.release != nil {
			p.release(&res)
		}
		return nil, false
	}
	e.res = res
	e.compiled = true
	e.failed = false
	return &e.res, true
}

// releaseResources frees all device-bound GPU resources in the pool (for
// example on Direct3D device loss or main-gfx teardown) while keeping active
// view references so surviving views recompile cleanly on the next device.
func (p *d3dProgramPool[R]) releaseResources() {
	for prog, e := range p.entries {
		if p.release != nil {
			p.release(&e.res)
		}
		e.compiled, e.failed, e.generation = false, false, 0
		if e.refs <= 0 {
			delete(p.entries, prog)
		}
	}
}

func (p *d3dProgramPool[R]) len() int { return len(p.entries) }

func (p *d3dProgramPool[R]) refsOf(prog *driver.ShaderProgram) int {
	if e := p.entries[prog]; e != nil {
		return e.refs
	}
	return 0
}

func (p *d3dProgramPool[R]) compiledCount() int {
	n := 0
	for _, e := range p.entries {
		if e.compiled {
			n++
		}
	}
	return n
}
