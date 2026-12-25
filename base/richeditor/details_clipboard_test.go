package richeditor

import (
	"html"
	"math/rand/v2"
	"strings"
	"testing"
)

// TestDetailsClipboardSlices pastes what a selection in, over and into folds
// copies: the slice gives what the HTML other apps read would.
func TestDetailsClipboardSlices(t *testing.T) {
	list := "<ul><li><p>c</p></li><li><p>d‸e</p></li></ul>"
	for _, tc := range []struct{ name, html, want string }{
		{"a whole one", "<p>o‸ne</p>" + fold(false, "a", "<p>b</p>") + "<p>t‸wo</p>", "p([ne) D(S(a) C(p(b))) p(t‸])"},
		{"closed, from its summary", fold(false, "a‸b", "<p>c</p>") + "<p>d‸e</p>", "p([) D(S(b) C(p(c))) p(d‸])"},
		{"summary into body", fold(true, "a‸b", "<p>c</p><p>d‸e</p>"), "p([) D(S(b) C(p(c) p(d))) p(‸])"},
		{"in the summary", fold(true, "a‸b‸c", "<p>d</p>"), "p([b‸])"},
		{"in the body", fold(true, "a", "<p>b‸c</p><p>d‸e</p>"), "p([c) p(d‸])"},
		{"in a list in the body", fold(true, "a", "<p>b</p><ul><li><p>‸c</p></li><li><p>d‸e</p></li></ul>"), ""},
		{"from outside into the body", "<p>o‸ne</p>" + fold(true, "a", "<p>b‸c</p>"), "p([ne) D(S(a) C(p(b))) p(‸])"},
		{"from outside into a list in the body", "<p>o‸ne</p>" + fold(true, "a", list), "p([ne) D(S(a) C(bulletList(listItem(p(c)) listItem(p(d))))) p(‸])"},
		{"from outside into the summary", "<p>o‸ne</p>" + fold(true, "ab‸c", "<p>d</p>"), "p([ne) p(ab‸])"},
		{"from the body outside", fold(true, "a", "<p>b‸c</p>") + "<p>o‸ne</p>", "p([c) p(o‸])"},
		{"in one in another", fold(true, "a", fold(true, "b‸c", "<p>d‸e</p>")), "p([) D(S(c) C(p(d))) p(‸])"},
		{"from one into another in it", fold(true, "a‸b", fold(true, "c", "<p>d‸e</p>")), "p([) D(S(b) C(D(S(c) C(p(d))))) p(‸])"},
		{"in one in a quote", "<blockquote>" + fold(true, "a", "<p>b‸c</p><p>d‸e</p>") + "</blockquote>", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			text, copied := s.Copy()
			pasted := func(html string) string {
				to := foldSession(t, "<p>[‸]</p>")
				to.Paste(text, html)
				return shape(t, to)
			}
			if !strings.Contains(copied, sliceAttr) {
				t.Fatalf("no slice in %q", copied)
			}
			got, other := pasted(copied), pasted(plainHTML(t, copied))
			if tc.want != "" && got != tc.want {
				t.Errorf("pasted %s\nwant   %s", got, tc.want)
			}
			if got != other {
				t.Errorf("the slice pastes %s\nthe HTML         %s", got, other)
			}
		})
	}
}

// TestDetailsClipboardKeepsWhatHTMLLoses copies part of a fold's body whose
// nodes HTML has no names for.
func TestDetailsClipboardKeepsWhatHTMLLoses(t *testing.T) {
	s := foldSession(t, fold(true, "a", "<p>b‸c</p><pre>x</pre><p>d‸e</p>"))
	tr := s.State().Tr()
	tr.Doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
		if n.Type.Name == "codeBlock" {
			tr.SetNodeMarkup(pos, nil, Attrs{"language": "go"}, nil)
		}
		return true
	})
	s.Dispatch(tr)
	text, copied := s.Copy()
	to := foldSession(t, "<p>[‸]</p>")
	to.Paste(text, copied)
	if !strings.Contains(to.JSON(), `"language":"go"`) {
		t.Fatalf("pasted %s from %q", to.JSON(), copied)
	}
}

// TestSlicesCutInFoldsDoNotPanic pastes slices no copy here writes, open in
// folds, and every selection of a document of folds.
func TestSlicesCutInFoldsDoNotPanic(t *testing.T) {
	for _, held := range []string{
		`{"content":[{"type":"details","content":[{"type":"detailsContent","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}],"openStart":3,"openEnd":3}`,
		`{"content":[{"type":"details","content":[{"type":"detailsSummary","content":[{"type":"text","text":"x"}]}]}],"openStart":2,"openEnd":2}`,
		`{"content":[{"type":"details","content":[{"type":"detailsSummary","content":[{"type":"text","text":"x"}]},{"type":"detailsContent","content":[{"type":"paragraph"}]}]}],"openStart":2,"openEnd":3}`,
	} {
		for _, at := range []string{"<p>[‸]</p>", fold(true, "[‸]", "<p>b</p>"), fold(false, "a", "<p>[‸]</p>"), "<ul><li><p>[‸]</p></li></ul>"} {
			s := foldSession(t, at)
			s.Paste("x", "<p "+sliceAttr+`="`+html.EscapeString(held)+`">x</p>`)
			shape(t, s)
		}
	}
	src := foldSession(t, "<p>one</p>"+fold(true, "a <b>b</b>", "<p>c</p><ul><li><p>d</p><p>e</p></li></ul>"+fold(false, "f", "<blockquote><p>g</p></blockquote>"))+"<table><tr><td><p>h</p></td></tr></table>")
	doc := src.State().Doc
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 600 {
		a, b := rnd.IntN(doc.Content.Size+1), rnd.IntN(doc.Content.Size+1)
		sel := TextSelectionBetween(doc.Resolve(a), doc.Resolve(b), 0)
		src.Dispatch(src.State().Tr().SetSelection(sel))
		if src.State().Selection.Empty() {
			continue
		}
		text, copied := src.Copy()
		to := foldSession(t, []string{"<p>[‸]</p>", fold(true, "[‸]", "<p>b</p>"), fold(true, "a", "<p>[‸]</p>")}[rnd.IntN(3)])
		to.Paste(text, copied)
		shape(t, to)
	}
}
