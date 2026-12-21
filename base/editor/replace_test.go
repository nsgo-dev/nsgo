package editor_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestProgrammaticReplacementUpdatesDerivedStateAndResetsHistory(t *testing.T) {
	type mode int
	const (
		modeSetValue mode = iota
		modeSetValueOutsideHistory
		modeControlledValue
	)
	for _, tc := range []struct {
		name        string
		mode        mode
		wantChanges int
	}{
		{"SetValue", modeSetValue, 1},
		{"SetValueOutsideHistory", modeSetValueOutsideHistory, 1},
		{"ControlledValue", modeControlledValue, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			var searchRes editor.SearchResult
			var lastSel []editor.Selection
			changes := 0

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, "foo bar foo")
				ed := editor.Editor{
					Ref:               &ref,
					Label:             "Code",
					Search:            func() editor.Search { return editor.Search{Query: "foo"} },
					OnChange:          func(string) { changes++ },
					OnSearchChange:    func(r editor.SearchResult) { searchRes = r },
					OnSelectionChange: func(s []editor.Selection) { lastSel = s },
					Style:             core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if tc.mode == modeControlledValue {
					ed.Value = valueSig.Get
				} else {
					ed.DefaultValue = "foo bar foo"
				}
				return ed
			})
			app.Settle()

			if searchRes.Count != 2 || searchRes.Current != -1 {
				t.Fatalf("initial search = %+v, want Count=2 Current=-1", searchRes)
			}
			ref.Run(editor.FindNext)
			ref.Run(editor.FindNext)
			app.Settle()
			if searchRes.Count != 2 || searchRes.Current != 1 {
				t.Fatalf("after FindNext x2 search = %+v, want Count=2 Current=1", searchRes)
			}
			if want := []editor.Selection{{Anchor: editor.Position{Column: 8}, Head: editor.Position{Column: 11}}}; !slices.Equal(lastSel, want) {
				t.Fatalf("selection before replace = %+v, want %+v", lastSel, want)
			}

			app.Post(func() {
				switch tc.mode {
				case modeSetValue:
					ref.SetValue("bar")
				case modeSetValueOutsideHistory:
					ref.SetValueOutsideHistory("bar")
				case modeControlledValue:
					valueSig.Set("bar")
				}
			})
			app.Settle()

			if got := ref.Value(); got != "bar" {
				t.Fatalf("value = %q, want bar", got)
			}
			if changes != tc.wantChanges {
				t.Fatalf("OnChange calls = %d, want %d", changes, tc.wantChanges)
			}
			if searchRes.Count != 0 || searchRes.Current != -1 {
				t.Fatalf("search after replace = %+v, want Count=0 Current=-1", searchRes)
			}
			wantSel := []editor.Selection{{Anchor: editor.Position{Column: 3}, Head: editor.Position{Column: 3}}}
			if !slices.Equal(lastSel, wantSel) {
				t.Fatalf("selection after replace = %+v, want %+v", lastSel, wantSel)
			}

			// Selection history from the replaced document must not be restored.
			ref.Run(editor.UndoSelection)
			app.Settle()
			if got := ref.Selections(); !slices.Equal(got, wantSel) {
				t.Fatalf("UndoSelection restored %+v, want %+v", got, wantSel)
			}
		})
	}
}

func TestProgrammaticReplacementReportsClearedFolds(t *testing.T) {
	initial := "func a() {\n\tone\n\ttwo\n}\nend"
	for _, controlled := range []bool{false, true} {
		name := "SetValue"
		if controlled {
			name = "ControlledValue"
		}
		t.Run(name, func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			var folds []editor.FoldRange
			foldReports := 0

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, initial)
				ed := editor.Editor{
					Ref:      &ref,
					Language: "go",
					OnFoldChange: func(f []editor.FoldRange) {
						foldReports++
						folds = f
					},
					Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if controlled {
					ed.Value = valueSig.Get
				} else {
					ed.DefaultValue = initial
				}
				return ed
			})
			app.Settle()

			ref.Fold(0)
			app.Settle()
			if len(folds) != 1 || folds[0] != (editor.FoldRange{StartLine: 0, EndLine: 2}) {
				t.Fatalf("folds after Fold(0) = %+v, want [{0 2}]", folds)
			}
			before := foldReports

			app.Post(func() {
				if controlled {
					valueSig.Set("bar")
				} else {
					ref.SetValue("bar")
				}
			})
			app.Settle()

			if foldReports <= before {
				t.Fatal("OnFoldChange was not called after programmatic text replacement")
			}
			if len(folds) != 0 {
				t.Fatalf("folds after replacement = %+v, want empty", folds)
			}
		})
	}
}

