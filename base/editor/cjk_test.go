package editor

import (
	"math"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// cjkTextEngine is a deterministic TextEngine matching real monospace + CJK
// fallback metrics: spaces are preserved, ASCII glyphs are 0.6*fontSize, CJK
// wide glyphs are 1.0*fontSize (not 2*0.6 = 1.2), and non-BMP emoji are
// 1.15*fontSize.
type cjkTextEngine struct{}

func (cjkTextEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	return cjkPrepared{t: *t}
}

type cjkPrepared struct {
	t driver.AttributedText
}

func (p cjkPrepared) runeWidth(r rune) core.Points {
	fs := p.t.Style.Font.Size
	if fs <= 0 {
		fs = 13
	}
	switch {
	case r >= 0x10000:
		return fs * 1.15
	case wide(r):
		return fs * 1.0
	case r >= 0x80:
		return fs * 0.85
	default:
		return fs * 0.6
	}
}

func (p cjkPrepared) lineHeight() core.Points {
	if p.t.Style.LineHeight > 0 {
		return p.t.Style.LineHeight
	}
	fs := p.t.Style.Font.Size
	if fs <= 0 {
		fs = 13
	}
	return fs * 1.2
}

func (p cjkPrepared) Measure(core.Points) core.Size {
	var w core.Points
	for _, r := range p.t.Text {
		if r == '\n' {
			break
		}
		w += p.runeWidth(r)
	}
	return core.Size{Width: w, Height: p.lineHeight()}
}

func (p cjkPrepared) Layout(size core.Size) driver.TextLayout {
	lh := p.lineHeight()
	var x core.Points
	unit := 0
	var clusters []driver.CaretCluster
	for _, r := range p.t.Text {
		if r == '\n' {
			break
		}
		w := p.runeWidth(r)
		n := len(utf16.Encode([]rune{r}))
		clusters = append(clusters, driver.CaretCluster{
			Start: unit,
			End:   unit + n,
			Left:  x,
			Right: x + w,
		})
		x += w
		unit += n
	}
	box := core.Bounds{Size: core.Size{Width: x, Height: lh}}
	cl := driver.CaretLayout{{
		Start:    0,
		End:      unit,
		Box:      box,
		Clusters: clusters,
	}}
	return &cjkLayout{
		carets: cl,
		lines: []core.TextLine{{
			Start:    0,
			End:      len(p.t.Text),
			Bounds:   box,
			Ascender: lh * 0.8,
		}},
	}
}

func (cjkPrepared) Release() {}

type cjkLayout struct {
	carets driver.CaretLayout
	lines  []core.TextLine
}

func (l *cjkLayout) Release()                                     {}
func (l *cjkLayout) TextLines() []core.TextLine                   { return l.lines }
func (l *cjkLayout) HitTest(p core.Point) driver.Caret            { return l.carets.HitTest(p) }
func (l *cjkLayout) CaretRect(c driver.Caret) (core.Bounds, bool) { return l.carets.CaretRect(c) }
func (l *cjkLayout) RangeRects(a, b int, out []core.Bounds) []core.Bounds {
	return l.carets.RangeRects(a, b, out)
}

func findViewsByBg(root *nsgotest.View, bg core.Color) []*nsgotest.View {
	var out []*nsgotest.View
	var walk func(*nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Style.Background == bg {
			out = append(out, v)
		}
		for _, ch := range v.Children {
			walk(ch)
		}
	}
	walk(root)
	return out
}

func TestCJKCaretAndSinkMatchRenderedWidth(t *testing.T) {
	const text = "代码编辑控件"
	caretColor := core.RGB(0xee1122)
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			Label:         "Code",
			DefaultValue:  text,
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			Styles:        Styles{Caret: core.Style{Background: caretColor}},
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(120)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(400, 120))
	app.Settle()

	e := ref.e
	if math.Abs(float64(e.charW-7.8)) > 0.05 || math.Abs(float64(e.wideW-13.0)) > 0.05 {
		t.Fatalf("metrics charW=%v wideW=%v, want 7.8 and 13.0", e.charW, e.wideW)
	}

	tv := app.Find("text:" + text)
	wantEndX := core.Points(pad) + tv.Frame.Size.Width
	// Under the old 2*charW formula, 6 CJK chars placed the caret at pad + 12*7.8 = 97.6
	// instead of the rendered width pad + 6*13.0 = 82.0 (15.6 pt rightward drift).
	if math.Abs(float64(wantEndX-(pad+6*13.0))) > 0.5 {
		t.Fatalf("rendered text width = %v, want 78", tv.Frame.Size.Width)
	}

	ref.Focus()
	for col := 0; col <= 6; col++ {
		ref.SetSelections([]Selection{{Anchor: Position{0, col}, Head: Position{0, col}}})
		app.Settle()

		wantX := core.Points(pad + float32(col)*13.0)
		cb, ok := ref.CaretBounds()
		if !ok {
			t.Fatalf("col %d: CaretBounds not ready", col)
		}
		if math.Abs(float64(cb.Frame.Origin.X-wantX)) > 0.5 {
			t.Fatalf("col %d: CaretBounds X=%v, want %v (2*charW would be %v)", col, cb.Frame.Origin.X, wantX, pad+float32(col*2)*e.charW)
		}

		carets := findViewsByBg(app.Find("id:editor-text"), caretColor)
		if len(carets) != 1 {
			t.Fatalf("col %d: expected 1 mounted caret view, got %d", col, len(carets))
		}
		if math.Abs(float64(carets[0].Frame.Origin.X-wantX)) > 0.5 {
			t.Fatalf("col %d: mounted caret X=%v, want %v", col, carets[0].Frame.Origin.X, wantX)
		}

		sink := app.Find("label:Code")
		if math.Abs(float64(sink.Frame.Origin.X-wantX)) > 0.5 {
			t.Fatalf("col %d: IME sink X=%v, want %v", col, sink.Frame.Origin.X, wantX)
		}
	}

	// Caret at end matches rendered text width exactly.
	cb, _ := ref.CaretBounds()
	if math.Abs(float64(cb.Frame.Origin.X-wantEndX)) > 0.5 {
		t.Fatalf("end caret X=%v, want rendered end %v", cb.Frame.Origin.X, wantEndX)
	}
}

