package editor

import "github.com/nsgo-dev/nsgo/core"

// accessibleText holds only the part of the document that changes with the
// buffer. Selection, sink value and visible runs follow the view on every read.
type accessibleText struct {
	version int
	text    string
	starts  []int // UTF-16 offset of each line
}

// accessibleDocument is what the sink reports to screen readers: the whole text, the primary selection in UTF-16 units of it, the part the sink's text stands for, and the rows in view placed on their texts.
func (e *ed) accessibleDocument() core.AccessibilityDocument {
	e.textRev.Get()
	e.editRev.Get()
	e.selRev.Get()
	e.marksRev.Get()
	e.imeRev.Get()
	w := e.rowSlots.window.Get()
	count := e.rowSlots.count.Get()
	r := e.st.r()
	a := &e.accessible
	if a.starts == nil || a.version != e.st.buf.version {
		a.version = e.st.buf.version
		if a.version == 0 && e.p.Value == nil {
			a.text = normalize(e.p.DefaultValue)
		} else {
			a.text = r.text()
		}
		if len(a.starts) != r.lines() {
			a.starts = make([]int, r.lines())
		}
		units := 0
		for i, chunk := range r.chunks {
			for j, line := range chunk {
				a.starts[r.starts[i]+j] = units
				units += utf16Len(line) + 1
			}
		}
	}
	at := func(line, col int) int {
		return a.starts[line] + utf16Col(r.line(line), col)
	}
	s := e.st.primary()
	start, end := r.clamp(s.start()), r.clamp(s.end())
	sel := core.TextRange{Start: at(start.line, start.col), End: at(end.line, end.col)}
	// The sink holds what was typed just before the caret (sinkFits), else
	// nothing, which typing puts in place of the selection.
	value := sel
	if t := e.sink.Get(); t != "" && e.sinkFits() {
		value.Start -= utf16Len(t)
	}
	doc := core.AccessibilityDocument{Text: a.text, Selection: sel, Value: value}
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
