package driver

import (
	"iter"
	"math"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// softQuad shades a 2x2 quad of fragments in lockstep, as hardware does, so that a derivative or implicit-LOD texture sample can take differences across the quad (#4198, #4344). Lane i sits at column i&1 and row i>>1 of the quad. Each lane runs the fragment shader on a coroutine of its own that stops at every derivative or implicit-LOD sample; once every lane still running has stopped, the quad answers them all and lets them go on. A lane the triangle does not cover runs as a helper: its writes to storage are dropped and its outputs are not written.
//
// Only a draw whose program takes derivatives or needs implicit texture LOD shades quads, as the coroutines and the helper lanes cost time a fragment at a time does not.
type softQuad struct {
	lanes [4]softQuadLane
	// waiting marks the lanes stopped at a derivative or implicit-LOD sample, with the function and operand each stopped at, and res (or gradDX/gradDY for TextureSample) holds the answers they go on with.
	waiting [4]bool
	fn      [4]shaderir.BuiltinFunc
	arg     [4]irVal
	res     [4]irVal
	gradDX  [4][4]float32
	gradDY  [4][4]float32
}

// softQuadLane is one fragment invocation of a softQuad, with a copy of the draw's context whose locals, varyings and call stack are its own.
type softQuadLane struct {
	ctx         softDrawCtx
	quad        *softQuad
	index       int
	next        func() (struct{}, bool)
	stop        func()
	yield       func(struct{}) bool
	fragCoord   [4]float32
	frontFacing bool
	outs        [maxSoftColorAttachments][4]float32
	depth       float32
	discarded   bool
}

// isSoftDerivative reports whether fn is an explicit screen-space derivative.
func isSoftDerivative(fn shaderir.BuiltinFunc) bool {
	switch fn {
	case shaderir.Dfdx, shaderir.Dfdy, shaderir.Fwidth,
		shaderir.DfdxCoarse, shaderir.DfdyCoarse, shaderir.FwidthCoarse,
		shaderir.DfdxFine, shaderir.DfdyFine, shaderir.FwidthFine:
		return true
	}
	return false
}

// isSoftImplicitLOD reports whether fn computes an implicit mipmap LOD from 2x2 quad UV derivatives.
func isSoftImplicitLOD(fn shaderir.BuiltinFunc) bool {
	return fn == shaderir.TextureSample || fn == shaderir.TextureSampleBias
}

// readyQuad returns c's quad, making it and starting its lanes' coroutines on the draw's first quad.
func (c *softDrawCtx) readyQuad() *softQuad {
	if c.quad != nil {
		return c.quad
	}
	q := &softQuad{}
	for i := range q.lanes {
		l := &q.lanes[i]
		l.ctx = *c
		l.ctx.lane = l
		l.ctx.fragLocals = make([]irVal, len(c.fragLocals))
		l.ctx.interpVaryings = make([]irVal, len(c.interpVaryings))
		l.ctx.callStack = nil
		l.ctx.localStorage = nil
		l.quad = q
		l.index = i
		l.next, l.stop = iter.Pull(iter.Seq[struct{}](l.run))
	}
	c.quad = q
	return q
}

// stopQuad ends the coroutines of c's quad, if the draw made one, and drops it.
func (c *softDrawCtx) stopQuad() {
	if c.quad == nil {
		return
	}
	for i := range c.quad.lanes {
		c.quad.lanes[i].stop()
	}
	c.quad = nil
}

// run is the lane's coroutine: it shades a fragment each time the quad resumes it from the end of the last one.
func (l *softQuadLane) run(yield func(struct{}) bool) {
	l.yield = yield
	for {
		l.outs, l.depth, l.discarded = l.ctx.runFragment(l.fragCoord, l.ctx.interpVaryings, l.frontFacing)
		l.quad.waiting[l.index] = false
		if !yield(struct{}{}) {
			return
		}
	}
}

// derivative stops the lane at a derivative of v until the rest of its quad reaches one or finishes, and returns the answer.
func (l *softQuadLane) derivative(fn shaderir.BuiltinFunc, v irVal) irVal {
	q := l.quad
	q.fn[l.index], q.arg[l.index], q.waiting[l.index] = fn, v, true
	l.yield(struct{}{})
	return q.res[l.index]
}

// grad stops the lane at an implicit-LOD texture sample of coordinates v until the rest of its quad reaches one or finishes, and returns fine x and y differences across the quad.
func (l *softQuadLane) grad(v irVal) (dx, dy [4]float32) {
	q := l.quad
	q.fn[l.index], q.arg[l.index], q.waiting[l.index] = shaderir.TextureSample, v, true
	l.yield(struct{}{})
	return q.gradDX[l.index], q.gradDY[l.index]
}

// shade runs the quad's lanes, readied with their fragments, to their ends.
func (q *softQuad) shade() {
	q.waiting = [4]bool{}
	for i := range q.lanes {
		q.lanes[i].next()
	}
	for q.waiting != [4]bool{} {
		for i, w := range q.waiting {
			if !w {
				continue
			}
			if q.fn[i] == shaderir.TextureSample {
				row, col := i>>1, i&1
				q.gradDX[i] = q.diff(2*row, 2*row+1, 2*(1-row), 2*(1-row)+1)
				q.gradDY[i] = q.diff(col, col+2, 1-col, 1-col+2)
			} else {
				q.res[i] = q.derive(i)
			}
		}
		stopped := q.waiting
		for i, w := range stopped {
			if w {
				q.lanes[i].next()
			}
		}
	}
}

// derive answers lane i's derivative from the operands of the lanes stopped with it. A fine one differences lane i's own row or column; a coarse one, the quad's first row or column, as all its lanes do. When a lane of the pair has finished or was discarded, it takes the other row or column, and zero when neither pair is whole. Dfdx, Dfdy and Fwidth take the fine form, as Metal's do.
func (q *softQuad) derive(i int) irVal {
	fn, v := q.fn[i], q.arg[i]
	row, col := i>>1, i&1
	var dx, dy [4]float32
	switch fn {
	case shaderir.Dfdx, shaderir.DfdxFine, shaderir.Fwidth, shaderir.FwidthFine:
		dx = q.diff(2*row, 2*row+1, 2*(1-row), 2*(1-row)+1)
	case shaderir.DfdxCoarse, shaderir.FwidthCoarse:
		dx = q.diff(0, 1, 2, 3)
	}
	switch fn {
	case shaderir.Dfdy, shaderir.DfdyFine, shaderir.Fwidth, shaderir.FwidthFine:
		dy = q.diff(col, col+2, 1-col, 1-col+2)
	case shaderir.DfdyCoarse, shaderir.FwidthCoarse:
		dy = q.diff(0, 2, 1, 3)
	}
	out := irVal{typ: v.typ}
	for k := range min(max(v.typ.VectorElementCount(), 1), 4) {
		switch fn {
		case shaderir.Dfdx, shaderir.DfdxFine, shaderir.DfdxCoarse:
			out.f[k] = dx[k]
		case shaderir.Dfdy, shaderir.DfdyFine, shaderir.DfdyCoarse:
			out.f[k] = dy[k]
		default:
			out.f[k] = float32(math.Abs(float64(dx[k]))) + float32(math.Abs(float64(dy[k])))
		}
	}
	return out
}

// diff returns lane b's operand less lane a's when both are stopped at a derivative, else lane d's less lane c's, else zero.
func (q *softQuad) diff(a, b, c, d int) [4]float32 {
	if !q.waiting[a] || !q.waiting[b] {
		a, b = c, d
		if !q.waiting[a] || !q.waiting[b] {
			return [4]float32{}
		}
	}
	var out [4]float32
	for k := range out {
		out[k] = q.arg[b].f[k] - q.arg[a].f[k]
	}
	return out
}

// helper reports whether vm runs a helper lane, whose writes to memory are dropped.
func (vm *irVM) helper() bool {
	return vm.ctx != nil && vm.ctx.helper
}
