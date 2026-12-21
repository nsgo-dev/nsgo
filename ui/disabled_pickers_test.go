package ui_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestUISelectAndDatePickerDisabledCloseWithoutGhostReopen(t *testing.T) {
	var disabled *core.Signal[bool]
	day := base.NewDate(2026, 6, 10, base.TimeOfDay{})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		cx.SetTheme(core.DefaultTheme())
		return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(400), Gap: 8}, Children: []core.Node{
			ui.Select[string]{
				TestID:   "sel",
				Disabled: disabled.Get,
				Options:  []ui.Option[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}},
			},
			ui.DatePicker{
				TestID:       "dp",
				Disabled:     disabled.Get,
				DefaultMonth: day,
				Presets:      []base.DatePreset{{Label: "Mid June", Value: base.DateValue{Start: day}}},
			},
		}}
	}, nsgotest.Size(400, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))

	// Open ui.Select, disable, verify closed, re-enable, verify it stays closed.
	app.Press("id:sel")
	if !app.Exists("role:listbox") {
		t.Fatal("ui.Select did not open")
	}
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	if app.Exists("role:listbox") || app.Find("id:sel").Props.Expanded {
		t.Fatal("disabled ui.Select stayed open")
	}
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	if app.Exists("role:listbox") || app.Find("id:sel").Props.Expanded {
		t.Fatal("re-enabled ui.Select ghost-reopened")
	}

	// Open ui.DatePicker, disable, verify closed, re-enable, verify it stays closed.
	app.Press("id:dp")
	if !app.Exists("text:Mid June") {
		t.Fatal("ui.DatePicker did not open")
	}
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	if app.Exists("text:Mid June") || app.Find("id:dp").Props.Expanded {
		t.Fatal("disabled ui.DatePicker stayed open")
	}
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	if app.Exists("text:Mid June") || app.Find("id:dp").Props.Expanded {
		t.Fatal("re-enabled ui.DatePicker ghost-reopened")
	}
}
