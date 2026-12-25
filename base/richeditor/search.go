package richeditor

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SearchOptions gives the inline classes of a match and the selected match. ActiveMatchClass defaults to MatchClass.
type SearchOptions struct {
	MatchClass, ActiveMatchClass string
	// InitialQuery is the query the editor starts with.
	InitialQuery SearchQuery
	// InitialRange is the range searched at first, the whole document when nil.
	InitialRange *SearchRange
}

// SearchQuery matches literal text unless Regexp is set. Replace expands $& (the match), $1..$9 (a regular expression's groups) and $$ (a dollar sign).
type SearchQuery struct {
	Text, Replace                    string
	CaseSensitive, WholeWord, Regexp bool
	// Literal reads Text and Replace as written: \n, \r, \t and \\ are not the characters they stand for.
	Literal bool
}

// Valid says the query can find something: it is not empty and, as a regular expression, compiles.
func (q SearchQuery) Valid() bool {
	re, err := q.compile()
	return err == nil && re != nil
}

// Err is why the query's regular expression does not compile, nil when it compiles or Regexp is not set.
func (q SearchQuery) Err() error {
	_, err := q.compile()
	return err
}

func (q SearchQuery) compile() (*regexp.Regexp, error) {
	if q.Text == "" {
		return nil, nil
	}
	expr := q.Text
	if !q.Regexp {
		if !q.Literal {
			expr = unquote(expr)
		}
		// Lines end with '\n' only: a pasted "\r\n" still finds the line breaks it was copied from.
		expr = strings.ReplaceAll(expr, "\r\n", "\n")
		expr = strings.ReplaceAll(expr, "\r", "\n")
		expr = regexp.QuoteMeta(expr)
	}
	if !q.CaseSensitive {
		expr = "(?i)" + expr
	}
	return regexp.Compile("(?m)" + expr)
}

// SearchRange is a half-open range of document positions, in UTF-16 units.
type SearchRange struct{ From, To int }

// SearchState is the search plugin's read-only field. Matches are non-overlapping and in document order. Err reports an invalid regular expression.
type SearchState struct {
	Query   SearchQuery
	Range   *SearchRange
	Matches []SearchRange
	Err     error

	re *regexp.Regexp
	// blocks are the document's textblocks in order, holding what each
	// matched, and scanned how many of them were searched to make this
	// state rather than taken from the one before.
	blocks  []searchBlock
	scanned int
}

// searchBlock is a textblock's part of a search. Nodes do not change, so it
// holds for as long as the document has the node and the range searched cuts
// it the same.
type searchBlock struct {
	node *Node
	// start is the position of its content, and first the index of its first
	// match in Matches.
	start, first int
	// from and to are the range searched in it, from start, a position past
	// its content where the range is.
	from, to int
	// matches, from start, and captures are parallel.
	matches  []SearchRange
	captures []searchCapture
}

type searchCapture struct {
	text    string
	indices []int
}

type searchMeta struct{}

// SetSearchState sets the query on tr. A nil scope searches the whole document. An empty query clears the highlights.
func SetSearchState(tr *Transaction, q SearchQuery, scope *SearchRange) *Transaction {
	if scope != nil {
		copyRange := *scope
		scope = &copyRange
	}
	return tr.SetMeta(searchMeta{}, &SearchState{Query: q, Range: scope})
}

// SearchStateOf returns nil when the search plugin is absent.
func SearchStateOf(s *State) *SearchState {
	st, _ := s.PluginState("search").(*SearchState)
	return st
}

