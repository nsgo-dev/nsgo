package editor

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// wrapText is 200 lines, every third too long for a 400-point editor and
// every seventh indented under the one before it, so that it folds.
func wrapText() string {
	var b strings.Builder
	for i := range 200 {
		switch {
		case i%7 == 0 && i > 0:
			fmt.Fprintf(&b, "    line %d\n", i)
		case i%3 == 0:
			fmt.Fprintf(&b, "line %d %s\n", i, strings.Repeat("alpha beta ", 20))
		case i%50 == 1:
			fmt.Fprintf(&b, "line %d %s\n", i, strings.Repeat("宽字符 ", 30))
		default:
			fmt.Fprintf(&b, "line %d\n", i)
		}
	}
	return b.String()
}

// wrapDecorations are what gives rows other heights and widths: a block
// after a long line, a taller line and an inlay.
func wrapDecorations() []Decoration {
	return []Decoration{
		{Range: Range{Start: Position{Line: 60}, End: Position{Line: 60, Column: 5}}, Block: true, Height: 50, Replace: core.View{TestID: "block"}},
		{Range: Range{Start: Position{Line: 30}, End: Position{Line: 30}}, LineStyle: core.Style{LineHeight: 36, FontSize: 16}},
		{Range: Range{Start: Position{Line: 3, Column: 4}, End: Position{Line: 3, Column: 4}}, Inlay: "a wide hint"},
	}
}

// wrapEditor is a 400 by 200 editor, or one as tall as its rows with
// MaxRows, unwrapped until the returned function wraps it.
func wrapEditor(t *testing.T, p Editor) (*nsgotest.App, *Ref, func(bool)) {
	t.Helper()
	var wrap *core.Signal[bool]
	p.SoftWrapFunc = func() bool { return wrap.Get() }
	app, ref := startWrapText(t, p, func(cx *core.Scope) { wrap = core.NewSignal(cx, false) })
	return app, ref, func(on bool) {
		app.Post(func() { wrap.Set(on) })
		app.Settle()
	}
}

// builtEditor is a wrapEditor built with SoftWrap, which says what is right.
func builtEditor(t *testing.T, p Editor, on bool) (*nsgotest.App, *Ref) {
	t.Helper()
	p.SoftWrap = on
	return startWrapText(t, p, func(*core.Scope) {})
}

func startWrapText(t *testing.T, p Editor, setup func(*core.Scope)) (*nsgotest.App, *Ref) {
	t.Helper()
	ref := &Ref{}
	p.Ref, p.TestID, p.Label, p.LineHeight, p.Style.Width = ref, "ed", "Code", 20, core.Pt(400)
	if p.DefaultValue == "" {
		p.DefaultValue = wrapText()
	}
	if p.MaxRows == 0 {
		p.Style.Height = core.Pt(200)
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		setup(cx)
		return core.View{Children: []core.Node{p}}
	}, nsgotest.Size(500, 700))
	app.Settle()
	return app, ref
}

// layoutOf is everything the wrapping decides: each row with its place, the
// text's size as laid out and the root's.
func layoutOf(app *nsgotest.App, ref *Ref) string {
	var b strings.Builder
	e := ref.e
	for i := range e.st.disp.count() {
		d := e.st.disp.row(i, e.st.r())
		fmt.Fprintf(&b, "%d:%d-%d block %v at %v+%v\n", d.line, d.start, d.end, d.block != nil, e.rowTop(i), e.rowHeight(i))
	}
	fmt.Fprintf(&b, "text %v, root %v\n", app.Find("id:editor-text").Bounds().Size, app.Find("id:ed").Bounds().Size)
	return b.String()
}

// sameLayout compares two layoutOf, naming the first line that differs.
func sameLayout(t *testing.T, what, got, want string) {
	t.Helper()
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			t.Fatalf("%s: row %d is %q, want %q (%d rows, want %d)", what, i, g[i], w[i], len(g), len(w))
		}
	}
	if len(g) != len(w) {
		t.Fatalf("%s: %d rows, want %d", what, len(g), len(w))
	}
}

