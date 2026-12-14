package nsgotest_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestInputInsertTextInterceptedPaste(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		name := "uncontrolled"
		if controlled {
			name = "controlled"
		}
		t.Run(name, func(t *testing.T) {
			var ref core.Ref
			var val *core.Signal[string]
			var changes []string
			var pastes []string
			var selections []core.TextRange
			acceptPaste := true

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				val = core.NewSignal(cx, "Hello world")
				in := core.Input{
					TestID:        "field",
					Ref:           &ref,
					PasteBehavior: core.PasteReport,
					OnChange: func(s string) {
						changes = append(changes, s)
						if controlled {
							val.Set(s)
						}
					},
					OnSelectionChange: func(r core.TextRange) {
						selections = append(selections, r)
					},
					OnPaste: func(e core.PasteEvent) {
						pastes = append(pastes, e.Text)
						if acceptPaste {
							ref.InsertText(strings.TrimSpace(e.Text))
						}
					},
				}
				if controlled {
					in.Value = val.Get
				} else {
					in.DefaultValue = "Hello world"
				}
				return in
			})

			app.Select("field", 6, 11)
			selections = nil

			// Declining a paste leaves text and selection intact with no change event.
			acceptPaste = false
			app.Paste("field", core.PasteEvent{Text: "  ignored  "})
			v := app.Find("field")
			if v.Text != "Hello world" {
				t.Fatalf("declined paste text = %q, want %q", v.Text, "Hello world")
			}
			if v.Selection != (core.TextRange{Start: 6, End: 11}) {
				t.Fatalf("declined paste selection = %+v, want {6 11}", v.Selection)
			}
			if len(changes) != 0 {
				t.Fatalf("declined paste changes = %v, want none", changes)
			}
			if !slices.Equal(pastes, []string{"  ignored  "}) {
				t.Fatalf("declined paste pastes = %v", pastes)
			}

			// Accepting and transforming a paste replaces "world" with "Ada" in one edit.
			pastes = nil
			acceptPaste = true
			app.Paste("field", core.PasteEvent{Text: "  Ada  "})
			v = app.Find("field")
			if v.Text != "Hello Ada" {
				t.Fatalf("text = %q, want %q", v.Text, "Hello Ada")
			}
			if controlled && val.GetUntracked() != "Hello Ada" {
				t.Fatalf("signal = %q, want %q", val.GetUntracked(), "Hello Ada")
			}
			wantCaret := core.TextRange{Start: 9, End: 9}
			if v.Selection != wantCaret {
				t.Fatalf("selection = %+v, want %+v", v.Selection, wantCaret)
			}
			if !slices.Equal(changes, []string{"Hello Ada"}) {
				t.Fatalf("changes = %v, want [Hello Ada]", changes)
			}
			if !slices.Equal(pastes, []string{"  Ada  "}) {
				t.Fatalf("pastes = %v, want [  Ada  ] (no second paste event)", pastes)
			}
			if !slices.Equal(selections, []core.TextRange{wantCaret}) {
				t.Fatalf("selections = %+v, want [%+v]", selections, wantCaret)
			}
		})
	}
}

func TestInputInsertTextCollapsedCaretWithEmoji(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		name := "uncontrolled"
		if controlled {
			name = "controlled"
		}
		t.Run(name, func(t *testing.T) {
			initial := "Hi 👋👨‍👩‍👧‍👦 world"
			var ref core.Ref
			var val *core.Signal[string]
			var changes []string

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				val = core.NewSignal(cx, initial)
				in := core.Input{
					TestID: "field",
					Ref:    &ref,
					OnChange: func(s string) {
						changes = append(changes, s)
						if controlled {
							val.Set(s)
						}
					},
				}
				if controlled {
					in.Value = val.Get
				} else {
					in.DefaultValue = initial
				}
				return in
			})

			at := core.UTF16Len("Hi 👋👨‍👩‍👧‍👦")
			app.Select("field", at, at)
			app.Post(func() { ref.InsertText(" 🎉") })
			app.Settle()

			v := app.Find("field")
			wantText := "Hi 👋👨‍👩‍👧‍👦 🎉 world"
			wantCaret := at + core.UTF16Len(" 🎉")
			if v.Text != wantText {
				t.Fatalf("text = %q, want %q", v.Text, wantText)
			}
			if v.Selection != (core.TextRange{Start: wantCaret, End: wantCaret}) {
				t.Fatalf("selection = %+v, want {%d %d}", v.Selection, wantCaret, wantCaret)
			}
			if !slices.Equal(changes, []string{wantText}) {
				t.Fatalf("changes = %v, want [%q]", changes, wantText)
			}
		})
	}
}

