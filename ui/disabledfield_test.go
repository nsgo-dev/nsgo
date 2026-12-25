package ui

import (
	"cmp"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestDisabledFieldsFade fades each field while its Disabled holds, every part of it once, and shows it in full again after.
func TestDisabledFieldsFade(t *testing.T) {
	text := func() string { return "80" }
	number := func() float64 { return 80 }
	options := []Option[string]{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}
	date := base.DateValue{Start: base.NewDate(2026, 6, 10, base.TimeOfDay{})}
	controls := []struct {
		name string
		node func(disabled func() bool) core.Node
		// want is the opacity while disabled, disabledOpacity when zero.
		want float32
	}{
		{"Input", func(is func() bool) core.Node { return Input{Label: "Port", Value: text, Disabled: is} }, 0},
		{"Input multiline", func(is func() bool) core.Node {
			return Input{Label: "Port", Value: text, Multiline: true, Disabled: is}
		}, 0},
		{"Input styled", func(is func() bool) core.Node {
			return Input{Label: "Port", Value: text, Disabled: is, StyleFunc: func() core.Style { return core.Style{FontSize: 12} }}
		}, 0},
		{"Field", func(is func() bool) core.Node { return Field{Label: "Port", Value: text, Disabled: is} }, 0},
		{"Field styled", func(is func() bool) core.Node {
			return Field{Label: "Port", Value: text, Disabled: is, StyleFunc: func() core.Style { return core.Style{FontSize: 12} }}
		}, 0},
		{"NumberInput", func(is func() bool) core.Node { return NumberInput{Label: "Port", Value: number, Disabled: is} }, 0},
		{"TagInput", func(is func() bool) core.Node {
			return TagInput{Label: "Ports", Tags: func() []string { return []string{"80"} }, Disabled: is}
		}, 0},
		{"Combobox", func(is func() bool) core.Node {
			return Combobox[string]{Label: "Port", Options: options, Value: func() []string { return []string{"a"} }, Disabled: is}
		}, 0},
		{"Select", func(is func() bool) core.Node {
			return Select[string]{Label: "Port", Options: options, Value: func() string { return "a" }, OnClear: func() {}, Disabled: is}
		}, 0},
		{"DatePicker", func(is func() bool) core.Node {
			return DatePicker{Label: "Day", DefaultValue: date, Cleanable: true, Disabled: is}
		}, 0},
		{"ColorPicker", func(is func() bool) core.Node { return ColorPicker{Disabled: is} }, 0.45},
	}
	each(t, func(t *testing.T, e core.Environment) {
		for _, c := range controls {
			t.Run(c.name, func(t *testing.T) {
				var disabled *core.Signal[bool]
				app, _ := start(t, e, func(cx *core.Scope) core.Node {
					disabled = core.NewSignal(cx, false)
					return core.View{TestID: "around", Children: []core.Node{c.node(disabled.Get)}}
				})
				check := func(when string, want float32) {
					t.Helper()
					around := app.Find("around")
					for _, leaf := range views(around) {
						if len(leaf.Children) > 0 {
							continue
						}
						shown := float32(1)
						for v := leaf; v != around; v = v.Parent {
							shown *= float32(v.Style.Opacity)
						}
						if shown != want {
							t.Errorf("%s: %v %q shows at %v, want %v", when, leaf.Kind, leaf.Text, shown, want)
						}
					}
				}
				check("enabled", 1)
				disabled.Set(true)
				app.Settle()
				check("disabled", cmp.Or(c.want, disabledOpacity))
				disabled.Set(false)
				app.Settle()
				check("enabled again", 1)
			})
		}
	})
}

// TestDisabledPickerOwnFade has an app's Disabled style in a picker's Style, which styles the view around its field, replace the fade rather than add to it.
func TestDisabledPickerOwnFade(t *testing.T) {
	disabled := func() bool { return true }
	own := core.Style{Disabled: &core.Style{Opacity: core.Alpha(0.8)}}
	options := []Option[string]{{Value: "a", Label: "A"}}
	date := base.DateValue{Start: base.NewDate(2026, 6, 10, base.TimeOfDay{})}
	for name, node := range map[string]core.Node{
		"Select":     Select[string]{Label: "Port", Options: options, Value: func() string { return "a" }, OnClear: func() {}, Disabled: disabled, Style: own},
		"DatePicker": DatePicker{Label: "Day", DefaultValue: date, Cleanable: true, Disabled: disabled, Style: own},
		"Combobox":   Combobox[string]{Label: "Port", Options: options, Value: func() []string { return []string{"a"} }, Disabled: disabled, Style: own},
	} {
		t.Run(name, func(t *testing.T) {
			app, _ := start(t, desktopEnv, func(*core.Scope) core.Node { return core.View{TestID: "around", Children: []core.Node{node}} })
			around := app.Find("around")
			for _, leaf := range views(around) {
				if len(leaf.Children) > 0 {
					continue
				}
				shown := float32(1)
				for v := leaf; v != around; v = v.Parent {
					shown *= float32(v.Style.Opacity)
				}
				if shown != 0.8 {
					t.Errorf("%v %q shows at %v, want the app's 0.8", leaf.Kind, leaf.Text, shown)
				}
			}
		})
	}
}

// TestDisabledFieldKeepsOwnStyle keeps a disabled field's own fill, so one without a box gets none, and lets an app's Disabled style replace the look.
func TestDisabledFieldKeepsOwnStyle(t *testing.T) {
	disabled := func() bool { return true }
	bare := core.Style{Background: core.Transparent, BorderWidth: core.Zero}
	own := core.Style{Disabled: &core.Style{Opacity: core.Alpha(0.8)}}
	each(t, func(t *testing.T, e core.Environment) {
		app, _ := start(t, e, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				Input{TestID: "on", Style: bare},
				Input{TestID: "input", Disabled: disabled, Style: bare},
				Input{TestID: "input func", Disabled: disabled, StyleFunc: func() core.Style { return bare }},
				Field{TestID: "field", Disabled: disabled, Style: bare},
				Field{TestID: "field func", Disabled: disabled, StyleFunc: func() core.Style { return bare }},
				Input{TestID: "own input", Disabled: disabled, Style: own},
				Field{TestID: "own field", Disabled: disabled, StyleFunc: func() core.Style { return own }},
				Input{TestID: "own input beside func", Disabled: disabled, Style: own, StyleFunc: func() core.Style { return core.Style{FontSize: 12} }},
				Field{TestID: "own field beside func", Disabled: disabled, Style: own, StyleFunc: func() core.Style { return core.Style{FontSize: 12} }},
			}}
		}, nsgotest.Size(400, 600))
		fill := app.Find("id:on").Style.Background
		for _, id := range []string{"input", "input func", "field", "field func"} {
			if s := app.Find("id:" + id).Style; s.Background != fill || s.BorderWidth != 0 || float32(s.Opacity) != disabledOpacity {
				t.Errorf("%s: fill %x, border %v, opacity %v; want no box, faded", id, s.Background, s.BorderWidth, s.Opacity)
			}
		}
		for _, id := range []string{"own input", "own field", "own input beside func", "own field beside func"} {
			if got := float32(app.Find("id:" + id).Style.Opacity); got != 0.8 {
				t.Errorf("%s: opacity %v, want the app's 0.8", id, got)
			}
		}
	})
}
