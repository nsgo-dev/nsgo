package core

import (
	"math"
	"slices"
	"testing"
	"time"
)

// These follow NSH's ListState tests (crates/nsh-core/src/core/list.rs).

func testList(count int, estimated, viewport Points) *listState {
	s := newListState()
	s.estimated = estimated
	s.setCount(count)
	s.viewport = viewport
	return &s
}

func TestListStateWindowAndAnchoring(t *testing.T) {
	l := testList(1000, 50, 400)
	if first, last, ok, _ := l.window(); !ok || first != 0 || last != 16 {
		t.Errorf("window %d..%d, want 0..16", first, last)
	}
	l.offset = 1000
	// Item 0 lies above the viewport: growing it scrolls by as much.
	if d := l.measured(0, 80); d != 30 || l.itemAt(1) != 80 {
		t.Errorf("measured above: %v, item 1 at %v", d, l.itemAt(1))
	}
	if d := l.measured(30, 10); d != 0 {
		t.Errorf("measured in view: %v", d)
	}
}

func TestListStateColumns(t *testing.T) {
	l := testList(10, 50, 1000)
	l.setColumns(3)
	if l.blocks().total != 200 || l.itemAt(4) != 50 || l.columnOf(4) != 1 {
		t.Fatalf("total %v, item 4 at %v", l.blocks().total, l.itemAt(4))
	}
	l.measured(4, 80)
	if l.itemAt(6) != 130 {
		t.Errorf("item 6 at %v, want 130", l.itemAt(6))
	}
	if x, w := l.column(320, 2); x != 320*2/3. || w != 320/3. {
		t.Errorf("column 2 at %v, %v wide", x, w)
	}
}

func TestListStateFollowsTheEnd(t *testing.T) {
	l := testList(100, 50, 400)
	l.followEnd = 10
	if d := l.anchorEnd(); d != 0 {
		t.Fatalf("starts where it is, moved %v", d)
	}
	l.offset = 5000 - 400
	l.measured(99, 80)
	if d := l.anchorEnd(); d != 30 || l.offset != 5030-400 {
		t.Errorf("at the end: %v, offset %v", d, l.offset)
	}
	l.offset = 1000
	l.measured(99, 120)
	if d := l.anchorEnd(); d != 0 || l.offset != 1000 {
		t.Errorf("scrolled up: %v, offset %v", d, l.offset)
	}
}

func TestListStateInverted(t *testing.T) {
	l := testList(100, 50, 400)
	l.inverted = true
	if d := l.anchorEnd(); d != 4600 || l.toContent(l.itemAt(0), 50) != 4950 {
		t.Fatalf("starts by %v, item 0 at %v", d, l.toContent(l.itemAt(0), 50))
	}
	l.setCount(120)
	if d := l.anchorEnd(); d != 1000 || l.offset != 5600 {
		t.Errorf("older rows: %v, offset %v", d, l.offset)
	}
	if got := l.offsetForIndex(0, 0, 0); got != 5600 {
		t.Errorf("item 0 at the bottom of the viewport: %v", got)
	}
}

func TestListStateStickyRanges(t *testing.T) {
	l := testList(100, 50, 400)
	l.setSticky([]int{30, 0})
	l.stickyOffset = 20
	if r := l.stickyRange(0, 1, 50); r.Start != -20 || r.End != 1430 {
		t.Errorf("row 0 travels %v..%v", r.Start, r.End)
	}
	if r := l.stickyRange(30, 2, 50); r.Start != 1480 || !math.IsInf(float64(r.End), 1) {
		t.Errorf("row 30 travels %v..%v", r.Start, r.End)
	}
	l.offset = 1470
	if a, _ := l.activeSticky(); a != 0 {
		t.Errorf("active %d at 1470", a)
	}
	l.offset = 1480
	if a, _ := l.activeSticky(); a != 30 {
		t.Errorf("active %d at 1480", a)
	}
	// The pinned one and the one before stay in the window.
	l.setSticky([]int{0, 30, 60})
	l.stickyOffset = 0
	l.offset = 3200
	if _, _, _, sticky := l.window(); len(sticky) != 2 || sticky[0] != 60 || sticky[1] != 30 {
		t.Errorf("sticky rows in the window %v", sticky)
	}
}