func TestProgrammaticReplacementEndsComposition(t *testing.T) {
	for _, mode := range []string{"SetValue", "SetValueOutsideHistory", "ControlledValue"} {
		t.Run(mode, func(t *testing.T) {
			var ref editor.Ref
			var value *core.Signal[string]
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				ed := editor.Editor{Label: "Code", Ref: &ref, AutoFocus: true, DefaultValue: "draft", Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
				if mode == "ControlledValue" {
					value = core.NewSignal(cx, "draft")
					ed.Value = value.Get
					ed.OnChange = value.Set
				}
				return ed
			})
			const field = "label:Code"
			app.Compose(field, "x")
			if mode != "SetValue" {
				// Some input methods write the commit before reporting that composition ended.
				app.Type(field, "字")
			}
			app.Post(func() {
				switch mode {
				case "SetValue":
					ref.SetValue("")
				case "SetValueOutsideHistory":
					ref.SetValueOutsideHistory("")
				case "ControlledValue":
					value.Set("")
				}
			})
			app.Settle()
			if v := app.Find(field); v.Composing != "" || v.Text != "" || ref.Value() != "" {
				t.Fatalf("replacement left composition %q, sink %q, document %q", v.Composing, v.Text, ref.Value())
			}
			app.Type(field, "x")
			if got := ref.Value(); got != "x" {
				t.Fatalf("fresh input gave %q, want x", got)
			}
		})
	}
}

func TestProgrammaticReplacementDismissesCompletionAndEmptiesSink(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		name := "SetValue"
		if controlled {
			name = "ControlledValue"
		}
		t.Run(name, func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			accepts := 0
			lastReqID := 0

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, "")
				ed := editor.Editor{
					Ref:        &ref,
					Label:      "Code",
					Completion: true,
					OnChange: func(s string) {
						if controlled {
							valueSig.Set(s)
						}
					},
					OnCompletionRequest: func(r editor.CompletionRequest) {
						lastReqID = r.ID
						ref.PresentCompletions(r.ID, []editor.CompletionItem{
							{Label: "println"},
							{Label: "process"},
						}, false)
					},
					OnCompletionAccept: func(editor.CompletionAcceptEvent) { accepts++ },
					Style:              core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if controlled {
					ed.Value = valueSig.Get
				}
				return ed
			})
			ref.Focus()
			app.Settle()

			app.Type("label:Code", "pr")
			if !app.Exists("role:menuitem") {
				t.Fatal("completion menu did not open")
			}
			if got := app.Find("label:Code").Text; got != "pr" {
				t.Fatalf("sink before replace = %q, want pr", got)
			}
			staleID := lastReqID

			app.Post(func() {
				if controlled {
					valueSig.Set("other")
				} else {
					ref.SetValue("other")
				}
			})
			app.Settle()

			if got := ref.Value(); got != "other" {
				t.Fatalf("value = %q, want other", got)
			}
			if app.Exists("role:menuitem") {
				t.Fatal("completion menu stayed open after programmatic replacement")
			}
			if got := app.Find("label:Code").Text; got != "" {
				t.Fatalf("sink after replace = %q, want empty", got)
			}

			// Stale in-flight answer from before replacement must be ignored.
			app.Post(func() {
				ref.PresentCompletions(staleID, []editor.CompletionItem{{Label: "println"}}, false)
			})
			app.Settle()
			if app.Exists("role:menuitem") {
				t.Fatal("stale completion answer reopened menu after replacement")
			}

			// Enter inserts a newline instead of accepting a dismissed completion.
			app.Key("enter")
			if accepts != 0 {
				t.Fatalf("accepts = %d, want 0", accepts)
			}
			if !strings.Contains(ref.Value(), "\n") {
				t.Fatalf("enter after replacement produced %q, want newline", ref.Value())
			}
		})
	}
}

