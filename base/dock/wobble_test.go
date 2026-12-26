package dock_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/dock"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var dockPressForms = []struct {
	name    string
	env     core.Environment
	pointer core.PointerKind
}{
	{"mouse", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, core.PointerMouse},
	{"touchscreen", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, core.PointerTouch},
}

func dockPressApp(t *testing.T, env core.Environment, presses *int, layouts *[]dock.Layout) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return dock.Area{
			TestID: "dock",
			Style:  core.Style{Width: core.Pt(800), Height: core.Pt(500)},
			DefaultLayout: dock.Layout{
				Center: dock.Split(base.Horizontal, dock.Tabs("a", "b"), dock.Tabs("c")),
			},
			RenderTab: func(cx *core.Scope, tab dock.Tab) core.Node {
				return core.View{TestID: "tab-" + tab.Key, Style: core.Style{Direction: core.Row, Width: core.Pt(80), Height: core.Pt(24)},
					Children: []core.Node{
						core.View{TestID: "tab-btn-" + tab.Key, Role: core.RoleButton, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20)},
							OnPress: func(core.PressEvent) { *presses = *presses + 1 }},
						core.Text{Content: tab.Key},
					}}
			},
			RenderPanel: func(cx *core.Scope, key string) core.Node {
				return core.View{TestID: "panel-" + key, Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)}}
			},
			OnLayoutChange: func(l dock.Layout) { *layouts = append(*layouts, l) },
		}
	}, nsgotest.Size(800, 500), nsgotest.Environment(env))
}

// TestDockRenderTabPressThroughAWobble presses a button drawn by RenderTab in
// a movable tab with a pointer that moves a little before its release: the
// button still takes the press.
func TestDockRenderTabPressThroughAWobble(t *testing.T) {
	for _, form := range dockPressForms {
		wobbles := []core.Point{{}, {X: 2}}
		if form.pointer == core.PointerTouch {
			wobbles = append(wobbles, core.Point{X: 6}, core.Point{X: 8})
		}
		for _, by := range wobbles {
			t.Run(form.name+"/"+dockPointName(by), func(t *testing.T) {
				presses := 0
				var layouts []dock.Layout
				app := dockPressApp(t, form.env, &presses, &layouts)
				v := app.Find("id:tab-btn-a")
				at := core.Point{X: v.Frame.Size.Width / 2, Y: v.Frame.Size.Height / 2}
				f := app.TouchWith("id:tab-btn-a", at, core.PointerState{Pointer: form.pointer})
				if by != (core.Point{}) {
					f.Move(core.Point{X: at.X + by.X, Y: at.Y + by.Y})
				}
				f.Lift()
				app.Settle()
				if presses != 1 {
					t.Errorf("moved by %v: %d presses, want 1", by, presses)
				}
			})
		}
	}
}

// TestDockTabDragMovesTab drags a tab past its slop onto another group's
// panel: the tab still moves into that group.
func TestDockTabDragMovesTab(t *testing.T) {
	for _, form := range dockPressForms {
		t.Run(form.name, func(t *testing.T) {
			presses := 0
			var layouts []dock.Layout
			app := dockPressApp(t, form.env, &presses, &layouts)
			from := center(surface(app.Find("label:a")))
			to := center(surface(app.Find("id:panel-c")))
			f := app.TouchWith("id:dock", from, core.PointerState{Pointer: form.pointer})
			f.Move(core.Point{X: from.X + 10, Y: from.Y})
			f.Move(to)
			f.Lift()
			app.Settle()
			if len(layouts) != 1 {
				t.Fatalf("a drag changed layout %d times, want 1", len(layouts))
			}
			if presses != 0 {
				t.Errorf("a drag pressed the tab button %d times, want 0", presses)
			}
		})
	}
}

func dockPointName(p core.Point) string {
	switch p {
	case (core.Point{}):
		return "still"
	case (core.Point{X: 2}):
		return "x2"
	case (core.Point{X: 6}):
		return "x6"
	case (core.Point{X: 8}):
		return "x8"
	}
	return "moved"
}
