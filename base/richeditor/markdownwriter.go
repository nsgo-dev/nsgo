package richeditor

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// WriteMarkdown writes a document as Markdown that ParseMarkdown reads back
// as the same document: GFM's task items and pipe tables, and a table a pipe
// table cannot hold as its HTML on one line. Text is escaped only where
// CommonMark or GFM would read it as markup.
//
// What Markdown has no syntax for is left out: empty paragraphs, marks and
// attributes of its own, and marks on the white space at their edges, which
// delimiters cannot touch. n may also be a textblock, or hold inline content
// as a copied slice does, which is written as a paragraph's.
func WriteMarkdown(n *Node) string {
	out := ""
	if first := n.FirstChild(); n.IsTextblock() || first != nil && first.IsInline() {
		out = inlineMarkdown(n, mdParagraph)
	} else {
		out = blocksMarkdown(n.Content.Content, mdOutside)
	}
	return out + "\n"
}

// mdNesting is where blocks stand to list items.
type mdNesting int

const (
	mdOutside mdNesting = iota
	// mdWithin is in a block of an item, and mdDirect an item's own.
	mdWithin
	mdDirect
)

// blocksMarkdown is blocks a blank line apart, those with nothing to write
// skipped. In an item, a list may follow its paragraph with none.
func blocksMarkdown(blocks []*Node, in mdNesting) string {
	var b strings.Builder
	var prev *Node
	var above string
	alternate := false
	for _, n := range blocks {
		// Only another marker ends a list before one of its own type.
		alternate = prev != nil && prev.Type == n.Type && !alternate
		text := blockMarkdown(n, alternate, in, prev == nil)
		if text == "" {
			continue
		}
		if prev != nil {
			if in != mdOutside && endsInEmptyItem(prev) {
				// goldmark ends the outer lists too where a blank line
				// follows an empty item, so it holds a comment.
				b.WriteString(" <!-- -->")
			}
			b.WriteString("\n")
			// A break alone reads as HTML, up to a blank line.
			if in != mdDirect || prev.Type.Name != "paragraph" || above == "<br>" || !interruptsParagraph(n) {
				b.WriteString("\n")
			}
		}
		b.WriteString(text)
		prev, above = n, text
	}
	return b.String()
}

func endsInEmptyItem(n *Node) bool {
	if n.Type.Name != "bulletList" && n.Type.Name != "orderedList" || n.LastChild() == nil {
		return false
	}
	blocks := n.LastChild().Content.Content
	last := len(blocks) - 1
	for last >= 0 && isEmptyParagraph(blocks[last]) {
		last--
	}
	return last < 0 || endsInEmptyItem(blocks[last])
}

func isEmptyParagraph(n *Node) bool {
	return n.Type.Name == "paragraph" && n.ChildCount() == 0
}

// interruptsParagraph says a list can start on the line after a paragraph: a
// numbered one from 1, its first item not empty.
func interruptsParagraph(n *Node) bool {
	switch n.Type.Name {
	case "taskList":
		return true
	case "orderedList":
		if listStart(n) != 1 {
			return false
		}
	case "bulletList":
	default:
		return false
	}
	item := n.FirstChild()
	return item != nil && item.FirstChild() != nil && item.FirstChild().Type.Name == "paragraph" && !isEmptyParagraph(item.FirstChild())
}

// blockMarkdown is a block's lines, "" for one Markdown has nothing for.
func blockMarkdown(n *Node, alternate bool, in mdNesting, first bool) string {
	switch n.Type.Name {
	case "heading":
		marker := strings.Repeat("#", min(max(int(n.AttrNum("level")), 1), 6))
		return strings.TrimRight(marker+" "+inlineMarkdown(n, mdHeading), " ")
	case "blockquote":
		return prefixLines(blocksMarkdown(n.Content.Content, min(in, mdWithin)), "> ", "> ")
	case "codeBlock":
		body := n.TextContent()
		fence := codeFence(body, 3)
		return fence + infoMarkdown(n.AttrStr("language")) + "\n" + body + "\n" + fence
	case "horizontalRule":
		return "---"
	case "image":
		return imageMarkdown(n)
	case "bulletList", "orderedList", "taskList":
		return listMarkdown(n, alternate)
	case "table":
		return tableMarkdown(n)
	case "details":
		// Half of one, as a copied slice holds, is its blocks.
		if n.ChildCount() == 2 {
			return detailsMarkdown(n, min(in, mdWithin))
		}
	}
	switch {
	case n.IsTextblock() && in == mdDirect && first:
		return inlineMarkdown(n, mdItem)
	case n.IsTextblock():
		return inlineMarkdown(n, mdParagraph)
	}
	return blocksMarkdown(n.Content.Content, min(in, mdWithin))
}