// Search highlights matches across adjacent text nodes, stopping at inline leaves and block boundaries. Add it to SessionConfig.Extensions with the other extensions.
func Search(o SearchOptions) Extension {
	return Extension{Name: "search",
		Plugins: func(*Schema) []*Plugin {
			return []*Plugin{{
				Key: "search",
				Init: func(s *State) any {
					st := &SearchState{Query: o.InitialQuery}
					if o.InitialRange != nil {
						c := *o.InitialRange
						st.Range = &c
					}
					st.re, st.Err = st.Query.compile()
					if st.re != nil {
						st.scan(s.Doc, nil)
					}
					return st
				},
				Apply: func(tr *Transaction, value any, _, next *State) any {
					prev := value.(*SearchState)
					change, _ := tr.Meta(searchMeta{}).(*SearchState)
					if change == nil && (!tr.DocChanged() || prev.Query.Text == "" && prev.Range == nil) {
						return prev
					}
					var st SearchState
					var known []searchBlock
					if change != nil {
						st = *change
						st.re, st.Err = st.Query.compile()
					} else {
						st.Query, st.re, st.Err, known = prev.Query, prev.re, prev.Err, prev.blocks
						if r := prev.Range; r != nil {
							st.Range = &SearchRange{tr.Mapping.Map(r.From, -1), tr.Mapping.Map(r.To, 1)}
						}
					}
					if st.re != nil {
						st.scan(next.Doc, known)
					}
					return &st
				},
				Decorations: func(s *State) []Decoration {
					st := SearchStateOf(s)
					if st == nil || len(st.Matches) == 0 {
						return nil
					}
					out := make([]Decoration, 0, len(st.Matches))
					for _, m := range st.Matches {
						class := o.MatchClass
						if m.From == s.Selection.From() && m.To == s.Selection.To() {
							class = cmp.Or(o.ActiveMatchClass, class)
						}
						if class != "" && m.From < m.To {
							out = append(out, Decoration{From: m.From, To: m.To, Class: class})
						}
					}
					return out
				},
			}}
		},
		Commands: func(*Schema) map[string]CommandFactory { return searchCommands() },
	}
}

func searchCommands() map[string]CommandFactory {
	return map[string]CommandFactory{
		"setSearchState": func(a Attrs) Command {
			q, r, ok := parseSearchArgs(a)
			if !ok {
				return func(*State, func(*Transaction)) bool { return false }
			}
			return func(s *State, dispatch func(*Transaction)) bool {
				if dispatch != nil {
					dispatch(SetSearchState(s.Tr(), q, r))
				}
				return true
			}
		},
		"findNext":          noArgs(FindNext),
		"findNextNoWrap":    noArgs(FindNextNoWrap),
		"findPrev":          noArgs(FindPrev),
		"findPrevNoWrap":    noArgs(FindPrevNoWrap),
		"replaceNext":       noArgs(ReplaceNext),
		"replaceNextNoWrap": noArgs(ReplaceNextNoWrap),
		"replaceCurrent":    noArgs(ReplaceCurrent),
		"replaceAll":        noArgs(ReplaceAll),
	}
}

func parseSearchArgs(a Attrs) (SearchQuery, *SearchRange, bool) {
	var q SearchQuery
	switch v := a["query"].(type) {
	case SearchQuery:
		q = v
	case map[string]any:
		str := func(key string) (string, bool) {
			switch field := v[key].(type) {
			case nil:
				return "", true
			case string:
				return field, true
			default:
				return "", false
			}
		}
		var ok bool
		if q.Text, ok = str("search"); !ok {
			return SearchQuery{}, nil, false
		}
		if q.Replace, ok = str("replace"); !ok {
			return SearchQuery{}, nil, false
		}
		q.CaseSensitive, _ = v["caseSensitive"].(bool)
		q.Literal, _ = v["literal"].(bool)
		q.Regexp, _ = v["regexp"].(bool)
		q.WholeWord, _ = v["wholeWord"].(bool)
	default:
		return SearchQuery{}, nil, false
	}
	var r *SearchRange
	switch v := a["range"].(type) {
	case nil:
	case *SearchRange:
		if v != nil {
			if v.From < 0 || v.To < 0 {
				return SearchQuery{}, nil, false
			}
			c := *v
			r = &c
		}
	case SearchRange:
		if v.From < 0 || v.To < 0 {
			return SearchQuery{}, nil, false
		}
		c := v
		r = &c
	case map[string]any:
		pos := func(key string) (int, bool) {
			f, ok := normalize(v[key]).(float64)
			if !ok || f < 0 || f != math.Trunc(f) || f >= float64(math.MaxInt) {
				return 0, false
			}
			return int(f), true
		}
		from, okFrom := pos("from")
		to, okTo := pos("to")
		if !okFrom || !okTo {
			return SearchQuery{}, nil, false
		}
		r = &SearchRange{From: from, To: to}
	default:
		return SearchQuery{}, nil, false
	}
	return q, r, true
}

