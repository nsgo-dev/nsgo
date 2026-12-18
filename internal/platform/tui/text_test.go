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
	if got := safeText("\x1b]0;bad\a\x7f"); got != "�]0;bad��" {
		t.Fatalf("sanitization: %q", got)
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
