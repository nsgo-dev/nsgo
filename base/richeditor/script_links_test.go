package richeditor

import (
	"encoding/json"
	"html"
	"strings"
	"testing"
)

var scriptLinks = []string{
	"javascript:alert(1)",
	"JaVaScRiPt:alert(1)",
	"java\tscript:alert(1)",
	"java\nscript:alert(1)",
	"javascript\r\n:alert(1)",
	"\x01\x1f javascript:alert(1)",
	"\u3000java\u200bscript:alert(1)",
	"VBScript:msgbox(1)",
	"data:text/html,<script>alert(1)</script>",
	"DATA:text/html;base64,PHNjcmlwdD4=",
}

var keptLinks = []string{
	"",
	"https://x.dev/?u=javascript:alert(1)",
	"mailto:a@b.co",
	"/javascript",
	"#data:x",
	"myapp:open/1",
	"javascript-notes:7",
	"database:users",
}

// linkedJSON is a paragraph of a bold link, in a quote.
func linkedJSON(t *testing.T, href string) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"type": "blockquote", "content": []any{map[string]any{"type": "paragraph", "content": []any{
		map[string]any{"type": "text", "text": "hi", "marks": []any{map[string]any{"type": "bold"}, map[string]any{"type": "link", "attrs": map[string]any{"href": href}}}},
		map[string]any{"type": "text", "text": " there", "marks": []any{map[string]any{"type": "bold"}}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// hrefs are the addresses of the links in the document.
func hrefs(n *Node) []string {
	var out []string
	for _, m := range n.Marks {
		if m.Type.Name == "link" {
			href, _ := m.Attrs["href"].(string)
			out = append(out, href)
		}
	}
	for _, c := range n.Content.Content {
		out = append(out, hrefs(c)...)
	}
	return out
}

// TestHTMLLeavesScriptLinksOut reads and writes HTML, pasted, copied and
// whole, with links whose address is a script or data.
func TestHTMLLeavesScriptLinksOut(t *testing.T) {
	const plain = "<blockquote><p><strong>hi there</strong></p></blockquote>"
	check := func(way, href string, s *Session, kept bool) {
		t.Helper()
		links := hrefs(s.State().Doc)
		// A quote pasted last has the empty paragraph kept after it.
		if got := strings.TrimSpace(s.Text()); got != "hi there" {
			t.Errorf("%s %q: the text is %q", way, href, got)
		}
		if kept && (len(links) != 1 || links[0] != href) {
			t.Errorf("%s %q: links %q", way, href, links)
		}
		if !kept && (len(links) != 0 || strings.TrimSuffix(s.HTML(), "<p></p>") != plain) {
			t.Errorf("%s %q: links %q in %s", way, href, links, s.HTML())
		}
	}
	for kept, list := range map[bool][]string{false: scriptLinks, true: keptLinks} {
		for _, href := range list {
			source := `<blockquote><p><b><a href="` + html.EscapeString(href) + `">hi</a> there</b></p></blockquote>`
			check("reading", href, kitSession(t, SessionConfig{HTML: source}), kept)

			s := kitSession(t, SessionConfig{})
			s.Paste("hi there", source)
			check("pasting HTML", href, s, kept)

			held := `{"content":[` + linkedJSON(t, href) + `]}`
			s = kitSession(t, SessionConfig{})
			s.Paste("hi there", "<p "+sliceAttr+`="`+html.EscapeString(held)+`">not the slice</p>`)
			check("pasting a slice", href, s, kept)

			// The app's own document may hold any link.
			s = kitSession(t, SessionConfig{JSON: `{"type":"doc","content":[` + linkedJSON(t, href) + `]}`})
			if links := hrefs(s.State().Doc); len(links) != 1 {
				t.Fatalf("the document of %q holds links %q", href, links)
			}
			if got := s.HTML(); strings.Contains(got, "<a ") != kept || strings.Count(got, "</a>") != strings.Count(got, "<a ") {
				t.Errorf("writing %q: %s", href, got)
			}
			s.Dispatch(s.State().Tr().SetSelection(NewAllSelection(s.State().Doc)))
			_, copied := s.Copy()
			if got := strings.Contains(copied, `"href"`) && strings.Contains(copied, "<a "); got != kept {
				t.Errorf("copying %q: %s", href, copied)
			}
			if !kept && (strings.Contains(copied, "href") || strings.Contains(strings.ToLower(copied), "script:") || strings.Contains(strings.ToLower(copied), "data:")) {
				t.Errorf("copying %q left it in %s", href, copied)
			}
		}
	}
}

// TestHTMLKeepsDataImages keeps an image whose source is a data URL.
func TestHTMLKeepsDataImages(t *testing.T) {
	const img = `<img src="data:image/png;base64,AAAA" alt="dot">`
	s := kitSession(t, SessionConfig{HTML: img})
	if got := s.HTML(); !strings.Contains(got, img) {
		t.Fatalf("wrote %q", got)
	}
}

// scriptHrefs are how Markdown and a fold's HTML may spell a script's link.
var scriptHrefs = []string{"javascript:alert(1)", "JAVASCRIPT:x", "java&#115;cript:x", "java&#x73;cript:x", "javascript&colon;x", "java&Tab;script:x", "java&NewLine;script:x", "&#1;javascript:x", "vbscript:x", "data:text/html,x"}

// TestFormatsLeaveScriptLinksOut reads links from Markdown and from the HTML
// folds are in, and writes them to it.
func TestFormatsLeaveScriptLinksOut(t *testing.T) {
	for _, href := range scriptHrefs {
		for name, md := range map[string]string{
			"a link":                  "[x](" + href + ")\n",
			"a link in brackets":      "[x](<" + href + "> \"t\")\n",
			"a reference":             "[x][r]\n\n[r]: " + href + "\n",
			"a table":                 "| [x](" + href + ") |\n| --- |\n",
			"a fold's summary":        "<details>\n<summary><a href=\"" + href + "\">x</a></summary>\n\nb\n\n</details>\n",
			"a fold's HTML":           `<details><summary>a</summary><p><a href="` + href + `">x</a></p></details>` + "\n",
			"a fold's Markdown":       "<details>\n<summary>a</summary>\n\n[x](" + href + ")\n\n</details>\n",
			"a fold in a fold":        "<details>\n<summary>a</summary>\n\n<details>\n<summary><a href='" + href + "'>x</a></summary>\n\n</details>\n\n</details>\n",
			"HTML after a fold's end": "<details>\n<summary>a</summary>\n\nb\n\n</details><a href=\"" + href + "\">x</a>\n",
		} {
			s := foldSession(t, "<p>‸</p>")
			doc, err := ParseMarkdown(s.State().Schema, md)
			if err != nil {
				t.Fatal(err)
			}
			if links := hrefs(doc); len(links) != 0 || !strings.Contains(doc.TextContent(), "x") {
				t.Errorf("%s %q reads as %s with links %q", name, href, doc, links)
			}
			s.Paste(md, "")
			if links := hrefs(s.State().Doc); len(links) != 0 {
				t.Errorf("%s %q pastes with links %q", name, href, links)
			}
		}
	}
	// An autolink's text is its address.
	s := foldSession(t, "<p>‸</p>")
	doc, err := ParseMarkdown(s.State().Schema, "<javascript:alert(1)>\n")
	if err != nil || len(hrefs(doc)) != 0 || doc.TextContent() != "javascript:alert(1)" {
		t.Fatalf("an autolink reads as %s (%v)", doc, err)
	}

	link := func(href, text string) any {
		return map[string]any{"type": "text", "text": text, "marks": []any{map[string]any{"type": "link", "attrs": map[string]any{"href": href, "title": "t"}}}}
	}
	node := func(name string, kids ...any) any { return map[string]any{"type": name, "content": kids} }
	for _, tc := range []struct {
		href string
		kept bool
	}{{"java\tscript:x", false}, {"DATA:x", false}, {"myapp:x", true}, {"java&#115;cript:x", true}} {
		data, err := json.Marshal(node("doc", node("details", node("detailsSummary", link(tc.href, "one")), node("detailsContent", node("paragraph", link(tc.href, "two"))))))
		if err != nil {
			t.Fatal(err)
		}
		s, err := NewSession(SessionConfig{Extensions: append(StarterKit(StarterOptions{}), Details()), JSON: string(data)})
		if err != nil {
			t.Fatal(err)
		}
		s.Dispatch(s.State().Tr().SetSelection(NewAllSelection(s.State().Doc)))
		_, copied := s.Copy()
		want := 0
		if tc.kept {
			want = 2
		}
		for name, out := range map[string]string{"HTML": s.HTML(), "the clipboard": copied, "Markdown": s.Markdown()} {
			if n := strings.Count(out, "one") + strings.Count(out, "two"); n < 2 {
				t.Errorf("%q lost its text in %s: %s", tc.href, name, out)
			}
			var back *Node
			if name == "Markdown" {
				back, err = ParseMarkdown(s.State().Schema, out)
			} else {
				back, err = ParseHTML(s.State().Schema, out)
			}
			if err != nil {
				t.Fatal(err)
			}
			links := hrefs(back)
			if len(links) != want || want > 0 && links[0] != tc.href {
				t.Errorf("%q in %s: read back links %q from %s", tc.href, name, links, out)
			}
			if !tc.kept && (strings.Contains(out, "href") || strings.Contains(out, "](")) {
				t.Errorf("%q left in %s: %s", tc.href, name, out)
			}
		}
	}
}
