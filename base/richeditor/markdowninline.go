package richeditor

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// mdContext is where inline Markdown stands, which decides what in it could
// read as a block's syntax.
type mdContext int

const (
	mdParagraph mdContext = iota
	// mdItem is a list item's first paragraph, whose text may look like a
	// task's box.
	mdItem
	// mdHeading and mdCell are on one line after a marker.
	mdHeading
	mdCell
	// mdLabel is an image's description, between brackets.
	mdLabel
)

// mdDelims are the marks with delimiters, a link's being its brackets.
var mdDelims = map[string]string{"bold": "**", "italic": "*", "strike": "~~", "link": "["}

// mdRun is a stretch of a textblock under the same marks: text, white space
// alone, or one node.
type mdRun struct {
	text  string
	marks []*Mark
	// last holds, for each mark, the index of the last run in a row with it.
	last []int
	// space is white space, a hard break included.
	space bool
	node  *Node
	code  bool
}

func (r *mdRun) find(m *Mark) int {
	return slices.IndexFunc(r.marks, m.Eq)
}

// mdRuns are a textblock's runs. White space at the edge of a mark leaves it,
// since a delimiter only opens or closes against text.
func mdRuns(nodes []*Node) []mdRun {
	var runs []mdRun
	add := func(r mdRun) {
		if n := len(runs); r.node == nil && n > 0 {
			p := &runs[n-1]
			if p.node == nil && p.code == r.code && p.space == r.space && slices.EqualFunc(p.marks, r.marks, (*Mark).Eq) {
				p.text += r.text
				return
			}
		}
		runs = append(runs, r)
	}
	for _, n := range nodes {
		var marks []*Mark
		for _, m := range withoutScriptLinks(n.Marks) {
			if mdDelims[m.Type.Name] != "" {
				marks = append(marks, m)
			}
		}
		text := n.Text
		switch {
		case n.IsText() && hasMark(n, "code"):
			add(mdRun{text: text, marks: marks, code: true})
			continue
		case n.IsText():
		case n.Type.Name == "hardBreak":
			add(mdRun{node: n, marks: marks, space: true})
			continue
		case n.Type.Spec.LeafText != nil:
			text = n.Type.Spec.LeafText(n)
		case n.Type.Name == "inlineImage":
			add(mdRun{node: n, marks: marks})
			continue
		}
		body := strings.TrimLeftFunc(text, unicode.IsSpace)
		if lead := text[:len(text)-len(body)]; lead != "" {
			add(mdRun{text: lead, marks: marks, space: true})
		}
		text = strings.TrimRightFunc(body, unicode.IsSpace)
		if text != "" {
			add(mdRun{text: text, marks: marks})
		}
		if trail := body[len(text):]; trail != "" {
			add(mdRun{text: trail, marks: marks, space: true})
		}
	}
	for i := 0; i < len(runs); i++ {
		if !runs[i].space {
			continue
		}
		end := i
		for end < len(runs) && runs[end].space {
			end++
		}
		var marks []*Mark
		if i > 0 && end < len(runs) {
			for _, m := range runs[i].marks {
				if !slices.ContainsFunc(runs[i-1:end+1], func(r mdRun) bool { return r.find(m) < 0 }) {
					marks = append(marks, m)
				}
			}
		}
		for ; i < end; i++ {
			runs[i].marks = marks
		}
	}
	for i := len(runs) - 1; i >= 0; i-- {
		r := &runs[i]
		r.last = make([]int, len(r.marks))
		for j, m := range r.marks {
			r.last[j] = i
			if i+1 < len(runs) {
				if k := runs[i+1].find(m); k >= 0 {
					r.last[j] = runs[i+1].last[k]
				}
			}
		}
	}
	return runs
}

