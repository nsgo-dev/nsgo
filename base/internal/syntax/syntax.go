// Package syntax is what code highlighting in base shares: the kinds of
// tokens, chroma's token types mapped onto them and NSH's palette,
// Allsum's, in light and dark.
package syntax

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"

	"github.com/nsgo-dev/nsgo/core"
)

// Kind is a kind of token in code, as NSH's palette names them.
type Kind uint8

// The kinds; Kinds counts them.
const (
	Plain Kind = iota
	Comment
	Keyword
	String
	Number
	Title
	Attr
	Built
	Deletion
	Bold
	Italic
	Operator
	Kinds
)

func color(c uint32) core.Style { return core.Style{Color: core.RGB(c)} }

var (
	Light = [Kinds]core.Style{
		Comment: {Color: core.RGB(0x6e7781), FontStyle: core.FontStyleItalic},
		Keyword: color(0x8250df), String: color(0x116329), Number: color(0x953800), Title: color(0x0550ae),
		Attr: color(0x7d4e00), Built: color(0x0a7285), Deletion: color(0xcf222e),
		Bold: {FontWeight: core.FontWeightBold}, Italic: {FontStyle: core.FontStyleItalic},
		Operator: color(0x8250df),
	}
	Dark = [Kinds]core.Style{
		Comment: {Color: core.RGB(0x7d7a72), FontStyle: core.FontStyleItalic},
		Keyword: color(0xc4a7ff), String: color(0x9fd68a), Number: color(0xf5b27a), Title: color(0x82b8ff),
		Attr: color(0xf0c674), Built: color(0x6fd3d8), Deletion: color(0xf87171),
		Bold: {FontWeight: core.FontWeightBold}, Italic: {FontStyle: core.FontStyleItalic},
		Operator: color(0xc4a7ff),
	}
)

// syntax group keys mapped onto Kind, precomputed to avoid per-call string
// concatenation in Palette and hasSyntaxOverrides.
var (
	syntaxColorKeys = [...]string{
		"syntax-comment", "syntax-keyword", "syntax-string", "syntax-number",
		"syntax-title", "syntax-attribute", "syntax-type", "syntax-operator",
	}
	syntaxItalicKeys = [...]string{
		"syntax-comment-italic", "syntax-keyword-italic", "syntax-string-italic", "syntax-number-italic",
		"syntax-title-italic", "syntax-attribute-italic", "syntax-type-italic", "syntax-operator-italic",
	}
	syntaxWeightKeys = [...]string{
		"syntax-comment-font-weight", "syntax-keyword-font-weight", "syntax-string-font-weight", "syntax-number-font-weight",
		"syntax-title-font-weight", "syntax-attribute-font-weight", "syntax-type-font-weight", "syntax-operator-font-weight",
	}
)

// Palette returns the syntax highlighting styles for cx's subtree: the theme's
// syntax group tokens (syntax-<key>, syntax-<key>-italic, syntax-<key>-font-weight)
// over the built-in Light or Dark reading palette. Reading it tracks appearance,
// theme and host token changes. When no syntax token is set, it returns &Light
// or &Dark directly without allocating.
func Palette(cx *core.Scope) *[Kinds]core.Style {
	if cx == nil {
		return &Light
	}
	dark := cx.Dark()
	theme := cx.Theme()
	pal := cx.Palette()
	base := &Light
	if dark {
		base = &Dark
	}
	if !hasSyntaxOverrides(&pal, theme) {
		return base
	}
	out := *base
	apply := func(k Kind, indices ...int) {
		for _, idx := range indices {
			if c, ok := pal.Color(syntaxColorKeys[idx]); ok && c != 0 {
				out[k].Color = c
				break
			}
		}
		if theme != nil && len(theme.Tokens) > 0 {
			for _, idx := range indices {
				if raw, ok := theme.Tokens[syntaxItalicKeys[idx]]; ok {
					if v, err := strconv.ParseFloat(strings.TrimSpace(raw), 32); err == nil {
						if v > 0 {
							out[k].FontStyle = core.FontStyleItalic
						} else {
							out[k].FontStyle = core.FontStyleNormal
						}
						break
					}
				}
			}
			for _, idx := range indices {
				if raw, ok := theme.Tokens[syntaxWeightKeys[idx]]; ok {
					if v, err := strconv.ParseFloat(strings.TrimSpace(raw), 32); err == nil && v > 0 {
						out[k].FontWeight = core.FontWeight(min(max(v, 1), 1000))
						break
					}
				}
			}
		}
	}
	apply(Comment, 0)
	apply(Keyword, 1)
	apply(String, 2)
	apply(Number, 3)
	apply(Title, 4)
	apply(Attr, 5)
	apply(Built, 6)
	apply(Operator, 7, 1)
	return &out
}

