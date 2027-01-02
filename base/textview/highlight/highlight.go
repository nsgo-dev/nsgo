// Package highlight colors the code blocks of a TextView with chroma's
// lexers and NSH's reading palette, light and dark. It is a package of
// its own because chroma's lexers add about 4.5 MB to an app.
//
//	textview.TextView{Markdown: reply, Highlighter: highlight.New(cx)}
package highlight

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

// New returns a highlighter colored for the system's appearance, so an
// appearance change colors the code again without lexing it again. A
// language chroma does not know leaves the code plain.
//
// Lexing stays off the engine goroutine unless it is cheap: a block
// lexed before is colored from the cache, and one whose language lexes
// fast enough to take under 2 ms is lexed on the spot. Others show at
// once, plain or with the colors of a block they grew from (code that
// streams in), and are lexed on a goroutine of their own; the result
// colors them again.
func New(cx *core.Scope) textview.Highlighter {
	ready := core.NewSignal(cx, 0)
	var pending sync.Map
	return func(c textview.CodeBlock) []textview.Highlight {
		palette := syntax.Palette(cx)
		ready.Get()
		entry, ok := cachedEntry(c.Language, c.Code)
		switch {
		case ok:
		case cheap(c.Language, len(c.Code)):
			entry = tokensEntry(c.Language, c.Code)
		default:
			entry = grownFromEntry(c.Language, c.Code)
			key := [2]string{c.Language, c.Code}
			if _, running := pending.LoadOrStore(key, true); !running {
				go func() {
					tokensEntry(c.Language, c.Code)
					pending.Delete(key)
					cx.Post(func() { ready.Update(func(n int) int { return n + 1 }) })
				}()
			}
		}
		if entry == nil {
			return nil
		}
		return entry.highlights(palette)
	}
}

// budget is how long a block may take to lex on the engine goroutine.
const budget = 2 * time.Millisecond

// speeds are each language's lexing speed as measured, in time per byte.
var speeds sync.Map

// coalescedLexers caches chroma.Coalesce(lexers.Get(lang)) per lowercased
// language name (storing nil for unknown languages) to avoid repeated lookup
// and wrapper allocations on every lex.
var coalescedLexers sync.Map

func lowerASCII(s string) string {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			return strings.ToLower(s)
		}
	}
	return s
}

func coalescedLexer(language string) chroma.Lexer {
	key := lowerASCII(language)
	if v, ok := coalescedLexers.Load(key); ok {
		if v == nil {
			return nil
		}
		return v.(chroma.Lexer)
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		coalescedLexers.Store(key, nil)
		return nil
	}
	co := chroma.Coalesce(lexer)
	coalescedLexers.Store(key, co)
	return co
}

// cheap reports whether size bytes of language lex within budget, as the
// language lexed before; one not measured yet never is.
func cheap(language string, size int) bool {
	if language == "" || size == 0 {
		return true
	}
	v, ok := speeds.Load(lowerASCII(language))
	return ok && time.Duration(float64(v.(time.Duration))*float64(size)) < budget
}

// token is a run of code of one kind, in bytes.
type token struct {
	start, end int
	kind       syntax.Kind
}

// cacheEntry holds the immutable tokens of one lexed code block and caches the
// colored Highlight slices for light and dark appearance so repeated reads
// share the same read-only backing slice without allocating.
type cacheEntry struct {
	toks  []token
	onceL sync.Once
	light []textview.Highlight
	onceD sync.Once
	dark  []textview.Highlight
}

func (e *cacheEntry) highlights(palette *[syntax.Kinds]core.Style) []textview.Highlight {
	if len(e.toks) == 0 {
		return nil
	}
	if palette == &syntax.Dark {
		e.onceD.Do(func() { e.dark = colorTokens(e.toks, &syntax.Dark) })
		return e.dark
	}
	if palette == &syntax.Light {
		e.onceL.Do(func() { e.light = colorTokens(e.toks, &syntax.Light) })
		return e.light
	}
	return colorTokens(e.toks, palette)
}

func colorTokens(toks []token, palette *[syntax.Kinds]core.Style) []textview.Highlight {
	out := make([]textview.Highlight, len(toks))
	for i, t := range toks {
		out[i] = textview.Highlight{Start: t.start, End: t.end, Style: palette[t.kind]}
	}
	return slices.Clip(out)
}

// cache keeps the tokens of the last blocks lexed, for every view in the
// process: a block shown again, or colored for the other appearance, is
// not lexed again.
var cache = struct {
	sync.Mutex
	entries map[[2]string]*cacheEntry
	order   [][2]string
}{entries: map[[2]string]*cacheEntry{}}

const cacheSize = 64

// cachedEntry returns code's cache entry if it is in the cache.
func cachedEntry(language, code string) (*cacheEntry, bool) {
	if language == "" || code == "" {
		return nil, true
	}
	cache.Lock()
	defer cache.Unlock()
	e, ok := cache.entries[[2]string{language, code}]
	return e, ok
}

// grownFromEntry returns the cache entry of the longest cached block of
// language that code starts with, scanning newest-first so streaming prefixes
// match immediately.
func grownFromEntry(language, code string) *cacheEntry {
	cache.Lock()
	defer cache.Unlock()
	var best *cacheEntry
	at := -1
	for _, k := range slices.Backward(cache.order) {
		if k[0] == language && len(k[1]) > at && len(k[1]) <= len(code) && strings.HasPrefix(code, k[1]) {
			best, at = cache.entries[k], len(k[1])
		}
	}
	return best
}

func tokens(language, code string) []token {
	e := tokensEntry(language, code)
	if e == nil {
		return nil
	}
	return e.toks
}

func tokensEntry(language, code string) *cacheEntry {
	if e, ok := cachedEntry(language, code); ok {
		return e
	}
	key := [2]string{language, code}
	start := time.Now()
	toks := lex(language, code)
	speeds.Store(lowerASCII(language), time.Since(start)/time.Duration(max(len(code), 1)))
	entry := &cacheEntry{toks: toks}
	cache.Lock()
	defer cache.Unlock()
	if existing, ok := cache.entries[key]; ok {
		return existing
	}
	if len(cache.order) == cacheSize {
		delete(cache.entries, cache.order[0])
		copy(cache.order, cache.order[1:])
		cache.order[len(cache.order)-1] = [2]string{}
		cache.order = cache.order[:len(cache.order)-1]
	}
	cache.order = append(cache.order, key)
	cache.entries[key] = entry
	return entry
}

func lex(language, code string) []token {
	return lexWith(coalescedLexer(language), code)
}

func lexWith(lexer chroma.Lexer, code string) (toks []token) {
	if lexer == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			toks = nil
		}
	}()
	it, err := lexer.Tokenise(code, chroma.WithState("root"), chroma.WithEnsureLF(false))
	if err != nil {
		return nil
	}
	out := make([]token, 0, max(len(code)/16, 8))
	at := 0
	for t := range it {
		end := at + len(t.Value)
		if k := syntax.KindOf(t.Type); k != syntax.Plain && end <= len(code) {
			if n := len(out); n > 0 && out[n-1].kind == k && out[n-1].end == at {
				out[n-1].end = end
			} else {
				out = append(out, token{at, end, k})
			}
		}
		at = end
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
