package editor_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEscapeTakesOneStepBeforeTheDialog gives each thing the editor has open or selected one Escape, the dialog around it the next one after the last (#6196).
func TestEscapeTakesOneStepBeforeTheDialog(t *testing.T) {
	at := func(line, from, to int) editor.Selection {
		return editor.Selection{Anchor: editor.Position{Line: line, Column: from}, Head: editor.Position{Line: line, Column: to}}
	}
	type step struct {
		what string
		done func(app *nsgotest.App, ref *editor.Ref) bool
	}
	carets := func(n int, text string) func(*nsgotest.App, *editor.Ref) bool {
		return func(_ *nsgotest.App, ref *editor.Ref) bool {
			return len(ref.Selections()) == n && ref.SelectedText() == text
		}
	}
	list := step{"a completion", func(app *nsgotest.App, _ *editor.Ref) bool { return !app.Exists("role:menuitem") }}
	for name, c := range map[string]struct {
		readOnly bool
		open     func(app *nsgotest.App, ref *editor.Ref)
		shown    func(app *nsgotest.App, ref *editor.Ref) bool
		steps    []step
	}{
		"completion": {
			open:  func(app *nsgotest.App, _ *editor.Ref) { app.Type("label:Code", "sw") },
			shown: func(app *nsgotest.App, _ *editor.Ref) bool { return app.Exists("role:menuitem") },
			steps: []step{list},
		},
		"inline completion": {
			open: func(app *nsgotest.App, _ *editor.Ref) {
				app.Type("label:Code", "hel")
				app.Advance(time.Second)
			},
			shown: func(app *nsgotest.App, _ *editor.Ref) bool { return app.Exists("text:lo()") },
			steps: []step{{"an inline completion", func(app *nsgotest.App, _ *editor.Ref) bool { return !app.Exists("text:lo()") }}},
		},
		"snippet": {
			// Its linked placeholders are two selections with text.
			open: func(app *nsgotest.App, _ *editor.Ref) {
				app.Type("label:Code", "sw")
				app.Key("enter")
			},
			shown: carets(2, "a"),
			steps: []step{
				{"a snippet", carets(2, "a")},
				{"several carets", carets(1, "a")},
				{"a selection", carets(1, "")},
			},
		},
		"several carets": {
			open: func(_ *nsgotest.App, ref *editor.Ref) {
				ref.SetSelections([]editor.Selection{at(0, 1, 1), at(1, 1, 1)})
			},
			shown: carets(2, ""),
			steps: []step{{"several carets", carets(1, "")}},
		},
		"selection": {
			open:  func(_ *nsgotest.App, ref *editor.Ref) { ref.SetSelections([]editor.Selection{at(0, 0, 3)}) },
			shown: carets(1, "one"),
			steps: []step{{"a selection", carets(1, "")}},
		},
		"read-only selection": {
			readOnly: true,
			open:     func(_ *nsgotest.App, ref *editor.Ref) { ref.SetSelections([]editor.Selection{at(0, 0, 3)}) },
			shown:    carets(1, "one"),
			steps:    []step{{"a selection", carets(1, "")}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			ref := &editor.Ref{}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				open := core.NewSignal(cx, true)
				return base.Dialog{Open: open.Get, OnOpenChange: func(o bool, _ base.Reason) { open.Set(o) },
					Children: []core.Node{core.Text{Content: "title"}, editor.Editor{
						Ref: ref, Label: "Code", DefaultValue: "one\ntwo\n", ReadOnly: c.readOnly, Completion: true,
						OnCompletionRequest: func(r editor.CompletionRequest) {
							var items []editor.CompletionItem
							if r.Query == "s" || r.Query == "sw" {
								items = []editor.CompletionItem{{Label: "swap", Snippet: true, InsertText: "${1:a}, ${1:a}"}}
							}
							ref.PresentCompletions(r.ID, items, false)
						},
						OnInlineCompletionRequest: func(r editor.InlineCompletionRequest) {
							if name == "inline completion" {
								ref.PresentInlineCompletion(r.ID, "lo()")
							}
						},
						Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
					}}}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), nsgotest.Size(600, 400))
			ref.SetSelections([]editor.Selection{at(2, 0, 0)})
			ref.Focus()
			app.Settle()
			c.open(app, ref)
			app.Settle()
			if !c.shown(app, ref) {
				t.Fatalf("nothing for Escape to take: selections %+v\n%s", ref.Selections(), app.Dump())
			}
			for _, s := range c.steps {
				app.Key("escape")
				app.Settle()
				if !app.Exists("text:title") {
					t.Fatalf("Escape closed the dialog rather than take %s", s.what)
				}
				if !s.done(app, ref) {
					t.Fatalf("Escape did not take %s: selections %+v", s.what, ref.Selections())
				}
			}
			app.Key("escape")
			app.Settle()
			if app.Exists("text:title") {
				t.Fatal("Escape with nothing left to take kept the dialog open")
			}
		})
	}
}
