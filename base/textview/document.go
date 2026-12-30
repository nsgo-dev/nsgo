// Package textview shows a document of Markdown or the app's own blocks
// with the primitives: texts with spans, views, scroll views and images.
// It is NSH's TextView: made for documents and the replies of AI models,
// with code, tables, footnotes and the app's own syntax.
//
// TextView has no look, as the rest of base: it takes a style per Part.
package textview

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// Document is what a TextView shows: its blocks, then its footnotes.
type Document struct {
	Blocks []Block
	// Footnotes are the notes the blocks refer to, in the order of their
	// first reference.
	Footnotes []Footnote
}

// PlainText returns the document as text, what copying all of it gives:
// blocks apart by a blank line, list items and table rows by a line break,
// table cells by a tab.
func (d Document) PlainText() string {
	var b strings.Builder
	blocks := d.Blocks
	for _, f := range d.Footnotes {
		blocks = append(blocks[:len(blocks):len(blocks)], f.Children...)
	}
	writeBlocks(&b, blocks, "\n\n")
	return b.String()
}

// Markdown returns the document serialized as Markdown, matching what a TextSelection of the whole document produces.
func (d Document) Markdown() string {
	md, _ := core.FormatSelection(documentSelectionBlocks(d))
	return md
}

// HTML returns the document serialized as HTML, matching what a TextSelection of the whole document produces.
func (d Document) HTML() string {
	_, htmlOut := core.FormatSelection(documentSelectionBlocks(d))
	return htmlOut
}

// Block is a block of a document: Paragraph, Heading, Blockquote, List,
// CodeBlock, Table, Rule, Details, Math or Custom.
type Block interface {
	// Kind names the block's type ("paragraph", "codeBlock"), or a custom
	// node's name.
	Kind() string
	block()
}

// Inline is content of a block's text: Text, Strong, Emphasis,
// Strikethrough, Underline, Mark, Superscript, Subscript, Small,
// Code, Keyboard, Math, Link, Image, Break, FootnoteReference or Custom.
type Inline interface{ inline() }

// Paragraph is a block of text.
type Paragraph struct{ Content []Inline }

// Heading is a title of level 1 to 6. Anchor is its slug, as GitHub makes
// it ("getting-started"), unique in its document.
type Heading struct {
	Level   int
	Content []Inline
	Anchor  string
}

// Blockquote is a quotation, or one of GitHub's alerts (> [!NOTE]).
type Blockquote struct {
	Children []Block
	Alert    Alert
}

// Alert is the kind of a GitHub alert; AlertNone is a plain quotation.
type Alert uint8

const (
	AlertNone Alert = iota
	// AlertNote is useful information.
	AlertNote
	// AlertTip is advice.
	AlertTip
	// AlertImportant is what must not be missed.
	AlertImportant
	// AlertWarning is what needs attention at once.
	AlertWarning
	// AlertCaution is the risks of an action.
	AlertCaution
)

// String returns the alert's title in English: "Note", "Tip", ... The
// view says it in the language the app shows.
func (a Alert) String() string {
	switch a {
	case AlertNote:
		return "Note"
	case AlertTip:
		return "Tip"
	case AlertImportant:
		return "Important"
	case AlertWarning:
		return "Warning"
	case AlertCaution:
		return "Caution"
	}
	return ""
}

// List is a bulleted or numbered list. Start is an ordered list's first
// number; Loose lists have blank lines between their items.
type List struct {
	Ordered bool
	Start   int
	Loose   bool
	Items   []ListItem
}

// ListItem is an item of a list. Task items (- [ ], - [x]) have a box,
// checked when Done.
type ListItem struct {
	Task, Done bool
	Children   []Block
}

// CodeBlock is a block of code. Language is the info string's first word
// ("go"), Meta the rest; Code has no final line break.
type CodeBlock struct {
	Language, Meta string
	Code           string
}

