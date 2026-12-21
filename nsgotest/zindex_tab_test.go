package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestZIndexKeepsTheTreesTabOrder(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSWindows, driver.OSLinux, driver.OSWeb} {
		t.Run(string(os), func(t *testing.T) {
			var raised *core.Signal[int]
			a := Start(t, func(cx *core.Scope) core.Node {
				raised = core.NewSignal(cx, 1)
				button := func(id string, z int) core.Node {
					return core.View{TestID: id, Style: core.Style{Width: core.Pt(60), Height: core.Pt(30), ZIndex: z},
						OnPress: func(core.PressEvent) {}}
				}
				return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
					button("a", 0),
					core.Dynamic(func(*core.Scope) core.Node { return button("b", raised.Get()) }),
					button("c", 0),
				}}
			}, Environment(driver.Environment{OS: os, Idiom: driver.IdiomDesktop}))
			order := func() []string {
				var got []string
				for range 3 {
					a.Key("tab")
					for _, id := range []string{"a", "b", "c"} {
						if a.Find("id:" + id).Focused {
							got = append(got, id)
						}
					}
				}
				return got
			}
			if got := order(); len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
				t.Fatalf("Tab with b raised: %q, want a, b, c", got)
			}
			// It stacks above its siblings all the same.
			if kids := a.Find("id:a").Parent.Children; kids[len(kids)-1].Props.TestID != "b" {
				t.Fatalf("b does not stack last: %v", kids)
			}
			raised.Set(0)
			a.Settle()
			if got := order(); len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
				t.Fatalf("Tab after lowering b again: %q, want a, b, c", got)
			}
		})
	}
}
