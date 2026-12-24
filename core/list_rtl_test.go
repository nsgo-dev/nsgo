package core_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// columns is a Row func of texts w(i) wide.
func columns(w func(i int) core.Points) func(*core.Scope, core.ListRow) core.Node {
	return func(_ *core.Scope, r core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { return rowText(r.Index()) },
			StyleFunc: func() core.Style { return core.Style{Width: core.Pt(w(r.Index()))} }}
	}
}

// fromRight is how far row i's right edge is from the right of list's viewport.
func fromRight(t *testing.T, a *nsgotest.App, list *nsgotest.View, i int) core.Points {
	t.Helper()
	c, ok := cell(a, i)
	if !ok {
		t.Fatalf("row %d is not mounted\n%s", i, a.Dump())
	}
	return list.Offset.X + list.Frame.Size.Width - c.Frame.Origin.X - c.Frame.Size.Width - list.StickyShift(c.ID)
}

// rtlList starts a horizontal list 400 wide, right to left unless dir says otherwise.
func rtlList(t *testing.T, dir func() core.LayoutDirection, l core.List) (*nsgotest.App, *nsgotest.View) {
	t.Helper()
	l.TestID, l.Horizontal, l.EstimatedSize = "list", true, 50
	l.Style = core.Style{Width: core.Pt(400), Height: core.Pt(100)}
	if dir == nil {
		dir = func() core.LayoutDirection { return core.DirectionRTL }
	}
	a := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{StyleFunc: func() core.Style { return core.Style{LayoutDirection: dir(), AlignItems: core.AlignStart} }, Children: []core.Node{l}}
	})
	return a, a.Find("id:list")
}

// A horizontal list right to left starts with row 0 at the right and shows rows wherever it is scrolled.
func TestHorizontalListRightToLeft(t *testing.T) {
	ref := &core.Ref{}
	a, list := rtlList(t, nil, core.List{Ref: ref, Count: func() int { return 100 }, Row: columns(fixed(50))})
	if got := fromRight(t, a, list, 0); got != 0 || list.Offset.X != 5000-400 {
		t.Fatalf("at %v row 0 is %v from the right, want at the content's right end with row 0 there", list.Offset.X, got)
	}
	if got := fromRight(t, a, list, 3); got != 150 {
		t.Errorf("row 3 is %v from the right, want 150", got)
	}
	a.ScrollTo("id:list", core.Point{X: 2000})
	// The viewport's right is then 2600 from the content's.
	if got := fromRight(t, a, list, 52); got != 0 {
		t.Errorf("at 2000 row 52 is %v from the right, want 0", got)
	}
	a.ScrollTo("id:list", core.Point{})
	if got := fromRight(t, a, list, 99); got != 350 {
		t.Errorf("at 0 the last row is %v from the right, want 350", got)
	}
	ref.ScrollToIndex(20, false)
	a.Settle()
	if got := fromRight(t, a, list, 20); got != 0 {
		t.Errorf("after ScrollToIndex row 20 is %v from the right, want 0", got)
	}
	ref.ScrollToEnd(false)
	a.Settle()
	if got := fromRight(t, a, list, 99); got != 350 {
		t.Errorf("after ScrollToEnd the last row is %v from the right, want 350", got)
	}
	ref.ScrollToIndex(7, false)
	a.Settle()
	if pos, ok := ref.ListPosition(); !ok || pos.Index != 7 || pos.Offset != 0 {
		t.Errorf("position %+v, want row 7", pos)
	}
}

// Rows measured otherwise than estimated, and rows added at either end, leave what shows in place, as left to right.
func TestHorizontalListRightToLeftKeepsRowsInPlace(t *testing.T) {
	ref := &core.Ref{}
	var first *core.Signal[int]
	var a *nsgotest.App
	var list *nsgotest.View
	key := func(i int) any { return first.Get() + i }
	a = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		first = core.NewSignal(cx, 0)
		return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL, AlignItems: core.AlignStart}, Children: []core.Node{
			core.List{TestID: "list", Ref: ref, Horizontal: true, EstimatedSize: 50, Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)},
				Count: func() int { return 100 - first.Get() }, Key: key,
				Row: columns(func(i int) core.Points { return 40 + core.Points(i%3)*15 })}}}
	})
	list = a.Find("id:list")
	if got := fromRight(t, a, list, 0); got != 0 {
		t.Fatalf("row 0 opens %v from the right", got)
	}
	ref.ScrollToIndex(40, false)
	a.Settle()
	if got := fromRight(t, a, list, 40); got != 0 {
		t.Fatalf("row 40 is %v from the right after ScrollToIndex", got)
	}
	first.Set(-3) // three rows before the others
	a.Settle()
	if got := fromRight(t, a, list, 43); got != 0 {
		t.Errorf("the row shown is %v from the right after rows came before it, want 0", got)
	}
	a.ScrollTo("id:list", core.Point{X: list.Offset.X + 700})
	pos, _ := ref.ListPosition()
	if got := fromRight(t, a, list, pos.Index); got > 0 || got <= -70 {
		t.Errorf("scrolled back, row %d is %v from the right", pos.Index, got)
	}
}

