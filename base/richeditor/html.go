package richeditor

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	nethtml "golang.org/x/net/html"
)

// WriteHTML writes a node as Tiptap's HTML.
func WriteHTML(n *Node) string {
	var b strings.Builder
	if n.Content != nil {
		b.Grow(n.Content.Size*2 + 64)
	}
	writeHTMLNode(&b, n)
	return b.String()
}

// writeHTMLEscaped writes html.EscapeString(s) directly to b without allocating
// an intermediate string copy.
func writeHTMLEscaped(b *strings.Builder, s string) {
	start := 0
	for i := range len(s) {
		var esc string
		switch s[i] {
		case '&':
			esc = "&amp;"
		case '\'':
			esc = "&#39;"
		case '<':
			esc = "&lt;"
		case '>':
			esc = "&gt;"
		case '"':
			esc = "&#34;"
		default:
			continue
		}
		if start < i {
			b.WriteString(s[start:i])
		}
		b.WriteString(esc)
		start = i + 1
	}
	if start < len(s) {
		b.WriteString(s[start:])
	}
}

var htmlTags = map[string]string{"paragraph": "p", "blockquote": "blockquote", "bulletList": "ul", "orderedList": "ol", "listItem": "li",
	"tableRow": "tr", "tableCell": "td", "tableHeader": "th", "taskList": "ul"}

var htmlMarks = map[string]string{"bold": "strong", "italic": "em", "strike": "s", "code": "code", "underline": "u", "highlight": "mark", "subscript": "sub", "superscript": "sup"}

// writeHTMLInline writes inline content, escape its text.
func writeHTMLInline(b *strings.Builder, n *Node, escape func(string) string) {
	var marks []*Mark
	if len(n.Marks) > 0 {
		marks = withoutScriptLinks(n.Marks)
	}
	for _, m := range marks {
		if m.Type.Name == "link" {
			href, _ := m.Attrs["href"].(string)
			b.WriteString(`<a href="`)
			writeHTMLEscaped(b, href)
			b.WriteByte('"')
			if title, _ := m.Attrs["title"].(string); title != "" {
				b.WriteString(` title="`)
				writeHTMLEscaped(b, title)
				b.WriteByte('"')
			}
			b.WriteByte('>')
		} else if tag := htmlMarks[m.Type.Name]; tag != "" {
			b.WriteByte('<')
			b.WriteString(tag)
			b.WriteByte('>')
		}
	}
	switch {
	case n.IsText():
		if escape == nil {
			writeHTMLEscaped(b, n.Text)
		} else {
			b.WriteString(escape(n.Text))
		}
	case n.Type.Name == "hardBreak":
		b.WriteString("<br>")
	case n.Type.Name == "inlineImage":
		b.WriteString(`<img src="`)
		writeHTMLEscaped(b, n.AttrStr("src"))
		b.WriteString(`" alt="`)
		writeHTMLEscaped(b, n.AttrStr("alt"))
		b.WriteByte('"')
		if title := n.AttrStr("title"); title != "" {
			b.WriteString(` title="`)
			writeHTMLEscaped(b, title)
			b.WriteByte('"')
		}
		b.WriteByte('>')
	case n.Type.Spec.LeafText != nil:
		b.WriteString(`<span data-type="`)
		b.WriteString(n.Type.Name)
		b.WriteString(`" data-id="`)
		writeHTMLEscaped(b, n.AttrStr("id"))
		b.WriteByte('"')
		if label := n.AttrStr("label"); label != "" {
			b.WriteString(` data-label="`)
			writeHTMLEscaped(b, label)
			b.WriteByte('"')
		}
		b.WriteByte('>')
		writeHTMLEscaped(b, n.Type.Spec.LeafText(n))
		b.WriteString("</span>")
	}
	for _, m := range slices.Backward(marks) {

		if m.Type.Name == "link" {
			b.WriteString("</a>")
		} else if tag := htmlMarks[m.Type.Name]; tag != "" {
			b.WriteString("</")
			b.WriteString(tag)
			b.WriteByte('>')
		}
	}
}

