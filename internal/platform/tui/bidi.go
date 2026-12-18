package tui

import (
	"slices"
	"unicode/utf8"

	"golang.org/x/text/unicode/bidi"
)

// visualOrder returns the order a line's glyphs show in, by the Unicode
// bidirectional algorithm, or nil when it is their logical order. text is
// the paragraph the glyphs' byte offsets index; rtl makes the base
// direction right to left, which otherwise follows the first strong
// character. The runs alternate between the base level and the one above
// it, which covers right-to-left words and numbers and left-to-right
// words in either direction of paragraph.
func visualOrder(text string, glyphs []glyph, rtl bool) (order []int) {
	if len(glyphs) == 0 {
		return nil
	}
	line := text[glyphs[0].start:glyphs[len(glyphs)-1].end]
	base := bidi.LeftToRight
	if rtl {
		base = bidi.RightToLeft
	} else {
	first:
		for _, r := range line {
			p, _ := bidi.LookupRune(r)
			switch p.Class() {
			case bidi.R, bidi.AL:
				base = bidi.RightToLeft
				break first
			case bidi.L:
				break first
			}
		}
	}
	if base == bidi.LeftToRight && !hasRTL(line) {
		return nil
	}
	defer func() {
		// The package panics on some malformed brackets: keep the order.
		if recover() != nil {
			order = nil
		}
	}()
	var p bidi.Paragraph
	if _, err := p.SetString(line, bidi.DefaultDirection(base)); err != nil {
		return nil
	}
	o, err := p.Order()
	if err != nil {
		return nil
	}
	// The glyph each rune starts, by rune index in line.
	runeGlyph := make([]int, 0, utf8.RuneCountInString(line))
	for i, g := range glyphs {
		n := utf8.RuneCountInString(text[g.start:g.end])
		for k := range n {
			if k == 0 {
				runeGlyph = append(runeGlyph, i)
			} else {
				runeGlyph = append(runeGlyph, -1)
			}
		}
	}
	type run struct {
		glyphs []int
		rtl    bool
	}
	var runs []run
	for i := range o.NumRuns() {
		r := o.Run(i)
		start, end := r.Pos()
		var gs []int
		for k := start; k <= end && k < len(runeGlyph); k++ {
			if runeGlyph[k] >= 0 {
				gs = append(gs, runeGlyph[k])
			}
		}
		if len(gs) > 0 {
			runs = append(runs, run{gs, r.Direction() == bidi.RightToLeft})
		}
	}
	// Levels: the base's for runs of its direction, one above for the
	// rest. Reverse each run above level 0, then, in a right-to-left
	// paragraph, the line.
	for _, r := range runs {
		if r.rtl {
			slices.Reverse(r.glyphs)
		}
	}
	if base == bidi.RightToLeft {
		slices.Reverse(runs)
	}
	for _, r := range runs {
		order = append(order, r.glyphs...)
	}
	if len(order) != len(glyphs) {
		return nil
	}
	return order
}

func hasRTL(s string) bool {
	for _, r := range s {
		if r < 0x0590 {
			continue
		}
		p, _ := bidi.LookupRune(r)
		if c := p.Class(); c == bidi.R || c == bidi.AL {
			return true
		}
	}
	return false
}
