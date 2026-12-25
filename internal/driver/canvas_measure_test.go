package driver

import (
	"math"
	"slices"
	"testing"
)

func within(a, b, tol float32) bool { return math.Abs(float64(a-b)) <= float64(tol) }

func checkPoint(t *testing.T, p *Path, l, x, y float32) {
	t.Helper()
	if gx, gy := p.PointAt(l); !within(gx, x, 1e-3) || !within(gy, y, 1e-3) {
		t.Errorf("PointAt(%v) = (%v, %v), want (%v, %v)", l, gx, gy, x, y)
	}
}

func checkTangent(t *testing.T, p *Path, l, dx, dy float32) {
	t.Helper()
	if gx, gy := p.TangentAt(l); !within(gx, dx, 1e-3) || !within(gy, dy, 1e-3) {
		t.Errorf("TangentAt(%v) = (%v, %v), want (%v, %v)", l, gx, gy, dx, dy)
	}
}

func TestPathLengthLine(t *testing.T) {
	p := (&Path{}).MoveTo(0, 0).LineTo(3, 4)
	if got := p.Length(); got != 5 {
		t.Errorf("Length = %v, want 5", got)
	}
	checkPoint(t, p, 2.5, 1.5, 2)
	checkPoint(t, p, -1, 0, 0)
	checkPoint(t, p, 10, 3, 4)
	checkTangent(t, p, 1, 0.6, 0.8)
}

func TestPathLengthRect(t *testing.T) {
	p := (&Path{}).Rect(10, 20, 30, 40)
	if got := p.Length(); got != 140 {
		t.Errorf("Length = %v, want 140", got)
	}
	checkPoint(t, p, 30, 40, 20)
	checkPoint(t, p, 50, 40, 40)
	checkPoint(t, p, 135, 10, 25)
	checkTangent(t, p, 50, 0, 1)
	checkTangent(t, p, 80, -1, 0)
	checkTangent(t, p, 120, 0, -1)
}

func TestPathLengthCircle(t *testing.T) {
	const r = 10
	for name, p := range map[string]*Path{
		"Arc":     (&Path{}).Arc(0, 0, r, 0, 2*math.Pi, false),
		"Ellipse": (&Path{}).Ellipse(0, 0, r, r),
		"SVG":     MustParsePath("M 10 0 A 10 10 0 1 1 -10 0 A 10 10 0 1 1 10 0 Z"),
	} {
		t.Run(name, func(t *testing.T) {
			if got, want := p.Length(), float32(2*math.Pi*r); !within(got, want, want*2e-4) {
				t.Errorf("Length = %v, want 2πr = %v", got, want)
			}
			quarter := float32(math.Pi * r / 2)
			if x, y := p.PointAt(quarter); !within(x, 0, 0.01) || !within(y, r, 0.01) {
				t.Errorf("PointAt(quarter) = (%v, %v), want (0, %v)", x, y, r)
			}
			checkTangent(t, p, quarter, -1, 0)
			for i := range 16 {
				l := p.Length() * float32(i) / 16
				x, y := p.PointAt(l)
				if d := math.Hypot(float64(x), float64(y)); math.Abs(d-r) > 3e-3 {
					t.Errorf("PointAt(%v) = (%v, %v), %v from the center", l, x, y, d)
				}
				// Along a circle the tangent is perpendicular to the radius.
				dx, dy := p.TangentAt(l)
				if dot := float64(x*dx + y*dy); math.Abs(dot) > 0.01 {
					t.Errorf("TangentAt(%v) = (%v, %v), not perpendicular to the radius", l, dx, dy)
				}
			}
		})
	}
}

// polylineLength measures a cubic as the sum of many chords.
func polylineLength(p0, p1, p2, p3 cpoint) float64 {
	pc := measurePiece{deg: 3, p: [4]cpoint{p0, p1, p2, p3}}
	var l float64
	prev := p0
	const n = 200000
	for i := 1; i <= n; i++ {
		q := pc.point(float64(i) / n)
		l += math.Hypot(q.x-prev.x, q.y-prev.y)
		prev = q
	}
	return l
}