func TestListStateViewability(t *testing.T) {
	l := testList(100, 100, 400)
	l.offset = 50
	check := func(want0, want1 int) {
		t.Helper()
		if f, la, ok := l.viewableItems(); !ok || f != want0 || la != want1 {
			t.Errorf("viewable %d..%d, want %d..%d", f, la, want0, want1)
		}
	}
	check(0, 4)
	l.viewability.ItemVisiblePercentThreshold = 60
	check(1, 3)
	l.viewability.ItemVisiblePercentThreshold = 50
	check(0, 4)
}

func TestListStateSplicesAndPins(t *testing.T) {
	l := testList(100, 50, 400)
	l.offset = 1000
	l.measured(25, 80)
	before := l.itemAt(20) - l.offset
	l.splice(0, 0, 3, nil)
	if l.count != 103 || l.itemAt(23)-l.offset != before || l.takeSpliceAnchor() != 150 || l.rowExtent(28) != 80 {
		t.Errorf("after a splice above: count %d, anchor kept %v", l.count, l.itemAt(23)-l.offset == before)
	}
	off := l.offset
	l.splice(90, 2, 0, nil)
	if l.offset != off {
		t.Errorf("a splice below moved the list")
	}

	l = testList(100, 50, 400)
	l.pin = &listPin{end: true, at: 4600, animating: true}
	l.measured(99, 90)
	if _, to, re := l.followPin(0); !re || to != 4640 {
		t.Errorf("retarget %v %v", re, to)
	}
	l.movedTo(3000, true, time.Time{})
	if l.pin == nil {
		t.Fatal("in flight, the pin ended")
	}
	l.movedTo(4640, true, time.Time{})
	l.measured(98, 60)
	if by, _, _ := l.followPin(0); by != 10 || l.offset != 4650 {
		t.Errorf("follows by %v to %v", by, l.offset)
	}
	l.movedTo(4000, true, time.Time{})
	if l.pin != nil {
		t.Error("the user scrolled away and the pin stayed")
	}
}

// An item between two changes, which one splice replaces, keeps its measurement, and as the first visible item its place on screen.
func TestListStateSpliceKeepsAnItemBetweenTwoChanges(t *testing.T) {
	l := testList(100, 50, 400)
	l.measured(20, 80)
	l.offset = l.itemAt(20) + 10
	old := make([]any, 100)
	for i := range old {
		old[i] = i
	}
	// Item 19 is replaced by two new ones, and a third arrives after item 20.
	next := slices.Concat(old[:19], []any{-1, -2, 20, -3}, old[21:])
	at, removed, inserted, _ := listSplice(old, next)
	kept := listKept(old, next, at, removed, inserted)
	if at != 19 || removed != 2 || inserted != 4 || len(kept) != 1 || kept[20] != 21 {
		t.Fatalf("splice %d %d %d, kept %v", at, removed, inserted, kept)
	}
	l.splice(at, removed, inserted, kept)
	if got := l.itemAt(21) - l.offset; got != -10 {
		t.Errorf("item 20 is %v from the viewport's start, want -10", got)
	}
	if a := l.takeSpliceAnchor(); a != 50 {
		t.Errorf("splice anchor %v, want 50", a)
	}
	if got := l.rowExtent(21); got != 80 {
		t.Errorf("item 20 is %v long, want its measured 80", got)
	}
}

