package harmonyos

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// hasTab reports whether s contains a horizontal tab character.
func hasTab(s string) bool { return strings.IndexByte(s, '\t') >= 0 }

// tabStopWidth returns the width of eight spaces in style's own font, letter
// spacing included, matching CSS's default tab-size: 8. Non-positive spaced
// widths clamp to 0.
func tabStopWidth(style driver.TextStyle, raw rawMeasurer) driver.Points {
	base := driver.TextStyle{Font: normalizeMeasureFont(style.Font)}
	eight := raw("0        0", base, driver.Auto).Width - raw("00", base, driver.Auto).Width
	if eight < 0 {
		eight = 0
	}
	stop := eight + 8*style.LetterSpacing
	if stop <= 0 {
		return 0
	}
	return stop
}

// tabAdvance returns how far a tab starting at distance x from the line's
// leading edge advances to reach the next multiple of tabStop.
func tabAdvance(x, tabStop driver.Points) driver.Points {
	if tabStop <= 0 {
		return 0
	}
	stop := driver.Points((math.Floor(float64(x)/float64(tabStop)+1e-6) + 1) * float64(tabStop))
	return stop - x
}

// tabSegmentWidth measures a non-tab text slice in style (with letter spacing),
// bracketing strings with leading or trailing whitespace so ArkUI does not trim
// them.
func tabSegmentWidth(s string, style driver.TextStyle, raw rawMeasurer) driver.Points {
	if s == "" {
		return 0
	}
	base := driver.TextStyle{Font: normalizeMeasureFont(style.Font)}
	var w driver.Points
	if strings.TrimSpace(s) != s {
		w = raw("0"+s+"0", base, driver.Auto).Width - raw("00", base, driver.Auto).Width
		if w < 0 {
			w = 0
		}
	} else {
		w = raw(s, base, driver.Auto).Width
	}
	return w + style.LetterSpacing*driver.Points(utf8.RuneCountInString(s))
}

// tabLineHeight returns a style's single-line box height via raw.
func tabLineHeight(style driver.TextStyle, raw rawMeasurer) driver.Points {
	if style.LineHeight > 0 {
		return style.LineHeight
	}
	base := driver.TextStyle{Font: normalizeMeasureFont(style.Font)}
	if h := raw("A", base, driver.Auto).Height; h > 0 {
		return h
	}
	return base.Font.Size * 1.2
}

type tabRunStyle struct {
	style      driver.TextStyle
	lineHeight driver.Points
	ascent     driver.Points
	descent    driver.Points
	xHeight    driver.Points
	capHeight  driver.Points
	hidden     bool
	keepAll    bool
	background driver.TextBackground
}

func (r *tabRunStyle) above() driver.Points {
	return r.lineHeight/2 + (r.ascent-r.descent)/2
}

func newTabRunStyle(st, base driver.TextStyle, hidden bool, bg driver.TextBackground, raw rawMeasurer) tabRunStyle {
	f := st.Font
	if f.Size == 0 {
		f.Size = base.Font.Size
	}
	if f.Weight == 0 {
		f.Weight = base.Font.Weight
	}
	if f.Family == "" {
		f.Family = base.Font.Family
	}
	if f.Language == "" {
		f.Language = base.Font.Language
	}
	st.Font = normalizeMeasureFont(f)
	if !hidden && st.Color == 0 {
		st.Color = base.Color
	}
	if st.LineHeight == 0 {
		st.LineHeight = base.LineHeight
	}
	if hidden {
		bg = driver.TextBackground{}
	}
	lh := tabLineHeight(st, raw)
	sz := st.Font.Size
	return tabRunStyle{
		style:      st,
		lineHeight: lh,
		ascent:     0.8 * sz,
		descent:    0.2 * sz,
		xHeight:    0.5 * sz,
		capHeight:  0.7 * sz,
		hidden:     hidden,
		keepAll:    driver.KeepAllWords(st.Font.Language),
		background: bg,
	}
}

type tabSegment struct {
	start, end int
	style      int
	width      driver.Points
	tab        bool
	attachment bool
}

type tabPiece struct {
	segments []tabSegment
	width    driver.Points
	trimmed  driver.Points
	blank    bool
}

type tabLine struct {
	segments []tabSegment
	width    driver.Points
	trimmed  driver.Points
	lead     driver.Points
	para     int
	start    int
	end      int
	cut      bool
}

