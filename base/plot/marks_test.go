package plot_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/plot"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// desktop has Tab move the keyboard focus.
var desktop = nsgotest.Environment(driver.Environment{OS: driver.OSMacOS, PixelRatio: 2})

func col(v ...float64) func() []float64 { return func() []float64 { return v } }

func strs(v ...string) func() []string { return func() []string { return v } }

func frame(p plot.Plot, id string) core.Node {
	p.TestID = id
	if p.Style.Width.IsAuto() {
		p.Style = core.Style{Width: core.Pt(200), Height: core.Pt(100)}
	}
	return core.View{Style: core.Style{Padding: core.All(20)}, Children: []core.Node{p}}
}

func rects(ops []driver.DrawOp) []driver.DrawOp {
	var out []driver.DrawOp
	for _, op := range ops {
		if op.Kind == driver.DrawRect {
			out = append(out, op)
		}
	}
	return out
}

func TestBarsStandInBands(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:      col(10, 20),
			XScale: func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale: func() plot.Scale { return plot.LinearScale(0, 40) },
			Children: []core.Node{
				plot.Bar{Stack: "s"},
				plot.Bar{Stack: "s", Value: col(10, 5)},
				plot.Bar{Value: col(40, 40), Label: strs("one", "two")},
			},
		}, "plot")
	})
	cs := canvases(app, "id:plot")
	if len(cs) != 3 {
		t.Fatalf("%d canvases", len(cs))
	}
	// A stack takes one place of two in each band, 100 wide.
	first, second := rects(cs[0].Ops), rects(cs[1].Ops)
	if len(first) != 2 || first[0].W != 50 || first[0].X != 0 || first[0].Y != 75 || first[0].H != 25 {
		t.Fatalf("first bar %+v", first)
	}
	if second[0].Y != 50 || second[0].H != 25 {
		t.Errorf("the second piles at %+v", second[0])
	}
	if third := rects(cs[2].Ops); third[1].X != 150 {
		t.Errorf("the other stands beside at %+v", third[1])
	}
	if !app.Exists("text:one") || !app.Exists("text:two") {
		t.Errorf("no labels:\n%s", app.Dump())
	}
}

func TestBarsAcrossAndHoverAlongY(t *testing.T) {
	var hovered []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:              col(10, 20),
			YScale:         func() plot.Scale { return plot.BandScale(plot.Band{}) },
			XScale:         func() plot.Scale { return plot.LinearScale(0, 40) },
			CrossLineStyle: core.Style{Background: core.RGB(0x888888)},
			OnHoverChange:  func(i int) { hovered = append(hovered, i) },
			Children:       []core.Node{plot.Bar{}},
		}, "plot")
	})
	bars := rects(canvases(app, "id:plot")[0].Ops)
	if len(bars) != 2 || bars[1].Y != 50 || bars[1].W != 100 || bars[1].H != 50 {
		t.Fatalf("bars %+v", bars)
	}
	app.HoverAt("id:plot", core.Point{X: 10, Y: 80})
	if !slices.Equal(hovered, []int{1}) {
		t.Errorf("hover %v, want the lower band", hovered)
	}
}

func TestBarsGrowAndDim(t *testing.T) {
	var generation *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		generation = core.NewSignal(cx, 0)
		return frame(plot.Plot{
			Y:                col(10, 20),
			XScale:           func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale:           func() plot.Scale { return plot.LinearScale(0, 20) },
			AppearGeneration: func() any { return generation.Get() },
			Motion:           plot.Motion{Appear: &core.TimingConfig{Duration: 400 * time.Millisecond}},
			Children:         []core.Node{plot.Bar{HoverDim: 0.5, Corners: plot.AllCorners(4)}},
		}, "plot")
	})
	generation.Set(1)
	app.Settle()
	mid := canvases(app, "id:plot")[0]
	if count(mid.Ops, driver.DrawArc) == 0 {
		t.Fatalf("a moving rounded bar draws no corners")
	}
	app.Advance(time.Second)
	done := canvases(app, "id:plot")[0]
	if count(done.Ops, driver.DrawAlpha) != 2 {
		t.Errorf("%d alphas, want one per bar", count(done.Ops, driver.DrawAlpha))
	}
	app.HoverAt("id:plot", core.Point{X: 150, Y: 50})
	var alphas []float32
	for _, op := range canvases(app, "id:plot")[0].Ops {
		if op.Kind == driver.DrawAlpha {
			alphas = append(alphas, op.A())
		}
	}
	if !slices.Equal(alphas, []float32{0.5, 1}) {
		t.Errorf("alphas %v, want the other row dimmed", alphas)
	}
}

func TestRuleSpansItsRow(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:        col(20, 40),
			YScale:   func() plot.Scale { return plot.LinearScale(0, 40) },
			Children: []core.Node{plot.Rule{Bases: col(10, math.NaN())}},
		}, "plot")
	})
	ops := canvases(app, "id:plot")[0].Ops
	if count(ops, driver.DrawLineTo) != 1 {
		t.Fatalf("a row without a base has a line: %d", count(ops, driver.DrawLineTo))
	}
}

