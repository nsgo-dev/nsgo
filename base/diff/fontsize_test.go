package diff

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestFontSizeFuncAndLineHeightFuncUpdateMountedDiff changes the sizes of a
// mounted diff and checks its rows, word boxes and gutter against the new
// metrics.
func TestFontSizeFuncAndLineHeightFuncUpdateMountedDiff(t *testing.T) {
	about := func(a, b core.Points) bool { return math.Abs(float64(a-b)) < 1 }
	const word = core.Color(0xff123456)
	ref := &Ref{}
	var size, lh *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, core.Points(13))
		lh = core.NewSignal(cx, core.Points(20))
		return DiffView{Ref: ref, TestID: "dv", Unified: true, OldValue: func() string { return "same before\ncommon\n" }, NewValue: func() string { return "same after\ncommon\n" },
			FontSizeFunc: size.Get, LineHeightFunc: lh.Get, SeparatorHeight: 30, Styles: Styles{WordAdded: core.Style{Background: word}},
			Style: core.Style{Width: core.Pt(3000), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	var gutter13 float32
	check := func(fontSize, lineHeight core.Points) {
		t.Helper()
		line := app.Find("text:same after")
		if !about(line.TextStyle.Font.Size, fontSize) || !about(line.TextStyle.LineHeight, lineHeight) || !about(line.Frame.Size.Height, lineHeight) {
			t.Fatalf("the line is laid out in %v, %v tall; want %v on %v", line.TextStyle, line.Frame.Size.Height, fontSize, lineHeight)
		}
		common := app.Find("text:common")
		if !about(common.Frame.Size.Height, lineHeight) {
			t.Fatalf("the common line is %v tall, want %v", common.Frame.Size.Height, lineHeight)
		}
		if row := ref.v.newRow[1]; row < 0 || !about(core.Points(ref.v.rowTop(row)), 2*lineHeight) {
			t.Fatalf("the common line's row is at %v, want %v", ref.v.rowTop(row), 2*lineHeight)
		}
		var box *nsgotest.View
		for _, v := range line.Parent.Children {
			if v.Style.Background == word {
				box = v
			}
		}
		if box == nil || !about(box.Frame.Size.Height, lineHeight) {
			t.Fatalf("the changed word's box is %v, want %v tall", box, lineHeight)
		}
		if got := ref.v.gutterWidth(); gutter13 == 0 {
			gutter13 = got
		} else if got < gutter13*1.7 || got > gutter13*2.2 {
			t.Fatalf("the gutter is %v wide, want nearly twice %v", got, gutter13)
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

// TestFontSizeFuncKeepsDiffStateAndPlace keeps expanded lines, selected lines
// and the first visible row across a size change.
func TestFontSizeFuncKeepsDiffStateAndPlace(t *testing.T) {
	var oldText, newText strings.Builder
	for i := range 80 {
		line := fmt.Sprintf("line %d\n", i)
		oldText.WriteString(line)
		if i == 2 || i == 70 {
			line = fmt.Sprintf("changed %d\n", i)
		}
		newText.WriteString(line)
	}
	ref := &Ref{}
	var size, lh *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, core.Points(13))
		lh = core.NewSignal(cx, core.Points(20))
		return DiffView{Ref: ref, TestID: "dv", OldValue: func() string { return oldText.String() }, NewValue: func() string { return newText.String() },
			FontSizeFunc: size.Get, LineHeightFunc: lh.Get, Style: core.Style{Width: core.Pt(500), Height: core.Pt(200)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	ref.Expand(1, ExpandEvery, 0)
	app.Settle()
	rows := len(ref.v.rows)
	lines := LineRange{Side: New, Start: 10, End: 13}
	ref.SetSelectedLines(&lines)
	ref.SetScrollOffset(core.Points(ref.v.rowTop(20) + 7))
	app.Settle()
	top := func() (int, float32) {
		t.Helper()
		y := float32(ref.ScrollOffset())
		row := ref.v.rowAt(y)
		return row, y - ref.v.rowTop(row)
	}
	row, cut := top()
	app.Post(func() {
		size.Set(26)
		lh.Set(40)
	})
	app.Settle()
	if got := len(ref.v.rows); got != rows {
		t.Fatalf("the diff has %d rows, want the expanded gap's %d", got, rows)
	}
	if got, ok := ref.SelectedLines(); !ok || got != lines {
		t.Fatalf("the selected lines are %+v, want %+v", got, lines)
	}
	if at, y := top(); at != row || y != cut {
		t.Fatalf("the view is at row %d, %v cut, want row %d, %v cut", at, y, row, cut)
	}
	if !about(core.Points(ref.v.lh), 40) {
		t.Fatalf("the line height is %v, want 40", ref.v.lh)
	}
}

// TestFontSizeFuncsDefaultZero checks that the functions fall back to the
// view's defaults when they return zero.
func TestFontSizeFuncsDefaultZero(t *testing.T) {
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, TestID: "dv", Unified: true, OldValue: func() string { return "one\n" }, NewValue: func() string { return "two\n" },
			FontSizeFunc: func() core.Points { return 0 }, LineHeightFunc: func() core.Points { return 0 },
			Style: core.Style{Width: core.Pt(500), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	line := app.Find("text:two")
	if line.TextStyle.Font.Size != 13 || line.TextStyle.LineHeight != 20 {
		t.Fatalf("the line is laid out in %v, want 13 on 20", line.TextStyle)
	}
}

func about(a, b core.Points) bool { return math.Abs(float64(a-b)) < 1 }
