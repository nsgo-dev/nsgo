package plot

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMarkRecordsOncePerDataUpdate(t *testing.T) {
	run := func(animated bool) map[int64]int {
		counts := map[int64]int{}
		var active bool
		markDrawObserver = func(id int64) {
			if active {
				counts[id]++
			}
		}
		defer func() { markDrawObserver = nil }()

		var step *core.Signal[int]
		var motion Motion
		if animated {
			motion.Update = &core.TimingConfig{Duration: 150 * time.Millisecond}
		}
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			step = core.NewSignal(cx, 0)
			ys := func() []float64 {
				k := step.Get()
				out := make([]float64, 20+k)
				for i := range out {
					out[i] = float64(10 + (i+k*3)%40 + k*5)
				}
				return out
			}
			return core.View{
				Style: core.Style{Width: core.Pt(300), Height: core.Pt(160)},
				Children: []core.Node{Plot{
					Style:  core.Style{Width: core.Pt(300), Height: core.Pt(160)},
					Y:      ys,
					Motion: motion,
					Children: []core.Node{
						Grid{},
						Area{Curve: CurveLinear},
						Line{Curve: CurveNatural},
					},
				}},
			}
		})
		app.Settle()

		active = true
		for k := 1; k <= 3; k++ {
			step.Set(k)
			app.Settle()
			if animated {
				app.Advance(300 * time.Millisecond)
				app.Settle()
			}
		}
		active = false
		return counts
	}

	still := run(false)
	if len(still) != 3 {
		t.Fatalf("still: expected 3 mark canvases, got %d (%v)", len(still), still)
	}
	for id, c := range still {
		if c != 3 {
			t.Fatalf("still: canvas %d recorded %d times over 3 updates, want 3 (1 per update)", id, c)
		}
	}

	moving := run(true)
	if len(moving) != 3 {
		t.Fatalf("animated: expected 3 mark canvases, got %d (%v)", len(moving), moving)
	}
	for id, c := range moving {
		if c != 6 {
			t.Fatalf("animated: canvas %d recorded %d times over 3 updates, want 6 (1 moving + 1 at rest per update)", id, c)
		}
	}
}

func TestPointIndexMatchesLinearScanAcrossOrderingsAndTies(t *testing.T) {
	scanLinear := func(points []core.Point, at float32) (core.Point, bool) {
		var best core.Point
		ok, d := false, math.Inf(1)
		for _, q := range points {
			if e := math.Abs(float64(float32(q.X) - at)); e < d {
				best, ok, d = q, true, e
			}
		}
		return best, ok
	}

	cases := [][]core.Point{
		// Ascending with duplicates and ties.
		{{X: 0, Y: 1}, {X: 10, Y: 2}, {X: 10, Y: 3}, {X: 20, Y: 4}, {X: 30, Y: 5}},
		// Descending with duplicates and ties.
		{{X: 30, Y: 1}, {X: 20, Y: 2}, {X: 20, Y: 3}, {X: 10, Y: 4}, {X: 0, Y: 5}},
		// Unsorted with duplicates and -0.0/0.0.
		{{X: 25, Y: 1}, {X: -0.0, Y: 2}, {X: 10, Y: 3}, {X: 0.0, Y: 4}, {X: 10, Y: 5}, {X: 5, Y: 6}},
	}
	rng := rand.New(rand.NewPCG(101, 202))
	var randPts []core.Point
	for i := range 200 {
		randPts = append(randPts, core.Point{X: core.Points(rng.IntN(40) * 5), Y: core.Points(i)})
	}
	cases = append(cases, randPts)

	probes := []float32{-10, 0, 5, 10, 15, 20, 25, 30, 100, 1e6}
	for ci, pts := range cases {
		idx := newPointIndex(pts)
		for _, probe := range probes {
			want, wantOK := scanLinear(pts, probe)
			got, gotOK := idx.near(probe)
			if gotOK != wantOK || got != want {
				t.Fatalf("case %d probe %v: got (%v,%v), want (%v,%v)", ci, probe, got, gotOK, want, wantOK)
			}
		}
	}

	// Verify monotonic series builds and queries with zero allocations.
	mono := make([]core.Point, 10000)
	for i := range mono {
		mono[i] = core.Point{X: core.Points(i), Y: core.Points(i % 100)}
	}
	if a := testing.AllocsPerRun(10, func() { _ = newPointIndex(mono) }); a != 0 {
		t.Fatalf("newPointIndex on monotonic series allocated %v times, want 0", a)
	}
	idx := newPointIndex(mono)
	if a := testing.AllocsPerRun(100, func() { _, _ = idx.near(5432.25) }); a != 0 {
		t.Fatalf("pointIndex.near allocated %v times, want 0", a)
	}
}