func TestDotsFindThePointer(t *testing.T) {
	var hovered []int
	var rows *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rows = core.NewSignal(cx, 0)
		return frame(plot.Plot{
			X:             col(0, 100),
			Y:             func() []float64 { return [][]float64{{0, 100}, {100, 0}}[rows.Get()] },
			XScale:        func() plot.Scale { return plot.LinearScale(0, 100) },
			YScale:        func() plot.Scale { return plot.LinearScale(0, 100) },
			Motion:        plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children: []core.Node{plot.Dot{TestID: "dots", R: 10, HitRadius: 4,
				HoverDotStyle: core.Style{BorderWidth: 2}}},
		}, "plot")
	})
	arcs := func() []driver.DrawOp {
		var out []driver.DrawOp
		for _, op := range canvases(app, "id:dots")[0].Ops {
			if op.Kind == driver.DrawArc {
				out = append(out, op)
			}
		}
		return out
	}
	got := arcs()
	if len(got) != 2 || got[1].X != 200 || got[1].Y != 0 || got[1].R() != 10 {
		t.Fatalf("dots %+v", got)
	}
	app.HoverAt("id:plot", core.Point{X: 195, Y: 5})
	app.HoverAt("id:plot", core.Point{X: 100, Y: 50})
	if !slices.Equal(hovered, []int{1, -1}) {
		t.Errorf("hover %v, want the dot, then none in the middle", hovered)
	}
	rows.Set(1)
	app.Advance(100 * time.Millisecond)
	if y := arcs()[1].Y; y <= 0 || y >= 100 {
		t.Errorf("a dot at %v mid-move", y)
	}
	app.Advance(time.Second)
	if y := arcs()[1].Y; y != 100 {
		t.Errorf("a dot at %v after the move", y)
	}
}

// TestDotsRedrawOnScaleChangeWithoutMotion: a scale-only change (no
// Motion.Update to redraw through) still redraws the dots, because the
// draw reads the rest memo tracked.
func TestDotsRedrawOnScaleChangeWithoutMotion(t *testing.T) {
	var top *core.Signal[float64]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		top = core.NewSignal(cx, 100.0)
		return frame(plot.Plot{
			X:      col(0, 100),
			Y:      col(0, 0),
			XScale: func() plot.Scale { return plot.LinearScale(0, top.Get()) },
			YScale: func() plot.Scale { return plot.LinearScale(0, 100) },
			Children: []core.Node{
				plot.Dot{TestID: "dots", R: 10},
			},
		}, "plot")
	})
	arcs := func() []driver.DrawOp {
		var out []driver.DrawOp
		for _, op := range canvases(app, "id:dots")[0].Ops {
			if op.Kind == driver.DrawArc {
				out = append(out, op)
			}
		}
		return out
	}
	if got := arcs(); len(got) != 2 || got[1].X != 200 {
		t.Fatalf("dots at domain 100 = %+v, want second dot at x=200", got)
	}
	top.Set(200)
	app.Advance(time.Second)
	if got := arcs(); len(got) != 2 || got[1].X != 100 {
		t.Fatalf("dots at domain 200 = %+v, want second dot redrawn at x=100", got)
	}
}

func TestCellsNameTheirBandsAndStepAsAGrid(t *testing.T) {
	var hovered []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Count:         func() int { return 4 },
			XScale:        func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale:        func() plot.Scale { return plot.BandScale(plot.Band{}) },
			ColorScale:    func() plot.ColorScale { return plot.SequentialColors(core.RGB(0xffffff), core.RGB(0x000000)) },
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children: []core.Node{
				plot.Cell{TestID: "cells", X: strs("a", "b", "a", "b"), Y: strs("x", "x", "y", "y"), Value: col(0, 1, 2, 3),
					Label: strs("0", "1", "2", "3"), DarkLabelStyle: core.Style{Color: core.RGB(0xffffff)},
					HoverCellStyle: core.Style{BorderWidth: 1}},
				plot.Axis{Placement: plot.AxisLeft},
				plot.Axis{TickStyle: core.Style{Width: core.Pt(1), Height: core.Pt(4)}},
			},
		}, "plot")
	}, desktop)
	got := rects(canvases(app, "id:cells")[0].Ops)
	if len(got) != 4 || got[3].X != 100 || got[3].Y != 50 || got[3].W != 100 {
		t.Fatalf("cells %+v", got)
	}
	if !app.Exists("text:x") || !app.Exists("text:b") {
		t.Errorf("the axes do not write the categories:\n%s", app.Dump())
	}
	app.Key("tab")
	app.Key("right")
	app.Key("down")
	app.Key("right")
	app.Key("escape")
	if !slices.Equal(hovered, []int{0, 2, 3, -1}) {
		t.Errorf("keys %v", hovered)
	}
}

func TestAxisTicksFollowTheScaleAndKeepInsideThePlot(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(30)}, Children: []core.Node{plot.Plot{
			TestID: "plot",
			Y:      col(0, 1500),
			Style:  core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			Children: []core.Node{
				plot.Line{TestID: "line", Curve: plot.CurveLinear},
				plot.Axis{Placement: plot.AxisLeft, Ticks: 4, LabelClass: "text-xs", LineStyle: core.Style{Width: core.Pt(1)}},
				plot.Axis{Format: func(v float64, i int) string { return "day" + string(rune('a'+i)) }},
			},
		}}}
	})
	for _, want := range []string{"text:0", "text:500", "text:1,000", "text:1,500", "text:daya", "text:dayb"} {
		if !app.Exists(want) {
			t.Errorf("no %s:\n%s", want, app.Dump())
		}
	}
	// The y axis's labels at the plot's ends keep the range inside it.
	var first driver.DrawOp
	for _, op := range canvases(app, "id:line")[0].Ops {
		if op.Kind == driver.DrawMoveTo {
			first = op
		}
	}
	if first.Y >= 100 {
		t.Errorf("the line starts at %v, on the edge the label passes", first.Y)
	}
}

