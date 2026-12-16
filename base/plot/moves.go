package plot

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// pose is what a mark's moves go between: its shape as the app gives it.
type pose[P any] interface {
	// lerp is the pose drawn t of the way from this one to to.
	lerp(to P, t float32) P
	same(other P) bool
}

// moveState is the pose a mark moves to and, while a move runs, the one it
// moves from.
type moveState[P any] struct {
	to, from    P
	has, moving bool
}

// moves is a mark's moves from one pose to the next with Motion.Update, as
// d3's transitions of a mark's attributes: the pose it draws, the one it
// moves from while a move runs, and how far that has gone, on the
// platform's frame clock. A change while a move runs moves on from where
// the mark is drawn then: the move stops, the platform tells how far it
// had gone, and the next one starts from the pose drawn there. The changes
// of one batch make one move in the same flush as the scales, and a pose
// laid out in points for a new size shows at once.
type moves[P pose[P]] struct {
	cx       *core.Scope
	shown    *core.Signal[moveState[P]]
	progress *core.AnimatedValue
}

// newMoves follows what read returns, moving to each new pose. sized says
// its poses are laid out for the plot's size, so a new size moves nothing.
func newMoves[P pose[P]](cx *core.Scope, plot *plotState, sized bool, read func() (P, bool)) *moves[P] {
	return watchMoves(cx, plot, sized, nil, read)
}

// newValueMoves follows a valuePose, showing an unmatched pose at once so
// an unkeyed row-count change does not start an empty move.
func newValueMoves(cx *core.Scope, plot *plotState, read func() (valuePose, bool)) *moves[valuePose] {
	return watchMoves(cx, plot, false, valuePose.unmatched, read)
}

// watchMoves applies a batch's pose in the same flush as the scales. A
// distinct target owns its animation and any pending progress read, so an
// equal pose leaves both alone and a newer one cancels both.
func watchMoves[P pose[P]](cx *core.Scope, plot *plotState, sized bool, jump func(P, P) bool, read func() (P, bool)) *moves[P] {
	m := &moves[P]{cx: cx, shown: core.NewSignalFunc(cx, moveState[P]{}, nil), progress: core.NewAnimatedValue(cx, 1)}
	type target struct {
		to   P
		has  bool
		size core.Size
	}
	var lastSize core.Size
	core.WatchFunc(cx, func() target {
		to, ok := read()
		next := target{to: to, has: ok}
		if sized {
			next.size = plot.size.Get()
		}
		return next
	}, func(a, b target) bool {
		return a.has == b.has && (!a.has || a.size == b.size && a.to.same(b.to))
	}, func(next target) {
		now := m.shown.GetUntracked()
		resized := lastSize != next.size
		lastSize = next.size
		if !next.has {
			if now.has {
				m.shown.Set(moveState[P]{})
			}
			if now.moving {
				m.progress.Set(1)
			}
			return
		}
		to := next.to
		timing := plot.updateTiming()
		if !now.has || timing == nil || resized || jump != nil && jump(now.to, to) {
			m.shown.Set(moveState[P]{to: to, has: true})
			if now.moving {
				m.progress.Set(1)
			}
			return
		}
		if !now.moving {
			m.run(now.to, to, *timing)
			return
		}
		// The previous watch scope stopped the run at its displayed pose.
		m.progress.Read(cx, func(t float64) {
			m.run(now.from.lerp(now.to, float32(t)), to, *timing)
		})
	})
	return m
}

func (m *moves[P]) run(from, to P, timing core.TimingConfig) {
	m.shown.Set(moveState[P]{to: to, from: from, has: true, moving: true})
	m.progress.Set(0)
	// Stopped by a newer change: that one ends it.
	m.cx.StartAnimation(core.Timing(m.progress, 1, timing), func(finished bool) {
		if finished {
			m.shown.Update(func(s moveState[P]) moveState[P] {
				s.moving = false
				return s
			})
		}
	})
}

// between is a place moving from from to to with the move that runs.
func (m *moves[P]) between(from, to float32) num { return lerpNum(m.progress, from, to) }

// now is what it draws.
func (m *moves[P]) now() moveState[P] { return m.shown.Get() }

// left is how much of the move that runs is left, 0 at rest.
func (m *moves[P]) left() core.AnimatedNode {
	return core.Sub(core.Constant(1), m.progress)
}

// valuePose is the values a mark places along its scales, a few per row in
// the plot's units, what Motion.Update moves between, so that a new size
// moves nothing and a new domain moves the mark with the scales. Rows are
// matched by key where keys holds one per row (a row's x on a linear
// scale), else by index; NaN is no value.
type valuePose struct {
	keys []float64
	rows [][]float64
}

func (p valuePose) same(o valuePose) bool {
	if len(p.rows) != len(o.rows) || len(p.keys) != len(o.keys) {
		return false
	}
	eq := func(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }
	for i, k := range p.keys {
		if !eq(k, o.keys[i]) {
			return false
		}
	}
	for i, r := range p.rows {
		if len(r) != len(o.rows[i]) {
			return false
		}
		for j, v := range r {
			if !eq(v, o.rows[i][j]) {
				return false
			}
		}
	}
	return true
}

// unmatched reports whether no rows of p can match to's rows: unkeyed poses
// with different row counts, or a switch between keyed and unkeyed rows.
func (p valuePose) unmatched(to valuePose) bool {
	if p.keys == nil && to.keys == nil {
		return len(p.rows) != len(to.rows)
	}
	return p.keys == nil || to.keys == nil
}

// match is the row of p that row of to moves from, -1 for none: the row
// of its key, or of its index where rows have no keys and as many rows.
func (p valuePose) match(to valuePose) func(row int) int {
	if p.unmatched(to) {
		return func(int) int { return -1 }
	}
	if to.keys == nil {
		return func(row int) int { return row }
	}
	at := make(map[float64]int, len(p.keys))
	for i, k := range p.keys {
		if !math.IsNaN(k) {
			at[k] = i
		}
	}
	return func(row int) int {
		if row < len(to.keys) {
			if i, ok := at[to.keys[row]]; ok {
				return i
			}
		}
		return -1
	}
}

func (p valuePose) lerp(to valuePose, t float32) valuePose {
	from := p.match(to)
	f := float64(t)
	out := valuePose{keys: to.keys, rows: make([][]float64, len(to.rows))}
	for row, r := range to.rows {
		values := slices.Clone(r)
		if i := from(row); i >= 0 && len(p.rows[i]) == len(r) {
			for j, b := range r {
				if a := p.rows[i][j]; isFinite(a) && isFinite(b) {
					values[j] = a + (b-a)*f
				}
			}
		}
		out.rows[row] = values
	}
	return out
}
