package editor

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFontSizeFuncAndLineHeightFuncUpdateMountedEditor changes the size and
// line height of a mounted editor and checks its rows, gutter, caret, hit test
// and inlay against the new metrics.
func TestFontSizeFuncAndLineHeightFuncUpdateMountedEditor(t *testing.T) {
	ref := &Ref{}
	line := strings.Repeat("0123456789", 10)
	var size, lh *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, core.Points(13))
		lh = core.NewSignal(cx, core.Points(20))
		return Editor{Ref: ref, TestID: "ed", DefaultValue: "short\n" + line + "\nvalue here",
			FontSizeFunc: size.Get, LineHeightFunc: lh.Get,
			Decorations: func() []Decoration {
				return []Decoration{{Range: Range{Position{2, 5}, Position{2, 5}}, Inlay: ": a long type"}}
			},
			Style: core.Style{Width: core.Pt(2400), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	check := func(fontSize, lineHeight core.Points) {
		t.Helper()
		text := app.Find("text:" + line)
		if !about(text.TextStyle.Font.Size, fontSize) || !about(text.TextStyle.LineHeight, lineHeight) {
			t.Fatalf("the text is laid out at %v, want %v on %v", text.TextStyle, fontSize, lineHeight)
		}
		if !about(core.Points(ref.e.rowTop(1)), lineHeight) {
			t.Fatalf("the second row is at %v, want %v", ref.e.rowTop(1), lineHeight)
		}
		if !about(core.Points(ref.e.rowHeight(1)), lineHeight) {
			t.Fatalf("the second row is %v tall, want %v", ref.e.rowHeight(1), lineHeight)
		}
		if nums := app.Query("text:2"); len(nums) == 0 || !about(nums[0].TextStyle.LineHeight, lineHeight) {
			t.Fatalf("the gutter number's line height is not %v", lineHeight)
		}
		glyphs, ok := ref.e.slotRefs[1].TextCaretBox(80, false)
		if !ok {
			t.Fatal("the line has no layout")
		}
		ref.SetSelections([]Selection{{Position{1, 80}, Position{1, 80}}})
		app.Settle()
		caret := core.Point{X: core.Points(ref.e.xOf(pos{1, 80})), Y: core.Points(ref.e.rowTop(1))}
		if want := pad + glyphs.Origin.X; !about(caret.X, want) || !about(caret.Y, lineHeight) {
			t.Fatalf("the caret at column 80 is at %v, want %v, %v", caret, want, lineHeight)
		}
		if got := ref.e.posAt(core.Point{X: pad + glyphs.Origin.X + 1, Y: lineHeight + glyphs.Origin.Y + 1}); got != (pos{1, 80}) {
			t.Fatalf("a press on column 80 lands at %v", got)
		}
		boxes := ref.RangeBounds(Range{Position{1, 70}, Position{1, 80}})
		from, _ := ref.e.slotRefs[1].TextCaretBox(70, false)
		if len(boxes) != 1 || !about(boxes[0].Frame.Size.Width, glyphs.Origin.X-from.Origin.X) || !about(boxes[0].Frame.Size.Height, lineHeight) {
			t.Fatalf("columns 70 to 80 are at %v, want %v wide and %v tall", boxes, glyphs.Origin.X-from.Origin.X, lineHeight)
		}
		inlay := app.Find("text:: a long type")
		if !about(inlay.TextStyle.Font.Size, fontSize) {
			t.Fatalf("the inlay's font is %v, want %v", inlay.TextStyle.Font.Size, fontSize)
		}
		if room := core.Points(ref.e.inlayWidth(2, &ref.e.p.Decorations()[0])); !about(room, inlay.Frame.Size.Width) && room < inlay.Frame.Size.Width-0.5 {
			t.Fatalf("an inlay %v wide has %v of room", inlay.Frame.Size.Width, room)
		}
	}

	check(13, 20)
	app.Post(func() {
		size.Set(26)
		lh.Set(40)
	})
	app.Settle()
	check(26, 40)
}

// TestFontSizeFuncWrapsAtTheNewSize wraps a long line where the text as laid
// out leaves room after the font size changes.
func TestFontSizeFuncWrapsAtTheNewSize(t *testing.T) {
	ref := &Ref{}
	var size *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, core.Points(13))
		return Editor{Ref: ref, DefaultValue: strings.Repeat("0123456789", 40), FontSizeFunc: size.Get,
			NoLineNumbers: true, NoFolding: true, SoftWrap: true,
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(1000)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	check := func(fontSize core.Points) {
		t.Helper()
		glyph, ok := ref.e.slotRefs[0].TextCaretBox(1, false)
		if !ok {
			t.Fatal("the first row has no layout")
		}
		want := int((600 - 2*pad) / glyph.Origin.X)
		if got := ref.e.st.disp.row(0, ref.e.st.r()).end; got != want {
			t.Fatalf("at %v the first row holds %d columns of %v, want %d", fontSize, got, glyph.Origin.X, want)
		}
	}
	check(13)
	app.Post(func() { size.Set(26) })
	app.Settle()
	check(26)
}

// TestFontSizeFuncKeepsEditorStateAndPlace keeps the text, undo history,
// selection, focus and first visible line across a change.
func TestFontSizeFuncKeepsEditorStateAndPlace(t *testing.T) {
	ref := &Ref{}
	var size *core.Signal[core.Points]
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, core.Points(13))
		return Editor{Ref: ref, TestID: "ed", DefaultValue: b.String(), FontSizeFunc: size.Get,
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	ref.Focus()
	ref.SetSelections([]Selection{{Position{1, 0}, Position{1, 0}}})
	ref.Insert("edited ")
	app.Settle()
	edited := ref.Value()
	ref.SetSelections([]Selection{{Anchor: Position{2, 0}, Head: Position{4, 3}}})
	sels := ref.Selections()
	app.Settle()
	ref.SetScrollOffset(core.Point{Y: core.Points(ref.e.rowTop(60) + 7)})
	app.Settle()
	top := func() (int, float32) {
		t.Helper()
		y := float32(ref.ScrollOffset().Y)
		row := ref.e.rowAtY(y)
		return ref.e.st.disp.row(row, ref.e.st.r()).line, y - ref.e.rowTop(row)
	}
	line, cut := top()
	app.Post(func() { size.Set(26) })
	app.Settle()
	if ref.Value() != edited {
		t.Fatal("the text changed")
	}
	if !slices.Equal(ref.Selections(), sels) {
		t.Fatalf("the selections are %v, want %v", ref.Selections(), sels)
	}
	if !ref.CanUndo() || !ref.e.focused.GetUntracked() {
		t.Fatalf("undo available %v, focused %v", ref.CanUndo(), ref.e.focused.GetUntracked())
	}
	if at, y := top(); at != line || y != cut {
		t.Fatalf("the view is at line %d, %v cut, want line %d, %v cut", at, y, line, cut)
	}
	ref.Run(Undo)
	app.Settle()
	if ref.Value() == edited {
		t.Fatal("undo did not undo the edit from before the change")
	}
}

// TestFontSizeFuncsDefaultZero checks that the functions fall back to the
// editor's defaults when they return zero.
func TestFontSizeFuncsDefaultZero(t *testing.T) {
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{Ref: ref, DefaultValue: "x\n",
			FontSizeFunc: func() core.Points { return 0 }, LineHeightFunc: func() core.Points { return 0 },
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	text := app.Find("text:x")
	if !about(text.TextStyle.Font.Size, 13) || !about(text.TextStyle.LineHeight, 20) {
		t.Fatalf("the text is laid out at %v, want 13 on 20", text.TextStyle)
	}
}
