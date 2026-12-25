package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestInvalidShows marks each control that takes Invalid with the danger color while it holds, focused or not, and no longer once it is valid (#5971).
func TestInvalidShows(t *testing.T) {
	text := func() string { return "80" }
	number := func() float64 { return 80 }
	options := []Option[string]{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}
	controls := []struct {
		name string
		node func(invalid func() bool) core.Node
		// field is what takes the text focus, if anything does.
		field bool
	}{
		{"Input", func(is func() bool) core.Node { return Input{Label: "Port", Value: text, Invalid: is} }, true},
		{"Input multiline", func(is func() bool) core.Node { return Input{Label: "Port", Value: text, Multiline: true, Invalid: is} }, true},
		{"Field", func(is func() bool) core.Node { return Field{Label: "Port", Value: text, Invalid: is} }, true},
		{"FormField", func(is func() bool) core.Node {
			return FormField{Title: "Port", Input: base.Input{Value: text, Invalid: is}}
		}, true},
		{"NumberInput", func(is func() bool) core.Node { return NumberInput{Label: "Port", Value: number, Invalid: is} }, true},
		{"Select", func(is func() bool) core.Node {
			return Select[string]{Label: "Port", Options: options, Value: func() string { return "a" }, Invalid: is}
		}, false},
		{"Checkbox", func(is func() bool) core.Node { return Checkbox{Label: "Port", Invalid: is} }, false},
		{"Checkbox checked", func(is func() bool) core.Node {
			return Checkbox{Label: "Port", Checked: func() bool { return true }, Invalid: is}
		}, false},
		{"Radio", func(is func() bool) core.Node { return Radio{Label: "Port", Invalid: is} }, false},
		{"Radio checked", func(is func() bool) core.Node {
			return Radio{Label: "Port", Checked: func() bool { return true }, Invalid: is}
		}, false},
		{"Switch", func(is func() bool) core.Node {
			return Switch{Label: "Port", Checked: func() bool { return false }, Invalid: is}
		}, false},
		{"Slider", func(is func() bool) core.Node {
			return Slider{Label: "Port", Value: number, Max: 100, Invalid: is}
		}, false},
		{"EmojiPicker", func(is func() bool) core.Node { return EmojiPicker{Label: "Port", Invalid: is} }, false},
	}
	each(t, func(t *testing.T, e core.Environment) {
		for _, c := range controls {
			t.Run(c.name, func(t *testing.T) {
				var invalid *core.Signal[bool]
				app, p := start(t, e, func(cx *core.Scope) core.Node {
					invalid = core.NewSignal(cx, false)
					return core.View{TestID: "around", Children: []core.Node{c.node(invalid.Get)}}
				})
				marked := func() bool {
					for _, v := range views(app.Find("around")) {
						s := v.Style
						if s.BorderWidth > 0 && s.BorderColor == p.Danger || s.Outline.Width > 0 && s.Outline.Color == p.Danger || v.TextStyle.Color == p.Danger {
							return true
						}
					}
					return false
				}
				check := func(when string) {
					t.Helper()
					for _, bad := range []bool{true, false} {
						invalid.Set(bad)
						app.Settle()
						if marked() != bad {
							t.Errorf("%s: marked %v with invalid %v", when, !bad, bad)
						}
					}
				}
				if marked() {
					t.Error("marked before it was invalid")
				}
				check("at rest")
				if c.field {
					app.Focus("label:Port")
					check("focused")
				}
			})
		}
	})
}

// TestInvalidStyleOverrides lets an app's own AriaInvalid style replace the danger rim.
func TestInvalidStyleOverrides(t *testing.T) {
	app, _ := start(t, desktopEnv, func(*core.Scope) core.Node {
		return Input{TestID: "field", Invalid: func() bool { return true }, Style: core.Style{AriaInvalid: &core.Style{BorderColor: core.RGB(0x123456)}}}
	}, nsgotest.Size(400, 200))
	if got := app.Find("id:field").Style.BorderColor; got != core.RGB(0x123456) {
		t.Fatalf("rim = %v, want the app's", got)
	}
}
