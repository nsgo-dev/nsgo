package editor_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// leaveEditor shows e between two fields, with the app's own Escape binding around them, and focuses it.
type leaveEditor struct {
	*nsgotest.App
	ref editor.Ref
	// escapes counts the Escapes the editor left to the app.
	escapes int
}

func startLeaveEditor(t *testing.T, e func(*leaveEditor, *core.Scope) editor.Editor) *leaveEditor {
	return startLeaveEditorOn(t, core.OSMacOS, e)
}

func startLeaveEditorOn(t *testing.T, os core.OS, e func(*leaveEditor, *core.Scope) editor.Editor) *leaveEditor {
	l := &leaveEditor{}
	l.App = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() { l.escapes++ })
		ed := e(l, cx)
		ed.Ref, ed.Label = &l.ref, "Code"
		ed.Style = core.Style{Width: core.Pt(400), Height: core.Pt(300)}
		return core.View{Children: []core.Node{core.Input{Label: "Before"}, ed, core.Input{Label: "After"}}}
	}, nsgotest.Environment(core.Environment{OS: os, Idiom: core.IdiomDesktop}))
	l.focus()
	return l
}

func (l *leaveEditor) focus() {
	l.Post(l.ref.Focus)
	l.Settle()
}

func (l *leaveEditor) wantFocus(t *testing.T, label, when string) {
	t.Helper()
	if !l.Find("label:" + label).Focused {
		t.Fatalf("%s: the focus is not on %s", when, label)
	}
}

// TestReadOnlyEditorLeavesTabAndEscape holds a read-only editor, where Tab indents nothing, to let Tab and Shift+Tab move the focus, and to take Escape only to collapse a selection.
func TestReadOnlyEditorLeavesTabAndEscape(t *testing.T) {
	l := startLeaveEditor(t, func(*leaveEditor, *core.Scope) editor.Editor {
		return editor.Editor{DefaultValue: "one two\nthree", ReadOnly: true, OnLineNumberPress: func(int) {}}
	})
	l.Key("tab")
	l.wantFocus(t, "After", "Tab in a read-only editor")
	l.focus()
	l.Key("shift+tab")
	l.wantFocus(t, "Before", "Shift+Tab in a read-only editor")
	l.focus()
	l.Key("shift+right")
	l.Key("escape")
	if got := l.ref.SelectedText(); got != "" || l.escapes != 0 {
		t.Fatalf("Escape left %q selected and reached the app %d times, want it to collapse the selection alone", got, l.escapes)
	}
	l.Key("escape")
	if l.escapes != 1 {
		t.Fatalf("an Escape with nothing to collapse reached the app %d times, want 1", l.escapes)
	}
	l.wantFocus(t, "Code", "Escape in a read-only editor")
}

// TestToggledTabLeavesTheEditor holds the toggle's key to give Tab and Shift+Tab to the focus until it is pressed again, on each platform.
func TestToggledTabLeavesTheEditor(t *testing.T) {
	for name, c := range map[string]struct {
		os  core.OS
		key string
	}{"macOS": {core.OSMacOS, "ctrl+shift+m"}, "Windows": {core.OSWindows, "ctrl+m"}} {
		t.Run(name, func(t *testing.T) {
			l := startLeaveEditorOn(t, c.os, func(*leaveEditor, *core.Scope) editor.Editor {
				return editor.Editor{DefaultValue: "x", OnLineNumberPress: func(int) {}}
			})
			l.Key("tab")
			if got := l.ref.Value(); got != "    x" {
				t.Fatalf("Tab gave %q, want an indent", got)
			}
			l.Key(c.key)
			l.wantFocus(t, "Code", "the toggle")
			l.Key("tab")
			l.wantFocus(t, "After", "Tab once toggled")
			l.focus()
			l.Type("label:Code", "y")
			l.Key("shift+tab")
			l.wantFocus(t, "Before", "Shift+Tab after typing")
			l.focus()
			l.Key(c.key)
			before := l.ref.Value()
			l.Key("tab")
			l.wantFocus(t, "Code", "Tab toggled back")
			if got := l.ref.Value(); len(got) <= len(before) || strings.ReplaceAll(got, " ", "") != strings.ReplaceAll(before, " ", "") {
				t.Fatalf("Tab toggled back turned %q into %q, want an indent", before, got)
			}
			if l.escapes != 0 {
				t.Fatalf("%d Escapes reached the app", l.escapes)
			}
		})
	}
}

