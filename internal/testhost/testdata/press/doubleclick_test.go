package press_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

// opener is a button near the top left corner that opens one of openedPopups, whose content is a small box in it, away from the button. One app shows them in turn, as the web and phones start one a test.
type opener struct {
	app            *nsgotest.App
	open           *core.Signal[bool]
	which          *core.Signal[int]
	button, inside *core.Ref
	reasons        []base.Reason
}

func (o *opener) changed(open bool, r base.Reason) {
	o.reasons = append(o.reasons, r)
	o.open.Set(open)
}

func startOpener(t *testing.T, opts ...nsgotest.Option) *opener {
	o := &opener{button: new(core.Ref), inside: new(core.Ref)}
	o.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		o.open, o.which = core.NewSignal(cx, false), core.NewSignal(cx, 0)
		nodes := []core.Node{core.View{Ref: o.button, TestID: "open", Role: core.RoleButton,
			Style:   core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(70), Width: core.Pt(80), Height: core.Pt(40)},
			OnPress: func(core.PressEvent) { o.open.Set(true) }}}
		for i, p := range openedPopups {
			nodes = append(nodes, core.Show{When: func() bool { return o.which.Get() == i }, Then: func(cx *core.Scope) core.Node {
				return p.popup(cx, o, core.View{Ref: o.inside, TestID: "inside", Role: core.RoleButton, Style: core.Style{Width: core.Pt(60), Height: core.Pt(40)},
					OnPress: func(core.PressEvent) { o.open.Set(false) }})
			}})
		}
		return core.View{Style: core.Style{FlexGrow: 1}, Children: nodes}
	}, append(opts, nsgotest.Size(400, 400))...)
	return o
}

// show closes what is open and has the button open openedPopups[i], past any double click.
func (o *opener) show(i int) {
	o.app.Post(func() {
		o.open.Set(false)
		o.which.Set(i)
		o.reasons = nil
	})
	o.app.Advance(4 * time.Second)
}

// pressAgain presses where the button's middle is, on what covers it now.
func (o *opener) pressAgain(t *testing.T, app *nsgotest.App) {
	t.Helper()
	var at core.Point
	app.Post(func() {
		b, _ := o.button.Bounds()
		in, _ := o.inside.Bounds()
		at = core.Point{X: b.Origin.X + b.Size.Width/2 - in.Origin.X, Y: b.Origin.Y + b.Size.Height/2 - in.Origin.Y}
	})
	app.Settle()
	app.PressAt("id:inside", at)
}

// The popups a double click's first click opens under its second.
var openedPopups = []struct {
	name   string
	reason base.Reason
	popup  func(cx *core.Scope, o *opener, content core.Node) core.Node
}{
	{"base.Dialog", base.ReasonBackdropPress, func(_ *core.Scope, o *opener, content core.Node) core.Node {
		return base.Dialog{Open: o.open.Get, OnOpenChange: o.changed, BackdropStyle: core.Style{Background: core.RGBA(0, 0.3)}, Children: []core.Node{content}}
	}},
	{"ui.Dialog", base.ReasonBackdropPress, func(_ *core.Scope, o *opener, content core.Node) core.Node {
		return ui.Dialog{Title: "Rename", Open: o.open.Get, OnOpenChange: o.changed, Children: []core.Node{content}}
	}},
	{"base.Sheet", base.ReasonBackdropPress, func(_ *core.Scope, o *opener, content core.Node) core.Node {
		return base.Sheet{Open: o.open.Get, OnOpenChange: o.changed, BackdropStyle: core.Style{Background: core.RGBA(0, 0.3)}, Children: []core.Node{content}}
	}},
	{"drawer", base.ReasonBackdropPress, func(_ *core.Scope, o *opener, content core.Node) core.Node {
		return base.Sheet{Open: o.open.Get, OnOpenChange: o.changed, Side: core.PlaceRight, Children: []core.Node{content}}
	}},
	// Another button than its own trigger opens it, which the second click is outside of.
	{"base.Popover", base.ReasonPressOutside, func(_ *core.Scope, o *opener, content core.Node) core.Node {
		return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(200), Top: core.Pt(200)}, Children: []core.Node{
			base.Popover{Open: o.open.Get, OnOpenChange: o.changed, Trigger: core.Text{Content: "More"}, Children: []core.Node{content}},
		}}
	}},
}

// slowClicks has a double click take up to three seconds, so a step's own time between its clicks does not matter.
func slowClicks(idiom core.Idiom) nsgotest.Option {
	return nsgotest.Environment(core.Environment{Idiom: idiom, HardwareKeyboard: idiom == core.IdiomDesktop, DoubleClickInterval: 3 * time.Second})
}

