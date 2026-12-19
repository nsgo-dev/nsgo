//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"
)

// TestBrowserClipboardWriteReportsItsResult hears the Clipboard API's promise, and the copy command where the promise is refused or the API is missing.
func TestBrowserClipboardWriteReportsItsResult(t *testing.T) {
	g := js.Global()
	navigator, obj := g.Get("Navigator").Get("prototype"), g.Get("Object")
	initial := obj.Call("getOwnPropertyDescriptor", navigator, "clipboard")
	t.Cleanup(func() {
		if initial.Type() == js.TypeUndefined {
			g.Get("navigator").Delete("clipboard")
		} else {
			obj.Call("defineProperty", navigator, "clipboard", initial)
		}
	})
	setClipboardAPI := func(api js.Value) {
		obj.Call("defineProperty", navigator, "clipboard", map[string]any{"get": js.FuncOf(func(js.Value, []js.Value) any { return api }), "configurable": true})
	}
	// A document whose copy command answers copied, recording what it copied.
	fake := g.Get("Function").New("copied", `
		const doc = {activeElement: null, copies: [], body: {appendChild() {}}};
		doc.createElement = () => ({style: {setProperty() {}}, select() {}, remove() {}, get value() { return this.v }, set value(v) { this.v = v; doc.last = v }});
		doc.execCommand = () => { doc.copies.push(doc.last); return copied };
		return doc;`)
	write := func(s *surface, text string) error {
		got := make(chan error, 1)
		s.setClipboard(text, func(err error) { got <- err })
		select {
		case err := <-got:
			return err
		case <-time.After(5 * time.Second):
			t.Fatalf("the write of %q was never answered", text)
			return nil
		}
	}
	promise := func(resolve bool) js.Value {
		return g.Get("Function").New("resolve", `return {writeText: () => resolve ? Promise.resolve() : Promise.reject(new Error("denied"))}`).Invoke(resolve)
	}

	s := &surface{doc: fake.Invoke(false)}
	setClipboardAPI(promise(true))
	if err := write(s, "a"); err != nil {
		t.Errorf("a write the Clipboard API took = %v", err)
	}
	if s.doc.Get("copies").Length() != 0 {
		t.Error("a write the Clipboard API took also ran the copy command")
	}
	setClipboardAPI(promise(false))
	if err := write(s, "b"); err == nil {
		t.Error("a write both the API and the copy command refused reported written")
	}
	s = &surface{doc: fake.Invoke(true)}
	if err := write(s, "c"); err != nil {
		t.Errorf("a write the copy command took after the API refused it = %v", err)
	}
	setClipboardAPI(js.Undefined())
	if err := write(s, "d"); err != nil {
		t.Errorf("a write the copy command took without the API = %v", err)
	}
	if copies := s.doc.Get("copies"); copies.Length() != 2 || copies.Index(0).String() != "c" || copies.Index(1).String() != "d" {
		t.Errorf("the copy command copied %v", copies)
	}
}
