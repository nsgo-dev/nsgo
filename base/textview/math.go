package textview

import (
	"strings"
	"unicode"
)

// Formulas are read as markdown-rs reads them (math_text and math_flow):
// dollars around TeX in text ($x$, $$x$$), and a block between fences of
// two or more dollars on lines of their own.

// parseInlineMath reads an inline $...$ or $$...$$ formula starting at src[pos].
// As in code spans, a line ending is a space, one space inside each end is
// dropped, and backslashes are TeX's. A pair of single dollars is prose
// ("costs $5 and $10") unless, as NSH decides, its TeX neither starts nor ends
// with a space once padded, and the second is not before a digit.
func parseInlineMath(src string, pos int) (tex string, end int, ok bool) {
	// A run starts at its first dollar, not inside a run that opened nothing.
	if pos > 0 && src[pos-1] == '$' && (pos < 2 || src[pos-2] != '\\') {
		return "", 0, false
	}
	n := dollarsStr(src, pos)
	if n == 0 {
		return "", 0, false
	}
	for i := pos + n; i < len(src); {
		if src[i] != '$' {
			i++
			continue
		}
		m := dollarsStr(src, i)
		if m != n {
			i += m
			continue
		}
		value := padding(src[pos+n : i])
		if n == 1 && (value == "" || isSpaceByte(value[0]) || isSpaceByte(value[len(value)-1]) ||
			i+m < len(src) && isDigit(src[i+m])) {
			return "", 0, false
		}
		return value, i + m, true
	}
	return "", 0, false
}

// parseMathBlockOpen reports whether line opens a $$+ display math block.
// Returns the leading indent, fence dollar count, and true on match.
func parseMathBlockOpen(line string) (indent, fence int, ok bool) {
	indent = leadingSpaces(line)
	if indent >= 4 {
		return 0, 0, false
	}
	rest := line[indent:]
	n := dollarsStr(rest, 0)
	if n < 2 || strings.IndexByte(rest[n:], '$') >= 0 {
		return 0, 0, false
	}
	return indent, n, true
}

// isMathBlockClose reports whether line closes a display math block with at
// least fence dollars and only trailing whitespace.
func isMathBlockClose(line string, fence int) bool {
	indent := leadingSpaces(line)
	if indent >= 4 {
		return false
	}
	rest := line[indent:]
	n := dollarsStr(rest, 0)
	return n >= fence && strings.TrimSpace(rest[n:]) == ""
}

// padding returns a formula's TeX with its line endings as spaces, and
// one space dropped from each end when both have one.
func padding(tex string) string {
	if strings.IndexByte(tex, '\n') >= 0 || strings.IndexByte(tex, '\r') >= 0 {
		var b strings.Builder
		b.Grow(len(tex))
		for i := 0; i < len(tex); i++ {
			switch tex[i] {
			case '\r':
				if i+1 < len(tex) && tex[i+1] == '\n' {
					i++
				}
				b.WriteByte(' ')
			case '\n':
				b.WriteByte(' ')
			default:
				b.WriteByte(tex[i])
			}
		}
		tex = b.String()
	}
	if len(tex) >= 2 && tex[0] == ' ' && tex[len(tex)-1] == ' ' && strings.Trim(tex, " ") != "" {
		tex = tex[1 : len(tex)-1]
	}
	return tex
}

// dollarsStr counts the dollars from at on.
func dollarsStr(line string, at int) int {
	n := 0
	for at+n < len(line) && line[at+n] == '$' {
		n++
	}
	return n
}

func isSpaceByte(c byte) bool { return c < 0x80 && unicode.IsSpace(rune(c)) }

// rewriteTeX rewrites TeX's own delimiters, which AI models often write
// formulas with, as dollars: \(…\) and \[…\] in text as $$…$$ (a pair
// of dollars, never prose), and \[…\] on lines of its own as a block
// between $$ fences. Markdown would read \( as an escaped parenthesis.
// Code, fenced or in text, is left as written.
func rewriteTeX(src string) string {
	return rewriteTeXBlanks(src, nil)
}

