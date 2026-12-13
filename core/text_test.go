package core

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	coretext "github.com/nsgo-dev/nsgo/core/internal/text"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextFontScaling(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{FontSize: 10}, Children: []Node{
			Text{Content: "a", TestID: "scaled"},
			Text{Content: "b", TestID: "fixed", NoFontScaling: true},
			Text{Content: "c", TestID: "capped", MaxFontSizeMultiplier: 1.5},
		}}
	})
	h.tree.SetEnvironment(Environment{FontScale: 2})
	h.commit()
	for id, want := range map[string]Points{"scaled": 20, "fixed": 10, "capped": 15} {
		if got := h.find(id).text.text.Style.Font.Size; got != want {
			t.Errorf("%s: font size = %v, want %v", id, got, want)
		}
	}
}

func TestTextLanguageInheritsAndOverrides(t *testing.T) {
	var scope *Scope
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		scope = cx
		return View{Children: []Node{
			Text{TestID: "default", Content: "直"},
			View{Style: Style{Language: "ja"}, Children: []Node{
				Text{TestID: "inherited", Content: "直"},
				Text{TestID: "span", Spans: []Span{{Content: "直", Style: Style{Language: "zh-Hant"}}, {Content: "直"}}},
			}},
		}}
	})
	h.tree.SetEnvironment(Environment{Locale: "en-US"})
	h.commit()
	language := func(id string) string { return h.find(id).text.text.Style.Font.Language }
	if got := language("default"); got != "en-US" {
		t.Fatalf("default language = %q, want en-US", got)
	}
	if got := language("inherited"); got != "ja" {
		t.Fatalf("inherited language = %q, want ja", got)
	}
	spans := h.find("span").text.text.Spans
	if got := spans[0].Style.Font.Language; got != "zh-Hant" {
		t.Fatalf("span language = %q, want zh-Hant", got)
	}
	if got := spans[1].Style.Font.Language; got != "ja" {
		t.Fatalf("span without a language = %q, want its text's ja", got)
	}
	// Text that sets none follows the app's language as it changes; a set one stays.
	h.tree.SetEnvironment(Environment{Locale: "ko-KR"})
	h.commit()
	if got := language("default"); got != "ko-KR" {
		t.Fatalf("default language after the locale changed = %q, want ko-KR", got)
	}
	if got := language("inherited"); got != "ja" {
		t.Fatalf("inherited language after the locale changed = %q, want ja", got)
	}
	// So does it as the app switches its own at runtime, which marks no node.
	scope.SetLocale("ja-JP")
	h.commit()
	if got := language("default"); got != "ja-JP" {
		t.Fatalf("default language after SetLocale = %q, want ja-JP", got)
	}
}

func TestTextTransformShadowAndDecoration(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{TextTransform: TextTransformUppercase, TextShadowOffset: Point{X: 1, Y: 2}}, Children: []Node{
			Text{TestID: "text", Style: Style{TextDecoration: TextDecorationUnderline, TextDecorationStyle: DecorationWavy,
				TextDecorationColor: RGB(0xff0000)}, Spans: []Span{
				{Content: "hello "},
				{Content: "big world", Style: Style{TextTransform: TextTransformCapitalize}},
			}},
		}}
	})
	h.commit()
	tn := h.find("text").text
	if got, want := tn.text.Text, "HELLO Big World"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
	if got, want := tn.text.Shadow, (driver.TextShadow{Color: Color(0x00000055), Offset: Point{X: 1, Y: 2}}); got != want {
		t.Errorf("shadow = %+v, want %+v", got, want)
	}
	if s := tn.text.Style; s.DecorationStyle != DecorationWavy || s.DecorationColor != RGB(0xff0000) {
		t.Errorf("decoration = %v %v, want wavy red", s.DecorationStyle, s.DecorationColor)
	}
	if tn.text.Ellipsize != EllipsizeTail {
		t.Errorf("ellipsize = %v, want tail by default", tn.text.Ellipsize)
	}
}

