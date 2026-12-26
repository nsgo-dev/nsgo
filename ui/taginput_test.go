package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestTagInput adds tags on Return, keeping the focus, and at commas, drops repeats, removes
// one from its button and the last with Backspace in the empty field.
func TestTagInput(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var tags *core.Signal[[]string]
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			tags = core.NewSignalFunc(cx, []string{"design"}, slices.Equal)
			return TagInput{TestID: "tags", Label: "Tags", Tags: tags.Get, OnChange: tags.Set,
				Accept:      func(s string) bool { return s != "bad" },
				RemoveLabel: func(s string) string { return "Remove " + s }}
		})
		if got := app.Find("label:Tags").Input.CaretColor; got != p.Accent {
			t.Fatalf("caret = %x, want the accent", got)
		}
		if got := app.Find("tags >> design").Parent.Style.Cursor; got != core.CursorDefault {
			t.Fatalf("a tag's cursor = %v, want the arrow", got)
		}
		app.Type("label:Tags", "go")
		app.Submit("label:Tags")
		if !app.Find("label:Tags").Focused {
			t.Fatal("the field lost the focus on Return")
		}
		app.Type("label:Tags", "ui, design, bad, docs")
		if got := tags.Get(); !slices.Equal(got, []string{"design", "go", "ui"}) {
			t.Fatalf("tags = %v, want design, go and ui", got)
		}
		if got := app.Find("label:Tags").Text; got != "bad, docs" {
			t.Fatalf("the field holds %q, want the rejected and the unfinished tags", got)
		}
		app.Press("label:Remove go")
		if got := tags.Get(); !slices.Equal(got, []string{"design", "ui"}) {
			t.Fatalf("after removing go, tags = %v", got)
		}
		app.Clear("label:Tags")
		app.Key("Backspace")
		if got := tags.Get(); !slices.Equal(got, []string{"design"}) {
			t.Fatalf("backspace in the empty field left %v", got)
		}
		app.Find("tags >> design")
	})
}

// TestTagInputLabelFunc renames the field while it keeps the focus and the text that is not a tag yet (#6459).
func TestTagInputLabelFunc(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var label *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			label = core.NewSignal(cx, "Domain 2")
			return TagInput{LabelFunc: label.Get, Tags: func() []string { return nil }}
		})
		app.Type("label:Domain 2", "example")
		app.Post(func() { label.Set("Domain 1") })
		app.Settle()
		if v := app.Find("label:Domain 1"); !v.Focused || v.Text != "example" {
			t.Fatalf("renamed, the field holds %q, focused %v", v.Text, v.Focused)
		}
	})
}

// TestTagInputDraft tells a form which text in the field is not a tag, not entered yet or refused, so a save can stop on it, and that nothing is left once it became tags or was cleared (#5970).
func TestTagInputDraft(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var log []string
		var saved []string
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			tags := core.NewSignalFunc(cx, nil, slices.Equal[[]string])
			draft := core.NewSignal(cx, "")
			return core.View{Children: []core.Node{
				TagInput{Label: "Domains", Tags: tags.Get, Accept: func(s string) bool { return s != "b_d" },
					OnChange: func(next []string) { log = append(log, "tags "+strings.Join(next, " ")); tags.Set(next) },
					OnDraftChange: func(s string) {
						// A text typed letter by letter counts once.
						if n := len(log); n > 0 && s != "" && strings.HasPrefix(log[n-1], "draft ") {
							log = log[:n-1]
						}
						log = append(log, "draft "+s)
						draft.Set(s)
					}},
				Input{Label: "Name"},
				Button{Text: "Save", OnPress: func() {
					if draft.GetUntracked() == "" {
						saved = tags.GetUntracked()
					}
				}},
			}}
		})
		heard := func(what string, want ...string) {
			t.Helper()
			if !slices.Equal(log, want) {
				t.Fatalf("%s: heard %q, want %q", what, log, want)
			}
			log = nil
		}
		app.Type("label:Domains", "a")
		heard("typed", "draft a")
		app.Submit("label:Domains")
		heard("Return", "tags a", "draft ")
		app.Type("label:Domains", "b_d")
		app.Submit("label:Domains")
		heard("refused", "draft b_d")
		app.Press("Save")
		if saved != nil {
			t.Fatalf("saved %v with a refused text in the field", saved)
		}
		app.Clear("label:Domains")
		app.Type("label:Domains", "c, d")
		heard("a comma", "draft c", "tags a c", "draft d")
		app.Focus("label:Name")
		heard("left the field", "tags a c d", "draft ")
		app.Press("Save")
		if want := []string{"a", "c", "d"}; !slices.Equal(saved, want) {
			t.Fatalf("saved %v, want %v", saved, want)
		}
	})
}