func TestPathLengthCubic(t *testing.T) {
	// A straight cubic with uneven controls: its length is its chord,
	// and the point at a length is not at the same parameter.
	line := (&Path{}).MoveTo(0, 0).CubicTo(0, 0, 0, 0, 30, 0)
	if got := line.Length(); !within(got, 30, 1e-4) {
		t.Errorf("straight cubic Length = %v, want 30", got)
	}
	for _, l := range []float32{0, 3, 10, 15, 27, 30} {
		checkPoint(t, line, l, l, 0)
		checkTangent(t, line, l, 1, 0)
	}

	p := (&Path{}).MoveTo(10, 80).CubicTo(40, 10, 65, 10, 95, 80)
	want := polylineLength(cpoint{10, 80}, cpoint{40, 10}, cpoint{65, 10}, cpoint{95, 80})
	if got := p.Length(); !within(got, float32(want), 1e-3) {
		t.Errorf("Length = %v, want %v", got, want)
	}
	// The curve is symmetric about x = 52.5, so its middle is there.
	half := p.Length() / 2
	checkPoint(t, p, half, 52.5, 27.5)
	checkTangent(t, p, half, 1, 0)

	// A quadratic measures as the cubic it raises to.
	q := (&Path{}).MoveTo(0, 0).QuadTo(50, 100, 100, 0)
	c := (&Path{}).MoveTo(0, 0).CubicTo(100.0/3, 200.0/3, 200.0/3, 200.0/3, 100, 0)
	if a, b := q.Length(), c.Length(); !within(a, b, 1e-3) {
		t.Errorf("quadratic Length = %v, cubic %v", a, b)
	}
	for _, l := range []float32{20, 70, 140} {
		qx, qy := q.PointAt(l)
		cx, cy := c.PointAt(l)
		if !within(qx, cx, 1e-3) || !within(qy, cy, 1e-3) {
			t.Errorf("PointAt(%v): quadratic (%v, %v), cubic (%v, %v)", l, qx, qy, cx, cy)
		}
	}
}

func TestPathLengthEmpty(t *testing.T) {
	var nilPath *Path
	if nilPath.Length() != 0 || (&Path{}).Length() != 0 {
		t.Error("an empty path has a length")
	}
	p := (&Path{}).MoveTo(4, 5)
	checkPoint(t, p, 3, 4, 5)
	checkTangent(t, p, 3, 0, 0)
	if n := len(slices.Collect(p.Trim(0, 1).Segments())); n != 0 {
		t.Errorf("Trim of a lone move has %d segments", n)
	}
}

func TestPathLengthGrows(t *testing.T) {
	p := (&Path{}).MoveTo(0, 0).LineTo(10, 0)
	if p.Length() != 10 {
		t.Fatalf("Length = %v", p.Length())
	}
	p.LineTo(10, 10)
	if p.Length() != 20 {
		t.Errorf("Length after LineTo = %v, want 20", p.Length())
	}
}

func TestPathSegments(t *testing.T) {
	p := (&Path{}).Rect(0, 0, 10, 20).QuadTo(1, 2, 3, 4).ClosePath().LineTo(5, 6)
	got := slices.Collect(p.Segments())
	want := []PathSegment{
		{Kind: PathMoveTo},
		{Kind: PathLineTo, X: 10},
		{Kind: PathLineTo, X: 10, Y: 20},
		{Kind: PathLineTo, Y: 20},
		{Kind: PathClose},
		{Kind: PathMoveTo},
		{Kind: PathQuadTo, X1: 1, Y1: 2, X: 3, Y: 4},
		{Kind: PathClose},
		{Kind: PathMoveTo},
		{Kind: PathLineTo, X: 5, Y: 6},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Segments = %v, want %v", got, want)
	}

	// Without a current point a curve starts at its first control.
	got = slices.Collect((&Path{}).CubicTo(1, 2, 3, 4, 5, 6).Segments())
	want = []PathSegment{{Kind: PathMoveTo, X: 1, Y: 2}, {Kind: PathCubicTo, X1: 1, Y1: 2, X2: 3, Y2: 4, X: 5, Y: 6}}
	if !slices.Equal(got, want) {
		t.Errorf("Segments = %v, want %v", got, want)
	}

	// Arcs, ellipses and rounded rectangles become lines and cubics.
	shapes := (&Path{}).Arc(50, 50, 10, 0, math.Pi, false).Ellipse(0, 0, 5, 8).RoundRect(0, 0, 40, 30, 6).
		EllipseArc(10, 10, 4, 2, 0.3, 0, 2, true)
	for s := range shapes.Segments() {
		if s.Kind == PathQuadTo {
			t.Errorf("shape gave %v", s)
		}
	}
}

// rebuild makes a path of p's segments.
func rebuild(p *Path) *Path {
	q := &Path{}
	for s := range p.Segments() {
		q.segment(s)
	}
	return q
}

