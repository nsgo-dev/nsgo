package cldr

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Collation compares strings as people sort them, not by code point, in
// the way of ICU's collation without the Unicode Collation Algorithm's
// tables, which would add more than a megabyte to an app. A string is
// compared on four levels, as UCA does:
//
//  1. Primary: the letters without accents, case or width, by canonical
//     and compatibility decomposition (decompose.go): spaces, then
//     punctuation, symbols, digits and letters; letters by script, then
//     the code point of their lowercase form. A few letters UCA treats as
//     variants of others are folded to them (ø to o, ß to ss, æ to ae),
//     and katakana to hiragana.
//  2. Secondary: the accents, left to right (a < á).
//  3. Case: lowercase first, unless upper case is asked to come first.
//  4. Tertiary: the remaining variants, katakana after hiragana and
//     compatibility forms (ĳ, ａ, ｱ) after theirs.
//
// Scripts sort Latin, Greek, Cyrillic, the others, Hangul, kana, Han,
// with a language's own first (Cyrillic in Russian). A language with
// letters of its own sorts them where its alphabet puts them, by CLDR's
// tailorings (tailoring): Swedish å ä ö after z, Spanish ñ after n,
// Turkish ı before i, Czech ch after h. Not there: the order of a
// script's letters other than by code point (Han by pinyin, stroke or
// Korean reading) and French backward accents.

// Sensitivity is which differences between strings Collator.Compare
// tells apart.
type Sensitivity uint8

const (
	// SensitivityVariant tells every difference apart: a ≠ á ≠ A.
	SensitivityVariant Sensitivity = iota
	// SensitivityBase tells only letters apart: a = á = A, a ≠ b.
	SensitivityBase
	// SensitivityAccent tells letters and accents apart: a ≠ á, a = A.
	SensitivityAccent
	// SensitivityCase tells letters and case apart: a = á, a ≠ A.
	SensitivityCase
)

// CaseFirst is which of two strings told apart only by case sorts first.
type CaseFirst uint8

const (
	// CaseFirstAuto follows the locale's -u-kf- extension, else lowercase first.
	CaseFirstAuto CaseFirst = iota
	// CaseFirstUpper sorts uppercase first: A < a.
	CaseFirstUpper
	// CaseFirstLower sorts lowercase first: a < A.
	CaseFirstLower
	// CaseFirstOff sorts as the language does, lowercase first, whatever the
	// locale's -u-kf- says.
	CaseFirstOff
)

// CollateOptions are how a Collator compares strings.
type CollateOptions struct {
	Sensitivity Sensitivity
	// Numeric compares runs of digits by their value: "2" < "10". A
	// locale's -u-kn- extension turns it on too.
	Numeric bool
	// CaseFirst is which case sorts first.
	CaseFirst CaseFirst
	// IgnorePunctuation leaves spaces and punctuation out: "a-b" = "ab".
	IgnorePunctuation bool
	// Search compares for matching rather than sorting, as Intl's usage
	// "search": by the language's search rules where CLDR has them, as
	// German's, where ä matches ae, else by the root order without the
	// language's.
	Search bool
}

// Collator compares strings in a language's way. Its methods are safe
// for concurrent use.
type Collator struct {
	o            CollateOptions
	upper        bool
	turkic       bool
	noVariant    bool // Japanese leaves width and kana to a level Compare does not reach
	pinyin       bool // Chinese sorts pinyin's tones before their bare vowels
	scripts      [scriptCount]uint8
	tailored     []tailor
	contractions []contraction
}

// contraction is letters a language sorts as one: Czech ch after h.
type contraction struct {
	letters string // lowercase
	primary uint32
}

type tailor struct {
	base     rune   // the letter's base, decomposed and lowercase
	marks    string // the accents its decomposition adds to the base
	primary  uint32
	as       string // or the letters it sorts as
	tertiary bool   // as a variant of them by case, not accent
	variant  uint64 // its place among the letters of the same primary
}

