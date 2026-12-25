package richeditor

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

const caretMark = "‸"

// foldSession is a session with Details, from HTML whose first and last ‸
// are the selection's ends.
func foldSession(t *testing.T, html string) *Session {
	t.Helper()
	start := func(c SessionConfig) *Session {
		c.Extensions = append(StarterKit(StarterOptions{NoTrailingNode: true}), TableKit(TableOptions{}), Details(), Search(SearchOptions{}))
		s, err := NewSession(c)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := start(SessionConfig{HTML: html})
	tr := s.State().Tr()
	var ends []int
	for {
		at := -1
		tr.Doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
			if i := strings.Index(n.Text, caretMark); at < 0 && n.IsText() && i >= 0 {
				at = pos + utf16Len(n.Text[:i])
			}
			return at < 0
		})
		if at < 0 {
			break
		}
		tr.Delete(at, at+1)
		ends = append(ends, at)
	}
	s = start(SessionConfig{JSON: DocJSONString(tr.Doc)})
	if len(ends) > 0 {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, ends[0], ends[len(ends)-1])))
	}
	return s
}

// shape is the document, its fold's parts D, S and C and its paragraphs p,
// with ‸ at the ends of a text selection.
func shape(t *testing.T, s *Session) string {
	t.Helper()
	st := s.State()
	if err := st.Doc.Check(); err != nil {
		t.Fatal(err)
	}
	tr := st.Tr()
	if _, ok := st.Selection.(*TextSelection); ok {
		if !st.Selection.Empty() {
			tr.InsertText(caretMark, st.Selection.To(), st.Selection.To())
		}
		tr.InsertText(caretMark, st.Selection.From(), st.Selection.From())
	}
	out := strings.TrimSuffix(strings.TrimPrefix(tr.Doc.String(), "doc("), ")")
	return strings.NewReplacer("detailsSummary", "S", "detailsContent", "C", "details", "D", "paragraph", "p", `"`, "", ", ", " ").Replace(out)
}

func fold(open bool, summary string, content string) string {
	tag := "<details>"
	if open {
		tag = "<details open>"
	}
	return tag + "<summary>" + summary + "</summary>" + content + "</details>"
}

func TestDetailsBackspace(t *testing.T) {
	for _, tc := range []struct{ name, html, want string }{
		{"empty summary", "<p>a</p>" + fold(true, "‸", "<p></p>"), "p(a‸)"},
		{"empty body", "<p>a</p>" + fold(true, "", "<p>‸</p>"), "p(a‸)"},
		{"second empty paragraph", "<p>a</p>" + fold(true, "", "<p></p><p>‸</p>"), "p(a‸)"},
		{"before the text after", "<p>a</p>" + fold(true, "‸", "<p></p>") + "<p>b</p>", "p(a‸) p(b)"},
		{"after a rule", "<hr>" + fold(true, "‸", "<p></p>") + "<p>b</p>", "horizontalRule p(‸) p(b)"},
		{"the only one", fold(true, "‸", "<p></p>"), "p(‸)"},
		{"closed", "<p>a</p>" + fold(false, "‸", "<p></p>"), "p(a‸)"},
		{"in a quote", "<blockquote>" + fold(true, "‸", "<p></p>") + "</blockquote>", "blockquote(p(‸))"},
		{"nested", fold(true, "a", fold(true, "‸", "<p></p>")), "D(S(a) C(p(‸)))"},
		{"holding a rule", "<p>a</p>" + fold(true, "‸", "<hr>"), "p(a) D(S(‸) C(horizontalRule))"},
		{"holding text", "<p>a</p>" + fold(true, "‸", "<p>b</p>"), "p(a) D(S(‸) C(p(b)))"},
		{"with a title", "<p>a</p>" + fold(true, "b", "<p>‸</p>"), "p(a) D(S(b) C(p(‸)))"},
		{"title and body", "<p>a</p>" + fold(true, "‸b", "<p>c</p>"), "p(a) D(S(‸b) C(p(c)))"},
		{"text in the summary", "<p>a</p>" + fold(true, "b‸", "<p></p>"), "p(a) D(S(‸) C(p))"},
		{"a paragraph of the body", fold(true, "", "<p>b</p><p>‸</p>"), "D(S C(p(b‸)))"},
		{"a quote in the body first", "<p>a</p>" + fold(true, "", "<blockquote><p>‸</p></blockquote>"), "p(a) D(S C(p(‸)))"},
		{"a list in the body first", "<p>a</p>" + fold(true, "", "<ul><li><p>‸</p></li></ul>"), "p(a) D(S C(p(‸)))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			before := s.State().Doc
			handled := s.HandleKey("Backspace")
			if !handled {
				// The view deletes a character where no command took the key.
				if r := s.State().Selection.FromPos(); r.ParentOffset > 0 {
					s.Dispatch(s.State().Tr().Delete(r.Pos-1, r.Pos))
				}
			}
			if got := shape(t, s); got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
			if s.State().Doc != before {
				s.Run(Undo)
				if !s.State().Doc.Eq(before) {
					t.Fatalf("undo left %s", shape(t, s))
				}
			}
		})
	}
}

