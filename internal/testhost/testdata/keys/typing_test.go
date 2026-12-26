package keys_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The first key of what the user types takes the focus to the field core.FocusOnTyping names and lands in it, while keys that type nothing, bindings, a focused view and a modal keep theirs.
func TestTypingFocusesTheField(t *testing.T) {
	switch nsgotest.Target() {
	case "", "macos", "windows", "linux", "web":
	default:
		t.Skip("no key takes the focus to a field here")
	}
	var app *nsgotest.App
	var bound, pressed int
	var field, button core.Ref
	var modal, off *core.Signal[bool]
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		modal, off = core.NewSignal(cx, false), core.NewSignal(cx, false)
		cx.FocusOnTyping(&field)
		cx.OnKey("j", func() { bound++ })
		row := core.Style{Width: core.Pt(240), Height: core.Pt(40)}
		return core.View{Children: []core.Node{
			core.Input{TestID: "field", Ref: &field, Style: row, Disabled: off.Get},
			core.View{TestID: "button", Ref: &button, Style: row, OnPress: func(core.PressEvent) { pressed++ }},
			core.Show{When: modal.Get, Then: func(*core.Scope) core.Node {
				return core.Modal{Children: []core.Node{core.View{TestID: "dialog", Style: row}}}
			}},
		}}
	}, desktopEnv, nsgotest.Size(300, 160))
	leave := func() {
		t.Helper()
		app.Post(func() { field.Blur(); button.Blur() })
		app.Settle()
	}
	check := func(when, text string, focused bool) {
		t.Helper()
		app.Settle()
		if v := app.Find("id:field"); v.Text != text || v.Focused != focused {
			t.Fatalf("%s: the field has %q and its focus is %v, want %q and %v", when, v.Text, v.Focused, text, focused)
		}
	}

	leave()
	for _, key := range []string{"j", "space", "down", "f6", "ctrl+k"} {
		app.Key(key)
	}
	check("a binding and keys that type no text", "", false)
	if bound != 1 {
		t.Fatalf("the binding ran %d times, want once", bound)
	}

	app.Key("a")
	check("the first key", "a", true)
	app.Key("j")
	app.Key("b")
	check("the keys after it", "ajb", true)
	if bound != 1 {
		t.Fatal("the binding took a key from the field")
	}

	leave()
	app.Key("c")
	check("back from nothing focused", "ajbc", true)

	app.Post(button.Focus)
	app.Settle()
	app.Key("d")
	check("a button has the focus", "ajbc", false)

	leave()
	app.Post(func() { off.Set(true) })
	app.Settle()
	app.Key("e")
	check("a disabled field", "ajbc", false)
	app.Post(func() { off.Set(false); modal.Set(true) })
	app.WaitFor("id:dialog", 5*time.Second)
	app.Key("f")
	check("a modal covers the field", "ajbc", false)
	app.Post(func() { modal.Set(false) })
	app.WaitForGone("id:dialog", 5*time.Second)
	leave()
	app.Key("g")
	check("the modal went", "ajbcg", true)
}