func TestSpanCursorReachesTextSpan(t *testing.T) {
	var cursor *Signal[Cursor]
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		cursor = NewSignal(cx, CursorPointer)
		return Text{TestID: "text", Style: Style{Cursor: CursorHelp}, Spans: []Span{
			{Content: "plain "},
			{Content: "link", StyleFunc: func() Style { return Style{Cursor: cursor.Get()} }},
			{Content: " class", Class: "cursor-crosshair"},
		}}
	})
	h.commit()
	cursors := func() []Cursor {
		var out []Cursor
		for _, sp := range h.find("text").text.text.Spans {
			out = append(out, sp.Cursor)
		}
		return out
	}
	// The text's own cursor stays the view's: a span names only its own.
	if got := cursors(); !slices.Equal(got, []Cursor{CursorAuto, CursorPointer, CursorCrosshair}) {
		t.Fatalf("span cursors = %v, want auto, pointer and crosshair", got)
	}
	cursor.Set(CursorAuto)
	h.commit()
	if got := cursors(); !slices.Equal(got, []Cursor{CursorAuto, CursorAuto, CursorCrosshair}) {
		t.Fatalf("span cursors after StyleFunc = %v, want auto, auto and crosshair", got)
	}
}

func TestSpansFuncSendsCursorChanges(t *testing.T) {
	var cursor *Signal[Cursor]
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		cursor = NewSignal(cx, CursorAuto)
		return Text{SpansFunc: func() []Span {
			return []Span{{Content: "see "}, {Content: "docs", Style: Style{Cursor: cursor.Get()}}}
		}}
	})
	sent := func() *driver.TextContent {
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemText {
				return it.Text
			}
		}
		return nil
	}
	if text := sent(); text == nil || text.Spans[1].Cursor != CursorAuto {
		t.Fatalf("text %+v, want the spans", text)
	}
	cursor.Set(CursorPointer)
	if text := sent(); text == nil || text.Spans[1].Cursor != CursorPointer {
		t.Fatalf("a span's new cursor was not sent: %+v", text)
	}
}

func TestFontVariantAndDecorationLines(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{FontVariant: FontSmallCaps, FontSize: 20, TextUnderlineOffset: Pct(10)}, Children: []Node{
			Text{TestID: "inherited", Content: "abc", Style: Style{TextDecoration: TextDecorationUnderline,
				TextDecorationThickness: Pt(3)}},
			Text{TestID: "own", Content: "123", Style: Style{FontVariant: FontTabularNums}},
			Text{TestID: "normal", Content: "123", Style: Style{FontVariant: FontVariantNormal,
				TextDecoration: TextDecorationLineThrough, TextUnderlineOffset: Pt(0)}},
		}}
	})
	h.commit()
	if s := h.find("inherited").text.text.Style; s.Font.Variant != FontSmallCaps || s.DecorationThickness != 3 ||
		s.UnderlineOffset != Pt(2) {
		t.Errorf("inherited: variant %v, thickness %v, offset %v; want small caps, 3, 2", s.Font.Variant,
			s.DecorationThickness, s.UnderlineOffset)
	}
	if v := h.find("own").text.text.Style.Font.Variant; v != FontTabularNums {
		t.Errorf("own variant = %v, want tabular figures alone", v)
	}
	if s := h.find("normal").text.text.Style; s.Font.Variant != 0 || s.UnderlineOffset != Pt(0) {
		t.Errorf("normal: variant %v, offset %v; want none, and the offset with a line through", s.Font.Variant,
			s.UnderlineOffset)
	}
}

func TestTextFitsItsBox(t *testing.T) {
	var lines []TextLine
	var batch *driver.MountBatch
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{AlignItems: AlignStart}, Children: []Node{
			Text{Content: "aaaaaaaaaa", TestID: "text", Style: Style{FontSize: 10, Width: Pt(30), Height: Pt(8)},
				AdjustsFontSizeToFit: true, MinimumFontScale: 0.2, OnTextLayout: func(l []TextLine) { lines = l }},
		}}
	})
	batch = h.commit()
	var text *driver.TextContent
	for _, it := range batch.Items {
		if it.Kind == driver.ItemText {
			text = it.Text
		}
	}
	if text == nil {
		t.Fatal("no text item")
	}
	l := text.Layout.(*ApproxLayout)
	// Ten characters 6 wide at 10 points fit 30 points at a scale of 0.5.
	if len(l.Lines) != 1 || len(lines) != 1 {
		t.Fatalf("lines = %q, reported %+v, want one", l.Lines, lines)
	}
	if w := lines[0].Bounds.Size.Width; w > 30 || w < 28 {
		t.Errorf("line width = %v, want just under 30", w)
	}
	if lines[0].Text != "aaaaaaaaaa" || lines[0].Start != 0 || lines[0].End != 10 {
		t.Errorf("line = %+v, want the whole text", lines[0])
	}
}

