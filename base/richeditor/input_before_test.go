package richeditor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEditsBeforeWindowArrives(t *testing.T) {
	for _, tc := range []struct {
		name, draft  string
		at           int
		key          string
		shown        string
		caret        int
		insert, want string
		head         int
	}{
		{"left", "左右", 2, "left", "左右", 2, "啊", "左啊右", 2},
		{"backspace", "你好。", 3, "backspace", "你好。", 3, "你", "你好你", 3},
		{"empty", "", 0, "", "旧稿", 2, "新", "新", 1},
		{"another document", "乙", 1, "", "甲", 1, "啊", "乙啊", 2},
		{"repeated", "好好", 2, "left", "好好", 2, "好", "好好好", 2},
		{"surrogate", "甲🙂", 3, "left", "甲🙂", 3, "🙂", "甲🙂🙂", 3},
	} {
		for _, ime := range []bool{false, true} {
			name := tc.name
			if ime {
				name += "/compose"
			}
			t.Run(name, func(t *testing.T) {
				app, s, id := windowEditor(t, tc.draft, tc.at, tc.at)
				if tc.key != "" {
					app.Key(tc.key)
				}
				before := &core.InputSnapshot{Text: tc.shown, Selection: core.TextRange{Start: tc.caret, End: tc.caret}}
				if ime {
					app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Text: "n", Before: before})
					app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 1, Text: tc.shown + "n", Before: before})
					before = &core.InputSnapshot{Text: tc.shown + "n", Selection: core.TextRange{Start: tc.caret + 1, End: tc.caret + 1}}
				}
				app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 2, Text: tc.shown + tc.insert, Before: before})
				if ime {
					app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Finished: true})
				}
				wantCaret(t, s, tc.want, 1+tc.head)
			})
		}
	}
}

func windowEditor(t *testing.T, draft string, from, to int) (*nsgotest.App, *Session, core.NodeID) {
	t.Helper()
	s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: draft})
	if err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(120)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Post(func() { st := s.State(); s.Dispatch(st.Tr().SetSelection(TextSelectionAt(st.Doc, 1+from, 1+to))) })
	app.Settle()
	return app, s, app.Find("role:textbox").ID
}

func TestContinueAfterReplacingSelection(t *testing.T) {
	for _, action := range []string{"type", "backspace", "enter", "take back", "drop", "move during replacement"} {
		t.Run(action, func(t *testing.T) {
			app, s, id := windowEditor(t, "前旧后", 1, 2)
			app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Text: "新", Count: 1, Before: &core.InputSnapshot{}})
			before := &core.InputSnapshot{Text: "新", Selection: core.TextRange{Start: 1, End: 1}}
			app.Report(nsgotest.Event{Kind: nsgotest.EventSelectionChange, ID: id, Index: 1, Count: 1, Before: before})
			wantCaret(t, s, "前新后", 3)
			switch action {
			case "type":
				app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Text: "新啊", Count: 2, Before: before})
				wantCaret(t, s, "前新啊后", 4)
			case "backspace":
				app.Key(action)
				wantCaret(t, s, "前后", 2)
			case "enter":
				app.Key(action)
				wantCaret(t, s, "前新\n\n后", 5)
			default:
				app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Text: "an", CompositionReplacement: core.TextRange{End: 1}, Before: before})
				app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Text: "an", Count: 2, Before: before})
				if strings.Join(app.Texts(), "") != "前an后" {
					t.Fatal("wrong preedit range")
				}
				if action == "move during replacement" {
					app.Post(func() { st := s.State(); s.Dispatch(st.Tr().SetSelection(SelectionAtEnd(st.Doc))) })
				}
				commit := "安"
				if action == "drop" {
					commit = ""
				}
				app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Text: commit, Count: 3, Before: &core.InputSnapshot{Text: "an", Selection: core.TextRange{Start: 2, End: 2}}})
				app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Finished: true})
				wantCaret(t, s, "前"+commit+"后", 2+utf16Len(commit))
				app.Post(func() { s.Run(Undo) })
				app.Settle()
				if s.Text() != "前新后" {
					t.Fatal("undo did not restore the replaced character")
				}
			}
		})
	}
}

func TestStaleReplacementCannotDeleteMatchingSuffix(t *testing.T) {
	for _, commit := range []string{"安", ""} {
		app, s, id := windowEditor(t, "乙字", 2, 2)
		before := &core.InputSnapshot{Text: "甲字", Selection: core.TextRange{Start: 2, End: 2}}
		app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Text: "a", Before: before, CompositionReplacement: core.TextRange{Start: 1, End: 2}})
		app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 1, Text: "甲a", Before: before})
		app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 2, Text: "甲" + commit, Before: &core.InputSnapshot{Text: "甲a", Selection: before.Selection}})
		app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Finished: true})
		wantCaret(t, s, "乙字"+commit, 3+utf16Len(commit))
	}
}

func TestCancelBeforeCaretMoveArrives(t *testing.T) {
	app, s, id := windowEditor(t, "甲", 0, 0)
	app.Key("right")
	// The final selection of both cancellations has the same offset.
	for i := range uint32(2) {
		before := &core.InputSnapshot{Text: "甲"}
		marked := &core.InputSnapshot{Text: "h甲", Selection: core.TextRange{Start: 1, End: 1}}
		app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Text: "h", Before: before})
		app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 2*i + 1, Text: "h甲", Before: before})
		app.Report(nsgotest.Event{Kind: nsgotest.EventSelectionChange, ID: id, Index: 1, Count: 1, Before: marked})
		app.Report(nsgotest.Event{Kind: nsgotest.EventChangeText, ID: id, Count: 2*i + 2, Text: "甲", Before: marked})
		app.Report(nsgotest.Event{Kind: nsgotest.EventCompositionChange, ID: id, Finished: true})
		app.Report(nsgotest.Event{Kind: nsgotest.EventSelectionChange, ID: id, Before: &core.InputSnapshot{Text: "甲", Selection: marked.Selection}})
		wantCaret(t, s, "甲", 2)
	}
	app.Type("role:textbox", "乙")
	wantCaret(t, s, "甲乙", 3)
}

func TestAppleCompositionKeepsEditingKeys(t *testing.T) {
	for _, os := range []core.OS{core.OSMacOS, core.OSIOS} {
		s := testFullSession(t, "ab\n")
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(120)}}
		}, nsgotest.Environment(core.Environment{OS: os}))
		app.Post(func() { st := s.State(); s.Dispatch(st.Tr().SetSelection(SelectionAtEnd(st.Doc))) })
		app.Settle()
		app.Compose("role:textbox", "ni")
		app.Key("left")
		app.Key("backspace")
		app.Key("enter")
		wantCaret(t, s, "ab", 3)
		app.Commit("role:textbox", "你")
		app.Key("backspace")
		wantCaret(t, s, "ab", 3)
	}
}
