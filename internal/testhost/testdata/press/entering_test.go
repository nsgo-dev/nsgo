package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

// A dialog fades in from nothing, and takes presses in the step after the one that opened it, also in an app that asks for a frame rate and draws all the time, as a game does.
func TestPressInADialogThatHasJustOpened(t *testing.T) {
	var open *core.Signal[bool]
	pressed := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 30})
		var frame func()
		frame = func() { cx.RequestAnimationFrame(func(time.Time) { frame() }) }
		frame()
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{TestID: "open", Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}, OnPress: func(core.PressEvent) { open.Set(true) }},
			ui.AlertDialog{Open: open.Get, TestID: "confirm", Title: "Remove?", Actions: []ui.AlertAction{
				{Text: "Remove", TestID: "yes", OnPress: func() { pressed++; open.Set(false) }},
			}},
		}}
	}, nsgotest.Size(400, 300))
	for want := 1; want <= 2; want++ {
		app.Press("id:open")
		app.Press("id:yes")
		if pressed != want {
			t.Fatalf("the dialog's button took %d presses, want %d", pressed, want)
		}
		app.WaitForGone("id:yes", 5*time.Second)
	}
}

// What App.Post shows has had no step to take its first frame: the next step takes it, before it presses.
func TestPressInADialogThatAPostOpened(t *testing.T) {
	var open *core.Signal[bool]
	pressed := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return ui.AlertDialog{Open: open.Get, TestID: "confirm", Title: "Remove?", Actions: []ui.AlertAction{
			{Text: "Remove", TestID: "yes", OnPress: func() { pressed++; open.Set(false) }},
		}}
	}, nsgotest.Size(400, 300))
	for want := 1; want <= 2; want++ {
		app.Post(func() { open.Set(true) })
		app.WaitFor("id:yes", 5*time.Second)
		app.Press("id:yes")
		if pressed != want {
			t.Fatalf("the dialog's button took %d presses, want %d", pressed, want)
		}
		app.WaitForGone("id:yes", 5*time.Second)
	}
}