func TestDetailsBackspaceUndoesARuleFirst(t *testing.T) {
	s := foldSession(t, "<p>a</p>"+fold(true, "", "<p>‸</p>"))
	typeAll(s, "> ")
	if got := shape(t, s); got != "p(a) D(S C(blockquote(p(‸))))" {
		t.Fatal(got)
	}
	s.HandleKey("Backspace")
	if got := shape(t, s); got != "p(a) D(S C(p(> ‸)))" {
		t.Fatal(got)
	}
}

func TestDetailsEnter(t *testing.T) {
	for _, tc := range []struct{ name, html, want string }{
		{"end", fold(true, "ab‸", "<p>c</p>"), "D(S(ab) C(p(‸) p(c)))"},
		{"end before an empty paragraph", fold(true, "ab‸", "<p></p>"), "D(S(ab) C(p(‸)))"},
		{"middle", fold(true, "a‸b", "<p>c</p>"), "D(S(a) C(p(‸b) p(c)))"},
		{"start", fold(true, "‸ab", "<p>c</p>"), "D(S C(p(‸ab) p(c)))"},
		{"selection", fold(true, "a‸b‸c", "<p>d</p>"), "D(S(a) C(p(‸c) p(d)))"},
		{"selection into the content", fold(true, "a‸b", "<p>c‸d</p>"), "D(S(a) C(p(‸d)))"},
		{"closed", fold(false, "ab‸", "<p>c</p>"), "D(S(ab) C(p(c))) p(‸)"},
		{"closed middle", fold(false, "a‸b", "<p>c</p>") + "<p>d</p>", "D(S(a) C(p(c))) p(‸b) p(d)"},
		{"in the content", fold(true, "a", "<p>b‸c</p>"), "D(S(a) C(p(b) p(‸c)))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			before := s.State().Doc
			if !s.HandleKey("Enter") {
				t.Fatal("not handled")
			}
			if got := shape(t, s); got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
			s.Run(Undo)
			if !s.State().Doc.Eq(before) {
				t.Fatalf("undo left %s", shape(t, s))
			}
		})
	}
}