// inlineMarkdown is a textblock's content, its marks as delimiters that stay
// open across the runs sharing them, the longest outermost.
func inlineMarkdown(n *Node, context mdContext) string {
	w := newMDInline(context)
	runs := mdRuns(n.Content.Content)
	// The last run with more than white space.
	last := len(runs) - 1
	for last >= 0 && runs[last].space {
		last--
	}
	var open []*Mark
	closeTo := func(keep int) {
		for _, m := range slices.Backward(open[keep:]) {
			if m.Type.Name == "link" {
				href, _ := m.Attrs["href"].(string)
				title, _ := m.Attrs["title"].(string)
				w.markup("]" + destinationMarkdown(href, title))
				w.label = false
			} else {
				w.delim(mdDelims[m.Type.Name], false)
			}
		}
		open = open[:keep]
	}
	for i := range runs {
		r := &runs[i]
		keep := 0
		for keep < len(open) && r.find(open[keep]) >= 0 {
			keep++
		}
		link := slices.IndexFunc(r.marks, func(m *Mark) bool { return m.Type.Name == "link" })
		if link >= 0 && !slices.ContainsFunc(open[:keep], r.marks[link].Eq) && !runs[max(i-1, 0)].space {
			// A link stays whole: a mark ending in it closes before it and
			// opens again within.
			for k, m := range open[:keep] {
				if r.last[r.find(m)] < r.last[link] {
					keep = k
					break
				}
			}
		}
		closeTo(keep)
		// White space opens nothing: the run after it does.
		if !r.space {
			// A mark ends no later than those around it.
			end := len(runs)
			for _, m := range open {
				end = min(end, r.last[r.find(m)])
			}
			var add []int
			for j, m := range r.marks {
				if !slices.ContainsFunc(open, m.Eq) {
					add = append(add, j)
				}
			}
			slices.SortStableFunc(add, func(a, b int) int {
				if d := min(end, r.last[b]) - min(end, r.last[a]); d != 0 {
					return d
				}
				// Brackets around other delimiters let them touch words.
				switch link {
				case a:
					return -1
				case b:
					return 1
				}
				return 0
			})
			for _, j := range add {
				m := r.marks[j]
				if m.Type.Name == "link" {
					w.markup("[")
					w.label = true
				} else {
					w.delim(mdDelims[m.Type.Name], true)
				}
				open = append(open, m)
			}
		}
		switch {
		case r.code:
			w.markup(codeSpan(r.text))
		case r.node == nil:
			w.text(r.text)
		case r.node.Type.Name == "inlineImage":
			w.markup(imageMarkdown(r.node))
		case i > last || context == mdHeading || context == mdCell:
			// A backslash needs a line with text to follow it.
			w.markup("<br>")
		default:
			w.markup("\\\n")
		}
	}
	closeTo(0)
	return w.String()
}

type mdEscape uint8

const (
	mdPlain mdEscape = iota
	mdBackslash
	mdReference
)

type mdChar struct {
	r rune
	// literal is text, to be read back as itself, and label text or markup
	// between a link's brackets.
	literal, label bool
	escape         mdEscape
}

// mdDelim is a mark's delimiter at chars[at:at+width].
type mdDelim struct {
	at, width int
	opens     bool
}

// mdInline builds a textblock's Markdown as characters, so that each piece
// of text is escaped by what stands around it whatever piece that is in.
type mdInline struct {
	context mdContext
	chars   []mdChar
	delims  []mdDelim
	label   bool
}

func newMDInline(context mdContext) *mdInline {
	return &mdInline{context: context, label: context == mdLabel}
}

func (w *mdInline) text(s string) {
	for _, r := range s {
		w.chars = append(w.chars, mdChar{r: r, literal: true, label: w.label})
	}
}

func (w *mdInline) markup(s string) {
	for _, r := range s {
		w.chars = append(w.chars, mdChar{r: r, label: w.label})
	}
}

func (w *mdInline) delim(s string, opens bool) {
	w.delims = append(w.delims, mdDelim{len(w.chars), len(s), opens})
	w.markup(s)
}

// at is the character the source has at i, 0 past either end: an escaped
// one's escape.
func (w *mdInline) at(i int) rune {
	if i < 0 || i >= len(w.chars) {
		return 0
	}
	switch c := &w.chars[i]; c.escape {
	case mdBackslash:
		return '\\'
	case mdReference:
		return '&'
	default:
		return c.r
	}
}

// escape marks a text's character, saying whether it did: markup and what is
// already escaped stay as they are.
func (w *mdInline) escape(i int, e mdEscape) bool {
	if i < 0 || i >= len(w.chars) || !w.chars[i].literal || w.chars[i].escape != mdPlain {
		return false
	}
	w.chars[i].escape = e
	return true
}

