package terminal

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestRefSelectedText(t *testing.T) {
	if got := (&Ref{}).SelectedText(); got != "" {
		t.Fatalf("a ref without a view has %q selected", got)
	}
	app, term, _, ref := mouseApp(t, func(*core.Scope) func() bool { return nil })
	mouseMode(app, term, "one  \r\ntwo", false)
	read := func() (text string) {
		app.Post(func() { text = ref.SelectedText() })
		app.Settle()
		return text
	}
	if got := read(); got != "" {
		t.Fatalf("nothing is selected, but the text is %q", got)
	}
	app.Clipboard = "kept"
	app.Post(ref.SelectAll)
	app.Settle()
	if got := read(); got != "one\ntwo" {
		t.Fatalf("selected text = %q", got)
	}
	if app.Clipboard != "kept" {
		t.Fatalf("reading the selection changed the clipboard to %q", app.Clipboard)
	}
	app.Post(ref.Copy)
	app.Settle()
	if got := read(); got != app.Clipboard {
		t.Fatalf("selected text = %q, but Copy took %q", got, app.Clipboard)
	}
	app.Post(ref.ClearSelection)
	app.Settle()
	if got := read(); got != "" {
		t.Fatalf("the cleared selection still has %q", got)
	}
}