// TestCompletionsKeepTabOnceToggled holds a completion list, an inline completion and a snippet to take Tab while the toggle gives it to the focus otherwise.
func TestCompletionsKeepTabOnceToggled(t *testing.T) {
	toggled := func(t *testing.T, e func(l *leaveEditor) editor.Editor) *leaveEditor {
		l := startLeaveEditor(t, func(l *leaveEditor, _ *core.Scope) editor.Editor { return e(l) })
		l.Post(func() { l.ref.Run(editor.ToggleTabMovesFocus) })
		l.Settle()
		return l
	}
	t.Run("list", func(t *testing.T) {
		l := toggled(t, func(l *leaveEditor) editor.Editor {
			return editor.Editor{Completion: true, OnCompletionRequest: func(r editor.CompletionRequest) {
				l.ref.PresentCompletions(r.ID, []editor.CompletionItem{{Label: "println"}}, false)
			}}
		})
		l.Type("label:Code", "p")
		l.Find("role:menuitem")
		l.Key("tab")
		if got := l.ref.Value(); got != "println" {
			t.Fatalf("Tab gave %q, want the completion", got)
		}
		l.Key("tab")
		l.wantFocus(t, "After", "Tab once the list closed")
	})
	t.Run("snippet", func(t *testing.T) {
		l := toggled(t, func(l *leaveEditor) editor.Editor {
			return editor.Editor{Completion: true, OnCompletionRequest: func(r editor.CompletionRequest) {
				l.ref.PresentCompletions(r.ID, []editor.CompletionItem{{Label: "fn", Snippet: true, InsertText: "fn ${1:name}(${2:args})"}}, false)
			}}
		})
		l.Type("label:Code", "f")
		l.Key("tab")
		l.Key("tab")
		if got := l.ref.SelectedText(); got != "args" {
			t.Fatalf("Tab in the snippet selected %q, want args", got)
		}
		l.Key("escape")
		l.Key("tab")
		l.wantFocus(t, "After", "Tab after Escape ended the snippet")
	})
	t.Run("inline", func(t *testing.T) {
		l := toggled(t, func(l *leaveEditor) editor.Editor {
			return editor.Editor{Completion: true, InlineCompletionDelay: 100 * time.Millisecond,
				OnInlineCompletionRequest: func(r editor.InlineCompletionRequest) { l.ref.PresentInlineCompletion(r.ID, "llo") }}
		})
		l.Type("label:Code", "he")
		l.Advance(150 * time.Millisecond)
		l.Key("tab")
		if got := l.ref.Value(); got != "hello" {
			t.Fatalf("Tab gave %q, want the inline completion", got)
		}
	})
}

// TestAppTabKeyStaysOverTheEditors holds a key map the app binds as the editor takes the focus to keep Tab as completions come and go.
func TestAppTabKeyStaysOverTheEditors(t *testing.T) {
	var focused *core.Signal[bool]
	tabs := 0
	l := startLeaveEditor(t, func(l *leaveEditor, cx *core.Scope) editor.Editor {
		focused = core.NewSignal(cx, false)
		cx.Effect(func() {
			if focused.Get() {
				cx.OnKeyWith("tab", core.KeyOptions{When: core.KeyAlways}, func() { tabs++ })
			}
		})
		return editor.Editor{Completion: true, OnFocus: func() { focused.Set(true) },
			OnCompletionRequest: func(r editor.CompletionRequest) {
				l.ref.PresentCompletions(r.ID, []editor.CompletionItem{{Label: "println"}}, false)
			}}
	})
	l.Type("label:Code", "p")
	l.Find("role:menuitem")
	l.Key("escape")
	l.Key("tab")
	if got := l.ref.Value(); got != "p" || tabs != 1 {
		t.Fatalf("Tab gave %q and reached the app %d times, want the app's alone", got, tabs)
	}
	// Toggled away and back, Tab is the app's again, not the indent's.
	l.Key("ctrl+shift+m")
	l.Key("ctrl+shift+m")
	l.Type("label:Code", "q")
	l.Key("tab")
	if got := l.ref.Value(); got != "pq" || tabs != 2 {
		t.Fatalf("Tab after toggling gave %q and reached the app %d times, want the app's alone, twice", got, tabs)
	}
}

// TestLineNumberPressKeepsTheNumbers holds a number that takes presses to stand where one that takes none does.
func TestLineNumberPressKeepsTheNumbers(t *testing.T) {
	for name, st := range map[string]core.Style{"as they are": {}, "a width": {Width: core.Pt(30)}, "centered": {AlignSelf: core.AlignCenter}, "a margin": {Margin: core.Edges{Right: 6}}} {
		var at [2]core.Bounds
		for i, press := range []func(int){nil, func(int) {}} {
			l := startLeaveEditor(t, func(*leaveEditor, *core.Scope) editor.Editor {
				return editor.Editor{DefaultValue: "a\nb\nc", OnLineNumberPress: press, Styles: editor.Styles{LineNumber: st}}
			})
			at[i] = l.Find(`text:"3"`).WindowFrame()
		}
		if at[0] != at[1] {
			t.Errorf("%s: the number is at %v with presses, want %v", name, at[1], at[0])
		}
	}
}

// TestTabFollowsReadOnly holds Tab to follow ReadOnlyFunc.
func TestTabFollowsReadOnly(t *testing.T) {
	var readOnly *core.Signal[bool]
	l := startLeaveEditor(t, func(_ *leaveEditor, cx *core.Scope) editor.Editor {
		readOnly = core.NewSignal(cx, true)
		return editor.Editor{DefaultValue: "x", ReadOnlyFunc: readOnly.Get}
	})
	l.Post(func() { readOnly.Set(false) })
	l.Settle()
	l.Key("tab")
	if got := l.ref.Value(); got != "    x" {
		t.Fatalf("Tab gave %q, want an indent", got)
	}
	l.Post(func() { readOnly.Set(true) })
	l.Settle()
	l.Key("tab")
	l.wantFocus(t, "After", "Tab once read-only")
}
