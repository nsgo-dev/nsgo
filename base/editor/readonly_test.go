package editor_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEditorReadOnlySinkAndKeyBindings(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		name := "editable"
		if readOnly {
			name = "read-only"
		}
		t.Run(name, func(t *testing.T) {
			var ref editor.Ref
			var changes []string
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return editor.Editor{
					Ref:          &ref,
					Label:        "Code",
					DefaultValue: "one two\nthree",
					ReadOnly:     readOnly,
					Search:       func() editor.Search { return editor.Search{Query: "three"} },
					OnChange:     func(text string) { changes = append(changes, text) },
					Style:        core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
			})
			sink := app.Find("label:Code")
			if sink.Kind != nsgotest.KindInput {
				t.Fatalf("label:Code is %v, want the hidden input sink", sink.Kind)
			}
			if sink.Input.Readonly != readOnly {
				t.Fatalf("sink Readonly = %v, want %v", sink.Input.Readonly, readOnly)
			}

			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0}, Head: editor.Position{Line: 0}}})
			ref.Focus()
			app.Settle()
			if !sink.Focused {
				t.Fatal("the editor's sink did not take focus")
			}

			// Arrow keys move the caret.
			app.Key("right")
			if got := ref.Selections()[0].Head; got != (editor.Position{Line: 0, Column: 1}) {
				t.Fatalf("right moved the caret to %+v, want 0:1", got)
			}
			app.Key("down")
			if got := ref.Selections()[0].Head; got != (editor.Position{Line: 1, Column: 1}) {
				t.Fatalf("down moved the caret to %+v, want 1:1", got)
			}

			// Shift with an arrow key extends the selection.
			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0}, Head: editor.Position{Line: 0}}})
			app.Settle()
			app.Key("shift+right")
			app.Key("shift+right")
			app.Key("shift+right")
			if got := ref.SelectedText(); got != "one" {
				t.Fatalf("shift+right selected %q, want %q", got, "one")
			}
			if got := ref.Selections()[0]; got != (editor.Selection{
				Anchor: editor.Position{Line: 0},
				Head:   editor.Position{Line: 0, Column: 3},
			}) {
				t.Fatalf("shift+right left %+v, want 0:0 to 0:3", got)
			}

			// Copy reads the selection through the editor's key binding.
			app.Clipboard = ""
			app.Key("mod+c")
			if got := app.Clipboard; got != "one" {
				t.Fatalf("mod+c copied %q, want %q", got, "one")
			}

			// Select all selects the whole document through the editor's key binding.
			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0}, Head: editor.Position{Line: 0}}})
			app.Settle()
			app.Key("mod+a")
			if got := ref.SelectedText(); got != "one two\nthree" {
				t.Fatalf("mod+a selected %q, want %q", got, "one two\nthree")
			}

			// Find selects the next match through the editor's key binding.
			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0}, Head: editor.Position{Line: 0}}})
			app.Settle()
			app.Key("f3")
			if got := ref.SelectedText(); got != "three" {
				t.Fatalf("f3 selected %q, want %q", got, "three")
			}
			if got := ref.Selections()[0].Head; got != (editor.Position{Line: 1, Column: 5}) {
				t.Fatalf("f3 moved the caret to %+v, want 1:5", got)
			}

			// Typing and deletion change only the editable editor.
			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Line: 0, Column: 3}, Head: editor.Position{Line: 0, Column: 3}}})
			app.Settle()
			before := len(changes)
			app.Key("x")
			app.Key("backspace")
			app.Key("delete")
			app.Settle()
			want, wantChanges := "onetwo\nthree", 3
			if readOnly {
				want, wantChanges = "one two\nthree", 0
			}
			if got := ref.Value(); got != want {
				t.Fatalf("after typing and deletion the text is %q, want %q", got, want)
			}
			if got := len(changes) - before; got != wantChanges {
				t.Fatalf("after typing and deletion OnChange ran %d times, want %d", got, wantChanges)
			}
		})
	}
}

