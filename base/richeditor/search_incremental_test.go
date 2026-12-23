package richeditor

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// freshSearch is a search of all of st's document for the same query and
// range.
func freshSearch(st *SearchState, doc *Node) *SearchState {
	full := &SearchState{Query: st.Query, Range: st.Range, re: st.re}
	full.scan(doc, nil)
	return full
}

func sameSearch(t *testing.T, s *State, after string) *SearchState {
	t.Helper()
	got := SearchStateOf(s)
	want := freshSearch(got, s.Doc)
	if !slices.Equal(got.Matches, want.Matches) {
		t.Fatalf("after %s: matches %v, a full scan's %v in %s", after, got.Matches, want.Matches, s.Doc)
	}
	for i := range want.Matches {
		if g, w := got.replacement(i), want.replacement(i); g != w {
			t.Fatalf("after %s: replacement %d %q, a full scan's %q", after, i, g, w)
		}
	}
	return got
}

// offSurrogates is pos, or the position after it inside a character of two
// UTF-16 units, where no caret goes.
func offSurrogates(doc *Node, pos int) int {
	r := doc.Resolve(pos)
	if !r.Parent().IsTextblock() {
		return pos
	}
	text := r.Parent().TextBetween(0, r.Parent().Content.Size, "", "-")
	if at := r.ParentOffset; utf16Len(text[:byteAt(text, at)]) != at {
		return pos + 1
	}
	return pos
}

// TestSearchEditsMatchAFullScan edits a document at random, holding the
// search kept through each edit to a search of the whole document.
func TestSearchEditsMatchAFullScan(t *testing.T) {
	const md = "ab a**b** abab\n\n# head ab\n\n- one ab\n- two 🚲ab\n  - deep ab\n\n> quote ab\n\n```\ncode ab\nab\n```\n\nlast @ab"
	words := []string{"a", "b", "ab", "🚲", " ", "bab"}
	for name, tc := range map[string]struct {
		q     SearchQuery
		scope *SearchRange
	}{
		"plain":      {q: SearchQuery{Text: "ab", Replace: "<$&>"}},
		"regexp":     {q: SearchQuery{Text: "(a)(b+)|^b", Regexp: true, Replace: "$2$1"}},
		"whole word": {q: SearchQuery{Text: "ab", WholeWord: true, Replace: "x"}},
		"range":      {q: SearchQuery{Text: "ab", Replace: "ba"}, scope: &SearchRange{6, 40}},
	} {
		t.Run(name, func(t *testing.T) {
			for seed := range uint64(8) {
				r := rand.New(rand.NewPCG(seed, 5639))
				s := kitSession(t, SessionConfig{Markdown: md}, Search(SearchOptions{}))
				s.Dispatch(SetSearchState(s.State().Tr(), tc.q, tc.scope))
				for step := range 60 {
					st := s.State()
					size := st.Doc.Content.Size
					a, z := r.IntN(size+1), r.IntN(size+1)
					a, z = offSurrogates(st.Doc, min(a, z)), offSurrogates(st.Doc, min(max(a, z), min(a, z)+8))
					sel := SelectionNear(st.Doc.Resolve(a), 1)
					at := func() { s.Dispatch(st.Tr().SetSelection(sel)) }
					what := ""
					switch r.IntN(10) {
					case 0, 1, 2:
						what = "typing"
						at()
						s.TypeText(words[r.IntN(len(words))], nil)
					case 3, 4:
						what = "deleting"
						s.Dispatch(st.Tr().SetSelection(TextSelectionBetween(st.Doc.Resolve(a), st.Doc.Resolve(z), 1)))
						s.HandleKey("Backspace")
					case 5:
						what = "splitting"
						at()
						s.HandleKey("Enter")
					case 6:
						what = "moving a block"
						// The same node goes elsewhere, and once more.
						if n := st.Doc.Child(r.IntN(st.Doc.ChildCount())); n != nil {
							tr := st.Tr().Insert(size, n)
							s.Dispatch(tr.Insert(0, n))
						}
					case 7:
						what = "undoing"
						s.Run(Undo)
					case 8:
						what = "marking and typing"
						at()
						s.Dispatch(s.State().Tr().SetSelection(TextSelectionBetween(st.Doc.Resolve(a), st.Doc.Resolve(z), 1)))
						s.RunNamed("toggleBold", nil)
					case 9:
						what = "replacing all"
						if step%5 == 0 {
							s.Run(ReplaceAll)
						} else {
							s.Run(ReplaceNext)
						}
					}
					sameSearch(t, s.State(), fmt.Sprintf("seed %d step %d, %s", seed, step, what))
				}
			}
		})
	}
}

// TestSearchScansOnlyTheTextblocksAnEditTouches counts the textblocks each
// edit of a long document searches.
func TestSearchScansOnlyTheTextblocksAnEditTouches(t *testing.T) {
	s := kitSession(t, SessionConfig{Markdown: strings.Repeat("the end\n\n", 300)}, Search(SearchOptions{}))
	expect := func(what string, want int) {
		t.Helper()
		if got := sameSearch(t, s.State(), what).scanned; got != want {
			t.Fatalf("%s searched %d textblocks, want %d", what, got, want)
		}
	}
	s.Dispatch(SetSearchState(s.State().Tr(), SearchQuery{Text: "the"}, nil))
	expect("a new query", 300)
	at := s.State().Doc.Child(0).NodeSize()*150 + 1
	s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, at, at)))
	s.TypeText("x", nil)
	expect("typing", 1)
	s.HandleKey("Enter")
	expect("splitting", 2)
	s.HandleKey("Backspace")
	expect("joining", 1)
	tr := s.State().Tr()
	tr.Delete(0, tr.Doc.Child(0).NodeSize())
	s.Dispatch(tr)
	expect("deleting a block", 0)
	s.Dispatch(SetSearchState(s.State().Tr(), SearchQuery{Text: "the"}, &SearchRange{3, 1000}))
	s.Dispatch(s.State().Tr().InsertText("y", 1, 1))
	expect("typing before a range", 1)
}