// scan searches doc, taking from known, the textblocks of the same query's
// last search, what an edit left as it was: an edit searches the textblocks
// it touched and those the range now cuts elsewhere.
func (st *SearchState) scan(doc *Node, known []searchBlock) {
	st.blocks = make([]searchBlock, 0, len(known))
	doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
		if !n.IsTextblock() {
			return true
		}
		b := searchBlock{node: n, start: pos + 1, from: -1, to: n.Content.Size + 1}
		if r := st.Range; r != nil {
			b.from = min(max(r.From-b.start, b.from), b.to)
			b.to = min(max(r.To-b.start, -1), b.to)
		}
		st.blocks = append(st.blocks, b)
		return false
	})
	// Most edits change the blocks in one place: the ones around it line up
	// from both ends, and the few between go by their nodes.
	head := 0
	for head < len(known) && head < len(st.blocks) && known[head].node == st.blocks[head].node {
		head++
	}
	tail := 0
	for tail < len(known)-head && tail < len(st.blocks)-head && known[len(known)-1-tail].node == st.blocks[len(st.blocks)-1-tail].node {
		tail++
	}
	moved := make(map[*Node]int, len(known)-head-tail)
	for i := head; i < len(known)-tail; i++ {
		moved[known[i].node] = i
	}
	total := 0
	for i := range st.blocks {
		b := &st.blocks[i]
		was, ok := i, true
		switch {
		case i < head:
		case i >= len(st.blocks)-tail:
			was = i - len(st.blocks) + len(known)
		default:
			was, ok = moved[b.node]
		}
		if ok && known[was].from == b.from && known[was].to == b.to {
			b.matches, b.captures = known[was].matches, known[was].captures
		} else {
			st.scanBlock(b)
			st.scanned++
		}
		b.first = total
		total += len(b.matches)
	}
	st.Matches = make([]SearchRange, 0, total)
	for _, b := range st.blocks {
		for _, m := range b.matches {
			st.Matches = append(st.Matches, SearchRange{b.start + m.From, b.start + m.To})
		}
	}
}

func (st *SearchState) scanBlock(b *searchBlock) {
	var text strings.Builder
	start := 0
	for _, child := range b.node.Content.Content {
		if child.IsText() {
			text.WriteString(child.Text)
			continue
		}
		st.scanRun(b, text.String(), start)
		start += utf16Len(text.String()) + child.NodeSize()
		text.Reset()
	}
	st.scanRun(b, text.String(), start)
}

// unquote reads \n, \r, \t and \\ as the characters they stand for.
func unquote(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			out.WriteByte(text[i])
			continue
		}
		if i+1 >= len(text) {
			out.WriteByte('\\')
			break
		}
		switch text[i+1] {
		case 'n':
			out.WriteByte('\n')
			i++
		case 'r':
			out.WriteByte('\r')
			i++
		case 't':
			out.WriteByte('\t')
			i++
		case '\\':
			out.WriteByte('\\')
			i++
		default:
			out.WriteByte('\\')
		}
	}
	return out.String()
}

// expandReplacement expands $&, $1..$9 and $$ in replace from groups, as
// prosemirror-search's parseReplacement does, one digit for a group.
func expandReplacement(replace string, groups []string) string {
	var out strings.Builder
	for i := 0; i < len(replace); {
		if replace[i] == '$' && i+1 < len(replace) {
			switch c := replace[i+1]; {
			case c == '$':
				out.WriteByte('$')
				i += 2
				continue
			case c == '&':
				out.WriteString(groups[0])
				i += 2
				continue
			case c >= '1' && c <= '9':
				n := int(c - '0')
				if n < len(groups) {
					out.WriteString(groups[n])
					i += 2
					continue
				}
			}
		}
		_, size := utf8.DecodeRuneInString(replace[i:])
		out.WriteString(replace[i : i+size])
		i += size
	}
	return out.String()
}

