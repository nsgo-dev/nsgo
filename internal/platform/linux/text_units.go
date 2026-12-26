package linux

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system, so unit tests check Linux's Pango unit
// conversions and fractional measurement rules on any host.

// Pango units per logical pixel. Pango's widths and spacing and its absolute
// font sizes use these, so a text's size means what a view's does; its point
// sizes would scale by the context's resolution.
const pangoScale = 1024

func toPango(p driver.Points) int32 {
	v := math.Round(float64(p) * pangoScale)
	if v >= math.MaxInt32 {
		return math.MaxInt32
	}
	if v <= math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}

func fromPango(v int32) driver.Points { return driver.Points(v) / pangoScale }

// pangoWrapWidth is the width in Pango units Pango wraps and ellipsizes at,
// or -1 for unbounded width (Auto or a single-line clipped layout drawn whole,
// which its box cuts).
func pangoWrapWidth(width driver.Points, clippedOneLine bool) int32 {
	if width.IsAuto() || clippedOneLine {
		return -1
	}
	if width <= 0 {
		return 0
	}
	return toPango(width)
}

// letterSpace splits a letter spacing into the Pango units Pango puts before
// and after a cluster, as its distribute_letter_spacing does; negative spacing
// counts as none.
func letterSpace(s driver.Points) (before, after int32) {
	spacing := int32(s * pangoScale)
	if spacing <= 0 {
		return 0, 0
	}
	before = spacing / 2
	if spacing&(pangoScale-1) == 0 {
		before = (before + pangoScale/2) &^ (pangoScale - 1)
	}
	return before, spacing - before
}

// pangoSpacedWidth clamps a letter-spaced layout's required width in Pango
// units to limit when bounded (limit >= 0).
func pangoSpacedWidth(need, limit int32) int32 {
	if limit >= 0 {
		return min(need, limit)
	}
	return need
}

// pangoMeasuredSize converts a Pango layout's logical size (w, h in Pango
// units) to fractional points, leaving device-pixel rounding to the core. When
// a bounded width rounded up by less than half a Pango unit to limit and the
// layout filled limit exactly, the returned width stays within width while
// pangoWrapWidth(size.Width, false) still yields limit.
func pangoMeasuredSize(w, h int32, width driver.Points, limit int32) driver.Size {
	size := driver.Size{Width: fromPango(w), Height: fromPango(h)}
	if !width.IsAuto() && limit >= 0 && w == limit {
		size.Width = min(size.Width, max(width, 0))
	}
	return size
}

// keepAllRuneRanges converts driver.KeepAllWordRanges's UTF-8 byte ranges into character (rune) offset ranges for GtkTextBuffer iterators.
func keepAllRuneRanges(text string) [][2]int {
	return runeRanges(text, driver.KeepAllWordRanges(text))
}

// unhyphenatedRanges returns the UTF-8 byte ranges of text whose line breaks take no hyphen: all of it but its soft hyphens, each of which shows as one where a line breaks after it. Pango 1.50 and later leave the break at a range's end as it was, and earlier ones go by the character before a break.
func unhyphenatedRanges(text string) (out [][2]int) {
	const softHyphen = "\u00ad"
	at := 0
	for part := range strings.SplitSeq(text, softHyphen) {
		if part != "" {
			out = append(out, [2]int{at, at + len(part)})
		}
		at += len(part) + len(softHyphen)
	}
	return out
}

// runeRanges converts text's UTF-8 byte ranges, in order, into character ranges.
func runeRanges(text string, bytes [][2]int) [][2]int {
	if len(bytes) == 0 {
		return nil
	}
	out := make([][2]int, 0, len(bytes))
	pos, runeIdx := 0, 0
	for _, r := range bytes {
		runeIdx += utf8.RuneCountInString(text[pos:r[0]])
		start := runeIdx
		runeIdx += utf8.RuneCountInString(text[r[0]:r[1]])
		out = append(out, [2]int{start, runeIdx})
		pos = r[1]
	}
	return out
}