func TestTextAlignVertical(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return View{Style: Style{AlignItems: AlignStart}, Children: []Node{
			Text{Content: "a", TestID: "text", Style: Style{FontSize: 10, Height: Pt(40),
				TextAlignVertical: TextAlignVerticalBottom}},
		}}
	})
	b := h.commit()
	for _, it := range b.Items {
		if it.Kind == driver.ItemText {
			if got, want := it.Text.Content, (Bounds{Origin: Point{X: 0, Y: 28}, Size: Size{Width: 6, Height: 12}}); got != want {
				t.Errorf("content = %v, want %v", got, want)
			}
			return
		}
	}
	t.Fatal("no text item")
}

func TestCutToFit(t *testing.T) {
	text := driver.AttributedText{Text: "abcdefghij", Ellipsize: EllipsizeMiddle,
		Spans: []driver.TextSpan{{Start: 0, End: 5}, {Start: 5, End: 10, Link: true}}}
	fits := func(t *driver.AttributedText) bool { return len([]rune(t.Text)) <= 5 }
	got := text.CutToFit(fits)
	if got.Text != "ab…ij" {
		t.Errorf("middle = %q, want ab…ij", got.Text)
	}
	if len(got.Spans) != 2 || !got.Spans[0].Equal(driver.TextSpan{Start: 0, End: 5}) || got.Spans[1].Start != 5 || got.Spans[1].End != 7 {
		t.Errorf("spans = %+v, want the ellipsis in the first", got.Spans)
	}
	text.Ellipsize = EllipsizeHead
	if got := text.CutToFit(fits); got.Text != "…ghij" {
		t.Errorf("head = %q, want …ghij", got.Text)
	}
}

func TestTextDefaultsToFourteenPoints(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		return Text{Content: "a", TestID: "text"}
	})
	h.commit()
	if got := h.find("text").text.text.Style.Font.Size; got != 14 {
		t.Errorf("font size = %v, want 14", got)
	}
}

func TestSpansFuncRestylesTheText(t *testing.T) {
	var color *Signal[Color]
	h := newHost(t, Size{Width: 400, Height: 100}, func(cx *Scope) Node {
		color = NewSignal(cx, RGB(0xff0000))
		return Text{SpansFunc: func() []Span {
			return []Span{{Content: "func"}, {Content: " main", Style: Style{Color: color.Get()}}}
		}}
	})
	sent := func() *driver.TextContent {
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemText {
				return it.Text
			}
		}
		return nil
	}
	if text := sent(); text == nil || text.Text != "func main" || text.Spans[1].Style.Color != RGB(0xff0000) {
		t.Fatalf("text %+v, want the spans", text)
	}
	color.Set(RGB(0x00ff00))
	if text := sent(); text == nil || text.Spans[1].Style.Color != RGB(0x00ff00) {
		t.Fatalf("restyled %+v", text)
	}
	if text := sent(); text != nil {
		t.Fatal("unchanged spans sent the text again")
	}
}

// fontEngine measures text as ApproxTextEngine does, twice as wide once
// a font registered, as a platform's would with the font's glyphs.
type fontEngine struct{ registered *bool }

func (e fontEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	if *e.registered {
		cp := *t
		cp.Style.Font.Size *= 2
		return ApproxTextEngine{}.Prepare(&cp)
	}
	return ApproxTextEngine{}.Prepare(t)
}

func (e fontEngine) RegisterFont([]byte) error { *e.registered = true; return nil }

