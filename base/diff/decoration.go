package diff

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
)

// Position is a place in one side's text: a 0-based Line and a Column in
// UTF-16 code units, matching base/editor.Position.
type Position struct{ Line, Column int }

// Range is the text from Start to End.
type Range struct{ Start, End Position }

// TokenKind is a kind of syntax token a Decoration colors its range as:
// comment, keyword, string, number, title, attr, built, deletion or operator.
type TokenKind string

// Decoration styles a range of one side's text and/or the rows of the lines it
// covers: the colors of an app's own highlighter (a TextMate theme, semantic
// tokens) or symbols it marks.
//
// With Patch, File is the path of the file it styles (its File.Path), and
// Range counts in that file's lines (its line numbers less one), of which the
// view shows the lines of its hunks only; a Decoration with an empty File
// styles nothing in a patch. With OldValue and NewValue, File is ignored.
type Decoration struct {
	Side  Side
	File  string
	Range Range
	// Class goes under Style, and LineClass under LineStyle.
	Class, LineClass string
	Style, LineStyle core.Style
	// Token colors the range as the highlighting colors a token of its kind,
	// replacing the built-in highlighting's token under it.
	Token TokenKind
}

// decoPiece is one resolved decoration on a single line of a side: UTF-8 byte
// range [start, end) within the line (empty when only LineClass/LineStyle
// applies) and the decoration's index in dv.decorations.
type decoPiece struct {
	line  int
	start int
	end   int
	item  int
}

// decoLook is the joined Tailwind classes and merged inline style of
// decorations over a span or row, outer ones first so inner ones win.
type decoLook struct {
	class string
	style core.Style
}

func (l decoLook) isEmpty() bool { return l.class == "" && l.style.IsZero() }

func cmpPos(a, b Position) int {
	if c := cmp.Compare(a.Line, b.Line); c != 0 {
		return c
	}
	return cmp.Compare(a.Column, b.Column)
}

func normalizedRange(r Range) (Position, Position) {
	if cmpPos(r.End, r.Start) < 0 {
		return r.End, r.Start
	}
	return r.Start, r.End
}

// utf16LineCache maps UTF-16 columns to UTF-8 byte offsets for the line asked
// last, avoiding repeated scans when a highlighter emits many tokens per line.
type utf16LineCache struct {
	lines []string
	line  int
	ascii bool
	text  string
	units []int
}

func newUTF16LineCache(lines []string) utf16LineCache {
	return utf16LineCache{lines: lines, line: -1}
}

func (c *utf16LineCache) load(line int) {
	if c.line == line {
		return
	}
	c.line = line
	t := strings.TrimSuffix(c.lines[line], "\n")
	c.text = t
	c.ascii = true
	for i := range len(t) {
		if t[i] >= utf8.RuneSelf {
			c.ascii = false
			break
		}
	}
	c.units = c.units[:0]
	if !c.ascii {
		for i, r := range t {
			for range utf16.RuneLen(r) {
				c.units = append(c.units, i)
			}
		}
	}
}

func (c *utf16LineCache) lineLen(line int) int {
	c.load(line)
	return len(c.text)
}

func (c *utf16LineCache) byteAt(line, col int) int {
	c.load(line)
	if col <= 0 {
		return 0
	}
	if c.ascii {
		return min(col, len(c.text))
	}
	if col >= len(c.units) {
		return len(c.text)
	}
	return c.units[col]
}