func TestListKeptIntoAndFenwickReuse(t *testing.T) {
	var in map[any]int
	var buf []int32
	cases := []struct {
		old, next []any
	}{
		{[]any{"a", "b", "c", "d"}, []any{"x", "c", "y", "a"}},
		{[]any{"dup", "dup", "x"}, []any{"y", "dup", "dup"}},
		{[]any{"a", "b"}, []any{"c", "d"}},
		{[]any{1, 2, 3, 4, 5, 6}, []any{6, 5, 4, 3, 2, 1}},
	}
	for _, tc := range cases {
		at, rem, ins, ok := listSplice(tc.old, tc.next)
		if !ok {
			continue
		}
		want := listKept(tc.old, tc.next, at, rem, ins)
		var got keptIndex
		got, in, buf = listKeptInto(tc.old, tc.next, at, rem, ins, in, buf)
		if got.count != len(want) {
			t.Fatalf("count = %d, want %d (old=%v next=%v)", got.count, len(want), tc.old, tc.next)
		}
		if len(in) != 0 {
			t.Fatalf("scratch map was not cleared: len=%d", len(in))
		}
		for i := at; i < at+rem; i++ {
			wantTo, wantOK := want[i]
			gotTo, gotOK := got.get(i)
			if gotOK != wantOK || (gotOK && gotTo != wantTo) {
				t.Fatalf("i=%d: got (%d,%v), want (%d,%v)", i, gotTo, gotOK, wantTo, wantOK)
			}
		}
	}

	// Verify rebuild reuses Fenwick vals and tree backing capacity.
	l := testList(200, 32, 400)
	treeCap := cap(l.rows.tree)
	valsCap := cap(l.rows.vals)
	l.measured(5, 64)
	l.setCount(50)
	l.setCount(200)
	if cap(l.rows.tree) != treeCap || cap(l.rows.vals) != valsCap {
		t.Fatalf("rebuild reallocated Fenwick slices: tree cap %d->%d, vals cap %d->%d", treeCap, cap(l.rows.tree), valsCap, cap(l.rows.vals))
	}
	if got := l.itemAt(6); got != 5*32+64 {
		t.Fatalf("itemAt(6) = %v, want %v", got, Points(5*32+64))
	}
}

func TestListStateInItsParentsViewport(t *testing.T) {
	page := func(start, offset, max Points) *listState {
		l := testList(100, 50, 0)
		l.parent = true
		l.setOuter(start, offset, 400, 0, max, true, time.Time{})
		return l
	}
	l := page(100, 0, 4700)
	if l.offset != -100 {
		t.Fatalf("offset %v", l.offset)
	}
	if f, la, ok, _ := l.window(); !ok || f != 0 || la != 14 {
		t.Errorf("window %d..%d", f, la)
	}
	if got := l.offsetForIndex(99, 0, 0); got != 4600 {
		t.Errorf("row 99 at %v", got)
	}
	if got := l.endOffset(); got != 4600 {
		t.Errorf("end at %v", got)
	}
	l.setSticky([]int{0, 30})
	l.stickyOffset = 20
	if r := l.stickyRange(30, 2, 50); r.Start != 100+1500-20 || r.End != 100+5000-50-20 {
		t.Errorf("last sticky row travels %v..%v", r.Start, r.End)
	}
	// Only changes above the viewport scroll the page.
	if d := l.measured(0, 80); d != 0 {
		t.Errorf("measured with the list's start in view: %v", d)
	}
	l = page(100, 1100, 4700)
	if d := l.measured(2, 80); d != 30 {
		t.Errorf("measured above the viewport: %v", d)
	}
}

func TestListSplice(t *testing.T) {
	for _, c := range []struct {
		old, new     []any
		at, rem, ins int
		changed      bool
	}{
		{[]any{1, 2, 3}, []any{1, 2, 3}, 3, 0, 0, false},
		{[]any{1, 2, 3}, []any{0, 1, 2, 3}, 0, 0, 1, true},
		{[]any{1, 2, 3}, []any{1, 3}, 1, 1, 0, true},
		{[]any{1, 2, 3}, []any{1, 2, 3, 4}, 3, 0, 1, true},
		{[]any{1, 1}, []any{1}, 1, 1, 0, true},
	} {
		at, rem, ins, ok := listSplice(c.old, c.new)
		if ok != c.changed || ok && (at != c.at || rem != c.rem || ins != c.ins) {
			t.Errorf("%v -> %v: %d %d %d %v", c.old, c.new, at, rem, ins, ok)
		}
	}
}

