package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDynamicRunAgainKeepsItsViews(t *testing.T) {
	var a, b *Signal[int]
	runs := 0
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		a, b = NewSignal(cx, 0), NewSignal(cx, 0)
		return View{Children: []Node{
			View{TestID: "press", Style: Style{Width: Pt(10), Height: Pt(10)}, OnPress: func(PressEvent) { a.Set(a.GetUntracked() + 1); b.Set(1) }},
			Dynamic(func(cx *Scope) Node {
				runs++
				n, _ := a.Get(), b.Get()
				label := Text{TestID: "label", Content: "run"}
				if n%2 == 1 {
					label.Content = "odd"
				}
				return View{Children: []Node{
					label,
					Scroll{TestID: "scroll", ContentOffset: Point{Y: 10}, Style: Style{Height: Pt(50)}, Children: []Node{
						View{Style: Style{Height: Pt(500)}},
					}},
				}}
			}),
		}}
	})
	defer h.root.Dispose()
	h.commit()
	scroll, label := h.find("scroll"), h.find("label")
	scrollID, labelID := scroll.id, label.id
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: scrollID, Point: Point{Y: 120}, Count: 1}) // after the ContentOffset sent
	h.commit()

	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("press").id})
	batch := h.commit()
	if runs != 2 {
		t.Fatalf("the press ran the region %d times, want once more", runs-1)
	}
	now := h.find("scroll")
	if now == scroll || now.id != scrollID || h.find("label").id != labelID {
		t.Fatalf("ids: scroll %d -> %d, label %d -> %d", scrollID, now.id, labelID, h.find("label").id)
	}
	if now.scroll.Offset.Y != 120 {
		t.Fatalf("scroll offset %v, want 120", now.scroll.Offset)
	}
	k := kinds(batch)
	if k[driver.ItemCreate] != 0 || k[driver.ItemDelete] != 0 || k[driver.ItemRemove] != 0 || k[driver.ItemInsert] != 0 || k[driver.ItemScrollTo] != 0 {
		t.Fatalf("a run that changed a text made or moved views: %v", k)
	}
	if k[driver.ItemText] == 0 {
		t.Fatalf("the changed text was not sent: %v", k)
	}
	// The old nodes went: their bindings no longer run.
	if len(h.errs) != 0 {
		t.Fatalf("errors %v", h.errs)
	}
}

func TestDynamicHandsViewsOnByKindAndTestID(t *testing.T) {
	var step *Signal[int]
	h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
		step = NewSignal(cx, 0)
		return View{Children: []Node{Dynamic(func(cx *Scope) Node {
			switch step.Get() {
			case 0:
				return Group{Text{TestID: "a", Content: "a"}, Scroll{TestID: "s"}, View{TestID: "v"}}
			case 1:
				// Reordered: each keeps its view by TestID.
				return Group{View{TestID: "v"}, Scroll{TestID: "s"}, Text{TestID: "a", Content: "a"}}
			default:
				// A new kind in a TestID's place gets a view of its own.
				return Group{Text{TestID: "v", Content: "v"}, Input{TestID: "s"}}
			}
		})}}
	})
	defer h.root.Dispose()
	h.commit()
	ids := map[string]NodeID{"a": h.find("a").id, "s": h.find("s").id, "v": h.find("v").id}
	step.Set(1)
	b := h.commit()
	for id, was := range ids {
		if got := h.find(id).id; got != was {
			t.Fatalf("%s: id %d -> %d", id, was, got)
		}
	}
	if k := kinds(b); k[driver.ItemCreate] != 0 || k[driver.ItemDelete] != 0 {
		t.Fatalf("reordering made views: %v", k)
	}
	step.Set(2)
	b = h.commit()
	if h.find("v").id == ids["v"] || h.find("s").id == ids["s"] {
		t.Fatal("a view of another kind took a view")
	}
	if k := kinds(b); k[driver.ItemDelete] != 3 || k[driver.ItemCreate] != 2 {
		t.Fatalf("batch %v", k)
	}
}

func TestDynamicKeptViewReportsItsLayout(t *testing.T) {
	var run *Signal[int]
	var heard []Bounds
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		run = NewSignal(cx, 0)
		return View{Children: []Node{Dynamic(func(cx *Scope) Node {
			run.Get()
			return View{TestID: "v", Style: Style{Width: Pt(40), Height: Pt(20)}, OnLayout: func(b Bounds) { heard = append(heard, b) }}
		})}}
	})
	defer h.root.Dispose()
	h.commit()
	id := h.find("v").id
	run.Set(1)
	h.commit()
	if h.find("v").id != id || len(heard) != 2 || heard[1].Size != (Size{Width: 40, Height: 20}) {
		t.Fatalf("the kept view's OnLayout heard %v", heard)
	}
}
