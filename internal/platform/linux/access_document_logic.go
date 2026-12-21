package linux

import (
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/clipperhouse/uax29/v2/sentences"
	"github.com/clipperhouse/uax29/v2/words"
)

// This file answers GtkAccessibleText's questions about a document from its
// text alone, so unit tests check them on every host. GTK counts characters
// (code points) where a document counts UTF-16 units.

// GtkAccessibleTextGranularity.
const (
	granularityCharacter = iota
	granularityWord
	granularitySentence
	granularityLine
	granularityParagraph
)

// GtkAccessibleTextContentChange.
const (
	contentChangeInsert = iota
	contentChangeRemove
)

// charsOfUnits returns how many characters the first units UTF-16 units of s hold, a surrogate pair's middle rounding down.
func charsOfUnits(s string, units int) int {
	n, u := 0, 0
	for _, r := range s {
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1
		}
		if u+w > units {
			break
		}
		u += w
		n++
	}
	return n
}

// unitsOfChars returns how many UTF-16 units the first chars characters of s hold.
func unitsOfChars(s string, chars int) int {
	u := 0
	for _, r := range s {
		if chars <= 0 {
			break
		}
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1
		}
		u += w
		chars--
	}
	return u
}

// charByte returns the byte offset of character chars in s, clamped to its length.
func charByte(s string, chars int) int {
	if chars <= 0 {
		return 0
	}
	n := 0
	for i := range s {
		if n == chars {
			return i
		}
		n++
	}
	return len(s)
}

// charsSlice returns s's characters start to end, end below 0 meaning the end.
func charsSlice(s string, start, end int) string {
	a := charByte(s, start)
	if end < 0 {
		return s[a:]
	}
	b := charByte(s, max(end, start))
	return s[a:b]
}

// textAt returns the unit of s that holds character offset, as GTK's pango text does for AT-SPI: from the start of one word, sentence or line to the start of the next, the trailing space or break in it. Offsets are in characters.
func textAt(s string, offset int, granularity int) (start, end int) {
	total := utf8.RuneCountInString(s)
	offset = min(max(offset, 0), total)
	switch granularity {
	case granularityCharacter:
		return offset, min(offset+1, total)
	case granularityWord, granularitySentence:
		return startsAround(segmentStarts(s, granularity == granularityWord), offset, total)
	}
	// Lines and paragraphs are the text's lines: the editor's runs carry no wrap.
	b := charByte(s, offset)
	from := strings.LastIndexByte(s[:b], '\n') + 1
	to := len(s)
	if i := strings.IndexByte(s[b:], '\n'); i >= 0 {
		to = b + i + 1
	}
	return utf8.RuneCountInString(s[:from]), utf8.RuneCountInString(s[:to])
}

// segmentStarts returns where s's words or sentences start, in characters: a word is a segment with a letter or digit in it, so the spaces and punctuation after it join it.
func segmentStarts(s string, word bool) []int {
	var starts []int
	chars, at := 0, 0
	visit := func(from int, seg string) {
		chars += utf8.RuneCountInString(s[at:from])
		at = from
		if !word || strings.IndexFunc(seg, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			starts = append(starts, chars)
		}
	}
	if word {
		for it := words.FromString(s); it.Next(); {
			visit(it.Start(), it.Value())
		}
	} else {
		for it := sentences.FromString(s); it.Next(); {
			visit(it.Start(), it.Value())
		}
	}
	return starts
}

// startsAround returns the span from the last start at or before offset to the next one, from 0 before the first and to total after the last.
func startsAround(starts []int, offset, total int) (int, int) {
	start, end := 0, total
	for _, s := range starts {
		if s <= offset {
			start = s
			continue
		}
		end = s
		break
	}
	return start, end
}

// textChange is how a document's text went from old to new: the characters at start, removed of old's and inserted of new's.
func textChange(old, new string) (start, removed, inserted int) {
	p := 0
	for p < len(old) && p < len(new) && old[p] == new[p] {
		p++
	}
	for p > 0 && p < len(old) && !utf8.RuneStart(old[p]) {
		p--
	}
	s := 0
	for s < len(old)-p && s < len(new)-p && old[len(old)-1-s] == new[len(new)-1-s] {
		s++
	}
	for s > 0 && !utf8.RuneStart(old[len(old)-s]) {
		s--
	}
	return utf8.RuneCountInString(old[:p]), utf8.RuneCountInString(old[p : len(old)-s]), utf8.RuneCountInString(new[p : len(new)-s])
}
