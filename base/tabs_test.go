package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A tab panel the tabs list in Controls is named by the selected tab, through LabelledBy as ARIA's tabs pattern names it, unless it has a name of its own, a Label or a LabelFor's, and tests find it, a list and its items by their roles.
func TestTabsNameTheirPanel(t *testing.T) {
	var current *core.Signal[string]
	var ownName *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		current, ownName = core.NewSignal(cx, "candy"), core.NewSignal(cx, "")
		panel, other, labelled := new(core.Ref), new(core.Ref), new(core.Ref)
		tab := func(name, label string) core.Node {
			return base.Tab{TestID: name, Label: label, Style: core.Style{Height: core.Pt(20)}, Controls: []*core.Ref{panel},
				Selected: func() bool { return current.Get() == name },
				OnPress:  func(core.PressEvent) { current.Set(name) }}
		}
		item := func(name string) core.Node {
			return core.View{Role: core.RoleListItem, TestID: name, Children: []core.Node{core.Text{Content: name}}}
		}
		return core.View{Children: []core.Node{
			base.Tabs{Label: "Shop", Children: []core.Node{tab("candy", "Candy"), tab("cake", "Cake"),
				base.Tab{TestID: "drinks", Label: "Drinks", Style: core.Style{Height: core.Pt(20)}, Controls: []*core.Ref{other}},
				base.Tab{TestID: "fruit", Label: "Fruit", Style: core.Style{Height: core.Pt(20)}, Controls: []*core.Ref{labelled}}}},
			core.View{Ref: panel, Role: core.RoleTabPanel, TestID: "panel", LabelFunc: ownName.Get, Children: []core.Node{
				core.View{Role: core.RoleList, TestID: "list", Children: []core.Node{item("Lollipop"), item("Toffee"), item("Gum")}},
			}},
			core.View{Ref: other, Role: core.RoleGroup, TestID: "other", Style: core.Style{Height: core.Pt(20)}},
			core.Text{Content: "Orchard", LabelFor: labelled},
			core.View{Ref: labelled, Role: core.RoleTabPanel, TestID: "labelled", Style: core.Style{Height: core.Pt(20)}},
		}}
	})
	named := func(want, tab string) {
		t.Helper()
		p := app.Find("id:panel").Props
		var by []core.NodeID
		if p.LabelledBy != nil {
			by = *p.LabelledBy
		}
		if p.Label != want || !slices.Equal(by, []core.NodeID{app.Find("id:" + tab).ID}) {
			t.Errorf("the panel is named %q by %v, want %q by %s", p.Label, by, want, tab)
		}
	}
	named("Candy", "candy")
	if got := app.Find(`role:tabpanel "Candy"`); got.Props.TestID != "panel" {
		t.Errorf("role:tabpanel Candy found %q", got.Props.TestID)
	}
	app.Press("id:cake")
	named("Cake", "cake")
	if got := app.Query("role:tabpanel Cake"); len(got) != 1 || got[0].Props.TestID != "panel" {
		t.Errorf("role:tabpanel Cake found %d views, want the panel", len(got))
	}
	if got := app.Find("role:list"); got.Props.TestID != "list" {
		t.Errorf("role:list found %q", got.Props.TestID)
	}
	if got := app.Query("role:listitem"); len(got) != 3 || got[0].Props.TestID != "Lollipop" || got[2].Props.TestID != "Gum" {
		t.Errorf("role:listitem found %d views", len(got))
	}
	if got := app.Find("role:listitem Toffee"); got.Props.TestID != "Toffee" {
		t.Errorf("role:listitem Toffee found %q", got.Props.TestID)
	}
	// A panel's own name wins, and another role is not a tab panel.
	ownName.Set("Sweets")
	app.Settle()
	if p := app.Find("id:panel").Props; p.Label != "Sweets" || p.LabelledBy != nil {
		t.Errorf("a panel with a label of its own is named %q by %v", p.Label, p.LabelledBy)
	}
	if p := app.Find("id:other").Props; p.Label != "" || p.LabelledBy != nil {
		t.Errorf("a group a tab controls is named %q by %v", p.Label, p.LabelledBy)
	}
	// A label that names the panel through LabelFor is a name of its own, which the tab does not join.
	if p := app.Find("id:labelled").Props; p.Label != "Orchard" {
		t.Errorf("a panel with a LabelFor label is named %q", p.Label)
	}
}