// tabRun is one positioned run of a tabbed text on HarmonyOS, emitted to
// SpanTextView with explicit coordinates and zero raw '\t' characters. When
// text is empty and background.Color != 0, it paints only a span background
// box across a tab advance.
type tabRun struct {
	text       string
	x, y, w, h driver.Points
	style      driver.TextStyle
	hidden     bool
	background driver.TextBackground
}

// tabLayout is the laid-out form of a HarmonyOS text containing tabs: Measure,
// Layout, TextLines, Carets, and ArkUI SpanTextView all read from it so
// measurement and rendering agree exactly.
type tabLayout struct {
	size   driver.Size
	runs   []tabRun
	lines  []driver.TextLine
	carets driver.LazyCarets
}

func (*tabLayout) Retain()                               {}
func (*tabLayout) Release()                              {}
func (l *tabLayout) TextLines() []driver.TextLine        { return l.lines }
func (l *tabLayout) HitTest(p driver.Point) driver.Caret { return l.carets.HitTest(p) }
func (l *tabLayout) CaretRect(c driver.Caret) (driver.Bounds, bool) {
	return l.carets.CaretRect(c)
}
func (l *tabLayout) RangeRects(start, end int, out []driver.Bounds) []driver.Bounds {
	return l.carets.RangeRects(start, end, out)
}

type tabPrepared struct {
	t          driver.AttributedText
	raw        rawMeasurer
	styles     []tabRunStyle
	tabStop    driver.Points
	paragraphs [][]tabPiece
	starts     []int
	advances   []driver.Points
	styleAt    func(int) int
}

const tabEllipsis = "…"

func prepareTabbed(t *driver.AttributedText, raw rawMeasurer) *tabPrepared {
	p := &tabPrepared{t: *t, raw: raw}
	baseStyle := t.Style
	baseStyle.Font = normalizeMeasureFont(baseStyle.Font)
	p.styles = append(p.styles, newTabRunStyle(baseStyle, baseStyle, false, driver.TextBackground{}, raw))
	p.tabStop = tabStopWidth(baseStyle, raw)

	spanStyle := make([]int, len(t.Spans))
	for k, sp := range t.Spans {
		st := newTabRunStyle(sp.Style, baseStyle, sp.Hidden, sp.Background, raw)
		spanStyle[k] = len(p.styles)
		for i := range p.styles {
			if sameTabRunStyle(p.styles[i].style, st.style) &&
				p.styles[i].hidden == st.hidden &&
				p.styles[i].background == st.background {
				spanStyle[k] = i
				break
			}
		}
		if spanStyle[k] == len(p.styles) {
			p.styles = append(p.styles, st)
		}
	}
	p.styleAt = func(i int) int {
		for k, sp := range t.Spans {
			if i >= sp.Start && i < sp.End {
				return spanStyle[k]
			}
		}
		return 0
	}

	// Split at explicit line breaks (\r\n, \n, \r) preserving exact byte offsets.
	text := t.Text
	pos := 0
	for {
		end := pos
		next := len(text)
		found := false
		for end < len(text) {
			if text[end] == '\n' {
				next = end + 1
				found = true
				break
			}
			if text[end] == '\r' {
				if end+1 < len(text) && text[end+1] == '\n' {
					next = end + 2
				} else {
					next = end + 1
				}
				found = true
				break
			}
			end++
		}
		para := text[pos:end]
		p.starts = append(p.starts, pos)
		keepAll := func(i int) bool { return p.styles[p.styleAt(pos+i)].keepAll }
		var pieces []tabPiece
		for _, b := range tabBreaks(para, keepAll) {
			var pc tabPiece
			for i := b[0]; i < b[1]; {
				r, n := utf8.DecodeRuneInString(para[i:])
				at := pos + i
				st := p.styleAt(at)
				switch {
				case r == driver.AttachmentRune:
					pc.segments = append(pc.segments, tabSegment{start: at, end: at + n, style: st, attachment: true})
				case r == '\t':
					pc.segments = append(pc.segments, tabSegment{start: at, end: at + n, style: st, tab: true})
				default:
					if last := len(pc.segments) - 1; last >= 0 && pc.segments[last].style == st && !pc.segments[last].tab && !pc.segments[last].attachment {
						pc.segments[last].end = at + n
					} else {
						pc.segments = append(pc.segments, tabSegment{start: at, end: at + n, style: st})
					}
				}
				i += n
			}
			p.finishPiece(&pc)
			pieces = append(pieces, pc)
		}
		p.paragraphs = append(p.paragraphs, pieces)
		if !found {
			break
		}
		pos = next
	}

	if t.Style.LineBreak != 0 {
		p.measureCharacters()
	}
	return p
}

