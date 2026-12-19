package editor_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// snippetEditor shows an empty editor whose completions are items.
func snippetEditor(t *testing.T, items ...editor.CompletionItem) (*nsgotest.App, *editor.Ref, *string) {
	value := new(string)
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		text := core.NewSignal(cx, "")
		return editor.Editor{
			Ref: ref, Label: "Code", Value: text.Get,
			OnChange:   func(s string) { *value = s; text.Set(s) },
			Completion: true,
			OnCompletionRequest: func(r editor.CompletionRequest) {
				var hits []editor.CompletionItem
				for _, it := range items {
					if r.Query != "" && strings.HasPrefix(it.Label, r.Query) {
						hits = append(hits, it)
					}
				}
				ref.PresentCompletions(r.ID, hits, false)
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	ref.Focus()
	app.Settle()
	return app, ref, value
}

func TestSnippetCompletionWalksItsPlaceholders(t *testing.T) {
	app, ref, value := snippetEditor(t, editor.CompletionItem{Label: "fn", Kind: editor.CompletionSnippet,
		InsertText: "func ${1:name}(${2:args}) {\n\t$0\n}"})
	app.Type("label:Code", "fn")
	app.Find("role:menuitem")
	app.Key("enter")
	if *value != "func name(args) {\n\t\n}" {
		t.Fatalf("expanded to %q", *value)
	}
	if got := ref.SelectedText(); got != "name" {
		t.Fatalf("the first stop selected %q, want name", got)
	}
	app.Type("label:Code", "run")
	app.Key("tab")
	if got := ref.SelectedText(); got != "args" {
		t.Fatalf("tab selected %q, want args", got)
	}
	app.Key("shift+tab")
	if got := ref.SelectedText(); got != "run" {
		t.Fatalf("shift+tab selected %q, want run", got)
	}
	app.Key("tab")
	app.Type("label:Code", "x")
	app.Key("tab")
	if *value != "func run(x) {\n\t\n}" {
		t.Fatalf("typed %q", *value)
	}
	if s := ref.Selections(); len(s) != 1 || s[0].Head != (editor.Position{Line: 1, Column: 1}) || s[0].Anchor != s[0].Head {
		t.Fatalf("$0 put the caret at %+v", s)
	}
	// Tab past $0 ends the walk: the next one indents.
	app.Key("tab")
	app.Key("tab")
	if *value != "func run(x) {\n\t    \n}" {
		t.Fatalf("tab after the walk: %q", *value)
	}
}

func TestSnippetCompletionEditsLinkedPlaceholdersAndEndsOnEscape(t *testing.T) {
	app, ref, value := snippetEditor(t, editor.CompletionItem{Label: "swap", Kind: editor.CompletionSnippet,
		InsertText: "${1:a}, ${2:b} = ${2:b}, ${1:a}"})
	app.Type("label:Code", "sw")
	app.Find("role:menuitem")
	app.Key("enter")
	if *value != "a, b = b, a" || len(ref.Selections()) != 2 {
		t.Fatalf("expanded to %q with %d selections", *value, len(ref.Selections()))
	}
	app.Type("label:Code", "x")
	app.Key("tab")
	app.Type("label:Code", "y")
	if *value != "x, y = y, x" {
		t.Fatalf("linked placeholders gave %q", *value)
	}
	app.Key("escape")
	app.Key("escape")
	app.Key("tab")
	if *value != "x, y = y    , x" {
		t.Fatalf("tab after escape did not indent: %q", *value)
	}
}

func TestEditorReportsItsScrolling(t *testing.T) {
	var text strings.Builder
	for i := range 100 {
		text.WriteString("line " + strconv.Itoa(i) + strings.Repeat(" long", 40) + "\n")
	}
	var events []core.ScrollEvent
	ref := &editor.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return editor.Editor{Ref: ref, DefaultValue: text.String(), LineHeight: 20,
			OnScroll: func(ev core.ScrollEvent) { events = append(events, ev) },
			Style:    core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	})
	app.Settle()
	if len(events) == 0 {
		t.Fatal("no scroll reported once laid out")
	}
	ev := events[len(events)-1]
	if ev.Size.Height != 200 || ev.Size.Width != 400 || ev.Offset != (core.Point{}) {
		t.Fatalf("first report %+v", ev)
	}
	if ev.ContentSize.Height < 100*20 || ev.ContentSize.Width <= 400 {
		t.Fatalf("content %+v, want 100 rows and lines wider than the viewport", ev.ContentSize)
	}
	n := len(events)
	ref.SetScrollOffset(core.Point{X: 30, Y: 500})
	app.Settle()
	if len(events) == n {
		t.Fatal("scrolling reported nothing")
	}
	if ev := events[len(events)-1]; ev.Offset != (core.Point{X: 30, Y: 500}) || ev.ContentSize != events[n-1].ContentSize {
		t.Fatalf("after scrolling %+v", ev)
	}
	n = len(events)
	app.Settle()
	if len(events) != n {
		t.Fatalf("reported %d times with nothing changed", len(events)-n)
	}
}
