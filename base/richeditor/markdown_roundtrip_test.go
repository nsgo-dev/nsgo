package richeditor

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// mdDoc builds documents from a schema, so a test says what must survive
// rather than what the reader makes of some Markdown.
type mdDoc struct{ s *Schema }

func newMDDoc(t *testing.T, extra ...Extension) mdDoc {
	t.Helper()
	return mdDoc{kitSession(t, SessionConfig{}, extra...).State().Schema}
}

func (m mdDoc) doc(blocks ...*Node) *Node { return m.s.Node("doc", nil, blocks...) }

// inline turns strings into plain text and keeps nodes.
func (m mdDoc) inline(content []any) []*Node {
	var out []*Node
	for _, c := range content {
		switch c := c.(type) {
		case string:
			if c != "" {
				out = append(out, m.s.Text(c))
			}
		case *Node:
			out = append(out, c)
		}
	}
	return out
}

func (m mdDoc) p(content ...any) *Node { return m.s.Node("paragraph", nil, m.inline(content)...) }

func (m mdDoc) h(level int, content ...any) *Node {
	return m.s.Node("heading", Attrs{"level": level}, m.inline(content)...)
}

func (m mdDoc) quote(blocks ...*Node) *Node { return m.s.Node("blockquote", nil, blocks...) }

func (m mdDoc) code(lang any, text string) *Node {
	return m.s.Node("codeBlock", Attrs{"language": lang}, m.inline([]any{text})...)
}

func (m mdDoc) hr() *Node { return m.s.Node("horizontalRule", nil) }

func (m mdDoc) br(marks ...*Mark) *Node { return m.s.Nodes["hardBreak"].Create(nil, nil, marks) }

func (m mdDoc) image(src string, alt, title any) *Node {
	return m.s.Node("image", Attrs{"src": src, "alt": alt, "title": title})
}

func (m mdDoc) item(blocks ...*Node) *Node { return m.s.Node("listItem", nil, blocks...) }

func (m mdDoc) task(checked bool, blocks ...*Node) *Node {
	return m.s.Node("taskItem", Attrs{"checked": checked}, blocks...)
}

func (m mdDoc) ul(items ...*Node) *Node { return m.s.Node("bulletList", nil, items...) }

func (m mdDoc) tasks(items ...*Node) *Node { return m.s.Node("taskList", nil, items...) }

func (m mdDoc) ol(start int, items ...*Node) *Node {
	return m.s.Node("orderedList", Attrs{"start": start}, items...)
}

// marked is text with marks by a letter each: b, i, s, c and l, a link to
// /x.
func (m mdDoc) marked(marks, text string) *Node {
	var set []*Mark
	for _, r := range marks {
		set = m.mark(r).AddToSet(set)
	}
	return m.s.Text(text, set...)
}

func (m mdDoc) mark(r rune) *Mark {
	if r == 'l' {
		return m.s.Mark("link", Attrs{"href": "/x"})
	}
	return m.s.Mark(map[rune]string{'b': "bold", 'i': "italic", 's': "strike", 'c': "code", 'u': "underline"}[r], nil)
}

func (m mdDoc) link(href, text string) *Node {
	return m.s.Text(text, m.s.Mark("link", Attrs{"href": href}))
}

// table is a table of one paragraph a cell, its first row header cells.
func (m mdDoc) table(rows ...[]*Node) *Node {
	var out []*Node
	for i, row := range rows {
		name := "tableCell"
		if i == 0 {
			name = "tableHeader"
		}
		var cells []*Node
		for _, p := range row {
			cells = append(cells, m.s.Node(name, nil, p))
		}
		out = append(out, m.s.Node("tableRow", nil, cells...))
	}
	return m.s.Node("table", nil, out...)
}

// checkMarkdown writes doc, wanting md unless it is "", and reads it back as
// want three times over, each save the same.
func checkMarkdown(t *testing.T, doc, want *Node, md string) {
	t.Helper()
	if err := doc.Check(); err != nil {
		t.Fatalf("invalid document: %v", err)
	}
	saved := WriteMarkdown(doc)
	if md != "" && saved != md {
		t.Errorf("wrote %q\nwant  %q", saved, md)
	}
	for i := range 3 {
		back, err := ParseMarkdown(doc.Type.Schema, saved)
		if err != nil {
			t.Fatalf("read %d of %q: %v", i+1, saved, err)
		}
		if !back.Eq(want) {
			t.Fatalf("read %d of %q\ngot  %s\nwant %s", i+1, saved, DocJSONString(back), DocJSONString(want))
		}
		again := WriteMarkdown(back)
		if again != saved {
			t.Fatalf("save %d of %q wrote %q", i+2, saved, again)
		}
	}
}

