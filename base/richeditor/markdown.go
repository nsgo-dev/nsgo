package richeditor

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// markdownParser is GFM's, with the email addresses GFM links: goldmark's own
// take asterisks and backticks for part of one.
var markdownParser = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.TaskList,
	extension.NewLinkify(extension.WithLinkifyEmailRegexp(regexp.MustCompile(`^[a-zA-Z0-9.+_-]+@[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]*[a-zA-Z0-9])+`)))))

// ParseMarkdown reads CommonMark and GFM into a document of the starter's
// names, keeping what the schema has: task items as taskItem, pipe tables as
// tables, the first row header cells.
func ParseMarkdown(s *Schema, source string) (*Node, error) {
	src := []byte(lineEndings.Replace(source))
	root := markdownParser.Parser().Parse(text.NewReader(src))
	m := &mdReader{s: s, src: src}
	nodes := m.blocks(root)
	if m.err != nil {
		return nil, m.err
	}
	if len(nodes) == 0 {
		return s.TopNode.CreateAndFill(nil, nil, nil), nil
	}
	doc := s.TopNode.CreateAndFill(nil, FragmentFrom(nodes...), nil)
	if doc == nil {
		return nil, fmt.Errorf("richeditor: the Markdown does not fit the schema")
	}
	return doc, nil
}

var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// htmlBreak is the one HTML tag read inline: a hard break where Markdown has
// no other, in headings, table cells and at a paragraph's end.
var htmlBreak = regexp.MustCompile(`(?i)^<br\s*/?>$`)

// unescapeMarkdown reads the backslash escapes and character references of
// text, destinations, titles and info strings.
func unescapeMarkdown(raw []byte) string { return decodeMarkdown(raw, true) }

func decodeMarkdown(raw []byte, escapes bool) string {
	if bytes.IndexByte(raw, '&') < 0 && (!escapes || bytes.IndexByte(raw, '\\') < 0) {
		return string(raw)
	}
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); {
		switch {
		case raw[i] == '\\' && escapes && i+1 < len(raw) && util.IsPunct(raw[i+1]):
			b.WriteByte(raw[i+1])
			i += 2
			continue
		case raw[i] == '&':
			if text, n := characterReference(raw[i:]); n > 0 {
				b.WriteString(text)
				i += n
				continue
			}
		}
		b.WriteByte(raw[i])
		i++
	}
	return b.String()
}

// maxReference is the length of the longest character reference,
// &CounterClockwiseContourIntegral;.
const maxReference = 33

// characterReference is the text of the character reference raw starts with
// and its length, 0 for none.
func characterReference(raw []byte) (string, int) {
	end := bytes.IndexByte(raw[:min(len(raw), maxReference)], ';')
	if end < 2 {
		return "", 0
	}
	name := string(raw[1:end])
	if name[0] != '#' {
		if e, ok := util.LookUpHTML5EntityByName(name); ok {
			return string(e.Characters), end + 1
		}
		return "", 0
	}
	digits, base, most := name[1:], 10, 7
	if hex := strings.TrimLeft(digits, "xX"); len(hex) == len(digits)-1 {
		digits, base, most = hex, 16, 6
	}
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil || len(digits) > most {
		return "", 0
	}
	if n != 0 && n <= utf8.MaxRune {
		if r := rune(n); utf8.ValidRune(r) {
			return string(r), end + 1
		}
	}
	return string(utf8.RuneError), end + 1
}

type mdReader struct {
	s   *Schema
	src []byte
	err error
	// closings are where the folds HTML blocks start with close.
	closings map[*ast.HTMLBlock]foldClosing
}

func (m *mdReader) block(name string, attrs Attrs, kids ...*Node) *Node {
	t := m.s.Nodes[name]
	if t == nil {
		return nil
	}
	return t.Create(attrs, FragmentFrom(kids...), nil)
}

func (m *mdReader) filledBlock(name string, attrs Attrs, kids ...*Node) *Node {
	t := m.s.Nodes[name]
	if t == nil {
		return nil
	}
	frag := FragmentFrom(kids...)
	if t.ValidContent(frag) {
		return t.Create(attrs, frag, nil)
	}
	node := t.CreateAndFill(attrs, frag, nil)
	if node == nil {
		if m.err == nil {
			m.err = fmt.Errorf("richeditor: invalid content for node %s", name)
		}
		return nil
	}
	return node
}

func (m *mdReader) blocks(parent ast.Node) []*Node { return m.siblings(parent.FirstChild(), nil) }