// NewCollator returns a collator of locale ("sv", "de-u-kn"), whose
// -u-kn- and -u-kf- extensions turn on numeric order and choose the case
// first where o does not.
func NewCollator(locale string, o CollateOptions) *Collator {
	c := &Collator{o: o}
	lang := ""
	if t, ok := ParseTag(locale); ok {
		lang = t.Lang
		if v, ok := t.Ext["kn"]; ok && (v == "" || v == "true") {
			c.o.Numeric = true
		}
		if o.CaseFirst == CaseFirstAuto && t.Ext["kf"] == "upper" {
			c.upper = true
		}
	}
	if o.CaseFirst == CaseFirstUpper {
		c.upper = true
	}
	if o.Search && !slices.Contains(searchTailored, lang) {
		lang = ""
	}
	c.turkic = lang == "tr" || lang == "az"
	c.noVariant = lang == "ja"
	c.pinyin = (lang == "zh" || lang == "yue") && !o.Search
	var first []int
	if !o.Search {
		first = reordering(lang)
	}
	for i, sc := range first {
		c.scripts[sc] = uint8(i)
	}
	next := uint8(len(first))
	for sc := range scriptCount {
		if !slices.Contains(first, sc) {
			c.scripts[sc] = next
			next++
		}
	}
	rules := tailoring(lang)
	if o.Search && lang == "de" {
		rules = append(rules, germanSearch...)
	}
	for _, t := range rules {
		if t.letters != "" {
			if o.Search {
				continue // searching matches a contraction's letters one by one
			}
			c.contractions = append(c.contractions, contraction{letters: t.letters, primary: c.primaryOf(t.after) + t.rank})
			continue
		}
		d := decomposed(t.letter)
		base, size := utf8.DecodeRuneInString(d)
		if t.as != "" {
			c.tailored = append(c.tailored, tailor{base: base, marks: d[size:], as: t.as, tertiary: t.tertiary, variant: 0x100 + uint64(t.letter)})
			continue
		}
		var variant uint64
		for _, o := range rules {
			if o.letter == t.letter {
				break
			}
			if o.as == "" && o.after == t.after && o.rank == t.rank {
				variant++
			}
		}
		c.tailored = append(c.tailored, tailor{base: base, marks: d[size:], primary: c.primaryOf(t.after) + t.rank, variant: variant})
	}
	// The longest decompositions first, so å matches before a would.
	slices.SortStableFunc(c.tailored, func(a, b tailor) int { return len(b.marks) - len(a.marks) })
	return c
}

// Compare returns -1, 0 or 1 as a sorts before, with or after b.
func (c *Collator) Compare(a, b string) int {
	if a == b {
		return 0
	}
	ka, kb := c.key(a), c.key(b)
	if r := slices.Compare(ka.primary, kb.primary); r != 0 {
		return r
	}
	if c.o.Sensitivity == SensitivityVariant || c.o.Sensitivity == SensitivityAccent {
		if r := slices.Compare(ka.secondary, kb.secondary); r != 0 {
			return r
		}
	}
	if c.o.Sensitivity == SensitivityVariant || c.o.Sensitivity == SensitivityCase {
		if r := slices.Compare(ka.cases, kb.cases); r != 0 {
			return r
		}
	}
	if c.o.Sensitivity == SensitivityVariant && !c.noVariant {
		return slices.Compare(ka.tertiary, kb.tertiary)
	}
	return 0
}

// Weights' groups: spaces < punctuation < symbols < digits < letters.
const (
	spaceWeight  uint32 = 0x0100_0000
	punctWeight  uint32 = 0x0200_0000
	symbolWeight uint32 = 0x0300_0000
	digitWeight  uint32 = 0x0400_0000
	letterBase   uint32 = 0x0500_0000
	// letterGap is how far apart letters' primaries are: room for the
	// letters a language puts after one (Estonian puts four after w).
	letterGap uint32 = 16
)