func TestMixedCJKSelectionSearchAndBracketsAlignWithoutOverhang(t *testing.T) {
	// Mix ASCII, tab, CJK, emoji (2 UTF-16 units, 1.15*13 = 14.95pt) and brackets.
	const line = "\tab代码😀(中)"
	selColor := core.RGB(0x2266cc)
	matchColor := core.RGB(0xddaa00)
	bracketColor := core.RGB(0x33aa55)
	var ref Ref
	var setSearch func(Search)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch = q.Set
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			Label:         "Code",
			DefaultValue:  line,
			FontSize:      13,
			LineHeight:    20,
			TabSize:       4,
			NoLineNumbers: true,
			NoFolding:     true,
			Search:        q.Get,
			Styles: Styles{
				Selection:       core.Style{Background: selColor},
				SearchMatch:     core.Style{Background: matchColor},
				MatchingBracket: core.Style{Background: bracketColor},
			},
			Style: core.Style{Width: core.Pt(500), Height: core.Pt(120)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(500, 120))
	app.Settle()

	// Rendered text: "    " (4*7.8=31.2) + "ab" (2*7.8=15.6) + "代码" (2*13=26) + "😀" (14.95) + "(" (7.8) + "中" (13) + ")" (7.8).
	const (
		asciiW = 7.8
		cjkW   = 13.0
		emojiW = 14.95
	)
	wantFullW := core.Points(4*asciiW + 2*asciiW + 2*cjkW + emojiW + asciiW + cjkW + asciiW)

	// Select the entire line (UTF-16 length: \t(1) + ab(2) + 代码(2) + 😀(2) + (中)(3) = 10).
	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 0}, Head: Position{0, 10}}})
	app.Settle()

	boxes := ref.RangeBounds(rng(0, 0, 10))
	if len(boxes) != 1 {
		t.Fatalf("expected 1 selection box, got %d", len(boxes))
	}
	if math.Abs(float64(boxes[0].Frame.Size.Width-wantFullW)) > 0.5 {
		t.Fatalf("RangeBounds width=%v, want %v", boxes[0].Frame.Size.Width, wantFullW)
	}
	selViews := findViewsByBg(app.Find("id:editor-text"), selColor)
	if len(selViews) != 1 {
		t.Fatalf("expected 1 mounted selection view, got %d", len(selViews))
	}
	if math.Abs(float64(selViews[0].Frame.Origin.X-pad)) > 0.5 ||
		math.Abs(float64(selViews[0].Frame.Size.Width-wantFullW)) > 0.5 {
		t.Fatalf("mounted selection frame=%+v, want X=%v W=%v", selViews[0].Frame, pad, wantFullW)
	}

	// Search match for "😀(中)" (UTF-16 cols 5..10): starts after "\tab代码" = 6*asciiW + 2*cjkW.
	setSearch(Search{Query: "😀(中)"})
	app.Settle()
	wantMatchX := core.Points(pad + 6*asciiW + 2*cjkW)
	wantMatchW := core.Points(emojiW + asciiW + cjkW + asciiW)
	matchViews := findViewsByBg(app.Find("id:editor-text"), matchColor)
	if len(matchViews) != 1 {
		t.Fatalf("expected 1 search match view, got %d", len(matchViews))
	}
	if math.Abs(float64(matchViews[0].Frame.Origin.X-wantMatchX)) > 1 ||
		math.Abs(float64(matchViews[0].Frame.Size.Width-wantMatchW)) > 1 {
		t.Fatalf("search match frame=%+v, want X=%v W=%v", matchViews[0].Frame, wantMatchX, wantMatchW)
	}

	// Matching brackets when caret sits before '(' (UTF-16 col 7).
	ref.SetSelections([]Selection{{Anchor: Position{0, 7}, Head: Position{0, 7}}})
	app.Settle()
	bracketViews := findViewsByBg(app.Find("id:editor-text"), bracketColor)
	if len(bracketViews) != 2 {
		t.Fatalf("expected 2 bracket highlight views, got %d", len(bracketViews))
	}
	wantOpenX := core.Points(pad + 6*asciiW + 2*cjkW + emojiW)
	wantCloseX := core.Points(pad + 6*asciiW + 2*cjkW + emojiW + asciiW + cjkW)
	if math.Abs(float64(bracketViews[0].Frame.Origin.X-wantOpenX)) > 0.5 ||
		math.Abs(float64(bracketViews[1].Frame.Origin.X-wantCloseX)) > 0.5 {
		t.Fatalf("bracket X = (%v, %v), want (%v, %v)",
			bracketViews[0].Frame.Origin.X, bracketViews[1].Frame.Origin.X, wantOpenX, wantCloseX)
	}
}

