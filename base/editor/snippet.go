package editor

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// snippet is an LSP snippet parsed: its text, every placeholder's default
// in place, and the placeholders as byte ranges of it.
//
// The syntax is the subset language servers send: $n, ${n},
// ${n:default}, choices (${n|one,two|}), variables ($VAR, ${VAR},
// ${VAR:default}), $0 and the escapes \$, \} and \\. A choice inserts its
// first text, a variable its default or nothing, a nested placeholder its
// default; a malformed construct stays as written.
type snippet struct {
	text         string
	placeholders []placeholder
}

type placeholder struct {
	number     int
	start, end int
}

func parseSnippet(source string) snippet {
	source = strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
	p := snippetParser{src: source}
	p.any(false)
	return snippet{text: p.text.String(), placeholders: p.placeholders}
}

// hasFinal reports whether the snippet has an explicit $0.
func (s snippet) hasFinal() bool {
	return slices.ContainsFunc(s.placeholders, func(p placeholder) bool { return p.number == 0 })
}

// stops are the tab stops in the order Tab takes them: by number, $0
// last, each one every placeholder of that number; without $0, an empty
// last stop at the text's end. None without placeholders.
func (s snippet) stops() [][][2]int {
	type group struct {
		number int
		ranges [][2]int
	}
	var groups []group
	for _, p := range s.placeholders {
		i := slices.IndexFunc(groups, func(g group) bool { return g.number == p.number })
		if i < 0 {
			groups = append(groups, group{number: p.number})
			i = len(groups) - 1
		}
		groups[i].ranges = append(groups[i].ranges, [2]int{p.start, p.end})
	}
	if len(groups) == 0 {
		return nil
	}
	final := s.hasFinal()
	slices.SortStableFunc(groups, func(a, b group) int {
		if (a.number == 0) != (b.number == 0) {
			if a.number == 0 {
				return 1
			}
			return -1
		}
		return cmp.Compare(a.number, b.number)
	})
	out := make([][][2]int, 0, len(groups)+1)
	for _, g := range groups {
		out = append(out, g.ranges)
	}
	if !final {
		out = append(out, [][2]int{{len(s.text), len(s.text)}})
	}
	return out
}

type snippetParser struct {
	src          string
	at           int
	text         strings.Builder
	placeholders []placeholder
}

func (p *snippetParser) peek() (byte, bool) {
	if p.at < len(p.src) {
		return p.src[p.at], true
	}
	return 0, false
}

// any reads text, placeholders and escapes to the end or, with
// stopAtBrace, to the } closing the placeholder being read.
func (p *snippetParser) any(stopAtBrace bool) {
	for p.at < len(p.src) {
		switch c := p.src[p.at]; {
		case c == '}' && stopAtBrace:
			return
		case c == '\\':
			p.escape()
		case c == '$':
			p.dollar()
		default:
			p.rune()
		}
	}
}

func (p *snippetParser) rune() {
	_, n := utf8.DecodeRuneInString(p.src[p.at:])
	p.text.WriteString(p.src[p.at : p.at+n])
	p.at += n
}

// escape reads \$, \} or \\, or in a choice also \, and \|.
func (p *snippetParser) escape(also ...byte) {
	p.at++
	if c, ok := p.peek(); ok && (c == '$' || c == '}' || c == '\\' || slices.Contains(also, c)) {
		p.text.WriteByte(c)
		p.at++
		return
	}
	p.text.WriteByte('\\')
}