// rewriteTeXBlanks is rewriteTeX that also reports every line start after a
// blank line outside fenced code blocks via onBlank(srcAt, outAt), giving
// the matching byte offsets in src and in the returned string.
func rewriteTeXBlanks(src string, onBlank func(srcAt, outAt int)) string {
	if !strings.Contains(src, `\(`) && !strings.Contains(src, `\[`) {
		if onBlank != nil {
			scanFenceBlanks(src, onBlank)
		}
		return src
	}
	lines := sourceLines(src)
	var out strings.Builder
	out.Grow(len(src) + 16)
	// Where the lines of text not written out yet start, or -1: a formula
	// in text may run over a paragraph's lines.
	text := -1
	var fence byte
	var fenceLen int
	noDisplayEnd := 0
	for i := 0; i < len(lines); {
		l := lines[i]
		content := stripContainers(src[l.start:l.end])
		if fence != 0 {
			out.WriteString(src[l.start:l.next])
			if fenceCloses(content, fence, fenceLen) {
				fence = 0
			}
			i++
			continue
		}
		ch, n, opens := fenceOpens(content)
		blank := strings.TrimSpace(content) == ""
		display := strings.HasPrefix(content, `\[`)
		if (opens || blank || display) && text >= 0 {
			inlineTeX(&out, src[text:l.start])
			text = -1
		}
		if opens {
			fence, fenceLen = ch, n
		} else {
			if display {
				if last, ok := displayEnd(src, lines, i, &noDisplayEnd); ok {
					displayFormula(&out, src, lines, i, last)
					i = last + 1
					continue
				}
			}
			if !blank {
				if text < 0 {
					text = l.start
				}
				i++
				continue
			}
		}
		out.WriteString(src[l.start:l.next])
		if blank && l.end < len(src) && onBlank != nil {
			onBlank(l.next, out.Len())
		}
		i++
	}
	if text >= 0 {
		inlineTeX(&out, src[text:])
	}
	return out.String()
}

// scanFenceBlanks reports every line start after a blank line outside
// fenced code blocks, matching rewriteTeXBlanks when no TeX delimiters
// are present.
func scanFenceBlanks(src string, onBlank func(srcAt, outAt int)) {
	var fence byte
	var fenceLen int
	for start := 0; start < len(src); {
		end := strings.IndexByte(src[start:], '\n')
		ended := end >= 0
		if !ended {
			end = len(src)
		} else {
			end += start
		}
		next := end + 1
		content := stripContainers(src[start:end])
		if fence != 0 {
			if fenceCloses(content, fence, fenceLen) {
				fence = 0
			}
		} else if ch, n, opens := fenceOpens(content); opens {
			fence, fenceLen = ch, n
		} else if ended && strings.TrimSpace(content) == "" {
			onBlank(next, next)
		}
		start = next
	}
}

// sourceLine is a line of a source: its start, its end before the line
// ending, and where the next starts.
type sourceLine struct{ start, end, next int }

func sourceLines(src string) []sourceLine {
	if src == "" {
		return nil
	}
	lines := make([]sourceLine, 0, strings.Count(src, "\n")+1)
	for start := 0; start < len(src); {
		end := strings.IndexByte(src[start:], '\n')
		if end < 0 {
			end = len(src)
		} else {
			end += start
		}
		lines = append(lines, sourceLine{start, end, min(end+1, len(src))})
		start = end + 1
	}
	return lines
}

// displayEnd returns the line that ends the display formula line first
// opens: the first ending with \], before a blank line. noEnd caches the
// furthest line index known to contain no closing \] before a blank line or
// EOF, avoiding O(K^2) rescans across repeated unclosed \[ lines.
func displayEnd(src string, lines []sourceLine, first int, noEnd *int) (int, bool) {
	firstContent := strings.TrimRightFunc(stripContainers(src[lines[first].start:lines[first].end]), unicode.IsSpace)
	if len(firstContent) < 2 {
		return 0, false
	}
	rest := firstContent[2:]
	// \[x\] and more: a formula in text. Do not poison noEnd for single-line rejections.
	if strings.Contains(rest, `\]`) && !strings.HasSuffix(rest, `\]`) {
		return 0, false
	}
	if strings.HasSuffix(rest, `\]`) && !strings.HasSuffix(rest, `\\]`) {
		return first, true
	}
	if noEnd != nil && first < *noEnd {
		return 0, false
	}
	for i := first + 1; i < len(lines); i++ {
		content := strings.TrimRightFunc(stripContainers(src[lines[i].start:lines[i].end]), unicode.IsSpace)
		if content == "" {
			if noEnd != nil && i > *noEnd {
				*noEnd = i
			}
			return 0, false
		}
		if strings.HasSuffix(content, `\]`) && !strings.HasSuffix(content, `\\]`) {
			return i, true
		}
	}
	if noEnd != nil && len(lines) > *noEnd {
		*noEnd = len(lines)
	}
	return 0, false
}