func (p *tabPrepared) segWidth(stIdx int, s string) driver.Points {
	return tabSegmentWidth(s, p.styles[stIdx].style, p.raw)
}

func (p *tabPrepared) finishPiece(pc *tabPiece) {
	pc.width = 0
	pc.trimmed = 0
	pc.blank = true
	lastVisible := -1
	for k := len(pc.segments) - 1; k >= 0; k-- {
		sg := &pc.segments[k]
		if sg.tab || sg.attachment {
			continue
		}
		if strings.TrimRightFunc(p.t.Text[sg.start:sg.end], unicode.IsSpace) != "" {
			lastVisible = k
			break
		}
	}
	if lastVisible >= 0 {
		pc.blank = false
	}
	for k := range pc.segments {
		sg := &pc.segments[k]
		if !sg.tab && !sg.attachment && sg.width == 0 && sg.end > sg.start {
			sg.width = p.segWidth(sg.style, p.t.Text[sg.start:sg.end])
		}
		if k < lastVisible {
			pc.trimmed += sg.width
		} else if k == lastVisible {
			pc.trimmed += p.segWidth(sg.style, strings.TrimRightFunc(p.t.Text[sg.start:sg.end], unicode.IsSpace))
		}
		pc.width += sg.width
	}
}

func tabCJK(r rune) bool {
	return r >= 0x2E80 && r <= 0x9FFF || r >= 0xAC00 && r <= 0xD7AF || r >= 0xF900 && r <= 0xFAFF ||
		r >= 0xFE30 && r <= 0xFE4F || r >= 0xFF00 && r <= 0xFFEF || r >= 0x20000 && r <= 0x3FFFF
}

func tabBreaks(s string, keepAll func(int) bool) [][2]int {
	var out [][2]int
	start, spaces := 0, false
	for i, r := range s {
		switch {
		case r == driver.AttachmentRune || tabCJK(r) && (keepAll == nil || !keepAll(i)):
			if i > start {
				out = append(out, [2]int{start, i})
			}
			out = append(out, [2]int{i, i + utf8.RuneLen(r)})
			start, spaces = i+utf8.RuneLen(r), false
		case unicode.IsSpace(r):
			spaces = true
		case spaces:
			out = append(out, [2]int{start, i})
			start, spaces = i, false
		}
	}
	if start < len(s) || len(out) == 0 {
		out = append(out, [2]int{start, len(s)})
	}
	return out
}

func (p *tabPrepared) measureCharacters() {
	text := p.t.Text
	p.advances = make([]driver.Points, len(text)+1)
	word := func(from, to int) {
		if from >= to {
			return
		}
		stIdx := p.styleAt(from)
		var sum driver.Points
		for _, c := range driver.LineUnits(driver.LineBreakAnywhere, text[from:to]) {
			w := p.segWidth(stIdx, text[from+c[0]:from+c[1]])
			p.advances[from+c[0]] = w
			sum += w
		}
		if sum <= 0 {
			return
		}
		scale := p.segWidth(stIdx, text[from:to]) / sum
		for i := from; i < to; i++ {
			p.advances[i] *= scale
		}
	}
	from := 0
	for i, r := range text {
		if i > from && p.styleAt(i) != p.styleAt(from) {
			word(from, i)
			from = i
		}
		if r != driver.AttachmentRune && !driver.BreakingSpace(r) {
			continue
		}
		word(from, i)
		from = i + utf8.RuneLen(r)
		if r != driver.AttachmentRune && r != '\n' && r != '\r' && r != '\t' {
			p.advances[i] = p.segWidth(p.styleAt(i), text[i:from])
		}
	}
	word(from, len(text))
}