// Table is a table: its column alignments, its header row and its body.
type Table struct {
	Align []ColumnAlign
	Head  []TableCell
	Rows  [][]TableCell
}

// Columns returns the number of columns: the widest row's.
func (t Table) Columns() int {
	width := func(row []TableCell) int {
		n := 0
		for _, c := range row {
			n += c.span()
		}
		return n
	}
	n := max(len(t.Align), width(t.Head))
	for _, r := range t.Rows {
		n = max(n, width(r))
	}
	return n
}

// TableCell is a cell of a table. ColSpan is the columns it spans; 0 is
// one.
type TableCell struct {
	Content []Inline
	ColSpan int
}

func (c TableCell) span() int { return max(c.ColSpan, 1) }

// ColumnAlign aligns a table's column.
type ColumnAlign uint8

const (
	AlignNone ColumnAlign = iota
	AlignLeft
	AlignCenter
	AlignRight
)

// Rule is a thematic break.
type Rule struct{}

// Details is a disclosure (<details>): its summary, always shown, and its
// blocks, shown while open. Open is whether it starts open.
type Details struct {
	Open     bool
	Summary  []Inline
	Children []Block
}

// Math is a formula written in TeX, a block of its own or inline in
// text. HTML gives one for MathML with a TeX annotation, as KaTeX and
// MathJax write it.
type Math struct {
	TeX string
	// Display is set on a formula that is a block of its own, as
	// Plugin.RenderMath gets it.
	Display bool
}

// Footnote is a footnote of a document: its label ("1", "note"), its
// number from 1 and its blocks.
type Footnote struct {
	Label    string
	Index    int
	Children []Block
}

// Custom is a node an Extension or the app made, block or inline, shown
// by the TextView's RenderCustomLive, RenderCustom or CustomSpan, else as its content.
type Custom struct {
	// Name is the extension's ("mention", "chart").
	Name string
	// Attributes are a pattern's groups ("1", or by name), a container's
	// label and attributes, a fence's "meta".
	Attributes map[string]string
	// Text is a pattern's match, or a fence's code.
	Text string
	// Data is the app's own.
	Data any
	// Children are a container's blocks; Content inline content.
	Children []Block
	Content  []Inline
}

// Text is plain text.
type Text struct{ Text string }

// Strong is strong text, as **this**.
type Strong struct{ Content []Inline }

// Emphasis is emphasized text, as *this*.
type Emphasis struct{ Content []Inline }

// Strikethrough is struck text, as ~~this~~.
type Strikethrough struct{ Content []Inline }

// Underline is underlined text, as <u>this</u>.
type Underline struct{ Content []Inline }

// Mark is marked text, as <mark>this</mark>. Color is the background it
// asks for; zero is the view's.
type Mark struct {
	Content []Inline
	Color   core.Color
}

// Span is text in colors of its own, as an HTML <span> or <font> asks
// for them: Color is its text's and Background is drawn behind it, zero
// keeping the color around it. Attributes are the element's data-*
// attributes, for the app to read.
type Span struct {
	Content           []Inline
	Color, Background core.Color
	Attributes        map[string]string
}

// Spoiler is text hidden until pressed, then shown for as long as its
// view lasts. Reason is what it hides, if given.
type Spoiler struct {
	Content []Inline
	Reason  string
}

// Superscript is text above the line, as <sup>2</sup>.
type Superscript struct{ Content []Inline }

// Subscript is text below the line, as <sub>2</sub>.
type Subscript struct{ Content []Inline }

// Small is smaller text, as <small>this</small>.
type Small struct{ Content []Inline }

// Code is code in text, as `this`.
type Code struct{ Code string }

// Keyboard is keys to press, as <kbd>Ctrl</kbd>+<kbd>C</kbd>.
type Keyboard struct{ Text string }

// Link is a link to URL.
type Link struct {
	URL, Title string
	Content    []Inline
}

