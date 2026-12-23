package plot

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Curve is how a Line or a Area connects its points, as
// gpui-base's Curve and d3's curve factories.
type Curve uint8

const (
	// CurveDefault is a mark's own: smooth for a Line and an Area, straight
	// for a RadialLine.
	CurveDefault Curve = iota
	// CurveNatural is a smooth curve through every point: cubic Béziers
	// through the neighbours' tangents.
	CurveNatural
	// CurveLinear is straight segments between points.
	CurveLinear
	// CurveStepAfter holds each value until the next point.
	CurveStepAfter
)

// or is c, or other for CurveDefault.
func (c Curve) or(other Curve) Curve {
	if c == CurveDefault {
		return other
	}
	return c
}

// controls are the control points of the cubic from points[i] to the next.
func controls(points []core.Point, i int) (x1, y1, x2, y2 float32) {
	n := len(points)
	p0, p1, p2, p3 := points[max(i-1, 0)], points[i], points[i+1], points[min(i+2, n-1)]
	return float32(p1.X + (p2.X-p0.X)/6), float32(p1.Y + (p2.Y-p0.Y)/6),
		float32(p2.X - (p3.X-p1.X)/6), float32(p2.Y - (p3.Y-p1.Y)/6)
}

// trace records the path through points, the current point being the
// first, as curve connects them.
func trace(d *core.Drawing, points []core.Point, curve Curve) {
	n := len(points)
	f := func(p core.Point) (float32, float32) { return float32(p.X), float32(p.Y) }
	switch curve {
	case CurveLinear:
		for _, q := range points[1:] {
			d.LineTo(f(q))
		}
	case CurveStepAfter:
		for i := 1; i < n; i++ {
			d.LineTo(float32(points[i].X), float32(points[i-1].Y))
			d.LineTo(f(points[i]))
		}
	default:
		// Each segment a cubic through its neighbours' tangents, the ends
		// their own neighbours.
		for i := range n - 1 {
			x1, y1, x2, y2 := controls(points, i)
			x, y := f(points[i+1])
			d.CubicTo(x1, y1, x2, y2, x, y)
		}
	}
}

// traceMoving records the path trace or, back, traceBack records through
// to, each point and control moving from its place along was (one for
// each) with t; as trace and traceBack without t.
func traceMoving(d *core.Drawing, was, to []core.Point, t core.AnimatedNode, curve Curve, back bool) {
	if t == nil {
		if back {
			traceBack(d, to, curve)
		} else {
			trace(d, to, curve)
		}
		return
	}
	n := len(to)
	at := func(i int) (num, num) {
		return lerpNum(t, float32(was[i].X), float32(to[i].X)), lerpNum(t, float32(was[i].Y), float32(to[i].Y))
	}
	control := func(i int) (x1, y1, x2, y2 num) {
		a1, b1, a2, b2 := controls(was, i)
		c1, d1, c2, d2 := controls(to, i)
		return lerpNum(t, a1, c1), lerpNum(t, b1, d1), lerpNum(t, a2, c2), lerpNum(t, b2, d2)
	}
	switch {
	case curve == CurveLinear && !back:
		for i := 1; i < n; i++ {
			x, y := at(i)
			lineTo(d, x, y)
		}
	case curve == CurveLinear:
		for i := n - 2; i >= 0; i-- {
			x, y := at(i)
			lineTo(d, x, y)
		}
	case curve == CurveStepAfter && !back:
		for i := 1; i < n; i++ {
			x, y := at(i)
			_, held := at(i - 1)
			lineTo(d, x, held)
			lineTo(d, x, y)
		}
	case curve == CurveStepAfter:
		for i := n - 1; i > 0; i-- {
			x, _ := at(i)
			px, py := at(i - 1)
			lineTo(d, x, py)
			lineTo(d, px, py)
		}
	case !back:
		for i := range n - 1 {
			x1, y1, x2, y2 := control(i)
			x, y := at(i + 1)
			cubicTo(d, x1, y1, x2, y2, x, y)
		}
	default:
		for i := n - 2; i >= 0; i-- {
			x1, y1, x2, y2 := control(i)
			x, y := at(i)
			cubicTo(d, x2, y2, x1, y1, x, y)
		}
	}
}

// startMoving moves the path to its first point, from was's with t.
func startMoving(d *core.Drawing, was, to []core.Point, t core.AnimatedNode, line bool) {
	x, y := constNum(float32(to[0].X)), constNum(float32(to[0].Y))
	if t != nil {
		x, y = lerpNum(t, float32(was[0].X), x.v), lerpNum(t, float32(was[0].Y), y.v)
	}
	if line {
		lineTo(d, x, y)
	} else {
		moveTo(d, x, y)
	}
}