func TestSecondScaleAlignsItsTicks(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y: col(0, 280e6),
			Children: []core.Node{
				plot.Grid{TestID: "grid"},
				plot.Line{Curve: plot.CurveLinear},
				plot.Line{TestID: "price", Curve: plot.CurveLinear, Y: col(172.4, 191.8), Scale: plot.ScaleY2},
				plot.Axis{Placement: plot.AxisRight, Scale: plot.ScaleY2, LabelPlacement: plot.LabelsInside},
			},
		}, "plot")
	})
	if !app.Exists("text:170") || !app.Exists("text:200") {
		t.Errorf("the right axis does not take the aligned steps:\n%s", app.Dump())
	}
	if n := count(canvases(app, "id:grid")[0].Ops, driver.DrawMoveTo); n != 4 {
		t.Errorf("the grid draws %d lines, want the aligned steps' 4", n)
	}
}

// The steps two aligned scales take change with the room the axes' labels
// leave, and how many labels there are changes that room: it has to settle.
func TestAlignedAxesSettle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:     col(170.17, 179.278),
			Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)},
			Children: []core.Node{
				plot.Line{Curve: plot.CurveLinear},
				plot.Line{Curve: plot.CurveLinear, Y: col(0, 265.72), Scale: plot.ScaleY2},
				plot.Axis{Placement: plot.AxisLeft, LabelStyle: core.Style{FontSize: 11}},
				plot.Axis{Placement: plot.AxisRight, Scale: plot.ScaleY2, LabelStyle: core.Style{FontSize: 11}},
			},
		}, "plot")
	})
	app.Find("id:plot")
}

// Inspect just the first commit, before a host can run posted callbacks or
// settle a second drawing. Both marks must reach the same rightmost sample.
func TestSeriesCommitWithScales(t *testing.T) {
	for _, animated := range []bool{false, true} {
		name := "immediate"
		var motion plot.Motion
		if animated {
			name = "animated"
			motion.Update = &core.TimingConfig{Duration: 200 * time.Millisecond}
		}
		t.Run(name, func(t *testing.T) {
			var posts []func()
			root := core.NewRoot(core.RootOptions{
				CheckCommits: true,
				Post:         func(fn func()) { posts = append(posts, fn) },
				Report:       func(err error) { t.Error(err) },
			})
			t.Cleanup(root.Dispose)
			tree := core.NewTree(root, core.ApproxTextEngine{})
			values := core.NewSignalFunc(root, []float64{0, 20}, nil)
			top := core.NewSignal(root, 100.0)
			tree.Mount(func(cx *core.Scope) core.Node {
				return frame(plot.Plot{
					Y:      values.Get,
					YScale: func() plot.Scale { return plot.LinearScale(0, top.Get()) },
					Motion: motion,
					Children: []core.Node{
						plot.Line{Curve: plot.CurveLinear},
						plot.Area{Curve: plot.CurveLinear},
					},
				}, "plot")
			})
			tree.Resize(core.Size{Width: 240, Height: 140}, core.Geometry{})
			anim := driver.NewAnimator(tree.Dispatch)
			commit := func() *driver.MountBatch {
				t.Helper()
				b := tree.Commit()
				if b == nil {
					t.Fatal("missing plot commit")
				}
				for _, item := range b.Items {
					switch item.Kind {
					case driver.ItemCanvas:
						anim.BindCanvas(item.ID, item.Drawing.Slots)
					case driver.ItemAnimation:
						anim.Apply(item.Animation())
					}
				}
				return b
			}
			commit()
			for len(posts) > 0 {
				fn := posts[0]
				posts = posts[1:]
				fn()
				commit()
			}
			check := func(b *driver.MountBatch, lo, hi float32) {
				t.Helper()
				found := 0
				for _, item := range b.Items {
					if item.Kind != driver.ItemCanvas {
						continue
					}
					for _, op := range anim.CanvasOps(item.ID, item.Drawing) {
						if op.Kind == driver.DrawLineTo && op.X == 200 {
							if !(op.Y >= lo-0.001 && op.Y <= hi+0.001) {
								t.Errorf("rightmost y = %g, want [%g, %g] on the new scale", op.Y, lo, hi)
							}
							found++
							break
						}
					}
				}
				if found != 2 {
					t.Fatalf("%d marks reached the right edge, want line and area", found)
				}
			}

			root.Batch(func() {
				top.Set(200)
				values.Set([]float64{0, 120})
			})
			b := commit()
			if animated {
				// Advance only this batch's bindings. On the new scale
				// the old value maps to 90 and the new one to 40.
				anim.Step(0)
				anim.Step(100 * time.Millisecond)
				check(b, 41, 89)
			} else {
				check(b, 40, 40)
			}
			// An append during a move has no matching rows to interpolate.
			values.Set([]float64{0, 120, 150})
			check(commit(), 25, 25)
		})
	}
}

