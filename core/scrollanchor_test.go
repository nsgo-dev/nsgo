package core_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// anchorStage is a scroll view of 40-point rows, 8 points into its content, keyed so rows keep their views as others come before them.
type anchorStage struct {
	app  *nsgotest.App
	rows *core.Signal[[]int]
	ref  *core.Ref
	refs map[int]*core.Ref
}

func startAnchorStage(t *testing.T, anchored bool) *anchorStage {
	t.Helper()
	return startAnchorStageWith(t, anchored, core.ScrollBehavior{})
}

func startAnchorStageWith(t *testing.T, anchored bool, behavior core.ScrollBehavior) *anchorStage {
	t.Helper()
	s := &anchorStage{ref: &core.Ref{}, refs: map[int]*core.Ref{}}
	s.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		first := make([]int, 30)
		for i := range first {
			first[i] = 100 + i
		}
		s.rows = core.NewSignalFunc(cx, first, nil)
		return core.Scroll{TestID: "page", Ref: s.ref, AnchorContent: anchored, Behavior: behavior, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}, Children: []core.Node{
			// The rows stand in a column inside the padding, as a transcript's turns do.
			core.View{Style: core.Style{Padding: core.All(8)}, Children: []core.Node{core.View{Children: []core.Node{
				core.Each(s.rows.Get, func(n int) int { return n }, func(cx *core.Scope, n func() int, _ func() int) core.Node {
					ref := &core.Ref{}
					s.refs[n()] = ref
					return core.View{Ref: ref, TestID: "row-" + strconv.Itoa(n()), Style: core.Style{Height: core.Pt(40)}}
				}),
			}}}},
		}}
	}, nsgotest.Size(300, 400))
	return s
}

// prepend puts n rows before the first.
func (s *anchorStage) prepend(n int) {
	s.app.Post(func() {
		s.rows.Update(func(rows []int) []int {
			older := make([]int, 0, n+len(rows))
			for i := n; i > 0; i-- {
				older = append(older, rows[0]-i)
			}
			return append(older, rows...)
		})
	})
	s.app.Settle()
}

// Rows prepended above the viewport leave the row read in place, and leave it to move without AnchorContent.
func TestScrollAnchorContentKeepsTheVisibleRow(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	before := s.app.Find("id:row-112").WindowFrame()
	s.prepend(5)
	if got := s.app.Find("id:row-112").WindowFrame(); got.Origin.Y != before.Origin.Y {
		t.Fatalf("row 112 moved from %v to %v as rows came before it", before.Origin.Y, got.Origin.Y)
	}
	if got := s.app.Find("id:page").Offset.Y; got != 700 {
		t.Fatalf("offset %v, want 700: 500 and the 200 points prepended", got)
	}

	plain := startAnchorStage(t, false)
	plain.app.Scroll("id:page", 500)
	plain.prepend(5)
	if got := plain.app.Find("id:page").Offset.Y; got != 500 {
		t.Fatalf("without AnchorContent the offset moved to %v", got)
	}
}

// Rows removed above the viewport and rows added after it leave the row read in place too.
func TestScrollAnchorContentFollowsRemovalsAndIgnoresGrowthBelow(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	before := s.app.Find("id:row-112").WindowFrame()
	s.app.Post(func() { s.rows.Update(func(rows []int) []int { return append(rows[3:], 200, 201) }) })
	s.app.Settle()
	if got := s.app.Find("id:row-112").WindowFrame(); got.Origin.Y != before.Origin.Y {
		t.Fatalf("row 112 moved from %v to %v", before.Origin.Y, got.Origin.Y)
	}
	if got := s.app.Find("id:page").Offset.Y; got != 380 {
		t.Fatalf("offset %v, want 380", got)
	}
}

// A scroll to an offset in the same commit as the change decides where the view is.
func TestScrollAnchorContentYieldsToScrollTo(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	s.app.Post(func() {
		s.rows.Update(func(rows []int) []int { return append([]int{1, 2, 3}, rows...) })
		s.ref.ScrollTo(core.Point{Y: 40}, false)
	})
	s.app.Settle()
	if got := s.app.Find("id:page").Offset.Y; got != 40 {
		t.Fatalf("offset %v, want the 40 scrolled to", got)
	}
}