// A list that follows its end does so at the left.
func TestHorizontalListRightToLeftFollowsItsEnd(t *testing.T) {
	var n *core.Signal[int]
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		n = core.NewSignal(cx, 2)
		return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL, AlignItems: core.AlignStart}, Children: []core.Node{
			core.List{TestID: "list", Horizontal: true, Alignment: core.ListAlignEnd, EstimatedSize: 50, Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)},
				Count: n.Get, Row: columns(fixed(50))}}}
	})
	list := a.Find("id:list")
	if got := fromRight(t, a, list, 1); got != 350 {
		t.Errorf("short, the last row is %v from the right, want at the left, 350", got)
	}
	for _, count := range []int{50, 60} {
		n.Set(count)
		a.Settle()
		if got := fromRight(t, a, list, count-1); got != 350 {
			t.Errorf("of %d rows the last is %v from the right, want 350", count, got)
		}
	}
	a.ScrollTo("id:list", core.Point{X: 1000})
	before := fromRight(t, a, list, 35)
	n.Set(70)
	a.Settle()
	if got := fromRight(t, a, list, 35); got != before {
		t.Errorf("scrolled away, row 35 moved from %v to %v as rows came", before, got)
	}
}

// Sticky headers pin at the right, where rows start.
func TestHorizontalListRightToLeftPinsHeaders(t *testing.T) {
	a, list := rtlList(t, nil, core.List{Count: func() int { return 100 }, StickyHeaderIndices: []int{0, 30}, StickyHeaderOffset: 20, Row: columns(fixed(50))})
	for _, c := range []struct {
		scrolled core.Points // from the start
		row      int
		want     core.Points
	}{{0, 0, 20}, {1000, 0, 20}, {1440, 0, 10}, {1600, 30, 20}} {
		a.ScrollTo("id:list", core.Point{X: 4600 - c.scrolled})
		if got := fromRight(t, a, list, c.row); got != c.want {
			t.Errorf("scrolled by %v, header %d is %v from the right, want %v", c.scrolled, c.row, got, c.want)
		}
	}
}

// An inverted list right to left has row 0 at the left and keeps showing it.
func TestInvertedHorizontalListRightToLeft(t *testing.T) {
	a, list := rtlList(t, nil, core.List{Inverted: true, Count: func() int { return 100 }, Row: columns(fixed(50))})
	if got := fromRight(t, a, list, 0); got != 350 || list.Offset.X != 0 {
		t.Errorf("at %v row 0 is %v from the right, want 350 at 0", list.Offset.X, got)
	}
	b, short := rtlList(t, nil, core.List{Inverted: true, Count: func() int { return 2 }, Row: columns(fixed(50))})
	if got := fromRight(t, b, short, 1); got != 300 {
		t.Errorf("row 1 of 2 is %v from the right, want 300", got)
	}
}

// Turning the layout around keeps the first row shown.
func TestHorizontalListChangesDirection(t *testing.T) {
	var dir *core.Signal[core.LayoutDirection]
	ref := &core.Ref{}
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dir = core.NewSignal(cx, core.DirectionLTR)
		return core.View{StyleFunc: func() core.Style { return core.Style{LayoutDirection: dir.Get(), AlignItems: core.AlignStart} }, Children: []core.Node{
			core.List{TestID: "list", Ref: ref, Horizontal: true, EstimatedSize: 50, Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)}, Count: func() int { return 100 }, Row: columns(fixed(50))}}}
	})
	list := a.Find("id:list")
	for _, to := range []int{0, 20} {
		dir.Set(core.DirectionLTR)
		a.Settle()
		ref.ScrollToIndex(to, false)
		a.Settle()
		dir.Set(core.DirectionRTL)
		a.Settle()
		if got := fromRight(t, a, list, to); got != 0 {
			t.Errorf("right to left, row %d is %v from the right", to, got)
		}
		dir.Set(core.DirectionLTR)
		a.Settle()
		if got := fromRight(t, a, list, to); got != 350 {
			t.Errorf("left to right again, row %d is %v from the right, want at the left, 350", to, got)
		}
	}
}

