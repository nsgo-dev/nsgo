package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestClipPathReachesTheViewAndCutsItsHits resolves a clip path into the
// view's effects and keeps the pointer from what it cuts away, the view's
// children included.
func TestClipPathReachesTheViewAndCutsItsHits(t *testing.T) {
	var inset *Signal[*ClipInset]
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		inset = NewSignal(cx, &ClipInset{Top: Pt(10), Left: Pct(50), Radii: Corners{TopLeft: 8}})
		return View{Children: []Node{View{TestID: "card", StyleFunc: func() Style {
			return Style{Position: Absolute, Left: Pt(0), Top: Pt(0), Width: Pt(200), Height: Pt(100),
				Background: RGB(0xffffff), ClipPath: inset.Get()}
		}, OnPress: func(PressEvent) {}, Children: []Node{
			View{TestID: "child", Style: Style{Width: Pt(200), Height: Pt(100)}, OnPress: func(PressEvent) {}},
		}}}}
	})
	h.commit()
	card := h.find("card")
	got := card.sent.viewStyle.ClipPath()
	want := driver.ClipPath{Insets: driver.Edges{Top: 10}, Fractions: driver.Edges{Left: 0.5}, Radii: Corners{TopLeft: 8}}
	if got == nil || *got != want {
		t.Fatalf("clip path = %+v, want %+v", got, want)
	}
	if id := h.tree.HitTest(Point{X: 50, Y: 50}); id != 0 {
		t.Errorf("a point the clip path cuts away hit %d", id)
	}
	if id := h.tree.HitTest(Point{X: 150, Y: 50}); id != h.find("child").id {
		t.Errorf("a point inside the clip path hit %d, want the child", id)
	}
	inset.Set(nil)
	h.commit()
	if card.sent.viewStyle.ClipPath() != nil {
		t.Error("the clip path stayed after the style dropped it")
	}
	if id := h.tree.HitTest(Point{X: 50, Y: 50}); id != h.find("child").id {
		t.Errorf("without a clip path the point hit %d, want the child", id)
	}
}

func TestClipPathMergesAndCountsInTheStyleCache(t *testing.T) {
	a := Style{ClipPath: &ClipInset{Top: Pt(4)}}
	b := Style{ClipPath: &ClipInset{Top: Pt(4)}}
	if !sameStyle(&a, &b) {
		t.Error("equal clip paths are different styles")
	}
	c := Style{ClipPath: &ClipInset{Top: Pt(5)}}
	if sameStyle(&a, &c) {
		t.Error("different clip paths are the same style")
	}
	if sameStyle(&a, &Style{}) {
		t.Error("a clip path is the same style as none")
	}
	if merged := (Style{Opacity: Alpha(1)}).Merge(c); merged.ClipPath != c.ClipPath {
		t.Error("Merge dropped the clip path")
	}
	if sameStyle(&Style{TextIndent: 2}, &Style{TextIndent: 3}) {
		t.Error("different text indents are the same style")
	}
}
