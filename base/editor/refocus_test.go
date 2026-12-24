package editor

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEditorBuiltAgainKeepsTheFocus(t *testing.T) {
	caretColor := core.RGB(0x123456)
	var label *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "a")
		return core.VStack(core.Style{}, core.Dynamic(func(*core.Scope) core.Node {
			return Editor{TestID: "editor", Label: label.Get(), DefaultValue: "one",
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}, Styles: Styles{Caret: core.Style{Background: caretColor}}}
		}))
	})
	app.Type("id:editor", "x")
	if len(findViewsByBg(app.Find("id:editor-text"), caretColor)) != 1 {
		t.Fatal("no caret")
	}
	label.Set("b")
	app.Settle()
	app.Find("role:textbox b")
	if len(findViewsByBg(app.Find("id:editor-text"), caretColor)) != 1 {
		t.Fatal("the caret went with the editor before")
	}
}
