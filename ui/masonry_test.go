package ui

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMasonryColumns fits as many columns as are at least the minimum
// wide, one at least.
func TestMasonryColumns(t *testing.T) {
	for _, c := range []struct {
		width core.Points
		want  int
	}{{0, 1}, {200, 1}, {531, 1}, {532, 2}, {800, 2}, {804, 3}} {
		if got := masonryColumns(c.width, 260, 12); got != c.want {
			t.Errorf("masonryColumns(%v) = %d, want %d", c.width, got, c.want)
		}
	}
}

// TestMasonryPlaces puts each card at the foot of the shortest column,
// the leftmost of those as short.
func TestMasonryPlaces(t *testing.T) {
	column, top, height := masonry([]core.Points{100, 50, 50, 30, 10}, 2, 10)
	if want := []int{0, 1, 1, 0, 1}; !slices.Equal(column, want) {
		t.Fatalf("columns %v, want %v", column, want)
	}
	if want := []core.Points{0, 0, 60, 110, 120}; !slices.Equal(top, want) {
		t.Fatalf("tops %v, want %v", top, want)
	}
	if height != 140 {
		t.Fatalf("height %v, want 140", height)
	}
}

// masonryCard is a card of a test's masonry, its height its ID's.
type masonryCard struct {
	id     string
	height core.Points
}

// TestMasonry places cards by their measured heights, splits the width
// into columns as it changes, and keeps each card by its key as the cards
// reorder.
func TestMasonry(t *testing.T) {
	var cards *core.Signal[[]masonryCard]
	var width *core.Signal[core.Points]
	built := map[string]int{}
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		cards = core.NewSignalFunc(cx, []masonryCard{{"a", 100}, {"b", 40}, {"c", 40}, {"d", 30}}, slices.Equal)
		width = core.NewSignal(cx, core.Points(486))
		return core.View{StyleFunc: func() core.Style { return core.Style{Width: core.Pt(width.Get()), Height: core.Pt(400)} }, Children: []core.Node{
			Masonry{TestID: "wall", MinColumnWidth: 150, Gap: 10, Padding: core.All(8),
				Count: func() int { return len(cards.Get()) },
				Key:   func(i int) any { return cards.Get()[i].id },
				Item: func(cx *core.Scope, index func() int) core.Node {
					c := core.Untracked(cx, func() masonryCard { return cards.Get()[index()] })
					built[c.id]++
					return core.View{TestID: c.id, Style: core.Style{Height: core.Pt(c.height)}}
				}},
		}}
	})
	frame := func(id string) (x, y, w driver.Points) {
		v := app.Find(id)
		cell := app.Find("wall").Children[0]
		for _, c := range cell.Children {
			if slices.Contains(views(c), v) {
				return c.Frame.Origin.X, c.Frame.Origin.Y, c.Frame.Size.Width
			}
		}
		t.Fatalf("no card holds %s", id)
		return
	}
	check := func(id string, x, y, w driver.Points) {
		t.Helper()
		if gx, gy, gw := frame(id); gx != x || gy != y || gw != w {
			t.Fatalf("%s at (%v, %v) %v wide, want (%v, %v) %v wide", id, gx, gy, gw, x, y, w)
		}
	}
	// 486 wide less 16 of padding: three columns of 150 and two gaps.
	check("a", 8, 8, 150)
	check("b", 8+160, 8, 150)
	check("c", 8+320, 8, 150)
	check("d", 8+160, 8+50, 150)

	width.Set(340)
	app.Settle()
	// 324 inside: two columns of 157.
	check("a", 8, 8, 157)
	check("b", 8+167, 8, 157)
	check("c", 8+167, 8+50, 157)
	check("d", 8+167, 8+100, 157)

	cards.Set([]masonryCard{{"d", 30}, {"c", 40}, {"b", 40}, {"a", 100}})
	app.Settle()
	check("d", 8, 8, 157)
	check("c", 8+167, 8, 157)
	check("b", 8, 8+40, 157)
	check("a", 8+167, 8+50, 157)
	for _, id := range []string{"a", "b", "c", "d"} {
		if built[id] != 1 {
			t.Fatalf("%s was built %d times, want once", id, built[id])
		}
	}
	if got := app.Find("wall").Children[0].Frame.Size.Height; got != 8+150+8 {
		t.Fatalf("the cards scroll %v tall, want the tallest column and the padding", got)
	}
}

// TestMasonryHeightChangeAndChildState verifies a card changing height lays
// out cards below it again and stateful child views survive column-count
// changes without remounting.
func TestMasonryHeightChangeAndChildState(t *testing.T) {
	var width *core.Signal[core.Points]
	var tallA *core.Signal[core.Points]
	ids := []string{"a", "b", "c"}
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		width = core.NewSignal(cx, core.Points(340))
		tallA = core.NewSignal(cx, core.Points(40))
		return core.View{
			StyleFunc: func() core.Style { return core.Style{Width: core.Pt(width.Get()), Height: core.Pt(400)} },
			Children: []core.Node{
				Masonry{
					TestID: "wall", MinColumnWidth: 150, Gap: 10, Padding: core.All(8),
					Count: func() int { return len(ids) },
					Key:   func(i int) any { return ids[i] },
					Item: func(cx *core.Scope, index func() int) core.Node {
						id := ids[core.Untracked(cx, index)]
						clicks := core.NewSignal(cx, 0)
						h := func() core.Points {
							if id == "a" {
								return tallA.Get()
							}
							return 80
						}
						return core.View{
							TestID:  id,
							OnPress: func(core.PressEvent) { clicks.Update(func(n int) int { return n + 1 }) },
							StyleFunc: func() core.Style {
								return core.Style{Height: core.Pt(h())}
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return id + ":" + string(rune('0'+clicks.Get())) },
									Style:       core.Style{FontSize: 12}.WithColor(core.ColorText),
								},
							},
						}
					},
				},
			},
		}
	})
	cardOriginY := func(id string) driver.Points {
		v := app.Find(id)
		cell := app.Find("wall").Children[0]
		for _, c := range cell.Children {
			if slices.Contains(views(c), v) {
				return c.Frame.Origin.Y
			}
		}
		t.Fatalf("no card holds %s", id)
		return 0
	}
	// Mutate stateful child view inside card "a".
	app.Press("a")
	app.Find("text:a:1")
	viewIDA := app.Find("a").ID
	// 2 columns: a (40) in col 0, b (80) in col 1, c (80) under a at y = 8 + 40 + 10 = 58.
	if got := cardOriginY("c"); got != 58 {
		t.Fatalf("c top = %v, want 58", got)
	}
	// Grow card "a" from 40 to 120: c moves to col 1 (height 80 < 120) at y = 8 + 80 + 10 = 98.
	app.Post(func() { tallA.Set(120) })
	app.Settle()
	if got := cardOriginY("c"); got != 98 {
		t.Fatalf("c top after a grew = %v, want 98", got)
	}
	// Change column count from 2 -> 1 -> 3: card "a" keeps its ViewID and click state.
	app.Post(func() { width.Set(200) })
	app.Settle()
	app.Post(func() { width.Set(486) })
	app.Settle()
	if app.Find("a").ID != viewIDA {
		t.Fatal("card a remounted across column-count changes")
	}
	app.Find("text:a:1")
}