func TestARegisteredFontPreparesTheTextAgain(t *testing.T) {
	registered := false
	var scope *Scope
	h := newHost(t, Size{Width: 400, Height: 400}, nil)
	h.tree = NewTree(h.root, fontEngine{&registered})
	h.tree.Resize(Size{Width: 400, Height: 400}, Geometry{})
	h.tree.Mount(func(cx *Scope) Node {
		scope = cx
		return View{Style: Style{AlignItems: AlignStart}, Children: []Node{Text{TestID: "t", Content: "hello"}}}
	})
	h.commit()
	before := h.find("t").frame.Size.Width
	if err := scope.RegisterFont([]byte("font")); err != nil {
		t.Fatal(err)
	}
	h.commit()
	if after := h.find("t").frame.Size.Width; after <= before*1.5 {
		t.Errorf("the text is %v wide after the font registered, %v before: not prepared again", after, before)
	}
}

func TestApproxTextAttachmentAt(t *testing.T) {
	a := approxText{t: driver.AttributedText{Attachments: []driver.TextAttachment{
		{Offset: 3}, {Offset: 7}, {Offset: 7}, {Offset: 20},
	}}}
	for _, tc := range []struct{ at, want int }{
		{0, -1}, {3, 0}, {5, -1}, {7, 1}, {20, 3}, {21, -1},
	} {
		if got := a.attachmentAt(tc.at); got != tc.want {
			t.Errorf("attachmentAt(%d) = %d, want %d", tc.at, got, tc.want)
		}
	}
	if got := (approxText{}).attachmentAt(3); got != -1 {
		t.Errorf("attachmentAt with no attachments = %d, want -1", got)
	}

	// Unsorted attachments passed directly to ApproxTextEngine fall back to
	// linear scan instead of missing via binary search, in both layout and
	// caret measurement.
	text := "a" + string(driver.AttachmentRune) + "b" + string(driver.AttachmentRune)
	off0 := 1
	off1 := 1 + len(string(driver.AttachmentRune)) + 1
	p := ApproxTextEngine{}.Prepare(&driver.AttributedText{
		Text:  text,
		Style: driver.TextStyle{Font: Font{Size: 10}},
		Attachments: []driver.TextAttachment{
			{Offset: off1, Size: Size{Width: 30, Height: 10}},
			{Offset: off0, Size: Size{Width: 20, Height: 10}},
		},
	})
	defer p.Release()
	cw := Points(10 * 0.6)
	wantW := cw + 20 + cw + 30
	sz := p.Measure(Auto)
	if sz.Width != wantW {
		t.Fatalf("unsorted Measure width = %v, want %v", sz.Width, wantW)
	}
	l := p.Layout(sz).(*ApproxLayout)
	defer l.Release()
	if b, ok := l.Attachment(1); !ok || b.Origin.X != cw || b.Size.Width != 20 {
		t.Errorf("unsorted Attachment(1) = (%v, %v), want X=%v Width=20", b, ok, cw)
	}
	if b, ok := l.Attachment(0); !ok || b.Origin.X != cw+20+cw || b.Size.Width != 30 {
		t.Errorf("unsorted Attachment(0) = (%v, %v), want X=%v Width=30", b, ok, cw+20+cw)
	}
	if r, ok := l.CaretRect(driver.Caret{Offset: 4}); !ok || r.Origin.X != wantW {
		t.Errorf("unsorted CaretRect(end) = (%v, %v), want X=%v", r, ok, wantW)
	}
}

