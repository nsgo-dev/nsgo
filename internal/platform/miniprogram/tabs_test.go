package miniprogram

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTabsAdvanceToEightSpaceStops(t *testing.T) {
	e := NewTextEngine(&approx{})
	spaces := func(n int) string { return strings.Repeat(" ", n) }
	big := plain("").Style
	big.Font.Size = 28

	cases := []struct {
		name       string
		tabs       string
		spacesText string
		style      driver.TextStyle
		tabSpans   []driver.TextSpan
		spaceSpans []driver.TextSpan
		wantRunX   []driver.Points
	}{
		{
			name:       "single tab",
			tabs:       "a\tb",
			spacesText: spaces(8) + "b",
			style:      plain("").Style,
			wantRunX:   []driver.Points{0, 40},
		},
		{
			name:       "exact stop advances to next multiple",
			tabs:       "12345678\tb",
			spacesText: spaces(16) + "b",
			style:      plain("").Style,
			wantRunX:   []driver.Points{0, 80},
		},
		{
			name:       "two tabs",
			tabs:       "|\t\t|",
			spacesText: spaces(16) + "|",
			style:      plain("").Style,
			wantRunX:   []driver.Points{0, 80},
		},
		{
			name:       "leading tab",
			tabs:       "\tb",
			spacesText: spaces(8) + "b",
			style:      plain("").Style,
			wantRunX:   []driver.Points{40},
		},
		{
			name:       "larger font",
			tabs:       "|\t|",
			spacesText: spaces(8) + "|",
			style:      driver.TextStyle{Font: driver.Font{Size: 24, Weight: 400}, Align: driver.TextAlignStart},
			wantRunX:   []driver.Points{0, 96},
		},
		{
			name:       "letter spacing included",
			tabs:       "a\tb",
			spacesText: spaces(8) + "b",
			style:      driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}, LetterSpacing: 2, Align: driver.TextAlignStart},
			// 8 * (5 + 2) = 56
			wantRunX: []driver.Points{0, 56},
		},
		{
			name:       "tab inside larger span uses text own font",
			tabs:       "|\t|",
			spacesText: spaces(8) + "|",
			style:      plain("").Style,
			tabSpans:   []driver.TextSpan{{Start: 0, End: 3, Style: big}},
			spaceSpans: []driver.TextSpan{{Start: 8, End: 9, Style: big}},
			wantRunX:   []driver.Points{0, 40},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tp := e.Prepare(&driver.AttributedText{Text: tc.tabs, Style: tc.style, Spans: tc.tabSpans})
			sp := e.Prepare(&driver.AttributedText{Text: tc.spacesText, Style: tc.style, Spans: tc.spaceSpans})
			got := tp.Measure(driver.Auto)
			want := sp.Measure(driver.Auto)
			if math.Abs(float64(got.Width-want.Width)) > 0.01 {
				t.Fatalf("Measure width = %v, want %v (matching spaces)", got.Width, want.Width)
			}
			l := tp.Layout(driver.Size{Width: got.Width, Height: got.Height}).(*TextLayout)
			if len(l.runs) != len(tc.wantRunX) {
				t.Fatalf("runs = %+v, want %d runs", l.runs, len(tc.wantRunX))
			}
			for i, r := range l.runs {
				if strings.ContainsRune(r.text, '\t') {
					t.Errorf("run %d emitted raw tab: %q", i, r.text)
				}
				if math.Abs(float64(r.x-tc.wantRunX[i])) > 0.01 {
					t.Errorf("run %d (%q) x = %v, want %v", i, r.text, r.x, tc.wantRunX[i])
				}
			}
		})
	}
}

func TestTabsOnlyAndTrailingTabs(t *testing.T) {
	e := NewTextEngine(&approx{})

	// Lone tab: no visible runs emitted, caret spans [0, 40].
	p := e.Prepare(plain("\t"))
	sz := p.Measure(driver.Auto)
	if sz.Width != 0 || sz.Height != 12 {
		t.Fatalf("lone tab Measure = %+v, want {Width:0 Height:12}", sz)
	}
	l := p.Layout(driver.Size{Width: 100, Height: 12}).(*TextLayout)
	if len(l.runs) != 0 {
		t.Fatalf("lone tab emitted runs = %+v, want none", l.runs)
	}
	r0, ok0 := l.CaretRect(driver.Caret{Offset: 0})
	r1, ok1 := l.CaretRect(driver.Caret{Offset: 1})
	if !ok0 || !ok1 || r0.Origin.X != 0 || r1.Origin.X != 40 {
		t.Fatalf("lone tab carets = (%+v, %v), (%+v, %v), want x=0 and x=40", r0, ok0, r1, ok1)
	}

	// Trailing tab after text: measured width excludes hanging tab, no raw tab in runs, caret after tab at 40.
	p2 := e.Prepare(plain("a\t"))
	sz2 := p2.Measure(driver.Auto)
	if sz2.Width != 5 {
		t.Fatalf("trailing tab Measure width = %v, want 5", sz2.Width)
	}
	l2 := p2.Layout(driver.Size{Width: 100, Height: 12}).(*TextLayout)
	if len(l2.runs) != 1 || l2.runs[0].text != "a" || l2.runs[0].x != 0 {
		t.Fatalf("trailing tab runs = %+v, want single run \"a\" at x=0", l2.runs)
	}
	r2, ok2 := l2.CaretRect(driver.Caret{Offset: 2})
	if !ok2 || r2.Origin.X != 40 {
		t.Fatalf("trailing tab end caret = (%+v, %v), want x=40", r2, ok2)
	}

	// Negative letter spacing making 8 spaces non-positive clamps safely without panic/NaN.
	neg := plain("a\tb")
	neg.Style.LetterSpacing = -10
	ns := e.Prepare(neg).Measure(driver.Auto)
	if math.IsNaN(float64(ns.Width)) || math.IsInf(float64(ns.Width), 0) {
		t.Fatalf("negative letter spacing width = %v", ns.Width)
	}
}