// traceBack records the path trace records through points, the other way:
// from the last point, the current one, back to the first, so the bottom
// edge of a band follows the same curve as its top edge.
func traceBack(d *core.Drawing, points []core.Point, curve Curve) {
	n := len(points)
	f := func(p core.Point) (float32, float32) { return float32(p.X), float32(p.Y) }
	switch curve {
	case CurveLinear:
		for i := n - 2; i >= 0; i-- {
			d.LineTo(f(points[i]))
		}
	case CurveStepAfter:
		for i := n - 1; i > 0; i-- {
			d.LineTo(float32(points[i].X), float32(points[i-1].Y))
			d.LineTo(f(points[i-1]))
		}
	default:
		for i := n - 2; i >= 0; i-- {
			x1, y1, x2, y2 := controls(points, i)
			x, y := f(points[i])
			d.CubicTo(x2, y2, x1, y1, x, y)
		}
	}
}

// reach is how far what a mark traces through points goes past the top
// and bottom edges, height apart: a smooth curve swings past its highest
// and lowest points, never past its control points.
func reach(points []core.Point, curve Curve, height float32) float32 {
	var over float32
	take := func(y core.Points) { over = max(over, -float32(y), float32(y)-height) }
	for _, q := range points {
		take(q.Y)
	}
	if curve == CurveNatural {
		for i := range len(points) - 1 {
			_, y1, _, y2 := controls(points, i)
			take(core.Points(y1))
			take(core.Points(y2))
		}
	}
	return over
}

// seg is one recorded segment of a screen-resolution reduced edge.
type seg struct {
	cubic  bool
	c1, c2 core.Point
	to     core.Point
}

func (s seg) record(d *core.Drawing) {
	if s.cubic {
		d.CubicTo(float32(s.c1.X), float32(s.c1.Y), float32(s.c2.X), float32(s.c2.Y), float32(s.to.X), float32(s.to.Y))
		return
	}
	d.LineTo(float32(s.to.X), float32(s.to.Y))
}

func (s seg) recordBack(d *core.Drawing, from core.Point) {
	if s.cubic {
		d.CubicTo(float32(s.c2.X), float32(s.c2.Y), float32(s.c1.X), float32(s.c1.Y), float32(from.X), float32(from.Y))
		return
	}
	d.LineTo(float32(from.X), float32(from.Y))
}

// reducedEdge holds the decimated segments of a dense edge and its precomputed
// vertical extent (controls included) so reach() is O(1).
type reducedEdge struct {
	segs   []seg
	extent [2]float32 // [minY, maxY]
}

// edge is the path a Line strokes or an Area fills along, decimated to the
// screen's device pixel columns when dense and kept whole otherwise.
type edge struct {
	points  []core.Point
	curve   Curve
	reduced *reducedEdge
}

// lineEdges holds a series's top edge and optional band bottom edge.
type lineEdges struct {
	top    edge
	bottom edge
}

func (e edge) isEmpty() bool { return len(e.points) == 0 }

func (e edge) start() core.Point { return e.points[0] }

func (e edge) end() core.Point { return e.points[len(e.points)-1] }

func (e edge) trace(d *core.Drawing) {
	if e.reduced == nil {
		trace(d, e.points, e.curve)
		return
	}
	for _, s := range e.reduced.segs {
		s.record(d)
	}
}

func (e edge) traceBack(d *core.Drawing) {
	if e.reduced == nil {
		traceBack(d, e.points, e.curve)
		return
	}
	segs := e.reduced.segs
	for i, seg := range slices.Backward(segs) {
		from := e.points[0]
		if i > 0 {
			from = segs[i-1].to
		}
		seg.recordBack(d, from)
	}
}

func (e edge) reach(height float32) float32 {
	if e.reduced != nil {
		return max(float32(0), -e.reduced.extent[0], e.reduced.extent[1]-height)
	}
	return reach(e.points, e.curve, height)
}

func (e edge) yBounds() (lo, hi float32, ok bool) {
	if len(e.points) == 0 {
		return 0, 0, false
	}
	if e.reduced != nil {
		return e.reduced.extent[0], e.reduced.extent[1], true
	}
	lo, hi = float32(e.points[0].Y), float32(e.points[0].Y)
	for _, q := range e.points[1:] {
		y := float32(q.Y)
		lo, hi = min(lo, y), max(hi, y)
	}
	return lo, hi, true
}

type keptPoint struct {
	index  int
	joined bool
}