// scriptGap is how far apart scripts' letters are: room for every code
// point's.
const scriptGap uint32 = 0x0120_0000

// Scripts, in the order UCA sorts them: Latin, Greek, Cyrillic, the
// others by code point, Hangul, kana, Bopomofo, then Han.
const (
	latn = iota
	grek
	cyrl
	otherScripts
	hang
	kana
	bopo
	hani
	scriptCount
)

// scriptOf returns the script of a letter, as far as collation tells
// scripts apart.
func scriptOf(r rune) int {
	switch {
	case r < 0x0250, r >= 0x1E00 && r <= 0x1EFF, r >= 0x2C60 && r <= 0x2C7F, r >= 0xA720 && r <= 0xA7FF, r >= 0xAB30 && r <= 0xAB6F:
		return latn
	case r >= 0x0370 && r <= 0x03FF, r >= 0x1F00 && r <= 0x1FFF:
		return grek
	case r >= 0x0400 && r <= 0x052F, r >= 0x1C80 && r <= 0x1C8F, r >= 0x2DE0 && r <= 0x2DFF, r >= 0xA640 && r <= 0xA69F:
		return cyrl
	case r >= 0x1100 && r <= 0x11FF, r >= 0x3130 && r <= 0x318F, r >= 0xA960 && r <= 0xA97F, r >= 0xAC00 && r <= 0xD7FF:
		return hang
	case r >= 0x3040 && r <= 0x30FF, r >= 0x31F0 && r <= 0x31FF, r >= 0x1B000 && r <= 0x1B16F:
		return kana
	case r >= 0x3100 && r <= 0x312F, r >= 0x31A0 && r <= 0x31BF:
		return bopo
	case r >= 0x2E80 && r <= 0x2FDF, r == 0x3005, r == 0x3007, r >= 0x3021 && r <= 0x3029, r >= 0x3400 && r <= 0x4DBF,
		r >= 0x4E00 && r <= 0x9FFF, r >= 0xF900 && r <= 0xFAFF, r >= 0x20000 && r <= 0x3FFFF:
		return hani
	}
	return otherScripts
}

// reorderings are the scripts a language sorts first, in its order, by
// CLDR's tailorings' [reorder].
func reordering(lang string) []int {
	switch lang {
	case "ru", "uk", "be", "bg", "mk", "sr", "kk", "ky", "mn", "tg", "tt":
		return []int{cyrl}
	case "el":
		return []int{grek}
	case "hr", "bs":
		return []int{latn, cyrl}
	case "ja":
		return []int{latn, kana, hani}
	case "ko":
		return []int{hang, hani}
	case "zh", "yue":
		return []int{hani, bopo}
	}
	return nil
}

// primaryOf returns a letter's primary weight: its script's place, then
// its code point; dotless ı follows i.
func (c *Collator) primaryOf(r rune) uint32 {
	if r == 'ı' {
		return c.primaryOf('i') + letterGap/2
	}
	return letterBase + uint32(c.scripts[scriptOf(r)])*scriptGap + uint32(r)*letterGap
}

// sortKey is a string's weights by level, one secondary, case and
// tertiary weight per primary.
type sortKey struct {
	primary         []uint32
	secondary       []uint64
	cases, tertiary []uint8
	bare            uint64 // the secondary weight of a letter without accents
}

func (k *sortKey) push(primary uint32, upper bool, variant uint8) {
	k.primary = append(k.primary, primary)
	k.secondary = append(k.secondary, k.bare)
	var c uint8
	if upper {
		c = 1
	}
	k.cases = append(k.cases, c)
	k.tertiary = append(k.tertiary, variant)
}