func TestTabsWrapIndentTruncateAndHitTest(t *testing.T) {
	e := NewTextEngine(&approx{})

	// Wrapped lines reset tab stops to each line's start edge.
	// Tab stop = 40. "a\tb\tc\td" at maxWidth=60:
	// Line 0: "a" (0..5), \t (5..40), "b" (40..45), \t (45..80) -> trimmed=45.
	// Line 1: "c" (0..5), \t (5..40), "d" (40..45) -> trimmed=45.
	p := e.Prepare(plain("a\tb\tc\td"))
	sz := p.Measure(60)
	if sz.Width != 45 || sz.Height != 24 {
		t.Fatalf("wrapped tabs Measure(60) = %+v, want {Width:45 Height:24}", sz)
	}
	l := p.Layout(driver.Size{Width: 60, Height: 24}).(*TextLayout)
	if len(l.runs) != 4 {
		t.Fatalf("wrapped runs = %+v, want 4 runs", l.runs)
	}
	wantRuns := []struct {
		text string
		x, y driver.Points
	}{
		{"a", 0, 0},
		{"b", 40, 0},
		{"c", 0, 12},
		{"d", 40, 12},
	}
	for i, w := range wantRuns {
		r := l.runs[i]
		if r.text != w.text || r.x != w.x || r.y != w.y {
			t.Errorf("run %d = (%q, %v, %v), want (%q, %v, %v)", i, r.text, r.x, r.y, w.text, w.x, w.y)
		}
	}

	// Hit-testing across tabs maps offsets accurately on both lines.
	// "a\tb\tc\td" offsets: a=0, \t=1, b=2, \t=3, c=4, \t=5, d=6.
	if c := l.HitTest(driver.Point{X: 42, Y: 6}); c.Offset != 2 {
		t.Errorf("HitTest on 'b' = %+v, want offset 2", c)
	}
	if c := l.HitTest(driver.Point{X: 42, Y: 18}); c.Offset != 6 {
		t.Errorf("HitTest on 'd' = %+v, want offset 6", c)
	}
	rects := l.RangeRects(0, 3, nil) // "a\tb" on line 0 -> [0, 45]
	if len(rects) != 1 || rects[0].Origin.X != 0 || rects[0].Size.Width != 45 {
		t.Errorf("RangeRects(0,3) = %+v, want single box [0..45]", rects)
	}

	// Explicit LineBreakSpaces uses tabStop too.
	lb := plain("a\tb\tc\td")
	lb.Style.LineBreak = driver.LineBreakSpaces
	lbl := e.Prepare(lb).Layout(driver.Size{Width: 60, Height: 24}).(*TextLayout)
	if len(lbl.runs) != 4 || lbl.runs[1].x != 40 || lbl.runs[3].x != 40 {
		t.Fatalf("LineBreakSpaces runs = %+v, want runs at x=0,40 on each line", lbl.runs)
	}

	// TextIndent offsets the first line; tab stops still measure from the line's start edge.
	ind := plain("a\tb")
	ind.Style.Indent = 10
	// 'a' at 10..15, \t advances to 40, 'b' at 40..45 -> total width 45.
	if s := e.Prepare(ind).Measure(driver.Auto); s.Width != 45 {
		t.Fatalf("indented tab Measure = %+v, want Width 45", s)
	}
	il := e.Prepare(ind).Layout(driver.Size{Width: 100, Height: 12}).(*TextLayout)
	if len(il.runs) != 2 || il.runs[0].x != 10 || il.runs[1].x != 40 {
		t.Fatalf("indented runs = %+v, want x=10 and x=40", il.runs)
	}

	// Tail truncation across a tab keeps the tab when text after it fits, and trims trailing tab otherwise.
	tr := plain("a\tbcdefgh")
	tr.MaxLines, tr.Ellipsize = 1, driver.EllipsizeTail
	// Width 55 fits "a"(5) + \t(35 -> 40) + "bc"(10 -> 50) + "…"(5 -> 55).
	tp := e.Prepare(tr)
	if s := tp.Measure(55); s.Width != 55 {
		t.Fatalf("truncated tab Measure(55) = %+v, want Width 55", s)
	}
	tl := tp.Layout(driver.Size{Width: 55, Height: 12}).(*TextLayout)
	if len(tl.runs) != 2 || tl.runs[0].text != "a" || tl.runs[1].text != "bc…" || tl.runs[1].x != 40 {
		t.Fatalf("truncated runs at 55 = %+v, want a@0 and bc…@40", tl.runs)
	}
	// Width 46 cannot fit any character after tab + ellipsis (40+5+5=50 > 46), so trailing tab is trimmed -> "a…".
	if s := tp.Measure(46); s.Width != 10 {
		t.Fatalf("truncated tab Measure(46) = %+v, want Width 10", s)
	}
	tl2 := tp.Layout(driver.Size{Width: 46, Height: 12}).(*TextLayout)
	if len(tl2.runs) != 1 || tl2.runs[0].text != "a…" {
		t.Fatalf("truncated runs at 46 = %+v, want single run a…", tl2.runs)
	}
}