func TestDetailsBlockInsertedInSummary(t *testing.T) {
	rule := func(s *Session) { s.Run(s.Command("setHorizontalRule", nil)) }
	table := func(s *Session) { s.Run(InsertTable(1, 1, false)) }
	image := func(s *Session) {
		s.Dispatch(s.State().Tr().ReplaceSelectionWith(s.State().Schema.Nodes["image"].Create(Attrs{"src": "a.png"}, nil, nil), false))
	}
	fence := func(s *Session) { typeAll(s, "---") }
	for _, tc := range []struct {
		name, html, want string
		insert           func(*Session)
	}{
		{"rule at the end", fold(true, "ab‸", "<p>c</p>"), "D(S(ab) C(p(c))) horizontalRule", rule},
		{"rule at the start", "<p>x</p>" + fold(true, "‸ab", "<p>c</p>"), "p(x) D(S(ab) C(p(c))) horizontalRule", rule},
		{"rule in an empty summary", fold(true, "‸", "<p>c</p>"), "D(S(‸) C(p(c))) horizontalRule", rule},
		{"rule in the middle", fold(false, "a‸b", "<p>c</p>"), "D(S(ab) C(p(c))) horizontalRule", rule},
		{"image in the middle", fold(true, "a‸b", "<p>c</p>"), "D(S(ab) C(p(c))) image", image},
		{"image at the start", "<p>x</p>" + fold(true, "‸ab", "<p>c</p>"), "p(x) D(S(ab) C(p(c))) image", image},
		{"table", fold(true, "a‸b", "<p>c</p>"), "D(S(ab) C(p(c))) table(tableRow(tableCell(p(‸))))", table},
		{"table over a selection", fold(true, "a‸b‸", "<p>c</p>"), "D(S(a) C(p(c))) table(tableRow(tableCell(p(‸))))", table},
		{"nested", fold(true, "x", fold(true, "a‸b", "<p>c</p>")), "D(S(x) C(D(S(ab) C(p(c))) horizontalRule))", rule},
		{"dashes stay text", fold(true, "‸", "<p>c</p>"), "D(S(—-‸) C(p(c)))", fence},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			tc.insert(s)
			got := shape(t, s)
			if tc.want != got && tc.want != strings.ReplaceAll(got, caretMark, "") {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestDetailsPasteInSummary(t *testing.T) {
	for _, tc := range []struct{ name, html, text, paste, want string }{
		{"text", fold(true, "a‸b", "<p>c</p>"), "xy", "", "D(S(axy‸b) C(p(c)))"},
		{"a paragraph", fold(true, "a‸b", "<p>c</p>"), "", "<p>xy</p>", "D(S(axy‸b) C(p(c)))"},
		{"two paragraphs", fold(true, "a‸b", "<p>c</p>"), "", "<p>x</p><p>y</p>", "D(S(axb) C(p(c))) p(y‸)"},
		{"lines", fold(false, "a‸b", "<p>c</p>"), "x\ny", "", "D(S(axb) C(p(c))) p(y‸)"},
		{"a list", fold(true, "a‸b", "<p>c</p>"), "", "<ul><li><p>x</p></li><li><p>y</p></li></ul>", "D(S(ab) C(p(c))) bulletList(listItem(p(x)) listItem(p(y‸)))"},
		{"a fold", fold(true, "a‸b", "<p>c</p>"), "", fold(true, "x", "<p>y</p>"), "D(S(ab) C(p(c))) D(S(x) C(p(y‸)))"},
		{"over a selection", fold(true, "a‸b", "<p>c‸d</p>"), "", "<p>x</p><p>y</p>", "D(S(axd) C(p)) p(y‸)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			before := s.State().Doc
			s.Paste(tc.text, tc.paste)
			if got := shape(t, s); got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
			s.Run(Undo)
			if !s.State().Doc.Eq(before) {
				t.Fatalf("undo left %s", shape(t, s))
			}
		})
	}
}

func TestDetailsCopyPaste(t *testing.T) {
	src := "<p>‸one</p>" + fold(false, "a <strong>b</strong>", "<p>c</p><ul><li><p>d</p></li></ul>"+fold(true, "in", "<p>deep</p>")) + "<p>two‸</p>"
	s := foldSession(t, src)
	text, html := s.Copy()
	if text != "one\n\na b\nc\nd\nin\ndeep\n\ntwo" {
		t.Fatalf("text %q", text)
	}
	to := foldSession(t, "<p>‸</p>")
	to.Paste("", html)
	if to.JSON() != s.JSON() {
		t.Fatalf("pasted %s", shape(t, to))
	}
	// Half a fold is the text it holds.
	s = foldSession(t, fold(true, "a‸b", "<p>c</p><p>d‸e</p>"))
	_, html = s.Copy()
	to = foldSession(t, "<p>x‸</p>")
	to.Paste("", html)
	if err := to.State().Doc.Check(); err != nil || to.State().Doc.TextContent() != "xbcd" {
		t.Fatalf("half a fold pasted as %s (%v) from %q", shape(t, to), err, html)
	}
	s = foldSession(t, fold(true, "ab", "<p>c‸</p><p>d‸e</p>"))
	if _, html = s.Copy(); strings.Contains(html, "<details") {
		t.Fatalf("a selection inside a fold copies the fold: %q", html)
	}
	// A schema without folds keeps what one holds.
	plain := kitSession(t, SessionConfig{HTML: fold(true, "a", "<p>b</p>")})
	if got := plain.State().Doc.TextContent(); got != "ab" {
		t.Fatalf("without the extension %q", got)
	}
}

func TestDetailsHTML(t *testing.T) {
	for html, want := range map[string]string{
		`<details open><summary>a <strong>b</strong></summary><div data-type="detailsContent"><p>c</p></div></details>`: "",
		`<details><summary></summary><div data-type="detailsContent"><hr><p></p></div></details>`:                       "",
		// Without a summary, a content or Tiptap's box for it.
		"<details>x</details>":                                    `<details><summary></summary><div data-type="detailsContent"><p>x</p></div></details>`,
		"<details open><summary>a</summary></details>":            `<details open><summary>a</summary><div data-type="detailsContent"><p></p></div></details>`,
		"<details><p>b</p><summary>a</summary><p>c</p></details>": `<details><summary>a</summary><div data-type="detailsContent"><p>b</p><p>c</p></div></details>`,
	} {
		if want == "" {
			want = html
		}
		s := foldSession(t, html)
		if got := s.HTML(); got != want {
			t.Errorf("%s\ngot  %s\nwant %s", html, got, want)
		}
		if err := s.State().Doc.Check(); err != nil {
			t.Error(err)
		}
	}
}

func (m mdDoc) fold(open bool, summary []any, blocks ...*Node) *Node {
	return m.s.Node("details", Attrs{"open": open}, m.s.Node("detailsSummary", nil, m.inline(summary)...), m.s.Node("detailsContent", nil, blocks...))
}

func newFoldDoc(t *testing.T) mdDoc {
	return newMDDoc(t, Details(), Extension{Name: "inlineImage", Nodes: []NodeSpec{{Name: "inlineImage", Inline: true, Group: "inline", Atom: true,
		Attrs: []AttrSpec{{Name: "src"}, {Name: "alt", HasDefault: true}, {Name: "title", HasDefault: true}}}}})
}

func TestDetailsMarkdownKeepsDocuments(t *testing.T) {
	m := newFoldDoc(t)
	line := func(content ...any) []any { return content }
	a := func(blocks ...*Node) *Node { return m.fold(true, line("a"), blocks...) }
	const closing = "</details>"
	// Nerd Fonts' Material icons, white space's code points within their plane.
	const icons = "\U000F0009\U000F000A\U000F000D \U000F0020\U000F0020\U000F0085\U000F00A0\U000F2028"
	for _, tc := range []struct {
		name string
		doc  *Node
		md   string
	}{
		{"open", m.doc(a(m.p("b")), m.p("c")), "<details open>\n<summary>a</summary>\n\nb\n\n</details>\n\nc\n"},
		{"closed", m.doc(m.p("c"), m.fold(false, line("a"), m.p("b"))), "c\n\n<details>\n<summary>a</summary>\n\nb\n\n</details>\n"},
		{"holding nothing", m.doc(m.fold(true, nil, m.p())), "<details open>\n<summary></summary>\n\n</details>\n"},
		{"adjacent", m.doc(a(m.p("b")), m.fold(false, nil, m.p()), a(m.p("d"))), ""},
		{"nested", m.doc(a(a(m.p("b"), a(m.p("c"))), m.fold(false, line("d"), m.p()))), ""},
		{"in a quote", m.doc(m.quote(a(m.p("b"), m.quote(a(m.p("c")))), m.p("d"))),
			"> <details open>\n> <summary>a</summary>\n>\n> b\n>\n> > <details open>\n> > <summary>a</summary>\n> >\n> > c\n> >\n> > </details>\n>\n> </details>\n>\n> d\n"},
		{"in lists", m.doc(m.ul(m.item(m.p("x"), a(m.p("b"), m.ul(m.item(m.p("c"))))), m.item(m.p(), a(m.p("d")))), m.ol(3, m.item(m.p("y"), a(m.p("b")), m.p("z"))), m.tasks(m.task(true, m.p("t"), a(m.p("b"))), m.task(false, m.p(), a(m.p("b"))))), ""},
		{"body of an empty item, in a list", m.doc(m.ul(m.item(m.p("x"), a(m.ul(m.item(m.p()))), m.p("y"))), m.p("z")), ""},
		{"body ending in an empty item", m.doc(a(m.ul(m.item(m.p("b")), m.item(m.p()))), m.p("z")), ""},
		{"body starting with a list", m.doc(a(m.ul(m.item(m.p("b"))), m.p("c")), a(m.ol(4, m.item(m.p("b")))), a(m.tasks(m.task(true, m.p("b"))))), ""},
		{"list on each side", m.doc(m.ul(m.item(m.p("a"))), a(m.ul(m.item(m.p("b")))), m.ul(m.item(m.p("c")))), ""},
		{"body of code", m.doc(a(m.code("html", "<details>\n<summary>x</summary>\n\n"+closing+"\n\n  y"), m.p("b"))), ""},
		{"body of only a closing tag", m.doc(a(m.code(nil, closing), m.p(closing, m.br(), closing), m.p("the ", m.marked("c", closing), " tag")), m.p(closing)), ""},
		{"body of a table", m.doc(a(m.table([]*Node{m.p("h"), m.p("i")}, []*Node{m.p("b"), m.p("|")}))), ""},
		{"body of a table as HTML", m.doc(a(m.table([]*Node{m.p("h")}, []*Node{m.code(nil, closing+"\nx")}), m.p("b"))), ""},
		{"body of a rule, a heading and an image", m.doc(a(m.hr(), m.h(2, "b"), m.image("a.png", "x", nil), m.hr())), ""},
		{"summary of marks", m.doc(m.fold(true, line(m.marked("b", "a"), m.marked("bi", " b "), m.marked("s", "c"), " ", m.marked("c", "</summary>"), m.marked("u", "d"), m.marked("bil", "e")), m.p("b"))), ""},
		{"summary of links", m.doc(m.fold(true, line(m.link("/x?a=1&copy;=2", "a"), m.link("/y", "b"), m.link("a \"b\" <c>\n\n&#32;", "c"), m.s.Text("d", m.s.Mark("link", Attrs{"href": "/x", "title": "t\n\n\"u\" &#10;"}))), m.p("b"))), ""},
		{"summary of special characters", m.doc(m.fold(true, line(`<b>&amp; &#32; &#10; "q" 'r' *s* _t_ [u](v) \ `+"`w`"+` </summary></details><details> <!-- x -->`), m.p("b"))), ""},
		{"summary of white space", m.doc(m.fold(true, line("  a\n\nb \t c\u00a0\u2028\r\n "), m.p("b")), m.fold(true, line(" "), m.p("b")), m.fold(true, line("a", m.marked("b", " "), "b  "), m.p("b"))), ""},
		{"summary of private use characters", m.doc(m.fold(true, line(icons+" b", m.link("/"+icons, "c"), m.s.Text("d", m.s.Mark("link", Attrs{"href": "/x", "title": icons})), " \u0085 "), m.p(icons))), ""},
		{"summary of a newline", m.doc(m.fold(true, line("a\nb"), m.p("c"))), "<details open>\n<summary>a&#10;b</summary>\n\nc\n\n</details>\n"},
		{"summary of breaks and images", m.doc(m.fold(true, line(m.br(), "a", m.br(m.mark('b')), m.s.Nodes["inlineImage"].Create(Attrs{"src": "a b.png", "alt": "x\n\"y\"", "title": "t"}, nil, nil), m.s.Nodes["inlineImage"].Create(Attrs{"src": "c.png", "alt": nil, "title": nil}, nil, nil)), m.p("c"))), ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkMarkdown(t, tc.doc, tc.doc, tc.md) })
	}
}

// Folds of random summaries around random blocks, where random blocks are.
func TestDetailsMarkdownKeepsRandomDocuments(t *testing.T) {
	m := newFoldDoc(t)
	for seed := range uint64(mdSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 5217))
			var block func(depth int) *Node
			block = func(depth int) *Node {
				var blocks []*Node
				for range 1 + r.IntN(3) {
					if depth > 0 && r.IntN(3) == 0 {
						blocks = append(blocks, block(depth-1))
					} else {
						blocks = append(blocks, m.randomBlock(r, 1))
					}
				}
				switch r.IntN(5) {
				case 0:
					return m.quote(blocks...)
				case 1:
					return m.ul(m.item(append([]*Node{m.p("item")}, blocks...)...), m.item(m.p("next")))
				}
				return m.fold(r.IntN(2) == 0, m.randomInline(r), blocks...)
			}
			failed := 0
			for range 1000 {
				doc := m.doc(block(2), block(1))
				saved := WriteMarkdown(doc)
				back, err := ParseMarkdown(m.s, saved)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(saved, "<table>") {
					continue
				}
				if again := WriteMarkdown(back); !back.Eq(doc) || again != saved {
					if failed++; failed <= 2 {
						t.Errorf("%q\ngot  %s\nwant %s\nsaved again as %q", saved, back, doc, again)
					}
				}
			}
			if failed > 0 {
				t.Errorf("%d failed", failed)
			}
		})
	}
}

