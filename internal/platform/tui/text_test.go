package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellTextGraphemesAndCarets(t *testing.T) {
	p := (textEngine{}).Prepare(&driver.AttributedText{Text: "A界e\u0301👩‍💻Z"})
	if got := p.Measure(driver.Auto); got != (driver.Size{Width: 56, Height: 16}) {
		t.Fatalf("unbounded: %+v", got)
	}
	l := p.Layout(driver.Size{Width: 32}).(*textLayout)
	if len(l.lines) != 2 || l.lines[0].Text != "A界e\u0301" || l.lines[1].Text != "👩‍💻Z" {
		t.Fatalf("grapheme wrapping: %+v", l.lines)
	}
	if got := l.HitTest(driver.Point{X: 16, Y: 16}); got.Offset != 9 {
		t.Fatalf("emoji UTF-16 caret: %+v", got)
	}
	if box, ok := l.CaretRect(driver.Caret{Offset: 4}); !ok || box.Origin.Y != 16 {
		t.Fatalf("wrapped caret: %+v %v", box, ok)
	}
	if boxes := l.RangeRects(1, 3, nil); len(boxes) != 1 || boxes[0].Size.Width != 24 {
		t.Fatalf("selection: %+v", boxes)
	}
}

func TestCellTextBreaksTabsAndSafeControls(t *testing.T) {
	p := (textEngine{}).Prepare(&driver.AttributedText{Text: "a\tb\n\n\x1b[31m\r\n"})
	l := p.Layout(driver.Size{Width: 160}).(*textLayout)
	if len(l.lines) != 4 || l.lines[0].Bounds.Size.Width != 40 || l.size.Height != 64 {
		t.Fatalf("lines/tabs: %+v", l.lines)
	}
	for _, g := range l.glyphs {
		if g.text == "\x1b" || g.text == "\r" {
			t.Fatalf("unsafe glyph: %q", g.text)
		}
	}
	if got := safeText("\x1b]0;bad\a\x7f"); got != " ]0;bad  " {
		t.Fatalf("sanitization: %q", got)
	}
}

func TestCellTextDrawsControlCharactersAsBlankCells(t *testing.T) {
	p := (textEngine{}).Prepare(&driver.AttributedText{Text: "a\tb\x1b[31mc\rd\x07\x7f\u2028e\nf"})
	l := p.Layout(driver.Size{Width: 320}).(*textLayout)
	if len(l.lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(l.lines))
	}
	var line0, line1 string
	for _, g := range l.glyphs {
		if g.y == 0 {
			line0 += g.text
		} else {
			line1 += g.text
		}
	}
	// Tab from column 1 expands to 3 spaces (to column 4); each other control char is 1 blank cell.
	if line0 != "a   b [31mc d   e" || line1 != "f" {
		t.Fatalf("rendered lines = %q, %q", line0, line1)
	}
}