func TestCJKPointerClickHitTesting(t *testing.T) {
	const text = "代码编辑控件"
	var ref Ref
	var presses []TextPressEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			DefaultValue:  text,
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			OnTextPress:   func(ev TextPressEvent) { presses = append(presses, ev) },
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(120)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}), nsgotest.Size(400, 120))
	app.Settle()

	e := ref.e
	y := core.Points(0.5 * e.lh)
	// Each CJK rune spans [pad + i*13, pad + (i+1)*13].
	for i := range 6 {
		// Left half of rune i -> caret before rune i (col i), OnTextPress reports rune i.
		leftPt := core.Point{X: core.Points(pad + float32(i)*13.0 + 3.0), Y: y}
		presses = nil
		e.pressDown(leftPt, 1, core.Modifiers{})
		e.textPress(leftPt, core.Point{}, core.Modifiers{}, 1)
		if got := ref.Selections()[0].Head; got != (Position{0, i}) {
			t.Fatalf("left half of char %d: caret=%+v, want {0 %d}", i, got, i)
		}
		if len(presses) != 1 || presses[0].Position != (Position{0, i}) {
			t.Fatalf("left half of char %d: presses=%+v, want {0 %d}", i, presses, i)
		}

		// Right half of rune i -> caret after rune i (col i+1), OnTextPress still reports rune i.
		rightPt := core.Point{X: core.Points(pad + float32(i)*13.0 + 10.0), Y: y}
		presses = nil
		e.pressDown(rightPt, 1, core.Modifiers{})
		e.textPress(rightPt, core.Point{}, core.Modifiers{}, 1)
		if got := ref.Selections()[0].Head; got != (Position{0, i + 1}) {
			t.Fatalf("right half of char %d: caret=%+v, want {0 %d}", i, got, i+1)
		}
		if len(presses) != 1 || presses[0].Position != (Position{0, i}) {
			t.Fatalf("right half of char %d: presses=%+v, want {0 %d}", i, presses, i)
		}
	}

	// Clicking past the end places caret at col 6 and reports no character press.
	presses = nil
	pastEnd := core.Point{X: core.Points(pad + 6*13.0 + 20.0), Y: y}
	e.pressDown(pastEnd, 1, core.Modifiers{})
	e.textPress(pastEnd, core.Point{}, core.Modifiers{}, 1)
	if got := ref.Selections()[0].Head; got != (Position{0, 6}) {
		t.Fatalf("past end: caret=%+v, want {0 6}", got)
	}
	if len(presses) != 0 {
		t.Fatalf("past end reported presses=%+v, want none", presses)
	}
}