func TestApproxLayoutPoolReuse(t *testing.T) {
	eng := ApproxTextEngine{}
	cases := []struct {
		text      string
		maxWidth  Points
		wantLines []string
	}{
		{"hello world", Auto, []string{"hello world"}},
		{"  hello world  ", Auto, []string{"hello world"}},
		{"hello   world", Auto, []string{"hello world"}},
		{"one two\nthree four", Auto, []string{"one two", "three four"}},
		{"aaaa bb cc", 30, []string{"aaaa", "bb cc"}},
		{"", Auto, []string{""}},
		{" ", Auto, []string{""}},
	}
	for range 3 {
		for _, tc := range cases {
			p := eng.Prepare(&driver.AttributedText{
				Text:  tc.text,
				Style: driver.TextStyle{Font: Font{Size: 10}},
			})
			sz := p.Measure(tc.maxWidth)
			l := p.Layout(sz).(*ApproxLayout)
			if !slices.Equal(l.Lines, tc.wantLines) {
				t.Fatalf("Layout(%q, %v).Lines = %q, want %q", tc.text, tc.maxWidth, l.Lines, tc.wantLines)
			}
			if len(l.TextLines()) != len(tc.wantLines) {
				t.Fatalf("Layout(%q, %v).TextLines() = %d, want %d", tc.text, tc.maxWidth, len(l.TextLines()), len(tc.wantLines))
			}
			// Exercise lazy carets before releasing back to the pool.
			_ = l.HitTest(Point{X: 3, Y: 3})
			l.Release()
			l.Release() // idempotent
			p.Release()
		}
	}
}

// TestApproxTextLongWordBreaking pins how a word wider than the line
// breaks between characters, in both the Measure and Layout paths.
func TestApproxTextLongWordBreaking(t *testing.T) {
	eng := ApproxTextEngine{}
	cases := []struct {
		text      string
		maxWidth  Points
		wantSize  Size
		wantLines []string
	}{
		{"abcdefghij", 30, Size{Width: 30, Height: 24}, []string{"abcde", "fghij"}},
		{"abcdefghijklmnopqrstuvw", 30, Size{Width: 30, Height: 60}, []string{"abcde", "fghij", "klmno", "pqrst", "uvw"}},
		{"hi abcdefghij", 30, Size{Width: 30, Height: 36}, []string{"hi", "abcde", "fghij"}},
		{"abcde", 30, Size{Width: 30, Height: 12}, []string{"abcde"}},
		{strings.Repeat("é", 12), 30, Size{Width: 30, Height: 36}, []string{"ééééé", "ééééé", "éé"}},
		{"abcdefghij klmnopqrst", 30, Size{Width: 30, Height: 48}, []string{"abcde", "fghij", "klmno", "pqrst"}},
		{"abcdefghij", 31, Size{Width: 30, Height: 24}, []string{"abcde", "fghij"}},
		{"你好世界测试", 12, Size{Width: 12, Height: 36}, []string{"你好", "世界", "测试"}},
		{"😀😁😂😃😄", 12, Size{Width: 12, Height: 36}, []string{"😀😁", "😂😃", "😄"}},
		{"a你😀", 3, Size{Width: 6, Height: 36}, []string{"a", "你", "😀"}},
		{"abc", 0, Size{Width: 6, Height: 36}, []string{"a", "b", "c"}},
		{"a", 0, Size{Width: 6, Height: 12}, []string{"a"}},
	}
	for _, tc := range cases {
		p := eng.Prepare(&driver.AttributedText{
			Text:  tc.text,
			Style: driver.TextStyle{Font: Font{Size: 10}},
		})
		if sz := p.Measure(tc.maxWidth); sz != tc.wantSize {
			t.Errorf("Measure(%q, %v) = %v, want %v", tc.text, tc.maxWidth, sz, tc.wantSize)
		}
		l := p.Layout(Size{Width: tc.maxWidth, Height: tc.wantSize.Height}).(*ApproxLayout)
		if !slices.Equal(l.Lines, tc.wantLines) {
			t.Errorf("Layout(%q, %v).Lines = %q, want %q", tc.text, tc.maxWidth, l.Lines, tc.wantLines)
		}
		l.Release()
		p.Release()
	}

	// A trailing negative attachment width makes the full remainder fit even
	// though its prefix exceeds maxWidth; both Measure and Layout must match
	// the exact full-word sum.
	negText := strings.Repeat("a", 12) + string(driver.AttachmentRune)
	p := eng.Prepare(&driver.AttributedText{
		Text:  negText,
		Style: driver.TextStyle{Font: Font{Size: 10}},
		Attachments: []driver.TextAttachment{
			{Offset: 12, Size: Size{Width: -30, Height: 8}},
		},
	})
	wantNegSize := Size{Width: 30, Height: 24}
	if sz := p.Measure(30); sz != wantNegSize {
		t.Errorf("Measure(trailing negative attachment) = %v, want %v", sz, wantNegSize)
	}
	l := p.Layout(wantNegSize).(*ApproxLayout)
	wantNegLines := []string{"aaaaa", strings.Repeat("a", 7) + string(driver.AttachmentRune)}
	if !slices.Equal(l.Lines, wantNegLines) {
		t.Errorf("Layout(trailing negative attachment).Lines = %q, want %q", l.Lines, wantNegLines)
	}
	l.Release()
	p.Release()
}