// siblings reads the blocks from first to before end, nil for all.
func (m *mdReader) siblings(first, end ast.Node) []*Node {
	var out []*Node
	for c := first; c != end; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Paragraph, *ast.TextBlock:
			out = append(out, m.splitBlocks("paragraph", nil, m.inline(c, nil))...)
		case *ast.Heading:
			out = append(out, m.splitBlocks("heading", Attrs{"level": n.Level}, m.inline(c, nil))...)
		case *ast.Blockquote:
			out = append(out, m.filledBlock("blockquote", nil, m.blocks(c)...))
		case *ast.FencedCodeBlock:
			var attrs Attrs
			if lang := n.Language(m.src); len(lang) > 0 {
				attrs = Attrs{"language": unescapeMarkdown(lang)}
			}
			out = append(out, m.code(c, attrs))
		case *ast.CodeBlock:
			out = append(out, m.code(c, nil))
		case *ast.ThematicBreak:
			out = append(out, m.block("horizontalRule", nil))
		case *ast.HTMLBlock:
			if fold, last := m.details(n, end); fold != nil {
				out, c = append(out, fold...), last
				continue
			}
			source := m.htmlSource(n)
			html := strings.TrimSpace(source)
			if br := m.hardBreak(nil); br != nil && htmlBreak.MatchString(html) {
				out = append(out, m.block("paragraph", nil, br))
			} else if strings.HasPrefix(html, "<table") {
				if doc, err := ParseHTML(m.s, source); err == nil {
					out = append(out, doc.Content.Content...)
				}
			}
		case *ast.List:
			out = append(out, m.list(n)...)
		case *east.Table:
			out = append(out, m.table(n))
		}
	}
	var kept []*Node
	for _, n := range out {
		if n != nil {
			kept = append(kept, n)
		}
	}
	return kept
}

// splitBlocks makes a textblock of inline content, a block among it, such
// as the starter's images, breaking it.
func (m *mdReader) splitBlocks(name string, attrs Attrs, inline []*Node) []*Node {
	var out, run []*Node
	flush := func() {
		if len(run) > 0 {
			out = append(out, m.block(name, attrs, run...))
			run = nil
		}
	}
	for _, n := range inline {
		if n.IsBlock() {
			flush()
			out = append(out, n)
		} else {
			run = append(run, n)
		}
	}
	flush()
	if len(out) == 0 {
		out = []*Node{m.block(name, attrs)}
	}
	return out
}

func (m *mdReader) code(n ast.Node, attrs Attrs) *Node {
	var b bytes.Buffer
	for i := range n.Lines().Len() {
		l := n.Lines().At(i)
		b.Write(l.Value(m.src))
	}
	body := strings.TrimSuffix(b.String(), "\n")
	var kids []*Node
	if body != "" {
		kids = []*Node{m.s.Text(body)}
	}
	return m.block("codeBlock", attrs, kids...)
}

// isTaskItem says a list item starts with a check box.
func isTaskItem(item ast.Node) (checked, ok bool) {
	first := item.FirstChild()
	if first == nil {
		return false, false
	}
	if box, is := first.FirstChild().(*east.TaskCheckBox); is {
		return box.IsChecked, true
	}
	return false, false
}

// list is a run of a list's items, a run of task items splitting off as a
// task list.
func (m *mdReader) list(l *ast.List) []*Node {
	var out []*Node
	var run []*Node
	task := false
	flush := func() {
		if len(run) == 0 {
			return
		}
		switch {
		case task:
			out = append(out, m.block("taskList", nil, run...))
		case l.IsOrdered():
			var attrs Attrs
			if l.Start != 1 {
				attrs = Attrs{"start": l.Start}
			}
			out = append(out, m.block("orderedList", attrs, run...))
		default:
			out = append(out, m.block("bulletList", nil, run...))
		}
		run = nil
	}
	for c := l.FirstChild(); c != nil; c = c.NextSibling() {
		checked, isTask := isTaskItem(c)
		isTask = isTask && m.s.Nodes["taskItem"] != nil
		if isTask != task {
			flush()
			task = isTask
		}
		kids := m.blocks(c)
		var item *Node
		if isTask {
			item = m.filledBlock("taskItem", Attrs{"checked": checked}, kids...)
		} else {
			item = m.filledBlock("listItem", nil, kids...)
		}
		if item != nil {
			run = append(run, item)
		}
	}
	flush()
	return out
}

func (m *mdReader) table(t *east.Table) *Node {
	width := 0
	for r := t.FirstChild(); r != nil; r = r.NextSibling() {
		width = max(width, r.ChildCount())
	}
	var rows []*Node
	for r := t.FirstChild(); r != nil; r = r.NextSibling() {
		_, header := r.(*east.TableHeader)
		name := "tableCell"
		if header {
			name = "tableHeader"
		}
		var cells []*Node
		for c := r.FirstChild(); c != nil; c = c.NextSibling() {
			cells = append(cells, m.block(name, nil, m.splitBlocks("paragraph", nil, m.inline(c, nil))...))
		}
		for len(cells) < width {
			cells = append(cells, m.block(name, nil, m.block("paragraph", nil)))
		}
		rows = append(rows, m.block("tableRow", nil, cells...))
	}
	return m.block("table", nil, rows...)
}