func TestProgrammaticReplacementEndsSnippetWalk(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		name := "SetValue"
		if controlled {
			name = "ControlledValue"
		}
		t.Run(name, func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			var lastSel []editor.Selection

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, "x ")
				ed := editor.Editor{
					Ref:                         &ref,
					Label:                       "Code",
					Completion:                  true,
					CompletionTriggerCharacters: []string{"."},
					OnChange: func(s string) {
						if controlled {
							valueSig.Set(s)
						}
					},
					OnSelectionChange: func(s []editor.Selection) { lastSel = s },
					OnCompletionRequest: func(r editor.CompletionRequest) {
						ref.PresentCompletions(r.ID, []editor.CompletionItem{{
							Label:      "fn",
							Kind:       "snippet",
							Snippet:    true,
							InsertText: "fn ${1:name}(${2:arg}) {}",
						}}, false)
					},
					Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if controlled {
					ed.Value = valueSig.Get
				} else {
					ed.DefaultValue = "x "
				}
				return ed
			})
			ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Column: 2}, Head: editor.Position{Column: 2}}})
			ref.Focus()
			app.Settle()

			app.Type("label:Code", ".")
			app.Find("role:menuitem")
			app.Key("enter")
			if got := ref.SelectedText(); got != "name" {
				t.Fatalf("snippet first stop = %q, want name", got)
			}

			// Shortening text via programmatic replacement ends the snippet walk.
			app.Post(func() {
				if controlled {
					valueSig.Set("x")
				} else {
					ref.SetValue("x")
				}
			})
			app.Settle()

			wantSel := []editor.Selection{{Anchor: editor.Position{Column: 1}, Head: editor.Position{Column: 1}}}
			if !slices.Equal(lastSel, wantSel) {
				t.Fatalf("selection after replace = %+v, want %+v", lastSel, wantSel)
			}

			// Tab indents instead of advancing to stale snippet stops.
			app.Key("tab")
			if got := ref.Value(); got != "x   " {
				t.Fatalf("value after Tab = %q, want %q", got, "x   ")
			}
			app.Type("label:Code", "y")
			if got := ref.Value(); got != "x   y" {
				t.Fatalf("value after typing = %q, want %q", got, "x   y")
			}
		})
	}
}

func TestProgrammaticReplacementDismissesAndCancelsInlineCompletion(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		name := "SetValue"
		if controlled {
			name = "ControlledValue"
		}
		t.Run(name+"/dismisses_visible", func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, "")
				ed := editor.Editor{
					Ref:                   &ref,
					Label:                 "Code",
					Completion:            true,
					InlineCompletionDelay: 50 * time.Millisecond,
					OnChange: func(s string) {
						if controlled {
							valueSig.Set(s)
						}
					},
					OnInlineCompletionRequest: func(r editor.InlineCompletionRequest) {
						ref.PresentInlineCompletion(r.ID, "ln!()")
					},
					Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if controlled {
					ed.Value = valueSig.Get
				}
				return ed
			})
			ref.Focus()
			app.Settle()

			app.Type("label:Code", "print")
			app.Advance(100 * time.Millisecond)
			app.Find("text:ln!()")

			app.Post(func() {
				if controlled {
					valueSig.Set("other")
				} else {
					ref.SetValue("other")
				}
			})
			app.Settle()

			if app.Exists("text:ln!()") {
				t.Fatal("inline completion remained visible after programmatic replacement")
			}
			app.Key("tab")
			if got := ref.Value(); got != "other   " {
				t.Fatalf("Tab after replacement gave %q, want %q", got, "other   ")
			}
		})

		t.Run(name+"/cancels_pending_timer", func(t *testing.T) {
			var ref editor.Ref
			var valueSig *core.Signal[string]
			requests := 0
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				valueSig = core.NewSignal(cx, "")
				ed := editor.Editor{
					Ref:                   &ref,
					Label:                 "Code",
					Completion:            true,
					InlineCompletionDelay: 50 * time.Millisecond,
					OnChange: func(s string) {
						if controlled {
							valueSig.Set(s)
						}
					},
					OnInlineCompletionRequest: func(r editor.InlineCompletionRequest) {
						requests++
						ref.PresentInlineCompletion(r.ID, "ln!()")
					},
					Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				}
				if controlled {
					ed.Value = valueSig.Get
				}
				return ed
			})
			ref.Focus()
			app.Settle()

			app.Type("label:Code", "p")
			app.Post(func() {
				if controlled {
					valueSig.Set("other")
				} else {
					ref.SetValue("other")
				}
			})
			app.Advance(100 * time.Millisecond)

			if requests != 0 {
				t.Fatalf("pending inline completion fired %d times after replacement, want 0", requests)
			}
			if app.Exists("text:ln!()") {
				t.Fatal("stale inline completion appeared after replacement")
			}
		})
	}
}