func TestSameWidthNonASCIIEditRealignsCaret(t *testing.T) {
	caretColor := core.RGB(0x112233)
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			DefaultValue:  "a中",
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			Styles:        Styles{Caret: core.Style{Background: caretColor}},
			Style:         core.Style{Width: core.Pt(300), Height: core.Pt(100)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(300, 100))
	app.Settle()

	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Settle()

	before := findViewsByBg(app.Find("id:editor-text"), caretColor)
	if len(before) != 1 || math.Abs(float64(before[0].Frame.Origin.X-(pad+7.8))) > 1 {
		t.Fatalf("caret after 'a' in 'a中' = %+v, want X=%v", before, pad+7.8)
	}

	// Replace "a中" with "中a": identical total width (7.8 + 13.0 == 13.0 + 7.8),
	// so Text.OnLayout does not fire; OnTextLayout must still realign col 1.
	ref.SetValue("中a")
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Settle()

	after := findViewsByBg(app.Find("id:editor-text"), caretColor)
	if len(after) != 1 || math.Abs(float64(after[0].Frame.Origin.X-(pad+13.0))) > 1 {
		t.Fatalf("caret after '中' in '中a' = %+v, want X=%v", after[0].Frame, pad+13.0)
	}

	// Also test a same-width swap with emoji (different width from wideW) to prove
	// the mounted TextCaretBox layout updated rather than falling back to wideW.
	ref.SetValue("a😀")
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Settle()
	ref.SetValue("😀a")
	ref.SetSelections([]Selection{{Anchor: Position{0, 2}, Head: Position{0, 2}}})
	app.Settle()

	emojiAfter := findViewsByBg(app.Find("id:editor-text"), caretColor)
	if len(emojiAfter) != 1 || math.Abs(float64(emojiAfter[0].Frame.Origin.X-(pad+14.95))) > 1 {
		t.Fatalf("caret after emoji in '😀a' = %+v, want X=%v", emojiAfter[0].Frame, pad+14.95)
	}
}

func TestCJKWidestSoftWrapInlayAndReplacementAlign(t *testing.T) {
	// 1. Widest pixel estimate uses wideW (13.0) rather than 2*charW (15.6).
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			DefaultValue:  "代码编辑控件",
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(100)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(400, 100))
	app.Settle()
	if math.Abs(float64(ref.e.widestPx-6*13.0)) > 0.5 {
		t.Fatalf("widestPx=%v, want %v (6*wideW)", ref.e.widestPx, 6*13.0)
	}

	// 2. Soft-wrap fits floor(avail / wideW) CJK chars per row instead of wrapping
	// prematurely at avail / (2*charW).
	// Width 164 -> avail = 164 - 8 = 156pt -> floor(156 / 7.8) = 20 cols, wideCols = 13/7.8 = 5/3.
	// 12 CJK chars take 12 * (5/3) = 20 cols -> fits on 1 row! (Old 2-col rule wrapped at 10 chars.)
	var wrapRef Ref
	wrapApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &wrapRef,
			TestID:        "wrap-editor",
			DefaultValue:  strings.Repeat("中", 12),
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			SoftWrap:      true,
			Style:         core.Style{Width: core.Pt(164), Height: core.Pt(120)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(200, 120))
	wrapApp.Settle()
	if got := wrapRef.e.st.disp.count(); got != 1 {
		t.Fatalf("12 CJK chars in 156pt wrapped into %d rows, want 1", got)
	}

	// 3. Inlay and Replace views after CJK text align with rendered CJK width.
	var decoRef Ref
	decoApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &decoRef,
			TestID:        "deco-editor",
			DefaultValue:  "代码 [ ] 任务",
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			Decorations: func() []Decoration {
				return []Decoration{
					{Range: rng(0, 2, 2), Inlay: ":s"},
					{Range: rng(0, 3, 6), Replace: core.View{TestID: "cjk-chk", Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}}},
				}
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(400, 100))
	decoApp.Settle()

	in := decoRef.e.inlaysIn(0)
	if len(in) != 1 {
		t.Fatalf("expected 1 inlay, got %d", len(in))
	}
	hint := decoApp.Find("text::s")
	wantHintStart := core.Points(pad + 2*13.0)
	wantHintEnd := wantHintStart + core.Points(float32(in[0].cols)*7.8)
	if hb := hint.Bounds(); hb.Origin.X < wantHintStart-0.5 || hb.Origin.X+hb.Size.Width > wantHintEnd+0.5 {
		t.Fatalf("inlay after CJK at %+v, want inside [%v, %v]", hb, wantHintStart, wantHintEnd)
	}
	chk := decoApp.Find("id:cjk-chk").Bounds()
	// "[ ]" starts after "代码" (2*13) + inlay (in[0].cols*7.8) + " " (7.8).
	wantChkX := core.Points(pad + 2*13.0 + float32(in[0].cols+1)*7.8)
	if math.Abs(float64(chk.Origin.X-wantChkX)) > 1 {
		t.Fatalf("Replace after CJK at X=%v, want %v", chk.Origin.X, wantChkX)
	}
}