// accent adds a secondary weight to the last letter's; later accents
// weigh less.
func (k *sortKey) accent(w uint64) {
	n := len(k.secondary)
	switch {
	case n == 0:
	case k.secondary[n-1] == k.bare:
		k.secondary[n-1] = w
	default:
		k.secondary[n-1] = k.secondary[n-1]<<18 + w
	}
}

// markOrder are the commonest accents in the order of their secondary
// weights in UCA's table, which sorts á before à before ä.
const markOrder = "\u0301\u0300\u0306\u0302\u030c\u030a\u0308\u030b\u0303\u0307\u0327\u0328\u0304"

// pinyinBare is the secondary weight of a bare letter in Chinese, after
// pinyin's four tones (ā á ǎ à), which sort before it.
const pinyinBare = 0x08

// markWeight returns a combining mark's secondary weight: by markOrder,
// else after them by code point; in Chinese, pinyin's tones first.
func (c *Collator) markWeight(base, m rune) uint64 {
	if c.pinyin && strings.ContainsRune("aeiouü", base) {
		switch m {
		case '\u0304', '\u0301', '\u030c', '\u0300':
			return uint64(strings.IndexRune("\u0304\u0301\u030c\u0300", m)/2) + 1
		}
	}
	if c.pinyin {
		return pinyinBare + markWeight(m)
	}
	return markWeight(m)
}

func markWeight(m rune) uint64 {
	for i, r := range []rune(markOrder) {
		if r == m {
			return uint64(i) + 1
		}
	}
	return 0x100 + uint64(m)
}

// fold is a letter UCA sorts as a variant of others, which no canonical
// decomposition gives: its base letters and the secondary weight that
// tells it apart from them.
type fold struct {
	base string
	mark uint32
}

func foldOf(r rune) (fold, bool) {
	switch r {
	case 'ø':
		return fold{"o", 0x0338}, true
	case 'đ':
		return fold{"d", 0x0335}, true
	case 'ħ':
		return fold{"h", 0x0335}, true
	case 'ŧ':
		return fold{"t", 0x0335}, true
	case 'ð':
		return fold{"d", 0x0336}, true
	case 'ł':
		return fold{"l", 0x0337}, true
	case 'ß':
		return fold{"ss", 0x00DF}, true
	case 'æ':
		return fold{"ae", 0x00E6}, true
	case 'œ':
		return fold{"oe", 0x0153}, true
	}
	return fold{}, false
}