func (w *mdInline) String() string {
	w.encodeSpaces()
	w.settleDelims()
	w.escapeDelims()
	w.escapeInline()
	switch w.context {
	case mdParagraph, mdItem:
		w.escapeBlocks()
	case mdHeading:
		w.escapeClosingHashes()
		// goldmark takes a box in an item's heading too.
		if taskBox.MatchString(w.literalFrom(0, 3)) {
			w.escape(0, mdBackslash)
		}
	}
	w.escapeBackslashes()
	var b strings.Builder
	b.Grow(len(w.chars) + len(w.chars)/8)
	for _, c := range w.chars {
		switch {
		case c.escape == mdReference:
			b.WriteString(reference(c.r))
			continue
		case c.escape == mdBackslash, c.r == '|' && w.context == mdCell:
			// A cell's pipes are escaped in its code and destinations too.
			b.WriteByte('\\')
		}
		b.WriteRune(c.r)
	}
	return b.String()
}

// encodeSpaces keeps line endings in text, and the white space a line's ends
// would lose, as references.
func (w *mdInline) encodeSpaces() {
	trimmed := func(i int) {
		if i >= 0 && i < len(w.chars) && strings.ContainsRune(" \t\v\f", w.chars[i].r) {
			w.escape(i, mdReference)
		}
	}
	trimmed(0)
	trimmed(len(w.chars) - 1)
	for i, c := range w.chars {
		switch {
		case c.literal && (c.r == '\n' || c.r == '\r'):
			w.escape(i, mdReference)
		case c.r == '\n':
			trimmed(i + 1)
		}
	}
}

// settleDelims makes each delimiter open or close as it should. One between
// punctuation inside and a letter outside does not, so the letter becomes a
// reference, itself punctuation. Runs of asterisks CommonMark would pair
// otherwise, as marks that overlap can give, take underscores for italics.
func (w *mdInline) settleDelims() {
	if len(w.delims) == 0 {
		return
	}
	asterisks := slices.Clone(w.chars)
	for w.encodeAroundDelims() {
	}
	if w.delimsPair(isMDPunct, false) && w.delimsPair(isMDSurePunct, false) && w.delimsPair(isMDSurePunct, true) {
		return
	}
	w.chars = asterisks
	for _, d := range w.delims {
		if d.width == 1 {
			w.chars[d.at].r = '_'
		}
	}
	for w.encodeAroundDelims() {
	}
}

func isMDSpace(r rune) bool { return r == 0 || unicode.IsSpace(r) }

// isMDPunct is CommonMark's Unicode punctuation, symbols included since 0.31.
func isMDPunct(r rune) bool { return isMDSurePunct(r) || unicode.IsSymbol(r) }

// isMDSurePunct is punctuation to every version, GitHub's too.
func isMDSurePunct(r rune) bool { return isASCIIPunct(r) || unicode.IsPunct(r) }

func isMDEdge(r rune) bool { return isMDSpace(r) || isMDSurePunct(r) }

// delimRun is the end of the run of delimiters of one character that starts
// at w.delims[i], and where the characters around it are. GitHub's parser
// looks past tildes for them, as pastTildes does.
func (w *mdInline) delimRun(i int, pastTildes bool) (end, before, after int) {
	first := w.delims[i]
	after = first.at + first.width
	for end = i + 1; end < len(w.delims) && w.delims[end].at == after && w.chars[after].r == w.chars[first.at].r; end++ {
		after += w.delims[end].width
	}
	before = first.at - 1
	for pastTildes && w.at(before) == '~' {
		before--
	}
	for pastTildes && w.at(after) == '~' {
		after++
	}
	return end, before, after
}

// before is the last character of what the source has at i.
func (w *mdInline) before(i int) rune {
	if i >= 0 && w.chars[i].escape == mdReference {
		return ';'
	}
	return w.at(i)
}