func TestListStateInvertedLoadingAtStartKeepsTheVisibleRows(t *testing.T) {
	l := testList(100, 50, 400)
	l.inverted, l.loadsAtStart = true, true
	l.anchorEnd()
	// 200 points from its start.
	l.offset = 5000 - 400 - 200
	onScreen := func(l *listState, i int) Points { return l.toContent(l.itemAt(i), 50) - l.offset }
	// Newer items arrive before item 0: the rows on screen stay.
	before := onScreen(l, 4)
	l.splice(0, 0, 4, nil)
	if d := l.takeSpliceAnchor() + l.anchorEnd(); d != 0 || onScreen(l, 8) != before {
		t.Errorf("splice scrolled %v; item 8 at %v, want %v", d, onScreen(l, 8), before)
	}
	// So does their measuring.
	offset := l.offset
	anchor := l.measured(0, 80)
	l.offset += anchor
	if d := anchor + l.anchorEnd(); d != 0 || l.offset != offset {
		t.Errorf("measuring scrolled %v to %v, want %v", d, l.offset, offset)
	}

	// At the start, what arrives there shows (a chat's new message).
	c := testList(100, 50, 400)
	c.inverted, c.loadsAtStart = true, true
	c.anchorEnd()
	c.splice(0, 0, 1, nil)
	c.takeSpliceAnchor()
	c.anchorEnd()
	if n := c.naturalOffset(); n != 0 {
		t.Errorf("at its start: natural offset %v, want 0", n)
	}

	// Without OnLoadMoreAtStart an inverted list keeps its distance from
	// the end wherever it is.
	d := testList(100, 50, 400)
	d.inverted = true
	d.anchorEnd()
	d.offset = 5000 - 400 - 200
	d.splice(0, 0, 4, nil)
	if a := d.takeSpliceAnchor(); a != 0 {
		t.Errorf("splice anchor %v, want none", a)
	}
	d.anchorEnd()
	if n := d.naturalOffset(); n != 200 {
		t.Errorf("natural offset %v, want 200", n)
	}
}

func TestListStateInvertedBatchMeasurementOrderInvariance(t *testing.T) {
	items := []measuredItem{
		{index: 0, size: 150}, // +100 before viewport
		{index: 1, size: 30},  // -20 before viewport
		{index: 4, size: 130}, // +80 first visible row
		{index: 5, size: 90},  // +40 in viewport
	}
	var perms [][]measuredItem
	var permute func([]measuredItem, int)
	permute = func(a []measuredItem, k int) {
		if k == len(a) {
			perms = append(perms, slices.Clone(a))
			return
		}
		for i := k; i < len(a); i++ {
			a[k], a[i] = a[i], a[k]
			permute(a, k+1)
			a[k], a[i] = a[i], a[k]
		}
	}
	permute(slices.Clone(items), 0)

	var wantOffset, wantAnchor, wantNatural Points
	for p, order := range perms {
		l := testList(20, 50, 200)
		l.inverted, l.loadsAtStart = true, true
		l.anchorEnd()
		l.offset = 600 // natural offset = 200 (row 4 at [200, 250])
		row4BottomBefore := l.toContent(l.itemAt(4), 50) + 50 - l.offset
		anchor := l.measureBatch(slices.Clone(order), [3]Points{}, [3]bool{})
		anchor += l.anchorEnd()
		row4BottomAfter := l.toContent(l.itemAt(4), 130) + 130 - l.offset
		if row4BottomAfter != row4BottomBefore {
			t.Fatalf("perm %d (%v): row 4 bottom drifted from %v to %v", p, order, row4BottomBefore, row4BottomAfter)
		}
		if p == 0 {
			wantOffset, wantAnchor, wantNatural = l.offset, anchor, l.naturalOffset()
			if wantOffset != 720 || wantAnchor != 120 || wantNatural != 280 {
				t.Fatalf("got offset=%v anchor=%v natural=%v, want 720, 120, 280", wantOffset, wantAnchor, wantNatural)
			}
		} else if l.offset != wantOffset || anchor != wantAnchor || l.naturalOffset() != wantNatural {
			t.Fatalf("perm %d (%v): offset=%v anchor=%v natural=%v, want %v %v %v",
				p, order, l.offset, anchor, l.naturalOffset(), wantOffset, wantAnchor, wantNatural)
		}
	}

	// Sequential measured() calls before anchorEnd() also keep naturalOffset invariant.
	for _, order := range [][]measuredItem{
		{{0, 150}, {4, 130}},
		{{4, 130}, {0, 150}},
	} {
		l := testList(20, 50, 200)
		l.inverted, l.loadsAtStart = true, true
		l.anchorEnd()
		l.offset = 600
		var anchor Points
		for _, m := range order {
			d := l.measured(m.index, m.size)
			l.offset += d
			anchor += d
		}
		anchor += l.anchorEnd()
		if l.offset != 680 || anchor != 80 || l.naturalOffset() != 300 {
			t.Errorf("sequential %v: offset=%v anchor=%v natural=%v, want 680, 80, 300",
				order, l.offset, anchor, l.naturalOffset())
		}
	}

	// Pre-viewport shrink past pinSlack paired with a pre-viewport grow stays invariant to order.
	for _, order := range [][]measuredItem{
		{{0, 0.5}, {1, 50}},
		{{1, 50}, {0, 0.5}},
	} {
		l := testList(20, 50, 200)
		l.inverted, l.loadsAtStart = true, true
		l.sizes[0], l.sizes[1] = 99.5, 0.5
		l.rebuild()
		l.anchorEnd()
		l.offset = l.contentLen() - l.viewport - 100 // natural = 100, row 2 starts at 100
		row2BottomBefore := l.toContent(l.itemAt(2), 50) + 50 - l.offset
		l.measureBatch(slices.Clone(order), [3]Points{}, [3]bool{})
		l.anchorEnd()
		row2BottomAfter := l.toContent(l.itemAt(2), 50) + 50 - l.offset
		if row2BottomAfter != row2BottomBefore {
			t.Errorf("shrink+grow %v: row 2 bottom drifted from %v to %v (natural %v)",
				order, row2BottomBefore, row2BottomAfter, l.naturalOffset())
		}
	}

	// Splice + measureBatch in the same pass before anchorEnd() preserves the first visible row.
	l := testList(20, 50, 200)
	l.inverted, l.loadsAtStart = true, true
	l.anchorEnd()
	l.offset = 600 // natural = 200, row 4 at [200, 250]
	row4BottomBefore := l.toContent(l.itemAt(4), 50) + 50 - l.offset
	l.splice(0, 0, 2, nil) // row 4 moves to row 6 at [300, 350]
	anchor := l.measureBatch([]measuredItem{{2, 110}, {6, 90}}, [3]Points{}, [3]bool{})
	anchor += l.takeSpliceAnchor()
	anchor += l.anchorEnd()
	row6BottomAfter := l.toContent(l.itemAt(6), 90) + 90 - l.offset
	if row6BottomAfter != row4BottomBefore || l.offset != 640 || anchor != 40 {
		t.Errorf("splice+measureBatch: row 6 bottom %v (want %v), offset %v (want 640), anchor %v (want 40)",
			row6BottomAfter, row4BottomBefore, l.offset, anchor)
	}
}