// Image is an image: its URL, the text that describes it and its title.
// Width and Height are the size it asks for; unset is its natural size.
// Attributes are its HTML data-* attributes, which are the app's.
type Image struct {
	Src, Alt, Title string
	Width, Height   core.Length
	Attributes      map[string]string
}

// Break is a hard line break.
type Break struct{}

// FootnoteReference refers to a footnote by its label and number.
type FootnoteReference struct {
	Label string
	Index int
}

func (Paragraph) Kind() string  { return "paragraph" }
func (Heading) Kind() string    { return "heading" }
func (Blockquote) Kind() string { return "blockquote" }
func (List) Kind() string       { return "list" }
func (CodeBlock) Kind() string  { return "codeBlock" }
func (Table) Kind() string      { return "table" }
func (Rule) Kind() string       { return "rule" }
func (Details) Kind() string    { return "details" }
func (Math) Kind() string       { return "math" }
func (c Custom) Kind() string   { return c.Name }

func (Paragraph) block()  {}
func (Heading) block()    {}
func (Blockquote) block() {}
func (List) block()       {}
func (CodeBlock) block()  {}
func (Table) block()      {}
func (Rule) block()       {}
func (Details) block()    {}
func (Math) block()       {}
func (Custom) block()     {}

func (Text) inline()              {}
func (Strong) inline()            {}
func (Emphasis) inline()          {}
func (Strikethrough) inline()     {}
func (Underline) inline()         {}
func (Mark) inline()              {}
func (Span) inline()              {}
func (Spoiler) inline()           {}
func (Superscript) inline()       {}
func (Subscript) inline()         {}
func (Small) inline()             {}
func (Code) inline()              {}
func (Keyboard) inline()          {}
func (Math) inline()              {}
func (Link) inline()              {}
func (Image) inline()             {}
func (Break) inline()             {}
func (FootnoteReference) inline() {}
func (Custom) inline()            {}

// PlainText returns content as text: images their description, a footnote
// reference its number in brackets.
func PlainText(content []Inline) string {
	switch len(content) {
	case 0:
		return ""
	case 1:
		switch in := content[0].(type) {
		case Text:
			return in.Text
		case Code:
			return in.Code
		case Keyboard:
			return in.Text
		case Math:
			return in.TeX
		case Image:
			return in.Alt
		case Break:
			return "\n"
		}
	}
	var b strings.Builder
	writeInlines(&b, content)
	return b.String()
}

func writeBlocks(b *strings.Builder, blocks []Block, sep string) {
	for i, bl := range blocks {
		if i > 0 {
			b.WriteString(sep)
		}
		writeBlock(b, bl)
	}
}

func writeBlock(b *strings.Builder, bl Block) {
	switch bl := bl.(type) {
	case Paragraph:
		writeInlines(b, bl.Content)
	case Heading:
		writeInlines(b, bl.Content)
	case Blockquote:
		writeBlocks(b, bl.Children, "\n\n")
	case List:
		for i, it := range bl.Items {
			if i > 0 {
				b.WriteByte('\n')
			}
			writeBlocks(b, it.Children, "\n")
		}
	case CodeBlock:
		b.WriteString(bl.Code)
	case Table:
		for j, c := range bl.Head {
			if j > 0 {
				b.WriteByte('\t')
			}
			writeInlines(b, c.Content)
		}
		for _, row := range bl.Rows {
			b.WriteByte('\n')
			for j, c := range row {
				if j > 0 {
					b.WriteByte('\t')
				}
				writeInlines(b, c.Content)
			}
		}
	case Details:
		writeInlines(b, bl.Summary)
		if len(bl.Summary) > 0 && len(bl.Children) > 0 {
			b.WriteString("\n\n")
		}
		writeBlocks(b, bl.Children, "\n\n")
	case Math:
		b.WriteString(bl.TeX)
	case Custom:
		bl.write(b)
	}
}