func (p *tabPrepared) brokenLines(maxWidth driver.Points) []tabLine {
	text, indent := p.t.Text, max(p.t.Style.Indent, 0)
	if !maxWidth.IsAuto() {
		maxWidth += 0.01
	}
	var out []tabLine
	para := 0
	for _, w := range driver.WrapText(p.t.Style.LineBreak, text, p.advances[:len(text)], maxWidth, indent, p.tabStop, 0) {
		for para+1 < len(p.starts) && p.starts[para+1] <= w.Start {
			para++
		}
		ln := tabLine{para: para, start: w.Start, end: w.End}
		if w.First {
			ln.lead = indent
		}
		if w.Hard {
			ln.end = w.Start + len(strings.TrimRight(text[w.Start:w.End], "\r\n\v\f\u0085\u2028\u2029"))
		}
		for i, r := range text[ln.start:ln.end] {
			at, n := ln.start+i, utf8.RuneLen(r)
			st := p.styleAt(at)
			switch {
			case r == '\t':
				width := tabAdvance(ln.lead+ln.width, p.tabStop)
				ln.segments = append(ln.segments, tabSegment{start: at, end: at + n, style: st, width: width, tab: true})
				ln.width += width
				if at < w.Content {
					ln.trimmed = ln.width
				}
			case r == driver.AttachmentRune:
				ln.segments = append(ln.segments, tabSegment{start: at, end: at + n, style: st, attachment: true})
			default:
				width := p.advances[at]
				if last := len(ln.segments) - 1; last >= 0 && !ln.segments[last].tab && !ln.segments[last].attachment && ln.segments[last].style == st {
					ln.segments[last].end = at + n
					ln.segments[last].width += width
				} else {
					ln.segments = append(ln.segments, tabSegment{start: at, end: at + n, style: st, width: width})
				}
				ln.width += width
				if at < w.Content {
					ln.trimmed = ln.width
				}
			}
		}
		out = append(out, ln)
	}
	return out
}

func (p *tabPrepared) lines(maxWidth driver.Points) []tabLine {
	if p.advances != nil {
		return p.limitLines(p.brokenLines(maxWidth))
	}
	limit := !maxWidth.IsAuto() && maxWidth > 0
	indent := max(p.t.Style.Indent, 0)
	var out []tabLine
	for k, pieces := range p.paragraphs {
		ln := tabLine{para: k, start: p.starts[k], end: p.starts[k], lead: indent}
		push := func() {
			out = append(out, ln)
			ln = tabLine{para: k, start: ln.end, end: ln.end}
		}
		for _, pc := range pieces {
			if limit && len(ln.segments) > 0 && ln.lead+ln.width+pc.trimmed > maxWidth+0.01 {
				push()
			}
			if limit && len(ln.segments) == 0 && ln.lead+pc.trimmed > maxWidth+0.01 {
				for _, part := range p.split(pc, maxWidth-ln.lead, maxWidth) {
					if len(ln.segments) > 0 {
						push()
					}
					ln.add(p, part)
				}
				continue
			}
			ln.add(p, pc)
		}
		out = append(out, ln)
	}
	return p.limitLines(out)
}

func (p *tabPrepared) limitLines(out []tabLine) []tabLine {
	if n := p.t.MaxLines; n > 0 && len(out) > n {
		out = out[:n]
		out[n-1].cut = true
	}
	return out
}

func (ln *tabLine) add(p *tabPrepared, pc tabPiece) {
	if len(pc.segments) == 0 {
		return
	}
	if len(ln.segments) == 0 {
		ln.start = pc.segments[0].start
	}
	if !pc.blank {
		ln.trimmed = ln.width + pc.trimmed
	}
	for _, sg := range pc.segments {
		if sg.tab {
			sg.width = tabAdvance(ln.lead+ln.width, p.tabStop)
		}
		ln.segments = append(ln.segments, sg)
		ln.width += sg.width
	}
	ln.end = pc.segments[len(pc.segments)-1].end
}