func TestListStateAnimateFollowEndThresholdAndRetarget(t *testing.T) {
	// 600pt viewport: quarter threshold is 150pt.
	l := testList(20, 50, 600)
	l.followEnd = 20
	l.animateFollowEnd = true
	if by, to, hasTo, anim := l.anchorEndStep(1, 0, true, time.Time{}); by != 0 || to != 0 || hasTo || anim {
		t.Fatalf("initial anchorEndStep = (%v, %v, %v, %v), want (0, 0, false, false)", by, to, hasTo, anim)
	}
	// Move to the end (1000 - 600 = 400).
	l.offset = 400

	// 20pt growth: immediate follow.
	l.measured(19, 70)
	if by, to, hasTo, anim := l.anchorEndStep(2, 0, true, time.Time{}); by != 20 || to != 0 || hasTo || anim || l.offset != 420 {
		t.Fatalf("20pt growth = (%v, %v, %v, %v) offset=%v, want (20, 0, false, false) offset=420", by, to, hasTo, anim, l.offset)
	}

	// 149pt growth (< 150pt): immediate follow.
	l.measured(19, 219)
	if by, to, hasTo, anim := l.anchorEndStep(3, 0, true, time.Time{}); by != 149 || to != 0 || hasTo || anim || l.offset != 569 {
		t.Fatalf("149pt growth = (%v, %v, %v, %v) offset=%v, want (149, 0, false, false) offset=569", by, to, hasTo, anim, l.offset)
	}

	// Exact 150pt boundary: animated follow.
	l.measured(19, 369)
	if by, to, hasTo, anim := l.anchorEndStep(4, 0, true, time.Time{}); by != 0 || to != 719 || !hasTo || !anim || l.offset != 569 || !l.followAnim {
		t.Fatalf("150pt growth = (%v, %v, %v, %v) offset=%v followAnim=%v, want (0, 719, true, true) offset=569", by, to, hasTo, anim, l.offset, l.followAnim)
	}

	// Platform progresses partway to 630, then 20pt arrives mid-animation -> retargets to 739.
	l.movedTo(630, true, time.Time{})
	if !l.followAnim {
		t.Fatal("followAnim ended while moving forward toward target")
	}
	l.measured(19, 389)
	if by, to, hasTo, anim := l.anchorEndStep(5, 0, true, time.Time{}); by != 0 || to != 739 || !hasTo || !anim || l.offset != 630 {
		t.Fatalf("mid-animation growth = (%v, %v, %v, %v) offset=%v, want (0, 739, true, true) offset=630", by, to, hasTo, anim, l.offset)
	}

	// Platform reaches 739 -> animation completes; next 20pt follows immediately.
	l.movedTo(739, true, time.Time{})
	if l.followAnim {
		t.Fatal("followAnim stayed active after reaching target")
	}
	l.measured(19, 409)
	if by, to, hasTo, anim := l.anchorEndStep(6, 0, true, time.Time{}); by != 20 || to != 0 || hasTo || anim || l.offset != 759 {
		t.Fatalf("post-landing 20pt growth = (%v, %v, %v, %v) offset=%v, want (20, 0, false, false) offset=759", by, to, hasTo, anim, l.offset)
	}

	// Reduced motion (allowAnimate=false) snaps a 240pt jump immediately.
	l.measured(19, 649)
	if by, to, hasTo, anim := l.anchorEndStep(7, 0, false, time.Time{}); by != 240 || to != 0 || hasTo || anim || l.offset != 999 {
		t.Fatalf("reduced-motion 240pt = (%v, %v, %v, %v) offset=%v, want (240, 0, false, false) offset=999", by, to, hasTo, anim, l.offset)
	}
}