func TestOrdinalIndexMatchesColorOfAndScales(t *testing.T) {
	palette := []core.Color{core.RGB(0x111111), core.RGB(0x222222), core.RGB(0x333333), core.RGB(0x444444), core.RGB(0x555555)}

	// Small explicit domain (<= 4) keeps zero-map fast path until an implicit category arrives.
	smallScale := OrdinalColors([]string{"a", "b", "c"}, palette...)
	var ord ordinalIndex
	ord.reset(smallScale)
	if ord.index != nil {
		t.Fatal("small explicit ordinal scale should not allocate hash map")
	}
	var refMet []string
	for _, c := range []string{"a", "c", "b", "", "a"} {
		if got, want := ord.colorOf(c), smallScale.colorOf(&refMet, c); got != want {
			t.Fatalf("small colorOf(%q) = %v, want %v", c, got, want)
		}
	}
	if ord.index != nil {
		t.Fatal("explicit lookups on small scale should keep index nil")
	}
	// First implicit category promotes cleanly and matches reference.
	for _, c := range []string{"d", "e", "d", "a", "f"} {
		if got, want := ord.colorOf(c), smallScale.colorOf(&refMet, c); got != want {
			t.Fatalf("implicit colorOf(%q) = %v, want %v", c, got, want)
		}
	}

	// Large explicit domain (128 categories, 10,000 rows): zero allocations per lookup after index setup.
	domain := make([]string, 128)
	for i := range domain {
		domain[i] = fmt.Sprintf("cat-%d", i)
	}
	largeScale := OrdinalColors(domain, palette...)
	ord.reset(largeScale)
	var largeRef []string
	for i := range 256 {
		c := domain[i%128]
		if got, want := ord.colorOf(c), largeScale.colorOf(&largeRef, c); got != want {
			t.Fatalf("large colorOf(%q) = %v, want %v", c, got, want)
		}
	}
	if a := testing.AllocsPerRun(10, func() {
		for i := range 1000 {
			_ = ord.colorOf(domain[i%128])
		}
	}); a != 0 {
		t.Fatalf("indexed ordinal color lookups allocated %v times, want 0", a)
	}
}

func TestUniqueBandDomainPreservesOrderAndScales(t *testing.T) {
	if got, want := unique([]string{"b", "a", "b", "c", "a"}), []string{"b", "a", "c"}; !slices.Equal(got, want) {
		t.Fatalf("unique(small) = %v, want %v", got, want)
	}
	makeDomain := func(n int) []string {
		out := make([]string, n)
		for i := range n {
			out[i] = fmt.Sprintf("band-%d", i%(n/2))
		}
		return out
	}
	small := makeDomain(400)
	large := makeDomain(1600)
	if len(unique(small)) != 200 || len(unique(large)) != 800 {
		t.Fatalf("unexpected unique lengths")
	}
	aSmall := testing.AllocsPerRun(5, func() { _ = unique(small) })
	aLarge := testing.AllocsPerRun(5, func() { _ = unique(large) })
	if aLarge > aSmall*6+10 {
		t.Fatalf("unique allocs grew super-linearly: small=%v large=%v", aSmall, aLarge)
	}
}

func TestBuildEdgesCoversEveryColumnsFirstLastMinMaxAndReachIsO1(t *testing.T) {
	const n = 65537
	const width = 256.0
	pts := make([]core.Point, n)
	lows := make([]core.Point, n)
	for i := range n {
		x := float32(i) / float32(n-1) * width
		y := float32(math.Sin(float64(i)*0.11)*60 + 80)
		if i%256 == 100 {
			y = -25
		} else if i%256 == 200 {
			y = 185
		}
		pts[i] = core.Point{X: core.Points(x), Y: core.Points(y)}
		lows[i] = core.Point{X: core.Points(x), Y: core.Points(y + 20)}
	}

	// Build at 2x (512 columns) vs 1x (256 columns).
	e2 := buildEdges(pts, lows, CurveNatural, 2)
	e1 := buildEdges(pts, lows, CurveNatural, 1)
	if e2.top.reduced == nil || e1.top.reduced == nil || e2.bottom.reduced == nil {
		t.Fatal("expected dense series to reduce")
	}
	if len(e1.top.reduced.segs) >= len(e2.top.reduced.segs) {
		t.Fatalf("1x reduced segments (%d) should be fewer than 2x (%d)", len(e1.top.reduced.segs), len(e2.top.reduced.segs))
	}

	// Verify per-column first, last, min, and max y match source points at 2x.
	type colStats struct {
		first, last, minY, maxY float32
		seen                    bool
	}
	collect := func(ps []core.Point, cols float32) map[int]colStats {
		m := map[int]colStats{}
		for _, q := range ps {
			c := int(math.Floor(float64(q.X) * float64(cols)))
			y := float32(q.Y)
			st := m[c]
			if !st.seen {
				st = colStats{first: y, last: y, minY: y, maxY: y, seen: true}
			} else {
				st.last = y
				st.minY = min(st.minY, y)
				st.maxY = max(st.maxY, y)
			}
			m[c] = st
		}
		return m
	}
	wantTop := collect(pts, 2)
	gotPts := make([]core.Point, 0, len(e2.top.reduced.segs)+1)
	gotPts = append(gotPts, e2.top.start())
	for _, s := range e2.top.reduced.segs {
		gotPts = append(gotPts, s.to)
	}
	gotTop := collect(gotPts, 2)
	if len(gotTop) != len(wantTop) {
		t.Fatalf("column count = %d, want %d", len(gotTop), len(wantTop))
	}
	for c, w := range wantTop {
		if g := gotTop[c]; g != w {
			t.Fatalf("column %d mismatch: got %+v, want %+v", c, g, w)
		}
	}

	// Verify reach() on reduced edge is O(1) with 0 allocations.
	if r := e2.top.reach(160); r < 25 {
		t.Fatalf("reduced reach = %v, want >= 25", r)
	}
	if a := testing.AllocsPerRun(50, func() { _ = e2.top.reach(160) }); a != 0 {
		t.Fatalf("reduced reach allocs = %v, want 0", a)
	}
}