func TestEditorReadOnlyDismissesAndBlocksCompletionsAndSnippets(t *testing.T) {
	t.Run("closes_completion_menu_and_ends_snippet_walk", func(t *testing.T) {
		var ro *core.Signal[bool]
		var ref editor.Ref
		accepts := 0
		requests := 0
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			ro = core.NewSignal(cx, false)
			return editor.Editor{
				Ref:          &ref,
				Label:        "Code",
				DefaultValue: "",
				ReadOnlyFunc: ro.Get,
				Completion:   true,
				OnCompletionRequest: func(r editor.CompletionRequest) {
					requests++
					ref.PresentCompletions(r.ID, []editor.CompletionItem{{
						Label:      "fn",
						Kind:       "snippet",
						Snippet:    true,
						InsertText: "func ${1:name}(${2:args}) {\n\t$0\n}",
					}}, false)
				},
				OnCompletionAccept: func(editor.CompletionAcceptEvent) { accepts++ },
				Style:              core.Style{Width: core.Pt(400), Height: core.Pt(300)},
			}
		})
		ref.Focus()
		app.Settle()

		// Open completion menu by typing, then flip read-only on: menu closes and Enter/Tab do not accept.
		app.Type("label:Code", "fn")
		if !app.Exists("role:menuitem") {
			t.Fatal("completion menu did not open")
		}
		app.Post(func() { ro.Set(true) })
		app.Settle()
		if app.Exists("role:menuitem") {
			t.Fatal("completion menu stayed open after ReadOnlyFunc turned true")
		}
		if !app.Find("label:Code").Input.Readonly {
			t.Fatal("sink Input.Readonly did not become true")
		}
		app.Key("enter")
		app.Key("tab")
		if accepts != 0 || ref.Value() != "fn" {
			t.Fatalf("read-only editor accepted completion: accepts=%d value=%q", accepts, ref.Value())
		}

		// ShowCompletions while read-only emits no request.
		beforeReq := requests
		app.Post(func() { ref.ShowCompletions() })
		app.Settle()
		if requests != beforeReq {
			t.Fatalf("ShowCompletions while read-only emitted %d requests, want 0", requests-beforeReq)
		}

		// Re-enable, accept snippet to enter snippet placeholder walk, then flip read-only on: walk ends.
		app.Post(func() { ro.Set(false) })
		app.Settle()
		app.Post(func() { ref.ShowCompletions() })
		app.Settle()
		if !app.Exists("role:menuitem") {
			t.Fatal("completion menu did not reopen after ReadOnlyFunc turned false")
		}
		app.Key("enter")
		if got := ref.SelectedText(); got != "name" {
			t.Fatalf("snippet first stop = %q, want name", got)
		}
		app.Post(func() { ro.Set(true) })
		app.Settle()
		// Tab must no longer advance to the second placeholder ("args").
		app.Key("tab")
		if got := ref.SelectedText(); got != "name" {
			t.Fatalf("read-only Tab moved snippet stop to %q, want name unchanged", got)
		}
	})

	t.Run("in_flight_completion_answer_ignored_when_read_only", func(t *testing.T) {
		var ro *core.Signal[bool]
		var ref editor.Ref
		var pendingID int
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			ro = core.NewSignal(cx, false)
			return editor.Editor{
				Ref:          &ref,
				Label:        "Code",
				DefaultValue: "pr",
				ReadOnlyFunc: ro.Get,
				Completion:   true,
				OnCompletionRequest: func(r editor.CompletionRequest) {
					pendingID = r.ID
				},
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
			}
		})
		ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Column: 2}, Head: editor.Position{Column: 2}}})
		ref.Focus()
		app.Settle()

		// Request while editable, then flip read-only and answer in the same batch.
		app.Post(func() { ref.ShowCompletions() })
		app.Settle()
		if pendingID == 0 {
			t.Fatal("completion request did not fire")
		}
		app.Post(func() {
			ro.Set(true)
			ref.PresentCompletions(pendingID, []editor.CompletionItem{{Label: "println"}}, false)
		})
		app.Settle()
		if app.Exists("role:menuitem") {
			t.Fatal("in-flight completion answer showed while read-only")
		}

		// Recovery once editable again.
		app.Post(func() { ro.Set(false) })
		app.Settle()
		app.Post(func() { ref.ShowCompletions() })
		app.Settle()
		app.Post(func() { ref.PresentCompletions(pendingID, []editor.CompletionItem{{Label: "println"}}, false) })
		app.Settle()
		if !app.Exists("role:menuitem") {
			t.Fatal("completion did not recover after ReadOnlyFunc returned to false")
		}
	})

	t.Run("inline_completions_cancelled_dismissed_and_recovered", func(t *testing.T) {
		var ro *core.Signal[bool]
		var ref editor.Ref
		var inlineReqs []int
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			ro = core.NewSignal(cx, false)
			return editor.Editor{
				Ref:                   &ref,
				Label:                 "Code",
				DefaultValue:          "",
				ReadOnlyFunc:          ro.Get,
				Completion:            true,
				InlineCompletionDelay: 100 * time.Millisecond,
				OnInlineCompletionRequest: func(r editor.InlineCompletionRequest) {
					inlineReqs = append(inlineReqs, r.ID)
				},
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
			}
		})
		ref.Focus()
		app.Settle()

		// Typing schedules inline completion; flipping read-only before delay cancels timer.
		app.Type("label:Code", "he")
		app.Post(func() { ro.Set(true) })
		app.Settle()
		app.Advance(200 * time.Millisecond)
		if len(inlineReqs) != 0 {
			t.Fatalf("pending inline completion fired while read-only: %v", inlineReqs)
		}

		// Re-enable, type, let request fire, present ghost text, then flip read-only: ghost text dismisses and Tab does not insert.
		app.Post(func() { ro.Set(false) })
		app.Settle()
		app.Type("label:Code", "l")
		app.Advance(150 * time.Millisecond)
		if len(inlineReqs) != 1 {
			t.Fatalf("inline requests = %v, want 1", inlineReqs)
		}
		app.Post(func() { ref.PresentInlineCompletion(inlineReqs[0], "lo()") })
		app.Settle()
		if !app.Exists("text:lo()") {
			t.Fatal("inline ghost text did not show")
		}
		app.Post(func() { ro.Set(true) })
		app.Settle()
		if app.Exists("text:lo()") {
			t.Fatal("inline ghost text stayed visible while read-only")
		}
		app.Key("tab")
		if got := ref.Value(); got != "hel" {
			t.Fatalf("read-only Tab changed text to %q, want hel", got)
		}

		// In-flight inline answer arriving in the same batch as ReadOnlyFunc=true is ignored.
		app.Post(func() { ro.Set(false) })
		app.Settle()
		app.Type("label:Code", "l")
		app.Advance(150 * time.Millisecond)
		if len(inlineReqs) != 2 {
			t.Fatalf("inline requests = %v, want 2", inlineReqs)
		}
		app.Post(func() {
			ro.Set(true)
			ref.PresentInlineCompletion(inlineReqs[1], "o()")
		})
		app.Settle()
		if app.Exists("text:o()") {
			t.Fatal("in-flight inline completion showed while read-only")
		}
	})
}