func TestListStateAnimateFollowEndPrependAndCancel(t *testing.T) {
	l := testList(20, 50, 600)
	l.followEnd = 20
	l.animateFollowEnd = true
	l.anchorEndStep(1, 0, true, time.Time{})
	l.offset = 400

	// Prepending 250pt of older rows at the end keeps visible rows anchored without animating.
	l.splice(0, 0, 5, nil)
	before := l.takeSpliceAnchor()
	if before != 250 || l.offset != 650 {
		t.Fatalf("prepend splice: anchor=%v offset=%v, want 250, 650", before, l.offset)
	}
	if by, to, hasTo, anim := l.anchorEndStep(2, before, true, time.Time{}); by != 0 || to != 0 || hasTo || anim || l.offset != 650 {
		t.Fatalf("prepend at end = (%v, %v, %v, %v) offset=%v, want (0, 0, false, false) offset=650", by, to, hasTo, anim, l.offset)
	}

	// Prepending 400pt while scrolled up (300pt from end) must not jump to the bottom.
	l.offset = 350 // end is 650, distance is 300 > followEnd(20)
	l.splice(0, 0, 8, nil)
	before = l.takeSpliceAnchor()
	if by, to, hasTo, anim := l.anchorEndStep(3, before, true, time.Time{}); by != 0 || to != 0 || hasTo || anim || l.offset != 750 {
		t.Fatalf("prepend scrolled up = (%v, %v, %v, %v) offset=%v, want (0, 0, false, false) offset=750", by, to, hasTo, anim, l.offset)
	}

	// Return to end (1050), trigger 240pt animation, then scroll backward (cancel).
	l.offset = 1050
	l.measured(32, 290)
	if _, to, hasTo, anim := l.anchorEndStep(4, 0, true, time.Time{}); !hasTo || !anim || to != 1290 {
		t.Fatalf("240pt growth = (%v, %v, %v), want (1290, true, true)", to, hasTo, anim)
	}
	l.movedTo(1120, true, time.Time{})
	l.movedTo(1080, true, time.Time{}) // moved backward -> cancels
	if l.followAnim {
		t.Fatal("backward scroll did not cancel followAnim")
	}
	// Further 240pt append leaves reading position alone.
	l.measured(32, 530)
	if by, to, hasTo, anim := l.anchorEndStep(5, 0, true, time.Time{}); by != 0 || to != 0 || hasTo || anim || l.offset != 1080 {
		t.Fatalf("append after cancel = (%v, %v, %v, %v) offset=%v, want (0, 0, false, false) offset=1080", by, to, hasTo, anim, l.offset)
	}
}

