package nsgotest

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// An empty selector, or an empty part of a chain, names nothing and fails rather than matching an empty text; an empty value after a kind stays valid.
func TestEmptySelectorsAreRefused(t *testing.T) {
	for selector, want := range map[string]string{
		"":                          "an empty selector",
		"   ":                       "an empty selector",
		"id:card >> ":               "an empty selector part",
		" >> text:Save":             "an empty selector part",
		"id:card >>  >> text:Save":  "an empty selector part",
		"id:card >> \t >> text:Abc": "an empty selector part",
	} {
		if _, err := parseSelector(selector); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("parseSelector(%q) = %v, want %q", selector, err, want)
		}
	}
	for _, selector := range []string{"text:", "label:", "id:", "id:card  >>  text:Save", "text:Save >> nth=0"} {
		if _, err := parseSelector(selector); err != nil {
			t.Errorf("parseSelector(%q) = %v, want it valid", selector, err)
		}
	}
	if msg := fails(t, func(tb testing.TB) {
		Start(tb, func(*core.Scope) core.Node { return core.Text{Content: ""} }).Query("")
	}); !strings.Contains(msg, "an empty selector") {
		t.Errorf("Query(\"\") fails with %q", msg)
	}
}

// A role's name joins the texts inside it without the blank ones, as the accessible name computation drops empty parts.
func TestRoleNamesSkipBlankTexts(t *testing.T) {
	app := Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "save", Role: core.RoleButton, OnPress: func(core.PressEvent) {}, Children: []core.Node{
				core.Text{Content: "Save"},
				core.Text{Content: ""},
				core.Text{Content: "  "},
				core.Text{Content: "now"},
			}},
		}}
	})
	if got := app.Find(`role:button "Save now"`); got.Props.TestID != "save" {
		t.Errorf("role:button \"Save now\" found %q", got.Props.TestID)
	}
	if !app.Exists("role:button Save now") {
		t.Error("role:button Save now finds nothing")
	}
}

// A quick press counts as the next click only near the last one, as platforms count double clicks: another part of the same view, such as a second cell of a grid drawn in one view, starts a new row of clicks.
func TestAQuickPressFarFromTheLastIsAFirstClick(t *testing.T) {
	var presses, downs []int
	app := Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{core.View{
			TestID: "grid", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			OnPress:     func(e core.PressEvent) { presses = append(presses, e.Clicks) },
			OnMouseDown: func(e core.MouseButtonEvent) { downs = append(downs, e.Clicks) },
		}}}
	}, Environment(driver.Environment{OS: core.OSMacOS}))
	app.PressAt("id:grid", driver.Point{X: 10, Y: 10})
	app.PressAt("id:grid", driver.Point{X: 150, Y: 10})
	app.PressAt("id:grid", driver.Point{X: 152, Y: 13})
	if want := []int{1, 1, 2}; !slices.Equal(presses, want) {
		t.Errorf("presses counted %v, want %v", presses, want)
	}
	for _, x := range []driver.Points{10, 150, 153} {
		app.MouseDownAt("id:grid", driver.Point{X: x, Y: 50}, driver.MouseButtonMiddle)
		app.MouseUpAt("id:grid", driver.Point{X: x, Y: 50}, driver.MouseButtonMiddle)
	}
	if want := []int{1, 1, 2}; !slices.Equal(downs, want) {
		t.Errorf("middle buttons counted %v, want %v", downs, want)
	}
}

// A right click outside an open overlay that closes on presses outside closes it and still reaches the view under it, as the desktops and the browser report a secondary press outside before the context menu.
func TestARightClickOutsideAnOpenOverlayClosesIt(t *testing.T) {
	for _, step := range []string{"RightClick", "RightClickAt"} {
		t.Run(step, func(t *testing.T) {
			var menus int
			app := Start(t, func(cx *core.Scope) core.Node {
				open := core.NewSignal(cx, true)
				var anchor core.Ref
				return core.View{Children: []core.Node{
					core.View{Ref: &anchor, Style: core.Style{Width: core.Pt(60), Height: core.Pt(20)}},
					core.View{TestID: "page", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
						OnContextMenu: func(core.ContextMenuEvent) { menus++ }},
					core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
						return core.Overlay{Anchor: &anchor, Placement: core.PlaceBottom, TestID: "menu",
							Style:          core.Style{Width: core.Pt(80), Height: core.Pt(30)},
							OnPressOutside: func(core.Point) { open.Set(false) },
							Children:       []core.Node{core.Text{Content: "Copy"}}}
					}},
				}}
			}, Environment(driver.Environment{OS: core.OSMacOS}))
			if !app.Exists("id:menu") {
				t.Fatal("the menu is not open")
			}
			if step == "RightClick" {
				app.RightClick("id:page")
			} else {
				app.RightClickAt("id:page", driver.Point{X: 150, Y: 80})
			}
			if app.Exists("id:menu") {
				t.Error("the menu stayed open after a right click outside it")
			}
			if menus != 1 {
				t.Errorf("the page heard %d context menus, want 1", menus)
			}
		})
	}
}