// resolveDecorations resolves items on side which into per-line byte pieces,
// sorted by (line, start) with ties broken by normalized original endpoints
// (outer first: earlier start, later end, then earlier item) so nested
// multiline decorations keep inner-over-outer precedence across line breaks.
func resolveDecorations(items []Decoration, which Side, lines []string, segs []segment) []decoPiece {
	if len(items) == 0 || len(lines) == 0 {
		return nil
	}
	isPatch := len(segs) > 0 && segs[0].patch
	cols := newUTF16LineCache(lines)
	var out []decoPiece

	for item, d := range items {
		if d.Side != which {
			continue
		}
		stylesText := d.Class != "" || !d.Style.IsZero() || syntax.KindNamed(string(d.Token)) != syntax.Plain
		stylesLine := d.LineClass != "" || !d.LineStyle.IsZero()
		if !stylesText && !stylesLine {
			continue
		}
		start, end := normalizedRange(d.Range)
		if end.Line < 0 {
			continue
		}
		if start.Line < 0 {
			start = Position{Line: 0, Column: 0}
		}
		if start.Column < 0 {
			start.Column = 0
		}
		if end.Column < 0 {
			end.Column = 0
		}
		first := start.Line
		last := end.Line
		// A range ending at a line's start covers the lines before it.
		if end.Column == 0 && end.Line > start.Line {
			last = end.Line - 1
		}

		emitLine := func(joinedLine, fileLine int) {
			from := 0
			if fileLine == first {
				from = cols.byteAt(joinedLine, start.Column)
			}
			to := cols.lineLen(joinedLine)
			if fileLine == end.Line {
				to = cols.byteAt(joinedLine, end.Column)
			}
			if from >= to && !stylesLine {
				return
			}
			out = append(out, decoPiece{
				line:  joinedLine,
				start: from,
				end:   max(to, from),
				item:  item,
			})
		}

		if !isPatch {
			lo, hi := max(first, 0), min(last, len(lines)-1)
			for line := lo; line <= hi; line++ {
				emitLine(line, line)
			}
			continue
		}
		if d.File == "" {
			continue
		}
		for _, s := range segs {
			if s.file.Path != d.File {
				continue
			}
			segAt, segLen, nums := s.newAt, s.newLen, s.newNums
			if which == Old {
				segAt, segLen, nums = s.oldAt, s.oldLen, s.oldNums
			}
			if segLen == 0 {
				continue
			}
			if nums == nil {
				lo, hi := max(first, 0), min(last, segLen-1)
				for fileLine := lo; fileLine <= hi; fileLine++ {
					emitLine(segAt+fileLine, fileLine)
				}
				continue
			}
			lo, _ := slices.BinarySearch(nums, first+1)
			for k := lo; k < len(nums) && nums[k]-1 <= last; k++ {
				emitLine(segAt+k, nums[k]-1)
			}
		}
	}

	slices.SortFunc(out, func(a, b decoPiece) int {
		if c := cmp.Compare(a.line, b.line); c != 0 {
			return c
		}
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		// Clipping to a line can make nested multiline ranges start at byte 0
		// on the same line; break ties by the original normalized endpoints so
		// outer ranges stay before inner ones across line breaks.
		sa, ea := normalizedRange(items[a.item].Range)
		sb, eb := normalizedRange(items[b.item].Range)
		if c := cmpPos(sa, sb); c != 0 {
			return c
		}
		if c := cmpPos(eb, ea); c != 0 {
			return c
		}
		return cmp.Compare(a.item, b.item)
	})
	return out
}

// resolveDecorations updates both sides' resolved pieces for the current texts
// and decorations.
func (v *dv) resolveDecorations() {
	if len(v.decorations) == 0 {
		v.decoOld, v.decoNew = nil, nil
		v.hasLineDeco.Set(false)
		return
	}
	v.decoOld = resolveDecorations(v.decorations, Old, v.m.old, v.segs)
	v.decoNew = resolveDecorations(v.decorations, New, v.m.new, v.segs)
	hasLine := false
	for i := range v.decorations {
		if v.decorations[i].LineClass != "" || !v.decorations[i].LineStyle.IsZero() {
			hasLine = true
			break
		}
	}
	v.hasLineDeco.Set(hasLine)
}

// lineDecorations returns the resolved pieces on joined line of side isOld,
// outer ones first, in O(log P) time via two binary searches.
func (v *dv) lineDecorations(isOld bool, line int) []decoPiece {
	pieces := v.decoNew
	if isOld {
		pieces = v.decoOld
	}
	if len(pieces) == 0 {
		return nil
	}
	from := sort.Search(len(pieces), func(i int) bool { return pieces[i].line >= line })
	if from >= len(pieces) || pieces[from].line != line {
		return nil
	}
	to := from + sort.Search(len(pieces)-from, func(i int) bool { return pieces[from+i].line > line })
	return pieces[from:to]
}

// lineDecoLook returns the combined LineClass and LineStyle of all decorations
// covering joined line on side isOld, outer ones first.
func (v *dv) lineDecoLook(isOld bool, line int) decoLook {
	pieces := v.lineDecorations(isOld, line)
	if len(pieces) == 0 {
		return decoLook{}
	}
	var out decoLook
	for _, p := range pieces {
		d := &v.decorations[p.item]
		if d.LineClass != "" {
			out.class = joinClasses(out.class, d.LineClass)
		}
		if !d.LineStyle.IsZero() {
			out.style = out.style.Merge(d.LineStyle)
		}
	}
	return out
}