func hasSyntaxOverrides(pal *core.Palette, theme *core.Theme) bool {
	if pal != nil && len(pal.Colors) > 0 {
		for _, k := range syntaxColorKeys {
			if c, ok := pal.Colors[k]; ok && c != 0 {
				return true
			}
		}
	}
	if theme != nil && len(theme.Tokens) > 0 {
		for i := range syntaxItalicKeys {
			if _, ok := theme.Tokens[syntaxItalicKeys[i]]; ok {
				return true
			}
			if _, ok := theme.Tokens[syntaxWeightKeys[i]]; ok {
				return true
			}
		}
	}
	return false
}

// KindOf maps chroma's token types to the palette's Kinds.
func KindOf(t chroma.TokenType) Kind {
	switch t {
	case chroma.KeywordType, chroma.NameBuiltin, chroma.NameTag:
		return Built
	case chroma.KeywordConstant, chroma.NameConstant:
		return Number
	case chroma.OperatorWord:
		return Operator
	case chroma.GenericHeading, chroma.GenericSubheading:
		return Keyword
	case chroma.NameFunction, chroma.NameClass, chroma.NameException, chroma.NameDecorator, chroma.NameNamespace:
		return Title
	case chroma.NameAttribute, chroma.NameProperty, chroma.NameBuiltinPseudo, chroma.NameVariable,
		chroma.NameVariableInstance, chroma.NameVariableGlobal, chroma.NameVariableClass, chroma.NameLabel:
		return Attr
	case chroma.GenericDeleted:
		return Deletion
	case chroma.GenericInserted:
		return String
	case chroma.GenericStrong:
		return Bold
	case chroma.GenericEmph:
		return Italic
	}
	switch t.Category() {
	case chroma.Comment:
		return Comment
	case chroma.Keyword:
		return Keyword
	case chroma.LiteralString:
		return String
	case chroma.LiteralNumber:
		return Number
	}
	if t.SubCategory() == chroma.LiteralString {
		return String
	}
	if t.SubCategory() == chroma.LiteralNumber {
		return Number
	}
	return Plain
}

// Tok is a run of a line of one kind, in bytes.
type Tok struct {
	Start, End int
	Kind       Kind
}

// tokSlabSize is how many tokens to allocate at once for lines, whose slices share the array: few for a short snippet, which would keep the rest of a large one alive.
func tokSlabSize(lines int) int { return min(8*lines, 1024) }

const maxLexerCacheEntries = 2048

var (
	lexerCacheMu   sync.RWMutex
	lexerCache     = map[string]chroma.Lexer{}
	lexerBaseCache = map[string]chroma.Lexer{}
	coalescedCache = map[chroma.Lexer]chroma.Lexer{}
)

// Lexer is chroma's lexer for a language's name or a file's path,
// coalesced; nil for none.
func Lexer(name string) chroma.Lexer {
	if name == "" {
		return nil
	}
	lexerCacheMu.RLock()
	l, ok := lexerCache[name]
	lexerCacheMu.RUnlock()
	if ok {
		return l
	}

	base := filepath.Base(name)
	useBaseCache := base != name && strings.ContainsRune(base, '.')
	if useBaseCache {
		lexerCacheMu.RLock()
		bl, bok := lexerBaseCache[base]
		lexerCacheMu.RUnlock()
		if bok {
			lexerCacheMu.Lock()
			if len(lexerCache) >= maxLexerCacheEntries {
				clear(lexerCache)
			}
			lexerCache[name] = bl
			lexerCacheMu.Unlock()
			return bl
		}
	}

	raw := lexers.Get(name)
	if raw == nil {
		raw = lexers.Match(name)
	}

	lexerCacheMu.Lock()
	if raw != nil {
		if c, exists := coalescedCache[raw]; exists {
			l = c
		} else {
			l = chroma.Coalesce(raw)
			coalescedCache[raw] = l
		}
	}
	if useBaseCache {
		if len(lexerBaseCache) >= maxLexerCacheEntries {
			clear(lexerBaseCache)
		}
		lexerBaseCache[base] = l
	}
	if len(lexerCache) >= maxLexerCacheEntries {
		clear(lexerCache)
	}
	lexerCache[name] = l
	lexerCacheMu.Unlock()
	return l
}

// LexLines lexes lines with lexer from its root state: the runs of each
// line that are not plain. It takes its time; run it off the engine
// goroutine.
func LexLines(lexer chroma.Lexer, lines []string) [][]Tok {
	out, _ := LexLinesContext(context.Background(), lexer, lines, 0)
	return out
}