// reducePoints returns the subset of indices in points (and lows, when non-empty)
// that cover the same pixels at columns device columns per point, or nil when
// the series is sparse or not monotonic along x.
func reducePoints(points, lows []core.Point, columns float32) []keptPoint {
	n := len(points)
	if n < 3 || math.IsNaN(float64(columns)) || math.IsInf(float64(columns), 0) || columns <= 0 {
		return nil
	}
	col := func(q core.Point) float64 { return math.Floor(float64(q.X) * float64(columns)) }
	span := math.Abs(col(points[n-1])-col(points[0])) + 1
	capPerCol := 4
	if len(lows) > 0 {
		capPerCol = 6
	}
	if float64(n) <= span*float64(capPerCol) {
		return nil
	}
	rising := points[n-1].X >= points[0].X
	for i := 1; i < n; i++ {
		if rising {
			if points[i].X < points[i-1].X {
				return nil
			}
		} else {
			if points[i].X > points[i-1].X {
				return nil
			}
		}
	}
	est := min(int(span)*capPerCol, n)
	kept := make([]keptPoint, 0, est)
	for start := 0; start < n; {
		at := col(points[start])
		end := start
		for end+1 < n && col(points[end+1]) == at {
			end++
		}
		if end-start < capPerCol {
			for i := start; i <= end; i++ {
				kept = append(kept, keptPoint{index: i, joined: i > start})
			}
			start = end + 1
			continue
		}
		var picksBuf [6]int
		picks := picksBuf[:2]
		picks[0], picks[1] = start, end
		addExtremes := func(ys []core.Point) {
			if len(ys) == 0 {
				return
			}
			lo, hi := start, start
			for i := start + 1; i <= end; i++ {
				if ys[i].Y < ys[lo].Y {
					lo = i
				}
				if ys[i].Y > ys[hi].Y {
					hi = i
				}
			}
			picks = append(picks, lo, hi)
		}
		addExtremes(points)
		if len(lows) == n {
			addExtremes(lows)
		}
		slices.Sort(picks)
		last := -1
		for _, idx := range picks {
			if idx != last {
				kept = append(kept, keptPoint{index: idx, joined: last >= 0})
				last = idx
			}
		}
		start = end + 1
	}
	if len(kept)*4 >= n*3 {
		return nil
	}
	return kept
}

func buildReduced(points []core.Point, kept []keptPoint, curve Curve) *reducedEdge {
	segs := make([]seg, 0, len(kept)*2)
	n := len(points)
	for i := 1; i < len(kept); i++ {
		a, b, joined := kept[i-1].index, kept[i].index, kept[i].joined
		p1, p2 := points[a], points[b]
		switch {
		case curve == CurveLinear || (curve == CurveNatural && joined):
			segs = append(segs, seg{to: p2})
		case curve == CurveStepAfter:
			segs = append(segs, seg{to: core.Point{X: p2.X, Y: p1.Y}}, seg{to: p2})
		default:
			p0, p3 := points[max(a-1, 0)], points[min(b+1, n-1)]
			c1 := core.Point{X: p1.X + (p2.X-p0.X)/6, Y: p1.Y + (p2.Y-p0.Y)/6}
			c2 := core.Point{X: p2.X - (p3.X-p1.X)/6, Y: p2.Y - (p3.Y-p1.Y)/6}
			segs = append(segs, seg{cubic: true, c1: c1, c2: c2, to: p2})
		}
	}
	first := points[kept[0].index]
	minY, maxY := float32(first.Y), float32(first.Y)
	take := func(q core.Point) {
		y := float32(q.Y)
		minY, maxY = min(minY, y), max(maxY, y)
	}
	for _, s := range segs {
		if s.cubic {
			take(s.c1)
			take(s.c2)
		}
		take(s.to)
	}
	return &reducedEdge{segs: segs, extent: [2]float32{minY, maxY}}
}

func buildEdges(points, lows []core.Point, curve Curve, columns float32) lineEdges {
	kept := reducePoints(points, lows, columns)
	makeEdge := func(pts []core.Point) edge {
		e := edge{points: pts, curve: curve}
		if len(kept) > 0 && len(pts) > 0 {
			e.reduced = buildReduced(pts, kept, curve)
		}
		return e
	}
	return lineEdges{top: makeEdge(points), bottom: makeEdge(lows)}
}