// buildDecoratedSpans cuts text[from:to) at syntax tokens, inline marks and
// app decoration pieces, applying the innermost decoration's Token over the
// highlighter's and merging active decorations' Class and Style outer-first.
func buildDecoratedSpans(text string, toks []syntax.Tok, marks [][2]int, pieces []decoPiece, items []Decoration, palette *[syntax.Kinds]core.Style, word core.Style, from, to int) []core.Span {
	from = max(from, 0)
	to = min(to, len(text))
	if from >= to {
		return []core.Span{{Content: ""}}
	}

	// Collect all cut boundaries inside [from, to].
	var cutsBuf [32]int
	cuts := append(cutsBuf[:0], from, to)
	ti0 := sort.Search(len(toks), func(i int) bool { return toks[i].End > from })
	for i := ti0; i < len(toks) && toks[i].Start < to; i++ {
		if a := max(toks[i].Start, from); a > from {
			cuts = append(cuts, a)
		}
		if b := min(toks[i].End, to); b < to {
			cuts = append(cuts, b)
		}
	}
	mi0 := sort.Search(len(marks), func(i int) bool { return marks[i][1] > from })
	for i := mi0; i < len(marks) && marks[i][0] < to; i++ {
		if a := max(marks[i][0], from); a > from {
			cuts = append(cuts, a)
		}
		if b := min(marks[i][1], to); b < to {
			cuts = append(cuts, b)
		}
	}
	for _, p := range pieces {
		if p.start >= p.end || p.end <= from || p.start >= to {
			continue
		}
		if a := max(p.start, from); a > from {
			cuts = append(cuts, a)
		}
		if b := min(p.end, to); b < to {
			cuts = append(cuts, b)
		}
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)

	wordZero := word.IsZero()
	ti, mi := ti0, mi0
	pi := 0
	var open []decoPiece
	var prevItems []int
	var curItems []int
	prevKind := syntax.Plain
	prevMark := false
	hasPrev := false
	out := make([]core.Span, 0, len(cuts)-1)

	for i := 0; i+1 < len(cuts); i++ {
		a, b := cuts[i], cuts[i+1]
		if a >= b {
			continue
		}
		for ti < len(toks) && toks[ti].End <= a {
			ti++
		}
		for mi < len(marks) && marks[mi][1] <= a {
			mi++
		}
		for pi < len(pieces) && pieces[pi].start <= a {
			if pieces[pi].end > a {
				open = append(open, pieces[pi])
			}
			pi++
		}
		n := 0
		for _, p := range open {
			if p.end > a {
				open[n] = p
				n++
			}
		}
		open = open[:n]

		kind := syntax.Plain
		if ti < len(toks) && toks[ti].Start <= a {
			kind = toks[ti].Kind
		}
		inMark := !wordZero && mi < len(marks) && marks[mi][0] <= a
		curItems = curItems[:0]
		var class string
		var decoStyle core.Style
		for _, p := range open {
			curItems = append(curItems, p.item)
			d := &items[p.item]
			if k := syntax.KindNamed(string(d.Token)); k != syntax.Plain {
				kind = k
			}
			if d.Class != "" {
				class = joinClasses(class, d.Class)
			}
			if !d.Style.IsZero() {
				decoStyle = decoStyle.Merge(d.Style)
			}
		}
		content := expandTabs(text[a:b])
		if hasPrev && kind == prevKind && inMark == prevMark && slices.Equal(curItems, prevItems) {
			out[len(out)-1].Content += content
			continue
		}
		var style core.Style
		if kind != syntax.Plain {
			style = palette[kind]
		}
		if !decoStyle.IsZero() {
			style = style.Merge(decoStyle)
		}
		if inMark {
			style = style.Merge(word)
		}
		out = append(out, core.Span{Content: content, Class: class, Style: style})
		prevKind, prevMark, hasPrev = kind, inMark, true
		prevItems = append(prevItems[:0], curItems...)
	}
	if len(out) == 0 {
		return []core.Span{{Content: ""}}
	}
	return out
}
