package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A *Ref prop reaches the component as the ID of the view it names, 0
// while it names none.
func TestNativeRefPropsAreTheViewsIDs(t *testing.T) {
	ref, unset := &core.Ref{}, &core.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{Ref: ref, TestID: "box"},
			core.Native{Component: "custom", TestID: "native", Props: map[string]any{"box": ref, "none": unset, "n": 1}},
		}}
	})
	props := app.FindMounted("id:native").NativeProps
	if got, want := props["box"], app.FindMounted("id:box").ID; got != want {
		t.Errorf("box = %v (%T), want the view's ID %v", got, got, want)
	}
	if got := props["none"]; got != core.NodeID(0) {
		t.Errorf("an unset Ref = %v, want 0", got)
	}
	if props["n"] != 1 {
		t.Errorf("another prop = %v", props["n"])
	}
}