// TestBuildApproxCaretsUTF16Offsets: caret line starts, ends, and
// clusters count UTF-16 units across line boundaries, surrogate
// pairs included. Pins the offsets a running-cursor count must
// reproduce exactly (the count itself is not rescanned per line).
func TestBuildApproxCaretsUTF16Offsets(t *testing.T) {
	text := "😀a\né\nab" // bytes: 😀=4, a=1, \n=1, é=2, \n=1, a=1, b=1
	lines := []approxLine{
		{start: 0, end: 5},
		{start: 6, end: 8},
		{start: 9, end: 11},
	}
	got := buildApproxCarets(text, 10, nil, lines, []TextLine{{}, {}, {}})
	wantStarts := []int{0, 4, 6}
	wantEnds := []int{4, 6, 8}
	for i, cl := range got {
		if cl.Start != wantStarts[i] || cl.End != wantEnds[i] {
			t.Errorf("line %d = [%d,%d), want [%d,%d)", i, cl.Start, cl.End, wantStarts[i], wantEnds[i])
		}
	}
	wantClusters := [][]driver.CaretCluster{
		{{Start: 0, End: 2}, {Start: 2, End: 3}},
		{{Start: 4, End: 5}},
		{{Start: 6, End: 7}, {Start: 7, End: 8}},
	}
	for i, cl := range got {
		if len(cl.Clusters) != len(wantClusters[i]) {
			t.Fatalf("line %d clusters = %d, want %d", i, len(cl.Clusters), len(wantClusters[i]))
		}
		for j, c := range cl.Clusters {
			if c.Start != wantClusters[i][j].Start || c.End != wantClusters[i][j].End {
				t.Errorf("line %d cluster %d = [%d,%d), want [%d,%d)", i, j, c.Start, c.End, wantClusters[i][j].Start, wantClusters[i][j].End)
			}
		}
	}
}

// TestBuildApproxCaretsLeadingSpaces: when leading spaces are skipped,
// the first line's caret range still starts at 0, but its clusters
// count from the first word's offset.
func TestBuildApproxCaretsLeadingSpaces(t *testing.T) {
	text := "  hello"
	lines := []approxLine{{start: 2, end: 7}}
	got := buildApproxCarets(text, 10, nil, lines, []TextLine{{}})
	cl := got[0]
	if cl.Start != 0 || cl.End != 7 {
		t.Fatalf("line = [%d,%d), want [0,7)", cl.Start, cl.End)
	}
	for j, c := range cl.Clusters {
		if c.Start != j+2 || c.End != j+3 {
			t.Errorf("cluster %d = [%d,%d), want [%d,%d)", j, c.Start, c.End, j+2, j+3)
		}
	}
}