func isDigit(c byte) bool     { return c >= '0' && c <= '9' }
func isNameStart(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isName(c byte) bool      { return isNameStart(c) || isDigit(c) }

func (p *snippetParser) dollar() {
	if p.at+1 >= len(p.src) {
		p.text.WriteByte('$')
		p.at++
		return
	}
	switch next := p.src[p.at+1]; {
	case isDigit(next):
		p.at++
		n := p.number()
		p.add(n, p.text.Len())
	case next == '{':
		p.braced()
	case isNameStart(next):
		p.at++
		p.name()
	default:
		p.text.WriteByte('$')
		p.at++
	}
}

// braced reads a braced placeholder, choice or variable at its $.
func (p *snippetParser) braced() {
	open := p.at
	p.at += 2
	c, ok := p.peek()
	switch {
	case ok && isDigit(c):
		n := p.number()
		c, _ := p.peek()
		switch c {
		case '}':
			p.at++
			p.add(n, p.text.Len())
		case ':':
			p.at++
			start := p.text.Len()
			p.any(true)
			p.closeBrace()
			p.add(n, start)
		case '|':
			p.at++
			start := p.text.Len()
			p.choice()
			p.add(n, start)
		default:
			p.literal(open)
		}
	case ok && isNameStart(c):
		p.name()
		c, _ := p.peek()
		switch c {
		case '}': // A variable has no value here: nothing goes in.
			p.at++
		case ':':
			p.at++
			p.any(true)
			p.closeBrace()
		case '|':
			p.at++
			p.choice()
		default:
			p.literal(open)
		}
	default:
		p.literal(open)
	}
}

func (p *snippetParser) name() {
	for p.at < len(p.src) && isName(p.src[p.at]) {
		p.at++
	}
}

// choice inserts a choice's first text and skips the others.
func (p *snippetParser) choice() {
	for p.at < len(p.src) {
		switch p.src[p.at] {
		case '|':
			p.at++
			p.closeBrace()
			return
		case ',':
			p.at++
			p.skipChoices()
			return
		case '\\':
			p.escape(',', '|')
		default:
			p.rune()
		}
	}
}

func (p *snippetParser) skipChoices() {
	for p.at < len(p.src) {
		switch p.src[p.at] {
		case '\\':
			p.at += 2
		case '|':
			p.at++
			p.closeBrace()
			return
		default:
			p.at++
		}
	}
	p.at = min(p.at, len(p.src))
}

func (p *snippetParser) closeBrace() {
	if c, ok := p.peek(); ok && c == '}' {
		p.at++
	}
}

func (p *snippetParser) number() int {
	n := 0
	for p.at < len(p.src) && isDigit(p.src[p.at]) {
		if n < 1<<30 {
			n = n*10 + int(p.src[p.at]-'0')
		}
		p.at++
	}
	return n
}

func (p *snippetParser) add(n, start int) {
	p.placeholders = append(p.placeholders, placeholder{number: n, start: start, end: p.text.Len()})
}

// literal writes a construct that is not valid as written, its ${
// included, and reads on after them.
func (p *snippetParser) literal(open int) {
	p.text.WriteString("${")
	p.at = open + 2
}

// snippetWalk is a snippet the accepted item inserted, and the
// placeholders Tab walks.
type snippetWalk struct {
	// stops holds each tab stop's placeholders, selected together.
	stops [][]span
	// text is the snippet's text as it stands.
	text span
	// at is the stop the selections are on.
	at int
	// implicitFinal says the last stop is the text's end, put there
	// without a $0: a place for the caret, not a placeholder.
	implicitFinal bool
}

func (w *snippetWalk) placeholderStops() int {
	if w.implicitFinal {
		return len(w.stops) - 1
	}
	return len(w.stops)
}

// owner returns the placeholder c (in the text just before it) falls
// in, an insertion at its edge included, preferring the stop the
// selections are on.
func (w *snippetWalk) owner(c change) (int, int, bool) {
	n := w.placeholderStops()
	in := func(r span) bool { return !c.from.less(r.from) && !r.to.less(c.oldEnd) }
	if w.at < n {
		if i := slices.IndexFunc(w.stops[w.at], in); i >= 0 {
			return w.at, i, true
		}
	}
	for s := range n {
		if i := slices.IndexFunc(w.stops[s], in); i >= 0 {
			return s, i, true
		}
	}
	return 0, 0, false
}

// holds reports whether sel is within the snippet, where the walk goes on.
func (w *snippetWalk) holds(sel selection) bool {
	return !sel.start().less(w.text.from) && !w.text.to.less(sel.end())
}

// apply carries the placeholders through changes, applied in order, and reports false when one falls in the snippet outside them, which ends the walk. A change wholly before or after the snippet, such as an import an app adds as the item is accepted, moves the placeholders along.
func (w *snippetWalk) apply(changes []change) bool {
	for _, c := range changes {
		os, oi, ok := w.owner(c)
		if ok {
			w.text = span{c.mapPos(w.text.from, true), c.mapPos(w.text.to, false)}
		} else {
			if c.from.less(w.text.to) && w.text.from.less(c.oldEnd) {
				return false
			}
			os = -1
			w.text = span{c.mapPos(w.text.from, false), c.mapPos(w.text.to, true)}
		}
		for s := range w.stops {
			for i, r := range w.stops[s] {
				if s == os && i == oi {
					// The placeholder edited grows over what goes in.
					r = span{c.mapPos(r.from, true), c.mapPos(r.to, false)}
				} else {
					// The others keep out of it.
					r = span{c.mapPos(r.from, false), c.mapPos(r.to, true)}
					if r.to.less(r.from) {
						r.to = r.from
					}
				}
				w.stops[s][i] = r
			}
		}
	}
	return true
}

// posIn is where byte off of text, inserted at at, lands.
func posIn(at pos, text string, off int) pos {
	before := text[:off]
	nl := strings.Count(before, "\n")
	if nl == 0 {
		return pos{at.line, at.col + off}
	}
	return pos{at.line + nl, off - strings.LastIndexByte(before, '\n') - 1}
}