// encodeAroundDelims makes references of the characters that keep a delimiter
// from working, saying whether there were any: one can stand by another.
func (w *mdInline) encodeAroundDelims() bool {
	encoded := false
	encode := func(beside, i int) {
		// A tilde in the text needs no looking past.
		if beside >= 0 && beside < len(w.chars) && w.chars[beside].literal {
			i = beside
		}
		encoded = w.escape(i, mdReference) || encoded
	}
	for _, pastTildes := range []bool{false, true} {
		for i := 0; i < len(w.delims); {
			end, at, to := w.delimRun(i, pastTildes)
			run := w.delims[i:end]
			i = end
			before, after := w.before(at), w.at(to)
			first, last := run[0], run[len(run)-1]
			under := w.chars[first.at].r == '_'
			if !first.opens {
				if isMDSpace(before) {
					encode(first.at-1, at)
				} else if !isMDEdge(after) && (under || isMDPunct(before)) {
					encode(last.at+last.width, to)
				}
			}
			if last.opens {
				if isMDSpace(after) {
					encode(last.at+last.width, to)
				} else if !isMDEdge(before) && (under || isMDPunct(after)) {
					encode(first.at-1, at)
				}
			}
		}
	}
	return encoded
}

// delimsPair runs CommonMark's matching over the asterisks, saying whether
// after each run the marks open are those that should be.
func (w *mdInline) delimsPair(punct func(rune) bool, pastTildes bool) bool {
	type opener struct {
		left, width int
		closes      bool
	}
	var stack []opener
	// A link's text pairs its own, those before it out of reach.
	bottom, inLabel := 0, false
	var want []int
	for i := 0; i < len(w.delims); {
		end, at, to := w.delimRun(i, pastTildes)
		run := w.delims[i:end]
		i = end
		before, after := w.before(at), w.at(to)
		if w.chars[run[0].at].r != '*' {
			continue
		}
		if label := w.chars[run[0].at].label; label != inLabel {
			if inLabel = label; label {
				bottom = len(stack)
			} else {
				bottom = 0
			}
		}
		left := !isMDSpace(after) && (!punct(after) || isMDSpace(before) || punct(before))
		right := !isMDSpace(before) && (!punct(before) || isMDSpace(after) || punct(after))
		width := 0
		for _, d := range run {
			width += d.width
		}
		for rest, k := width, 0; ; {
			for ; k < len(run) && !run[k].opens; k++ {
				want = want[:len(want)-1]
			}
			for rest > 0 && right {
				j := len(stack) - 1
				for ; j >= bottom; j-- {
					o := stack[j]
					if !(o.closes || left) || (o.width+width)%3 != 0 || o.width%3 == 0 {
						break
					}
				}
				if j < bottom {
					break
				}
				n := min(stack[j].left, rest, 2)
				rest -= n
				stack = stack[:j+1]
				if stack[j].left -= n; stack[j].left == 0 {
					stack = stack[:j]
				}
			}
			if rest > 0 {
				if !left {
					return false
				}
				stack = append(stack, opener{rest, width, right})
			}
			for ; k < len(run); k++ {
				want = append(want, run[k].width)
			}
			break
		}
		// What is open of each width, whichever run it opened in.
		var got [3]int
		for _, o := range stack {
			got[1] += o.left % 2
			got[2] += o.left / 2
		}
		for _, n := range want {
			got[n]--
		}
		if got != [3]int{} {
			return false
		}
	}
	return len(stack) == 0
}

