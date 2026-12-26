// Package i18n says an app's messages in the language it shows: what the
// code nsgo writes from a package's catalogs (locales/*.yaml) runs on.
// Apps call that generated code, and Language for the language itself.
//
// A catalog's languages are its own and those other packages supply, as
// an app supplies German to NSGo's base. The app's catalog decides which
// language the app shows; every other package's messages follow it.
package i18n

import (
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// Catalog is the languages a package's messages are written in: its
// source language, first, its translations, and the languages other
// packages supply. The code nsgo writes makes one per package.
type Catalog struct {
	mu       sync.RWMutex
	langs    []string
	langsGen uint64
	matched  map[string]string
	// Message schema registered by Define; indexed lazily on first Merge.
	textKeys  []string
	formatted []MessageSpec
	schema    map[string][]Param
}

// NewCatalog returns the languages of a catalog written in source.
func NewCatalog(source string, translations ...string) *Catalog {
	return &Catalog{langs: append([]string{source}, translations...)}
}

// Source returns the language the catalog is written in, or ""
// for a catalog with no languages yet.
func (c *Catalog) Source() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.langs) == 0 {
		return ""
	}
	return c.langs[0]
}

// Languages returns the catalog's languages, the source's first.
func (c *Catalog) Languages() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.langs)
}

// Add adds a language another package supplies the messages of.
func (c *Catalog) Add(lang string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if slices.Contains(c.langs, lang) {
		return
	}
	c.langs = append(c.langs, lang)
	c.langsGen++
	c.matched = nil
}

// Match returns the catalog's language that suits locale best, as
// zh-Hant suits zh-TW and de suits de-CH, or the source language when
// none does. A pseudo locale (IsPseudo) suits every catalog.
func (c *Catalog) Match(locale string) string {
	if IsPseudo(locale) {
		return locale
	}
	c.mu.RLock()
	lang, ok := c.matched[locale]
	c.mu.RUnlock()
	if ok {
		return lang
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.matched == nil {
		c.matched = map[string]string{}
	}
	lang = cldr.MatchCatalog(c.langs, locale)
	c.matched[locale] = lang
	return lang
}

// SetApp makes c the app's catalog: the languages it shows
// (core.SetSurfaceLanguageMatch), nil none. The code nsgo writes for the
// catalogs of nsgo.yaml's i18n calls it.
func SetApp(c *Catalog) {
	if c == nil {
		core.SetLanguageMatch(nil)
		return
	}
	core.SetSurfaceLanguageMatch(c.MatchFor)
}

// Language returns the language the app shows under cx
// (core.Env.Language): of its catalog's languages, the one that suits the
// locale it runs in best, else its source language; English for an app
// without a catalog. Read in a binding, it follows the language as it
// changes, as Scope.SetLocale or the user changes it.
func Language(cx *core.Scope) string {
	if lang := cx.Env().Language(); lang != "" {
		return lang
	}
	return "en"
}

var parents sync.Map // string → string

// Parent returns the language a message missing in lang is looked up in
// next, by CLDR's parent locales: en-001 for en-AU, en for en-001,
// zh-Hant for zh-TW; "" after the language alone.
func Parent(lang string) string {
	if p, ok := parents.Load(lang); ok {
		return p.(string)
	}
	p := cldr.ParentLocale(lang)
	parents.Store(lang, p)
	return p
}

// The pseudo locales, which test an app's layouts before any translation
// exists, as Android's do: every catalog says its source language's
// messages transformed in them.
const (
	// PseudoAccents is en-XA: letters accented, messages a third longer
	// and bracketed, "[Šöŕţ ƀý name one]", so text that is not in a
	// catalog, is cut, or is pieced together shows.
	PseudoAccents = cldr.PseudoAccents
	// PseudoBidi is ar-XB: each word shown right to left, and the app
	// laid out right to left, so what does not mirror shows.
	PseudoBidi = cldr.PseudoBidi
)

// IsPseudo reports whether lang is a pseudo locale, en-XA or ar-XB.
func IsPseudo(lang string) bool { return cldr.IsPseudo(lang) }

// Pseudo transforms s, a message in the source language whose arguments
// are marked (Arg), as the pseudo locale lang shows it. The code nsgo
// writes calls it.
func Pseudo(lang, s string) string { return cldr.Pseudolocalize(lang, s) }

// Arg marks what an argument wrote in a message Pseudo transforms, which
// keeps it as written. The code nsgo writes calls it.
func Arg(s string) string { return cldr.ArgStart + s + cldr.ArgEnd }

// Texts are a catalog's messages without arguments in one language, by
// index, "" where the language lacks one. The code nsgo writes holds a
// language's as one string, which the linker writes as it is, rather
// than a string for each, whose header the program must fix up.
type Texts struct {
	text string
	lens []uint16
	once sync.Once
	ends []uint32
	// quoted are the texts that do not stand in their line as they are.
	quoted map[int]string
}

// NewTexts returns the texts in text, one after another, each as long in
// bytes as lens says.
func NewTexts(text string, lens []uint16) *Texts { return &Texts{text: text, lens: lens} }

// NewTextLines returns the texts in text, a line break and then a line for
// each. A line that starts with a double quote is a text as a Go string
// literal. A line for each lets version control merge two changes of a
// catalog, which it cannot with all texts on one line.
func NewTextLines(text string) *Texts { return &Texts{text: text} }

// At returns the message at i, "" where the language lacks it.
func (t *Texts) At(i int) string {
	t.once.Do(t.index)
	if t.lens != nil {
		return t.text[t.ends[i]:t.ends[i+1]]
	}
	if s, ok := t.quoted[i]; ok {
		return s
	}
	return t.text[t.ends[i]+1 : t.ends[i+1]]
}

// index finds where the texts end: with lines, at the line break before the
// first and after each.
func (t *Texts) index() {
	if t.lens != nil {
		t.ends = make([]uint32, len(t.lens)+1)
		for j, n := range t.lens {
			t.ends[j+1] = t.ends[j] + uint32(n)
		}
		return
	}
	t.ends = make([]uint32, 0, strings.Count(t.text, "\n"))
	for end := range len(t.text) {
		if t.text[end] != '\n' {
			continue
		}
		if n := len(t.ends); n > 0 {
			line := t.text[t.ends[n-1]+1 : end]
			if strings.HasPrefix(line, `"`) {
				if s, err := strconv.Unquote(line); err == nil {
					if t.quoted == nil {
						t.quoted = map[int]string{}
					}
					t.quoted[n-1] = s
				}
			}
		}
		t.ends = append(t.ends, uint32(end))
	}
}
