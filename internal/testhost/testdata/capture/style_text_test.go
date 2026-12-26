package capture_test

import (
	"math"
	"strings"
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

// A tab goes to the next multiple of eight of the spaces of the text's own font, so text after tabs is where the same text after spaces is.
func TestStyleTabsAdvance(t *testing.T) {
	spaces := func(n int) string { return strings.Repeat(" ", n) }
	big := core.Style{FontSize: 28}
	rows := []struct {
		name, tabs, spaces string
		height             float64
		style              core.Style
		spans              []core.Span
	}{
		{"a tab", "|\t|", spaces(8) + "|", 20, core.Style{}, nil},
		{"two tabs", "|\t\t|", spaces(16) + "|", 20, core.Style{}, nil},
		{"a tab in a larger font", "|\t|", spaces(8) + "|", 32, core.Style{FontSize: 24}, nil},
		{"a tab in a monospace font", "|\t|", spaces(8) + "|", 20, core.Style{FontFamily: "monospace"}, nil},
		{"a tab in spaced letters", "|\t|", spaces(8) + "|", 20, core.Style{LetterSpacing: 2}, nil},
		// The whole text's font counts, not the span's.
		{"a tab in a larger span", "\t", spaces(8), 40, core.Style{}, []core.Span{{Content: "|", Style: big}}},
	}
	// Both columns, from the window's top left corner, fit a small window and miss its round corners.
	const left, right, end = 14, 122, 230
	var texts []core.Node
	top := 2.0
	for _, r := range rows {
		for j, content := range []string{r.tabs, r.spaces} {
			st := r.style
			st.Position, st.Background = core.Absolute, core.RGB(0xffe0a0)
			st.Top, st.Left = core.Pt(core.Points(top)-40), core.Pt([]core.Points{left, right}[j]-40)
			spans := r.spans
			if spans != nil {
				spans = append([]core.Span{{Content: content}}, spans...)
				if j == 0 {
					spans = append([]core.Span{{Content: "|", Style: big}}, spans...)
				}
				content = ""
			}
			texts = append(texts, core.Text{Content: content, Spans: spans, Style: st})
		}
		top += r.height
	}
	s := drawStyle(t, core.View{Style: core.Style{Width: core.Pt(190)}, Children: texts})
	top = 2
	for _, r := range rows {
		ends := func(x0, x1 float64) (ink, box float64) {
			for y := top - 39; y < top+r.height-41; y += 1 / s.scale {
				for x := x0 - 40; x < x1-40; x += 1 / s.scale {
					c := s.at(x, y)
					if dark(c) {
						ink = max(ink, x+40-x0)
					}
					if c.B < 200 {
						box = max(box, x+40-x0)
					}
				}
			}
			return
		}
		ink, box := ends(left, right)
		want, wantBox := ends(right, end)
		t.Logf("%s: ink to %.1f in a box of %.1f, after spaces %.1f in %.1f", r.name, ink, box, want, wantBox)
		if want == 0 || math.Abs(ink-want) > 1.5 || math.Abs(box-wantBox) > 1.5 {
			t.Errorf("%s: the text ends at %.1f in a box %.1f wide, want %.1f and %.1f, as after spaces", r.name, ink, box, want, wantBox)
		}
		top += r.height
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