// escapeDelims escapes the delimiters in text that could pair with another,
// leaving a lone asterisk or tilde and file_name as they are.
func (w *mdInline) escapeDelims() {
	for _, char := range "*_~" {
		type run struct {
			from, to             int
			literal, opens, ends bool
		}
		var runs []run
		for i := 0; i < len(w.chars); {
			c := w.chars[i]
			j := i + 1
			if c.r != char || c.escape != mdPlain {
				i = j
				continue
			}
			for j < len(w.chars) && w.chars[j].r == char && w.chars[j].literal == c.literal && w.chars[j].escape == mdPlain {
				j++
			}
			r := run{from: i, to: j, literal: c.literal, opens: true, ends: true}
			if c.literal {
				before, after := w.at(i-1), w.at(j)
				if before == char || after == char {
					// Next to a delimiter of its own kind, which goldmark
					// takes for a longer run even past a backslash.
					for k := i; k < j; k++ {
						w.escape(k, mdReference)
					}
					i = j
					continue
				}
				r.opens = !isMDSpace(after) && (!isMDSurePunct(after) || isMDSpace(before) || isMDPunct(before))
				r.ends = !isMDSpace(before) && (!isMDSurePunct(before) || isMDSpace(after) || isMDPunct(after))
				if char == '_' {
					r.opens = r.opens && (!r.ends || isMDPunct(before))
					r.ends = r.ends && (!r.opens || isMDPunct(after) || isMDSpace(after))
				}
			}
			runs = append(runs, r)
			i = j
		}
		first := slices.IndexFunc(runs, func(r run) bool { return r.opens })
		last := -1
		for i, r := range runs {
			if r.ends {
				last = i
			}
		}
		for i, r := range runs {
			if r.literal && first >= 0 && (r.opens && i < last || r.ends && i > first) {
				for k := r.from; k < r.to; k++ {
					w.escape(k, mdBackslash)
				}
			}
		}
	}
}

// escapeInline escapes what would start inline markup other than emphasis.
func (w *mdInline) escapeInline() {
	ticks, linkEnd := 0, -1
	for i, c := range w.chars {
		switch {
		case c.r == '`' && w.at(i-1) != '`':
			ticks++
		case c.r == '(' && c.literal && i > 0 && w.chars[i-1].r == ']' && w.chars[i-1].literal:
			linkEnd = i
		}
	}
	for i, c := range w.chars {
		if !c.literal {
			continue
		}
		switch c.r {
		case '`':
			// One in a description could pair with one in the title.
			if ticks > 1 || w.context == mdLabel {
				w.escape(i, mdBackslash)
			}
		case '[':
			if c.label || i < linkEnd {
				w.escape(i, mdBackslash)
			}
		case ']':
			if c.label {
				w.escape(i, mdBackslash)
			}
		case '!':
			if i+1 < len(w.chars) && w.chars[i+1].r == '[' && !w.chars[i+1].literal {
				w.escape(i, mdBackslash)
			}
		case '<':
			if n := w.at(i + 1); n == '/' || n == '!' || n == '?' || isASCIILetter(n) {
				w.escape(i, mdBackslash)
			}
		case '&':
			if startsReference(w.literalFrom(i, maxReference)) {
				w.escape(i, mdBackslash)
			}
		case ':', '.', '@':
			if !c.label && w.startsAutolink(i) {
				w.escape(i, mdBackslash)
			}
		}
	}
}

func isASCIILetter(r rune) bool { return r < utf8.RuneSelf && unicode.IsLetter(r) }

func isASCIIAlnum(r rune) bool { return isASCIILetter(r) || r >= '0' && r <= '9' }

func (w *mdInline) contains(s string) bool {
	var b strings.Builder
	for i := range w.chars {
		b.WriteRune(w.at(i))
	}
	return strings.Contains(b.String(), s)
}

// literalFrom is up to n characters of the text at i.
func (w *mdInline) literalFrom(i, n int) string {
	var b strings.Builder
	for ; n > 0 && i < len(w.chars) && w.chars[i].literal; i++ {
		b.WriteRune(w.chars[i].r)
		n--
	}
	return b.String()
}

// startsAutolink says GFM would link the address around the separator at i:
// the colon of a scheme, the dot after www or an email address's @. Parsers
// differ in what may stand before one, so the widest reading counts.
func (w *mdInline) startsAutolink(i int) bool {
	from := i
	word := func(ok func(rune) bool) string {
		for from = i; from > 0 && w.chars[from-1].literal && ok(w.chars[from-1].r); from-- {
		}
		var b strings.Builder
		for _, c := range w.chars[from:i] {
			b.WriteRune(c.r)
		}
		return b.String()
	}
	switch w.chars[i].r {
	case ':':
		switch strings.ToLower(word(isASCIILetter)) {
		case "http", "https", "ftp":
		default:
			return false
		}
		if w.literalFrom(i, 3) != "://" {
			return false
		}
		for i += 3; i < len(w.chars) && strings.ContainsRune("-@:%._+~#=", w.chars[i].r); i++ {
		}
		return !isMDSpace(w.at(i)) && !isASCIIPunct(w.at(i))
	case '.':
		return strings.EqualFold(word(isASCIIAlnum), "www") && !unicode.IsLetter(w.at(from-1))
	default:
		if word(func(r rune) bool { return isASCIIAlnum(r) || strings.ContainsRune("+-._", r) }) == "" {
			return false
		}
		for j := i + 1; j < len(w.chars) && w.chars[j].literal; j++ {
			r := w.chars[j].r
			if r == '.' && j > i+1 && isASCIIAlnum(w.at(j+1)) {
				return true
			}
			if !isASCIIAlnum(r) && r != '-' && r != '_' {
				break
			}
		}
		return false
	}
}