// LexLinesContext is LexLines with cancellation and an optional per-line byte
// cap (maxLineBytes > 0 skips lexing lines longer than maxLineBytes, leaving
// them plain). It returns ok == false when ctx is cancelled before completion.
// If the lexer panics partway through, LexLinesContext recovers and leaves the
// lines plain.
func LexLinesContext(ctx context.Context, lexer chroma.Lexer, lines []string, maxLineBytes int) (out [][]Tok, ok bool) {
	if ctx.Err() != nil {
		return nil, false
	}
	out = make([][]Tok, len(lines))
	if lexer == nil || len(lines) == 0 {
		return out, true
	}
	var text string
	if maxLineBytes > 0 {
		total := len(lines) - 1
		hasText := false
		for _, l := range lines {
			if len(l) <= maxLineBytes {
				total += len(l)
				if len(l) > 0 {
					hasText = true
				}
			}
		}
		if !hasText {
			return out, true
		}
		var b strings.Builder
		b.Grow(total)
		for i, l := range lines {
			if i > 0 {
				b.WriteByte('\n')
			}
			if len(l) <= maxLineBytes {
				b.WriteString(l)
			}
		}
		text = b.String()
	} else {
		text = strings.Join(lines, "\n")
	}
	if ctx.Err() != nil {
		return nil, false
	}
	defer func() {
		if recover() != nil {
			if ctx.Err() != nil {
				out, ok = nil, false
				return
			}
			out, ok = make([][]Tok, len(lines)), true
		}
	}()
	it, err := lexer.Tokenise(text, chroma.WithState("root"), chroma.WithEnsureLF(false))
	if err != nil {
		return out, true
	}
	slabSize := tokSlabSize(len(lines))
	var slab []Tok
	lineStart := 0
	flushLine := func(ln int) {
		if len(slab) > lineStart {
			out[ln] = slab[lineStart:len(slab):len(slab)]
			lineStart = len(slab)
		}
	}
	line, col, steps := 0, 0, 0
	for t := range it {
		steps++
		if steps&255 == 0 && ctx.Err() != nil {
			return nil, false
		}
		k := KindOf(t.Type)
		v := t.Value
		for v != "" && line < len(out) {
			i := strings.IndexByte(v, '\n')
			part := v
			if i >= 0 {
				part = v[:i]
			}
			if k != Plain && part != "" {
				if n := len(slab); n > lineStart && slab[n-1].Kind == k && slab[n-1].End == col {
					slab[n-1].End += len(part)
				} else {
					if len(slab) == cap(slab) {
						curLen := len(slab) - lineStart
						next := make([]Tok, curLen, max(slabSize, curLen*2))
						copy(next, slab[lineStart:])
						slab = next
						lineStart = 0
					}
					slab = append(slab, Tok{Start: col, End: col + len(part), Kind: k})
				}
			}
			col += len(part)
			if i < 0 {
				break
			}
			flushLine(line)
			line, col, v = line+1, 0, v[i+1:]
		}
	}
	if line < len(out) {
		flushLine(line)
	}
	if ctx.Err() != nil {
		return nil, false
	}
	return out, true
}

// Highlighter is an app's highlighting of a language, in place of
// chroma's, for the Editor and the DiffView alike. It runs off the engine
// goroutine.
type Highlighter interface {
	// Highlight returns the tokens of lines from to to (exclusive) of
	// lines, a snapshot of the whole text without line breaks: one slice
	// per line, its tokens in bytes of the line.
	Highlight(lines []string, from, to int) [][]Token
}

// Token is a run of a line an app's highlighter colors: from byte Start
// to End, as the kind Kind names (comment, keyword, string, number,
// title, attr, built, deletion).
type Token struct {
	Start, End int
	Kind       string
}

// KindNamed is the Kind a name gives, Plain for none: a decoration's or
// an app's token's.
func KindNamed(name string) Kind {
	switch name {
	case "comment":
		return Comment
	case "keyword":
		return Keyword
	case "string":
		return String
	case "number":
		return Number
	case "title", "function", "type":
		return Title
	case "attr", "property", "variable":
		return Attr
	case "built", "builtin":
		return Built
	case "deletion":
		return Deletion
	case "operator":
		return Operator
	}
	return Plain
}

// HighlightLines runs h over lines from to to and returns their runs as
// Toks, sorted and clipped to each line.
func HighlightLines(h Highlighter, lines []string, from, to int) [][]Tok {
	got := h.Highlight(lines, from, to)
	out := make([][]Tok, to-from)
	slabSize := tokSlabSize(len(out))
	var slab []Tok
	for i := range out {
		if i >= len(got) {
			break
		}
		n := len(lines[from+i])
		lineToks := got[i]
		if len(lineToks) == 0 {
			continue
		}
		if cap(slab)-len(slab) < len(lineToks) {
			slab = make([]Tok, 0, max(slabSize, len(lineToks)))
		}
		start := len(slab)
		for _, t := range lineToks {
			k := KindNamed(t.Kind)
			s, e := max(t.Start, 0), min(t.End, n)
			if k == Plain || s >= e {
				continue
			}
			slab = append(slab, Tok{Start: s, End: e, Kind: k})
		}
		if len(slab) > start {
			row := slab[start:len(slab):len(slab)]
			slices.SortFunc(row, func(a, b Tok) int { return cmp.Compare(a.Start, b.Start) })
			out[i] = row
		}
	}
	return out
}