func (c *Collator) key(s string) sortKey {
	// The string decomposed: each starter with the marks after it, and
	// where compatibility decompositions went.
	var b strings.Builder
	var compat [][2]int
	for _, r := range s {
		if v, ok := lookupDecomposition(compatRunes[:], compatOffsets[:], compatText, r); ok {
			compat = append(compat, [2]int{b.Len(), b.Len() + len(v)})
			b.WriteString(v)
			continue
		}
		b.WriteString(decomposed(r))
	}
	d := b.String()
	var k sortKey
	if c.pinyin {
		k.bare = pinyinBare
	}
	for i := 0; i < len(d); {
		start := i
		r, size := utf8.DecodeRuneInString(d[i:])
		i += size
		marksEnd := i
		for marksEnd < len(d) {
			m, n := utf8.DecodeRuneInString(d[marksEnd:])
			if !unicode.Is(unicode.Mn, m) && !unicode.Is(unicode.Me, m) {
				break
			}
			marksEnd += n
		}
		marks := d[i:marksEnd]
		i = marksEnd
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			// A mark with no letter before it.
			k.accent(c.markWeight(0, r))
			for _, m := range marks {
				k.accent(c.markWeight(0, m))
			}
			continue
		}
		var variant uint8
		for _, c := range compat {
			if start >= c[0] && start < c[1] {
				variant = 2 // a compatibility form: ĳ, ｱ, ａ
			}
		}
		switch {
		case r >= 0x30A1 && r <= 0x30F6:
			r -= 0x60 // katakana
			variant++
		case r == '’':
			// CLDR's root sorts it as the apostrophe with an accent.
			r, marks = '\'', "\u2019"+marks
		}
		lower := unicode.ToLower(r)
		if c.turkic {
			switch {
			case r == 'I' && strings.HasPrefix(marks, "\u0307"):
				lower, marks = 'i', marks[len("\u0307"):]
			case r == 'I':
				lower = 'ı'
			}
		}
		upper := lower != r
		if c.upper {
			upper = !upper
		}
		if n, primary, ok := c.contract(lower, marks, d[i:]); ok {
			k.push(primary, upper, variant)
			i += n
			continue
		}
		if t, rest, ok := c.tailor(lower, marks); ok {
			switch {
			case t.as != "":
				for _, b := range t.as {
					if t.tertiary {
						variant = 3
					}
					k.push(c.primaryOf(b), upper, variant)
				}
				if !t.tertiary {
					k.accent(t.variant)
				}
			default:
				k.push(t.primary, upper, variant)
				k.accent(t.variant)
			}
			for _, m := range rest {
				k.accent(c.markWeight(t.base, m))
			}
			continue
		}
		if v, ok := digitValue(r); ok {
			if c.o.Numeric && marks == "" {
				digits := []uint32{v}
				for i < len(d) {
					n, size := utf8.DecodeRuneInString(d[i:])
					v, ok := digitValue(n)
					if !ok {
						break
					}
					digits = append(digits, v)
					i += size
				}
				start := 0
				for start < len(digits)-1 && digits[start] == 0 {
					start++
				}
				digits = digits[start:]
				// The length first: more digits is a larger number.
				k.push(digitWeight+0x10000+uint32(len(digits)), false, 0)
				for _, v := range digits {
					k.push(digitWeight+v, false, 0)
				}
				continue
			}
			k.push(digitWeight+v, false, variant)
		} else if f, ok := foldOf(lower); ok {
			for _, b := range f.base {
				k.push(c.primaryOf(b), upper, variant)
			}
			k.accent(0x100 + uint64(f.mark))
		} else if unicode.IsLetter(lower) {
			k.push(c.primaryOf(lower), upper, variant)
		} else if unicode.IsNumber(r) {
			k.push(digitWeight+0x20000+uint32(r), false, variant)
		} else if unicode.IsSpace(r) || unicode.IsPunct(r) {
			if c.o.IgnorePunctuation {
				continue
			}
			if unicode.IsSpace(r) {
				k.push(spaceWeight+uint32(r), false, variant)
			} else {
				k.push(punctWeight+symbolOrder(r), false, variant)
			}
		} else {
			k.push(symbolWeight+symbolOrder(r), false, variant)
		}
		for _, m := range marks {
			k.accent(c.markWeight(lower, m))
		}
	}
	return k
}

// symbolsInOrder are the commonest punctuation and symbols in the order
// of UCA's table.
const symbolsInOrder = "_-–—,;:!?.…·'‘’\"“”()[]{}§¶@*/\\&#%`^°©®+±÷×<=>|~¤¢$£¥€"

// symbolOrder returns the weight of punctuation or a symbol within its
// group: by symbolsInOrder, else after them by code point.
func symbolOrder(r rune) uint32 {
	if i := strings.IndexRune(symbolsInOrder, r); i >= 0 {
		return uint32(i)
	}
	return 0x100 + uint32(r)
}

// contract reports whether the letter first, with marks, and what
// follows it in d start one of the language's contractions, returning
// how much of d it takes and its primary weight.
func (c *Collator) contract(first rune, marks, d string) (int, uint32, bool) {
	if marks != "" {
		return 0, 0, false
	}
	for _, t := range c.contractions {
		want, size := utf8.DecodeRuneInString(t.letters)
		if want != first {
			continue
		}
		rest, n := t.letters[size:], 0
		for rest != "" {
			r, size := utf8.DecodeRuneInString(d[n:])
			w, wsize := utf8.DecodeRuneInString(rest)
			if size == 0 || unicode.ToLower(r) != w {
				break
			}
			n += size
			rest = rest[wsize:]
		}
		if rest != "" {
			continue
		}
		// A mark on the last letter breaks the contraction.
		if m, _ := utf8.DecodeRuneInString(d[n:]); unicode.Is(unicode.Mn, m) {
			continue
		}
		return n, t.primary, true
	}
	return 0, 0, false
}

