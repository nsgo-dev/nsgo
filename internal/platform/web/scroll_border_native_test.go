//go:build js && wasm && nsgotest

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// A scroll view's border is no content: what fits leaves nothing to scroll, and what does not scrolls until its last pixel lies against the border.
func TestScrollRangeLeavesOutTheBorder(t *testing.T) {
	even, uneven := core.Style{BorderWidth: 5}, core.Style{Borders: core.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}}
	scroll := func(horizontal bool, style core.Style, inset core.Edges, w, h core.Points) core.Node {
		style.Width, style.Height = core.Pt(200), core.Pt(100)
		return core.Scroll{TestID: "scroll", Horizontal: horizontal, Style: style, Behavior: core.ScrollBehavior{ContentInset: inset},
			Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(w), Height: core.Pt(h)}}}}
	}
	list := func(rows int) core.Node {
		return core.List{TestID: "scroll", Count: func() int { return rows }, EstimatedSize: 20, StickyHeaderIndices: []int{0},
			Style: core.Style{Width: core.Pt(200), Height: core.Pt(100), BorderWidth: 5},
			Row:   func(*core.Scope, core.ListRow) core.Node { return core.View{Style: core.Style{Height: core.Pt(20)}} }}
	}
	for _, tc := range []struct {
		name          string
		view          core.Node
		across, along int
	}{
		{"fits", scroll(false, even, core.Edges{}, 20, 20), 0, 0},
		{"fits across", scroll(true, even, core.Edges{}, 20, 20), 0, 0},
		{"fits uneven borders", scroll(false, uneven, core.Edges{}, 20, 20), 0, 0},
		{"fits uneven borders across", scroll(true, uneven, core.Edges{}, 20, 20), 0, 0},
		{"overflows", scroll(false, even, core.Edges{}, 20, 180), 0, 90},
		{"overflows across", scroll(true, even, core.Edges{}, 400, 20), 210, 0},
		{"overflows uneven borders", scroll(false, uneven, core.Edges{}, 20, 180), 0, 84},
		{"overflows with padding", scroll(false, core.Style{BorderWidth: 5, Padding: core.All(8)}, core.Edges{}, 20, 180), 0, 106},
		{"overflows with an inset", scroll(false, even, core.Edges{Top: 10, Bottom: 20}, 20, 180), 0, 120},
		{"list with a sticky header fits", list(2), 0, 0},
		{"list with a sticky header overflows", list(20), 0, 310},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, mount := mountTestSurface(t, func(*core.Scope) core.Node { return core.View{Children: []core.Node{tc.view}} })
			s.engine.Sync()
			el := mount.Call("querySelector", "[data-testid=scroll]")
			across, along := el.Get("scrollWidth").Int()-el.Get("clientWidth").Int(), el.Get("scrollHeight").Int()-el.Get("clientHeight").Int()
			if across != tc.across || along != tc.along {
				t.Errorf("scrolls %d across and %d down, want %d and %d", across, along, tc.across, tc.along)
			}
		})
	}
}

// The end of a bordered scroll view's content shows whole, not faded, once scrolled to.
func TestFadingEdgeEndsAtTheBorder(t *testing.T) {
	s, mount := mountTestSurface(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{core.Scroll{TestID: "scroll", Behavior: core.ScrollBehavior{FadingEdge: core.FadingEdge{End: 20}},
			Style:    core.Style{Width: core.Pt(200), Height: core.Pt(100), BorderWidth: 5},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(300)}}}}}}
	})
	s.engine.Sync()
	v := s.viewOf(mount.Call("querySelector", "[data-testid=scroll]"))
	v.updateFadingEdge()
	if !v.sc.fadeActive {
		t.Fatal("the end does not fade with content past it")
	}
	v.el.Set("scrollTop", 1000)
	v.updateFadingEdge()
	if v.sc.fadeActive {
		t.Errorf("the end still fades at %v, where the content ends", v.offset().Y)
	}
}

// The first swipe on a bordered scroll view with nothing to scroll moves the scroll view around it.
func TestBorderedScrollPassesTheSwipeOn(t *testing.T) {
	if js.Global().Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host: run with nsgo test -target web")
	}
	s, mount := mountTestSurface(t, func(*core.Scope) core.Node {
		return core.Scroll{TestID: "out", Style: core.Style{Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{TestID: "in", Style: core.Style{BorderWidth: 1}, Children: []core.Node{
				core.View{Style: core.Style{Height: core.Pt(600)}},
			}},
		}}
	})
	s.engine.Sync()
	out := mount.Call("querySelector", "[data-testid=out]")
	at := out.Call("getBoundingClientRect")
	x, y := at.Get("left").Float()+100, at.Get("top").Float()+180
	if err := new(testSurface).do(map[string]any{"op": "touchDrag", "path": []map[string]any{{"x": x, "y": y}, {"x": x, "y": y - 120}}}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(2 * time.Second); out.Get("scrollTop").Float() == 0; time.Sleep(15 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the first swipe left the outer scroll view still and the inner one at %v", mount.Call("querySelector", "[data-testid=in]").Get("scrollTop").Float())
		}
	}
}