// delimiterRow is the second line of a pipe table.
var delimiterRow = regexp.MustCompile(`^\|?[ \t]*:?-+:?[ \t]*(\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)

// taskBox is what a task item's text starts with.
var taskBox = regexp.MustCompile(`^\[[\sxX]\]`)

// escapeBlocks escapes what would start a block at the start of a line.
func (w *mdInline) escapeBlocks() {
	for from := 0; from < len(w.chars); {
		to := from
		for to < len(w.chars) && (w.chars[to].literal || w.chars[to].r != '\n') {
			to++
		}
		w.escapeLine(from, to)
		from = to + 1
	}
}

func (w *mdInline) escapeLine(from, to int) {
	if !w.chars[from].literal || w.chars[from].escape == mdReference {
		return
	}
	var b strings.Builder
	for i := from; i < to; i++ {
		b.WriteRune(w.at(i))
	}
	line := b.String()
	char := w.chars[from].r
	run := len(line) - len(strings.TrimLeft(line, string(char)))
	spaced := func(i int) bool { return i >= len(line) || line[i] == ' ' || line[i] == '\t' }
	only := strings.Trim(line, string(char)+" \t") == ""
	escapes := false
	switch char {
	case '>':
		escapes = true
	case '#':
		escapes = run <= 6 && spaced(run)
	case '-', '+':
		// Below text two dashes underline it, and after an item's own they
		// make a rule.
		escapes = spaced(1) || char == '-' && only && (strings.Count(line, "-") > 2 || from > 0 || w.context == mdItem)
	case '*':
		escapes = spaced(1)
		fallthrough
	case '_':
		if only && strings.Count(line, string(char)) > 2 {
			for i := from; i < to; i++ {
				if w.chars[i].r == char {
					w.escape(i, mdBackslash)
				}
			}
		}
	case '`', '~':
		if run > 2 {
			for i := range run {
				w.escape(from+i, mdBackslash)
			}
		}
	case '=':
		escapes = from > 0 && only
	case '[':
		escapes = from == 0 && (w.contains("]:") || w.context == mdItem && taskBox.MatchString(line))
	default:
		if digits := len(line) - len(strings.TrimLeft(line, "0123456789")); digits > 0 && digits < 10 && digits < len(line) &&
			(line[digits] == '.' || line[digits] == ')') && spaced(digits+1) {
			w.escape(from+digits, mdBackslash)
		}
	}
	if escapes || from > 0 && delimiterRow.MatchString(line) {
		w.escape(from, mdBackslash)
	}
}

// escapeClosingHashes keeps a heading's last hashes, which would close it.
func (w *mdInline) escapeClosingHashes() {
	i := len(w.chars)
	for i > 0 && w.chars[i-1].literal && w.at(i-1) == '#' {
		i--
	}
	if before := w.at(i - 1); i < len(w.chars) && (before == 0 || before == ' ' || before == '\t') {
		w.escape(i, mdBackslash)
	}
}

// escapeBackslashes doubles a backslash before what one escapes. Before a
// hard break's it is a reference, as goldmark reads three as none.
func (w *mdInline) escapeBackslashes() {
	for i, c := range w.chars {
		if c.r != '\\' || !c.literal {
			continue
		}
		next := w.at(i + 1)
		switch {
		case next == '\\' && !w.chars[i+1].literal && w.at(i+2) == '\n':
			w.escape(i, mdReference)
		case isASCIIPunct(next), next == 0 && w.label:
			w.escape(i, mdBackslash)
		}
	}
}