func writeHTMLNode(b *strings.Builder, n *Node) {
	if n.IsText() || n.IsInline() {
		writeHTMLInline(b, n, nil)
		return
	}
	kids := func() {
		for _, c := range n.Content.Content {
			writeHTMLNode(b, c)
		}
	}
	switch n.Type.Name {
	case "heading":
		lvl := max(int(n.AttrNum("level")), 1)
		var buf [12]byte
		num := strconv.AppendInt(buf[:0], int64(lvl), 10)
		b.WriteString("<h")
		b.Write(num)
		b.WriteByte('>')
		kids()
		b.WriteString("</h")
		b.Write(num)
		b.WriteByte('>')
	case "codeBlock":
		b.WriteString("<pre><code>")
		writeHTMLEscaped(b, n.TextContent())
		b.WriteString("</code></pre>")
	case "horizontalRule":
		b.WriteString("<hr>")
	case "image":
		b.WriteString(`<img src="`)
		writeHTMLEscaped(b, n.AttrStr("src"))
		b.WriteString(`" alt="`)
		writeHTMLEscaped(b, n.AttrStr("alt"))
		b.WriteString(`">`)
	case "taskItem":
		b.WriteString(`<li data-type="taskItem" data-checked="`)
		if checked, ok := n.Attrs["checked"].(bool); ok {
			if checked {
				b.WriteString("true")
			} else {
				b.WriteString("false")
			}
		} else {
			fmt.Fprintf(b, "%v", n.Attrs["checked"])
		}
		b.WriteString(`">`)
		kids()
		b.WriteString("</li>")
	case "details":
		writeHTMLDetails(b, n)
	case "table":
		b.WriteString("<table><tbody>")
		kids()
		b.WriteString("</tbody></table>")
	default:
		if n.Type == n.Type.Schema.TopNode {
			kids()
			return
		}
		tag := htmlTags[n.Type.Name]
		if tag == "" {
			tag = "div"
		}
		b.WriteByte('<')
		b.WriteString(tag)
		if isCellType(n.Type) {
			var numBuf [24]byte
			if c := colspan(n); c > 1 {
				b.WriteString(` colspan="`)
				b.Write(strconv.AppendInt(numBuf[:0], int64(c), 10))
				b.WriteByte('"')
			}
			if r := rowspan(n); r > 1 {
				b.WriteString(` rowspan="`)
				b.Write(strconv.AppendInt(numBuf[:0], int64(r), 10))
				b.WriteByte('"')
			}
			if w := colwidth(n); w != nil {
				b.WriteString(` data-colwidth="`)
				for i, v := range w {
					if i > 0 {
						b.WriteByte(',')
					}
					b.Write(strconv.AppendFloat(numBuf[:0], v, 'f', -1, 64))
				}
				b.WriteByte('"')
			}
		}
		if n.Type.Name == "taskList" {
			b.WriteString(` data-type="taskList"`)
		}
		b.WriteByte('>')
		kids()
		b.WriteString("</")
		b.WriteString(tag)
		b.WriteByte('>')
	}
}

// ParseHTML reads HTML into a document of the starter's names, what the
// schema does not have dropped to its text.
func ParseHTML(s *Schema, source string) (*Node, error) {
	root, err := nethtml.Parse(strings.NewReader(source))
	if err != nil {
		return nil, err
	}
	h := &htmlReader{s: s}
	blocks := h.blocks(root, nil)
	if len(blocks) == 0 {
		return s.TopNode.CreateAndFill(nil, nil, nil), nil
	}
	doc := s.TopNode.CreateAndFill(nil, FragmentFrom(blocks...), nil)
	if doc == nil {
		return nil, fmt.Errorf("richeditor: the HTML does not fit the schema")
	}
	return doc, nil
}

type htmlReader struct {
	s *Schema
	// escaped says the source went through escapeReferences.
	escaped bool
}

func (h *htmlReader) text(s string) string {
	if h.escaped {
		return unescapeReferences(s)
	}
	return s
}