func (p *tabPrepared) split(pc tabPiece, first, maxWidth driver.Points) []tabPiece {
	var out []tabPiece
	var cur tabPiece
	room := func() driver.Points {
		if len(out) == 0 {
			return first
		}
		return maxWidth
	}
	flush := func() {
		if len(cur.segments) > 0 {
			p.finishPiece(&cur)
			out, cur = append(out, cur), tabPiece{}
		}
	}
	for _, sg := range pc.segments {
		if sg.tab || sg.attachment {
			cur.segments = append(cur.segments, sg)
			continue
		}
		for i := sg.start; i < sg.end; {
			_, n := utf8.DecodeRuneInString(p.t.Text[i:])
			w := p.segWidth(sg.style, p.t.Text[i:i+n])
			if len(cur.segments) > 0 && cur.width+w > room()+0.01 {
				flush()
			}
			if last := len(cur.segments) - 1; last >= 0 && cur.segments[last].style == sg.style && !cur.segments[last].tab && !cur.segments[last].attachment {
				cur.segments[last].end = i + n
				cur.segments[last].width += w
			} else {
				cur.segments = append(cur.segments, tabSegment{start: i, end: i + n, style: sg.style, width: w})
			}
			cur.width += w
			i += n
		}
	}
	flush()
	return out
}

func (p *tabPrepared) lineMetrics(ln *tabLine) (height, baseline driver.Points) {
	var above, below driver.Points
	for _, sg := range ln.segments {
		st := &p.styles[sg.style]
		above, below = max(above, st.above()), max(below, st.lineHeight-st.above())
	}
	if above+below <= 0 {
		st := &p.styles[0]
		return st.lineHeight, st.above()
	}
	return above + below, above
}

func (p *tabPrepared) lineStart(width, box driver.Points) driver.Points {
	align := p.t.Style.Align
	if p.t.Style.RTL {
		switch align {
		case driver.TextAlignStart, driver.TextAlignJustify:
			align = driver.TextAlignEnd
		case driver.TextAlignEnd:
			align = driver.TextAlignStart
		}
	}
	switch align {
	case driver.TextAlignCenter:
		return (box - width) / 2
	case driver.TextAlignEnd, driver.TextAlignRight:
		return box - width
	}
	return 0
}

func (p *tabPrepared) cutHeadMiddle(lines []tabLine, maxWidth driver.Points) (*driver.AttributedText, bool) {
	if p.t.Ellipsize != driver.EllipsizeHead && p.t.Ellipsize != driver.EllipsizeMiddle {
		return nil, false
	}
	fits := func(c *driver.AttributedText) bool {
		if strings.ContainsAny(c.Text, "\n\r") {
			return false
		}
		if maxWidth.IsAuto() || maxWidth <= 0 {
			return true
		}
		return layoutTabbedText(c, driver.Auto, driver.Auto, p.raw).size.Width <= maxWidth+0.01
	}
	var cut driver.AttributedText
	if p.t.MaxLines == 1 {
		cut = p.t.CutToFit(fits)
	} else {
		cut = p.t.CutRest(lines[len(lines)-1].start, fits)
	}
	return &cut, true
}

func (p *tabPrepared) truncateTail(ln *tabLine, maxWidth driver.Points) {
	limit := !maxWidth.IsAuto() && maxWidth > 0
	if limit {
		maxWidth -= ln.lead
	}
	var rest []tabSegment
	if ln.para >= 0 && ln.para < len(p.paragraphs) {
		for _, pc := range p.paragraphs[ln.para] {
			for _, sg := range pc.segments {
				if sg.end <= ln.start {
					continue
				}
				if sg.start < ln.start && !sg.tab && !sg.attachment {
					sg.start = ln.start
					sg.width = p.segWidth(sg.style, p.t.Text[sg.start:sg.end])
				}
				rest = append(rest, sg)
			}
		}
	}
	var kept []tabSegment
	var x driver.Points
	for _, sg := range rest {
		if sg.attachment {
			kept = append(kept, sg)
			continue
		}
		ew := p.segWidth(sg.style, tabEllipsis)
		if sg.tab {
			w := tabAdvance(ln.lead+x, p.tabStop)
			if limit && x+w+ew > maxWidth+0.01 {
				break
			}
			sg.width = w
			kept = append(kept, sg)
			x += w
			continue
		}
		if !limit || x+sg.width+ew <= maxWidth+0.01 {
			kept = append(kept, sg)
			x += sg.width
			continue
		}
		bestEnd := sg.start
		var bestW driver.Points
		for i := sg.start; i < sg.end; {
			_, n := utf8.DecodeRuneInString(p.t.Text[i:])
			w := p.segWidth(sg.style, p.t.Text[sg.start:i+n])
			if x+w+ew > maxWidth+0.01 {
				break
			}
			bestEnd, bestW = i+n, w
			i += n
		}
		if bestEnd > sg.start {
			sg.end, sg.width = bestEnd, bestW
			kept = append(kept, sg)
			x += bestW
		}
		break
	}
	for len(kept) > 0 {
		sg := &kept[len(kept)-1]
		if sg.attachment {
			kept = kept[:len(kept)-1]
			continue
		}
		if sg.tab {
			x -= sg.width
			kept = kept[:len(kept)-1]
			continue
		}
		trimmed := strings.TrimRightFunc(p.t.Text[sg.start:sg.end], unicode.IsSpace)
		if len(trimmed) == sg.end-sg.start {
			break
		}
		x -= sg.width
		if len(trimmed) == 0 {
			kept = kept[:len(kept)-1]
			continue
		}
		sg.end = sg.start + len(trimmed)
		sg.width = p.segWidth(sg.style, trimmed)
		x += sg.width
		break
	}
	ellStyle := 0
	end := ln.start
	if n := len(kept); n > 0 {
		ellStyle = kept[n-1].style
		end = kept[n-1].end
	} else if len(rest) > 0 {
		ellStyle = rest[0].style
	}
	if p.styles[ellStyle].hidden {
		ellStyle = 0
	}
	ew := p.segWidth(ellStyle, tabEllipsis)
	kept = append(kept, tabSegment{start: -1, end: end, style: ellStyle, width: ew})
	ln.segments = kept
	ln.width = x + ew
	ln.trimmed = ln.width
	ln.end = end
}

