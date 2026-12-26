package ui

import (
	"reflect"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestSelection checks a checkbox, an indeterminate one and a radio of a
// group, their parts following them.
func TestSelection(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			checked, mixed, choice := core.NewSignal(cx, false), core.NewSignal(cx, true), core.NewSignal(cx, "a")
			radio := func(v string) core.Node {
				return Radio{Text: "Option " + v, TestID: "radio-" + v, Checked: func() bool { return choice.Get() == v },
					OnChange: func(bool) { choice.Set(v) }}
			}
			return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				Checkbox{Text: "Remember", TestID: "check", Checked: checked.Get, OnChange: checked.Set},
				Checkbox{Text: "All", TestID: "all", Checked: func() bool { return false }, Indeterminate: mixed.Get,
					OnChange: func(bool) { mixed.Set(false) }},
				Checkbox{Text: "Locked", TestID: "locked", Disabled: func() bool { return true }},
				RadioGroup{Label: "Options", Children: []core.Node{radio("a"), radio("b")}},
			}}
		})
		box := func() *nsgotest.View { return app.Find("check").Children[0] }
		if box().Style.Background != p.Field {
			t.Fatalf("unchecked box = %x, want the field", box().Style.Background)
		}
		app.Press("check")
		if !app.Find("check").Props.Checked || box().Style.Background != p.AccentFill {
			t.Fatalf("checked box = %x, want the accent's fill", box().Style.Background)
		}
		if all := app.Find("all"); !all.Props.Indeterminate || all.Children[0].Style.Background != p.AccentFill {
			t.Fatal("the indeterminate box is not filled")
		}
		app.Press("all")
		if app.Find("all").Props.Indeterminate {
			t.Fatal("pressing the indeterminate box kept it so")
		}
		app.Press("role:radio Option b")
		if !app.Find("radio-b").Props.Checked || app.Find("radio-a").Props.Checked {
			t.Fatal("pressing option b did not check it alone")
		}
		if ring := app.Find("radio-b").Children[0]; ring.Style.Background != p.AccentFill {
			t.Fatalf("checked ring = %x, want the accent's fill", ring.Style.Background)
		}
		if l := app.Find("locked"); !l.Props.Disabled || l.Children[0].Style.Opacity >= 1 {
			t.Fatal("the disabled checkbox is not Dimmed")
		}
	})
}

// TestDisabledControlsStayMarked disables each control that fills what is checked or selected: it fades and keeps the fill, on which its mark is drawn.
func TestDisabledControlsStayMarked(t *testing.T) {
	headless(t)
	each(t, func(t *testing.T, e core.Environment) {
		var disabled *core.Signal[bool]
		yes := func() bool { return true }
		day := base.NewDate(2026, 6, 10, base.TimeOfDay{})
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			disabled = core.NewSignal(cx, false)
			return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				Checkbox{Text: "Remember", TestID: "check", Checked: yes, Disabled: disabled.Get},
				Checkbox{Text: "All", TestID: "all", Indeterminate: yes, Disabled: disabled.Get},
				Radio{Text: "One", TestID: "radio", Checked: yes, Disabled: disabled.Get},
				IconButton{Label: "Bold", TestID: "icon", Icon: lucide.Check, Selected: yes, Disabled: disabled.Get},
				ListRow{Title: "Row", TestID: "row", Selected: yes, OnPress: func() {}, Disabled: disabled.Get},
				Pagination{TestID: "pages", Page: func() int { return 2 }, TotalPages: func() int { return 4 }, Disabled: disabled.Get},
				Calendar{TestID: "calendar", Value: func() base.DateValue { return base.DateValue{Start: day} },
					DisabledMatcher: func(time.Time) bool { return disabled.Get() }},
			}}
		})
		selected := func(id string) *nsgotest.View {
			for _, v := range views(app.Find(id)) {
				if v.Props.Selected {
					return v
				}
			}
			t.Fatalf("nothing in %s is selected", id)
			return nil
		}
		for _, c := range []struct {
			name string
			view func() *nsgotest.View
			fill core.Color
		}{
			{"checkbox", func() *nsgotest.View { return app.Find("check").Children[0] }, p.AccentFill},
			{"indeterminate checkbox", func() *nsgotest.View { return app.Find("all").Children[0] }, p.AccentFill},
			{"radio", func() *nsgotest.View { return app.Find("radio").Children[0] }, p.AccentFill},
			{"icon button", func() *nsgotest.View { return selected("icon") }, 0},
			{"list row", func() *nsgotest.View { return selected("row") }, 0},
			{"page", func() *nsgotest.View { return selected("pages") }, p.Accent},
			{"day", func() *nsgotest.View { return selected("calendar") }, p.AccentFill},
		} {
			enabled := c.view().Style
			if enabled.Background == 0 || c.fill != 0 && enabled.Background != c.fill || enabled.Opacity != 1 {
				t.Fatalf("%s: enabled, its fill is %x at opacity %v, want %x at 1", c.name, enabled.Background, enabled.Opacity, c.fill)
			}
			app.Post(func() { disabled.Set(true) })
			app.Settle()
			if got := c.view().Style; got.Background != enabled.Background || got.BorderColor != enabled.BorderColor || got.Opacity >= 1 {
				t.Errorf("%s: disabled, its fill is %x with border %x at opacity %v, want %x with %x faded", c.name, got.Background, got.BorderColor, got.Opacity, enabled.Background, enabled.BorderColor)
			}
			app.Post(func() { disabled.Set(false) })
			app.Settle()
			if got := c.view().Style; !reflect.DeepEqual(got, enabled) {
				t.Errorf("%s: enabled again, it is %+v, want %+v", c.name, got, enabled)
			}
		}
	})
}