// tailor returns the language's own letter of base and marks, if it has
// one, and the marks left over.
func (c *Collator) tailor(base rune, marks string) (tailor, string, bool) {
	for _, t := range c.tailored {
		if t.base == base && strings.HasPrefix(marks, t.marks) {
			return t, marks[len(t.marks):], true
		}
	}
	return tailor{}, "", false
}

// digitValue returns the value of a decimal digit of any script.
func digitValue(r rune) (uint32, bool) {
	if r >= '0' && r <= '9' {
		return uint32(r - '0'), true
	}
	if r < 0x80 || !unicode.IsDigit(r) {
		return 0, false
	}
	// Decimal digits come in runs of ten from zero.
	n := uint32(0)
	for unicode.IsDigit(r - 1) {
		r--
		n++
	}
	return n % 10, true
}

// decomposed returns r's canonical decomposition, or r.
func decomposed(r rune) string {
	if d, ok := lookupDecomposition(decompRunes[:], decompOffsets[:], decompText, r); ok {
		return d
	}
	return string(r)
}

// lookupDecomposition returns r's decomposition in a table of
// decompose.go.
func lookupDecomposition(runes []rune, offsets []uint16, text string, r rune) (string, bool) {
	if i, ok := slices.BinarySearch(runes, r); ok {
		return text[offsets[i]:offsets[i+1]], true
	}
	return "", false
}

// tailored is a letter a language sorts apart from its base letter:
// after another letter, at a rank among those after it, or as other
// letters, told apart from them by an accent. Letters of the same rank
// are one letter told apart by their accents, in the order listed
// (Swedish ä then æ).
type tailored struct {
	letter, after rune
	rank          uint32
	as            string
	tertiary      bool // as sorts it as a variant of case, not of accent
	// letters is a contraction's letters, Czech ch, which sort as one
	// letter; letter is then 0.
	letters string
}

// searchTailored are the languages whose search collation keeps their
// letters, as their CLDR tailorings import their standard order.
var searchTailored = []string{"da", "de", "es", "fi", "is", "nb", "nn", "no", "pl", "sv", "tr", "az", "hr", "bs", "sk"}

// germanSearch are the letters German's search collation matches with
// their spellings without umlauts: ä with ae.
var germanSearch = []tailored{{letter: 'ä', as: "ae"}, {letter: 'ö', as: "oe"}, {letter: 'ü', as: "ue"}}

