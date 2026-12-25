//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestAccessibilityCurrentARIA reports a view's current item as
// aria-current, follows it as it moves, and sets none without one.
func TestAccessibilityCurrentARIA(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-current")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	var page *core.Signal[int]
	var scope *core.Scope
	s := open(func(cx *core.Scope) core.Node {
		scope, page = cx, core.NewSignal(cx, 1)
		current := func(i int) func() core.AccessibilityCurrent {
			return func() core.AccessibilityCurrent {
				if page.Get() == i {
					return core.AccessibilityCurrentPage
				}
				return core.AccessibilityCurrentNone
			}
		}
		return core.View{Children: []core.Node{
			core.View{TestID: "one", Role: core.RoleLink, AccessibilityCurrent: current(1)},
			core.View{TestID: "two", Role: core.RoleLink, AccessibilityCurrent: current(2)},
			core.View{TestID: "step", AccessibilityCurrent: func() core.AccessibilityCurrent { return core.AccessibilityCurrentStep }},
		}}
	}, Options{Mount: "#nsgo-current"}, nil)
	defer s.engine.Close()
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	attr := func(id string) string {
		if !find(id).Call("hasAttribute", "aria-current").Bool() {
			return ""
		}
		return find(id).Call("getAttribute", "aria-current").String()
	}
	wait := func(what string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !done(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	wait("the views", func() bool { return find("step").Truthy() })
	if one, two, step := attr("one"), attr("two"), attr("step"); one != "page" || two != "" || step != "step" {
		t.Errorf("aria-current: one %q, two %q, step %q; want page, none and step", one, two, step)
	}
	scope.Post(func() { page.Set(2) })
	wait("the current page to move", func() bool { return attr("two") == "page" })
	if one := attr("one"); one != "" {
		t.Errorf("the page left behind keeps aria-current %q", one)
	}
}