// In its parent's viewport too, the rows shown are those mounted.
func TestHorizontalListRightToLeftInItsParentsViewport(t *testing.T) {
	a := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL, AlignItems: core.AlignStart}, Children: []core.Node{
			core.Scroll{TestID: "page", Horizontal: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)}, Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(300), FlexShrink: core.NoShrink}},
				core.List{TestID: "list", Horizontal: true, Viewport: core.ListViewportParent, EstimatedSize: 50, Count: func() int { return 100 }, Style: core.Style{Height: core.Pt(100), FlexShrink: core.NoShrink}, Row: columns(fixed(50))}}}}}
	})
	page := a.Find("id:page")
	if page.Content.Width != 5300 {
		t.Fatalf("content %v wide, want 5300", page.Content.Width)
	}
	for _, c := range []struct {
		at  core.Points
		row int
	}{{0, 99}, {4900, 0}, {2000, 55}} {
		a.ScrollTo("id:page", core.Point{X: c.at})
		cl, ok := cell(a, c.row)
		if !ok {
			t.Errorf("at %v row %d is not mounted", c.at, c.row)
			continue
		}
		if x := cl.Frame.Origin.X + cl.Parent.Frame.Origin.X; x != core.Points(4950-50*c.row) {
			t.Errorf("row %d is at %v, want %v", c.row, x, 4950-50*c.row)
		}
	}
}

// A press lands on the row under it.
func TestHorizontalListRightToLeftTakesPresses(t *testing.T) {
	var pressed []int
	a, _ := rtlList(t, nil, core.List{Count: func() int { return 100 }, Row: func(_ *core.Scope, r core.ListRow) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(50), Height: core.Pt(100)}, OnPress: func(core.PressEvent) { pressed = append(pressed, r.Index()) }}
	}})
	a.PressAt("id:list", core.Point{X: 390, Y: 50})
	a.PressAt("id:list", core.Point{X: 10, Y: 50})
	if !slices.Equal(pressed, []int{0, 7}) {
		t.Errorf("presses at both ends reached rows %v, want 0 and 7", pressed)
	}
}

// Left and right swap once for what a horizontal scroll view right to left holds, as elsewhere.
func TestHorizontalScrollRightToLeftSwapsSides(t *testing.T) {
	size := func(s core.Style) core.Style {
		s.Width, s.Height, s.FlexShrink = core.Pt(100), core.Pt(20), core.NoShrink
		return s
	}
	a := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL, AlignItems: core.AlignStart}, Children: []core.Node{
			core.Scroll{TestID: "scroll", Horizontal: true, Style: core.Style{Width: core.Pt(300), Height: core.Pt(100)}, Children: []core.Node{
				core.View{Style: size(core.Style{Margin: core.Edges{Left: 10}}), TestID: "margin"},
				core.View{Style: size(core.Style{Margin: core.Edges{Left: 10}, PhysicalEdges: core.PhysicalEdges{Margin: core.SideLeft}}), TestID: "physical"},
				core.View{Style: core.Style{Position: core.Static, Width: core.Pt(400), Height: core.Pt(50), FlexShrink: core.NoShrink}, TestID: "static", Children: []core.Node{
					core.View{Style: size(core.Style{Position: core.Absolute, Left: core.Pt(330)}), TestID: "nested"}}},
				core.View{Style: size(core.Style{Position: core.Absolute, Left: core.Pt(500)}), TestID: "left"},
			}}}}
	})
	content := a.Find("id:scroll").Content.Width
	if content != 620 {
		t.Fatalf("content %v wide, want 620", content)
	}
	for id, want := range map[string]core.Points{
		"margin":   620 - 10 - 100,
		"physical": 620 - 110 - 100,
		"static":   0,
		"nested":   620 - 330 - 100,
		"left":     620 - 500 - 100,
	} {
		if got := a.FindMounted("id:" + id).Frame.Origin.X; got != want {
			t.Errorf("%s at %v, want %v", id, got, want)
		}
	}
}