// displayFormula writes lines first to last, a display formula, as a
// block between $$ fences.
func displayFormula(out *strings.Builder, src string, lines []sourceLine, first, last int) {
	line := src[lines[first].start:lines[first].end]
	opener := max(strings.Index(line, `\[`), 0)
	// The fences go where the formula's lines are: in the quote or list
	// item it is in, its marker as spaces, else it would start an item.
	prefix := []rune(line[:opener])
	for k, c := range prefix {
		if c != '>' && !unicode.IsSpace(c) {
			prefix[k] = ' '
		}
	}
	out.WriteString(line[:opener])
	out.WriteString("$$\n")
	for i := first; i <= last; i++ {
		body := src[lines[i].start:lines[i].end]
		if i == first {
			body = body[opener+2:]
		}
		if i == last {
			body = strings.TrimRightFunc(body, unicode.IsSpace)
			body = body[:len(body)-2]
		}
		if i == first {
			if body = strings.TrimSpace(body); body != "" {
				out.WriteString(string(prefix))
				out.WriteString(body)
				out.WriteByte('\n')
			}
		} else if strings.TrimSpace(stripContainers(body)) != "" {
			out.WriteString(strings.TrimRightFunc(body, unicode.IsSpace))
			out.WriteByte('\n')
		}
	}
	out.WriteString(string(prefix))
	out.WriteString("$$")
	if lines[last].end < len(src) {
		out.WriteByte('\n')
	}
}

// inlineTeX writes text, lines of a block, with its formulas \(…\) and
// \[…\] as $$…$$. Monotonic search cursors keep unclosed or rejected openers
// linear in len(text).
func inlineTeX(out *strings.Builder, text string) {
	if !strings.Contains(text, `\(`) && !strings.Contains(text, `\[`) {
		out.WriteString(text)
		return
	}
	code := newCodeCursor(text, false)
	texCache := newTexEndCache()
	dollarCur := newSearchCursor("$")
	blankCur := newSearchCursor("\n\n")
	copied := 0
	for i := 0; i < len(text); {
		if sp, ok := code.spanAt(i); ok && sp[0] == i {
			i = sp[1]
			continue
		}
		if code.open >= 0 && i >= code.open {
			break
		}
		if text[i] != '\\' {
			i++
			continue
		}
		if end, ok := texCache.end(text, i); ok {
			bodyStart, bodyEnd := i+2, end-2
			d := dollarCur.findFrom(text, bodyStart)
			hasDollar := d >= 0 && d < bodyEnd
			bl := blankCur.findFrom(text, bodyStart)
			hasBlank := bl >= 0 && bl < bodyEnd
			// Dollars inside would end the formula early; a blank line
			// ends the paragraph.
			if !hasDollar && !hasBlank {
				body := text[bodyStart:bodyEnd]
				if strings.TrimSpace(body) != "" {
					out.WriteString(text[copied:i])
					out.WriteString("$$" + body + "$$")
					copied, i = end, end
					continue
				}
			}
		}
		// An escape: the escaped character is no delimiter.
		i += 2
	}
	out.WriteString(text[copied:])
}

// searchCursor caches the next occurrence of needle at or after a monotonic
// scan offset so repeated forward scans stay O(N) total.
type searchCursor struct {
	needle string
	from   int
	found  int // -2 uninitialized, -1 not found at or after from
}

func newSearchCursor(needle string) searchCursor {
	return searchCursor{needle: needle, found: -2}
}

func (c *searchCursor) findFrom(text string, at int) int {
	if c.found != -2 && at >= c.from {
		if c.found < 0 || c.found >= at {
			return c.found
		}
	}
	c.from = at
	if i := strings.Index(text[at:], c.needle); i >= 0 {
		c.found = at + i
	} else {
		c.found = -1
	}
	return c.found
}

// texEndCache memoizes monotonic forward searches for \) and \] closers.
type texEndCache struct {
	paren   searchCursor
	bracket searchCursor
}

func newTexEndCache() texEndCache {
	return texEndCache{
		paren:   newSearchCursor(`\)`),
		bracket: newSearchCursor(`\]`),
	}
}

func (c *texEndCache) end(text string, at int) (int, bool) {
	if at+1 >= len(text) {
		return 0, false
	}
	var cur *searchCursor
	switch text[at+1] {
	case '(':
		cur = &c.paren
	case '[':
		cur = &c.bracket
	default:
		return 0, false
	}
	i := cur.findFrom(text, at+2)
	if i < 0 {
		return 0, false
	}
	return i + 2, true
}

// texEnd returns the end, after its closer, of the TeX formula that \(
// or \[ opens at at, and false when nothing closes it.
func texEnd(text string, at int) (int, bool) {
	if at+1 >= len(text) {
		return 0, false
	}
	var closer string
	switch text[at+1] {
	case '(':
		closer = `\)`
	case '[':
		closer = `\]`
	default:
		return 0, false
	}
	i := strings.Index(text[at+2:], closer)
	if i < 0 {
		return 0, false
	}
	return at + 2 + i + 2, true
}