func TestDetailsMarkdownReadsOthers(t *testing.T) {
	schema := newFoldDoc(t).s
	for md, want := range map[string]string{
		"<details>\n<summary>a</summary>\n\n**b**\n\n</details>\n\nc":               `details(detailsSummary("a"), detailsContent(paragraph(bold("b")))), paragraph("c")`,
		"<details><summary>a</summary><p>b</p></details>":                           `details(detailsSummary("a"), detailsContent(paragraph("b")))`,
		"<details>\n<summary>a</summary>\nb\n\nc\n\n<p>d</p>\n</details>\n<p>e</p>": `details(detailsSummary("a"), detailsContent(paragraph(" b "), paragraph("c"), paragraph("d"))), paragraph("e")`,
		"<DETAILS>\n<summary>\n  a\n</summary>\n\nb\n</DETAILS>":                    `details(detailsSummary(" a "), detailsContent(paragraph("b")))`,
		"<details>\n<!-- </details> -->\n\nb\n\n</details>\n\nc":                    `details(detailsSummary, detailsContent(paragraph("b"))), paragraph("c")`,
		// References are the characters they name, white space or not.
		"<details><summary>a&nbsp;&#32;&#x20;b &amp;#32; c \U000F0020&#983072;&#xF0020;</summary>\n\nd\n\n</details>":      `details(detailsSummary("a\u00a0  b &#32; c \U000f0020\U000f0020\U000f0020"), detailsContent(paragraph("d")))`,
		"<details><summary><a href=\"/x?a=1&copy=2&amp;b=\U000F0020\">a</a></summary><pre>b &lt; &amp;lt;</pre></details>": `details(detailsSummary(link("a")), detailsContent(codeBlock("b < &lt;")))`,
		// One tag may close what several opened, and open or close what others did not.
		"<details><summary>a</summary>\n\n<details><summary>b</summary>\n\nc\n\n</details>\n\nd\n\n</details>\n<details><summary>e</summary></details>\n\nf": `details(detailsSummary("a"), detailsContent(details(detailsSummary("b"), detailsContent(paragraph("c"))), paragraph("d"))), details(detailsSummary("e"), detailsContent(paragraph)), paragraph("f")`,
		"</details>\n\n<details><summary>a</summary>\n\n<details><summary>b</summary>\n\nc\n\n</details>\n\nd":                                               `details(detailsSummary("a"), detailsContent(paragraph)), details(detailsSummary("b"), detailsContent(paragraph("c"))), paragraph("d")`,
		"<details/>\n\na\n\n</details>\n\nb": `details(detailsSummary, detailsContent(paragraph("a"))), paragraph("b")`,
		// One never closed keeps its title, and takes nothing after it.
		"<details><summary>a</summary>\n\nb\n\nc": `details(detailsSummary("a"), detailsContent(paragraph)), paragraph("b"), paragraph("c")`,
	} {
		doc, err := ParseMarkdown(schema, md)
		if err != nil {
			t.Fatal(err)
		}
		if got := doc.String(); got != "doc("+want+")" {
			t.Errorf("%q\ngot  %s\nwant %s", md, got, want)
		}
	}
	// Half a fold, as a copied slice holds, is its blocks.
	s := foldSession(t, fold(true, "a‸b", "<p>c</p><p>d‸e</p>"))
	st := s.State()
	slice := st.Doc.Slice(st.Selection.From(), st.Selection.To(), false)
	if got := WriteMarkdown(st.Schema.TopNode.Create(nil, slice.Content, nil)); !strings.Contains(got, "c\n\nd") {
		t.Errorf("copied as %q", got)
	}
}

