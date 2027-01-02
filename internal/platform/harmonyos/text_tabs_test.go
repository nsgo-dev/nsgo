package harmonyos

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// sizedRaw simulates ArkUI MeasureText where character width scales with font
// size (0.5 * size, or 0.6 * size for monospace) and line height is 1.25 * size.
func sizedRaw(text string, st driver.TextStyle, maxWidth driver.Points) driver.Size {
	f := normalizeMeasureFont(st.Font)
	charW := f.Size * 0.5
	if f.Family == driver.FontMonospace {
		charW = f.Size * 0.6
	}
	lineH := f.Size * 1.25
	paras := splitParagraphs(text)
	var w driver.Points
	for _, p := range paras {
		pw := driver.Points(utf8.RuneCountInString(p)) * charW
		w = max(w, pw)
	}
	if !maxWidth.IsAuto() && maxWidth > 0 && w > maxWidth {
		w = maxWidth
	}
	return driver.Size{Width: w, Height: lineH * driver.Points(len(paras))}
}

func TestHarmonyTabsAdvanceToEightSpaceStops(t *testing.T) {
	spaces := func(n int) string { return strings.Repeat(" ", n) }
	base := driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}, Color: driver.RGB(0)}
	big := driver.TextStyle{Font: driver.Font{Size: 28, Weight: 400}, Color: driver.RGB(0)}

	cases := []struct {
		name      string
		text      string
		spaceText string
		style     driver.TextStyle
		spans     []driver.TextSpan
		wantW     driver.Points
		wantRunX  []driver.Points
	}{
		{
			name:      "single tab",
			text:      "a\tb",
			spaceText: spaces(8) + "b",
			style:     base,
			wantW:     45,
			wantRunX:  []driver.Points{0, 40},
		},
		{
			name:      "exact stop advances to next multiple",
			text:      "12345678\tb",
			spaceText: spaces(16) + "b",
			style:     base,
			wantW:     85,
			wantRunX:  []driver.Points{0, 80},
		},
		{
			name:      "two tabs",
			text:      "|\t\t|",
			spaceText: spaces(16) + "|",
			style:     base,
			wantW:     85,
			wantRunX:  []driver.Points{0, 80},
		},
		{
			name:      "leading tab",
			text:      "\tb",
			spaceText: spaces(8) + "b",
			style:     base,
			wantW:     45,
			wantRunX:  []driver.Points{40},
		},
		{
			name:      "larger font",
			text:      "|\t|",
			spaceText: spaces(8) + "|",
			style:     driver.TextStyle{Font: driver.Font{Size: 24, Weight: 400}},
			wantW:     108, // 8*12 + 12
			wantRunX:  []driver.Points{0, 96},
		},
		{
			name:      "monospace font",
			text:      "|\t|",
			spaceText: spaces(8) + "|",
			style:     driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400, Family: driver.FontMonospace}},
			wantW:     54, // 8*6 + 6
			wantRunX:  []driver.Points{0, 48},
		},
		{
			name:      "letter spacing included",
			text:      "a\tb",
			spaceText: spaces(8) + "b",
			style:     driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}, LetterSpacing: 2},
			wantW:     63, // 8*(5+2) + (5+2)
			wantRunX:  []driver.Points{0, 56},
		},
		{
			name:      "tab inside larger span uses text own font",
			text:      "|\t|",
			spaceText: spaces(8) + "|",
			style:     base,
			spans:     []driver.TextSpan{{Start: 0, End: 3, Style: big}},
			wantW:     54, // tab stop 40 (base size 10) + '|' width 14 (span size 28)
			wantRunX:  []driver.Points{0, 40},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			at := &driver.AttributedText{Text: tc.text, Style: tc.style, Spans: tc.spans}
			measured := layoutTabbedText(at, driver.Auto, driver.Auto, sizedRaw)
			if math.Abs(float64(measured.size.Width-tc.wantW)) > 0.01 {
				t.Fatalf("measured width = %v, want %v", measured.size.Width, tc.wantW)
			}
			laid := layoutTabbedText(at, measured.size.Width+0.01, measured.size.Width, sizedRaw)
			if laid.size != measured.size {
				t.Fatalf("laid size %+v != measured %+v", laid.size, measured.size)
			}
			if len(laid.runs) != len(tc.wantRunX) {
				t.Fatalf("runs = %+v, want %d runs", laid.runs, len(tc.wantRunX))
			}
			for i, r := range laid.runs {
				if strings.ContainsRune(r.text, '\t') {
					t.Errorf("run %d contains raw tab: %q", i, r.text)
				}
				if math.Abs(float64(r.x-tc.wantRunX[i])) > 0.01 {
					t.Errorf("run %d (%q) x = %v, want %v", i, r.text, r.x, tc.wantRunX[i])
				}
			}
		})
	}
}