// A report that comes between a splice and the commit that sends its scroll is taken with that scroll still to come (#5956).
func TestListStateReportBeforeSpliceIsSent(t *testing.T) {
	l := testList(20, 50, 600)
	l.followEnd = 20
	l.anchorEndStep(1, 0, false, time.Time{})
	l.offset = 400
	l.splice(0, 5, 0, nil)
	l.splice(15, 0, 5, nil)
	l.movedTo(400, true, time.Time{})
	if l.offset != 150 || l.moved {
		t.Fatalf("offset=%v moved=%v after the report, want 150 and false", l.offset, l.moved)
	}
	before := l.takeSpliceAnchor()
	if by, _, _, _ := l.anchorEndStep(2, before, false, time.Time{}); before+by != 0 || l.offset != 400 {
		t.Fatalf("scrolls by %v to %v, want 0 and 400", before+by, l.offset)
	}

	// 100 points from the end, past the threshold: the reader's rows stay.
	l.movedTo(300, true, time.Time{})
	l.splice(0, 5, 0, nil)
	l.movedTo(299, true, time.Time{})
	before = l.takeSpliceAnchor()
	if by, _, _, _ := l.anchorEndStep(3, before, false, time.Time{}); before != -250 || by != 0 || l.offset != 49 {
		t.Fatalf("scrolled away: scrolls by %v and %v to %v, want -250, 0 and 49", before, by, l.offset)
	}
}

// An animated jump to the end goes on when its report comes between a splice and the commit that sends its scroll.
func TestListStateReportBeforeSpliceKeepsFollowAnimation(t *testing.T) {
	l := testList(20, 50, 600)
	l.followEnd = 20
	l.animateFollowEnd = true
	l.anchorEndStep(1, 0, true, time.Time{})
	l.offset = 400
	l.measured(19, 290)
	if _, to, _, anim := l.anchorEndStep(2, 0, true, time.Time{}); !anim || to != 640 {
		t.Fatalf("240pt growth = (%v, %v), want 640, true", to, anim)
	}
	l.movedTo(500, true, time.Time{})
	l.splice(0, 5, 0, nil)
	l.movedTo(520, true, time.Time{})
	if !l.followAnim || l.offset != 270 {
		t.Fatalf("followAnim=%v offset=%v after the report, want true and 270", l.followAnim, l.offset)
	}
	if _, to, hasTo, anim := l.anchorEndStep(3, l.takeSpliceAnchor(), true, time.Time{}); !hasTo || !anim || to != 390 {
		t.Fatalf("retarget = (%v, %v, %v), want 390, true, true", to, hasTo, anim)
	}
	l.movedTo(280, true, time.Time{})
	if !l.followAnim {
		t.Fatal("the shifted animation's next frame cancelled it")
	}
}

func TestListStateAnimateFollowEndOverscrollAndStopInFlight(t *testing.T) {
	l := testList(20, 50, 600)
	l.followEnd = 20
	l.animateFollowEnd = true
	l.anchorEndStep(1, 0, true, time.Time{})
	// Simulate rubber-band overscroll 10pt past the bottom (end = 400).
	l.offset = 410
	l.measured(19, 290) // +240pt -> end = 640
	if by, to, hasTo, anim := l.anchorEndStep(2, 0, true, time.Time{}); by != 0 || to != 640 || !hasTo || !anim || !l.followAnim {
		t.Fatalf("overscroll start = (%v, %v, %v, %v) followAnim=%v, want (0, 640, true, true)", by, to, hasTo, anim, l.followAnim)
	}
	// First animation frame settles from 400 -> 405; must not cancel as backward scroll.
	l.movedTo(405, true, time.Time{})
	if !l.followAnim {
		t.Fatal("frame 1 after bottom overscroll falsely cancelled followAnim")
	}
	// Mid-animation, content shrinks past current offset (450 -> end 430):
	// must emit a non-animated ScrollTo to cancel the active ease cleanly.
	l.movedTo(450, true, time.Time{})
	l.measured(19, 80) // end = 430 <= offset 450
	if by, to, hasTo, anim := l.anchorEndStep(3, 0, true, time.Time{}); by != 0 || to != 430 || !hasTo || anim || l.followAnim || l.offset != 430 {
		t.Fatalf("shrink past offset = (%v, %v, %v, %v) followAnim=%v offset=%v, want (0, 430, true, false) false 430", by, to, hasTo, anim, l.followAnim, l.offset)
	}
}