// layoutTabbedText lays out t with tab stops every eight spaces of t's own font
// (letter spacing included), using raw for host text metrics.
func layoutTabbedText(t *driver.AttributedText, maxWidth, boxWidth driver.Points, raw rawMeasurer) *tabLayout {
	p := prepareTabbed(t, raw)
	lines := p.lines(maxWidth)
	if n := len(lines); n > 0 && lines[n-1].cut {
		if cut, ok := p.cutHeadMiddle(lines, maxWidth); ok {
			return layoutTabbedText(cut, maxWidth, boxWidth, raw)
		}
		if p.t.Ellipsize != driver.EllipsizeClip {
			p.truncateTail(&lines[n-1], maxWidth)
		}
	}

	var measured driver.Size
	heights := make([]driver.Points, len(lines))
	baselines := make([]driver.Points, len(lines))
	for i := range lines {
		h, base := p.lineMetrics(&lines[i])
		heights[i], baselines[i] = h, base
		measured.Width = max(measured.Width, lines[i].lead+lines[i].trimmed)
		measured.Height += h
	}
	measured.Width = driver.Points(math.Ceil(float64(measured.Width)*100-0.001) / 100)

	alignWidth := boxWidth
	if alignWidth.IsAuto() || alignWidth <= 0 {
		alignWidth = measured.Width
	}

	l := &tabLayout{size: measured}
	var y driver.Points
	baseStyle := p.styles[0]
	for i := range lines {
		ln := &lines[i]
		h, base := heights[i], baselines[i]
		x := p.lineStart(ln.lead+ln.trimmed, alignWidth)
		if !p.t.Style.RTL {
			x += ln.lead
		}
		cx := x
		lineEnd := x + ln.trimmed
		lineRunStart := len(l.runs)
		canMerge := false
		for _, sg := range ln.segments {
			if sg.attachment {
				canMerge = false
				continue
			}
			st := &p.styles[sg.style]
			ry := y + base - st.above()
			bg := st.background
			if sg.tab {
				if !st.hidden && bg.Color != 0 {
					right := min(cx+sg.width, lineEnd)
					if right > cx {
						l.runs = append(l.runs, tabRun{
							x: cx, y: ry, w: right - cx, h: st.lineHeight,
							style: st.style, background: bg,
						})
					}
				}
				cx += sg.width
				canMerge = false
				continue
			}
			if st.hidden {
				cx += sg.width
				canMerge = false
				continue
			}
			text := tabEllipsis
			if sg.start >= 0 {
				text = p.t.Text[sg.start:sg.end]
			}
			if canMerge && len(l.runs) > lineRunStart &&
				l.runs[len(l.runs)-1].text != "" &&
				l.runs[len(l.runs)-1].y == ry &&
				l.runs[len(l.runs)-1].h == st.lineHeight &&
				l.runs[len(l.runs)-1].background == bg &&
				sameTabRunStyle(l.runs[len(l.runs)-1].style, st.style) &&
				absPts(l.runs[len(l.runs)-1].x+l.runs[len(l.runs)-1].w-cx) < 0.5 {
				l.runs[len(l.runs)-1].text += text
				l.runs[len(l.runs)-1].w += sg.width
			} else {
				l.runs = append(l.runs, tabRun{
					text: text, x: cx, y: ry, w: sg.width, h: st.lineHeight,
					style: st.style, background: bg,
				})
			}
			canMerge = true
			cx += sg.width
		}
		for len(l.runs) > lineRunStart {
			last := &l.runs[len(l.runs)-1]
			if last.text == "" {
				break
			}
			trimmed := strings.TrimRightFunc(last.text, unicode.IsSpace)
			if trimmed == last.text {
				break
			}
			if trimmed == "" {
				l.runs = l.runs[:len(l.runs)-1]
				continue
			}
			last.text = trimmed
			last.w = tabSegmentWidth(trimmed, last.style, p.raw)
			break
		}
		l.lines = append(l.lines, driver.TextLine{
			Start:     ln.start,
			End:       ln.end,
			Bounds:    driver.Bounds{Origin: driver.Point{X: x, Y: y}, Size: driver.Size{Width: ln.trimmed, Height: h}},
			Ascender:  base,
			Descender: h - base,
			CapHeight: baseStyle.capHeight,
			XHeight:   baseStyle.xHeight,
		})
		y += h
	}
	l.carets.Set(func() driver.CaretLayout { return p.carets(lines, l.lines) })
	return l
}

