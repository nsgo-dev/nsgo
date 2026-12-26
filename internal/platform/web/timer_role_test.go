//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestTimerARIA gives a timer ARIA's timer, whose implicit aria-live is off: it states none unless the app asks for one.
func TestTimerARIA(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-timer-role")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.Text{TestID: "quiet", Role: core.RoleTimer, Content: "0:10"},
			core.Text{TestID: "spoken", Role: core.RoleTimer, LiveRegion: core.LiveRegionPolite, Content: "0:10"},
		}}
	}, Options{Mount: "#nsgo-timer-role"}, nil)
	defer s.engine.Close()
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	for id, live := range map[string]string{"quiet": "", "spoken": "polite"} {
		el := find(id)
		for deadline := time.Now().Add(5 * time.Second); !el.Truthy() || !el.Call("hasAttribute", "role").Bool(); el = find(id) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", id)
			}
			time.Sleep(10 * time.Millisecond)
		}
		got := ""
		if el.Call("hasAttribute", "aria-live").Bool() {
			got = el.Call("getAttribute", "aria-live").String()
		}
		if role := el.Call("getAttribute", "role").String(); role != "timer" || got != live {
			t.Errorf("%s has role %q and aria-live %q, want timer and %q", id, role, got, live)
		}
	}
}