// What reading folds left open, closed or nested takes grows with their
// number, not its square. Allocations count that work whatever the load.
func TestDetailsMarkdownReadsInLinearWork(t *testing.T) {
	schema := newFoldDoc(t).s
	for _, tc := range []struct {
		name string
		md   func(n int) string
	}{
		{"open", func(n int) string { return strings.Repeat("<details>\n\ntext\n\n", n) }},
		{"closed", func(n int) string { return strings.Repeat("<details>\n\ntext\n\n</details>\n\n", n) }},
		{"nested", func(n int) string {
			return strings.Repeat("<details>\n\ntext\n\n", n) + strings.Repeat("</details>\n\n", n)
		}},
		{"nested, one open", func(n int) string {
			return strings.Repeat("<details>\n\ntext\n\n", n+1) + strings.Repeat("</details>\n\n", n)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work := func(n int) float64 {
				md := tc.md(n)
				return testing.AllocsPerRun(1, func() {
					if _, err := ParseMarkdown(schema, md); err != nil {
						t.Fatal(err)
					}
				})
			}
			few, many := work(50), work(400)
			t.Logf("50 folds %.0f allocations, 400 folds %.0f", few, many)
			if many > 12*few {
				t.Errorf("8 times the folds take %.1f times the allocations", many/few)
			}
		})
	}
}