func (c searchCapture) groups() []string {
	groups := make([]string, 1+(len(c.indices)-2)/2)
	groups[0] = c.text[c.indices[0]:c.indices[1]]
	for i := 2; i < len(c.indices); i += 2 {
		if c.indices[i] >= 0 {
			groups[1+(i-2)/2] = c.text[c.indices[i]:c.indices[i+1]]
		}
	}
	return groups
}

// isWholeWord says a match starts and ends at a word boundary where its ends are word characters.
func isWholeWord(text string, start, end int) bool {
	matched := text[start:end]
	if matched == "" {
		return true
	}
	left, right := true, true
	if start > 0 {
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		first, _ := utf8.DecodeRuneInString(matched)
		left = !isWord(before) || !isWord(first)
	}
	if end < len(text) {
		after, _ := utf8.DecodeRuneInString(text[end:])
		last, _ := utf8.DecodeLastRuneInString(matched)
		right = !isWord(after) || !isWord(last)
	}
	return left && right
}

// isWord matches Unicode alphanumerics and '_', as NSH's is_word does.
func isWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Other_Alphabetic, r)
}

// scanRun searches text, a run of b's text from start in its content.
func (st *SearchState) scanRun(b *searchBlock, text string, start int) {
	if text == "" || b.to < start || b.from > b.to || b.from > start+utf16Len(text) {
		return
	}
	// Start the scan inside the scope so an earlier match cannot hide one overlapping the boundary. Keep the surrounding text for whole-word checks.
	left, right := byteAt(text, b.from-start), byteAt(text, b.to-start)
	start += utf16Len(text[:left])
	run := text[left:right]
	// Advance through each byte once to translate regexp offsets to document positions.
	prev := 0
	for _, m := range st.re.FindAllStringSubmatchIndex(run, -1) {
		from := start + utf16Len(run[prev:m[0]])
		to := from + utf16Len(run[m[0]:m[1]])
		start, prev = to, m[1]
		if from < b.from || to > b.to {
			continue
		}
		if st.Query.WholeWord && !isWholeWord(text, left+m[0], left+m[1]) {
			continue
		}
		b.matches = append(b.matches, SearchRange{from, to})
		b.captures = append(b.captures, searchCapture{run, m})
	}
}

// FindNext and FindNextNoWrap select the next match; FindPrev and FindPrevNoWrap select the previous one. The plain forms wrap at the ends.
var (
	FindNext       = findMatch(false, true)
	FindNextNoWrap = findMatch(false, false)
	FindPrev       = findMatch(true, true)
	FindPrevNoWrap = findMatch(true, false)
)

func findMatch(backward, wrap bool) Command {
	return func(s *State, dispatch func(*Transaction)) bool {
		st := SearchStateOf(s)
		if st == nil || len(st.Matches) == 0 {
			return false
		}
		n := len(st.Matches)
		sel := s.Selection
		from, to := 0, s.Doc.Content.Size
		if st.Range != nil {
			from, to = st.Range.From, st.Range.To
		}
		var i int
		if backward {
			i = sort.Search(n, func(i int) bool {
				m := st.Matches[i]
				return m.To > sel.From() || m.From == sel.From()
			}) - 1
			if i < 0 {
				if !wrap {
					return false
				}
				start := min(max(sel.To(), from), to)
				if st.Matches[n-1].From < start {
					return false
				}
				i = n - 1
			}
		} else {
			i = sort.Search(n, func(i int) bool {
				m := st.Matches[i]
				return m.From >= sel.To() && m.To > sel.To()
			})
			if i == n {
				if !wrap {
					return false
				}
				end := min(max(sel.From(), from), to)
				if st.Matches[0].To > end {
					return false
				}
				i = 0
			}
		}
		if dispatch != nil {
			m := st.Matches[i]
			dispatch(s.Tr().SetSelection(TextSelectionAt(s.Doc, m.From, m.To)).ScrollIntoView())
		}
		return true
	}
}