// Repeated unkeyed appends to Bar and Rule with Motion.Update must settle on
// the first commit in sync with the new scales, never entering an empty move
// whose in-flight state delays the next append.
func TestBarAndRuleAppendCommitWithScales(t *testing.T) {
	var posts []func()
	root := core.NewRoot(core.RootOptions{
		CheckCommits: true,
		Post:         func(fn func()) { posts = append(posts, fn) },
		Report:       func(err error) { t.Error(err) },
	})
	t.Cleanup(root.Dispose)
	tree := core.NewTree(root, core.ApproxTextEngine{})
	values := core.NewSignalFunc(root, []float64{10, 20}, nil)
	top := core.NewSignal(root, 100.0)
	tree.Mount(func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Count:  func() int { return len(values.Get()) },
			XScale: func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale: func() plot.Scale { return plot.LinearScale(0, top.Get()) },
			Motion: plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			Children: []core.Node{
				plot.Bar{Value: values.Get},
				plot.Rule{Value: values.Get},
			},
		}, "plot")
	})
	tree.Resize(core.Size{Width: 240, Height: 140}, core.Geometry{})
	anim := driver.NewAnimator(tree.Dispatch)
	commit := func() *driver.MountBatch {
		t.Helper()
		b := tree.Commit()
		if b == nil {
			t.Fatal("missing plot commit")
		}
		for _, item := range b.Items {
			switch item.Kind {
			case driver.ItemCanvas:
				anim.BindCanvas(item.ID, item.Drawing.Slots)
			case driver.ItemAnimation:
				anim.Apply(item.Animation())
			}
		}
		return b
	}
	commit()
	for len(posts) > 0 {
		fn := posts[0]
		posts = posts[1:]
		fn()
		commit()
	}
	check := func(b *driver.MountBatch, wantRows int, wantBarY, wantBarH, wantRuleY float32) {
		t.Helper()
		var barRects, ruleLines []driver.DrawOp
		for _, item := range b.Items {
			if item.Kind != driver.ItemCanvas {
				continue
			}
			for _, op := range anim.CanvasOps(item.ID, item.Drawing) {
				switch op.Kind {
				case driver.DrawRect:
					barRects = append(barRects, op)
				case driver.DrawLineTo:
					ruleLines = append(ruleLines, op)
				}
			}
		}
		if len(barRects) != wantRows {
			t.Fatalf("bar count = %d, want %d", len(barRects), wantRows)
		}
		lastBar := barRects[wantRows-1]
		if math.Abs(float64(lastBar.Y-wantBarY)) > 0.001 || math.Abs(float64(lastBar.H-wantBarH)) > 0.001 {
			t.Errorf("last bar = (y=%g, h=%g), want (%g, %g)", lastBar.Y, lastBar.H, wantBarY, wantBarH)
		}
		if len(ruleLines) != wantRows {
			t.Fatalf("rule count = %d, want %d", len(ruleLines), wantRows)
		}
		lastRule := ruleLines[wantRows-1]
		if math.Abs(float64(lastRule.Y-wantRuleY)) > 0.001 {
			t.Errorf("last rule y = %g, want %g", lastRule.Y, wantRuleY)
		}
	}

	// First append: yTween starts gliding from [0, 100] to [0, 200], so at t=0
	// Bar draws value 100 at the gliding scale (y=0, h=100) while Rule traces
	// raw target coordinates (y=50) inside yTween's transform. Neither starts
	// an empty update move from 0 height.
	root.Batch(func() {
		top.Set(200)
		values.Set([]float64{10, 20, 100})
	})
	check(commit(), 3, 0, 100, 50)

	// Immediate second append within the update duration: both marks must
	// commit all 4 rows in the same batch instead of waiting on progress.Read.
	root.Batch(func() {
		top.Set(400)
		values.Set([]float64{10, 20, 100, 150})
	})
	b := commit()
	check(b, 4, -50, 150, 62.5)
	// Once yTween finishes gliding to [0, 400], the 4th bar sits at y=62.5, h=37.5.
	anim.Step(0)
	anim.Step(time.Second)
	check(b, 4, 62.5, 37.5, 62.5)
}

func TestDomainsGlideWithUpdate(t *testing.T) {
	var top *core.Signal[float64]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		top = core.NewSignal(cx, 100.0)
		return frame(plot.Plot{
			Y:      col(0, 50),
			YScale: func() plot.Scale { return plot.LinearScale(0, top.Get()) },
			Motion: plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			Children: []core.Node{
				plot.Line{TestID: "line", Curve: plot.CurveLinear},
				plot.Label{Texts: func() []plot.PlotText { return []plot.PlotText{{Text: "peak", X: 1, Y: 50, Align: plot.TextRight}} }},
			},
		}, "plot")
	})
	transform := func() int { return count(canvases(app, "id:line")[0].Ops, driver.DrawTransform) }
	if transform() != 0 {
		t.Fatal("a line at rest records through a transform")
	}
	top.Set(200)
	app.Advance(100 * time.Millisecond)
	if transform() != 1 {
		t.Errorf("a line records no transform while its domain moves")
	}
	var scale float32
	for _, op := range canvases(app, "id:line")[0].Ops {
		if op.Kind == driver.DrawTransform {
			scale = op.Y2
		}
	}
	if scale <= 1 || scale >= 2 {
		t.Errorf("the domain shows at %v of the new one", scale)
	}
	app.Advance(time.Second)
	if transform() != 0 {
		t.Errorf("the transform stays after the move")
	}
	if !app.Exists("text:peak") {
		t.Error("no label")
	}
}

func TestReversedScalesRunBack(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:        col(0, 100),
			XScale:   func() plot.Scale { return plot.PointScale().Reversed() },
			YScale:   func() plot.Scale { return plot.LinearScale(0, 100).Reversed() },
			Children: []core.Node{plot.Line{TestID: "line", Curve: plot.CurveLinear}},
		}, "plot")
	})
	var at []driver.DrawOp
	for _, op := range canvases(app, "id:line")[0].Ops {
		if op.Kind == driver.DrawMoveTo || op.Kind == driver.DrawLineTo {
			at = append(at, op)
		}
	}
	if len(at) != 2 || at[0].X != 200 || at[0].Y != 0 || at[1].X != 0 || at[1].Y != 100 {
		t.Errorf("points %+v", at)
	}
}

