//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/core"
)

// A custom editor's field shows its document, as browser screen readers read the focused element's own text, and edits there reach the field's value, which stands for a part of the document.
func TestInputShowsItsAccessibilityDocument(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-input-document")
	setStyle(mount, map[string]string{"width": "300px", "height": "200px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	// A sink holding the middle line of three, which the editor writes
	// with a paragraph separator where the document breaks a line.
	const before, after = "first 😀\n", "\nlast"
	var value *core.Signal[string]
	var caret *core.Signal[int]
	var scope *core.Scope
	compositions := 0
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		value = core.NewSignal(cx, "middle")
		caret = core.NewSignal(cx, 6)
		return core.Input{TestID: "doc", Label: "Document", Value: value.Get, Style: core.Style{Width: core.Pt(2), Height: core.Pt(20)},
			OnChange:            func(v string) { value.Set(v); caret.Set(len(utf16.Encode([]rune(v)))) },
			OnCompositionChange: func(core.Composition) { compositions++ },
			AccessibilityDocument: func() core.AccessibilityDocument {
				v := value.Get()
				start := len(utf16.Encode([]rune(before)))
				end := start + len(utf16.Encode([]rune(v)))
				at := start + caret.Get()
				return core.AccessibilityDocument{Text: before + v + after, Selection: core.TextRange{Start: at, End: at}, Value: core.TextRange{Start: start, End: end}}
			}}
	}, Options{Mount: "#nsgo-input-document"}, nil)
	defer s.engine.Close()
	wait := func(what string, ready func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ready(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	var field js.Value
	wait("the field", func() bool {
		field = mount.Call("querySelector", `[data-testid="doc"] textarea, textarea[data-testid="doc"]`)
		return field.Truthy() && field.Get("value").String() == before+"middle"+after
	})
	if got := field.Call("getAttribute", "aria-label").String(); got != "Document" {
		t.Fatalf("aria-label %q", got)
	}
	// The caret stands at the value's end, after "first 😀\nmiddle".
	field.Call("focus")
	wait("the document's selection", func() bool {
		return field.Get("selectionStart").Int() == 15 && field.Get("selectionEnd").Int() == 15
	})
	get := func() string {
		ch := make(chan string, 1)
		scope.Post(func() { ch <- value.GetUntracked() })
		return <-ch
	}
	// Typing at the caret goes to the value.
	doc.Call("execCommand", "insertText", false, "!")
	wait("the typed value", func() bool { return get() == "middle!" })
	wait("the document with it", func() bool {
		return field.Get("value").String() == before+"middle!"+after && field.Get("selectionStart").Int() == 16
	})
	// An edit outside what the value stands for is undone.
	field.Call("setSelectionRange", 0, 0)
	doc.Call("execCommand", "insertText", false, "Z")
	wait("the undone edit", func() bool { return field.Get("value").String() == before+"middle!"+after })
	if got := get(); got != "middle!" {
		t.Fatalf("an edit outside the value made it %q", got)
	}
	// A composition's text goes to the value, and a document the app sets
	// meanwhile waits for its end.
	field.Call("setSelectionRange", 16, 16)
	field.Call("dispatchEvent", js.Global().Get("CompositionEvent").New("compositionstart", map[string]any{"data": ""}))
	doc.Call("execCommand", "insertText", false, "ni")
	wait("the composed value", func() bool { return get() == "middle!ni" })
	scope.Post(func() { caret.Set(0) })
	time.Sleep(50 * time.Millisecond)
	if got := field.Get("selectionStart").Int(); got != 18 {
		t.Fatalf("the document moved the caret to %d during the composition", got)
	}
	field.Call("dispatchEvent", js.Global().Get("CompositionEvent").New("compositionend", map[string]any{"data": "ni"}))
	wait("the document after the composition", func() bool { return field.Get("selectionStart").Int() == 9 })
	if compositions == 0 {
		t.Fatal("the composition was not reported")
	}
}