func TestListStateOverscanCapAndPrefetch(t *testing.T) {
	// Tall desktop viewport (3300 pt) caps overscan to 1000 pt per side.
	tall := testList(300, 26, 3300)
	if got := tall.overscan(); got != listMaxOverscan {
		t.Fatalf("tall overscan = %v, want %v", got, listMaxOverscan)
	}
	tall.offset = 300*26 - 3300
	first, last, ok, _ := tall.window()
	if !ok || last != 299 {
		t.Fatalf("tall window = (%d, %d, %v), want last=299", first, last, ok)
	}
	if n := last - first + 1; n < 160 || n > 180 {
		t.Fatalf("tall window at end = %d rows (first=%d last=%d), want ~166 (3300+1000 pt)", n, first, last)
	}
	// Ordinary 800 pt viewport keeps a full viewport of overscan per side.
	normal := testList(200, 50, 800)
	if got := normal.overscan(); got != 800 {
		t.Fatalf("normal overscan = %v, want 800", got)
	}

	// Prefetch lookahead: 6 rows past render window in direction of travel.
	l := testList(200, 50, 400)
	collect := func() [][2]int {
		r, n := l.prefetch()
		return r[:n]
	}
	_, wLast, _, _ := l.window()
	if got, want := collect(), [][2]int{{wLast + 1, wLast + 6}}; !slices.Equal(got, want) {
		t.Fatalf("initial prefetch = %v, want %v", got, want)
	}
	// Idle list reports nothing further.
	if got := collect(); len(got) != 0 {
		t.Fatalf("idle prefetch = %v, want empty", got)
	}
	// Scrolling forward within the lookahead reports only newly entered rows.
	l.movedTo(150, true, time.Time{})
	_, nextLast, _, _ := l.window()
	if got, want := collect(), [][2]int{{wLast + 7, nextLast + 6}}; !slices.Equal(got, want) {
		t.Fatalf("forward prefetch = %v, want %v", got, want)
	}
	// Jumping past the previous lookahead reports the full 6-row lookahead at the new window.
	l.movedTo(600, true, time.Time{})
	_, jumpLast, _, _ := l.window()
	if got, want := collect(), [][2]int{{jumpLast + 1, jumpLast + 6}}; !slices.Equal(got, want) {
		t.Fatalf("jump prefetch = %v, want %v", got, want)
	}
	// Scrolling far down then back up reports rows before the window.
	l.movedTo(3000, true, time.Time{})
	collect()
	l.movedTo(2800, true, time.Time{})
	wFirst, _, _, _ := l.window()
	if got, want := collect(), [][2]int{{wFirst - 6, wFirst - 1}}; !slices.Equal(got, want) {
		t.Fatalf("backward prefetch = %v, want %v", got, want)
	}
	// Shrinking count resets the lookahead.
	l.setCount(150)
	wFirst, _, _, _ = l.window()
	if got, want := collect(), [][2]int{{wFirst - 6, wFirst - 1}}; !slices.Equal(got, want) {
		t.Fatalf("post-shrink prefetch = %v, want %v", got, want)
	}
	// Non-append splice resets lookahead.
	l.splice(0, 5, 5, nil)
	wFirst, _, _, _ = l.window()
	if got, want := collect(), [][2]int{{wFirst - 6, wFirst - 1}}; !slices.Equal(got, want) {
		t.Fatalf("post-splice prefetch = %v, want %v", got, want)
	}
	// Pure append at end keeps existing lookahead (no duplicate report).
	l.splice(l.count, 0, 10, nil)
	if got := collect(); len(got) != 0 {
		t.Fatalf("pure append prefetch = %v, want empty", got)
	}
	// Multi-column reports whole rows of columns (6 rows * 3 columns = 18 items).
	grid := testList(200, 50, 400)
	grid.setColumns(3)
	_, gLast, _, _ := grid.window()
	r, n := grid.prefetch()
	if want := [][2]int{{gLast + 1, gLast + 18}}; !slices.Equal(r[:n], want) {
		t.Fatalf("grid prefetch = %v, want %v", r[:n], want)
	}
}
