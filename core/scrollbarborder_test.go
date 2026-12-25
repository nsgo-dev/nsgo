package core

import "testing"

// A bar of the app's lies inside its scroll view's borders, as a browser's does, so it adds nothing to the content: content that fits leaves nothing to scroll, and content that does not reaches as far as it does without the bar.
func TestScrollbarHostLiesInsideBorders(t *testing.T) {
	even := func(w Points) Style { return Style{Width: Pt(200), Height: Pt(100), BorderWidth: w} }
	least := func(w Points) Style { return Style{Width: Pt(200), MinHeight: Pt(292), BorderWidth: w} }
	uneven := Style{Width: Pt(200), Height: Pt(100), Borders: Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}}
	padded := Style{Width: Pt(200), Height: Pt(100), BorderWidth: 5, Padding: All(8)}
	small, large := Style{Width: Pt(20), Height: Pt(20)}, Style{Width: Pt(400), Height: Pt(400)}
	for _, tc := range []struct {
		name         string
		style, child Style
		horizontal   bool
		inset        Edges
		content      Size
		host         Bounds
	}{
		{"no border", even(0), small, false, Edges{}, Size{Width: 200, Height: 100}, Bounds{Size: Size{Width: 200, Height: 100}}},
		{"fits", even(5), small, false, Edges{}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 5, Y: 5}, Size: Size{Width: 190, Height: 90}}},
		{"fits across", even(5), small, true, Edges{}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 5, Y: 5}, Size: Size{Width: 190, Height: 90}}},
		{"least height", least(1), small, false, Edges{}, Size{Width: 200, Height: 292}, Bounds{Origin: Point{X: 1, Y: 1}, Size: Size{Width: 198, Height: 290}}},
		{"grown past the least height", least(1), large, false, Edges{}, Size{Width: 200, Height: 402}, Bounds{Origin: Point{X: 1, Y: 1}, Size: Size{Width: 198, Height: 400}}},
		{"overflows", even(5), large, false, Edges{}, Size{Width: 200, Height: 410}, Bounds{Origin: Point{X: 5, Y: 5}, Size: Size{Width: 190, Height: 90}}},
		{"overflows across", even(5), large, true, Edges{}, Size{Width: 410, Height: 100}, Bounds{Origin: Point{X: 5, Y: 5}, Size: Size{Width: 190, Height: 90}}},
		{"uneven borders", uneven, small, false, Edges{}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 4, Y: 1}, Size: Size{Width: 194, Height: 96}}},
		{"uneven borders across", uneven, small, true, Edges{}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 4, Y: 1}, Size: Size{Width: 194, Height: 96}}},
		{"padding", padded, small, false, Edges{}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 5, Y: 5}, Size: Size{Width: 190, Height: 90}}},
		{"scroll bar inset", even(5), small, false, Edges{Top: 10, Bottom: 20}, Size{Width: 200, Height: 100}, Bounds{Origin: Point{X: 5, Y: 15}, Size: Size{Width: 190, Height: 60}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHost(t, Size{Width: 300, Height: 600}, func(cx *Scope) Node {
				cx.SetScrollbars(fillTestBar{})
				return View{Style: Style{Width: Pt(300), Height: Pt(600), AlignItems: AlignStart}, Children: []Node{
					Scroll{TestID: "scroll", Horizontal: tc.horizontal, Style: tc.style, Behavior: ScrollBehavior{ScrollbarInset: tc.inset},
						Children: []Node{View{Style: tc.child}}},
				}}
			})
			h.commit()
			h.commit()
			sc := h.find("scroll")
			if got := sc.scroll.content; got != tc.content {
				t.Errorf("content = %+v in a view of %+v, want %+v", got, sc.frame.Size, tc.content)
			}
			if got := sc.scroll.barHost.frame; got != tc.host {
				t.Errorf("bar host frame = %+v, want %+v", got, tc.host)
			}
		})
	}
}

// A list's bar adds nothing to its content either.
func TestListScrollbarHostLiesInsideBorders(t *testing.T) {
	h := newHost(t, Size{Width: 300, Height: 600}, func(cx *Scope) Node {
		return View{Style: Style{Width: Pt(300), Height: Pt(600), AlignItems: AlignStart}, Children: []Node{
			List{TestID: "list", Count: func() int { return 2 }, Bar: fillTestBar{}, Style: Style{Width: Pt(200), Height: Pt(100), BorderWidth: 5},
				Row: func(*Scope, ListRow) Node { return View{Style: Style{Height: Pt(20)}} }},
		}}
	})
	h.commit()
	h.commit()
	if got, want := h.find("list").scroll.content, (Size{Width: 200, Height: 100}); got != want {
		t.Errorf("content = %+v, want %+v", got, want)
	}
}

// The bar follows a scroll view that gains a border or shrinks, leaving nothing of its old size to scroll to.
func TestScrollbarHostFollowsItsScrollView(t *testing.T) {
	type box struct{ width, height, border Points }
	var size *Signal[box]
	h := newHost(t, Size{Width: 300, Height: 600}, func(cx *Scope) Node {
		size = NewSignal(cx, box{width: 200, height: 200})
		return View{Style: Style{Width: Pt(300), Height: Pt(600), AlignItems: AlignStart}, Children: []Node{
			Scroll{TestID: "scroll", Bar: fillTestBar{}, Children: []Node{View{Style: Style{Height: Pt(20)}}},
				StyleFunc: func() Style {
					b := size.Get()
					return Style{Width: Pt(b.width), Height: Pt(b.height), BorderWidth: b.border}
				}},
		}}
	})
	h.commit()
	h.commit()
	sc := h.find("scroll")
	for _, b := range []box{{200, 200, 5}, {120, 100, 5}} {
		size.Set(b)
		h.commit()
		if got := sc.scroll.content; got != sc.frame.Size {
			t.Errorf("content = %+v, want the view's %+v", got, sc.frame.Size)
		}
	}
}