func (c Custom) write(b *strings.Builder) {
	switch {
	case len(c.Content) > 0:
		writeInlines(b, c.Content)
	case len(c.Children) > 0:
		writeBlocks(b, c.Children, "\n\n")
	default:
		b.WriteString(c.Text)
	}
}

func writeInlines(b *strings.Builder, content []Inline) {
	for _, in := range content {
		switch in := in.(type) {
		case Text:
			b.WriteString(in.Text)
		case Code:
			b.WriteString(in.Code)
		case Strong:
			writeInlines(b, in.Content)
		case Emphasis:
			writeInlines(b, in.Content)
		case Strikethrough:
			writeInlines(b, in.Content)
		case Underline:
			writeInlines(b, in.Content)
		case Mark:
			writeInlines(b, in.Content)
		case Span:
			writeInlines(b, in.Content)
		case Spoiler:
			writeInlines(b, in.Content)
		case Superscript:
			writeInlines(b, in.Content)
		case Subscript:
			writeInlines(b, in.Content)
		case Small:
			writeInlines(b, in.Content)
		case Keyboard:
			b.WriteString(in.Text)
		case Math:
			b.WriteString(in.TeX)
		case Link:
			writeInlines(b, in.Content)
		case Image:
			b.WriteString(in.Alt)
		case Break:
			b.WriteByte('\n')
		case FootnoteReference:
			b.WriteByte('[')
			var buf [20]byte
			b.Write(strconv.AppendInt(buf[:0], int64(in.Index), 10))
			b.WriteByte(']')
		case Custom:
			in.write(b)
		}
	}
}

func equal[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

func sameHeadings(a, b []Heading) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if a[i].Level != b[i].Level || a[i].Anchor != b[i].Anchor || !sameInlines(a[i].Content, b[i].Content) {
			return false
		}
	}
	return true
}

func sameDocument(a, b Document) bool {
	return sameBlocks(a.Blocks, b.Blocks) && sameFootnotes(a.Footnotes, b.Footnotes)
}

func sameFootnotes(a, b []Footnote) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if a[i].Label != b[i].Label || a[i].Index != b[i].Index || !sameBlocks(a[i].Children, b[i].Children) {
			return false
		}
	}
	return true
}

func sameBlocks(a, b []Block) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if !sameBlock(a[i], b[i]) {
			return false
		}
	}
	return true
}

func sameListItem(a, b ListItem) bool {
	return a.Task == b.Task && a.Done == b.Done && sameBlocks(a.Children, b.Children)
}

func sameTableCell(a, b TableCell) bool {
	return a.ColSpan == b.ColSpan && sameInlines(a.Content, b.Content)
}

func sameTableRow(a, b []TableCell) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if !sameTableCell(a[i], b[i]) {
			return false
		}
	}
	return true
}

func sameCustom(a, b Custom) bool {
	if a.Name != b.Name || a.Text != b.Text || !maps.Equal(a.Attributes, b.Attributes) {
		return false
	}
	if (a.Data != nil || b.Data != nil) && !reflect.DeepEqual(a.Data, b.Data) {
		return false
	}
	return sameBlocks(a.Children, b.Children) && sameInlines(a.Content, b.Content)
}

