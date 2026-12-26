package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Every button's press outside an overlay is reported, and none inside it.
func TestEveryButtonPressesOutside(t *testing.T) {
	desktopPointer(t)
	outside := 0
	box := func(left, top core.Points) core.Style {
		return core.Style{Position: core.Absolute, Left: core.Pt(left), Top: core.Pt(top), Width: core.Pt(100), Height: core.Pt(60)}
	}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		anchor := new(core.Ref)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{Ref: anchor, Style: box(10, 10)},
			// It hears its buttons, so the side ones do not navigate.
			core.View{TestID: "away", Style: box(250, 200), OnMouseDown: func(core.MouseButtonEvent) {}},
			core.Overlay{Anchor: anchor, Placement: core.PlaceBottom, Align: core.AlignStart,
				OnPressOutside: func(core.Point) { outside++ },
				Children: []core.Node{core.View{TestID: "inside", Style: core.Style{Width: core.Pt(100), Height: core.Pt(60)},
					OnMouseDown: func(core.MouseButtonEvent) {}}}},
		}}
	}, nsgotest.Size(400, 300))
	for _, b := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonRight, core.MouseButtonMiddle, core.MouseButtonBack, core.MouseButtonForward} {
		for want, id := range []string{"inside", "away"} {
			outside = 0
			app.MouseDown(id, b)
			app.MouseUp(id, b)
			app.Settle()
			if outside != want {
				t.Errorf("a %s press on %s reported %d presses outside, want %d", b, id, outside, want)
			}
		}
	}
}

// A press of the side button that goes back closes the overlay alone, whether the platform goes back or only reports the press.
func TestSideButtonClosesOneLayer(t *testing.T) {
	desktopPointer(t)
	var dialog, overlay *core.Signal[bool]
	size := core.Style{Width: core.Pt(100), Height: core.Pt(30)}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dialog, overlay = core.NewSignal(cx, true), core.NewSignal(cx, true)
		anchor := new(core.Ref)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			base.Dialog{Open: dialog.Get, OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) }, Children: []core.Node{
				core.View{TestID: "in-dialog", Style: core.Style{Width: core.Pt(300), Height: core.Pt(40)}},
				core.View{Ref: anchor, Style: size},
				core.Show{When: overlay.Get, Then: func(*core.Scope) core.Node {
					return core.Overlay{Anchor: anchor, Placement: core.PlaceBottom,
						OnPressOutside: func(core.Point) { overlay.Set(false) },
						OnCancel:       func() { overlay.Set(false) },
						Children:       []core.Node{core.View{TestID: "in-overlay", Style: size}}}
				}},
			}},
		}}
	}, nsgotest.Size(400, 300))
	app.Advance(time.Second)
	app.MouseDown("in-dialog", core.MouseButtonBack)
	app.MouseUp("in-dialog", core.MouseButtonBack)
	app.Advance(time.Second)
	if app.Exists("in-overlay") || !app.Exists("in-dialog") {
		t.Errorf("one press left the overlay open: %v, the dialog: %v; want the dialog alone", app.Exists("in-overlay"), app.Exists("in-dialog"))
	}
}
