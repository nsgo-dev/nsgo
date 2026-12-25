package nsgotest_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A scroll view hidden with its ancestor is laid out at no size. It keeps its offset and reports no scroll, as on the platforms, so a press after it shows again meets the view at that offset.
func TestScrollKeepsItsOffsetWhileHidden(t *testing.T) {
	var hidden *core.Signal[bool]
	var rows *core.Signal[int]
	var scrolls []core.Points
	pressed := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		hidden, rows = core.NewSignal(cx, false), core.NewSignal(cx, 700)
		return core.View{
			StyleFunc: func() core.Style {
				s := core.Style{Height: core.Pt(200), Direction: core.Column}
				if hidden.Get() {
					s.Display = core.DisplayNone
				}
				return s
			},
			Children: []core.Node{core.Scroll{
				TestID:   "list",
				Style:    core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0)},
				OnScroll: func(e core.ScrollEvent) { scrolls = append(scrolls, e.Offset.Y) },
				Children: []core.Node{
					core.View{StyleFunc: func() core.Style { return core.Style{Height: core.Pt(core.Points(rows.Get()))} }},
					core.View{TestID: "last", OnPress: func(core.PressEvent) { pressed++ }, Style: core.Style{Height: core.Pt(40)}},
				},
			}},
		}
	}, nsgotest.Size(300, 200))

	offset := func(want core.Points) {
		t.Helper()
		if got := app.Find("id:list").Offset.Y; got != want {
			t.Fatalf("the list is at %v, want %v", got, want)
		}
	}
	app.ScrollTo("id:list", core.Point{Y: 500})
	offset(500)
	scrolls = nil

	app.Post(func() { hidden.Set(true) })
	app.Settle()
	app.Post(func() { hidden.Set(false) })
	app.Settle()
	offset(500)
	if len(scrolls) > 0 {
		t.Fatalf("hiding and showing the list reported scrolls to %v", scrolls)
	}
	app.Press("id:last")
	if pressed != 1 {
		t.Fatalf("the last row was pressed %d times, want 1", pressed)
	}

	// What became shorter while it was hidden ends it at its new end once it shows.
	app.Post(func() { hidden.Set(true) })
	app.Settle()
	app.Post(func() { rows.Set(360) })
	app.Settle()
	app.Post(func() { hidden.Set(false) })
	app.Settle()
	offset(200)
}
