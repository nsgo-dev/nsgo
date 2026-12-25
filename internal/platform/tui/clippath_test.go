package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellTextIndentsEachParagraph(t *testing.T) {
	p := (textEngine{}).Prepare(&driver.AttributedText{Text: "abcdef\ngh", Style: driver.TextStyle{Indent: 16}})
	if got := p.Measure(driver.Auto).Width; got != 64 {
		t.Fatalf("unbounded width %v, want the indent's 2 cells and 6 characters", got)
	}
	l := p.Layout(driver.Size{Width: 48}).(*textLayout)
	if len(l.lines) != 3 || l.lines[0].Text != "abcd" || l.lines[1].Text != "ef\n" || l.lines[2].Text != "gh" {
		t.Fatalf("lines: %+v", l.lines)
	}
	at := func(text string) driver.Point {
		for _, g := range l.glyphs {
			if g.text == text {
				return driver.Point{X: g.x, Y: g.y}
			}
		}
		t.Fatalf("no glyph %q", text)
		return driver.Point{}
	}
	if a, e, g := at("a"), at("e"), at("g"); a.X != 16 || e.X != 0 || g.X != 16 {
		t.Fatalf("first lines start at %v and %v, a wrapped one at %v", a, g, e)
	}
	rtl := (textEngine{}).Prepare(&driver.AttributedText{Text: "ab", Style: driver.TextStyle{Indent: 16, RTL: true, Align: driver.TextAlignStart}})
	rl := rtl.Layout(driver.Size{Width: 80}).(*textLayout)
	if right := rl.glyphs[0].x + cellWidth; max(right, rl.glyphs[1].x+cellWidth) != 64 {
		t.Fatalf("a right-to-left line does not end its indent before its right edge: %+v", rl.glyphs)
	}
	if got := indentCells(3); got != 1 {
		t.Fatalf("a small indent takes %d cells, want 1", got)
	}
}

func TestCellClipPathDrawsOnlyItsInsetCells(t *testing.T) {
	clip := &driver.ClipPath{Insets: driver.Edges{Left: 16, Top: 16}, Fractions: driver.Edges{Right: .25}, Radii: driver.Corners{TopLeft: 8}}
	tr, _ := contentTree(driver.KindView, driver.Size{Width: 64, Height: 48},
		driver.MountItem{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Background: red, Opacity: 1, Effects: &driver.Effects{ClipPath: clip}}},
		driver.MountItem{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventPress},
		driver.MountItem{Kind: driver.ItemCreate, ID: 3, View: driver.KindView}, driver.MountItem{Kind: driver.ItemInsert, ID: 3, Parent: 2},
		driver.MountItem{Kind: driver.ItemFrame, ID: 3, Frame: driver.Bounds{Size: driver.Size{Width: 64, Height: 48}}},
		driver.MountItem{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &driver.ViewStyle{Background: blue, Opacity: 1}})
	g := tr.render(20, 10)
	// The view is at cells (2, 1) to (10, 4); the clip leaves (4, 2) to (8, 4).
	for y := range 5 {
		for x := range 12 {
			in := x >= 4 && x < 8 && y >= 2 && y < 4
			if got := g.at(x, y).bg == blue; got != in {
				t.Fatalf("cell (%d, %d) drawn %v, want %v", x, y, got, in)
			}
			if g.at(x, y).bg == red {
				t.Fatalf("cell (%d, %d) shows the clipped view's own background over its child", x, y)
			}
		}
	}
}