func TestInputInsertTextRules(t *testing.T) {
	t.Run("single-line normalizes line breaks and multiline keeps them", func(t *testing.T) {
		var singleRef, multiRef core.Ref
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.View{Children: []core.Node{
				core.Input{TestID: "single", Ref: &singleRef, DefaultValue: "ab"},
				core.Input{TestID: "multi", Ref: &multiRef, Multiline: true, DefaultValue: "ab"},
			}}
		})
		app.Select("single", 1, 1)
		app.Post(func() { singleRef.InsertText("1\n2\r\n3") })
		app.Settle()
		if v := app.Find("single"); v.Text != "a1 2 3b" || v.Selection != (core.TextRange{Start: 6, End: 6}) {
			t.Fatalf("single = %q sel=%+v", v.Text, v.Selection)
		}

		app.Select("multi", 1, 1)
		app.Post(func() { multiRef.InsertText("1\n2") })
		app.Settle()
		if v := app.Find("multi"); v.Text != "a1\n2b" || v.Selection != (core.TextRange{Start: 4, End: 4}) {
			t.Fatalf("multi = %q sel=%+v", v.Text, v.Selection)
		}
	})

	t.Run("MaxLength clamps and rejects when full", func(t *testing.T) {
		var ref core.Ref
		var changes []string
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.Input{
				TestID:       "field",
				Ref:          &ref,
				DefaultValue: "abcdef",
				MaxLength:    6,
				OnChange:     func(s string) { changes = append(changes, s) },
			}
		})
		// Collapsed caret on full field is a no-op.
		app.Select("field", 6, 6)
		app.Post(func() { ref.InsertText("xy") })
		app.Settle()
		if v := app.Find("field"); v.Text != "abcdef" || len(changes) != 0 {
			t.Fatalf("full field changed: text=%q changes=%v", v.Text, changes)
		}
		// Replacing [2, 5) ("cde") leaves room for 3 UTF-16 units.
		app.Select("field", 2, 5)
		app.Post(func() { ref.InsertText("12345") })
		app.Settle()
		if v := app.Find("field"); v.Text != "ab123f" || v.Selection != (core.TextRange{Start: 5, End: 5}) || !slices.Equal(changes, []string{"ab123f"}) {
			t.Fatalf("clamped replace: text=%q sel=%+v changes=%v", v.Text, v.Selection, changes)
		}
	})

	t.Run("Readonly and Disabled are no-ops", func(t *testing.T) {
		var roRef, disRef core.Ref
		var changes []string
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.View{Children: []core.Node{
				core.Input{TestID: "ro", Ref: &roRef, DefaultValue: "keep", Readonly: true, OnChange: func(s string) { changes = append(changes, s) }},
				core.Input{TestID: "dis", Ref: &disRef, DefaultValue: "stay", Disabled: func() bool { return true }, OnChange: func(s string) { changes = append(changes, s) }},
			}}
		})
		app.Post(func() {
			roRef.SetSelection(0, 4)
			roRef.InsertText("nope")
			disRef.SetSelection(0, 4)
			disRef.InsertText("nope")
		})
		app.Settle()
		if v := app.Find("ro"); v.Text != "keep" || v.Selection != (core.TextRange{Start: 0, End: 4}) {
			t.Fatalf("readonly changed: text=%q sel=%+v", v.Text, v.Selection)
		}
		if v := app.Find("dis"); v.Text != "stay" || v.Selection != (core.TextRange{Start: 0, End: 4}) {
			t.Fatalf("disabled changed: text=%q sel=%+v", v.Text, v.Selection)
		}
		if len(changes) != 0 {
			t.Fatalf("changes = %v, want none", changes)
		}
	})

	t.Run("controlled input rejecting or rewriting change resyncs", func(t *testing.T) {
		var ref core.Ref
		var val *core.Signal[string]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			val = core.NewSignal(cx, "Hello world")
			return core.Input{
				TestID:   "field",
				Ref:      &ref,
				Value:    val.Get,
				OnChange: func(s string) { val.Set(strings.ToUpper(s)) },
			}
		})
		app.Select("field", 6, 11)
		app.Post(func() { ref.InsertText("Ada") })
		app.Settle()
		if v := app.Find("field"); v.Text != "HELLO ADA" {
			t.Fatalf("text = %q, want %q", v.Text, "HELLO ADA")
		}
	})

	t.Run("empty insert deletes selection and is no-op at collapsed caret", func(t *testing.T) {
		var ref core.Ref
		var changes []string
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return core.Input{
				TestID:       "field",
				Ref:          &ref,
				DefaultValue: "Hello world",
				OnChange:     func(s string) { changes = append(changes, s) },
			}
		})
		app.Select("field", 5, 5)
		app.Post(func() { ref.InsertText("") })
		app.Settle()
		if v := app.Find("field"); v.Text != "Hello world" || len(changes) != 0 {
			t.Fatalf("collapsed empty insert changed: text=%q changes=%v", v.Text, changes)
		}
		app.Select("field", 5, 11)
		app.Post(func() { ref.InsertText("") })
		app.Settle()
		if v := app.Find("field"); v.Text != "Hello" || v.Selection != (core.TextRange{Start: 5, End: 5}) || !slices.Equal(changes, []string{"Hello"}) {
			t.Fatalf("delete selection: text=%q sel=%+v changes=%v", v.Text, v.Selection, changes)
		}
	})
}
