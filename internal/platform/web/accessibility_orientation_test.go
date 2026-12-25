//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestAccessibilityOrientationARIA reports a view's orientation as
// aria-orientation, and none without one.
func TestAccessibilityOrientationARIA(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-orientation")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "vertical", Role: core.RoleAdjustable, AccessibilityOrientation: core.AccessibilityVertical},
			core.View{TestID: "horizontal", Role: core.RoleAdjustable, AccessibilityOrientation: core.AccessibilityHorizontal},
			core.View{TestID: "none", Role: core.RoleAdjustable},
		}}
	}, Options{Mount: "#nsgo-orientation"}, nil)
	defer s.engine.Close()
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	deadline := time.Now().Add(5 * time.Second)
	for !find("none").Truthy() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the views")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for id, want := range map[string]string{"vertical": "vertical", "horizontal": "horizontal"} {
		if got := find(id).Call("getAttribute", "aria-orientation").String(); got != want {
			t.Errorf("%s: aria-orientation = %q, want %q", id, got, want)
		}
	}
	if find("none").Call("hasAttribute", "aria-orientation").Bool() {
		t.Error("a view without an orientation has aria-orientation")
	}
}
