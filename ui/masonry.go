package ui

import (
	"cmp"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// masonryColumnWidth is a Masonry's MinColumnWidth when it gives none.
const masonryColumnWidth core.Points = 240

// Masonry lays cards of different heights out in columns that share its
// width, as a wall of cards does, and scrolls them up and down only. As
// many columns as fit at least MinColumnWidth wide, Gap apart, share the
// width equally, one at least; each card in turn goes at the foot of the
// column shortest so far, the leftmost of those as short, by the height
// it measures. The columns follow as the width or a card's height
// changes, and a card whose key stays is kept, moving to its new place.
//
// It builds every card, as a column of them would: give a long list of
// rows of one height to List instead.
type Masonry struct {
	// MinColumnWidth is the narrowest a column gets, 240 when 0.
	MinColumnWidth core.Points
	// Gap separates the columns, and the cards in each.
	Gap core.Points
	// Count is how many cards there are. Key names card i, keeping it
	// while the key stays, as core.Each does; nil keys the cards by
	// their places. Item builds a card, index following it as it moves.
	Count func() int
	Key   func(i int) any
	Item  func(cx *core.Scope, index func() int) core.Node
	// Padding insets the cards from the edges of what scrolls, so the
	// scroll bar keeps to the masonry's edge.
	Padding core.Edges
	Ref     *core.Ref
	TestID  string
	Style   core.Style
}

// masonryPlace is where a card goes: its column's left edge and width,
// and its top.
type masonryPlace struct{ left, top, width core.Points }

// masonryLayout is where each card goes, by key, and how tall the
// tallest column is.
type masonryLayout struct {
	at     map[any]masonryPlace
	height core.Points
}

// masonryColumns is how many columns at least min wide, gap apart, fit in
// width: one at least.
func masonryColumns(width, min, gap core.Points) int {
	if min+gap <= 0 {
		return 1
	}
	return max(1, int((width+gap)/(min+gap)))
}

// masonry places cards of the heights given in cols columns, gap apart,
// each at the foot of the column shortest so far, the leftmost of those
// as short. It returns each card's column and top, and the tallest
// column's height.
func masonry(heights []core.Points, cols int, gap core.Points) (column []int, top []core.Points, height core.Points) {
	cols = max(cols, 1)
	tall := make([]core.Points, cols)
	filled := make([]bool, cols)
	column, top = make([]int, len(heights)), make([]core.Points, len(heights))
	for i, h := range heights {
		c := 0
		for j := range tall {
			if tall[j] < tall[c] {
				c = j
			}
		}
		if filled[c] {
			tall[c] += gap
		}
		column[i], top[i] = c, tall[c]
		tall[c] += h
		filled[c] = true
	}
	return column, top, slices.Max(append(tall, 0))
}

// Render implements core.Node.
func (m Masonry) Render(cx *core.Scope) core.Node {
	minWidth, gap, pad := cmp.Or(m.MinColumnWidth, masonryColumnWidth), m.Gap, m.Padding
	// width is what the cards share, inside the padding; heights are the
	// cards' measured heights by key, and measured changes as one does.
	width := core.NewSignal(cx, core.Points(0))
	heights := map[any]core.Points{}
	measured := core.NewSignal(cx, 0)
	keys := core.NewMemoFunc(cx, func() []any {
		n := 0
		if m.Count != nil {
			n = m.Count()
		}
		out := make([]any, n)
		for i := range out {
			if m.Key == nil {
				out[i] = i
			} else {
				out[i] = m.Key(i)
			}
		}
		return out
	}, slices.Equal)
	layout := core.NewMemoFunc(cx, func() masonryLayout {
		measured.Get()
		list, w := keys.Get(), width.Get()
		cols := masonryColumns(w, minWidth, gap)
		colWidth := max(0, (w-gap*core.Points(cols-1))/core.Points(cols))
		hs := make([]core.Points, len(list))
		for i, k := range list {
			hs[i] = heights[k]
		}
		column, top, height := masonry(hs, cols, gap)
		at := make(map[any]masonryPlace, len(list))
		for i, k := range list {
			at[k] = masonryPlace{left: core.Points(column[i]) * (colWidth + gap), top: top[i], width: colWidth}
		}
		return masonryLayout{at: at, height: height}
	}, func(a, b masonryLayout) bool { return a.height == b.height && maps.Equal(a.at, b.at) })
	cards := core.Each(keys.Get, func(k any) any { return k }, func(cx *core.Scope, item func() any, index func() int) core.Node {
		k := core.Untracked(cx, item)
		cx.Cleanup(func() { delete(heights, k) })
		return core.View{
			Style: core.Style{Position: core.Absolute},
			StyleFunc: func() core.Style {
				p := layout.Get().at[k]
				return core.Style{Left: core.Pt(pad.Left + p.left), Top: core.Pt(pad.Top + p.top), Width: core.Pt(p.width)}
			},
			OnLayout: func(b core.Bounds) {
				if h, ok := heights[k]; !ok || h != b.Size.Height {
					heights[k] = b.Size.Height
					measured.Update(func(n int) int { return n + 1 })
				}
			},
			Children: []core.Node{m.Item(cx, index)}}
	})
	return core.Scroll{Ref: m.Ref, TestID: m.TestID, Style: FillRest.Merge(m.Style), Children: []core.Node{core.View{
		OnLayout: func(b core.Bounds) { width.Set(max(0, b.Size.Width-pad.Left-pad.Right)) },
		StyleFunc: func() core.Style {
			return core.Style{Height: core.Pt(pad.Top + layout.Get().height + pad.Bottom)}
		},
		Children: []core.Node{cards}}}}
}