func TestCellTextClampingEmptyLinesPreservesOffsets(t *testing.T) {
	rowsOf := func(l *textLayout) []string {
		rows := make([]string, len(l.lines))
		for _, g := range l.glyphs {
			r := int(g.y / cellHeight)
			if r >= 0 && r < len(rows) {
				rows[r] += g.text
			}
		}
		return rows
	}

	// "abc\n\ndef": line 0 is 0..4, empty line 1 is 4..5, line 2 is 5..8.
	tail := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeTail}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(tail); len(got) != 2 || got[0] != "abc" || got[1] != "…" {
		t.Fatalf("tail rows = %q, want [abc …]", got)
	}
	if hit := tail.HitTest(driver.Point{X: 0, Y: 20}); hit.Offset != 4 {
		t.Fatalf("tail hit on empty clamped line = %+v, want offset 4", hit)
	}
	if box, ok := tail.CaretRect(driver.Caret{Offset: 4}); !ok || box.Origin != (driver.Point{X: 0, Y: 16}) {
		t.Fatalf("tail caret at 4 = %+v %v, want {0, 16}", box, ok)
	}
	if box, ok := tail.CaretRect(driver.Caret{Offset: 3, Affinity: driver.Downstream}); !ok || box.Origin != (driver.Point{X: 24, Y: 0}) {
		t.Fatalf("tail caret at 3 = %+v %v, want {24, 0}", box, ok)
	}

	clip := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeClip}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(clip); len(got) != 2 || got[0] != "abc" || got[1] != "" || clip.CaretLayout[1].Start != 4 {
		t.Fatalf("clip = %q caret=%+v", got, clip.CaretLayout)
	}

	head := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeHead}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(head); len(got) != 2 || got[0] != "abc" || got[1] != "…def" {
		t.Fatalf("head rows = %q, want [abc …def]", got)
	}

	mid := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeMiddle}).Layout(driver.Size{Width: 24}).(*textLayout)
	if got := rowsOf(mid); len(got) != 2 || got[0] != "abc" || got[1] != "d…f" {
		t.Fatalf("middle rows = %q, want [abc d…f]", got)
	}

	// Only newlines after the clamped empty line: all modes place "…" on row 1 at offset 4.
	for _, mode := range []driver.EllipsizeMode{driver.EllipsizeTail, driver.EllipsizeHead, driver.EllipsizeMiddle} {
		l := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\n\n\n", MaxLines: 2, Ellipsize: mode}).Layout(driver.Size{Width: 80}).(*textLayout)
		if got := rowsOf(l); len(got) != 2 || got[0] != "abc" || got[1] != "…" || l.CaretLayout[1].Start != 4 {
			t.Fatalf("mode %v trailing newlines = %q caret=%+v", mode, got, l.CaretLayout)
		}
	}

	// Non-BMP ("😀" = 2 UTF-16 code units): empty line 1 starts at UTF-16 offset 3.
	emojiTail := (textEngine{}).Prepare(&driver.AttributedText{Text: "😀\n\nend", MaxLines: 2, Ellipsize: driver.EllipsizeTail}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(emojiTail); len(got) != 2 || got[0] != "😀" || got[1] != "…" || emojiTail.CaretLayout[1].Start != 3 {
		t.Fatalf("emoji tail = %q caret=%+v", got, emojiTail.CaretLayout)
	}
	emojiHead := (textEngine{}).Prepare(&driver.AttributedText{Text: "😀\n\nend", MaxLines: 2, Ellipsize: driver.EllipsizeHead}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(emojiHead); len(got) != 2 || got[0] != "😀" || got[1] != "…end" {
		t.Fatalf("emoji head = %q", got)
	}
	emojiMid := (textEngine{}).Prepare(&driver.AttributedText{Text: "😀\n\nend", MaxLines: 2, Ellipsize: driver.EllipsizeMiddle}).Layout(driver.Size{Width: 24}).(*textLayout)
	if got := rowsOf(emojiMid); len(got) != 2 || got[0] != "😀" || got[1] != "e…d" {
		t.Fatalf("emoji middle = %q", got)
	}

	// Leading empty lines: "\n\ndef" has line 0 at 0, line 1 at 1.
	leadTail := (textEngine{}).Prepare(&driver.AttributedText{Text: "\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeTail}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(leadTail); len(got) != 2 || got[0] != "" || got[1] != "…" || leadTail.CaretLayout[1].Start != 1 {
		t.Fatalf("leading empty tail = %q caret=%+v", got, leadTail.CaretLayout)
	}
	leadHead := (textEngine{}).Prepare(&driver.AttributedText{Text: "\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeHead}).Layout(driver.Size{Width: 80}).(*textLayout)
	if got := rowsOf(leadHead); len(got) != 2 || got[0] != "" || got[1] != "…def" {
		t.Fatalf("leading empty head = %q", got)
	}
	leadMid := (textEngine{}).Prepare(&driver.AttributedText{Text: "\n\ndef", MaxLines: 2, Ellipsize: driver.EllipsizeMiddle}).Layout(driver.Size{Width: 24}).(*textLayout)
	if got := rowsOf(leadMid); len(got) != 2 || got[0] != "" || got[1] != "d…f" {
		t.Fatalf("leading empty middle = %q", got)
	}
}

func TestCellTextStylesAndAlignmentAreImmutable(t *testing.T) {
	text := driver.AttributedText{Text: "ab", Style: driver.TextStyle{Align: driver.TextAlignCenter, LineHeight: 17}, Spans: []driver.TextSpan{{Start: 1, End: 2, Style: driver.TextStyle{Color: 0xff0000ff}, Hidden: true}}}
	p := (textEngine{}).Prepare(&text)
	text.Spans[0].Hidden = false
	l := p.Layout(driver.Size{Width: 64}).(*textLayout)
	if l.glyphs[0].x != 24 || !l.glyphs[1].hidden || l.lines[0].Bounds.Size.Height != 32 {
		t.Fatalf("style/layout: %+v", l)
	}
}

func TestCellTextLineLimitKeepsWideEllipsisGeometry(t *testing.T) {
	for _, mode := range []driver.EllipsizeMode{driver.EllipsizeTail, driver.EllipsizeClip} {
		p := (textEngine{}).Prepare(&driver.AttributedText{Text: "界界界", MaxLines: 1, Ellipsize: mode})
		l := p.Layout(driver.Size{Width: 32}).(*textLayout)
		if len(l.lines) != 1 || l.size.Height != 16 {
			t.Fatalf("line limit: %+v", l)
		}
		last := l.glyphs[len(l.glyphs)-1]
		if mode == driver.EllipsizeTail && (last.text != "…" || last.width != 1 || l.size.Width != 24) {
			t.Fatalf("wide ellipsis: %+v size%+v", last, l.size)
		}
		if mode == driver.EllipsizeClip && (last.text != "界" || last.width != 2 || l.size.Width != 32) {
			t.Fatalf("wide clip: %+v size%+v", last, l.size)
		}
	}
}

func TestCellTextEllipsisAfterHardBreak(t *testing.T) {
	l := (textEngine{}).Prepare(&driver.AttributedText{Text: "abc\nnext", MaxLines: 1}).Layout(driver.Size{Width: 80}).(*textLayout)
	var text string
	for _, g := range l.glyphs {
		text += g.text
	}
	if text != "abc…" || l.size.Width != 32 {
		t.Fatalf("hard-break ellipsis: %q %+v", text, l.size)
	}
}

func TestCellTextHeadAndMiddleEllipsis(t *testing.T) {
	text := func(l *textLayout) (s string) {
		for _, g := range l.glyphs {
			s += g.text
		}
		return s
	}
	for _, tc := range []struct {
		mode     driver.EllipsizeMode
		in       string
		maxLines int
		want     string
	}{
		{driver.EllipsizeHead, "abcdefghij", 1, "…fghij"},
		{driver.EllipsizeMiddle, "abcdefghij", 1, "abc…ij"},
		{driver.EllipsizeTail, "abcdefghij", 1, "abcde…"},
		{driver.EllipsizeHead, "abcdefghijklmnop", 2, "abcdef…lmnop"},
		{driver.EllipsizeMiddle, "abcdefghijklmnop", 2, "abcdefghi…op"},
		{driver.EllipsizeHead, "abc", 1, "abc"},
	} {
		w := 6 * cellWidth
		l := (textEngine{}).Prepare(&driver.AttributedText{Text: tc.in, MaxLines: tc.maxLines, Ellipsize: tc.mode}).Layout(driver.Size{Width: w}).(*textLayout)
		if got := text(l); got != tc.want || len(l.lines) > tc.maxLines {
			t.Errorf("%v %q in %d lines = %q (%d lines), want %q", tc.mode, tc.in, tc.maxLines, got, len(l.lines), tc.want)
		}
	}
}

func TestCellTextBidirectionalOrder(t *testing.T) {
	shown := func(l *textLayout) string {
		cells := map[driver.Points]string{}
		var last driver.Points
		for _, g := range l.glyphs {
			cells[g.x] = g.text
			last = max(last, g.x)
		}
		var s string
		for x := driver.Points(0); x <= last; x += cellWidth {
			s += cells[x]
		}
		return s
	}
	for _, tc := range []struct {
		in, want string
		rtl      bool
	}{
		{"abc", "abc", false},
		{"ab אבג cd", "ab גבא cd", false},
		{"אבג 123 דה", "הד 123 גבא", false},
		{"שלום abc", "abc םולש", false},
		{"abc", "abc", true},
	} {
		l := (textEngine{}).Prepare(&driver.AttributedText{Text: tc.in, Style: driver.TextStyle{RTL: tc.rtl}}).Layout(driver.Size{Width: driver.Auto}).(*textLayout)
		if got := shown(l); got != tc.want {
			t.Errorf("%q (rtl %v) shows %q, want %q", tc.in, tc.rtl, got, tc.want)
		}
	}
}
