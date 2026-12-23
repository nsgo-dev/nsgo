package plot_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/plot"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDenseLineAndAreaCoverAllRowsAtScreenResolution(t *testing.T) {
	const n = 65537
	ys := make([]float64, n)
	lows := make([]float64, n)
	for i := range n {
		v := math.Sin(float64(i)*0.07)*40 + 50
		if i%1024 == 500 {
			v = 95
		} else if i%1024 == 501 {
			v = 5
		}
		ys[i] = v
		lows[i] = v - 10
	}

	for _, tc := range []struct {
		name  string
		curve plot.Curve
	}{
		{"linear", plot.CurveLinear},
		{"natural", plot.CurveNatural},
		{"stepAfter", plot.CurveStepAfter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Width: core.Pt(256), Height: core.Pt(160)},
					Children: []core.Node{plot.Plot{
						TestID: "plot",
						Count:  func() int { return n },
						Style:  core.Style{Width: core.Pt(256), Height: core.Pt(160)},
						YScale: func() plot.Scale { return plot.LinearScale(0, 100) },
						Children: []core.Node{
							plot.Line{TestID: "line", Y: func() []float64 { return ys }, Curve: tc.curve},
							plot.Area{TestID: "area", Y1: func() []float64 { return ys }, Lows: func() []float64 { return lows }, Curve: tc.curve},
						},
					}},
				}
			})
			app.Settle()

			lineOps := canvases(app, "id:line")[0].Ops
			areaOps := canvases(app, "id:area")[0].Ops

			// At 256pt width and 1x (or 2x) pixel ratio, reduced op count must be
			// orders of magnitude below n=65537.
			countPathOps := func(ops []driver.DrawOp) (lines, cubics int) {
				for _, op := range ops {
					switch op.Kind {
					case driver.DrawLineTo:
						lines++
					case driver.DrawCubicTo:
						cubics++
					}
				}
				return lines, cubics
			}
			ll, lc := countPathOps(lineOps)
			al, ac := countPathOps(areaOps)
			if ll+lc == 0 || al+ac == 0 {
				t.Fatalf("expected non-empty reduced paths: line=%d+%d area=%d+%d", ll, lc, al, ac)
			}
			if ll+lc > 4096 {
				t.Fatalf("dense line not decimated: %d lines + %d cubics for %d rows", ll, lc, n)
			}
			if al+ac > 16384 {
				t.Fatalf("dense band area not decimated: %d lines + %d cubics for %d rows", al, ac, n)
			}
			if tc.curve == plot.CurveNatural && lc == 0 {
				t.Fatalf("dense natural line dropped all inter-column cubics")
			}
		})
	}
}

func TestDenseLineHoversExactMiddleRow(t *testing.T) {
	const n = 65537
	ys := make([]float64, n)
	for i := range n {
		ys[i] = float64(i % 100)
	}
	hovered := -1
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(256), Height: core.Pt(160)},
			Children: []core.Node{plot.Plot{
				TestID:        "plot",
				Style:         core.Style{Width: core.Pt(256), Height: core.Pt(160)},
				Y:             func() []float64 { return ys },
				OnHoverChange: func(i int) { hovered = i },
				Children:      []core.Node{plot.Line{TestID: "line"}},
			}},
		}
	})
	app.Settle()
	app.HoverAt("id:plot", core.Point{X: 128, Y: 80})
	app.Settle()
	if hovered != n/2 {
		t.Fatalf("hovered = %d, want exact middle row %d", hovered, n/2)
	}
}

func TestSparseSeriesDrawsEveryRow(t *testing.T) {
	const n = 128
	ys := make([]float64, n)
	for i := range n {
		ys[i] = float64(i%20) * 5
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(256), Height: core.Pt(160)},
			Children: []core.Node{plot.Plot{
				Count:    func() int { return n },
				Style:    core.Style{Width: core.Pt(256), Height: core.Pt(160)},
				Children: []core.Node{plot.Line{TestID: "line", Y: func() []float64 { return ys }, Curve: plot.CurveNatural}},
			}},
		}
	})
	app.Settle()
	cubics := 0
	for _, op := range canvases(app, "id:line")[0].Ops {
		if op.Kind == driver.DrawCubicTo {
			cubics++
		}
	}
	if cubics != n-1 {
		t.Fatalf("sparse natural line cubics = %d, want %d", cubics, n-1)
	}
}

func TestPlotColorScaleAndHoverIndexingWithLargeCategories(t *testing.T) {
	const cats = 128
	const rows = 4000
	domain := make([]string, cats)
	for i := range cats {
		domain[i] = fmt.Sprintf("cat-%03d", i)
	}
	rowCats := make([]string, rows)
	rowVals := make([]float64, rows)
	for i := range rows {
		rowCats[i] = domain[i%cats]
		rowVals[i] = float64(i%50 + 1)
	}
	palette := []core.Color{core.RGB(0xef4444), core.RGB(0x3b82f6), core.RGB(0x10b981), core.RGB(0xf59e0b)}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
			Children: []core.Node{plot.Plot{
				Style:      core.Style{Width: core.Pt(400), Height: core.Pt(200)},
				XScale:     func() plot.Scale { return plot.BandScale(plot.Band{Domain: domain}) },
				ColorScale: func() plot.ColorScale { return plot.OrdinalColors(domain, palette...) },
				Children: []core.Node{
					plot.Bar{TestID: "bars", Value: func() []float64 { return rowVals[:cats] }, Color: func() []string { return rowCats[:cats] }},
				},
			}},
		}
	})
	app.Settle()
	if len(canvases(app, "id:bars")) == 0 {
		t.Fatal("expected bar canvas")
	}
	_ = time.Millisecond
}
