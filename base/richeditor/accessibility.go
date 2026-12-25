package richeditor

import (
	"slices"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// The native input only holds an editable window around the caret. The spoken document instead keeps every displayed line and maps the editor's positions through inline objects such as mentions.
type spokenDocument struct {
	doc *Node
	// hidden is what closed folds leave out.
	hidden hiddenRanges
	text   string
	runs   []spokenRun
}

type spokenRun struct {
	pos, end    int
	start, stop int
}

func spokenLeaf(n *Node) string {
	if f := n.Type.Spec.RenderText; f != nil {
		return f(n)
	}
	if f := n.Type.Spec.LeafText; f != nil {
		return f(n)
	}
	return n.AttrStr("alt")
}

// spokenInline is how an inline object reads, in the spoken document and the
// sink alike: its text, or one object replacement character when it has none,
// so a caret still stands on either side of it.
func spokenInline(n *Node) string {
	if t := spokenLeaf(n); t != "" {
		return t
	}
	return "\ufffc"
}

func (d *spokenDocument) read(doc *Node, hidden hiddenRanges) {
	if d.doc == doc && slices.Equal(d.hidden, hidden) {
		return
	}
	d.doc, d.hidden = doc, hidden
	d.runs = d.runs[:0]
	var b strings.Builder
	units := 0
	add := func(pos, size int, text string) {
		b.WriteString(text)
		end := units + utf16Len(text)
		d.runs = append(d.runs, spokenRun{pos, pos + size, units, end})
		units = end
	}
	doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
		if _, ok := hidden.at(pos + 1); ok {
			return false
		}
		var leaf string
		if !n.IsTextblock() {
			if !n.IsLeaf() {
				return true
			}
			leaf = spokenLeaf(n)
			if leaf == "" {
				return false
			}
		}
		if len(d.runs) != 0 {
			b.WriteByte('\n')
			units++
		}
		if leaf != "" {
			add(pos, n.NodeSize(), leaf)
			return false
		}
		pos++
		if n.ChildCount() == 0 {
			add(pos, 0, "")
		}
		for _, child := range n.Content.Content {
			text := child.Text
			if !child.IsText() {
				text = spokenInline(child)
			}
			add(pos, child.NodeSize(), text)
			pos += child.NodeSize()
		}
		return false
	})
	d.text = b.String()
}

func (d *spokenDocument) offset(pos int) int {
	i := sort.Search(len(d.runs), func(i int) bool { return d.runs[i].pos > pos })
	if i == 0 {
		return 0
	}
	r := d.runs[i-1]
	if pos >= r.end {
		return r.stop
	}
	return r.start + pos - r.pos
}

func (v *rv) accessibleDocument() core.AccessibilityDocument {
	v.rev.Get()
	v.geo.Get()
	s := v.s.State()
	d := v.access
	d.read(s.Doc, v.hiddenRanges())
	sel := core.TextRange{Start: d.offset(s.Selection.From()), End: d.offset(s.Selection.To())}
	return core.AccessibilityDocument{Text: d.text, Selection: sel, Value: v.sinkSpan(d, s.Doc, sel), Runs: v.spokenRuns(d)}
}

// sinkSpan is the part of the spoken document the sink's text stands for:
// its window of lines, which writes them as the document does, or the
// selection an empty sink replaces.
func (v *rv) sinkSpan(d *spokenDocument, doc *Node, sel core.TextRange) core.TextRange {
	v.sink.Get()
	if !v.held || v.sinkDoc != doc || len(v.sinkBlocks) == 0 {
		return sel
	}
	last := v.sinkBlocks[len(v.sinkBlocks)-1].pos
	end := last + doc.Resolve(last).Parent().Content.Size
	return core.TextRange{Start: d.offset(v.sinkBlocks[0].pos), End: d.offset(end)}
}

// spokenRuns places the spoken document on the texts and leaves that show it, in the document's order.
func (v *rv) spokenRuns(d *spokenDocument) []core.AccessibilityRun {
	var out []core.AccessibilityRun
	add := func(ref *core.Ref, pos, end, from, to int) {
		start, stop := d.offset(pos), d.offset(end)
		if ref == nil || stop < start || stop == start && pos != end {
			return
		}
		out = append(out, core.AccessibilityRun{Start: start, End: stop, Ref: ref, From: from, To: to})
	}
	for _, b := range v.textblocks {
		start := b.pos + 1
		if _, ok := d.hidden.at(start); ok {
			continue
		}
		before := len(out)
		for _, r := range b.runs {
			if r.docLen > 0 {
				add(b.ref, start+r.docAt, start+r.docAt+r.docLen, r.textAt, r.textAt+r.textLen)
			}
		}
		if len(out) == before {
			// An empty line still holds the caret.
			at := b.textOf(0)
			add(b.ref, start, start, at, at)
		}
	}
	for _, l := range v.leaves {
		add(l.ref, l.pos, l.pos+l.nowNode.NodeSize(), 0, 0)
	}
	slices.SortStableFunc(out, func(a, b core.AccessibilityRun) int { return a.Start - b.Start })
	return out
}
