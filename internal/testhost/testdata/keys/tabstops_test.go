package keys_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// desktopEnv is the headless model's environment, whose platforms focus controls. A target keeps its own.
var desktopEnv = nsgotest.Environment(core.Environment{OS: core.OSMacOS})

// stops are a tree's controls, which record which of them has the focus.
type stops struct {
	focused atomic.Value
	first   core.Ref
}

func (s *stops) view(id string) core.View {
	v := core.View{TestID: id, Label: id, Style: stopStyle, OnPress: func(core.PressEvent) {},
		OnFocus: func() { s.focused.Store(id) }, OnBlur: func() { s.focused.CompareAndSwap(id, "") }}
	if id == "first" {
		v.Ref = &s.first
	}
	return v
}

// start gives the focus to the view "first".
func (s *stops) start(t *testing.T, app *nsgotest.App) {
	t.Helper()
	if nsgotest.Target() == "android" {
		app.Post(s.first.Focus) // App.Focus takes only text fields there
	} else {
		app.Focus("id:first")
	}
	s.want(t, app, "first", "before Tab")
}

func (s *stops) input(id string) core.Input {
	return core.Input{TestID: id, Style: stopStyle,
		OnFocus: func() { s.focused.Store(id) }, OnBlur: func() { s.focused.CompareAndSwap(id, "") }}
}

var stopStyle = core.Style{Width: core.Pt(180), Height: core.Pt(30)}

// want waits for the focus to come to id, "" for none, as some backends report it a turn late.
func (s *stops) want(t *testing.T, app *nsgotest.App, id, when string) {
	t.Helper()
	for range 40 {
		app.Settle()
		if got, _ := s.focused.Load().(string); got == id {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Errorf("%s: the focus is on %q, want %q", when, s.focused.Load(), id)
}

func TestTabSkipsControlsInADisabledView(t *testing.T) {
	s := new(stops)
	var off *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		off = core.NewSignal(cx, true)
		return core.View{Children: []core.Node{
			s.view("first"),
			core.View{Disabled: off.Get, Children: []core.Node{core.View{Children: []core.Node{s.view("under"), s.input("field")}}}},
			s.view("last"),
		}}
	}, nsgotest.Size(300, 300), desktopEnv)
	s.start(t, app)
	app.Key("tab")
	s.want(t, app, "last", "Tab past a disabled view")
	app.Post(func() { off.Set(false) })
	app.Settle()
	app.Key("shift+tab")
	s.want(t, app, "field", "Shift+Tab into the view once enabled")
	app.Key("shift+tab")
	s.want(t, app, "under", "Shift+Tab again")
	app.Post(func() { off.Set(true) })
	app.Settle()
	s.want(t, app, "", "disabling the view around the focused one")
}

func TestTabStopsAtAReadonlyField(t *testing.T) { tabToReadonly(t, false) }

func TestTabStopsAtAReadonlyFieldInAScope(t *testing.T) { tabToReadonly(t, true) }

func tabToReadonly(t *testing.T, scope bool) {
	t.Helper()
	s := new(stops)
	var selected atomic.Value
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		f := s.input("readonly")
		f.OnSelectionChange = func(r core.TextRange) { selected.Store(r) }
		f.Readonly, f.DefaultValue = true, "text"
		return core.View{FocusScope: scope, Children: []core.Node{s.view("first"), f, s.view("last")}}
	}, nsgotest.Size(300, 300), desktopEnv)
	s.start(t, app)
	app.Key("tab")
	s.want(t, app, "readonly", "Tab from first")
	if nsgotest.Target() == "macos" {
		// AppKit selects the text of a field Tab reaches, so Command+C copies it.
		if got, _ := selected.Load().(core.TextRange); got != (core.TextRange{Start: 0, End: 4}) {
			t.Errorf("Tab selected %+v of the field, want all of it", got)
		}
	}
	app.Key("tab")
	s.want(t, app, "last", "Tab from the field")
}

// A modal is a focus scope of its own, which the disabled view that opened it does not disable.
func TestTabMovesInAModalOfADisabledView(t *testing.T) {
	s := new(stops)
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{
			s.view("under"),
			core.View{Disabled: func() bool { return true }, Children: []core.Node{
				core.Modal{NoAutoFocus: true, Children: []core.Node{s.view("first"), s.input("field"), s.view("last")}},
			}},
		}}
	}, nsgotest.Size(300, 300), desktopEnv)
	s.start(t, app)
	for _, id := range []string{"field", "last"} {
		app.Key("tab")
		s.want(t, app, id, "Tab in the modal")
	}
	app.Key("shift+tab")
	s.want(t, app, "field", "Shift+Tab in the modal")
}

// A form disabled while a modal covers it, as one being sent is, gets no focus back in its field as the modal closes.
func TestAModalGivesNoFocusBackToADisabledView(t *testing.T) {
	s := new(stops)
	var off, open *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		off, open = core.NewSignal(cx, false), core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			core.View{Disabled: off.Get, Children: []core.Node{s.input("field")}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Modal{TestID: "modal", Children: []core.Node{s.view("inside")}}
			}},
		}}
	}, nsgotest.Size(300, 300), desktopEnv)
	app.Focus("id:field")
	s.want(t, app, "field", "focusing the field")
	app.Post(func() { open.Set(true) })
	app.WaitFor("id:modal", 5*time.Second)
	app.Post(func() { off.Set(true) })
	app.Settle()
	app.Post(func() { open.Set(false) })
	app.WaitForGone("id:modal", 5*time.Second)
	time.Sleep(200 * time.Millisecond) // a focus given back may come a turn late
	s.want(t, app, "", "closing the modal over a disabled view")
}