// TestAppendLinesBreaksAtRuneBoundaries: breaking a long word cuts
// between runes even when the word holds invalid UTF-8 (a 1-byte
// error must not be sized as the 3-byte RuneError), so every line
// boundary is a decode boundary of the text.
func TestAppendLinesBreaksAtRuneBoundaries(t *testing.T) {
	text := "\xff😀😀😀x"
	a := approxText{t: driver.AttributedText{Text: text, Style: driver.TextStyle{Font: Font{Size: 10}}}}
	lines := a.appendLines(nil, 6) // one 6-wide character per line
	boundaries := map[int]bool{0: true, len(text): true}
	for off := 0; off < len(text); {
		_, size := utf8.DecodeRuneInString(text[off:])
		off += size
		boundaries[off] = true
	}
	for i, line := range lines {
		if !boundaries[line.start] || !boundaries[line.end] {
			t.Errorf("line %d = bytes [%d,%d), not rune boundaries", i, line.start, line.end)
		}
	}
	// measureLines breaks the same word the same way. On "\xff😀x"
	// the old RuneLen sizing merged the first two runes into one
	// mid-rune chunk (2 lines); decoded sizes give one line per
	// rune (3 lines), which also pins measureLines' own loop.
	b := approxText{t: driver.AttributedText{Text: "\xff😀x", Style: driver.TextStyle{Font: Font{Size: 10}}}}
	if got, want := b.measureLines(6).Height, 3*b.lineHeight(); got != want {
		t.Errorf("measureLines(\\xff😀x) height = %v, want %v (one line per rune)", got, want)
	}
	if got := len(b.appendLines(nil, 6)); got != 3 {
		t.Errorf("appendLines(\\xff😀x) = %d lines, want 3", got)
	}
}

// spanStubEngine measures each rune at 0.6 of the font size of the
// style covering it (span over base), like a platform engine.
type spanStubEngine struct{}

type spanStubPrepared struct{ at driver.AttributedText }

func (spanStubEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	return spanStubPrepared{at: *t}
}

func (p spanStubPrepared) Measure(driver.Points) driver.Size {
	var w driver.Points
	for i := range p.at.Text {
		s := p.at.Style
		for _, sp := range p.at.Spans {
			if i >= sp.Start && i < sp.End {
				s = sp.Style
			}
		}
		w += s.Font.Size*0.6 + s.LetterSpacing
	}
	lh := p.at.Style.LineHeight
	if lh <= 0 {
		lh = p.at.Style.Font.Size * 1.2
	}
	return driver.Size{Width: w, Height: lh}
}

func (p spanStubPrepared) Layout(driver.Size) driver.TextLayout { return spanStubLayout{} }
func (p spanStubPrepared) Release()                             {}

type spanStubLayout struct{}

func (spanStubLayout) Release() {}

// TestTextNodeMinContentSpans: min-content measures each word in the
// styles covering it (its spans), not bare at the base style, on
// both the cached and uncached paths.
func TestTextNodeMinContentSpans(t *testing.T) {
	for _, useCache := range []bool{false, true} {
		for _, tc := range []struct {
			name       string
			base, span float32
			want       Points
		}{
			{"larger span", 10, 20, 72}, // 6 runes at span size 20
			{"smaller span", 20, 10, 36},
			{"span equals base", 20, 20, 72},
		} {
			tn := &textNode{
				engine:   spanStubEngine{},
				minWidth: -1,
				text: driver.AttributedText{
					Text:  "aaaaaa",
					Style: driver.TextStyle{Font: driver.Font{Size: driver.Points(tc.base)}},
					Spans: []driver.TextSpan{{Start: 0, End: 6, Style: driver.TextStyle{Font: driver.Font{Size: driver.Points(tc.span)}}}},
				},
			}
			if useCache {
				mc := coretext.NewMeasureCache()
				tn.measures = &mc
			}
			if got := tn.minContent(); got != tc.want {
				t.Errorf("cache=%v %s: minContent = %v, want %v", useCache, tc.name, got, tc.want)
			}
		}
	}
	// A span covering only the middle of the word clips to it:
	// 4 runes at base 10 (6pt each) + 2 at span 20 (12pt each) = 48.
	for _, useCache := range []bool{false, true} {
		tn := &textNode{
			engine:   spanStubEngine{},
			minWidth: -1,
			text: driver.AttributedText{
				Text:  "aaBBaa",
				Style: driver.TextStyle{Font: driver.Font{Size: 10}},
				Spans: []driver.TextSpan{{Start: 2, End: 4, Style: driver.TextStyle{Font: driver.Font{Size: 20}}}},
			},
		}
		if useCache {
			mc := coretext.NewMeasureCache()
			tn.measures = &mc
		}
		if got := tn.minContent(); got != 48 {
			t.Errorf("cache=%v mid-word span: minContent = %v, want 48", useCache, got)
		}
	}
}