func sameBlock(a, b Block) bool {
	if a == nil || b == nil {
		return a == b
	}
	switch a := a.(type) {
	case Paragraph:
		bb, ok := b.(Paragraph)
		return ok && sameInlines(a.Content, bb.Content)
	case Heading:
		bb, ok := b.(Heading)
		return ok && a.Level == bb.Level && a.Anchor == bb.Anchor && sameInlines(a.Content, bb.Content)
	case Blockquote:
		bb, ok := b.(Blockquote)
		return ok && a.Alert == bb.Alert && sameBlocks(a.Children, bb.Children)
	case List:
		bb, ok := b.(List)
		if !ok || a.Ordered != bb.Ordered || a.Start != bb.Start || a.Loose != bb.Loose || len(a.Items) != len(bb.Items) {
			return false
		}
		if len(a.Items) == 0 || &a.Items[0] == &bb.Items[0] {
			return true
		}
		for i := range a.Items {
			if !sameListItem(a.Items[i], bb.Items[i]) {
				return false
			}
		}
		return true
	case CodeBlock:
		bb, ok := b.(CodeBlock)
		return ok && a == bb
	case Table:
		bb, ok := b.(Table)
		if !ok || !slices.Equal(a.Align, bb.Align) || !sameTableRow(a.Head, bb.Head) || len(a.Rows) != len(bb.Rows) {
			return false
		}
		if len(a.Rows) == 0 || &a.Rows[0] == &bb.Rows[0] {
			return true
		}
		for i := range a.Rows {
			if !sameTableRow(a.Rows[i], bb.Rows[i]) {
				return false
			}
		}
		return true
	case Rule:
		_, ok := b.(Rule)
		return ok
	case Details:
		bb, ok := b.(Details)
		return ok && a.Open == bb.Open && sameInlines(a.Summary, bb.Summary) && sameBlocks(a.Children, bb.Children)
	case Math:
		bb, ok := b.(Math)
		return ok && a == bb
	case Custom:
		bb, ok := b.(Custom)
		return ok && sameCustom(a, bb)
	}
	return reflect.DeepEqual(a, b)
}

func sameInlines(a, b []Inline) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if !sameInline(a[i], b[i]) {
			return false
		}
	}
	return true
}

func sameInline(a, b Inline) bool {
	if a == nil || b == nil {
		return a == b
	}
	switch a := a.(type) {
	case Text:
		bb, ok := b.(Text)
		return ok && a == bb
	case Code:
		bb, ok := b.(Code)
		return ok && a == bb
	case Strong:
		bb, ok := b.(Strong)
		return ok && sameInlines(a.Content, bb.Content)
	case Emphasis:
		bb, ok := b.(Emphasis)
		return ok && sameInlines(a.Content, bb.Content)
	case Strikethrough:
		bb, ok := b.(Strikethrough)
		return ok && sameInlines(a.Content, bb.Content)
	case Underline:
		bb, ok := b.(Underline)
		return ok && sameInlines(a.Content, bb.Content)
	case Mark:
		bb, ok := b.(Mark)
		return ok && a.Color == bb.Color && sameInlines(a.Content, bb.Content)
	case Span:
		bb, ok := b.(Span)
		return ok && a.Color == bb.Color && a.Background == bb.Background && maps.Equal(a.Attributes, bb.Attributes) && sameInlines(a.Content, bb.Content)
	case Spoiler:
		bb, ok := b.(Spoiler)
		return ok && a.Reason == bb.Reason && sameInlines(a.Content, bb.Content)
	case Superscript:
		bb, ok := b.(Superscript)
		return ok && sameInlines(a.Content, bb.Content)
	case Subscript:
		bb, ok := b.(Subscript)
		return ok && sameInlines(a.Content, bb.Content)
	case Small:
		bb, ok := b.(Small)
		return ok && sameInlines(a.Content, bb.Content)
	case Keyboard:
		bb, ok := b.(Keyboard)
		return ok && a == bb
	case Math:
		bb, ok := b.(Math)
		return ok && a == bb
	case Link:
		bb, ok := b.(Link)
		return ok && a.URL == bb.URL && a.Title == bb.Title && sameInlines(a.Content, bb.Content)
	case Image:
		bb, ok := b.(Image)
		return ok && a.Src == bb.Src && a.Alt == bb.Alt && a.Title == bb.Title &&
			a.Width == bb.Width && a.Height == bb.Height && maps.Equal(a.Attributes, bb.Attributes)
	case Break:
		_, ok := b.(Break)
		return ok
	case FootnoteReference:
		bb, ok := b.(FootnoteReference)
		return ok && a == bb
	case Custom:
		bb, ok := b.(Custom)
		return ok && sameCustom(a, bb)
	}
	return reflect.DeepEqual(a, b)
}