func TestHarmonyTabsOnlyTrailingWrapAndHitTest(t *testing.T) {
	base := driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}}

	// Lone tab: zero visible runs, caret spans [0, 40].
	lone := layoutTabbedText(&driver.AttributedText{Text: "\t", Style: base}, driver.Auto, 100, sizedRaw)
	if lone.size.Width != 0 || len(lone.runs) != 0 {
		t.Fatalf("lone tab = size %+v runs %+v, want width 0 and no runs", lone.size, lone.runs)
	}
	if r1, ok := lone.CaretRect(driver.Caret{Offset: 1}); !ok || r1.Origin.X != 40 {
		t.Fatalf("lone tab end caret = (%+v, %v), want x=40", r1, ok)
	}

	// Trailing tab: measured width excludes hanging tab, no raw tab in runs, caret end at 40.
	trail := layoutTabbedText(&driver.AttributedText{Text: "a\t", Style: base}, driver.Auto, 100, sizedRaw)
	if trail.size.Width != 5 || len(trail.runs) != 1 || trail.runs[0].text != "a" {
		t.Fatalf("trailing tab = size %+v runs %+v", trail.size, trail.runs)
	}
	if r2, ok := trail.CaretRect(driver.Caret{Offset: 2}); !ok || r2.Origin.X != 40 {
		t.Fatalf("trailing tab end caret = (%+v, %v), want x=40", r2, ok)
	}

	// Wrapped lines reset tab stops to each line's start edge.
	at := &driver.AttributedText{Text: "a\tb\tc\td", Style: base}
	laid := layoutTabbedText(at, 60, 60, sizedRaw)
	if laid.size.Width != 45 || laid.size.Height != 25 || len(laid.lines) != 2 {
		t.Fatalf("wrapped = size %+v lines %+v", laid.size, laid.lines)
	}
	if len(laid.runs) != 4 || laid.runs[0].x != 0 || laid.runs[1].x != 40 || laid.runs[2].x != 0 || laid.runs[3].x != 40 {
		t.Fatalf("wrapped runs = %+v, want x=0,40 on both lines", laid.runs)
	}
	if c := laid.HitTest(driver.Point{X: 42, Y: 6}); c.Offset != 2 {
		t.Errorf("HitTest line 0 'b' = %+v, want offset 2", c)
	}
	if c := laid.HitTest(driver.Point{X: 42, Y: 18}); c.Offset != 6 {
		t.Errorf("HitTest line 1 'd' = %+v, want offset 6", c)
	}
	rects := laid.RangeRects(0, 3, nil)
	if len(rects) != 1 || rects[0].Origin.X != 0 || rects[0].Size.Width != 45 {
		t.Errorf("RangeRects(0,3) = %+v, want [0..45]", rects)
	}

	// LineBreakSpaces respects tab stops.
	lbStyle := base
	lbStyle.LineBreak = driver.LineBreakSpaces
	lb := layoutTabbedText(&driver.AttributedText{Text: "a\tb\tc\td", Style: lbStyle}, 60, 60, sizedRaw)
	if len(lb.runs) != 4 || lb.runs[1].x != 40 || lb.runs[3].x != 40 {
		t.Fatalf("LineBreakSpaces runs = %+v", lb.runs)
	}

	// Span background across a tab emits a background-only run covering the tab advance.
	bgSpan := driver.TextSpan{
		Start:      0,
		End:        3,
		Style:      base,
		Background: driver.TextBackground{Color: driver.RGB(0xffee00)},
	}
	bgLayout := layoutTabbedText(&driver.AttributedText{Text: "a\tb", Style: base, Spans: []driver.TextSpan{bgSpan}}, driver.Auto, 100, sizedRaw)
	if len(bgLayout.runs) != 3 {
		t.Fatalf("background tab runs = %+v, want 3 (a, tab-bg, b)", bgLayout.runs)
	}
	if bgLayout.runs[1].text != "" || bgLayout.runs[1].x != 5 || bgLayout.runs[1].w != 35 || bgLayout.runs[1].background.Color == 0 {
		t.Fatalf("tab background run = %+v, want empty text at x=5 w=35 with background", bgLayout.runs[1])
	}

	// MaxLines tail truncation trims trailing tab when post-tab text does not fit.
	trunc := &driver.AttributedText{Text: "a\tbcdefgh", Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeTail}
	t1 := layoutTabbedText(trunc, 55, 55, sizedRaw)
	if len(t1.runs) != 2 || t1.runs[1].text != "bc…" || t1.runs[1].x != 40 {
		t.Fatalf("truncated at 55 = %+v, want a@0 and bc…@40", t1.runs)
	}
	t2 := layoutTabbedText(trunc, 46, 46, sizedRaw)
	if len(t2.runs) != 1 || t2.runs[0].text != "a…" {
		t.Fatalf("truncated at 46 = %+v, want a…", t2.runs)
	}
}
