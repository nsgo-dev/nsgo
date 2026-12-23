package core

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func boundsClose(a, b Bounds) bool {
	return math.Abs(float64(a.Origin.X-b.Origin.X)) < 1e-6 &&
		math.Abs(float64(a.Origin.Y-b.Origin.Y)) < 1e-6 &&
		math.Abs(float64(a.Size.Width-b.Size.Width)) < 1e-6 &&
		math.Abs(float64(a.Size.Height-b.Size.Height)) < 1e-6
}

func assertAllPageOriginsMatch(t *testing.T, tr *Tree, stage string) {
	t.Helper()
	for _, n := range tr.nodes {
		if n == nil || n.deleted {
			continue
		}
		got := tr.surfaceBounds(n)
		want := tr.surfaceBoundsUncached(n)
		if !boundsClose(got, want) {
			t.Fatalf("%s: node %d surfaceBounds=%v, uncached=%v", stage, n.id, got, want)
		}
	}
}

func TestPageOriginMatchesUncachedAcrossMutations(t *testing.T) {
	var (
		outerScroll = &Ref{}
		innerScroll = &Ref{}
		offsetY     *Signal[Points]
		showOverlay *Signal[bool]
		showModal   *Signal[bool]
		swapOrder   *Signal[bool]
	)
	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		offsetY = NewSignal(cx, Points(10))
		showOverlay = NewSignal(cx, false)
		showModal = NewSignal(cx, false)
		swapOrder = NewSignal(cx, false)
		return View{
			Style: Style{Width: Pt(400), Height: Pt(300)},
			Children: []Node{
				Scroll{
					Ref:   outerScroll,
					Style: Style{Width: Pt(360), Height: Pt(240), Padding: All(8)},
					Children: []Node{
						View{
							StyleFunc: func() Style {
								return Style{Margin: Edges{Top: offsetY.Get()}, Height: Pt(40)}
							},
						},
						Scroll{
							Ref:        innerScroll,
							Horizontal: true,
							Style:      Style{Width: Pt(300), Height: Pt(140)},
							Children: []Node{
								View{
									Style: Style{Width: Pt(600), Height: Pt(120), Direction: Row},
									Children: []Node{
										Show{
											When: func() bool { return !swapOrder.Get() },
											Then: func(*Scope) Node {
												return View{Style: Style{Width: Pt(120), Height: Pt(80)}, Children: []Node{
													Text{Content: "left"},
												}}
											},
											Else: func(*Scope) Node {
												return View{Style: Style{Width: Pt(180), Height: Pt(80)}, Children: []Node{
													Text{Content: "swapped"},
												}}
											},
										},
										View{Style: Style{Width: Pt(200), Height: Pt(80)}, Children: []Node{
											Text{Content: "right"},
										}},
									},
								},
							},
						},
						View{Style: Style{Height: Pt(400)}},
					},
				},
				Show{
					When: showOverlay.Get,
					Then: func(*Scope) Node {
						return Overlay{
							Style:    Style{Position: Absolute, Left: Pt(40), Top: Pt(50), Width: Pt(100), Height: Pt(60)},
							Children: []Node{Text{Content: "overlay"}},
						}
					},
				},
				Show{
					When: showModal.Get,
					Then: func(*Scope) Node {
						return Modal{
							Style:    Style{Width: Pt(200), Height: Pt(100)},
							Children: []Node{Text{Content: "modal"}},
						}
					},
				},
			},
		}
	})

	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "initial")

	// Repeated queries hit the cache without bumping epoch.
	epochBefore := h.tree.pageEpoch
	assertAllPageOriginsMatch(t, h.tree, "cached-repeat")
	if h.tree.pageEpoch != epochBefore {
		t.Fatalf("pageEpoch changed on read-only query: %d -> %d", epochBefore, h.tree.pageEpoch)
	}

	// Programmatic scroll on outer & inner scroll views.
	outerScroll.ScrollTo(Point{Y: 75}, false)
	innerScroll.ScrollTo(Point{X: 90}, false)
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "after-ScrollTo")

	outerScroll.ScrollBy(Point{Y: 25})
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "after-ScrollBy")

	// Platform scroll report (EventScroll).
	h.tree.Dispatch(driver.Event{
		Kind:  driver.EventScroll,
		ID:    outerScroll.n.id,
		Point: Point{X: 0, Y: 40},
		Count: outerScroll.n.scroll.Issued(),
	})
	assertAllPageOriginsMatch(t, h.tree, "after-EventScroll")

	// Frame/layout change via signal.
	offsetY.Set(42)
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "after-layout-change")

	// Swap subtree structure (unmount + mount + node ID reuse).
	swapOrder.Set(true)
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "after-swap")

	// Show hoisted overlay and modal.
	showOverlay.Set(true)
	showModal.Set(true)
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "with-overlay-and-modal")

	// Hide them again and verify node ID reuse doesn't read stale cached origins.
	showOverlay.Set(false)
	showModal.Set(false)
	swapOrder.Set(false)
	_ = h.commit()
	assertAllPageOriginsMatch(t, h.tree, "after-hide-and-reuse")

	// Screen insets event invalidates cached page origins.
	h.tree.Dispatch(driver.Event{
		Kind:   driver.EventScreenInsets,
		Insets: driver.Edges{Top: 24, Bottom: 16},
	})
	assertAllPageOriginsMatch(t, h.tree, "after-EventScreenInsets")
}

func TestPageOriginDeepTreeScaling(t *testing.T) {
	const depth = 40
	const leaves = 200
	var build func(d int) Node
	build = func(d int) Node {
		if d == 0 {
			kids := make([]Node, leaves)
			for i := range leaves {
				kids[i] = View{Style: Style{Width: Pt(10), Height: Pt(4)}}
			}
			return View{Style: Style{Direction: Column}, Children: kids}
		}
		return View{Style: Style{Padding: Edges{Left: 1, Top: 1}}, Children: []Node{build(d - 1)}}
	}
	h := newHost(t, Size{Width: 400, Height: 1200}, func(cx *Scope) Node {
		return build(depth)
	})
	_ = h.commit()

	epoch := h.tree.pageEpoch
	for range 5 {
		assertAllPageOriginsMatch(t, h.tree, "deep-tree")
	}
	if h.tree.pageEpoch != epoch {
		t.Fatalf("pageEpoch changed during cached lookups: %d -> %d", epoch, h.tree.pageEpoch)
	}
}