// selectedMatchIndex is the index of the match equal to the selection, or -1.
func selectedMatchIndex(s *State, st *SearchState) int {
	sel := s.Selection
	if sel.Empty() {
		return -1
	}
	i := sort.Search(len(st.Matches), func(i int) bool { return st.Matches[i].From >= sel.From() })
	if i == len(st.Matches) || st.Matches[i] != (SearchRange{sel.From(), sel.To()}) {
		return -1
	}
	return i
}

// ReplaceNext replaces the selected match and selects the next, wrapping; with no match selected it selects the next match. ReplaceNextNoWrap does not wrap. ReplaceCurrent changes only an exact selected match and selects its replacement. ReplaceAll changes every match in one undo step.
var (
	ReplaceNext       = replaceCommand(true, true)
	ReplaceNextNoWrap = replaceCommand(false, true)
	ReplaceCurrent    = replaceCommand(false, false)
	ReplaceAll        = replaceAll()
)

func replaceCommand(wrap, next bool) Command {
	return func(s *State, dispatch func(*Transaction)) bool {
		st := SearchStateOf(s)
		if st == nil || len(st.Matches) == 0 {
			return false
		}
		i := selectedMatchIndex(s, st)
		if i < 0 {
			if !next {
				return false
			}
			return findMatch(false, wrap)(s, dispatch)
		}
		if dispatch == nil {
			return true
		}
		m := st.Matches[i]
		after := -1
		if next {
			if i+1 < len(st.Matches) {
				after = i + 1
			} else if wrap && i > 0 {
				after = 0
			}
		}
		replacement := st.replacement(i)
		tr := CloseHistory(s.Tr())
		if !replaceSearchMatch(tr, s, m, replacement) {
			return false
		}
		anchor, head := m.From, m.From+utf16Len(replacement)
		if after >= 0 {
			a := st.Matches[after]
			anchor, head = tr.Mapping.Map(a.From, 1), tr.Mapping.Map(a.To, -1)
		}
		tr.SetSelection(TextSelectionAt(tr.Doc, anchor, head)).ScrollIntoView()
		dispatch(tr)
		return true
	}
}

func (st *SearchState) replacement(i int) string {
	replace := st.Query.Replace
	if !st.Query.Literal {
		replace = unquote(replace)
	}
	// The last block starting at i or before holds it, as those before it
	// with no match of their own start there too.
	b := st.blocks[sort.Search(len(st.blocks), func(k int) bool { return st.blocks[k].first > i })-1]
	return expandReplacement(replace, b.captures[i-b.first].groups())
}

func replaceSearchMatch(tr *Transaction, s *State, m SearchRange, replacement string) bool {
	if replacement == "" {
		tr.Delete(m.From, m.To)
	} else {
		start := s.Doc.Resolve(m.From)
		marks := start.MarksAcross(s.Doc.Resolve(m.To))
		if m.From == m.To {
			marks = start.MarksHere()
		}
		tr.ReplaceWith(m.From, m.To, s.Schema.Text(replacement, marks...))
	}
	return tr.Err == nil
}

func replaceAll() Command {
	return func(s *State, dispatch func(*Transaction)) bool {
		st := SearchStateOf(s)
		if st == nil || len(st.Matches) == 0 {
			return false
		}
		if dispatch == nil {
			return true
		}
		tr := CloseHistory(s.Tr())
		// Later edits leave every earlier position valid, including a match split by formatting marks.
		for i, v := range slices.Backward(st.Matches) {
			if !replaceSearchMatch(tr, s, v, st.replacement(i)) {
				return false
			}
		}
		dispatch(tr)
		return true
	}
}