func attrOf(n *nethtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func (h *htmlReader) make(name string, attrs Attrs, kids ...*Node) *Node {
	t := h.s.Nodes[name]
	if t == nil {
		return nil
	}
	return t.Create(attrs, FragmentFrom(kids...), nil)
}

func isInlineTag(tag string) bool {
	switch tag {
	case "a", "b", "strong", "i", "em", "u", "s", "del", "strike", "code", "mark", "sub", "sup", "span", "br", "font", "abbr", "small", "label":
		return true
	}
	return false
}

func (h *htmlReader) blocks(n *nethtml.Node, marks []*Mark) []*Node {
	var out []*Node
	var run []*Node
	flush := func() {
		if len(run) > 0 {
			blank := true
			for _, r := range run {
				if !r.IsText() || strings.TrimSpace(r.Text) != "" {
					blank = false
				}
			}
			if !blank {
				out = append(out, h.make("paragraph", nil, run...))
			}
			run = nil
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == nethtml.TextNode || c.Type == nethtml.ElementNode && isInlineTag(c.Data) {
			run = h.appendInlineOf(run, c, marks)
			continue
		}
		if c.Type != nethtml.ElementNode {
			continue
		}
		flush()
		out = h.appendBlock(out, c, marks)
	}
	flush()
	kept := 0
	for _, node := range out {
		if node != nil {
			out[kept] = node
			kept++
		}
	}
	return out[:kept]
}

func (h *htmlReader) appendBlock(out []*Node, n *nethtml.Node, marks []*Mark) []*Node {
	switch n.Data {
	case "p":
		return append(out, h.make("paragraph", nil, h.appendInline(nil, n, marks)...))
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return append(out, h.make("heading", Attrs{"level": int(n.Data[1] - '0')}, h.appendInline(nil, n, marks)...))
	case "blockquote":
		return append(out, h.make("blockquote", nil, h.blocks(n, marks)...))
	case "pre":
		text := h.text(textOf(n))
		var kids []*Node
		if text != "" {
			kids = []*Node{h.s.Text(strings.TrimSuffix(text, "\n"))}
		}
		return append(out, h.make("codeBlock", nil, kids...))
	case "details":
		if h.s.Nodes["details"] != nil {
			return append(out, h.details(n, marks))
		}
	case "hr":
		return append(out, h.make("horizontalRule", nil))
	case "img":
		return append(out, h.make("image", Attrs{"src": attrOf(n, "src"), "alt": attrOf(n, "alt")}))
	case "ul", "ol":
		name := "bulletList"
		item := "listItem"
		if n.Data == "ol" {
			name = "orderedList"
		}
		if attrOf(n, "data-type") == "taskList" {
			name, item = "taskList", "taskItem"
		}
		var items []*Node
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != nethtml.ElementNode || c.Data != "li" {
				continue
			}
			kids := h.blocks(c, marks)
			if len(kids) == 0 || kids[0].Type.Name != "paragraph" {
				kids = append([]*Node{h.make("paragraph", nil)}, kids...)
			}
			var attrs Attrs
			if item == "taskItem" {
				attrs = Attrs{"checked": attrOf(c, "data-checked") == "true"}
			}
			items = append(items, h.make(item, attrs, kids...))
		}
		return append(out, h.make(name, nil, items...))
	case "table":
		var rows []*Node
		var walk func(p *nethtml.Node)
		walk = func(p *nethtml.Node) {
			for c := p.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != nethtml.ElementNode {
					continue
				}
				if c.Data != "tr" {
					walk(c)
					continue
				}
				var cells []*Node
				for d := c.FirstChild; d != nil; d = d.NextSibling {
					if d.Type != nethtml.ElementNode || d.Data != "td" && d.Data != "th" {
						continue
					}
					name := "tableCell"
					if d.Data == "th" {
						name = "tableHeader"
					}
					var attrs Attrs
					if v, err := strconv.Atoi(strings.TrimSpace(attrOf(d, "colspan"))); (err == nil || errors.Is(err, strconv.ErrRange)) && v > 1 {
						attrs = Attrs{"colspan": min(v, maxTableSpan)}
					}
					if v, err := strconv.Atoi(strings.TrimSpace(attrOf(d, "rowspan"))); (err == nil || errors.Is(err, strconv.ErrRange)) && v > 1 {
						if attrs == nil {
							attrs = Attrs{}
						}
						attrs["rowspan"] = min(v, maxTableSpan)
					}
					if w := attrOf(d, "data-colwidth"); w != "" {
						var widths []any
						for p := range strings.SplitSeq(w, ",") {
							f, _ := strconv.ParseFloat(p, 64)
							widths = append(widths, f)
						}
						if attrs == nil {
							attrs = Attrs{}
						}
						attrs["colwidth"] = widths
					}
					kids := h.blocks(d, marks)
					if len(kids) == 0 {
						kids = []*Node{h.make("paragraph", nil)}
					}
					cells = append(cells, h.make(name, attrs, kids...))
				}
				rows = append(rows, h.make("tableRow", nil, cells...))
			}
		}
		walk(n)
		return append(out, h.make("table", nil, rows...))
	}
	return append(out, h.blocks(n, marks)...)
}

func writeTextOf(b *strings.Builder, n *nethtml.Node) {
	if n.Type == nethtml.TextNode {
		b.WriteString(n.Data)
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		writeTextOf(b, c)
	}
}