func TestPureASCIIFastPathSkipsRowGeoTracking(t *testing.T) {
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:          &ref,
			TestID:       "ascii",
			Label:        "Code",
			DefaultValue: "func main() {\n\tprintln(\"hello\")\n}\n",
			Style:        core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(400, 200))
	app.Settle()

	e := ref.e
	if len(e.slotGeo) != 0 {
		t.Fatalf("pure-ASCII editor populated slotGeo with %d entries, want 0", len(e.slotGeo))
	}
	if rev := e.geoRev.GetUntracked(); rev != 0 {
		t.Fatalf("pure-ASCII editor bumped geoRev to %d, want 0", rev)
	}

	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{1, 1}, Head: Position{1, 8}}})
	app.Settle()
	app.Type("label:Code", "fmt.Print")
	app.Settle()

	if len(e.slotGeo) != 0 || e.geoRev.GetUntracked() != 0 {
		t.Fatalf("pure-ASCII edit used non-ASCII path: slotGeo=%d geoRev=%d", len(e.slotGeo), e.geoRev.GetUntracked())
	}
}

func TestRowUTF16MatchesRowSpansRuns(t *testing.T) {
	const line = "\tab代码😀 **hid** [rep] end"
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:          &ref,
			DefaultValue: line,
			TabSize:      4,
			Decorations: func() []Decoration {
				return []Decoration{
					{Range: rng(0, 5, 5), Inlay: "b:", InlaySide: InlayBefore},
					{Range: rng(0, 5, 5), Inlay: ":a", InlaySide: InlayAfter},
					{Range: rng(0, 8, 15), Hidden: true},
					{Range: rng(0, 16, 21), Replace: core.View{}},
				}
			},
			Style: core.Style{Width: core.Pt(500), Height: core.Pt(100)},
		}
	}, nsgotest.TextEngine(cjkTextEngine{}), nsgotest.Size(500, 100))
	app.Settle()

	e := ref.e
	d := e.st.disp.row(0, e.st.r())
	shapes := e.shapesIn(0)
	inlays := e.inlaysIn(0)
	var runs []rowRun
	e.cx.Untrack(func() { e.rowSpansRuns(0, &runs) })
	if len(runs) == 0 {
		t.Fatal("expected non-empty rowSpansRuns")
	}
	for _, run := range runs {
		gotStart := rowUTF16(line, d, shapes, inlays, e.st.tab, true, run.a, edgeChar)
		gotEnd := rowUTF16(line, d, shapes, inlays, e.st.tab, true, run.b, edgeStart)
		if gotStart != run.from || gotEnd != run.to {
			t.Fatalf("run %+v: rowUTF16 gave [%d, %d], want [%d, %d]", run, gotStart, gotEnd, run.from, run.to)
		}
	}
}

func TestCJKCaretMatchesPlatformTextEngine(t *testing.T) {
	pe := nsgotest.PlatformTextEngine()
	if pe == nil {
		t.Skip("no windowless platform TextEngine on this target")
	}
	const text = "代码编辑控件"
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			TestID:        "editor",
			DefaultValue:  text,
			FontSize:      13,
			LineHeight:    20,
			NoLineNumbers: true,
			NoFolding:     true,
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(120)},
		}
	}, nsgotest.TextEngine(pe), nsgotest.Size(400, 120))
	app.Settle()

	tv := app.Find("text:" + text)
	wantEndX := core.Points(pad) + tv.Frame.Size.Width
	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 6}, Head: Position{0, 6}}})
	app.Settle()

	cb, ok := ref.CaretBounds()
	if !ok {
		t.Fatal("CaretBounds not ready")
	}
	if math.Abs(float64(cb.Frame.Origin.X-wantEndX)) > 1.0 {
		t.Fatalf("platform engine end caret X=%v, want rendered end %v (charW=%v)", cb.Frame.Origin.X, wantEndX, ref.e.charW)
	}
}