// prefixLines puts first before the first line of text and rest before the
// others, without trailing spaces on empty ones.
func prefixLines(text, first, rest string) string {
	var b strings.Builder
	prefix := first
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		if line == "" {
			prefix = strings.TrimRight(prefix, " ")
		}
		b.WriteString(prefix + line)
		prefix = rest
	}
	return b.String()
}

// maxListNumber is the largest number CommonMark reads as an item's.
const maxListNumber = 999999999

func listStart(n *Node) int {
	if _, ok := n.Attrs["start"]; !ok {
		return 1
	}
	return min(max(int(n.AttrNum("start")), 0), maxListNumber)
}

// listMarker is what ends the markers of a list not next to another.
func listMarker(n *Node) string {
	if n.Type.Name == "orderedList" {
		return "."
	}
	return "-"
}

func listMarkdown(n *Node, alternate bool) string {
	end := listMarker(n)
	if alternate {
		end = map[string]string{"-": "+", ".": ")"}[end]
	}
	items := make([]string, n.ChildCount())
	for i, item := range n.Content.Content {
		marker := end
		if n.Type.Name == "orderedList" {
			marker = strconv.Itoa(min(listStart(n)+i, maxListNumber)) + end
		}
		indent := strings.Repeat(" ", len(marker)+1)
		body := blocksMarkdown(item.Content.Content, mdDirect)
		var first *Node
		if k := slices.IndexFunc(item.Content.Content, func(c *Node) bool { return !isEmptyParagraph(c) }); k >= 0 {
			first = item.Child(k)
		}
		inline := first != nil && first.Type.Name == "paragraph"
		switch {
		case n.Type.Name == "taskList":
			marker += " [ ]"
			if c, _ := item.Attrs["checked"].(bool); c {
				marker = strings.TrimSuffix(marker, "[ ]") + "[x]"
			}
			if body != "" && !inline {
				// A box's own line, as the text after it is a paragraph's.
				body = "\n\n" + body
			}
		case body != "" && !inline && (!isListType(first.Type) || strings.HasSuffix(marker, listMarker(first))):
			// A block starts on the line below its marker, where a rule or
			// a list of the same marker cannot run into it. goldmark ends
			// an empty item at another marker, so such a list stays on it.
			body = "\n" + body
		}
		sep := " "
		if body == "" || body[0] == '\n' {
			sep = ""
		}
		items[i] = prefixLines(body, marker+sep, indent)
	}
	return strings.Join(items, "\n")
}

