package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A sheet the page opens while a dialog shows is above the dialog: its buttons take presses, and Escape closes it, then the dialog, whose buttons work again in between.
func TestPageSheetOverADialog(t *testing.T) {
	switch nsgotest.Target() {
	case "android", "ios_simulator", "ios":
		t.Skip("covers the desktops' and the web's own press routing")
	}
	var dialog, sheet *core.Signal[bool]
	inSheet, inDialog := 0, 0
	button := func(id string, press func()) core.Node {
		return core.View{TestID: id, Role: core.RoleButton, Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}, OnPress: func(core.PressEvent) { press() }}
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dialog, sheet = core.NewSignal(cx, true), core.NewSignal(cx, false)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			base.Dialog{Open: dialog.Get, OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) }, Children: []core.Node{
				button("in-dialog", func() { inDialog++ }),
			}},
			base.Sheet{Open: sheet.Get, OnOpenChange: func(open bool, _ base.Reason) { sheet.Set(open) }, Children: []core.Node{
				button("in-sheet", func() { inSheet++ }),
			}},
		}}
	}, nsgotest.Size(400, 300))
	app.Press("in-dialog")
	app.Post(func() { sheet.Set(true) })
	app.Advance(time.Second)
	app.Press("in-sheet")
	if inSheet != 1 {
		t.Errorf("the sheet's button took %d presses, want 1", inSheet)
	}
	app.Key("escape")
	app.Advance(time.Second)
	if app.Exists("in-sheet") || !app.Exists("in-dialog") {
		t.Fatalf("the first Escape did not close the sheet alone\n%s", app.Dump())
	}
	app.Press("in-dialog")
	if inDialog != 2 {
		t.Errorf("the dialog's button took %d presses, want 2", inDialog)
	}
	app.Key("escape")
	app.Advance(time.Second)
	if app.Exists("in-dialog") {
		t.Fatal("the second Escape left the dialog open")
	}
}