// Line is a series of a Plot drawn as a line through its points, as
// gpui-base's Line: one point per row with a value, placed by the plot's
// scales, a smooth curve unless Curve says otherwise. It strokes with its
// paint style (Stroke, StrokeWidth, StrokeDash; inherited from the plot),
// the text color where none is set, or with Color its category's of the
// plot's ColorScale, and with Dot shows a view the app styles on every
// point. Its values make the y scale's domain when the plot has none, it
// has a hover dot when it or the plot styles one, and it draws in with the
// plot's appear.
type Line struct {
	// Y is what it draws, one value per row; the plot's Y without.
	Y func() []float64
	// X gives it rows of its own, placed along the plot's x axis by these
	// values on a linear scale and by index on a point scale; without it
	// Y is a column of the plot's rows.
	X func() []float64
	// Scale is the y scale its values go along.
	Scale ValueScale
	Curve Curve
	// Color is the category of each row, which the plot's ColorScale gives
	// a color: a line is one series, so its first row with one gives it.
	Color func() []string
	// Dot shows a view styled by DotStyle centered on every point.
	Dot          bool
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	// HoverDotStyle merges over the plot's DotStyle for its hover dot, and
	// HoverDotClass follows its DotClass; a DisplayNone shows none.
	HoverDotClass     string
	HoverDotStyle     core.Style
	HoverDotStyleFunc func() core.Style
	// Style is its paint: Stroke, StrokeWidth and StrokeDash.
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (l Line) Render(cx *core.Scope) core.Node {
	plot := plotOf(cx, "Line")
	l.Curve = l.Curve.or(CurveNatural)
	var series plotSeries
	var edges *core.Memo[lineEdges]
	if plot != nil {
		series = newSeries(cx, plot, l.X, l.Y, nil, l.Scale)
		series.join(cx, plot, func() (float64, bool) { return 0, false }, parts.Of(l.HoverDotClass, l.HoverDotStyle, l.HoverDotStyleFunc))
		edges = series.edges(cx, plot, l.Curve)
	}
	bleed := func() float32 {
		if plot == nil {
			return strokeRoom
		}
		e, height := series.drawn.Get(), float32(plot.size.Get().Height)
		if !e.moving {
			return bleedPast(edges.Get().top.reach(height), height)
		}
		return bleedPast(max(reach(e.top, l.Curve, height), reach(e.wasTop, l.Curve, height)), height)
	}
	children := []core.Node{markCanvas(plot, bleed, part{}, func(d *core.Drawing, plot *plotState, b float32) {
		d.StrokeFromView(paintOf(seriesColor(plot, l.Color), core.PaintCurrentColor)).LineWidthFromView().LineDashFromView()
		if plot == nil {
			return
		}
		e := series.drawn.Get()
		if len(e.top) == 0 {
			return
		}
		t := series.progress(e)
		plot.clip(d, b)
		d.BeginPath()
		if t == nil {
			top := edges.Get().top
			start := top.start()
			plot.traced(d, true, l.Scale, func() {
				d.MoveTo(float32(start.X), float32(start.Y))
				top.trace(d)
			})
		} else {
			plot.traced(d, true, l.Scale, func() {
				startMoving(d, e.wasTop, e.top, t, false)
				traceMoving(d, e.wasTop, e.top, t, l.Curve, false)
			})
		}
		d.Stroke()
	})}
	if l.Dot && plot != nil {
		children = append(children, core.Each(func() []int {
			n := len(series.drawn.Get().top)
			out := make([]int, n)
			for i := range out {
				out[i] = i
			}
			return out
		}, func(i int) int { return i }, func(cx *core.Scope, item func() int, _ func() int) core.Node {
			yTween := plot.yTweenOf(l.Scale)
			// Its point, while the scales' domains move: the dot moves with
			// them from where the layout puts it.
			x, y := core.NewAnimatedValue(cx, 0), core.NewAnimatedValue(cx, 0)
			// And with Motion.Update from where its row's point was, by
			// what is left of the move.
			dx, dy := core.NewAnimatedValue(cx, 0), core.NewAnimatedValue(cx, 0)
			cx.Effect(func() {
				moving := plot.xTween.moving.Get() || yTween.moving.Get()
				e := series.drawn.Get()
				i := item()
				if i >= len(e.top) {
					return
				}
				if moving {
					x.Set(float64(e.top[i].X))
					y.Set(float64(e.top[i].Y))
				}
				dx.Set(float64(e.wasTop[i].X - e.top[i].X))
				dy.Set(float64(e.wasTop[i].Y - e.top[i].Y))
			})
			left := series.moves.left()
			// The offset is on the new scale, so it stretches with the
			// domain shown.
			shiftX := core.Add(plot.xTween.moved(x), plot.xTween.stretched(core.Mul(dx, left)))
			shiftY := core.Add(yTween.moved(y), yTween.stretched(core.Mul(dy, left)))
			return core.View{
				Style: core.Style{Position: core.Absolute, Width: core.Pt(0), Height: core.Pt(0),
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Animated: &core.AnimatedStyle{TranslateX: shiftX, TranslateY: shiftY}},
				StyleFunc: func() core.Style {
					points := series.drawn.Get().top
					if i := item(); i < len(points) {
						return core.Style{Left: core.Pt(points[i].X), Top: core.Pt(points[i].Y)}
					}
					return core.Style{}
				},
				PointerEvents: core.PointerEventsNone,
				Children:      []core.Node{core.View{Class: l.DotClass, Style: l.DotStyle, StyleFunc: l.DotStyleFunc}},
			}
		}))
	}
	return markLayer(parts.Of(l.Class, l.Style, l.StyleFunc), l.TestID, children...)
}