func TestDetailsDragSource(t *testing.T) {
	for _, tc := range []struct{ name, html, want string }{
		{"summary", "<p>x</p>" + fold(true, "a‸", "<p>b</p>"), "ab"},
		{"first of the content", fold(true, "a", "<p>b‸</p><p>c</p>"), "b"},
		{"second of the content", fold(true, "a", "<p>b</p><p>c‸</p>"), "c"},
		{"nested summary", fold(true, "a", fold(true, "b‸", "<p>c</p>")), "bc"},
		{"list item in the content", fold(true, "a", "<ul><li><p>b‸</p></li><li><p>c</p></li></ul>"), "b"},
		{"fold after a paragraph in an item", "<ul><li><p>x</p>" + fold(true, "a‸", "<p>b</p>") + "</li></ul>", "ab"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			from, to, ok := DragSource(s.State(), s.State().Selection.From())
			if got := s.State().Doc.TextBetween(from, to, "", ""); !ok || got != tc.want {
				t.Fatalf("carries %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetailsTypingOverItsParts(t *testing.T) {
	s := foldSession(t, fold(true, "a‸b", "<p>c</p><p>d‸e</p>"))
	s.TypeText("x", nil)
	if got := shape(t, s); got != "D(S(ax‸e) C(p))" {
		t.Fatal(got)
	}
	s = foldSession(t, "<p>x‸y</p>"+fold(true, "ab", "<p>c‸d</p>")+"<p>z</p>")
	s.HandleKey("Backspace")
	if got := shape(t, s); !strings.Contains(got, "x‸") || strings.Contains(got, "y") {
		t.Fatal(got)
	}
	s.Run(Undo)
	if got := shape(t, s); got != "p(x‸y) D(S(ab) C(p(c‸d))) p(z)" {
		t.Fatal(got)
	}
}

func TestHiddenRanges(t *testing.T) {
	h := hiddenRanges{{from: 5, to: 10, summary: 4}, {from: 20, to: 30, summary: 19}}
	for pos, want := range map[int]int{4: 4, 5: 5, 6: 4, 9: 4, 10: 10, 21: 19, 30: 30} {
		if got := h.shown(pos); got != want {
			t.Errorf("shown(%d) = %d, want %d", pos, got, want)
		}
	}
}

func TestDetailsInsertedByAnApp(t *testing.T) {
	s := foldSession(t, "<p>a‸</p>")
	s.HandleKey("Enter")
	s.Dispatch(s.State().Tr().ReplaceSelectionWith(s.State().Schema.Nodes["details"].CreateAndFill(nil, nil, nil), false))
	if got := shape(t, s); got != "p(a) D(S C(p(‸)))" {
		t.Fatal(got)
	}
}