func TestControlledEditorLateEchoesOfLongBurstKeepTextInOrder(t *testing.T) {
	var ref editor.Ref
	var valueSig *core.Signal[string]
	var queue []string

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		valueSig = core.NewSignal(cx, "")
		return editor.Editor{
			Ref:      &ref,
			Label:    "Code",
			Value:    valueSig.Get,
			OnChange: func(s string) { queue = append(queue, s) },
			Style:    core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	ref.Focus()
	app.Settle()

	// The first echo establishes that the parent echoes OnChange back as Value.
	app.Type("label:Code", "x")
	if len(queue) != 1 || queue[0] != "x" {
		t.Fatalf("after first keystroke queue = %v, want [x]", queue)
	}
	app.Post(func() {
		v := queue[0]
		queue = queue[1:]
		valueSig.Set(v)
	})
	app.Settle()

	// Type a burst of 180 characters (far past 64) before any echo arrives.
	long := strings.Repeat("the quick brown fox jumps over the lazy dog, ", 4)
	for _, r := range long {
		app.Type("label:Code", string(r))
	}
	if len(queue) != len(long) {
		t.Fatalf("queued %d reports, want %d", len(queue), len(long))
	}

	// Replay every queued echo one by one.
	for len(queue) > 0 {
		app.Post(func() {
			v := queue[0]
			queue = queue[1:]
			valueSig.Set(v)
		})
		app.Settle()
	}

	// Subsequent typing lands at the end, in order.
	app.Type("label:Code", "!")
	if got, want := ref.Value(), "x"+long+"!"; got != want {
		t.Fatalf("final text = %q, want %q", got, want)
	}
}

func TestControlledEditorNonEchoingParentCanRestoreEarlierText(t *testing.T) {
	var ref editor.Ref
	var valueSig *core.Signal[string]

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		valueSig = core.NewSignal(cx, "")
		return editor.Editor{
			Ref:      &ref,
			Label:    "Code",
			Value:    valueSig.Get,
			OnChange: func(string) {}, // Intentionally does not echo back to valueSig.
			Style:    core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	ref.Focus()
	app.Settle()

	app.Type("label:Code", "a")
	app.Type("label:Code", "b")
	if got := ref.Value(); got != "ab" {
		t.Fatalf("typed = %q, want ab", got)
	}

	// Because the parent has never echoed OnChange, setting Value to "a" is
	// treated as an intentional replacement rather than a late echo.
	app.Post(func() { valueSig.Set("a") })
	app.Settle()
	if got := ref.Value(); got != "a" {
		t.Fatalf("after explicit parent Value=a got %q, want a", got)
	}
}

func TestMoveToMatchingBracketTogglesEmptyPairs(t *testing.T) {
	var ref editor.Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return editor.Editor{
			Ref:          &ref,
			Language:     "go",
			DefaultValue: "()",
			Styles:       editor.Styles{MatchingBracket: core.Style{Background: core.RGB(0xffee00)}},
			Style:        core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	})
	ref.Focus()
	app.Settle()

	ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Column: 0}, Head: editor.Position{Column: 0}}})
	app.Settle()
	for _, wantCol := range []int{1, 0, 1, 0} {
		ref.Run(editor.MoveToMatchingBracket)
		app.Settle()
		if got := ref.Selections()[0].Head; got != (editor.Position{Column: wantCol}) {
			t.Fatalf("MoveToMatchingBracket moved caret to %+v, want 0:%d", got, wantCol)
		}
	}

	ref.SetSelections([]editor.Selection{{Anchor: editor.Position{Column: 2}, Head: editor.Position{Column: 2}}})
	app.Settle()
	for _, wantCol := range []int{0, 1, 0} {
		ref.Run(editor.MoveToMatchingBracket)
		app.Settle()
		if got := ref.Selections()[0].Head; got != (editor.Position{Column: wantCol}) {
			t.Fatalf("MoveToMatchingBracket from after close moved caret to %+v, want 0:%d", got, wantCol)
		}
	}
}
