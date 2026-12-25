package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTabsAxisPicksItsArrowKeys(t *testing.T) {
	for _, c := range []struct {
		name      string
		axis      *base.Axis
		left, up  bool // whether Left, then Up, moved back from b
		rtlRightA bool // whether Right moves to a right to left
	}{
		{name: "none", axis: nil, left: true, up: true, rtlRightA: true},
		{name: "horizontal", axis: new(base.Horizontal), left: true, up: false, rtlRightA: true},
		{name: "vertical", axis: new(base.Vertical), left: false, up: true, rtlRightA: false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var current *core.Signal[string]
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				current = core.NewSignal(cx, "b")
				tab := func(name string) core.Node {
					return base.Tab{TestID: name, Label: name, Style: core.Style{Height: core.Pt(20)},
						Selected: func() bool { return current.Get() == name },
						OnPress:  func(core.PressEvent) { current.Set(name) }}
				}
				return base.Tabs{Axis: c.axis, Children: []core.Node{tab("a"), tab("b"), tab("c")}}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
			ids := []string{"a", "b", "c"}
			app.Key("Tab")
			if got := focused(app, ids...); got != "b" {
				t.Fatalf("Tab focused %q, want the selected b", got)
			}
			moved := func(key string, want bool, back string) {
				t.Helper()
				app.Key(key)
				got := focused(app, ids...)
				if want && got == "b" || !want && got != "b" {
					t.Fatalf("%s from b reached %q, want moved %v", key, got, want)
				}
				if got != "b" {
					app.Press("id:" + back)
					app.Focus("id:" + back)
				}
			}
			moved("left", c.left, "b")
			moved("up", c.up, "b")
			app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, RTL: true})
			app.Key("right")
			if got := focused(app, ids...); (got == "a") != c.rtlRightA {
				t.Fatalf("right right to left reached %q", got)
			}
		})
	}
}