func TestLinesTakeTheirCategorysColor(t *testing.T) {
	red, blue := core.RGB(0xff0000), core.RGB(0x0000ff)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:          col(0, 1),
			ColorScale: func() plot.ColorScale { return plot.OrdinalColors([]string{"a", "b"}, red, blue) },
			Children: []core.Node{
				plot.Line{TestID: "b", Color: strs("b", "b")},
				plot.Line{TestID: "own", Color: strs("a", "a"), Style: core.Style{Stroke: core.PaintColor(blue)}},
			},
		}, "plot")
	})
	colorOf := func(id string) driver.Color {
		var c driver.Color
		for _, op := range canvases(app, id)[0].Ops {
			if op.Kind == driver.DrawStrokeColor {
				c = op.Color
			}
		}
		return c
	}
	if colorOf("id:b") != blue {
		t.Errorf("category color %08x", uint32(colorOf("id:b")))
	}
	if colorOf("id:own") != blue {
		t.Errorf("the app's stroke loses: %08x", uint32(colorOf("id:own")))
	}
}

func TestKeysMoveTheHover(t *testing.T) {
	var hovered []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:             col(1, 2, 3),
			XScale:        func() plot.Scale { return plot.PointScale().Reversed() },
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children:      []core.Node{plot.Line{}},
		}, "plot")
	}, desktop)
	app.Key("tab")
	// Reversed, Right moves toward the first row, from the last one.
	app.Key("left")
	app.Key("left")
	app.Key("end")
	app.Key("home")
	app.Key("escape")
	if !slices.Equal(hovered, []int{0, 1, 2, 0, -1}) {
		t.Errorf("keys %v", hovered)
	}
}

func TestPieSlicesAreCanvases(t *testing.T) {
	var hovered []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:             col(1, 0, 1),
			Motion:        plot.Motion{Pointer: &core.SpringConfig{Stiffness: 300, Damping: 30}},
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children: []core.Node{plot.Pie{TestID: "pie", InnerRadius: func() core.Length { return core.Pct(50) },
				HoverLift: 4, HoverDim: 0.4, CornerRadius: 2, Label: strs("one", "", "two"),
				LabelLineStyle: core.Style{Stroke: core.PaintColor(core.RGB(0x888888))}}},
		}, "plot")
	})
	if n := len(canvases(app, "id:pie")); n != 4 {
		t.Fatalf("%d canvases, want two slices and two leader lines", n)
	}
	if !app.Exists("text:one") || !app.Exists("text:two") {
		t.Errorf("no labels:\n%s", app.Dump())
	}
	// Right of the center, in the ring.
	app.HoverAt("id:plot", core.Point{X: 135, Y: 50})
	app.HoverAt("id:plot", core.Point{X: 100, Y: 50})
	app.HoverAt("id:plot", core.Point{X: 65, Y: 50})
	if !slices.Equal(hovered, []int{0, -1, 2}) {
		t.Errorf("hover %v, want a slice, the hole, the other", hovered)
	}
}

func TestArcSweepsToItsNewValue(t *testing.T) {
	var end *core.Signal[float32]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		end = core.NewSignal[float32](cx, 1)
		return frame(plot.Plot{
			Motion: plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			Children: []core.Node{plot.Arc{TestID: "arc", EndAngle: end.Get,
				InnerRadius: func() core.Length { return core.Pt(30) }, OuterRadius: func() core.Length { return core.Pt(40) }}},
		}, "plot")
	})
	rim := func() float32 {
		for _, op := range canvases(app, "id:arc")[0].Ops {
			if op.Kind == driver.DrawArc {
				return op.A1() - op.A0()
			}
		}
		return 0
	}
	if math.Abs(float64(rim()-1)) > 1e-3 {
		t.Fatalf("rim spans %v", rim())
	}
	end.Set(2)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	if r := rim(); r <= 1 || r >= 2 {
		t.Errorf("mid-move rim %v", r)
	}
	// A change while it moves goes on from where it is drawn.
	end.Set(3)
	app.Settle()
	app.Advance(time.Second)
	if r := rim(); math.Abs(float64(r-3)) > 1e-3 {
		t.Errorf("rim %v after the moves", r)
	}
}

func TestRadarDrawsItsGridAndFindsItsRows(t *testing.T) {
	var hovered []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:             col(4, 8, 6, 2),
			YScale:        func() plot.Scale { return plot.LinearScale(0, 10) },
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			DotStyle:      core.Style{Width: core.Pt(4), Height: core.Pt(4)},
			Children: []core.Node{
				plot.RadialGrid{TestID: "grid", Rings: col(5, 10), Spokes: true},
				plot.RadialLine{TestID: "line", Closed: true, Dot: true, Style: core.Style{Fill: core.PaintColor(core.RGB(0xff0000))}},
			},
		}, "plot")
	})
	grid := canvases(app, "id:grid")[0].Ops
	if n := count(grid, driver.DrawMoveTo); n != 6 {
		t.Errorf("%d subpaths, want two rings and four spokes", n)
	}
	if n := count(canvases(app, "id:line")[0].Ops, driver.DrawClosePath); n != 2 {
		t.Errorf("%d closes, want the area's and the line's", n)
	}
	app.HoverAt("id:plot", core.Point{X: 130, Y: 50})
	if !slices.Equal(hovered, []int{1}) {
		t.Errorf("hover %v, want the row to the right", hovered)
	}
}

