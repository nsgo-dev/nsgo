package keys_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEscapeInAnEditorGoesBack holds the platform to give a focused editor the Escape it has a use for, a suggestion or a selection, and to go back with the next one, as from a field (#6196).
func TestEscapeInAnEditorGoesBack(t *testing.T) {
	switch nsgotest.Target() {
	case "watchos_simulator":
		t.Skip("a watch has no hardware keyboard")
	case "android", "ios_simulator":
		t.Skip("a hardware keyboard's Escape does not go back")
	}
	style := core.Style{Width: core.Pt(280), Height: core.Pt(80), Color: core.ColorText}
	for _, name := range []string{"rich editor", "code editor"} {
		t.Run(name, func(t *testing.T) {
			var field core.Node
			var focus, use func()
			var used func() bool
			if name == "rich editor" {
				s, err := richeditor.NewSession(richeditor.SessionConfig{
					Extensions: append(richeditor.StarterKit(richeditor.StarterOptions{}), richeditor.Mention(richeditor.MentionOptions{}))})
				if err != nil {
					t.Fatal(err)
				}
				ref := &richeditor.Ref{}
				field = richeditor.View{Editor: s, Ref: ref, Label: "Document", Style: style}
				focus, use = ref.Focus, func() { s.TypeText("@jo", nil) }
				used = func() bool { return richeditor.SuggestionStateOf(s.State(), "mention").Active }
			} else {
				ref := &editor.Ref{}
				field = editor.Editor{DefaultValue: "abc", Ref: ref, Label: "Document", Style: style}
				focus, use = ref.Focus, func() { ref.Run(editor.SelectAll) }
				used = func() bool { return ref.SelectedText() != "" }
			}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				open := core.NewSignal(cx, true)
				return core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
					return core.Modal{TestID: "modal", Children: []core.Node{field}, OnRequestClose: func(string) { open.Set(false) }}
				}}
			}, nsgotest.Size(300, 120))
			app.Post(focus)
			app.WaitUntil(5*time.Second, func() bool { return app.Find("role:textbox").Focused })
			app.Post(use)
			app.Settle()
			held := func() (held bool) {
				app.Post(func() { held = used() })
				app.Settle()
				return held
			}
			if !held() {
				t.Fatal("the editor has nothing for Escape to take")
			}
			app.Key("escape")
			app.WaitUntil(5*time.Second, func() bool { return !held() })
			if !app.Exists("id:modal") {
				t.Fatal("the Escape the editor took closed the modal too")
			}
			app.Key("escape")
			app.WaitForGone("id:modal", 5*time.Second)
		})
	}
}
