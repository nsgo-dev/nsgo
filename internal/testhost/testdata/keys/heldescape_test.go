package keys_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// skipHeldEscape skips the targets whose Escape does not repeat or go back.
func skipHeldEscape(t *testing.T) {
	switch nsgotest.Target() {
	case "android", "ios", "ios_simulator", "tvos_simulator":
		t.Skip("the system reports a held Back once, and a held Escape goes nowhere")
	}
}

// startDialogs opens a dialog over another, each holding what content makes for its id.
func startDialogs(t *testing.T, content func(id string) core.Node, opts ...nsgotest.Option) *nsgotest.App {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dialog := func(id string, children ...core.Node) core.Node {
			open := core.NewSignal(cx, true)
			return base.Dialog{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) }, Children: append([]core.Node{content(id)}, children...)}
		}
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{dialog("lower", dialog("upper"))}}
	}, append(opts, nsgotest.Size(300, 200))...)
	app.Advance(time.Second)
	if !app.Exists("id:upper") || !app.Exists("id:lower") {
		t.Fatalf("the dialogs did not open\n%s", app.Dump())
	}
	return app
}

// holdEscape holds Escape through three repeats, then checks that it closed the upper dialog alone and that pressing it again closes the lower.
func holdEscape(t *testing.T, app *nsgotest.App) {
	app.KeyDown("escape")
	app.Advance(time.Second)
	for range 3 {
		app.KeyDown("escape")
	}
	app.Advance(time.Second)
	if app.Exists("id:upper") || !app.Exists("id:lower") {
		t.Fatalf("a held Escape left the upper dialog open: %t, the lower: %t; want the upper closed alone", app.Exists("id:upper"), app.Exists("id:lower"))
	}
	app.KeyUp("escape")
	app.Key("escape")
	app.Advance(time.Second)
	if app.Exists("id:lower") {
		t.Fatal("Escape pressed again left the lower dialog open")
	}
}

// One press of Escape closes one layer, however long it is held.
func TestHeldEscapeClosesOneDialog(t *testing.T) {
	skipHeldEscape(t)
	holdEscape(t, startDialogs(t, func(id string) core.Node {
		return core.View{TestID: id, Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}, OnPress: func(core.PressEvent) {}}
	}))
}

// The dialogs' focused fields hear Escape first.
func TestHeldEscapeInAFieldClosesOneDialog(t *testing.T) {
	skipHeldEscape(t)
	holdEscape(t, startDialogs(t, func(id string) core.Node {
		return core.Input{TestID: id, AutoFocus: true, Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}}
	}))
}

// The press that takes the pointer's lock away closes nothing, nor do its repeats.
func TestHeldEscapeThatUnlocksThePointerClosesNothing(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("a test window often cannot lock the pointer; Linux's TestX11PointerLock covers the same")
	}
	var ref core.Ref
	app := startDialogs(t, func(id string) core.Node {
		v := core.View{TestID: id, Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}, OnPress: func(core.PressEvent) {}}
		if id == "upper" {
			v.Ref = &ref
		}
		return v
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSLinux, CanLockPointer: true}))
	app.Post(func() { ref.LockPointer() })
	app.Advance(time.Second)
	locked := false
	app.Post(func() { locked = ref.PointerLocked() })
	app.Settle()
	if !locked {
		t.Fatal("the pointer did not lock")
	}
	for range 3 {
		app.KeyDown("escape")
	}
	app.Advance(time.Second)
	if !app.Exists("id:upper") {
		t.Fatal("the repeats of the Escape that unlocked the pointer closed the dialog")
	}
	app.KeyUp("escape")
	app.Key("escape")
	app.Advance(time.Second)
	if app.Exists("id:upper") || !app.Exists("id:lower") {
		t.Fatal("Escape pressed again did not close the upper dialog alone")
	}
}

// A binding with Repeat still fires on every repeat of Escape.
func TestHeldEscapeRepeatsABinding(t *testing.T) {
	skipHeldEscape(t)
	fired := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.OnKeyWith("escape", core.KeyOptions{Repeat: true}, func() { fired++ })
		return core.View{TestID: "root", Style: core.Style{FlexGrow: 1}}
	}, nsgotest.Size(300, 200))
	for range 4 {
		app.KeyDown("escape")
	}
	app.Settle()
	if fired != 4 {
		t.Fatalf("the binding fired %d times for a press and three repeats, want 4", fired)
	}
}