func TestSankeyDrawsNodesAndRibbons(t *testing.T) {
	var hovered []int
	var links *core.Signal[[]plot.SankeyLink]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		links = core.NewSignalFunc(cx, []plot.SankeyLink{{Source: 0, Target: 1, Value: 5}, {Source: 0, Target: 2, Value: 5}}, nil)
		return frame(plot.Plot{
			Count:         func() int { return 3 },
			Motion:        plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children: []core.Node{plot.Sankey{TestID: "sankey", Links: links.Get, NodeLabel: strs("in", "a", "b"),
				ValueLabel: func(row int, v float64) string {
					if row == 0 {
						return "ten"
					}
					return ""
				}, HoverDim: 0.5}},
		}, "plot")
	})
	if n := len(canvases(app, "id:sankey")); n != 5 {
		t.Fatalf("%d canvases, want two ribbons and three nodes", n)
	}
	if !app.Exists("text:in") || !app.Exists("text:ten") {
		t.Errorf("no labels:\n%s", app.Dump())
	}
	app.HoverAt("id:plot", core.Point{X: 12, Y: 50})
	if !slices.Equal(hovered, []int{0}) {
		t.Errorf("hover %v", hovered)
	}
	links.Set([]plot.SankeyLink{{Source: 0, Target: 1, Value: 9}, {Source: 0, Target: 2, Value: 1}})
	app.Settle()
	app.Advance(time.Second)
	if n := len(canvases(app, "id:sankey")); n != 5 {
		t.Errorf("%d canvases after a move", n)
	}
	links.Set([]plot.SankeyLink{{Source: 1, Target: 0, Value: 1}, {Source: 0, Target: 1, Value: 1}})
	app.Settle()
	if n := len(canvases(app, "id:sankey")); n != 0 {
		t.Errorf("a cycle draws %d canvases", n)
	}
}

func TestTreemapTilesItsRows(t *testing.T) {
	var hovered []int
	var share *core.Signal[float64]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		share = core.NewSignal(cx, 3.0)
		return frame(plot.Plot{
			Count:         func() int { return 4 },
			Motion:        plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			ColorScale:    func() plot.ColorScale { return plot.OrdinalColors([]string{"g"}, core.RGB(0x336699)) },
			OnHoverChange: func(i int) { hovered = append(hovered, i) },
			Children: []core.Node{plot.Treemap{TestID: "tree",
				ID: strs("g", "a", "b", "c"), Parent: strs("", "g", "g", ""),
				Value:        func() []float64 { return []float64{0, share.Get(), 1, 4} },
				Color:        strs("g", "g", "g", "g"),
				PaddingInner: []core.Points{2}, PaddingTop: []core.Points{16},
				GroupClassOf: func(int) string { return "rounded" }, GroupStyle: core.Style{Fill: core.PaintColor(core.RGB(0x222222))},
				Label: strs("", "alpha", "beta", "gamma"), GroupLabel: strs("gee", "", "", ""),
				ValueLabel: func(row int, v float64) string {
					if row == 3 {
						return "4.0"
					}
					return ""
				},
				HoverDim: 0.5, HoverStyle: core.Style{BorderWidth: 1},
			}},
		}, "plot")
	}, desktop)
	cs := canvases(app, "id:tree")
	if len(cs) != 2 {
		t.Fatalf("%d canvases, want groups under leaves", len(cs))
	}
	if n := len(rects(cs[1].Ops)); n != 3 {
		t.Errorf("%d leaves", n)
	}
	if !app.Exists("text:gamma") || !app.Exists("text:gee") {
		t.Errorf("no labels:\n%s", app.Dump())
	}
	app.HoverAt("id:plot", core.Point{X: 150, Y: 50})
	app.Key("tab")
	app.Key("home")
	if len(hovered) != 2 {
		t.Errorf("hover %v", hovered)
	}
	share.Set(7)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	moving := rects(canvases(app, "id:tree")[1].Ops)
	app.Advance(time.Second)
	done := rects(canvases(app, "id:tree")[1].Ops)
	if slices.EqualFunc(moving, done, func(a, b driver.DrawOp) bool { return a.X == b.X && a.W == b.W }) {
		t.Errorf("the nodes do not move: %+v", done)
	}
}

func TestTreemapUpdateInterruptAddRemoveWithLabels(t *testing.T) {
	type state struct {
		ids    []string
		parent []string
		values []float64
		labels []string
	}
	initial := state{
		ids:    []string{"g", "a", "b", "c"},
		parent: []string{"", "g", "g", ""},
		values: []float64{0, 3, 2, 5},
		labels: []string{"", "alpha", "beta", "gamma"},
	}
	// Change values, remove "b", add "d".
	next := state{
		ids:    []string{"g", "a", "c", "d"},
		parent: []string{"", "g", "", ""},
		values: []float64{0, 6, 2, 4},
		labels: []string{"", "alpha", "gamma", "delta"},
	}
	var cur *core.Signal[state]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cur = core.NewSignalFunc(cx, initial, nil)
		return frame(plot.Plot{
			Count:      func() int { return len(cur.Get().ids) },
			Motion:     plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			ColorScale: func() plot.ColorScale { return plot.OrdinalColors([]string{"g"}, core.RGB(0x336699)) },
			Children: []core.Node{plot.Treemap{TestID: "tree",
				ID:           func() []string { return cur.Get().ids },
				Parent:       func() []string { return cur.Get().parent },
				Value:        func() []float64 { return cur.Get().values },
				Color:        strs("g", "g", "g", "g"),
				PaddingInner: []core.Points{2}, PaddingTop: []core.Points{16},
				GroupStyle: core.Style{Fill: core.PaintColor(core.RGB(0x222222))},
				Label:      func() []string { return cur.Get().labels },
				GroupLabel: strs("gee", "", "", ""),
			}},
		}, "plot")
	}, desktop)
	if !app.Exists("text:beta") || app.Exists("text:delta") {
		t.Fatalf("unexpected initial labels:\n%s", app.Dump())
	}
	// Start moving to next (removes "b", adds "d").
	cur.Set(next)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	if !app.Exists("text:delta") {
		t.Errorf("new label missing mid-move:\n%s", app.Dump())
	}
	// Gone leaf "b" is still shrinking alongside the 3 live leaves mid-move.
	if n := len(rects(canvases(app, "id:tree")[1].Ops)); n != 4 {
		t.Errorf("mid-move leaf count = %d, want 4 (3 live + 1 shrinking)", n)
	}
	// Interrupt mid-move back to initial, exercising treePose.lerp.
	cur.Set(initial)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	midBack := rects(canvases(app, "id:tree")[1].Ops)
	app.Advance(time.Second)
	settled := rects(canvases(app, "id:tree")[1].Ops)
	if len(settled) != 3 {
		t.Errorf("settled leaf count = %d, want 3", len(settled))
	}
	if slices.EqualFunc(midBack, settled, func(a, b driver.DrawOp) bool { return a.X == b.X && a.W == b.W }) {
		t.Errorf("interrupted move did not animate: %+v", settled)
	}
	if !app.Exists("text:beta") || app.Exists("text:delta") {
		t.Errorf("labels did not settle after interrupt:\n%s", app.Dump())
	}
}

