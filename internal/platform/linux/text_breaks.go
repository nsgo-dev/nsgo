package linux

import (
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file trims and closes Pango's line breaks from the text alone, so unit
// tests check them on every host.

// isPangoLineBreak reports whether r is a line break Pango recognizes.
// Paragraph delimiters (\n, \r, \r\n and U+2029) sit between Pango's lines,
// U+2028 stays in its line's length, and NEL, VT and FF are ordinary content.
func isPangoLineBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029'
}

// pangoContentEnd returns the byte offset where the content of text[start:end]
// ends without its trailing Pango line breaks. An incomplete or invalid UTF-8
// sequence is content, not a break.
func pangoContentEnd(text string, start, end int) int {
	start = min(max(start, 0), len(text))
	end = min(max(end, start), len(text))
	for end > start {
		r, n := utf8.DecodeLastRuneInString(text[start:end])
		if !isPangoLineBreak(r) {
			break
		}
		end -= n
	}
	return end
}

// closePangoCaretLines closes each caret line's End at the next line's Start,
// so a paragraph delimiter between Pango's lines stays in the line before it,
// while a soft wrap or U+2028 already ends where the next line starts.
func closePangoCaretLines(lines driver.CaretLayout) {
	for i := 0; i+1 < len(lines); i++ {
		lines[i].End = max(lines[i].End, lines[i+1].Start)
	}
}