func (p *tabPrepared) carets(lines []tabLine, boxes []driver.TextLine) driver.CaretLayout {
	text := p.t.Text
	units := func(i int) int { return driver.UTF16Len(text[:min(i, len(text))]) }
	out := make(driver.CaretLayout, len(lines))
	for i, ln := range lines {
		end := len(text)
		if i+1 < len(lines) {
			end = lines[i+1].start
		}
		cl := driver.CaretLine{Start: units(ln.start), End: units(end), Box: boxes[i].Bounds}
		x := boxes[i].Bounds.Origin.X
		for _, sg := range ln.segments {
			if sg.start < 0 {
				continue
			}
			if sg.tab || sg.attachment {
				r, _ := utf8.DecodeRuneInString(text[sg.start:sg.end])
				u := units(sg.start)
				cl.Clusters = append(cl.Clusters, driver.CaretCluster{
					Start: u, End: u + driver.UTF16Len(string(r)),
					Left: x, Right: x + sg.width,
				})
				x += sg.width
				continue
			}
			segStart := x
			var sum driver.Points
			first := len(cl.Clusters)
			for k, r := range text[sg.start:sg.end] {
				at := sg.start + k
				w := p.segWidth(sg.style, string(r))
				u := units(at)
				cl.Clusters = append(cl.Clusters, driver.CaretCluster{
					Start: u, End: u + driver.UTF16Len(string(r)),
					Left: x, Right: x + w,
				})
				x += w
				sum += w
			}
			if sum > 0 && absPts(sum-sg.width) > 0.01 {
				scale := sg.width / sum
				cx := segStart
				for j := first; j < len(cl.Clusters); j++ {
					w := (cl.Clusters[j].Right - cl.Clusters[j].Left) * scale
					cl.Clusters[j].Left = cx
					cl.Clusters[j].Right = cx + w
					cx += w
				}
			}
			x = segStart + sg.width
		}
		out[i] = cl
	}
	return out
}

func sameTabRunStyle(a, b driver.TextStyle) bool {
	return a.Font.Family == b.Font.Family &&
		a.Font.Size == b.Font.Size &&
		a.Font.Weight == b.Font.Weight &&
		a.Font.Italic == b.Font.Italic &&
		a.Font.Language == b.Font.Language &&
		a.Color == b.Color &&
		a.LineHeight == b.LineHeight &&
		a.LetterSpacing == b.LetterSpacing &&
		a.Decoration == b.Decoration &&
		a.DecorationStyle == b.DecorationStyle &&
		a.DecorationColor == b.DecorationColor &&
		a.DecorationThickness == b.DecorationThickness &&
		a.UnderlineOffset == b.UnderlineOffset
}

func absPts(v driver.Points) driver.Points {
	if v < 0 {
		return -v
	}
	return v
}
