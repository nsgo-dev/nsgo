package richeditor

import (
	"github.com/nsgo-dev/nsgo/core"
	"sort"
	"strings"
)

// The native input only holds an editable window around the caret. The spoken document instead keeps every displayed line and maps the editor's positions through inline objects such as mentions.
type spokenDocument struct {
	doc  *Node
	text string
	runs []spokenRun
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

func (d *spokenDocument) read(doc *Node) {
	if d.doc == doc {
		return
	}
	d.doc = doc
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
				text = spokenLeaf(child)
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
	scroll := v.scrollY.Get()
	s := v.s.State()
	d := v.access
	d.read(s.Doc)
	out := core.AccessibilityDocument{Text: d.text, Selection: core.TextRange{Start: d.offset(s.Selection.From()), End: d.offset(s.Selection.To())}}
	if r, ok := v.SelectionRect(); ok {
		out.SelectionBounds = core.Bounds{Origin: core.Point{X: core.Points(r.X), Y: core.Points(r.Y) - scroll}, Size: core.Size{Width: core.Points(r.Width), Height: core.Points(r.Height)}}
	}
	return out
}
