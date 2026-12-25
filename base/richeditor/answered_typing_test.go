package richeditor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// editOrders are the orders platforms report an edit of a field in: its
// caret before its text (UIKit and AppKit), or after it (Android).
var editOrders = map[string]bool{"caret first": true, "text first": false}

// spacingApp is an editor whose app puts a space before an "@" typed right
// after a word, its caret at the end of "ab".
func spacingApp(t *testing.T) (*nsgotest.App, *Session, *rv) {
	t.Helper()
	s := testFullSession(t, "ab\n")
	s.Subscribe(func(st *State, _ []*Transaction) {
		if strings.HasPrefix(st.Doc.TextContent(), "ab@") {
			s.Dispatch(st.Tr().InsertText(" ", 3, 3))
		}
	})
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Post(func() { s.Dispatch(s.State().Tr().SetSelection(SelectionAtEnd(s.State().Doc))) })
	app.Settle()
	return app, s, ref.v
}

// sinkEdit reports an edit of the sink to text, its caret at the end.
func sinkEdit(app *nsgotest.App, v *rv, text string, caretFirst bool) {
	at := core.TextRange{Start: utf16Len(text), End: utf16Len(text)}
	if caretFirst {
		app.Post(func() { v.sinkMoved(at); v.sinkChanged(text) })
	} else {
		app.Post(func() { v.sinkChanged(text) })
		app.Settle()
		app.Post(func() { v.sinkMoved(at) })
	}
	app.Settle()
}

func wantCaret(t *testing.T, s *Session, text string, caret int) {
	t.Helper()
	if sel := s.State().Selection; s.Text() != text || sel.From() != caret || sel.To() != caret {
		t.Fatalf("%q with the selection %d-%d, want %q at %d", s.Text(), sel.From(), sel.To(), text, caret)
	}
}

// TestTypingAnAppAnswersLeavesTheCaretAfterIt has the app change the text as
// it is typed, setting the sink to a longer one while the platform still
// edits the one it held: the caret of that edit is no move in the new text.
func TestTypingAnAppAnswersLeavesTheCaretAfterIt(t *testing.T) {
	for name, caretFirst := range editOrders {
		t.Run(name, func(t *testing.T) {
			app, s, v := spacingApp(t)
			sinkEdit(app, v, "ab@", caretFirst)
			wantCaret(t, s, "ab @", 5)
			// Typed before "ab @" reached the platform.
			sinkEdit(app, v, "ab@c", caretFirst)
			wantCaret(t, s, "ab @c", 6)
		})
	}
}

// TestACaretMovedToWhereAnAnsweredEditLeftItIsFollowed moves the caret, in
// the text the app set, to the offset the edit before left it at.
func TestACaretMovedToWhereAnAnsweredEditLeftItIsFollowed(t *testing.T) {
	for name, caretFirst := range editOrders {
		for _, reportsSetText := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, reports the text set %t", name, reportsSetText), func(t *testing.T) {
				app, s, v := spacingApp(t)
				sinkEdit(app, v, "ab@", caretFirst)
				if reportsSetText {
					app.Post(func() { v.sinkMoved(core.TextRange{Start: 4, End: 4}) })
					app.Settle()
				}
				wantCaret(t, s, "ab @", 5)
				app.Post(func() { v.sinkMoved(core.TextRange{Start: 3, End: 3}) })
				app.Settle()
				wantCaret(t, s, "ab @", 4)
			})
		}
	}
}

// TestKeysInOneTurnSeeTheTextTypedBeforeThem types and presses keys in one
// turn, as a burst the platform reports together: Enter, which the app takes
// to send the message, sees all of it.
func TestKeysInOneTurnSeeTheTextTypedBeforeThem(t *testing.T) {
	var draft string
	var sent []string
	var s *Session
	s, err := NewSession(SessionConfig{Extensions: append([]Extension{{Name: "submit", Keys: func(*Schema) map[string]Command {
		return map[string]Command{"Enter": func(st *State, dispatch func(*Transaction)) bool {
			sent = append(sent, draft)
			doc, err := ParseMarkdown(st.Schema, "")
			if err != nil {
				t.Error(err)
				return true
			}
			s.SetContent(doc)
			return true
		}}
	}, Priority: 1000}}, StarterKit(StarterOptions{})...)})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, OnChange: func(int) { draft = s.Text() }}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	burst := func(texts ...string) {
		app.Post(func() {
			for _, text := range texts {
				ref.v.sinkChanged(text)
			}
			s.HandleKey("Enter")
		})
		app.Settle()
	}
	burst("h", "he", "hel", "hell", "hello")
	burst("t", "te", "tes", "tesx", "tes", "test")
	burst("next")
	if want := []string{"hello", "test", "next"}; fmt.Sprint(sent) != fmt.Sprint(want) {
		t.Fatalf("sent %q, want %q", sent, want)
	}
	if s.Text() != "" {
		t.Fatalf("the document holds %q", s.Text())
	}
}

// TestEditorLeavesTheSystemsAndTheAppsKeys keeps the editor's bindings off
// the keys it has no use for: Control-Command-Q, which locks a Mac's screen,
// and on Linux and Windows the app's own Alt shortcuts, which run at every
// press beside the focused editor.
func TestEditorLeavesTheSystemsAndTheAppsKeys(t *testing.T) {
	keys := []string{"ctrl+cmd+q", "alt+left", "alt+right", "alt+home", "alt+a", "alt+1"}
	for _, env := range []core.Environment{
		{OS: core.OSMacOS, Idiom: core.IdiomDesktop},
		{OS: core.OSLinux, Idiom: core.IdiomDesktop},
		{OS: core.OSWindows, Idiom: core.IdiomDesktop},
	} {
		t.Run(fmt.Sprint(env.OS), func(t *testing.T) {
			got := map[string]int{}
			s := testFullSession(t, "one two\n")
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				for _, key := range keys {
					if env.OS == core.OSMacOS && strings.HasPrefix(key, "alt+") || env.OS != core.OSMacOS && strings.HasPrefix(key, "ctrl+") {
						continue
					}
					cx.OnKeyWith(key, core.KeyOptions{When: core.KeyAlways}, func() { got[key]++ })
				}
				return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
			}, nsgotest.Environment(env))
			app.Settle()
			want := 4
			for _, key := range keys {
				if env.OS == core.OSMacOS && strings.HasPrefix(key, "alt+") || env.OS != core.OSMacOS && strings.HasPrefix(key, "ctrl+") {
					continue
				}
				for range want {
					app.Key(key)
				}
				if got[key] != want {
					t.Errorf("%s ran %d times in %d presses beside the editor", key, got[key], want)
				}
			}
			if s.Text() != "one two" {
				t.Errorf("the keys changed the text to %q", s.Text())
			}
		})
	}
}
