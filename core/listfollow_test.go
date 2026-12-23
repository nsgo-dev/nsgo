package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func listScrollItems(b *driver.MountBatch, id NodeID) []driver.MountItem {
	var out []driver.MountItem
	for _, it := range b.Items {
		if it.ID == id && (it.Kind == driver.ItemScrollTo || it.Kind == driver.ItemScrollBy) {
			out = append(out, it)
		}
	}
	return out
}

// A non-inverted list with AnimateFollowEnd follows small increments
// immediately, animates jumps >= 25% of the viewport (even when a newly
// appended row starts at a smaller EstimatedSize and measures >= 25% in the
// same commit), retargets mid-animation growth without queuing, and cancels on
// drag or backward scroll.
func TestListAnimateFollowEndMidAnimationRetargetAndCancel(t *testing.T) {
	const viewport Points = 600
	easeOut := func(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

	type rowItem struct {
		id     int
		height Points
	}
	makeItems := func(n int, h Points) []rowItem {
		out := make([]rowItem, n)
		for i := range out {
			out[i] = rowItem{id: i + 1, height: h}
		}
		return out
	}

	var items *Signal[[]rowItem]
	h := newHost(t, Size{Width: 400, Height: viewport}, func(cx *Scope) Node {
		items = NewSignalFunc(cx, makeItems(20, 50), nil)
		return List{
			TestID:                         "list",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return len(items.Get()) },
			Key:                            func(i int) any { return items.Get()[i].id },
			Row: func(cx *Scope, r ListRow) Node {
				return View{StyleFunc: func() Style {
					return Style{Height: Pt(items.Get()[r.Index()].height)}
				}}
			},
		}
	})
	b0 := h.commit()
	list := h.find("list")

	// Event mask includes EventScrollDragStart and EventScrollEnd when AnimateFollowEnd is active.
	var mask driver.EventMask
	for _, it := range b0.Items {
		if it.Kind == driver.ItemEvents && it.ID == list.id {
			mask = it.Events
		}
	}
	if !mask.Has(driver.EventScrollDragStart) || !mask.Has(driver.EventScrollEnd) {
		t.Fatalf("event mask = %v, want EventScrollDragStart and EventScrollEnd", mask)
	}

	p := animatedScroller{frames: 10, curve: easeOut}
	// Move platform to bottom (20*50 - 600 = 400).
	p.offset = 400
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 400}, Count: p.applied})
	h.commit()

	// 1. Small 20pt growth of last row follows immediately with ItemScrollBy.
	cur := slices.Clone(items.GetUntracked())
	cur[19].height += 20
	items.Set(cur)
	b := h.commit()
	cmds := listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollBy || cmds[0].Point.Y != 20 || cmds[0].Animated {
		t.Fatalf("20pt line commands = %+v, want single immediate ItemScrollBy Y=20", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	h.commit()
	if p.offset != 420 {
		t.Fatalf("offset after 20pt line = %v, want 420", p.offset)
	}

	// 2. Newly appended 150pt row (exact 25% boundary, EstimatedSize 50pt < 150pt)
	// animates as ONE ItemScrollTo without a split ItemScrollBy.
	cur = slices.Clone(items.GetUntracked())
	cur = append(cur, rowItem{id: 21, height: 150})
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || !cmds[0].Animated || cmds[0].Point.Y != 570 {
		t.Fatalf("150pt appended row commands = %+v, want single animated ItemScrollTo Y=570", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	// Step 3 frames into the ease (mid-animation).
	for range 3 {
		p.step(h, list.id)
		h.commit()
	}
	if !p.gliding || p.offset <= 420 || p.offset >= 570 {
		t.Fatalf("mid-animation state: gliding=%v offset=%v, want gliding between 420 and 570", p.gliding, p.offset)
	}
	midBefore := p.offset

	// 3. More text (+20pt, then +30pt) arrives mid-animation: retargets destination
	// to latest end smoothly without queuing or snapping back.
	cur = slices.Clone(items.GetUntracked())
	cur[20].height += 20
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || !cmds[0].Animated || cmds[0].Point.Y != 590 {
		t.Fatalf("mid-animation +20pt commands = %+v, want animated ItemScrollTo Y=590", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	p.step(h, list.id)
	h.commit()
	if p.offset <= midBefore {
		t.Fatalf("retarget moved backward from %v to %v", midBefore, p.offset)
	}

	cur = slices.Clone(items.GetUntracked())
	cur[20].height += 30
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || !cmds[0].Animated || cmds[0].Point.Y != 620 {
		t.Fatalf("mid-animation +30pt commands = %+v, want animated ItemScrollTo Y=620", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))

	// Finish the ease to 620 and verify monotonic arrival and clean landing.
	prev := p.offset
	for p.gliding {
		p.step(h, list.id)
		if p.offset < prev {
			t.Fatalf("offset went backward during ease: %v -> %v", prev, p.offset)
		}
		prev = p.offset
		if extra := listScrollItems(h.commit(), list.id); len(extra) != 0 {
			t.Fatalf("unexpected extra scroll commands while gliding: %+v", extra)
		}
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollEnd, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	h.commit()
	if p.offset != 620 || list.list.st.followAnim {
		t.Fatalf("at rest: offset=%v followAnim=%v, want 620, false", p.offset, list.list.st.followAnim)
	}

	// 4. After landing, a 20pt append follows immediately again.
	cur = slices.Clone(items.GetUntracked())
	cur[20].height += 20
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollBy || cmds[0].Point.Y != 20 {
		t.Fatalf("post-landing 20pt commands = %+v, want immediate ItemScrollBy Y=20", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	h.commit()

	// 5. Large 240pt chart starts animating; user drags away mid-animation.
	cur = slices.Clone(items.GetUntracked())
	cur = append(cur, rowItem{id: 22, height: 240})
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || !cmds[0].Animated || cmds[0].Point.Y != 880 {
		t.Fatalf("240pt chart commands = %+v, want animated ItemScrollTo Y=880", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	for range 2 {
		p.step(h, list.id)
		h.commit()
	}

	// Drag starts and user drags away from the end.
	p.gliding = false
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollDragStart, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	if list.list.st.followAnim {
		t.Fatal("EventScrollDragStart did not cancel followAnim immediately")
	}
	p.offset -= 100
	draggedTo := p.offset
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: draggedTo}, Count: p.applied})
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollDragEnd, ID: list.id, Point: Point{Y: draggedTo}, Count: p.applied})
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollEnd, ID: list.id, Point: Point{Y: draggedTo}, Count: p.applied})
	h.commit()

	// Further small and large appends leave the reading position untouched.
	for _, dh := range []Points{20, 240} {
		cur = slices.Clone(items.GetUntracked())
		cur[len(cur)-1].height += dh
		items.Set(cur)
		b = h.commit()
		if cmds := listScrollItems(b, list.id); len(cmds) != 0 {
			t.Fatalf("after drag away, +%v emitted scroll commands %+v, want none", dh, cmds)
		}
		if list.list.st.offset != draggedTo {
			t.Fatalf("reading position drifted from %v to %v", draggedTo, list.list.st.offset)
		}
	}

	// 6. User scrolls back within the 20pt follow threshold -> following resumes.
	end := max(list.scroll.content.Height-viewport, 0)
	p.offset = end - 10
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollEnd, ID: list.id, Point: Point{Y: p.offset}, Count: p.applied})
	h.commit()

	cur = slices.Clone(items.GetUntracked())
	cur = append(cur, rowItem{id: 23, height: 240})
	items.Set(cur)
	b = h.commit()
	cmds = listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || !cmds[0].Animated || cmds[0].Point.Y != end+240 {
		t.Fatalf("after returning to threshold, 240pt commands = %+v, want animated ItemScrollTo Y=%v", cmds, end+240)
	}
}

// Prepending older rows mid-animation shifts both the visible anchor
// (ItemScrollBy) and the animated destination (ItemScrollTo) in order;
// a simultaneous prepend + large append does the same.
func TestListAnimateFollowEndPrependMidAnimationAndCombined(t *testing.T) {
	const viewport Points = 600
	type rowItem struct {
		id     int
		height Points
	}
	makeItems := func(startID, n int, h Points) []rowItem {
		out := make([]rowItem, n)
		for i := range out {
			out[i] = rowItem{id: startID + i, height: h}
		}
		return out
	}

	var items *Signal[[]rowItem]
	h := newHost(t, Size{Width: 400, Height: viewport}, func(cx *Scope) Node {
		items = NewSignalFunc(cx, makeItems(100, 20, 50), nil)
		return List{
			TestID:                         "list",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return len(items.Get()) },
			Key:                            func(i int) any { return items.Get()[i].id },
			Row: func(cx *Scope, r ListRow) Node {
				return View{StyleFunc: func() Style {
					return Style{Height: Pt(items.Get()[r.Index()].height)}
				}}
			},
		}
	})
	h.commit()
	list := h.find("list")

	// Start at bottom (400).
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 400}, Count: 0})
	h.commit()

	// Simultaneous prepend of 4 older rows (200pt) + append of 240pt chart.
	cur := slices.Clone(items.GetUntracked())
	next := slices.Concat(makeItems(1, 4, 50), cur, []rowItem{{id: 200, height: 240}})
	items.Set(next)
	b := h.commit()
	cmds := listScrollItems(b, list.id)
	if len(cmds) != 2 ||
		cmds[0].Kind != driver.ItemScrollBy || cmds[0].Point.Y != 200 ||
		cmds[1].Kind != driver.ItemScrollTo || !cmds[1].Animated || cmds[1].Point.Y != 840 {
		t.Fatalf("prepend+append commands = %+v, want [ItemScrollBy(200), ItemScrollTo(840, animated)]", cmds)
	}
	if list.list.st.offset != 600 {
		t.Fatalf("st.offset after prepend+append = %v, want 600 (400 + 200 prepend anchor)", list.list.st.offset)
	}
}

