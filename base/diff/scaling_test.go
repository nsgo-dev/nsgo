package diff

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestRowGeometryFenwickMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 13))
	n := 257
	base := make([]float32, n)
	extra := make([]float32, n)
	for i := range n {
		base[i] = float32(20 * (1 + rng.IntN(3)))
		if rng.IntN(5) == 0 {
			extra[i] = float32(15 + rng.IntN(80))
		}
	}

	var geo rowGeometry
	geo.build(append([]float32(nil), base...), append([]float32(nil), extra...))

	checkAll := func(step int) {
		prefix := make([]float32, n+1)
		sum := 0.0
		for i := range n {
			prefix[i] = float32(sum)
			sum += float64(base[i]) + float64(extra[i])
		}
		prefix[n] = float32(sum)
		if math.Abs(float64(geo.height()-prefix[n])) > 1e-3 {
			t.Fatalf("step %d: height = %v, want %v", step, geo.height(), prefix[n])
		}
		for i := range n {
			if math.Abs(float64(geo.top(i)-prefix[i])) > 1e-3 {
				t.Fatalf("step %d: top(%d) = %v, want %v", step, i, geo.top(i), prefix[i])
			}
			if math.Abs(float64(geo.bottom(i)-prefix[i+1])) > 1e-3 {
				t.Fatalf("step %d: bottom(%d) = %v, want %v", step, i, geo.bottom(i), prefix[i+1])
			}
		}
		for _, y := range []float32{0, 10, prefix[n/3], prefix[n/2] + 5, prefix[n-1], prefix[n] + 100} {
			want := 0
			for want < n-1 && prefix[want+1] <= y {
				want++
			}
			if got := geo.rowAt(y); got != want {
				t.Fatalf("step %d: rowAt(%v) = %d, want %d", step, y, got, want)
			}
		}
	}

	checkAll(0)
	for step := 1; step <= 40; step++ {
		r := rng.IntN(n)
		ex := float32(rng.IntN(120))
		extra[r] = ex
		geo.setExtra(r, ex)
		checkAll(step)
	}
}

func TestAnnotationHeightUpdatesAreIncrementalAndCoalesced(t *testing.T) {
	const lineCount = 1500
	const annCount = 64

	var oldB, newB strings.Builder
	for i := range lineCount {
		fmt.Fprintf(&oldB, "line %04d old\n", i)
		fmt.Fprintf(&newB, "line %04d new\n", i)
	}
	anns := make([]Annotation, annCount)
	for i := range annCount {
		anns[i] = Annotation{ID: fmt.Sprintf("a-%d", i), Side: New, Line: i * 20}
	}

	var ref Ref
	var annHeight *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		annHeight = core.NewSignal(cx, core.Points(24))
		return core.View{
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(400)},
			Children: []core.Node{DiffView{
				Ref:         &ref,
				OldValue:    func() string { return oldB.String() },
				NewValue:    func() string { return newB.String() },
				Annotations: func() []Annotation { return anns },
				RenderAnnotation: func(cx *core.Scope, a Annotation) core.Node {
					return core.View{StyleFunc: func() core.Style { return core.Style{Height: core.Pt(annHeight.Get())} }}
				},
			}},
		}
	})
	app.Settle()

	v := ref.v
	layoutsBefore := v.layoutRowsCount
	bumpsBefore := v.geoBumpCount
	baseHeight := v.height()

	// Grow all annCount annotations at once; all 64 real OnLayout callbacks
	// must update geometry incrementally without calling layoutRows and
	// coalesce into a single geo bump.
	annHeight.Set(48)
	app.Settle()
	if v.layoutRowsCount != layoutsBefore {
		t.Fatalf("incremental annotation updates triggered %d full layoutRows rebuilds", v.layoutRowsCount-layoutsBefore)
	}
	wantHeight := baseHeight + float32(annCount*24)
	if math.Abs(float64(v.height()-wantHeight)) > 0.5 {
		t.Fatalf("height = %v, want %v", v.height(), wantHeight)
	}
	if got := v.geoBumpCount - bumpsBefore; got != 1 {
		t.Fatalf("geo bumps = %d, want 1 coalesced bump for %d annotation updates", got, annCount)
	}
}
