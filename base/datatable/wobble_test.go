package datatable_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/base/datatable"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var tablePressForms = []struct {
	name    string
	env     core.Environment
	pointer core.PointerKind
}{
	{"mouse", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, core.PointerMouse},
	{"touchscreen", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, core.PointerTouch},
	{"phone", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}, core.PointerTouch},
}

func tablePressApp(t *testing.T, env core.Environment, sorts *int, moves *[]datatable.ColumnMove) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return datatable.DataTable{
			TestID: "table",
			Columns: func() []datatable.Column {
				return []datatable.Column{
					{Key: "a", Title: "ColA", Width: 100, Sortable: true},
					{Key: "b", Title: "ColB", Width: 100, Sortable: true},
					{Key: "c", Title: "ColC", Width: 100, Sortable: true},
				}
			},
			RowCount:     func() int { return 3 },
			Text:         func(row, col int) string { return fmt.Sprintf("R%dC%d", row, col) },
			OnSortChange: func(datatable.Sort) { *sorts = *sorts + 1 },
			OnColumnMove: func(m datatable.ColumnMove) { *moves = append(*moves, m) },
			Style:        core.Style{Width: core.Pt(350), Height: core.Pt(160)},
		}
	}, nsgotest.Size(400, 220), nsgotest.Environment(env))
}

// TestDataTableSortButtonPressThroughAWobble presses a column's sort button
// with a pointer that moves a little before its release: the button still
// sorts, and the column does not move.
func TestDataTableSortButtonPressThroughAWobble(t *testing.T) {
	for _, form := range tablePressForms {
		wobbles := []core.Point{{}, {X: 2, Y: 1}}
		if form.pointer == core.PointerTouch {
			wobbles = append(wobbles, core.Point{X: 6, Y: 1})
		}
		for _, by := range wobbles {
			t.Run(form.name+"/"+tablePointName(by), func(t *testing.T) {
				sorts := 0
				var moves []datatable.ColumnMove
				app := tablePressApp(t, form.env, &sorts, &moves)
				v := app.Find("id:sort:a")
				at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
				f := app.TouchWith("id:sort:a", at, core.PointerState{Pointer: form.pointer})
				if by != (core.Point{}) {
					f.Move(core.Point{X: at.X + by.X, Y: at.Y + by.Y})
				}
				f.Lift()
				app.Settle()
				if sorts != 1 {
					t.Errorf("moved by %v: %d sorts, want 1", by, sorts)
				}
				if len(moves) != 0 {
					t.Errorf("moved by %v: column moved %+v, want none", by, moves)
				}
			})
		}
	}
}

// TestDataTableHeaderDragMovesColumn drags a movable column's title past its
// slop: the column still moves and takes no sort press.
func TestDataTableHeaderDragMovesColumn(t *testing.T) {
	for _, form := range tablePressForms {
		t.Run(form.name, func(t *testing.T) {
			sorts := 0
			var moves []datatable.ColumnMove
			app := tablePressApp(t, form.env, &sorts, &moves)
			v := app.Find("text:ColA")
			at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
			f := app.TouchWith("text:ColA", at, core.PointerState{Pointer: form.pointer})
			f.Move(core.Point{X: at.X + 20, Y: at.Y})
			f.Move(core.Point{X: at.X + 150, Y: at.Y})
			f.Lift()
			app.Settle()
			if len(moves) != 1 || moves[0].Key != "a" || moves[0].From != 0 || moves[0].To == 0 {
				t.Errorf("a drag moved %+v, want column a moved right", moves)
			}
			if sorts != 0 {
				t.Errorf("a drag sorted %d times, want 0", sorts)
			}
		})
	}
}

func tablePointName(p core.Point) string {
	switch p {
	case (core.Point{}):
		return "still"
	case (core.Point{X: 2, Y: 1}):
		return "x2y1"
	case (core.Point{X: 6, Y: 1}):
		return "x6y1"
	}
	return "moved"
}