// Stopping an animated follow-end jump early (EventScrollEnd while not at
// target) cancels followAnim without requiring EventScrollDragStart.
func TestListAnimateFollowEndEarlyScrollEndCancels(t *testing.T) {
	const viewport Points = 600
	var last *Signal[Points]
	h := newHost(t, Size{Width: 400, Height: viewport}, func(cx *Scope) Node {
		last = NewSignal[Points](cx, 50)
		return List{
			TestID:                         "list",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return 20 },
			Row: func(cx *Scope, r ListRow) Node {
				return View{StyleFunc: func() Style {
					if r.Index() == 19 {
						return Style{Height: Pt(last.Get())}
					}
					return Style{Height: Pt(50)}
				}}
			},
		}
	})
	h.commit()
	list := h.find("list")

	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 400}, Count: 0})
	h.commit()

	last.Set(290) // +240pt -> target 640
	h.commit()
	if !list.list.st.followAnim {
		t.Fatal("expected followAnim active after 240pt jump")
	}

	// Platform applied serial 1 and stopped early at 480 (e.g. tap/brake).
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 480}, Count: 1})
	h.tree.Dispatch(driver.Event{Kind: driver.EventScrollEnd, ID: list.id, Point: Point{Y: 480}, Count: 1})
	h.commit()
	if list.list.st.followAnim {
		t.Fatal("EventScrollEnd at 480 did not cancel followAnim")
	}

	// Subsequent growth does not resume following while away from the end.
	last.Set(330)
	if cmds := listScrollItems(h.commit(), list.id); len(cmds) != 0 {
		t.Fatalf("growth after early ScrollEnd emitted %+v, want none", cmds)
	}
}

