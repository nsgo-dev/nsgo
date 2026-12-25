package base

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// box gives a control a size, without which it is no keyboard stop.
var box = core.Style{Width: core.Pt(20), Height: core.Pt(20)}

func TestButtonWithoutActionKeepsItsPressAndFocus(t *testing.T) {
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return Button{TestID: "button", Style: core.Style{Width: core.Pt(100), Height: core.Pt(30)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
	app.Key("Tab")
	if !app.Find("id:button").Focused {
		t.Fatal("a button without an action is not a keyboard stop")
	}
	app.Key("Space")
	app.Press("id:button")
}

// A button keeps the pressed or checked state the app gives it beside its own selected state.
func TestButtonKeepsTheAppsAccessibilityState(t *testing.T) {
	var on *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on = core.NewSignal(cx, false)
		yes := func() bool { return true }
		return core.View{Children: []core.Node{
			Button{TestID: "toggle", Style: box, Pressed: yes, Selected: on.Get},
			Button{TestID: "radio", Style: box, Role: core.RoleRadio, Checked: yes, Busy: on.Get},
		}}
	})
	for _, v := range []bool{false, true} {
		on.Set(v)
		app.Settle()
		if p := app.Find("id:toggle").Props; !p.Pressed || p.Selected != v {
			t.Errorf("toggle pressed = %v and selected = %v, want true and %v", p.Pressed, p.Selected, v)
		}
		if p := app.Find("id:radio").Props; !p.Checked || p.Role != core.RoleRadio || p.Busy != v {
			t.Errorf("radio checked = %v and busy = %v, want true and %v", p.Checked, p.Busy, v)
		}
	}
}

// Controls hear the focus come in and leave, without a view around each.
func TestControlsHearTheFocusComeInAndLeave(t *testing.T) {
	var log []string
	in := func(id string) func() { return func() { log = append(log, id+" in") } }
	out := func(id string) func() { return func() { log = append(log, id+" out") } }
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{
			Button{Style: box, OnFocusIn: in("button"), OnFocusOut: out("button")},
			Toggle{Style: box, OnFocusIn: in("toggle"), OnFocusOut: out("toggle")},
			MenuButton{Style: box, OnFocusIn: in("menubutton"), OnFocusOut: out("menubutton")},
			Link{Style: box, OnFocusIn: in("link"), OnFocusOut: out("link")},
			Checkbox{Style: box, OnFocusIn: in("checkbox"), OnFocusOut: out("checkbox")},
			Switch{Style: box, OnFocusIn: in("switch"), OnFocusOut: out("switch")},
			HoverCard{OnFocusIn: in("hovercard"), OnFocusOut: out("hovercard"), Trigger: Button{Style: box}},
			Button{Style: box},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	var want []string
	for i, id := range []string{"button", "toggle", "menubutton", "link", "checkbox", "switch", "hovercard", ""} {
		app.Key("Tab")
		app.Settle()
		if i > 0 {
			want = append(want, []string{"button", "toggle", "menubutton", "link", "checkbox", "switch", "hovercard"}[i-1]+" out")
		}
		if id != "" {
			want = append(want, id+" in")
		}
	}
	slices.Sort(want)
	slices.Sort(log)
	if !slices.Equal(log, want) {
		t.Fatalf("heard %q, want %q", log, want)
	}
}
