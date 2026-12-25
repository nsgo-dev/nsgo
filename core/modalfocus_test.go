package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// focusedOnOpen opens a modal over children and returns the TestID its commits ask the platform to focus last, "" for none.
func focusedOnOpen(t *testing.T, env Environment, modal Modal) (string, *host) {
	t.Helper()
	var open *Signal[bool]
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		open = NewSignal(cx, false)
		return View{Children: []Node{
			View{TestID: "page", OnPress: func(PressEvent) {}},
			// The modal is a focus scope of its own: the disabled view it is declared in does not disable it.
			View{Disabled: func() bool { return true }, Children: []Node{Show{When: open.Get, Then: func(*Scope) Node { return modal }}}},
		}}
	})
	h.root.Env().set(env)
	h.commit()
	h.drain()
	open.Set(true)
	got := ""
	for range 3 {
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemFocus {
				got = h.tree.nodes[it.ID].props.TestID
			}
		}
		h.drain()
	}
	return got, h
}

func TestModalFocusesItsFirstEnabledControl(t *testing.T) {
	desktop := Environment{OS: OSMacOS, Idiom: IdiomDesktop}
	press := func(PressEvent) {}
	yes := func() bool { return true }
	ok := View{TestID: "ok", OnPress: press}
	for _, c := range []struct {
		name  string
		env   Environment
		modal Modal
		want  string
	}{
		{"first control", desktop, Modal{Children: []Node{Text{Content: "Sure?"}, ok, View{TestID: "no", OnPress: press}}}, "ok"},
		{"browser", Environment{OS: OSWeb, Idiom: IdiomDesktop}, Modal{Children: []Node{ok}}, "ok"},
		{"phone", Environment{OS: OSIOS, Idiom: IdiomPhone}, Modal{Children: []Node{ok}}, ""},
		{"opted out", desktop, Modal{NoAutoFocus: true, Children: []Node{ok}}, ""},
		{"no control", desktop, Modal{Children: []Node{Text{Content: "Hi"}}}, ""},
		{"disabled control", desktop, Modal{Children: []Node{View{TestID: "off", Disabled: yes, OnPress: press}, ok}}, "ok"},
		{"in a disabled view", desktop, Modal{Children: []Node{View{Disabled: yes, Children: []Node{View{TestID: "off", OnPress: press}, Input{TestID: "field"}}}, ok}}, "ok"},
		{"kept out of the stops", desktop, Modal{Children: []Node{View{TestID: "backdrop", NoFocus: true, OnPress: press}, ok}}, "ok"},
		{"hidden", desktop, Modal{Children: []Node{View{TestID: "gone", Style: Style{Display: DisplayNone}, OnPress: press}, ok}}, "ok"},
		{"AutoFocus field", desktop, Modal{Children: []Node{ok, Input{TestID: "field", AutoFocus: true}}}, "field"},
		{"disabled AutoFocus field", desktop, Modal{Children: []Node{Input{TestID: "field", AutoFocus: true, Disabled: yes}, ok}}, "ok"},
		{"AutoFocus field in a disabled view", desktop, Modal{Children: []Node{View{Disabled: yes, Children: []Node{Input{TestID: "field", AutoFocus: true}}}, ok}}, "ok"},
		{"a modal over it", desktop, Modal{Children: []Node{ok, Modal{Children: []Node{View{TestID: "inner", OnPress: press}}}}}, "inner"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := focusedOnOpen(t, c.env, c.modal); got != c.want {
				t.Fatalf("opening focused %q, want %q", got, c.want)
			}
		})
	}
}

// An app that focuses something as the modal opens keeps it, whichever comes first.
func TestModalLeavesTheFocusTheAppAsksFor(t *testing.T) {
	second := &Ref{}
	got, _ := focusedOnOpen(t, Environment{OS: OSWindows, Idiom: IdiomDesktop}, Modal{Children: []Node{
		View{TestID: "first", OnPress: func(PressEvent) {}},
		Func(func(cx *Scope) Node {
			cx.Post(second.Focus)
			return View{TestID: "second", Ref: second, OnPress: func(PressEvent) {}}
		}),
	}})
	if got != "second" {
		t.Fatalf("opening focused %q, want second", got)
	}
}

// The control an opening modal focuses shows no tooltip, which would take the first Escape; one the keyboard moves to does.
func TestModalFocusShowsNoTooltip(t *testing.T) {
	got, h := focusedOnOpen(t, Environment{OS: OSMacOS, Idiom: IdiomDesktop}, Modal{Children: []Node{
		View{TestID: "a", Tooltip: Text{Content: "A"}, OnPress: func(PressEvent) {}},
		View{TestID: "b", Tooltip: Text{Content: "B"}, OnPress: func(PressEvent) {}},
	}})
	if got != "a" {
		t.Fatalf("opening focused %q, want a", got)
	}
	focus := func(id string) {
		h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find(id).id})
		h.commit()
	}
	focus("a")
	if h.tree.focusHint != nil {
		t.Fatal("the control the modal focused shows its tooltip")
	}
	focus("b")
	if h.tree.focusHint != h.find("b") {
		t.Fatal("the control the keyboard moved to shows no tooltip")
	}
}

func TestDisabledAutoFocusInputAsksForNoFocus(t *testing.T) {
	yes := func() bool { return true }
	for _, n := range []Node{
		Input{AutoFocus: true, Disabled: yes},
		View{Disabled: yes, Children: []Node{Input{AutoFocus: true}}},
	} {
		h := newHost(t, Size{Width: 100, Height: 100}, func(*Scope) Node { return n })
		if b := h.commit(); command(b, driver.ItemFocus) != nil {
			t.Errorf("%T asked for the focus", n)
		}
	}
}