func textOf(n *nethtml.Node) string {
	if n.Type == nethtml.TextNode {
		return n.Data
	}
	if n.FirstChild != nil && n.FirstChild.NextSibling == nil && n.FirstChild.Type == nethtml.TextNode {
		return n.FirstChild.Data
	}
	var b strings.Builder
	writeTextOf(&b, n)
	return b.String()
}

func (h *htmlReader) inline(n *nethtml.Node, marks []*Mark) []*Node {
	return h.appendInline(nil, n, marks)
}

func (h *htmlReader) appendInline(out []*Node, n *nethtml.Node, marks []*Mark) []*Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = h.appendInlineOf(out, c, marks)
	}
	return out
}

// collapseHTMLWhitespace collapses runs of Unicode whitespace to single spaces
// matching strings.Join(strings.Fields(s), " ") while preserving a single
// leading/trailing space when s begins/ends with ' ' or '\n' and contains
// non-whitespace text. Returns s unchanged with zero allocations when already
// normalized.
func collapseHTMLWhitespace(s string) string {
	if s == "" {
		return ""
	}
	// Fast check: pure ASCII with no control whitespace and no consecutive spaces.
	normalized := true
	hasNonSpace := false
	prevSpace := false
	for i := range len(s) {
		c := s[i]
		if c >= utf8.RuneSelf {
			normalized = false
			break
		}
		if c == ' ' {
			if prevSpace {
				normalized = false
				break
			}
			prevSpace = true
		} else if c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' {
			normalized = false
			break
		} else {
			hasNonSpace = true
			prevSpace = false
		}
	}
	if normalized {
		if !hasNonSpace {
			return ""
		}
		return s
	}
	// Single-pass builder matching strings.Join(strings.Fields(s), " ") plus
	// leading/trailing ' ' when s starts/ends with ' ' or '\n'.
	var b strings.Builder
	b.Grow(len(s))
	leadSpace := s[0] == ' ' || s[0] == '\n'
	trailSpace := s[len(s)-1] == ' ' || s[len(s)-1] == '\n'
	inWord := false
	needSpace := false
	hasWord := false
	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) {
			if inWord {
				inWord = false
				needSpace = true
			}
		} else {
			if !hasWord {
				if leadSpace {
					b.WriteByte(' ')
				}
				hasWord = true
			} else if needSpace {
				b.WriteByte(' ')
				needSpace = false
			}
			b.WriteString(s[i : i+sz])
			inWord = true
		}
		i += sz
	}
	if !hasWord {
		return ""
	}
	if trailSpace {
		b.WriteByte(' ')
	}
	return b.String()
}

func (h *htmlReader) appendInlineOf(out []*Node, n *nethtml.Node, marks []*Mark) []*Node {
	if n.Type == nethtml.TextNode {
		text := collapseHTMLWhitespace(n.Data)
		if text == "" {
			return out
		}
		return append(out, h.s.Text(h.text(text), marks...))
	}
	if n.Type != nethtml.ElementNode {
		return out
	}
	name := ""
	var attrs Attrs
	switch n.Data {
	case "b", "strong":
		name = "bold"
	case "i", "em":
		name = "italic"
	case "s", "del", "strike":
		name = "strike"
	case "u":
		name = "underline"
	case "code":
		name = "code"
	case "mark":
		name = "highlight"
	case "sub":
		name = "subscript"
	case "sup":
		name = "superscript"
	case "a":
		name, attrs = "link", linkAttrs(h.s, attrOf(n, "href"), attrOf(n, "title"))
	case "span":
		// A mention, as WriteHTML and Tiptap write it.
		if t := h.s.Nodes[attrOf(n, "data-type")]; t != nil && t.Spec.LeafText != nil && attrOf(n, "data-id") != "" {
			attrs := Attrs{"id": attrOf(n, "data-id")}
			if label := attrOf(n, "data-label"); label != "" {
				attrs["label"] = label
			}
			return append(out, t.Create(attrs, nil, marks))
		}
	case "br":
		if t := h.s.Nodes["hardBreak"]; t != nil {
			return append(out, t.Create(nil, nil, marks))
		}
		return out
	case "img":
		if t := h.s.Nodes["inlineImage"]; t != nil {
			return append(out, t.Create(Attrs{"src": attrOf(n, "src"), "alt": nilIfEmpty(attrOf(n, "alt")), "title": nilIfEmpty(attrOf(n, "title"))}, nil, marks))
		}
		return out
	}
	if t := h.s.Marks[name]; t != nil {
		marks = addReadMark(t, attrs, marks)
	}
	return h.appendInline(out, n, marks)
}