func TestPathSegmentsRebuild(t *testing.T) {
	p := MustParsePath("M 10 10 h 20 q 10 0 10 10 c 0 10 -20 20 -30 10 z l 5 5 a 8 4 30 0 1 10 0")
	p.Ellipse(60, 60, 10, 6).RoundRectCorners(5, 50, 30, 20, 2, 4, 6, 8).Arc(80, 20, 6, 1, 4, true)
	q := rebuild(p)
	if a, b := slices.Collect(p.Segments()), slices.Collect(q.Segments()); !slices.Equal(a, b) {
		t.Errorf("rebuilt segments differ:\n%v\n%v", a, b)
	}
	if p.Length() != q.Length() {
		t.Errorf("rebuilt Length = %v, want %v", q.Length(), p.Length())
	}
}

func TestPathTrim(t *testing.T) {
	line := (&Path{}).MoveTo(0, 0).LineTo(10, 0).LineTo(10, 10)
	got := slices.Collect(line.Trim(5, 15).Segments())
	want := []PathSegment{{Kind: PathMoveTo, X: 5}, {Kind: PathLineTo, X: 10}, {Kind: PathLineTo, X: 10, Y: 5}}
	if !slices.Equal(got, want) {
		t.Errorf("Trim(5, 15) = %v, want %v", got, want)
	}
	if n := len(slices.Collect(line.Trim(7, 7).Segments())); n != 0 {
		t.Errorf("Trim(7, 7) has %d segments", n)
	}

	// Trimmed whole, a path keeps its segments, its closes included.
	rect := (&Path{}).Rect(10, 20, 30, 40)
	if a, b := slices.Collect(rect.Trim(0, rect.Length()).Segments()), slices.Collect(rect.Segments()); !slices.Equal(a, b[:len(b)-1]) {
		t.Errorf("Trim(0, Length) = %v, want %v", a, b)
	}

	// Past its start a closed path's part wraps as one stroke.
	got = slices.Collect(rect.Trim(130, 20).Segments())
	want = []PathSegment{
		{Kind: PathMoveTo, X: 10, Y: 30}, {Kind: PathLineTo, X: 10, Y: 20}, {Kind: PathLineTo, X: 30, Y: 20},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Trim(130, 20) = %v, want %v", got, want)
	}

	// Each subpath keeps a move of its own.
	two := (&Path{}).MoveTo(0, 0).LineTo(10, 0).MoveTo(0, 10).LineTo(10, 10)
	got = slices.Collect(two.Trim(5, 15).Segments())
	want = []PathSegment{
		{Kind: PathMoveTo, X: 5}, {Kind: PathLineTo, X: 10},
		{Kind: PathMoveTo, Y: 10}, {Kind: PathLineTo, X: 5, Y: 10},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Trim(5, 15) = %v, want %v", got, want)
	}
	// Wrapping over open subpaths starts the start's part afresh.
	if n := len(slices.Collect(two.Trim(15, 5).Segments())); n != 4 {
		t.Errorf("Trim(15, 5) has %d segments, want 4", n)
	}
}

func TestPathTrimCurves(t *testing.T) {
	p := (&Path{}).MoveTo(10, 80).CubicTo(40, 10, 65, 10, 95, 80).QuadTo(120, 120, 150, 60).Arc(150, 30, 30, math.Pi/2, 0, true)
	total := p.Length()
	for _, r := range [][2]float32{{0, total}, {13, 40}, {50, 160}, {total / 3, total * 2 / 3}, {170, total}} {
		q := p.Trim(r[0], r[1])
		if got := q.Length(); !within(got, r[1]-r[0], 2e-3) {
			t.Errorf("Trim(%v, %v).Length = %v", r[0], r[1], got)
		}
		for i := range 9 {
			l := (r[1] - r[0]) * float32(i) / 8
			ax, ay := q.PointAt(l)
			bx, by := p.PointAt(r[0] + l)
			if !within(ax, bx, 3e-3) || !within(ay, by, 3e-3) {
				t.Errorf("Trim(%v, %v).PointAt(%v) = (%v, %v), want (%v, %v)", r[0], r[1], l, ax, ay, bx, by)
			}
		}
		moves := 0
		for s := range q.Segments() {
			if s.Kind == PathMoveTo {
				moves++
			}
		}
		if moves != 1 {
			t.Errorf("Trim(%v, %v) has %d moves", r[0], r[1], moves)
		}
	}
}
