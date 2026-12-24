package richeditor_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestViewBuiltAgainKeepsTheFocus(t *testing.T) {
	s := session(t, "one\n\ntwo\n")
	var label *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "a")
		return core.VStack(core.Style{}, core.Dynamic(func(*core.Scope) core.Node {
			return richeditor.View{Editor: s, Label: label.Get()}
		}))
	})
	app.Press("id:rich-editor-content >> text:one")
	app.Key("end")
	app.Find("id:rich-editor-caret")
	label.Set("b")
	app.Settle()
	app.Find("role:textbox b")
	if !app.Exists("id:rich-editor-caret") {
		t.Fatal("the caret went with the view before")
	}
	app.Type("role:textbox b", "!")
	if got := s.Markdown(); got != "one!\n\ntwo\n" {
		t.Fatalf("typing after gave %q", got)
	}
}