// Inverted lists and non-following lists neither request extra scroll
// lifecycle events nor animate follow-end jumps; non-inverted lists following
// their end mount scroll lifecycle events for gesture ownership even when
// AnimateFollowEnd is off.
func TestListAnimateFollowEndDisabledAndInverted(t *testing.T) {
	for _, tc := range []struct {
		name      string
		inverted  bool
		animate   bool
		follow    bool
		wantWatch bool
	}{
		{"plain", false, false, false, false},
		{"opt-out", false, false, true, true},
		{"inverted", true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var count *Signal[int]
			h := newHost(t, Size{Width: 400, Height: 600}, func(cx *Scope) Node {
				count = NewSignal(cx, 20)
				var mv *VisibleContentPosition
				if tc.follow {
					mv = &VisibleContentPosition{AutoscrollToBottomThreshold: 20}
				}
				return List{
					TestID:                         "list",
					Style:                          Style{FlexGrow: 1},
					Inverted:                       tc.inverted,
					EstimatedSize:                  50,
					MaintainVisibleContentPosition: mv,
					AnimateFollowEnd:               tc.animate,
					Count:                          count.Get,
					Row: func(cx *Scope, r ListRow) Node {
						return View{Style: Style{Height: Pt(50)}}
					},
				}
			})
			b := h.commit()
			list := h.find("list")
			var mask driver.EventMask
			for _, it := range b.Items {
				if it.Kind == driver.ItemEvents && it.ID == list.id {
					mask = it.Events
				}
			}
			watched := mask.Has(driver.EventScrollDragStart) && mask.Has(driver.EventScrollDragEnd) &&
				mask.Has(driver.EventMomentumStart) && mask.Has(driver.EventScrollEnd)
			if watched != tc.wantWatch {
				t.Fatalf("%s scroll ownership watch = %v (mask=%v), want %v", tc.name, watched, mask, tc.wantWatch)
			}
			if !tc.wantWatch && (mask.Has(driver.EventScrollDragStart) || mask.Has(driver.EventScrollEnd)) {
				t.Fatalf("%s unexpectedly subscribed to drag/scroll-end events: %v", tc.name, mask)
			}
			if list.list.st.animateFollowEnd {
				t.Fatalf("%s unexpectedly enabled animateFollowEnd", tc.name)
			}
		})
	}
}

