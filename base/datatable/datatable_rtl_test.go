package datatable_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base/datatable"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// shownAt is where the cell showing text lies from the left of the table, its columns' animated shift counted, and how wide it is.
func shownAt(t *testing.T, app *nsgotest.App, text string) (left, width float32) {
	t.Helper()
	for _, v := range app.Query(fmt.Sprintf("text:%q", text)) {
		x, cell := pageX(v.Parent), v.Parent
		for p := cell; p != nil; p = p.Parent {
			x += float32(p.Animated.TranslateX)
		}
		return x, float32(cell.Frame.Size.Width)
	}
	t.Fatalf("no cell shows %s", text)
	return 0, 0
}

// A table laid out right to left opens at its first columns, at the right, and keeps its cells, presses, scroll views, keys and header drags in step.
func TestDataTableRightToLeft(t *testing.T) {
	const width = 500
	var (
		ref     datatable.Ref
		sel     []datatable.Selection
		resized []core.Points
		moves   []datatable.ColumnMove
		dir     *core.Signal[core.LayoutDirection]
		size    *core.Signal[core.Points]
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dir, size = core.NewSignal(cx, core.DirectionRTL), core.NewSignal(cx, core.Points(width))
		return core.View{StyleFunc: func() core.Style {
			return core.Style{LayoutDirection: dir.Get(), Direction: core.Row, JustifyContent: core.JustifyStart}
		}, Children: []core.Node{datatable.DataTable{
			TestID: "table", Ref: &ref, NoRowHeader: true, CellSelect: func() bool { return true }, CellRangeSelect: true,
			Columns: func() []datatable.Column {
				cols := tableColumns(20)
				cols[19].FixedRight = true
				return cols
			},
			RowCount:          func() int { return 100 },
			Text:              func(row, col int) string { return fmt.Sprintf("R%dC%d", row, col) },
			StyleFunc:         func() core.Style { return core.Style{Width: core.Pt(size.Get()), Height: core.Pt(332)} },
			OnSelectionChange: func(s datatable.Selection) { sel = append(sel, s) },
			OnColumnResize:    func(_ string, w core.Points) { resized = append(resized, w) },
			OnColumnMove:      func(m datatable.ColumnMove) { moves = append(moves, m) },
		}}}
	}, nsgotest.Size(width, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// at checks that the columns shown from the right are want, and that a press on each selects it.
	at := func(when string, want ...int) {
		t.Helper()
		app.Settle()
		for i, col := range want {
			left, _ := shownAt(t, app, fmt.Sprintf("R2C%d", col))
			if edge := float32(width - (i+1)*100); math.Abs(float64(left-edge)) > 0.5 {
				t.Errorf("%s: column %d starts at %v, want %v", when, col, left, edge)
				continue
			}
			sel = nil
			app.PressAt("id:table", core.Point{X: core.Points(left) + 50, Y: core.Points(pageY(app.Find(fmt.Sprintf(`text:"R2C%d"`, col)).Parent)) + 5})
			app.Key("escape")
			if len(sel) == 0 || sel[0] != (datatable.Selection{Row: 2, Column: col}) {
				t.Errorf("%s: a press on column %d selected %v", when, col, sel)
			}
		}
	}
	at("opened", 0, 1, 2, 3, 19)
	hscroll := app.Find("id:data-table-columns")
	if strip := app.Find("id:data-table-scrollbar"); hscroll.Offset.X != 1500 || strip.Offset.X != 1500 {
		t.Errorf("the scroll views open at %v and %v, want their right ends", hscroll.Offset.X, strip.Offset.X)
	}
	ref.ScrollToColumn("c5", false)
	at("scrolled to column 5", 0, 5, 6, 7, 19)
	if strip := app.Find("id:data-table-scrollbar"); strip.Offset.X != hscroll.Offset.X {
		t.Errorf("the scroll bar is at %v, the table at %v", strip.Offset.X, hscroll.Offset.X)
	}
	if hscroll = app.Find("id:data-table-columns"); hscroll.Offset.X != 1100 {
		t.Errorf("the table is at %v from the left, want 1100", hscroll.Offset.X)
	}
	// Between device pixels the cells follow the scroll view by their animated shift.
	app.ScrollTo("id:data-table-columns", core.Point{X: 1100.25})
	app.Settle()
	if left, _ := shownAt(t, app, "R2C5"); math.Abs(float64(left-299.75)) > 0.05 {
		t.Errorf("a quarter point on, column 5 is at %v, want 299.75", left)
	}
	ref.ScrollToColumn("c5", false)
	app.Settle()
	app.Post(func() { size.Set(400) })
	app.Settle()
	app.Post(func() { size.Set(width) })
	at("resized", 0, 5, 6, 7, 19)

	// Keys move the way they point.
	app.PressAt("id:table", core.Point{X: 350, Y: 200})
	sel = nil
	app.Key("left")
	app.Key("right")
	app.Key("right")
	if got := []int{sel[0].Column, sel[1].Column, sel[2].Column}; !slices.Equal(got, []int{6, 5, 4}) {
		t.Errorf("left, right and right selected columns %v, want 6, 5 and 4", got)
	}

	// Tab goes on in reading order, to the left, and Shift+Tab back.
	sel = nil
	app.Key("tab")
	app.Key("shift+tab")
	if len(sel) != 2 || sel[0].Column != 5 || sel[1].Column != 4 {
		t.Errorf("Tab and Shift+Tab from column 4 selected %v, want columns 5 and 4", sel)
	}

	// A title's trailing edge, at its left, drags the column wider to the left, and a title drags the column over the next one.
	ref.ScrollToColumn("c1", false)
	app.Settle()
	app.Drag("id:resize:c1", core.Point{X: -30}, core.Point{X: -60})
	if len(resized) == 0 || resized[len(resized)-1] != 160 {
		t.Errorf("dragged 60 to the left, column 1 took the widths %v, want 160 last", resized)
	}
	if left, w := shownAt(t, app, "R2C1"); left != 240 || w != 160 {
		t.Errorf("column 1 lies at %v, %v wide, want 240 and 160", left, w)
	}
	app.Post(func() { ref.SetColumnWidth("c1", 100) })
	app.Settle()
	app.Drag(`text:"Col 2"`, core.Point{X: -20}, core.Point{X: -110})
	if len(moves) != 1 || moves[0].Key != "c2" || moves[0].To != 3 {
		t.Errorf("dragging column 2 a column to the left made the moves %v", moves)
	}

	app.Post(func() { dir.Set(core.DirectionLTR) })
	app.Settle()
	if left, _ := shownAt(t, app, "R2C0"); left != 0 {
		t.Errorf("turned left to right, column 0 is at %v", left)
	}
	if left, _ := shownAt(t, app, "R2C1"); left != 100 {
		t.Errorf("turned left to right, column 1 is at %v, want 100", left)
	}
}

// pageY is pageX for the other axis.
func pageY(v *nsgotest.View) (y float32) {
	for p := v; p != nil; p = p.Parent {
		y += float32(p.Frame.Origin.Y + p.Animated.TranslateY)
		if p.Parent != nil {
			y -= float32(p.Parent.Offset.Y)
		}
	}
	return y
}

// A scaled table right to left, wider than its scroll view, keeps its columns under the finger as the window over them moves.
func TestDataTableRightToLeftScaled(t *testing.T) {
	var ref datatable.Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL}, Children: []core.Node{datatable.DataTable{
			TestID: "table", Ref: &ref, NoRowHeader: true, Columns: func() []datatable.Column { return tableColumns(50_000) },
			RowCount: func() int { return 20 },
			Text:     func(row, col int) string { return fmt.Sprintf("R%dC%d", row, col) },
			Style:    core.Style{Width: core.Pt(500), Height: core.Pt(332)},
		}}}
	}, nsgotest.Size(500, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	for _, col := range []int{1, 7_900, 30_000, 49_996} {
		ref.ScrollToColumn(fmt.Sprint("c", col), false)
		app.Settle()
		if left, _ := shownAt(t, app, fmt.Sprintf("R0C%d", col)); math.Abs(float64(left-300)) > 0.5 {
			t.Errorf("scrolled to column %d, it lies at %v, want 300", col, left)
		}
		if col > 40_000 {
			break
		}
		// Past the window's margin the table moves the window and scrolls on.
		app.ScrollTo("id:data-table-columns", core.Point{X: app.Find("id:data-table-columns").Offset.X - 20_000})
		app.Settle()
		if start, _ := ref.VisibleColumns(); start != col+200 {
			t.Errorf("20000 points on from column %d the first column shown is %d", col, start)
		}
		if left, _ := shownAt(t, app, fmt.Sprintf("R0C%d", col+200)); math.Abs(float64(left-300)) > 0.5 {
			t.Errorf("20000 points on from column %d, column %d lies at %v, want 300", col, col+200, left)
		}
	}
}
