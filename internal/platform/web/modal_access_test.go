//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// TestAPageSheetOverADialogStaysAccessible holds a screen reader to reach a dialog and a sheet the page opens over it, and not the page: what a modal covers is inert, and no aria-modal keeps the reader from what is above it.
func TestAPageSheetOverADialogStaysAccessible(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-modal-access")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	button := func(id string) core.Node { return core.View{TestID: id, Role: core.RoleButton, Label: id} }
	ready := make(chan func(dialog, sheet bool), 1)
	s := open(func(cx *core.Scope) core.Node {
		dialog, sheet := core.NewSignal(cx, false), core.NewSignal(cx, false)
		ready <- func(d, s bool) { cx.Post(func() { dialog.Set(d); sheet.Set(s) }) }
		return core.View{Children: []core.Node{
			button("page"),
			base.Dialog{Open: dialog.Get, Children: []core.Node{button("in-dialog")}},
			base.Sheet{Open: sheet.Get, Children: []core.Node{button("in-sheet")}},
		}}
	}, Options{Mount: "#nsgo-modal-access"}, nil)
	defer s.engine.Close()
	show := <-ready
	reached := func(id string) bool {
		el := mount.Call("querySelector", "[data-testid="+id+"]")
		if !el.Truthy() || el.Call("closest", "[inert]").Truthy() {
			return false
		}
		modals := mount.Call("querySelectorAll", "[aria-modal=true]")
		for i := range modals.Length() {
			if !modals.Index(i).Call("contains", el).Bool() {
				return false
			}
		}
		return true
	}
	for _, step := range []struct {
		dialog, sheet bool
		want          [3]bool // page, in-dialog, in-sheet
	}{
		{false, false, [3]bool{true, false, false}},
		{true, false, [3]bool{false, true, false}},
		{true, true, [3]bool{false, true, true}},
		{true, false, [3]bool{false, true, false}},
		{false, false, [3]bool{true, false, false}},
	} {
		show(step.dialog, step.sheet)
		var got [3]bool
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			got = [3]bool{reached("page"), reached("in-dialog"), reached("in-sheet")}
			if got == step.want || time.Now().After(deadline) {
				break
			}
		}
		if got != step.want {
			t.Errorf("with the dialog open %t and the sheet %t, a screen reader reaches the page, the dialog and the sheet %v, want %v", step.dialog, step.sheet, got, step.want)
		}
	}
}