// At the start, before the column's place past the content's padding or, scrolled to a negative offset, in the scroll view's inset, rows prepended in a commit, which have no frame yet as it begins, leave the row read in place.
func TestScrollAnchorContentAtTheStartPassesOverNewRows(t *testing.T) {
	for _, tc := range []struct {
		name  string
		inset core.Points
	}{{"padding", 0}, {"inset", 30}} {
		t.Run(tc.name, func(t *testing.T) {
			s := startAnchorStageWith(t, true, core.ScrollBehavior{ContentInset: core.Edges{Top: tc.inset}})
			s.ref.ScrollTo(core.Point{Y: -tc.inset}, false)
			s.app.Settle()
			start := s.app.Find("id:page").Offset.Y
			before := s.app.Find("id:row-100").WindowFrame()
			s.prepend(5)
			if got := s.app.Find("id:row-100").WindowFrame(); got.Origin.Y != before.Origin.Y {
				t.Fatalf("row 100 moved from %v to %v as rows came before it at offset %v", before.Origin.Y, got.Origin.Y, start)
			}
			if got := s.app.Find("id:page").Offset.Y; got != start+200 {
				t.Fatalf("offset %v, want %v and the 200 points prepended", got, start)
			}
		})
	}
}

// A Reveal in the same commit as the change decides where the view is, even when it lands at the offset the scroll view already has and so scrolls nothing.
func TestScrollAnchorContentYieldsToReveal(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 488)
	s.app.Post(func() {
		// Row 109 comes to 488, where row 112 is now.
		s.rows.Update(func(rows []int) []int { return append([]int{1, 2, 3}, rows...) })
		s.refs[109].Reveal(core.RevealOptions{Vertical: core.ScrollAlignStart})
	})
	s.app.Settle()
	if got := s.app.Find("id:page").Offset.Y; got != 488 {
		t.Fatalf("offset %v, want the 488 revealed at", got)
	}
	if page, row := s.app.Find("id:page").WindowFrame(), s.app.Find("id:row-109").WindowFrame(); row.Origin.Y != page.Origin.Y {
		t.Fatalf("revealed row 109 at %v, want at the viewport's start %v", row.Origin.Y, page.Origin.Y)
	}
}

// An anchor at a 3x display's 1/3-point origin holds still: where the anchor was noted and where it is read again are summed in the same order, so float32 rounding does not find it moved by one ULP and scroll by that every round (https://github.com/nsgo-dev/nsgo/issues/3342).
func TestScrollAnchorContentDoesNotCreepAtThirdPoints(t *testing.T) {
	var trace strings.Builder
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		n := core.NewSignal(cx, 0)
		scroll := &core.Ref{}
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{TestID: "bump", Style: core.Style{Height: core.Pt(44)}, OnPress: func(core.PressEvent) {
				n.Set(n.Get() + 1)
				scroll.ScrollTo(core.Point{Y: 270}, false)
			}},
			core.Scroll{Ref: scroll, TestID: "anchored", AnchorContent: true, Style: core.Style{Height: core.Pt(300)}, Children: []core.Node{
				core.View{Style: core.Style{Padding: core.Symmetric(22, 0)}, Children: []core.Node{core.View{Children: []core.Node{
					core.View{Style: core.Style{Height: core.Pt(241)}},
					// A 13-point mark centered in a 26-point row starts 6.5 points down, which a 3x display snaps to 6.6666665.
					core.View{Style: core.Style{Height: core.Pt(26), Direction: core.Row}, Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(13), Height: core.Pt(13), Margin: core.Edges{Top: 20.0 / 3}}},
					}},
					core.View{StyleFunc: func() core.Style { return core.Style{Height: core.Pt(core.Points(600 + n.Get()))} }},
				}}}},
			}},
		}}
	}, nsgotest.Environment(core.Environment{PixelRatio: 3}), nsgotest.Trace(&trace))
	app.WaitFor("id:anchored", 10*time.Second)
	app.Press("id:bump")
	app.Press("id:bump")
	if n := strings.Count(trace.String(), "scroll-by"); n > 0 {
		t.Fatalf("an anchored scroll that nothing above its anchor moved sent %d scroll-by items", n)
	}
}