// An oversized EstimatedSize (>= 25% of viewport) must not cause a newly
// appended small row to animate once its real size is measured in the same
// commit.
func TestListAnimateFollowEndLargeEstimateMeasuresSmall(t *testing.T) {
	const viewport Points = 600
	type rowItem struct {
		id     int
		height Points
	}
	rows := make([]rowItem, 10)
	for i := range rows {
		rows[i] = rowItem{id: i + 1, height: 200}
	}

	var items *Signal[[]rowItem]
	h := newHost(t, Size{Width: 400, Height: viewport}, func(cx *Scope) Node {
		items = NewSignalFunc(cx, rows, nil)
		return List{
			TestID:                         "list",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  200, // >= viewport/4 (150)
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return len(items.Get()) },
			Key:                            func(i int) any { return items.Get()[i].id },
			Row: func(cx *Scope, r ListRow) Node {
				return View{StyleFunc: func() Style {
					return Style{Height: Pt(items.Get()[r.Index()].height)}
				}}
			},
		}
	})
	h.commit()
	list := h.find("list")

	// Move to bottom (10*200 - 600 = 1400).
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 1400}, Count: 0})
	h.commit()

	// Append a 20pt message: pass 1 sees 200pt estimate (>= 150pt), pass 2
	// measures 20pt (< 150pt). Commit must emit immediate ItemScrollBy(20), not
	// an animated ItemScrollTo.
	cur := slices.Clone(items.GetUntracked())
	cur = append(cur, rowItem{id: 11, height: 20})
	items.Set(cur)
	b := h.commit()
	cmds := listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollBy || cmds[0].Animated || cmds[0].Point.Y != 20 {
		t.Fatalf("large-estimate 20pt append commands = %+v, want single immediate ItemScrollBy Y=20", cmds)
	}
	if list.list.st.followAnim {
		t.Fatal("followAnim remained active after row measured below threshold")
	}
}