// Switched to a value, an editor lays out as one built with it, without
// building its views again.
func TestSoftWrapFuncLaysOutAsSoftWrap(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    Editor
	}{
		{"plain", Editor{}},
		{"decorated", Editor{Decorations: wrapDecorations}},
		{"auto height", Editor{DefaultValue: "short\n" + strings.Repeat("alpha beta ", 20), MinRows: 1, MaxRows: 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var last core.ScrollEvent
			tc.p.OnScroll = func(e core.ScrollEvent) { last = e }
			layouts, events := map[bool]string{}, map[bool]core.ScrollEvent{}
			for _, on := range []bool{false, true} {
				app, ref := builtEditor(t, tc.p, on)
				ref.Fold(6)
				app.Settle()
				layouts[on], events[on] = layoutOf(app, ref), last
			}
			if layouts[true] == layouts[false] {
				t.Fatal("the text lays out the same wrapped")
			}
			first := tc.p
			first.SoftWrapFunc = func() bool { return true }
			app, ref := startWrapText(t, first, func(*core.Scope) {})
			ref.Fold(6)
			app.Settle()
			sameLayout(t, "wrapped from the start", layoutOf(app, ref), layouts[true])

			app, ref, set := wrapEditor(t, tc.p)
			ref.Fold(6)
			app.Settle()
			e, text := ref.e, app.Find("id:editor-text").ID
			for _, on := range []bool{true, false, true} {
				set(on)
				sameLayout(t, fmt.Sprintf("switched to %v", on), layoutOf(app, ref), layouts[on])
				if last != events[on] {
					t.Fatalf("switched to %v reports %+v, want %+v", on, last, events[on])
				}
			}
			if ref.e != e || app.Find("id:editor-text").ID != text {
				t.Fatal("the switch built the editor again")
			}
		})
	}
}

// The first visible line stays at the top, wherever the text is scrolled,
// with the part of a row cut off above it.
func TestSoftWrapFuncKeepsTheFirstVisibleLine(t *testing.T) {
	app, ref, set := wrapEditor(t, Editor{Decorations: wrapDecorations})
	e := ref.e
	top := func() (int, float32) {
		t.Helper()
		y := float32(app.Find("id:editor-scroll").Offset.Y)
		if y != float32(ref.ScrollOffset().Y) {
			t.Fatalf("the view is at %v, the editor at %v", y, ref.ScrollOffset().Y)
		}
		row := e.rowAtY(y)
		return e.st.disp.row(row, e.st.r()).line, y - e.rowTop(row)
	}
	for _, line := range []int{0, 30, 61, 99, 100, 190} {
		set(false)
		ref.SetScrollOffset(core.Point{Y: core.Points(e.rowTop(e.st.disp.lineRow(line)) + 7)})
		app.Settle()
		for _, on := range []bool{true, false, true} {
			set(on)
			if at, cut := top(); at != line || cut != 7 {
				t.Fatalf("switched to %v at line %d, 7 points cut: at line %d, %v points", on, line, at, cut)
			}
			if at := ref.VisibleRange().Start.Line; at != line {
				t.Fatalf("the visible range starts at line %d, want %d", at, line)
			}
		}
	}
	// A place within a wrapped line comes back to its line.
	set(true)
	ref.SetScrollOffset(core.Point{Y: core.Points(e.rowTop(e.st.disp.lineRow(99) + 2))})
	app.Settle()
	set(false)
	if at, cut := top(); at != 99 || cut != 0 {
		t.Fatalf("unwrapped at line %d, %v points cut, want line 99", at, cut)
	}
	// A block at the top stays there.
	block := func() float32 { return e.rowTop(e.findBlockRow(e.blocks[0])) }
	flat := block()
	ref.SetScrollOffset(core.Point{Y: core.Points(flat + 9)})
	app.Settle()
	set(true)
	if at, y := block(), float32(ref.ScrollOffset().Y); at == flat || y != at+9 {
		t.Fatalf("the block is at %v (unwrapped %v), the view at %v", at, flat, y)
	}
}

// The view stays within the text when its rows get fewer.
func TestSoftWrapFuncStaysWithinTheText(t *testing.T) {
	app, ref, set := wrapEditor(t, Editor{ScrollBeyondLastLine: -1})
	flat := ref.e.contentHeight()
	set(true)
	ref.SetScrollOffset(core.Point{Y: 1e6})
	app.Settle()
	set(false)
	y, end := float32(ref.ScrollOffset().Y), flat-200
	if ref.e.contentHeight() != flat || y > end || float32(app.Find("id:editor-scroll").Offset.Y) != y || ref.VisibleRange().End.Line != 200 {
		t.Fatalf("scrolled to %v, want no further than %v", y, end)
	}
}

