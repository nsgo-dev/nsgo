//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestListAndTabPanelARIA gives a list and its items ARIA's list and listitem, and a tab panel tabpanel, labelled by the tab that controls it.
func TestListAndTabPanelARIA(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-list-roles")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(cx *core.Scope) core.Node {
		panel := new(core.Ref)
		item := func(name string) core.Node {
			return core.View{TestID: name, Role: core.RoleListItem, Children: []core.Node{core.Text{Content: name}}}
		}
		return core.View{Children: []core.Node{
			core.View{Role: core.RoleTabList, Children: []core.Node{
				core.View{TestID: "tab", Role: core.RoleTab, Label: "Candy", Selected: func() bool { return true }, Controls: []*core.Ref{panel}},
			}},
			core.View{TestID: "panel", Ref: panel, Role: core.RoleTabPanel, Children: []core.Node{
				core.View{TestID: "list", Role: core.RoleList, Children: []core.Node{item("lollipop"), item("toffee")}},
			}},
		}}
	}, Options{Mount: "#nsgo-list-roles"}, nil)
	defer s.engine.Close()
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	attr := func(id, name string) string {
		if el := find(id); el.Truthy() && el.Call("hasAttribute", name).Bool() {
			return el.Call("getAttribute", name).String()
		}
		return ""
	}
	for deadline := time.Now().Add(5 * time.Second); attr("panel", "aria-labelledby") == ""; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the panel's label")
		}
	}
	for id, want := range map[string]string{"panel": "tabpanel", "list": "list", "lollipop": "listitem", "toffee": "listitem"} {
		if got := attr(id, "role"); got != want {
			t.Errorf("%s has role %q, want %q", id, got, want)
		}
	}
	if by := attr("panel", "aria-labelledby"); !doc.Call("getElementById", by).Equal(find("tab")) {
		t.Errorf("the panel is labelled by %q, not its tab", by)
	}
	if controls := attr("tab", "aria-controls"); !doc.Call("getElementById", controls).Equal(find("panel")) {
		t.Errorf("the tab controls %q, not its panel", controls)
	}
}
