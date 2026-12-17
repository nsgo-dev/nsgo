package richeditor

import "testing"

func TestSearchStepsAndDecoratesAcrossMarks(t *testing.T) {
	p := Search(SearchOptions{MatchClass: "match", ActiveMatchClass: "active"})
	v := kitSession(t, SessionConfig{Markdown: "🚲 ca**fé** and CAFÉ\n\ncafé", Plugins: []*Plugin{p}})
	if v.Can(FindNext) || v.Can(ReplaceAll) {
		t.Fatal("empty query enabled commands")
	}
	doc := v.State().Doc
	v.Dispatch(SetSearchState(v.State().Tr(), SearchQuery{Text: "café", Replace: "tea"}, nil))
	search := SearchStateOf(v.State())
	if got := p.Decorations(v.State()); len(got) != 3 || got[0].From != 4 || got[0].To != 8 || got[0].Class != "match" {
		t.Fatalf("decorations: %+v", got)
	}
	if !v.Can(FindNext) || v.State().Selection.From() != 1 {
		t.Fatal("Can moved the selection")
	}
	for _, step := range []struct {
		cmd   Command
		index int
	}{{FindNext, 0}, {FindPrev, 2}, {FindNext, 0}, {FindNext, 1}} {
		if !v.Run(step.cmd) {
			t.Fatal("no match")
		}
		if got := p.Decorations(v.State()); len(got) != 3 || got[step.index].Class != "active" {
			t.Fatalf("active %d: %+v", step.index, got)
		}
	}
	if SearchStateOf(v.State()) != search || v.State().Doc != doc || UndoDepth(v.State()) != 0 {
		t.Fatal("stepping changed the document, history or match index")
	}
	if !v.Run(ReplaceCurrent) || v.State().Selection.To()-v.State().Selection.From() != 3 || v.Text() != "🚲 café and tea\n\ncafé" {
		t.Fatalf("current: %q", v.Text())
	}
	if v.Run(ReplaceCurrent) {
		t.Fatal("replaced unrelated selection")
	}
	if !v.Run(ReplaceAll) || v.Text() != "🚲 tea and tea\n\ntea" || UndoDepth(v.State()) != 2 {
		t.Fatalf("all: %q depth %d", v.Text(), UndoDepth(v.State()))
	}
	if !v.Run(Undo) || v.Text() != "🚲 café and tea\n\ncafé" || !v.Run(Undo) || !v.State().Doc.Eq(doc) {
		t.Fatal("undo lost marks or grouped replacements")
	}
}

func TestSearchRangeAndBoundaries(t *testing.T) {
	v := kitSession(t, SessionConfig{Markdown: "red red red", Plugins: []*Plugin{Search(SearchOptions{})}})
	v.Dispatch(SetSearchState(v.State().Tr(), SearchQuery{Text: "red", Replace: "blue"}, &SearchRange{From: 5, To: 8}))
	v.Dispatch(v.State().Tr().InsertText("🦊", 1, 1))
	if !v.Run(FindNext) || v.State().Selection.From() != 7 || !v.Run(ReplaceAll) || v.Text() != "🦊red blue red" {
		t.Fatalf("mapped range: %q", v.Text())
	}
	v.Dispatch(SetSearchState(v.State().Tr(), SearchQuery{}, nil))
	if v.Can(FindNext) || v.Can(ReplaceAll) {
		t.Fatal("clearing query retained matches")
	}
	v = kitSession(t, SessionConfig{HTML: "<p>red<br>blue</p><p>green</p>", Plugins: []*Plugin{Search(SearchOptions{})}})
	v.Dispatch(SetSearchState(v.State().Tr(), SearchQuery{Text: "red.*blue|blue.*green", Regexp: true}, nil))
	if v.Can(FindNext) {
		t.Fatal("matched across a leaf or block")
	}
	v = kitSession(t, SessionConfig{Markdown: "aaa", Plugins: []*Plugin{Search(SearchOptions{})}})
	v.Dispatch(SetSearchState(v.State().Tr(), SearchQuery{Text: "aa"}, &SearchRange{From: 2, To: 4}))
	if !v.Run(ReplaceAll) || v.Text() != "a" {
		t.Fatalf("overlapping match outside scope hid a match inside: %q", v.Text())
	}
}

func TestSearchQueryAndReplacement(t *testing.T) {
	p := Search(SearchOptions{MatchClass: "match"})
	v := kitSession(t, SessionConfig{Markdown: "**猫** 猫咪 Cat CAT c.t", Plugins: []*Plugin{p}})
	set := func(q SearchQuery) *SearchState {
		v.Dispatch(SetSearchState(v.State().Tr(), q, nil))
		return SearchStateOf(v.State())
	}
	if st := set(SearchQuery{Text: "[", Regexp: true}); st.Err == nil || v.Can(FindNext) {
		t.Fatal("invalid expression accepted")
	}
	if st := set(SearchQuery{Text: "c.t"}); len(st.Matches) != 1 {
		t.Fatal("plain query treated as regexp")
	}
	if st := set(SearchQuery{Text: "Cat", CaseSensitive: true}); len(st.Matches) != 1 {
		t.Fatal("case folded")
	}
	if st := set(SearchQuery{Text: "猫", WholeWord: true, Replace: "虎"}); len(st.Matches) != 1 || !v.Run(ReplaceAll) || v.State().Doc.Child(0).Child(0).Text != "虎" || len(v.State().Doc.Child(0).Child(0).Marks) != 1 {
		t.Fatalf("whole word or marks: %s", v.Markdown())
	}
	set(SearchQuery{Text: "(c)(at)", Regexp: true, Replace: "$2-$1"})
	if !v.Run(ReplaceAll) || v.Text() != "虎 猫咪 at-C AT-C c.t" {
		t.Fatalf("groups: %q", v.Text())
	}
	set(SearchQuery{Text: "^", Regexp: true, Replace: "Prefix "})
	if len(p.Decorations(v.State())) != 0 || !v.Run(ReplaceAll) || v.Text() != "Prefix 虎 猫咪 at-C AT-C c.t" {
		t.Fatalf("empty match: %q", v.Text())
	}
}
