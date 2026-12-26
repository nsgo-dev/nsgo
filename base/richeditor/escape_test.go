package richeditor_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// inDialog shows field under a title in an open dialog that Escape closes.
func inDialog(t *testing.T, field core.Node) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		return base.Dialog{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
			Children: []core.Node{core.Text{Content: "title"}, field}}
	}, desktop(), nsgotest.Size(600, 400))
}

// escape presses Escape once and holds the dialog to be open after it, or closed.
func escape(t *testing.T, app *nsgotest.App, open bool, when string) {
	t.Helper()
	app.Key("escape")
	app.Settle()
	if app.Exists("text:title") != open {
		t.Fatalf("%s: Escape left the dialog open %v, want %v", when, !open, open)
	}
}

// TestEscapeClosesTheDialogAroundAField closes the dialog a field is in on the first Escape it has no use for (#6196).
func TestEscapeClosesTheDialogAroundAField(t *testing.T) {
	size := core.Style{Width: core.Pt(300), Height: core.Pt(100)}
	readOnly := session(t, "abc\n")
	readOnly.SetEditable(false)
	for name, field := range map[string]core.Node{
		"richeditor":           richeditor.View{Editor: session(t, "abc\n"), Style: size},
		"read-only richeditor": richeditor.View{Editor: readOnly, Style: size},
		"editor":               editor.Editor{DefaultValue: "abc", Style: size},
		"read-only editor":     editor.Editor{DefaultValue: "abc", ReadOnly: true, Style: size},
		"input":                base.Input{TestID: "input", DefaultValue: "abc", Style: size},
	} {
		t.Run(name, func(t *testing.T) {
			app := inDialog(t, field)
			if name == "input" {
				app.Press("id:input")
			} else {
				app.Press("text:abc >> nth=0")
			}
			escape(t, app, false, "nothing to use it for")
		})
	}
}

// startRich types into a rich editor in a dialog.
func startRich(t *testing.T, s *richeditor.Session, typed string) *nsgotest.App {
	t.Helper()
	app := inDialog(t, richeditor.View{Editor: s, Label: "Doc", Style: core.Style{Width: core.Pt(300), Height: core.Pt(100)}})
	app.Focus("label:Doc")
	app.Settle()
	if typed != "" {
		app.Type("label:Doc", typed)
		app.Settle()
	}
	return app
}

// TestEscapeDismissesASuggestionBeforeTheDialog gives the first Escape to an open suggestion and the next to the dialog.
func TestEscapeDismissesASuggestionBeforeTheDialog(t *testing.T) {
	s := session(t, "")
	app := startRich(t, s, "@jo")
	if !richeditor.SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("typing @jo opened no suggestion")
	}
	escape(t, app, true, "a suggestion")
	if richeditor.SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("Escape left the suggestion")
	}
	escape(t, app, false, "the suggestion dismissed")
}

// TestEscapeEndsACompositionBeforeTheDialog leaves Escape to an input method composing in an editor.
func TestEscapeEndsACompositionBeforeTheDialog(t *testing.T) {
	size := core.Style{Width: core.Pt(300), Height: core.Pt(100)}
	for name, field := range map[string]core.Node{
		"richeditor": richeditor.View{Editor: session(t, "abc\n"), Label: "Doc", Style: size},
		"editor":     editor.Editor{DefaultValue: "abc", Label: "Doc", Style: size},
	} {
		t.Run(name, func(t *testing.T) {
			app := inDialog(t, field)
			app.Focus("label:Doc")
			app.Compose("label:Doc", "ni")
			escape(t, app, true, "composing")
			if app.Exists("text:ni") || app.Find("label:Doc").Composing != "" {
				t.Fatal("Escape left the composition")
			}
			escape(t, app, false, "the composition dropped")
		})
	}
}

// TestEscapeGoesToThePluginThatTakesIt offers Escape to an app's plugin and key binding while they say they have a use for it.
func TestEscapeGoesToThePluginThatTakesIt(t *testing.T) {
	for _, how := range []string{"plugin", "keymap"} {
		t.Run(how, func(t *testing.T) {
			uses := 1
			take := func() bool {
				if uses == 0 {
					return false
				}
				uses--
				return true
			}
			ext := richeditor.Extension{Name: "panel"}
			if how == "plugin" {
				ext.Plugins = func(*richeditor.Schema) []*richeditor.Plugin {
					return []*richeditor.Plugin{{Key: "panel",
						HandleKeyDown: func(v *richeditor.Session, key string) bool {
							if key != "Escape" || !take() {
								return false
							}
							v.Dispatch(v.State().Tr())
							return true
						},
						TakesEscape: func(*richeditor.State) bool { return uses > 0 }}}
				}
			} else {
				ext.Keys = func(*richeditor.Schema) map[string]richeditor.Command {
					return map[string]richeditor.Command{"Escape": func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
						if dispatch == nil {
							return uses > 0
						}
						if !take() {
							return false
						}
						dispatch(st.Tr())
						return true
					}}
				}
			}
			s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: append(richeditor.StarterKit(richeditor.StarterOptions{}), ext)})
			if err != nil {
				t.Fatal(err)
			}
			app := startRich(t, s, "")
			escape(t, app, true, "a plugin's use")
			if uses != 0 {
				t.Fatal("the plugin did not hear Escape")
			}
			escape(t, app, false, "the plugin done")
		})
	}
}