// onIdioms runs test with a desktop's mouse and a phone's finger headless, and with the device's own on a target.
func onIdioms(t *testing.T, test func(t *testing.T, clicks nsgotest.Option)) {
	if nsgotest.Target() != "" {
		test(t, slowClicks(core.IdiomDesktop))
		return
	}
	t.Run("desktop", func(t *testing.T) { test(t, slowClicks(core.IdiomDesktop)) })
	t.Run("phone", func(t *testing.T) { test(t, slowClicks(core.IdiomPhone)) })
}

func TestDoubleClickKeepsWhatItOpened(t *testing.T) {
	o := startOpener(t)
	for i, c := range openedPopups {
		o.show(i)
		o.app.DoublePress("id:open")
		o.app.Advance(time.Second)
		if !o.app.Exists("inside") {
			t.Errorf("%s: a double click left it closed, for %v", c.name, o.reasons)
		}
	}
}

// The clicks after the one that opened it leave it open, and a deliberate press at the same place later closes it.
func TestPressOutsideAfterADoubleClickCloses(t *testing.T) {
	onIdioms(t, func(t *testing.T, clicks nsgotest.Option) {
		o := startOpener(t, clicks)
		for i, c := range openedPopups {
			o.show(i)
			o.app.Press("id:open")
			for range 2 {
				if o.app.Exists("inside") {
					o.pressAgain(t, o.app)
				}
			}
			if !o.app.Exists("inside") || len(o.reasons) != 0 {
				t.Errorf("%s: the clicks after the one that opened it asked to close it: %v", c.name, o.reasons)
				continue
			}
			o.app.Advance(4 * time.Second)
			o.pressAgain(t, o.app)
			o.app.Advance(time.Second)
			// A desktop's popover lets the press go on to the button, which opens it again.
			if len(o.reasons) != 1 || o.reasons[0] != c.reason || c.reason == base.ReasonBackdropPress && o.app.Exists("inside") {
				t.Errorf("%s: a later press outside asked %v and left it open: %v; want one %v", c.name, o.reasons, o.app.Exists("inside"), c.reason)
			}
		}
	})
}

// What closes a dialog other than a press where the double click was works at once.
func TestQuickPressesElsewhereCloseADialog(t *testing.T) {
	o := startOpener(t, slowClicks(core.IdiomDesktop))
	for _, c := range []struct {
		name  string
		close func()
	}{
		{"the backdrop elsewhere", func() { o.app.PressAt("id:inside", core.Point{X: 30, Y: 100}) }},
		{"the dialog's button", func() { o.app.Press("id:inside") }},
		{"back", o.app.Back},
	} {
		o.show(0)
		o.app.Press("id:open")
		c.close()
		o.app.Advance(time.Second)
		if o.app.Exists("inside") {
			t.Errorf("%s left the dialog open", c.name)
		}
	}
}

// A dialog's own button under the second click takes it.
func TestDoubleClickReachesTheDialogsButton(t *testing.T) {
	closed := false
	fill := core.Style{Width: core.Pt(300), Height: core.Pt(200)}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, false)
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, Children: []core.Node{
			core.View{TestID: "open", Style: fill, OnPress: func(core.PressEvent) { open.Set(true) }},
			base.Dialog{Open: open.Get, OnOpenChange: func(on bool, _ base.Reason) { open.Set(on) }, Children: []core.Node{
				core.View{TestID: "close", Style: fill, OnPress: func(core.PressEvent) { closed = true; open.Set(false) }},
			}},
		}}
	}, slowClicks(core.IdiomDesktop), nsgotest.Size(400, 400))
	app.Press("id:open")
	app.Press("id:close")
	app.Advance(time.Second)
	if !closed || app.Exists("close") {
		t.Fatal("the dialog's button ignored the second click")
	}
}

// A popover's own trigger opens it and closes it, also through the layer that takes a touch outside.
func TestDoubleClickTogglesAPopoversTrigger(t *testing.T) {
	onIdioms(t, func(t *testing.T, clicks nsgotest.Option) {
		var asked []bool
		var trigger, inside core.Ref
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(100)}, Children: []core.Node{
				base.Popover{Trigger: core.View{Ref: &trigger, TestID: "trigger", Style: core.Style{Width: core.Pt(80), Height: core.Pt(40)}},
					OnOpenChange: func(open bool, _ base.Reason) { asked = append(asked, open) },
					Children:     []core.Node{core.View{Ref: &inside, TestID: "inside", Style: core.Style{Width: core.Pt(60), Height: core.Pt(40)}}}},
			}}
		}, clicks, nsgotest.Size(400, 400))
		app.Press("id:trigger")
		o := &opener{button: &trigger, inside: &inside}
		o.pressAgain(t, app)
		app.Advance(time.Second)
		if len(asked) != 2 || !asked[0] || asked[1] {
			t.Fatalf("a double click asked for %v, want it to open and close", asked)
		}
	})
}
