//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// An input with OnContextMenu takes the secondary click from the browser's menu and runs the Ref's edit actions; one without keeps the browser's.
func TestInputContextMenuAndEditCommands(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-input-menu")
	setStyle(mount, map[string]string{"width": "200px", "height": "200px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	var ref core.Ref
	var scope *core.Scope
	menus := 0
	var text string
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		row := core.Style{Height: core.Pt(30)}
		return core.View{Children: []core.Node{
			core.Input{TestID: "own", Ref: &ref, Style: row, DefaultValue: "Hello world",
				OnChange: func(s string) { text = s }, OnContextMenu: func(core.ContextMenuEvent) { menus++ }},
			core.Input{TestID: "plain", Style: row},
		}}
	}, Options{Mount: "#nsgo-input-menu"}, nil)
	wait := func(what string, ready func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	field := func(id string) js.Value {
		el := mount.Call("querySelector", "[data-testid="+id+"]")
		if el.Truthy() && el.Get("tagName").String() != "INPUT" {
			el = el.Call("querySelector", "input")
		}
		return el
	}
	wait("the mounted fields", func() bool { return field("plain").Truthy() && field("own").Truthy() })
	menu := func(id string) bool {
		ev := js.Global().Get("MouseEvent").New("contextmenu", map[string]any{"bubbles": true, "cancelable": true, "button": 2})
		field(id).Call("dispatchEvent", ev)
		return ev.Get("defaultPrevented").Bool()
	}
	if menu("plain") {
		t.Fatal("an input without OnContextMenu lost the browser's menu")
	}
	own := field("own")
	own.Call("focus")
	own.Call("setSelectionRange", 6, 11)
	if !menu("own") {
		t.Fatal("the browser's menu still opens on an input with OnContextMenu")
	}
	wait("the app's menu", func() bool { return menus == 1 })
	got := make(chan core.EditAction, 1)
	scope.Post(func() { got <- ref.EditActions() })
	if acts := <-got; acts&(core.EditCut|core.EditCopy|core.EditSelectAll) != core.EditCut|core.EditCopy|core.EditSelectAll {
		t.Fatalf("EditActions = %b, want Cut, Copy and Select All", acts)
	}
	scope.Post(ref.Cut)
	wait("the cut", func() bool { return own.Get("value").String() == "Hello " && text == "Hello " })
	scope.Post(ref.SelectAll)
	wait("the selection of all", func() bool { return own.Get("selectionStart").Int() == 0 && own.Get("selectionEnd").Int() == 6 })
	// This test owns the surface's engine; browser listeners last until the per-test page closes, as in the backend's other browser tests.
	s.engine.Close()
}
