package capture_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestStyleLongWordBreaks(t *testing.T) {
	word := func(top core.Points, maxLines int) core.Node {
		return core.Text{Content: "Pneumonoultramicroscopicsilico", MaxLines: maxLines, Style: core.Style{Position: core.Absolute, Top: core.Pt(top), Width: core.Pt(100)}}
	}
	s := drawStyle(t, core.View{Children: []core.Node{word(0, 0), word(60, 3)}})
	// Left of a macOS window's round corners, which are black.
	if _, _, right, _ := s.ink(0, 170, dark); right > 101 {
		t.Errorf("the text's ink reaches %v in a box 100 wide", right)
	}
}

func TestStyleTabsAdvance(t *testing.T) {
	s := drawStyle(t, core.Text{Content: "|\t|", Style: core.Style{Background: core.RGB(0xffe0a0)}})
	_, _, end, _ := s.ink(-10, 190, func(c color.RGBA) bool { return c.B < 200 })
	if _, _, right, _ := s.ink(-10, 190, dark); right < end-6 || right < 12 {
		t.Errorf("the text's ink ends at %v in a box %v wide", right, end)
	}
}

// Letters taller than their line reach past it, uncut.
func TestStyleLowLinesKeepTheirInk(t *testing.T) {
	letters := func(x, lineHeight core.Points) core.Node {
		return core.Text{Content: "bg", Style: core.Style{Position: core.Absolute, Left: core.Pt(x), FontSize: 24, LineHeight: lineHeight}}
	}
	s := drawStyle(t, core.View{Children: []core.Node{letters(0, 14), letters(80, 48)}})
	_, top, _, bottom := s.ink(0, 60, dark)
	_, wantTop, _, wantBottom := s.ink(80, 140, dark)
	if got, want := bottom-top, wantBottom-wantTop; math.Abs(got-want) > 1 {
		t.Errorf("the letters' ink is %v high on a low line, want %v", got, want)
	}
}
