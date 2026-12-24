//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// accessProbe opens a surface in a page and returns a way to mount items in it.
func accessProbe(t *testing.T) (*surface, func(...driver.MountItem)) {
	t.Helper()
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-access")
	setStyle(mount, map[string]string{"width": "600px", "height": "400px"})
	doc.Get("body").Call("appendChild", mount)
	s := open(func(*core.Scope) core.Node { return core.View{Style: core.Style{Height: core.Pt(300)}} }, Options{Mount: "#nsgo-access"}, nil)
	t.Cleanup(func() { s.engine.Close(); mount.Call("remove") })
	for deadline := time.Now().Add(5 * time.Second); s.root == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no root")
		}
	}
	return s, func(items ...driver.MountItem) {
		s.mount(&driver.MountBatch{Items: items})
	}
}

// TestGroupedChildStaysHidden checks that a child of an accessible group stays hidden from screen readers through its own changes, and that one hiding itself stays hidden once the group ends.
func TestGroupedChildStaysHidden(t *testing.T) {
	s, mount := accessProbe(t)
	const group, child, input = 1000, 1001, 1002
	props := func(id driver.NodeID, p driver.ViewProps) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemViewProps, ID: id, ViewProps: &p}
	}
	grouping := driver.ViewProps{Accessible: driver.AccessibleYes, Label: "group"}
	mount(driver.MountItem{Kind: driver.ItemCreate, ID: group, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: group, Parent: s.root.id},
		driver.MountItem{Kind: driver.ItemCreate, ID: child, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: child, Parent: group},
		driver.MountItem{Kind: driver.ItemCreate, ID: input, View: driver.KindInput}, driver.MountItem{Kind: driver.ItemInsert, ID: input, Parent: group})
	want := func(what string, hidden bool) {
		t.Helper()
		for _, id := range []driver.NodeID{child, input} {
			if got := s.view(id).el.Call("hasAttribute", "aria-hidden").Bool(); got != hidden {
				t.Errorf("%s, the %v is hidden: %v", what, s.view(id).kind, got)
			}
		}
	}
	want("before the group", false)
	mount(props(group, grouping))
	want("in the group", true)
	mount(props(child, driver.ViewProps{Label: "changed"}), props(input, driver.ViewProps{Label: "changed"}))
	want("in the group, once changed", true)
	mount(props(group, driver.ViewProps{}))
	want("once the group ended", false)
	mount(props(group, grouping), props(child, driver.ViewProps{ElementsHidden: true}))
	mount(props(group, driver.ViewProps{}))
	if !s.view(child).el.Call("hasAttribute", "aria-hidden").Bool() {
		t.Error("ending the group shows a child that hides itself")
	}
}