func TestTabsSpanBackgroundMountAndMiniGameCanvas(t *testing.T) {
	e := NewTextEngine(&approx{})
	at := plain("a\tb")
	red := at.Style
	red.Color = driver.RGB(0xff0000)
	at.Spans = []driver.TextSpan{{
		Start:      0,
		End:        3,
		Style:      red,
		Background: driver.TextBackground{Color: driver.RGB(0xffee88)},
	}}
	l := e.Prepare(at).Layout(driver.Size{Width: 100, Height: 12}).(*TextLayout)
	// Span background merges continuously across "a" (0..5), "\t" (5..40), "b" (40..45) into [0..45].
	if len(l.under) != 1 || l.under[0].box.Origin.X != 0 || l.under[0].box.Size.Width != 45 {
		t.Fatalf("span background across tab = %+v, want single box x=0 w=45", l.under)
	}

	// Mini program WXML op emits positioned runs without raw '\t'.
	m, h := mounted()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{
		Kind: driver.ItemText,
		ID:   3,
		Text: &driver.TextContent{Text: at.Text, Style: at.Style, Spans: at.Spans, Layout: l},
	}}})
	ops := h.ops("t")
	if len(ops) != 1 {
		t.Fatalf("t ops = %v, want 1", ops)
	}
	if strings.Contains(ops[0], `\t`) || strings.Contains(ops[0], "\t") {
		t.Fatalf("emitted mini-program text op contains raw tab: %s", ops[0])
	}
	var op []json.RawMessage
	if err := json.Unmarshal([]byte(ops[0]), &op); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		R [][]any `json:"r"`
	}
	if err := json.Unmarshal(op[1], &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.R) != 2 || payload.R[0][0] != "a" || payload.R[0][1] != float64(0) ||
		payload.R[1][0] != "b" || payload.R[1][1] != float64(40) {
		t.Fatalf("emitted runs = %v, want a@0 and b@40", payload.R)
	}

	// Mini game Canvas2D screen painter draws fillText at exact computed X offsets with zero raw '\t'.
	_, rec := painted(m)
	var fills []string
	for _, entry := range rec.log {
		if strings.HasPrefix(entry, "fillText(") {
			if strings.Contains(entry, "\t") {
				t.Errorf("mini game fillText emitted raw tab: %q", entry)
			}
			fills = append(fills, entry)
		}
	}
	if len(fills) != 2 || !strings.HasPrefix(fills[0], "fillText(a 0 ") || !strings.HasPrefix(fills[1], "fillText(b 40 ") {
		t.Fatalf("mini game fillText calls = %v, want a at x=0 and b at x=40", fills)
	}
}

func TestTabsWithKernedTextKeepExactCaretAlignment(t *testing.T) {
	e := NewTextEngine(kernedMeasurer{})
	// "AV" measures 2*5 - 2 = 8; tab stop = 8*5 = 40; 'b' at 40..45.
	p := e.Prepare(plain("AV\tb"))
	sz := p.Measure(driver.Auto)
	if sz.Width != 45 {
		t.Fatalf("kerned Measure = %+v, want Width 45", sz)
	}
	l := p.Layout(sz).(*TextLayout)
	if len(l.runs) != 2 || l.runs[1].x != 40 {
		t.Fatalf("kerned runs = %+v, want second run at x=40", l.runs)
	}
	rc, ok := l.CaretRect(driver.Caret{Offset: 3}) // start of 'b'
	if !ok || math.Abs(float64(rc.Origin.X-40)) > 0.01 {
		t.Fatalf("caret before 'b' = (%+v, %v), want x=40 (%s)", rc, ok, fmt.Sprintf("%+v", l.runs))
	}
}
