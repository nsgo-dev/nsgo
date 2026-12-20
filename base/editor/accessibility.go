package editor

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// readsDocument says whether the platform's screen readers read a sink's document (core.Input.AccessibilityDocument).
func readsDocument(os core.OS) bool {
	return os == core.OSMacOS || os == core.OSWindows || os == core.OSIOS
}

// accessibleDocument is what the sink reports to screen readers: the whole text, the primary selection in UTF-16 units of it, and the rows in view placed on their texts.
func (e *ed) accessibleDocument() core.AccessibilityDocument {
	e.textRev.Get()
	e.editRev.Get()
	e.selRev.Get()
	e.marksRev.Get()
	w := e.rowSlots.window.Get()
	count := e.rowSlots.count.Get()
	r := e.st.r()
	n := r.lines()
	starts := make([]int, n)
	var b strings.Builder
	units := 0
	for i := range n {
		if i > 0 {
			b.WriteByte('\n')
			units++
		}
		starts[i] = units
		l := r.line(i)
		b.WriteString(l)
		units += utf16Len(l)
	}
	at := func(line, col int) int {
		return starts[line] + utf16Col(r.line(line), col)
	}
	s := e.st.primary()
	start, end := r.clamp(s.start()), r.clamp(s.end())
	doc := core.AccessibilityDocument{Text: b.String(), Selection: core.TextRange{Start: at(start.line, start.col), End: at(end.line, end.col)}}
	if count == 0 {
		return doc
	}
	var runs []rowRun
	for row := max(w[0], 0); row < min(w[1], e.st.disp.count()); row++ {
		d := e.st.disp.row(row, r)
		ref := e.slotRefs[row%count]
		if d.block != nil || ref == nil {
			continue
		}
		runs = runs[:0]
		e.cx.Untrack(func() { e.rowSpansRuns(row, &runs) })
		if len(runs) == 0 {
			// An empty row still holds the caret.
			o := at(d.line, d.start)
			doc.Runs = append(doc.Runs, core.AccessibilityRun{Start: o, End: o, Ref: ref})
		}
		for _, run := range runs {
			doc.Runs = append(doc.Runs, core.AccessibilityRun{Start: at(d.line, run.a), End: at(d.line, run.b), Ref: ref, From: run.from, To: run.to})
		}
	}
	return doc
}