func TestTreemapResizeDuringUpdateResetsLabelOpacity(t *testing.T) {
	type state struct {
		ids    []string
		parent []string
		values []float64
		labels []string
	}
	initial := state{
		ids:    []string{"g", "a", "b", "c"},
		parent: []string{"", "g", "g", ""},
		values: []float64{0, 3, 2, 5},
		labels: []string{"", "alpha", "beta", "gamma"},
	}
	next := state{
		ids:    []string{"g", "a", "b", "c", "d"},
		parent: []string{"", "g", "g", "", ""},
		values: []float64{0, 4, 2, 3, 5},
		labels: []string{"", "alpha", "beta", "gamma", "delta"},
	}
	var cur *core.Signal[state]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cur = core.NewSignalFunc(cx, initial, nil)
		return plot.Plot{
			TestID:     "plot",
			Style:      core.Style{FlexGrow: 1},
			Count:      func() int { return len(cur.Get().ids) },
			Motion:     plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			ColorScale: func() plot.ColorScale { return plot.OrdinalColors([]string{"g"}, core.RGB(0x336699)) },
			Children: []core.Node{plot.Treemap{TestID: "tree",
				ID:           func() []string { return cur.Get().ids },
				Parent:       func() []string { return cur.Get().parent },
				Value:        func() []float64 { return cur.Get().values },
				Color:        strs("g", "g", "g", "g", "g"),
				PaddingInner: []core.Points{2}, PaddingTop: []core.Points{16},
				GroupStyle: core.Style{Fill: core.PaintColor(core.RGB(0x222222))},
				Label:      func() []string { return cur.Get().labels },
				GroupLabel: strs("gee", "", "", "", ""),
			}},
		}
	}, desktop, nsgotest.Size(300, 180))
	labelOpacity := func(text string) float32 {
		t.Helper()
		for v := app.Find("text:" + text); v != nil; v = v.Parent {
			if v.Animated.Has(nsgotest.PropOpacity) {
				return v.Animated.Opacity
			}
		}
		t.Fatalf("label %q has no animated opacity binding", text)
		return 0
	}
	cur.Set(next)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	if op := labelOpacity("delta"); op <= 0 || op >= 1 {
		t.Fatalf("mid-move opacity of added label = %v, want (0, 1)", op)
	}
	// Resizing interrupts the in-flight update and settles immediately: the
	// added label's progress-bound opacity must reset to 1, not stay dimmed.
	app.Resize(400, 240)
	if op := labelOpacity("delta"); math.Abs(float64(op-1)) > 1e-3 {
		t.Errorf("opacity of added label after resize = %v, want 1", op)
	}
	app.Advance(time.Second)
	if op := labelOpacity("delta"); math.Abs(float64(op-1)) > 1e-3 {
		t.Errorf("opacity of added label after settling = %v, want 1", op)
	}
}

func TestAppearScopeRemembersFinishedPlots(t *testing.T) {
	var shown, generation *core.Signal[int]
	var scope *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown, generation = core.NewSignal(cx, 1), core.NewSignal(cx, 0)
		scope = core.NewSignal(cx, "a")
		return plot.AppearScope{ID: func() any { return scope.Get() }, Children: []core.Node{core.Show{
			When: func() bool { return shown.Get() == 1 },
			Then: func(*core.Scope) core.Node {
				return frame(plot.Plot{
					Y:                col(1, 2),
					AppearGeneration: func() any { return generation.Get() },
					Motion:           plot.Motion{Appear: &core.TimingConfig{Duration: 200 * time.Millisecond}},
					Children:         []core.Node{plot.Line{Curve: plot.CurveLinear}},
				}, "plot")
			}}}}
	})
	clips := func() int { return count(canvases(app, "id:plot")[0].Ops, driver.DrawClip) }
	app.Advance(time.Second)
	shown.Set(0)
	app.Settle()
	shown.Set(1)
	app.Settle()
	if clips() != 0 {
		t.Error("a finished generation draws in again")
	}
	// A new generation replays, and going back to the first does too.
	generation.Set(1)
	app.Settle()
	if clips() == 0 {
		t.Error("a new generation does not draw in")
	}
	app.Advance(time.Second)
	generation.Set(0)
	app.Settle()
	if clips() == 0 {
		t.Error("the forgotten generation does not draw in")
	}
	app.Advance(time.Second)
	// A new ID forgets.
	shown.Set(0)
	app.Settle()
	scope.Set("b")
	app.Settle()
	shown.Set(1)
	app.Settle()
	if clips() == 0 {
		t.Error("a new scope ID does not forget")
	}
}

func TestOutsideAPlotAMarkDrawsNothing(t *testing.T) {
	nodes := []core.Node{plot.Bar{}, plot.Rule{}, plot.Dot{}, plot.Cell{}, plot.Pie{}, plot.Arc{}, plot.RadialLine{}, plot.RadialGrid{},
		plot.Sankey{}, plot.Treemap{}, plot.Axis{}, plot.Label{}}
	app := nsgotest.Start(t, func(*core.Scope) core.Node { return core.View{TestID: "root", Children: nodes} })
	if d := app.Dump(); strings.Contains(d, "Canvas") && len(canvases(app, "id:root")) > 2 {
		t.Errorf("marks draw outside a plot:\n%s", d)
	}
}