// Wrapped lines do not scroll sideways: the offset returns to 0, and the
// lines scroll again once unwrapped.
func TestSoftWrapFuncResetsTheHorizontalOffset(t *testing.T) {
	var last core.ScrollEvent
	app, ref, set := wrapEditor(t, Editor{OnScroll: func(e core.ScrollEvent) { last = e }})
	side := func() *nsgotest.View { return app.Find("id:editor-text").Parent }
	scroll := func() {
		t.Helper()
		ref.SetScrollOffset(core.Point{X: 150, Y: 300})
		app.Settle()
		if side().Kind != nsgotest.KindScroll || side().Offset.X != 150 || last.Offset.X != 150 {
			t.Fatalf("scrolled sideways to %v, reported %+v", side().Offset, last)
		}
	}
	scroll()
	set(true)
	if side().Offset.X != 0 || ref.ScrollOffset().X != 0 || last.Offset.X != 0 || last.ContentSize.Width != last.Size.Width {
		t.Fatalf("wrapped at %v (%v), reported %+v", side().Offset, ref.ScrollOffset(), last)
	}
	if w := app.Find("id:editor-text").Bounds().Size.Width; w != side().Bounds().Size.Width || !side().Scroll.Behavior.NoScroll {
		t.Fatalf("wrapped text is %v wide in %v, NoScroll %v", w, side().Bounds().Size.Width, side().Scroll.Behavior.NoScroll)
	}
	set(false)
	if side().Offset.X != 0 || side().Scroll.Behavior.NoScroll || last.ContentSize.Width <= last.Size.Width {
		t.Fatalf("unwrapped at %v, reported %+v", side().Offset, last)
	}
	scroll()
}

// Undo steps, selections and folds stay, and edits after a switch lay out as
// they do in an editor built that way.
func TestSoftWrapFuncKeepsUndoSelectionsAndFolds(t *testing.T) {
	app, ref, set := wrapEditor(t, Editor{})
	before := ref.Value()
	ref.Fold(20)
	ref.SetSelections([]Selection{{Anchor: Position{1, 0}, Head: Position{1, 4}}, {Anchor: Position{3, 2}, Head: Position{3, 80}}})
	ref.Insert("edited")
	app.Settle()
	edited, sels, folds := ref.Value(), ref.Selections(), ref.Folds()
	if edited == before || len(folds) != 1 {
		t.Fatalf("edited %v, folds %v", edited != before, folds)
	}
	for _, on := range []bool{true, false, true} {
		set(on)
		if ref.Value() != edited || !slices.Equal(ref.Selections(), sels) || !slices.Equal(ref.Folds(), folds) {
			t.Fatalf("switched to %v: selections %v, folds %v, want %v and %v", on, ref.Selections(), ref.Folds(), sels, folds)
		}
	}
	ref.Run(Undo)
	app.Settle()
	if ref.Value() != before || !ref.CanRedo() {
		t.Fatal("undo after the switch did not undo the edit before it")
	}
	ref.Run(Redo)
	app.Settle()
	if ref.Value() != edited {
		t.Fatal("redo after the switch did not redo the edit")
	}
	for _, on := range []bool{false, true, false} {
		set(on)
		ref.Edit([]Edit{{Range: Range{Start: Position{2, 0}, End: Position{2, 0}}, Text: strings.Repeat("typed after ", 30)}})
		app.Settle()
		built, builtRef := builtEditor(t, Editor{DefaultValue: ref.Value()}, on)
		builtRef.Fold(20)
		built.Settle()
		sameLayout(t, fmt.Sprintf("edited with %v", on), layoutOf(app, ref), layoutOf(built, builtRef))
	}
}

// The caret, and the input at it, follow the switch.
func TestSoftWrapFuncMovesTheCaret(t *testing.T) {
	app, ref, set := wrapEditor(t, Editor{DefaultValue: strings.Repeat("alpha beta ", 20)})
	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 100}, Head: Position{0, 100}}})
	app.Settle()
	flat, _ := ref.CaretBounds()
	set(true)
	wrapped, _ := ref.CaretBounds()
	if wrapped.Page.Origin.Y <= flat.Page.Origin.Y {
		t.Fatalf("the caret is at %v wrapped, %v before", wrapped.Page.Origin, flat.Page.Origin)
	}
	if sink := app.Find("label:Code").Bounds(); sink.Origin.Y != wrapped.Page.Origin.Y {
		t.Fatalf("the input is at %v, the caret at %v", sink.Origin, wrapped.Page.Origin)
	}
}