// Reorders, inserts and removals leave a list right to left showing what one left to right does, mirrored: at its start it shows what comes there, and scrolled it keeps a row that stayed, not one promoted away (#5468).
func TestHorizontalListRightToLeftReordersAsLeftToRight(t *testing.T) {
	type side struct {
		app  *nsgotest.App
		keys *core.Signal[[]int]
	}
	start := func(dir core.LayoutDirection, keys []int) *side {
		s := &side{}
		s.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
			s.keys = core.NewSignalFunc(cx, keys, nil)
			l := core.List{TestID: "list", Horizontal: true, EstimatedSize: 50, Style: core.Style{Width: core.Pt(400), Height: core.Pt(100)},
				Count: func() int { return len(s.keys.Get()) }, Key: func(i int) any { return s.keys.Get()[i] },
				Row: func(_ *core.Scope, r core.ListRow) core.Node {
					key := func() int { return s.keys.Get()[r.Index()] }
					return core.Text{ContentFunc: func() string { return fmt.Sprint("key ", key()) },
						StyleFunc: func() core.Style { return core.Style{Width: core.Pt(40 + core.Points(key()%3)*15)} }}
				}}
			return core.View{Style: core.Style{LayoutDirection: dir, AlignItems: core.AlignStart}, Children: []core.Node{l}}
		})
		return s
	}
	// shows is where each row in the viewport starts, from the side the list starts at.
	shows := func(s *side, rtl bool) map[int]core.Points {
		list, at := s.app.Find("id:list"), map[int]core.Points{}
		for _, k := range s.keys.GetUntracked()[:50] {
			for _, v := range s.app.Query(fmt.Sprintf("text:%q", fmt.Sprint("key ", k))) {
				w := v.Frame.Size.Width
				x := v.Frame.Origin.X
				for p := v.Parent; p != nil && p.ID != list.ID; p = p.Parent {
					x += p.Frame.Origin.X
				}
				x -= list.Offset.X
				if rtl {
					x = 400 - x - w
				}
				if x > -w && x < 400 {
					at[k] = core.Points(math.Round(float64(x)))
				}
			}
		}
		return at
	}
	move := func(keys []int, from, to int) []int {
		k := keys[from]
		return slices.Insert(slices.Delete(slices.Clone(keys), from, from+1), to, k)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, c := range []struct {
		rows     int // more than indexedFullLimit take the sparse reorder
		scrolled core.Points
	}{{60, 0}, {60, 700}, {5000, 0}, {5000, 700}} {
		scrolled, keys := c.scrolled, make([]int, c.rows)
		for i := range keys {
			keys[i] = i
		}
		ltr, rtl := start(core.DirectionLTR, keys), start(core.DirectionRTL, keys)
		scroll := func(by core.Points) {
			ltr.app.ScrollTo("id:list", core.Point{X: by})
			list := rtl.app.Find("id:list")
			rtl.app.ScrollTo("id:list", core.Point{X: list.Content.Width - 400 - by})
		}
		scroll(scrolled)
		now, fresh := keys, 10_000
		for step := range 40 {
			what := ""
			// The rows around the viewport's start, or anywhere.
			at := min(rng.IntN(24), len(now)-2)
			switch rng.IntN(5) {
			case 0:
				what, now = fmt.Sprintf("move %d to 0", at), move(now, at, 0)
			case 1:
				to := rng.IntN(24)
				what, now = fmt.Sprintf("move %d to %d", at, to), move(now, at, min(to, len(now)-1))
			case 2:
				what, now = "prepend", slices.Insert(slices.Clone(now), 0, fresh, fresh+1)
				fresh += 2
			case 3:
				what, now = fmt.Sprintf("insert at %d", at), slices.Insert(slices.Clone(now), at, fresh)
				fresh++
			case 4:
				what, now = fmt.Sprintf("remove %d", at), slices.Delete(slices.Clone(now), at, at+1)
			}
			for _, s := range []*side{ltr, rtl} {
				s.keys.Set(now)
				s.app.Settle()
			}
			want, got := shows(ltr, false), shows(rtl, true)
			if len(want) == 0 || fmt.Sprint(want) != fmt.Sprint(got) {
				t.Fatalf("%d rows scrolled by %v, step %d, %s: right to left shows %v, left to right %v", c.rows, scrolled, step, what, got, want)
			}
		}
	}
}