// tailoring returns the letters lang sorts apart from their base letters,
// the single letters of CLDR's collation tailorings.
func tailoring(lang string) []tailored {
	after := func(letter, anchor rune, rank uint32) tailored {
		return tailored{letter: letter, after: anchor, rank: rank}
	}
	as := func(letter rune, letters string) tailored { return tailored{letter: letter, as: letters} }
	thorn := tailored{letter: 'þ', as: "th", tertiary: true}
	contraction := func(letters string, anchor rune, rank uint32) tailored {
		return tailored{letters: letters, after: anchor, rank: rank}
	}
	switch lang {
	case "sv":
		return []tailored{thorn, as('ü', "y"), as('ű', "y"), after('å', 'z', 1), after('ä', 'z', 2), after('æ', 'z', 2), after('ę', 'z', 2),
			after('ö', 'z', 3), after('ø', 'z', 3), after('ő', 'z', 3), after('œ', 'z', 3), after('ô', 'z', 3)}
	case "fi":
		return []tailored{as('w', "v"), as('ü', "y"), as('ű', "y"), after('å', 'þ', 1), after('ä', 'þ', 2), after('æ', 'þ', 2),
			after('ö', 'þ', 3), after('ø', 'þ', 3)}
	case "da":
		return []tailored{thorn, as('ü', "y"), as('ű', "y"), after('æ', 'z', 1), after('ä', 'z', 1),
			after('ø', 'z', 2), after('ö', 'z', 2), after('ő', 'z', 2), after('å', 'z', 3)}
	case "nb", "nn", "no":
		return []tailored{thorn, as('ü', "y"), as('ű', "y"), after('æ', 'z', 1), after('ä', 'z', 1),
			after('ø', 'z', 2), after('ö', 'z', 2), after('ő', 'z', 2), after('œ', 'z', 2), after('å', 'z', 3)}
	case "es":
		return []tailored{after('ñ', 'n', 1)}
	case "tr", "az":
		// Dotless ı before i: i is moved after it.
		return []tailored{after('ç', 'c', 1), after('ğ', 'g', 1), after('i', 'ı', 1), after('ö', 'o', 1), after('ş', 's', 1), after('ü', 'u', 1)}
	case "pl":
		return []tailored{after('ą', 'a', 1), after('ć', 'c', 1), after('ę', 'e', 1), after('ł', 'l', 1), after('ń', 'n', 1), after('ó', 'o', 1),
			after('ś', 's', 1), after('ź', 'z', 1), after('ż', 'z', 2)}
	case "cs":
		return []tailored{after('č', 'c', 1), contraction("ch", 'h', 1), after('ř', 'r', 1), after('š', 's', 1), after('ž', 'z', 1)}
	case "sk":
		return []tailored{after('ä', 'a', 1), after('č', 'c', 1), contraction("ch", 'h', 1), after('ô', 'o', 1), after('ř', 'r', 1),
			after('š', 's', 1), after('ž', 'z', 1)}
	case "et":
		// z follows š, before t.
		return []tailored{after('š', 's', 1), after('z', 's', 2), after('ž', 's', 3),
			after('õ', 'w', 1), after('ä', 'w', 2), after('ö', 'w', 3), after('ü', 'w', 4)}
	case "hu":
		return []tailored{after('ö', 'o', 1), after('ő', 'o', 1), after('ü', 'u', 1), after('ű', 'u', 1)}
	case "ro":
		return []tailored{after('ă', 'a', 1), after('â', 'a', 2), after('î', 'i', 1), after('ș', 's', 1), after('ş', 's', 1),
			after('ț', 't', 1), after('ţ', 't', 1)}
	case "is":
		return []tailored{after('á', 'a', 1), after('ð', 'd', 1), after('é', 'e', 1), after('í', 'ı', 1), after('ó', 'o', 1),
			after('ú', 'u', 1), after('ý', 'y', 1), after('æ', 'þ', 1), after('ä', 'þ', 1), after('ö', 'þ', 2), after('ø', 'þ', 2), after('å', 'þ', 3)}
	case "lt":
		return []tailored{as('y', "i"), after('č', 'c', 1), after('š', 's', 1), after('ž', 'z', 1)}
	case "lv":
		// y after i, before dotless ı.
		return []tailored{after('ā', 'a', 1), after('ē', 'e', 1), after('ī', 'i', 1), after('ū', 'u', 1),
			after('y', 'i', letterGap/2-1), after('č', 'c', 1), after('ģ', 'g', 1), after('ķ', 'k', 1), after('ļ', 'l', 1), after('ņ', 'n', 1),
			after('š', 's', 1), after('ž', 'z', 1)}
	case "hr", "bs", "sl":
		return []tailored{after('č', 'c', 1), after('ć', 'c', 2), after('đ', 'd', 1), after('š', 's', 1), after('ž', 'z', 1)}
	}
	return nil
}