func (m *mdReader) mark(name string, attrs Attrs, marks []*Mark) []*Mark {
	if t := m.s.Marks[name]; t != nil {
		return addReadMark(t, attrs, marks)
	}
	return marks
}

func (m *mdReader) inline(parent ast.Node, marks []*Mark) []*Node {
	var out []*Node
	add := func(text string) {
		if text != "" {
			out = append(out, m.s.Text(text, marks...))
		}
	}
	for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Text:
			add(unescapeMarkdown(n.Value(m.src)))
			if n.HardLineBreak() {
				if br := m.hardBreak(marks); br != nil {
					out = append(out, br)
				}
			} else if n.SoftLineBreak() {
				add(" ")
			}
		case *ast.String:
			add(string(n.Value))
		case *ast.RawHTML:
			var tag bytes.Buffer
			for i := range n.Segments.Len() {
				s := n.Segments.At(i)
				tag.Write(s.Value(m.src))
			}
			if br := m.hardBreak(marks); br != nil && htmlBreak.Match(tag.Bytes()) {
				out = append(out, br)
			}
		case *ast.Emphasis:
			name := "italic"
			if n.Level == 2 {
				name = "bold"
			}
			out = append(out, m.inline(c, m.mark(name, nil, marks))...)
		case *east.Strikethrough:
			out = append(out, m.inline(c, m.mark("strike", nil, marks))...)
		case *ast.CodeSpan:
			var b bytes.Buffer
			for k := c.FirstChild(); k != nil; k = k.NextSibling() {
				if t, ok := k.(*ast.Text); ok {
					b.Write(t.Value(m.src))
				}
			}
			if b.Len() > 0 {
				code := strings.ReplaceAll(b.String(), "\n", " ")
				out = append(out, m.s.Text(code, m.mark("code", nil, marks)...))
			}
		case *ast.Link:
			out = append(out, m.inline(c, m.mark("link", linkAttrs(m.s, unescapeMarkdown(n.Destination), unescapeMarkdown(n.Title)), marks))...)
		case *ast.AutoLink:
			href := decodeMarkdown(n.URL(m.src), false)
			if n.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(href), "mailto:") {
				href = "mailto:" + href
			}
			out = append(out, m.s.Text(decodeMarkdown(n.Label(m.src), false), m.mark("link", Attrs{"href": href}, marks)...))
		case *ast.Image:
			attrs := Attrs{"src": unescapeMarkdown(n.Destination), "title": nilIfEmpty(unescapeMarkdown(n.Title)),
				"alt": nilIfEmpty(textOfInline(m.inline(c, nil)))}
			// An image inline in a schema that names one stays in its
			// paragraph when text stands around it; else the block's.
			t := m.s.Nodes["image"]
			if in := m.s.Nodes["inlineImage"]; in != nil && (t == nil || m.inlineAround(c)) {
				t = in
			}
			if t != nil {
				var with []*Mark
				if t.IsInline() {
					with = marks
				}
				out = append(out, t.Create(attrs, nil, with))
			}
		case *east.TaskCheckBox:
		}
	}
	return out
}

func (m *mdReader) hardBreak(marks []*Mark) *Node {
	if t := m.s.Nodes["hardBreak"]; t != nil {
		return t.Create(nil, nil, marks)
	}
	return nil
}

// linkAttrs are a link's destination and, where the schema's links have one,
// its title.
func linkAttrs(s *Schema, href, title string) Attrs {
	attrs := Attrs{"href": href}
	if t := s.Marks["link"]; t != nil && title != "" && slices.ContainsFunc(t.Spec.Attrs, func(a AttrSpec) bool { return a.Name == "title" }) {
		attrs["title"] = title
	}
	return attrs
}

// textOfInline is an image's description: the text of what stands in its
// brackets, an image there giving its own.
func textOfInline(nodes []*Node) string {
	var b strings.Builder
	for _, n := range nodes {
		switch {
		case n.IsText():
			b.WriteString(n.Text)
		case n.Type.Spec.LeafText != nil:
			b.WriteString(n.Type.Spec.LeafText(n))
		default:
			b.WriteString(n.AttrStr("alt"))
		}
	}
	return b.String()
}

// inlineAround says non-blank inline content stands beside n anywhere in
// the inline tree that holds it, as a link's image counts what stands
// beside the link; whitespace text and line breaks do not count.
func (m *mdReader) inlineAround(n ast.Node) bool {
	for c := n; ; {
		for s := c.PreviousSibling(); s != nil; s = s.PreviousSibling() {
			if !m.blankInline(s) {
				return true
			}
		}
		for s := c.NextSibling(); s != nil; s = s.NextSibling() {
			if !m.blankInline(s) {
				return true
			}
		}
		p := c.Parent()
		if p == nil || p.Type() != ast.TypeInline {
			return false
		}
		c = p
	}
}

func (m *mdReader) blankInline(n ast.Node) bool {
	t, ok := n.(*ast.Text)
	return ok && len(bytes.TrimSpace(t.Value(m.src))) == 0
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