func TestMarkdownKeepsDocuments(t *testing.T) {
	m := newMDDoc(t)
	a := func() *Node { return m.item(m.p("a")) }
	b := func() *Node { return m.item(m.p("b")) }
	for _, tc := range []struct {
		name string
		doc  *Node
		md   string
	}{
		// Lists.
		{"adjacent bullet lists", m.doc(m.ul(a()), m.ul(b()), m.ul(a())), "- a\n\n+ b\n\n- a\n"},
		{"adjacent ordered lists", m.doc(m.ol(1, a()), m.ol(5, b(), a()), m.ol(1, b())), "1. a\n\n5) b\n6) a\n\n1. b\n"},
		{"adjacent task lists", m.doc(m.tasks(m.task(true, m.p("a"))), m.tasks(m.task(false, m.p("b")))), "- [x] a\n\n+ [ ] b\n"},
		{"adjacent nested lists", m.doc(m.ul(m.item(m.p("a"), m.ul(b()), m.ul(a())))), "- a\n  - b\n\n  + a\n"},
		{"list kinds side by side", m.doc(m.ul(a()), m.tasks(m.task(false, m.p("b"))), m.ol(1, a())), ""},
		{"empty item before a block", m.doc(m.ul(m.item(m.p("a"), m.ul(b(), m.item(m.p())), m.p("c"))), m.p("d")), "- a\n  - b\n  - <!-- -->\n\n  c\n\nd\n"},
		{"item of a break and a list", m.doc(m.ul(m.item(m.p(m.br()), m.ul(b())))), "- <br>\n\n  - b\n"},
		{"list from zero", m.doc(m.ol(0, a(), b())), "0. a\n1. b\n"},
		{"nested list from three", m.doc(m.ul(m.item(m.p("a"), m.ol(3, b())))), "- a\n\n  3. b\n"},
		{"nested list of an empty item", m.doc(m.ul(m.item(m.p("a"), m.ul(m.item(m.p()))))), ""},
		{"empty items", m.doc(m.ul(m.item(m.p()), b(), m.item(m.p()))), "-\n- b\n-\n"},
		{"item of a heading", m.doc(m.ul(m.item(m.p(), m.h(1, "h")), b())), "-\n  # h\n- b\n"},
		{"item of a quote", m.doc(m.ul(m.item(m.p(), m.quote(m.p("q"))), b())), ""},
		{"item of code", m.doc(m.ul(m.item(m.p(), m.code("go", "a\n\n  b")), b())), ""},
		{"item of a rule", m.doc(m.ul(m.item(m.p(), m.hr()), b())), ""},
		{"item of a list", m.doc(m.ul(m.item(m.p(), m.ul(b())), a())), "-\n  - b\n- a\n"},
		{"item of another list", m.doc(m.ol(4, m.item(m.p(), m.ul(m.item(m.p()), b())), a())), "4. -\n   - b\n5. a\n"},
		{"item of an image", m.doc(m.ul(m.item(m.p(), m.image("a.png", "alt", nil)), b())), ""},
		{"ordered item holding code", m.doc(m.ol(9, m.item(m.p("a"), m.code(nil, "x\n\n    y")), m.item(m.p(), m.code("go", "z")))),
			"9. a\n\n   ```\n   x\n\n       y\n   ```\n10.\n    ```go\n    z\n    ```\n"},
		{"task holding blocks", m.doc(m.tasks(m.task(true, m.p("a"), m.p("more"), m.ul(b()), m.code(nil, "x")), m.task(false, m.p("b")))), ""},
		{"item of two paragraphs", m.doc(m.ul(m.item(m.p("a"), m.p("b")), b())), "- a\n\n  b\n- b\n"},
		{"quotes and code nested", m.doc(m.quote(m.p("a"), m.code("go", "x  \n\n\ty"), m.ul(m.item(m.p("a"), m.quote(m.p("b"), m.p("c")))))), ""},
		{"item like a rule", m.doc(m.ul(b(), m.item(m.p("--")), m.item(m.p("-a")))), "- b\n- \\--\n- -a\n"},
		{"item like a task", m.doc(m.ul(m.item(m.p("[x] a")), m.item(m.p("[ ]")))), "- \\[x] a\n- \\[ ]\n"},

		// Headings.
		{"heading holding a newline", m.doc(m.h(1, "a\nb"), m.h(3, "a\n\nb\n")), "# a&#10;b\n\n### a&#10;&#10;b&#10;\n"},
		{"heading holding a break", m.doc(m.h(1, "a", m.br(), "b"), m.h(3, "a", m.br())), "# a<br>b\n\n### a<br>\n"},
		{"heading ending in hashes", m.doc(m.h(1, "a #"), m.h(2, "##"), m.h(2, "a\t### "), m.h(2, "C#")), "# a \\#\n\n## \\##\n\n## a\t###&#32;\n\n## C#\n"},
		{"heading in white space", m.doc(m.h(1, "  a \t"), m.h(2, " "), m.h(3, "\t")), "# &#32; a &#9;\n\n## &#32;\n\n### &#9;\n"},
		{"heading of block syntax", m.doc(m.h(1, "- a"), m.h(2, "1. a"), m.h(3, "# a")), "# - a\n\n## 1. a\n\n### # a\n"},
		{"empty heading", m.doc(m.h(2), m.p("a")), "##\n\na\n"},

		// White space in paragraphs.
		{"leading spaces", m.doc(m.p("    a"), m.p("\ta"), m.p(" - a")), "&#32;   a\n\n&#9;a\n\n&#32;- a\n"},
		{"trailing spaces", m.doc(m.p("a  "), m.p("a\t"), m.p("b")), "a &#32;\n\na&#9;\n\nb\n"},
		{"spaces around breaks", m.doc(m.p("a  ", m.br(), "  b ", m.br(), " ", m.br(), "c")), ""},
		{"only spaces", m.doc(m.p("   "), m.p("a")), ""},
		{"newlines", m.doc(m.p("a\nb\r\nc\n\nd\n")), ""},
		{"breaks", m.doc(m.p("a", m.br(), m.br(), "b"), m.p(m.br(), "a"), m.p("a", m.br()), m.p(m.br())), "a\\\n\\\nb\n\n\\\na\n\na<br>\n\n<br>\n"},
		{"other spaces", m.doc(m.p("\u00a0a\u3000", m.marked("b", "b"), "\u00a0")), ""},

		// Code.
		{"code language", m.doc(m.code("Objective C", "a"), m.code("a\tb\nc`", "b"), m.code(`\*&copy;`, "c"), m.code("c++", "d")),
			"```Objective&#32;C\na\n```\n\n```a&#9;b&#10;c&#96;\nb\n```\n\n```\\\\*\\&copy;\nc\n```\n\n```c++\nd\n```\n"},
		{"code of lines", m.doc(m.code(nil, "\n a\n\n"), m.code(nil, ""), m.code(nil, "```\n````")), ""},
		{"code spans", m.doc(m.p(m.marked("c", "a`b"), " ", m.marked("c", " x "), "`", m.marked("c", "`"), `\`, m.marked("c", `\`))), ""},

		// Text that reads as Markdown.
		{"text like a heading", m.doc(m.p("# a"), m.p("#"), m.p("#a")), "\\# a\n\n\\#\n\n#a\n"},
		{"text like an item", m.doc(m.p("- a"), m.p("+ a"), m.p("* a"), m.p("-"), m.p("-a")), "\\- a\n\n\\+ a\n\n\\* a\n\n\\-\n\n-a\n"},
		{"text like a numbered item", m.doc(m.p("1. a"), m.p("12) a"), m.p("1."), m.p("1.5 a")), "1\\. a\n\n12\\) a\n\n1\\.\n\n1.5 a\n"},
		{"text like a quote", m.doc(m.p("> a"), m.p(">a"), m.p("a > b")), "\\> a\n\n\\>a\n\na > b\n"},
		{"text like a rule", m.doc(m.p("---"), m.p("***"), m.p("___"), m.p("- - -"), m.p("* * *")), ""},
		{"text like a fence", m.doc(m.p("```"), m.p("~~~ a"), m.p("```go")), ""},
		{"text like an underline", m.doc(m.p("a", m.br(), "==="), m.p("a", m.br(), "---"), m.p("a", m.br(), "-"), m.p("===")), "a\\\n\\===\n\na\\\n\\---\n\na\\\n\\-\n\n===\n"},
		{"text like a table", m.doc(m.p("a | b", m.br(), "--- | ---"), m.p("a", m.br(), ":-"), m.p("| a |", m.br(), "| - |")), ""},
		{"text like a definition", m.doc(m.p("[a]: /b"), m.p("[a]"), m.p("[^1]: note")), "\\[a]: /b\n\n[a]\n\n\\[^1]: note\n"},
		{"text like HTML", m.doc(m.p("<b>a</b> <!-- c --> <?d?>"), m.p("<div>"), m.p("a < b, <3, <- c")),
			"\\<b>a\\</b> \\<!-- c --> \\<?d?>\n\n\\<div>\n\na < b, <3, <- c\n"},
		{"text like marks", m.doc(m.p("*a* **b** _c_ ~~d~~ ~e~ `f`")), ""},
		{"text like links", m.doc(m.p("[a](b) ![c](d) [e][f] [g]")), "\\[a](b) !\\[c](d) [e][f] [g]\n"},
		{"text of lone delimiters", m.doc(m.p("file_name, 5*3, a * b, ~100, it`s, snake_case_name, [draft], ~/a and ~/b")),
			"file_name, 5*3, a * b, ~100, it`s, snake_case_name, [draft], ~/a and ~/b\n"},
		{"text of backslashes", m.doc(m.p(`C:\notes\file \* \\ a\`), m.p(`a\`, m.br(), "b"), m.p(`\`)), ""},
		{"text of character references", m.doc(m.p("&copy; &#35; &#x23; AT&T &nope; a&b;")), "\\&copy; \\&#35; \\&#x23; AT&T &nope; a&b;\n"},
		{"block syntax after a break", m.doc(m.p("a", m.br(), "- b", m.br(), "1. c", m.br(), "# d", m.br(), "> e", m.br(), "```", m.br(), "<div>")), ""},
		{"block syntax before marks", m.doc(m.p("- ", m.marked("b", "a")), m.p("1. ", m.marked("c", "a")), m.p("# ", m.link("/x", "a"))), ""},

		// Addresses with no link.
		{"unlinked addresses", m.doc(m.p("https://example.org/a_b, (HTTP://localhost:80/a) www.example.org ftp://example.org"), m.p("联系 user@example.org，或看https://example.org/a"), m.p("first.last+tag_a@mail.example.org.")),
			"https\\://example.org/a_b, (HTTP\\://localhost:80/a) www\\.example.org ftp\\://example.org\n\n联系 user\\@example.org，或看https\\://example.org/a\n\nfirst.last+tag_a\\@mail.example.org.\n"},
		{"addresses beside marks", m.doc(m.p(m.marked("b", "x.org"), m.marked("c", "a@b.co"), " ", m.link("/x", "a"), "www.example.org")), ""},
		{"ordinary punctuation", m.doc(m.p("Ask @alice.smith at 12:30 about v1.2, name@v1, name@localhost and http://.")),
			"Ask @alice.smith at 12:30 about v1.2, name@v1, name@localhost and http://.\n"},
		{"linked addresses", m.doc(m.p(m.link("https://example.org/a_b", "https://example.org/a_b"), " ", m.link("mailto:a@example.org", "a@example.org"), " ", m.link("/y", "see www.example.org"))),
			"[https://example.org/a_b](https://example.org/a_b) [a@example.org](mailto:a@example.org) [see www.example.org](/y)\n"},

		// Links and images.
		{"destinations", m.doc(m.p(m.link("a b", "1"), m.link("a\tb", "2"), m.link("a(b", "3"), m.link("a(b)", "4"), m.link("a)b(", "5"), m.link("", "6"), m.link("<a>", "7"), m.link(" a ", "8"))),
			"[1](<a b>)[2](<a\tb>)[3](<a(b>)[4](a(b))[5](<a)b(>)[6](<>)[7](<\\<a\\>>)[8](< a >)\n"},
		{"link titles", m.doc(m.p(m.s.Text("a", m.s.Mark("link", Attrs{"href": "/x", "title": "a \"b\"\n\n&copy; \\"})), m.link("/x", "b"))), "[a](/x \"a \\\"b\\\"&#10;&#10;\\&copy; \\\\\")[b](/x)\n"},
		{"destinations of escapes", m.doc(m.p(m.link(`C:\\a\(b\`, "1"), m.link("/?a=1&copy;=2&b", "2"), m.link("a\nb\r\nc", "3"), m.link(`a\ b`, "4"), m.link("/a_b_c*d*", "5"))), ""},
		{"link text", m.doc(m.p(m.link("/x", "a]b"), " ", m.link("/x", "[1]"), " ", m.link("/x", "a\n\nb"), " ", m.link("/x", `a\`), " ", m.link("/x", "![a](b)"))), ""},
		{"adjacent links", m.doc(m.p(m.link("/x", "a"), m.link("/y", "b"), "(c)", m.link("/z", "d"), "[e]")), ""},
		{"mark before a link", m.doc(m.p("a!", m.link("/x", "b"), " ", m.marked("b", "c!"), m.marked("bl", "d"))), ""},
		{"images", m.doc(m.image("a\nb c.png", "a\n\n*b* _c_ ]&copy; `d` https://example.org/a_b", "t\n\n\"u\" \\ \\\" &copy; 'v'"), m.image("a.png", nil, nil), m.image("(.png", "[a](b)", nil)), ""},

		// Marks.
		{"nested marks", m.doc(m.p(m.marked("bi", "a"), m.marked("b", ": b"), " ", m.marked("bi", "a"), m.marked("i", ": b"), " ", m.marked("b", "a "), m.marked("bi", "b"))),
			"***a*: b** ***a**: b* **a *b***\n"},
		{"marks across nodes", m.doc(m.p(m.marked("bi", "a "), m.marked("bil", "b"), m.marked("bi", " c"), m.marked("b", ": d")), m.p(m.marked("bi", "a"), m.br(m.mark('b'), m.mark('i')), m.marked("bi", "b"), m.marked("b", "c"))),
			"***a [b](/x) c*: d**\n\n***a\\\nb*c**\n"},
		{"marks in link text", m.doc(m.p(m.marked("bil", "a"), m.marked("bl", ": b"), m.marked("l", " c"), m.marked("b", "d"))), ""},
		{"marks against words", m.doc(m.p("a", m.marked("b", `"b"`), "c ", m.marked("b", "重要："), "请", m.marked("i", "（注）"), "x", m.marked("s", "~"), "~")), ""},
		{"overlapping marks", m.doc(m.p(m.marked("b", "a"), m.marked("bi", "b"), m.marked("i", "c"))), ""},
		{"marks side by side", m.doc(m.p(m.marked("b", "a"), m.marked("i", "b"), m.marked("s", "c"), m.marked("c", "d"), m.marked("b", "e"))), ""},

		// Tables.
		{"table", m.doc(m.table([]*Node{m.p("a|b"), m.p(m.marked("c", "a|b"))}, []*Node{m.p(`\|`, m.br(), "# b"), m.p()})),
			"| a\\|b | `a\\|b` |\n| --- | --- |\n| \\\\\\|<br># b |  |\n"},
		{"table of white space", m.doc(m.table([]*Node{m.p(" a "), m.p("\n")}, []*Node{m.p(" "), m.p("- b")})), ""},
		{"table of code pipes", m.doc(m.table([]*Node{m.p("a")}, []*Node{m.p(m.marked("c", `a\|b`))})), ""},
		{"table holding code", m.doc(m.table([]*Node{m.p("a")}, []*Node{m.code(nil, "a\n\n b")}), m.p("after")), ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkMarkdown(t, tc.doc, tc.doc, tc.md) })
	}
}

// White space at a mark's edge cannot be in it, as delimiters must touch the
// text they mark, so it reads back beside the mark.
func TestMarkdownMovesSpaceOutOfMarks(t *testing.T) {
	m := newMDDoc(t)
	for _, tc := range []struct {
		name      string
		doc, want *Node
		md        string
	}{
		{"around", m.p("a", m.marked("b", " b "), "c"), m.p("a ", m.marked("b", "b"), " c"), "a **b** c\n"},
		{"at the paragraph's edges", m.p(m.marked("i", " a\t")), m.p(" ", m.marked("i", "a"), "\t"), "&#32;*a*&#9;\n"},
		{"only spaces", m.p("a", m.marked("bl", "  "), "b"), m.p("a  b"), "a  b\n"},
		{"between marks", m.p(m.marked("b", "a "), m.marked("bi", " b"), m.marked("i", " c")), m.p(m.marked("b", "a  "), m.marked("bi", "b"), " ", m.marked("i", "c")), ""},
		{"a break", m.p(m.marked("b", "a"), m.br(m.mark('b')), "b"), m.p(m.marked("b", "a"), m.br(), "b"), "**a**\\\nb\n"},
		{"other spaces", m.p("a", m.marked("b", "\u00a0b\u3000"), "c"), m.p("a\u00a0", m.marked("b", "b"), "\u3000c"), ""},
		{"spaces in code stay", m.p("a", m.marked("c", " b "), "c"), m.p("a", m.marked("c", " b "), "c"), "a`  b  `c\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkMarkdown(t, m.doc(tc.doc), m.doc(tc.want), tc.md) })
	}
}

// A schema with images in text keeps them there, under their marks.
func TestMarkdownKeepsInlineImages(t *testing.T) {
	m := newMDDoc(t, Extension{Name: "inlineImage", Nodes: []NodeSpec{{Name: "inlineImage", Inline: true, Group: "inline", Atom: true,
		Attrs: []AttrSpec{{Name: "src"}, {Name: "alt", HasDefault: true}, {Name: "title", HasDefault: true}}}}})
	image := func(marks string) *Node {
		return m.s.Nodes["inlineImage"].Create(Attrs{"src": "a (b.png", "alt": "[a]\n`b`", "title": `"t"`}, nil, m.marked(marks, "x").Marks)
	}
	doc := m.doc(m.p("a!", image(""), "b"), m.p(m.marked("bi", "a "), image("bil"), m.marked("b", " b")))
	checkMarkdown(t, doc, doc, "a!![\\[a\\]&#10;\\`b\\`](<a (b.png> \"\\\"t\\\"\")b\n\n***a [![\\[a\\]&#10;\\`b\\`](<a (b.png> \"\\\"t\\\"\")](/x)* b**\n")
}

// A copied slice may hold inline content alone, which is written as a
// paragraph's is.
func TestMarkdownWritesCopiedInlineContent(t *testing.T) {
	m := newMDDoc(t)
	doc := m.doc(m.p("a  # b ", m.marked("b", " c "), m.br(), "- d "))
	slice := doc.Slice(2, doc.Content.Size-1, false)
	if !slice.Content.FirstChild().IsInline() {
		t.Fatalf("copied %s", slice.Content)
	}
	const want = "&#32; # b  **c** \\\n\\- d&#32;\n"
	for _, n := range []*Node{m.s.TopNode.Create(nil, slice.Content, nil), m.s.Nodes["paragraph"].Create(nil, slice.Content, nil)} {
		got := WriteMarkdown(n)
		if got != want {
			t.Errorf("wrote %q, want %q", got, want)
		}
		back, err := ParseMarkdown(m.s, got)
		if err != nil {
			t.Fatal(err)
		}
		if back.ChildCount() != 1 || back.TextContent() != slice.Content.TextBetween(0, slice.Content.Size, "", "") {
			t.Errorf("read %s", back)
		}
	}
}

// The reader takes escapes, character references and line endings as
// CommonMark does.
func TestMarkdownReadsCommonMark(t *testing.T) {
	m := newMDDoc(t)
	for _, tc := range []struct {
		md   string
		want []*Node
	}{
		{`&copy; &#169; &#xA9; &amp;copy; \&copy; &nope; &copy &#0; &#12345678;`, []*Node{m.p("© © © &copy; &copy; &nope; &copy \uFFFD &#12345678;")}},
		{`&#1114111; &#1114112; &#x10FFFF; &#x110000; &#xD800; &#9999999;`, []*Node{m.p("\U0010FFFF \uFFFD \U0010FFFF \uFFFD \uFFFD \uFFFD")}},
		{"`&copy; \\*`", []*Node{m.p(m.marked("c", `&copy; \*`))}},
		{`[a](/&copy;\&copy;\(b "&quot;\&quot;\"")`, []*Node{m.p(m.s.Text("a", m.s.Mark("link", Attrs{"href": "/©&copy;(b", "title": `"&quot;"`})))}},
		{"[a][b]\n\n[b]: </c&#32;d> 'e\\'f'", []*Node{m.p(m.s.Text("a", m.s.Mark("link", Attrs{"href": "/c d", "title": "e'f"})))}},
		{"![a *b* `c` &copy;](d\\_e&amp;f '&copy;')", []*Node{m.image("d_e&f", "a b c ©", "©")}},
		{"<https://a.org/?b=1&amp;c=\\_> <a@b.org>", []*Node{m.p(m.link(`https://a.org/?b=1&c=\_`, `https://a.org/?b=1&c=\_`), " ", m.link("mailto:a@b.org", "a@b.org"))}},
		{"```a&amp;b\\* c\r\n&amp;\r\n```\r\n\r\na\r\nb", []*Node{m.code("a&b*", "&amp;"), m.p("a b")}},
		{"a<br>b<BR/>\n\n<br />", []*Node{m.p("a", m.br(), "b", m.br()), m.p(m.br())}},
		{"0. a\n\n>", []*Node{m.ol(0, m.item(m.p("a"))), m.quote(m.p())}},
		{"# a ![b](c.png) d", []*Node{m.h(1, "a "), m.image("c.png", "b", nil), m.h(1, " d")}},
		{"`a\nb`", []*Node{m.p(m.marked("c", "a b"))}},
	} {
		doc, err := ParseMarkdown(m.s, tc.md)
		if err != nil {
			t.Fatalf("%q: %v", tc.md, err)
		}
		if want := m.doc(tc.want...); !doc.Eq(want) {
			t.Errorf("%q\ngot  %s\nwant %s", tc.md, DocJSONString(doc), DocJSONString(want))
		}
		if err := doc.Check(); err != nil {
			t.Errorf("%q: %v", tc.md, err)
		}
	}
}

// Every way three runs of text can hold bold, italic, struck and linked text
// reads back, whatever letters or punctuation meet at their edges and
// whatever order the schema has the marks in.
func TestMarkdownKeepsNestedMarks(t *testing.T) {
	kit := newMDDoc(t)
	spec := kit.s.Spec
	spec.Marks = slices.Clone(spec.Marks)
	slices.Reverse(spec.Marks)
	reversed, err := NewSchema(spec)
	if err != nil {
		t.Fatal(err)
	}
	texts := [][3]string{{"a", "b", "c"}, {"a", "“b”", "c"}, {"(a)", "b", "(c)"}, {"a ", "b", " c"}}
	failed := 0
	for _, m := range []mdDoc{kit, {reversed}} {
		for sets := range 1 << 12 {
			for _, text := range texts {
				for _, around := range []string{"", "x"} {
					content := []any{around}
					for i := range 3 {
						marks := ""
						for j, r := range "bisl" {
							if sets>>(4*i+j)&1 != 0 {
								marks += string(r)
							}
						}
						content = append(content, m.marked(marks, text[i]))
					}
					doc := m.doc(m.p(append(content, around)...))
					saved := WriteMarkdown(doc)
					back, err := ParseMarkdown(m.s, saved)
					if err != nil {
						t.Fatal(err)
					}
					// Spaces may leave the marks they stood at the edge of.
					if unspacedMarks(back) != unspacedMarks(doc) || WriteMarkdown(back) != saved {
						if failed++; failed <= 10 {
							t.Errorf("%q\ngot  %s\nwant %s\nsaved again as %q", saved, back, doc, WriteMarkdown(back))
						}
					}
				}
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d failed", failed)
	}
}

// unspacedMarks is each character of doc with its marks, a space's left out.
func unspacedMarks(doc *Node) string {
	var b strings.Builder
	doc.Descendants(func(n *Node, _ int, _ *Node, _ int) bool {
		for _, r := range n.Text {
			b.WriteRune(r)
			if r != ' ' {
				for _, m := range n.Marks {
					b.WriteString("/" + m.Type.Name)
				}
			}
		}
		return true
	})
	return b.String()
}

// randomInline is a few runs of text made of what Markdown reads as syntax,
// each under some marks. White space stays inside a run, and marks off the
// spaces' runs, as TestMarkdownMovesSpaceOutOfMarks has the rest.
func (m mdDoc) randomInline(r *rand.Rand) []any {
	tokens := []string{"a", "b1", "é", "请", "😀", "€", "“", "。", "*", "**", "_", "__", "~", "~~", "`", "``", "[", "]", "](", "(", ")", "!", "<", "<b>", "</b>", "<!--", ">", "&", "&amp;", "&#42;", "#", "-", "+", "=", "|", ":", ":-", "1.", "2)", "\\", "\\\\", "\\*", ".", "@", "www.", "https://", "ftp://x.y", "a@b.co", "x.org", "/", "\"", "'", "{", "$", "^", "[x]", "]: "}
	spaces := []string{" ", " ", " ", "  ", "\t", "\n", "\u00a0", "\r\n", "\f", "\u2028", "\u200b"}
	var out []any
	for range 1 + r.IntN(4) {
		var b strings.Builder
		for i := range 1 + r.IntN(5) {
			if i > 0 && r.IntN(3) == 0 {
				b.WriteString(spaces[r.IntN(len(spaces))])
			}
			b.WriteString(tokens[r.IntN(len(tokens))])
		}
		text := b.String()
		switch r.IntN(8) {
		case 0:
			out = append(out, m.br())
		case 1:
			out = append(out, spaces[r.IntN(len(spaces))])
		case 2:
			out = append(out, m.marked("c", strings.NewReplacer("\r", " ", "\n", " ").Replace(text)))
		case 3, 4:
			marks := ""
			for _, c := range "bis" {
				if r.IntN(2) == 0 {
					marks += string(c)
				}
			}
			n := m.marked(marks, strings.TrimSpace(text))
			if r.IntN(3) == 0 {
				n = n.Mark(m.s.Mark("link", Attrs{"href": text}).AddToSet(n.Marks))
			}
			out = append(out, n)
		default:
			out = append(out, text)
		}
	}
	return out
}

func (m mdDoc) randomBlock(r *rand.Rand, depth int) *Node {
	kind := r.IntN(12)
	if depth == 0 {
		kind = r.IntN(7)
	}
	blocks := func(first ...*Node) []*Node {
		for range 1 + r.IntN(3) {
			first = append(first, m.randomBlock(r, depth-1))
		}
		return first
	}
	items := func(item func(...*Node) *Node) []*Node {
		var out []*Node
		for range 1 + r.IntN(3) {
			switch r.IntN(4) {
			case 0:
				out = append(out, item(m.p()))
			case 1:
				out = append(out, item(blocks(m.p(m.randomInline(r)...))...))
			case 2:
				// An empty paragraph before one with text is lost.
				if b := m.randomBlock(r, depth-1); b.Type.Name != "paragraph" {
					out = append(out, item(m.p(), b))
					continue
				}
				fallthrough
			default:
				out = append(out, item(m.p(m.randomInline(r)...)))
			}
		}
		return out
	}
	text := func() string {
		var b strings.Builder
		for _, c := range m.randomInline(r) {
			if s, ok := c.(string); ok {
				b.WriteString(s)
			}
		}
		return b.String()
	}
	switch kind {
	case 0:
		return m.h(1+r.IntN(6), m.randomInline(r)...)
	case 1:
		var lang any
		if l := text(); l != "" {
			lang = l
		}
		// goldmark drops the spaces of a blank line of code in an item.
		return m.code(lang, regexp.MustCompile(`(?m)^\s+$`).ReplaceAllString(strings.ReplaceAll(text(), "\r", ""), ""))
	case 2:
		return m.image(text(), nilIfEmpty(text()), nilIfEmpty(text()))
	case 7:
		return m.quote(blocks()...)
	case 8:
		return m.ul(items(m.item)...)
	case 9:
		return m.ol(r.IntN(12), items(m.item)...)
	case 10:
		return m.tasks(items(func(b ...*Node) *Node { return m.task(r.IntN(2) == 0, b...) })...)
	case 11:
		var rows [][]*Node
		for range 1 + r.IntN(3) {
			rows = append(rows, []*Node{m.p(m.randomInline(r)...), m.p(m.randomInline(r)...)})
		}
		return m.table(rows...)
	}
	return m.p(m.randomInline(r)...)
}

// mdSeeds is how many times 2500 random documents are tried: raise it after
// changing the writer.
const mdSeeds = 4

func TestMarkdownKeepsRandomDocuments(t *testing.T) {
	m := newMDDoc(t)
	for seed := range uint64(mdSeeds) {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			m.checkRandomDocuments(t, seed)
		})
	}
}

func (m mdDoc) checkRandomDocuments(t *testing.T, seed uint64) {
	r := rand.New(rand.NewPCG(seed, 5638))
	failed := 0
	for range 2500 {
		doc := m.doc()
		for range 1 + r.IntN(3) {
			doc.Content = doc.Content.Append(FragmentFrom(m.randomBlock(r, 2)))
		}
		saved := WriteMarkdown(doc)
		back, err := ParseMarkdown(m.s, saved)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(saved, "<table>") {
			// HTML has rules of its own.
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
}