// Enabling ReduceMotion mid-animation emits a non-animated ItemScrollTo so
// platforms cancel the active ease and snap to the end cleanly.
func TestListAnimateFollowEndReduceMotionCancelsInFlightEase(t *testing.T) {
	const viewport Points = 600
	easeOut := func(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

	var last *Signal[Points]
	h := newHost(t, Size{Width: 400, Height: viewport}, func(cx *Scope) Node {
		last = NewSignal[Points](cx, 50)
		return List{
			TestID:                         "list",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Count:                          func() int { return 20 },
			Row: func(cx *Scope, r ListRow) Node {
				return View{StyleFunc: func() Style {
					if r.Index() == 19 {
						return Style{Height: Pt(last.Get())}
					}
					return Style{Height: Pt(50)}
				}}
			},
		}
	})
	h.commit()
	list := h.find("list")

	p := animatedScroller{frames: 10, curve: easeOut, drops: true}
	p.offset = 400
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: list.id, Point: Point{Y: 400}, Count: p.applied})
	h.commit()

	last.Set(290) // +240pt -> animated to 640
	b := h.commit()
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	p.step(h, list.id)
	h.commit()
	if !p.gliding || !list.list.st.followAnim {
		t.Fatalf("expected active glide and followAnim, got gliding=%v followAnim=%v", p.gliding, list.list.st.followAnim)
	}

	// Enable ReduceMotion and add 20pt while gliding: must send non-animated
	// ItemScrollTo(660) to cancel the ease and jump directly to 660.
	h.root.Env().set(Environment{ReduceMotion: true})
	last.Set(310)
	b = h.commit()
	cmds := listScrollItems(b, list.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || cmds[0].Animated || cmds[0].Point.Y != 660 {
		t.Fatalf("mid-flight ReduceMotion commands = %+v, want single non-animated ItemScrollTo Y=660", cmds)
	}
	p.apply(b, list.id, max(list.scroll.content.Height-viewport, 0))
	if p.gliding || p.offset != 660 || list.list.st.followAnim {
		t.Fatalf("after ReduceMotion cancel: gliding=%v offset=%v followAnim=%v, want false 660 false", p.gliding, p.offset, list.list.st.followAnim)
	}
}

// Clearing a list's own follow-end ItemScrollTo must not erase an ItemScrollTo
// placed on its scroll view by a nested ListViewportParent child list.
func TestListAnimateFollowEndPreservesNestedParentViewportScrollTo(t *testing.T) {
	innerRef := &Ref{}
	h := newHost(t, Size{Width: 400, Height: 400}, func(cx *Scope) Node {
		inner := List{
			Ref:           innerRef,
			TestID:        "inner",
			Viewport:      ListViewportParent,
			EstimatedSize: 40,
			Count:         func() int { return 30 },
			Row: func(cx *Scope, r ListRow) Node {
				return View{Style: Style{Height: Pt(40)}}
			},
		}
		return List{
			TestID:                         "outer",
			Style:                          Style{FlexGrow: 1},
			EstimatedSize:                  50,
			MaintainVisibleContentPosition: &VisibleContentPosition{AutoscrollToBottomThreshold: 20},
			AnimateFollowEnd:               true,
			Header:                         inner,
			Count:                          func() int { return 10 },
			Row: func(cx *Scope, r ListRow) Node {
				return View{Style: Style{Height: Pt(50)}}
			},
		}
	})
	h.commit()
	outer := h.find("outer")

	innerRef.ScrollToIndex(15, false)
	b := h.commit()
	cmds := listScrollItems(b, outer.id)
	if len(cmds) != 1 || cmds[0].Kind != driver.ItemScrollTo || cmds[0].Point.Y != 600 {
		t.Fatalf("nested ListViewportParent ScrollToIndex commands = %+v, want ItemScrollTo Y=600", cmds)
	}
}