func tableMarkdown(n *Node) string {
	if !isPipeTable(n) {
		// One line, so that it stays one HTML block.
		return strings.ReplaceAll(WriteHTML(n), "\n", "&#10;")
	}
	var lines []string
	for r, row := range n.Content.Content {
		cells := make([]string, row.ChildCount())
		for i, cell := range row.Content.Content {
			cells[i] = inlineMarkdown(cell.FirstChild(), mdCell)
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if r == 0 {
			lines = append(lines, "|"+strings.Repeat(" --- |", len(cells)))
		}
	}
	return strings.Join(lines, "\n")
}

// isPipeTable says GFM can hold a table: a row of header cells over rows as
// long, each cell a paragraph.
func isPipeTable(n *Node) bool {
	if n.ChildCount() == 0 || n.FirstChild().ChildCount() == 0 {
		return false
	}
	for r, row := range n.Content.Content {
		if row.ChildCount() != n.FirstChild().ChildCount() {
			return false
		}
		for _, cell := range row.Content.Content {
			if colspan(cell) != 1 || rowspan(cell) != 1 || cell.ChildCount() != 1 || cell.FirstChild().Type.Name != "paragraph" ||
				(r == 0) != (tableRole(cell.Type) == "header_cell") {
				return false
			}
			for _, c := range cell.FirstChild().Content.Content {
				// A pipe is escaped in code too, where a backslash before
				// it cannot be.
				if c.IsText() && hasMark(c, "code") && strings.Contains(c.Text, `\|`) {
					return false
				}
			}
		}
	}
	return true
}

func hasMark(n *Node, name string) bool {
	return slices.ContainsFunc(n.Marks, func(m *Mark) bool { return m.Type.Name == name })
}

// codeFence is a run of backticks longer than any in text, and at least
// width.
func codeFence(text string, width int) string {
	run := 0
	for i := range len(text) {
		if text[i] == '`' {
			run++
			width = max(width, run+1)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", width)
}

func codeSpan(text string) string {
	// Code has no escapes, and a line ending in it reads as a space.
	text = strings.ReplaceAll(lineEndings.Replace(text), "\n", " ")
	fence := codeFence(text, 1)
	// Separate edge backticks from the fence. CommonMark strips one space
	// from each end if both are spaces and the span isn't entirely spaces.
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") ||
		strings.HasPrefix(text, " ") && strings.HasSuffix(text, " ") && strings.Trim(text, " ") != "" {
		text = " " + text + " "
	}
	return fence + text + fence
}

func reference(r rune) string { return "&#" + strconv.Itoa(int(r)) + ";" }

// infoMarkdown is a code block's language as its fence's first word.
func infoMarkdown(lang string) string {
	return escapeAttr(lang, func(r rune) bool { return r == '`' || unicode.IsSpace(r) }, "")
}

// destinationMarkdown is a link's or an image's destination and title, in
// parentheses.
func destinationMarkdown(url, title string) string {
	open, end := "", ""
	depth := 0
	wrap := url == "" || url[0] == '<'
	for _, r := range url {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == '\n' || r == '\r':
			continue
		case unicode.IsSpace(r) || unicode.IsControl(r):
			wrap = true
		}
		// CommonMark lets parsers bound how deep parentheses nest.
		wrap = wrap || depth < 0 || depth > 3
	}
	special := ""
	if wrap || depth != 0 {
		open, end, special = "<", ">", "<>"
	}
	lineEnding := func(r rune) bool { return r == '\n' || r == '\r' }
	out := "(" + open + escapeAttr(url, lineEnding, special) + end
	if title != "" {
		out += ` "` + escapeAttr(title, lineEnding, `"`) + `"`
	}
	return out + ")"
}

// escapeAttr escapes what is read for escapes and references alone: the
// special characters with a backslash, those encode picks as references.
func escapeAttr(s string, encode func(rune) bool, special string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range s {
		switch {
		case encode(r):
			b.WriteString(reference(r))
			continue
		case r == '\\':
			// One before anything but punctuation is itself, and the end's
			// may stand before a delimiter.
			next, n := utf8.DecodeRuneInString(s[i+1:])
			if n == 0 || isASCIIPunct(next) || encode(next) {
				b.WriteByte('\\')
			}
		case strings.ContainsRune(special, r), r == '&' && startsReference(s[i:]):
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func startsReference(s string) bool {
	_, n := characterReference([]byte(s[:min(len(s), maxReference)]))
	return n > 0
}

func imageMarkdown(n *Node) string {
	alt := newMDInline(mdLabel)
	alt.text(n.AttrStr("alt"))
	return "![" + alt.String() + "]" + destinationMarkdown(n.AttrStr("src"), n.AttrStr("title"))
}

func isASCIIPunct(r rune) bool {
	return r > ' ' && r < unicode.MaxASCII && !unicode.IsLetter(r) && !unicode.IsDigit(r)
}