// Values far outside the y domain, as a history is on a domain made
// while it was empty, keep a line's and an area's canvases within the
// plot's height past its edges.
func TestMarksFarPastTheDomainKeepTheirCanvasesNearThePlot(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return frame(plot.Plot{
			Y:      col(-1e9, 1<<20, 1e9),
			YScale: func() plot.Scale { return plot.LinearScale(0, 1) },
			Children: []core.Node{
				plot.Area{TestID: "area"},
				plot.Line{TestID: "line"},
			},
		}, "plot")
	})
	for _, id := range []string{"area", "line"} {
		for _, c := range canvases(app, "id:"+id) {
			if h := c.Frame.Size.Height; h > 100+2*(100+8) {
				t.Errorf("%s's canvas is %v high", id, h)
			}
		}
	}
}

func TestMovingCornersKeepTheirRadius(t *testing.T) {
	var first *core.Signal[float64]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		first = core.NewSignal(cx, 1.0)
		return frame(plot.Plot{
			Count:      func() int { return 4 },
			Motion:     plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			ColorScale: func() plot.ColorScale { return plot.OrdinalColors([]string{"g"}, core.RGB(0x336699)) },
			Children: []core.Node{plot.Treemap{TestID: "tree",
				ID: strs("a", "b", "c", "d"), Value: func() []float64 { return []float64{first.Get(), 1, 1, 1} },
				Color: strs("g", "g", "g", "g"), Corners: plot.AllCorners(3),
			}},
		}, "plot")
	})
	first.Set(8)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	arcs := 0
	for _, op := range canvases(app, "id:tree")[0].Ops {
		if op.Kind == driver.DrawArc {
			arcs++
			if op.R() > 3+1e-3 {
				t.Fatalf("a moving corner's radius is %v, want at most 3", op.R())
			}
		}
	}
	if arcs == 0 {
		t.Fatal("the moving nodes draw no arcs")
	}
}

func TestValuesMoveWithUpdate(t *testing.T) {
	var high *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		high = core.NewSignalFunc(cx, false, nil)
		values := func() []float64 {
			if high.Get() {
				return []float64{20, 40}
			}
			return []float64{10, 20}
		}
		return frame(plot.Plot{
			Count:  func() int { return 2 },
			XScale: func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale: func() plot.Scale { return plot.LinearScale(0, 40) },
			Motion: plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			Children: []core.Node{
				plot.Bar{TestID: "bar", Value: values, Label: strs("one", "two")},
				plot.Line{TestID: "line", Y: values, Curve: plot.CurveLinear},
			},
		}, "plot")
	})
	height := func() float32 { return rects(canvases(app, "id:bar")[0].Ops)[1].H }
	lineEnd := func() float32 {
		var y float32
		for _, op := range canvases(app, "id:line")[0].Ops {
			if op.Kind == driver.DrawLineTo {
				y = op.Y
			}
		}
		return y
	}
	if height() != 50 || lineEnd() != 50 {
		t.Fatalf("at rest: bar %v high, line ends at %v", height(), lineEnd())
	}
	high.Set(true)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	if h := height(); h <= 50 || h >= 100 {
		t.Errorf("mid-move the bar is %v high", h)
	}
	if y := lineEnd(); y <= 0 || y >= 50 {
		t.Errorf("mid-move the line ends at %v", y)
	}
	// A fresh read of equal values must not stop the move halfway.
	high.Set(true)
	app.Advance(time.Second)
	if height() != 100 || lineEnd() != 0 {
		t.Errorf("after the move: bar %v high, line ends at %v", height(), lineEnd())
	}
}

// A cell's new color is added to its old one, each at its share of the
// move, so a translucent color keeps its opacity while it fades.
func TestCellsCrossFadeTheirColors(t *testing.T) {
	var flip *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		flip = core.NewSignal(cx, false)
		return frame(plot.Plot{
			Count:  func() int { return 1 },
			XScale: func() plot.Scale { return plot.BandScale(plot.Band{}) },
			YScale: func() plot.Scale { return plot.BandScale(plot.Band{}) },
			ColorScale: func() plot.ColorScale {
				return plot.SequentialColors(core.RGBA(0x000000, 0.1), core.RGBA(0x0000ff, 0.1)).Over(0, 1)
			},
			Motion: plot.Motion{Update: &core.TimingConfig{Duration: 200 * time.Millisecond}},
			Children: []core.Node{plot.Cell{TestID: "cells", X: strs("a"), Y: strs("x"), Value: func() []float64 {
				if flip.Get() {
					return []float64{1}
				}
				return []float64{0}
			}}},
		}, "plot")
	})
	flip.Set(true)
	app.Settle()
	app.Advance(100 * time.Millisecond)
	var alphas []float32
	adds := false
	for _, op := range canvases(app, "id:cells")[0].Ops {
		switch {
		case op.Kind == driver.DrawAlpha:
			alphas = append(alphas, op.A())
		case op.Kind == driver.DrawComposite && op.Composite() == driver.CompositeLighter:
			adds = true
		}
	}
	if !adds {
		t.Fatal("the new color is drawn over the old one, not added to it")
	}
	if n := len(alphas); n < 2 || math.Abs(float64(alphas[n-2]+alphas[n-1]-1)) > 1e-3 {
		t.Errorf("the colors' shares %v do not add up to the whole", alphas)
	}
}
