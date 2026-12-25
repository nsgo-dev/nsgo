package core

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A scroll view the user jumped to an edge of its content (Home, End, or a
// scrollbar flung to an end) stays pinned to that edge while culled content
// or ListViewportParent rows at the destination are materialized and measured.
//
// Far from the viewport, culled views and estimated list rows have estimated
// sizes. Pinning lets each layout pass that moves the real edge follow it in
// the same commit, and for desktop vertical Home/End keys, culling and
// ListViewportParent lists observe the pending destination (edgeOffset) so the
// destination rows and the scroll command mount together in one batch.

type scrollEdge uint8

const (
	edgeStart scrollEdge = iota + 1
	edgeEnd
)

type edgePin struct {
	edge      scrollEdge
	moved     int    // commit number that last pinned or corrected this edge
	hasTarget bool   // requested by a desktop key before the host moved
	target    Points // pending destination Y offset
}

const edgePinTolerance Points = 1

// edgeOffset returns the scroll offset culling and pacing should observe: the
// pending desktop-key edge target while one is in flight, else sc.Offset plus
// any uncommitted anchoring delta sc.by.
func (sc *scrollNode) edgeOffset() Point {
	if sc.edge != nil && sc.edge.hasTarget {
		return Point{X: sc.Offset.X, Y: sc.edge.target}
	}
	return Point{X: sc.Offset.X + sc.by.X, Y: sc.Offset.Y + sc.by.Y}
}

func (sc *scrollNode) syncCullTarget() {
	if sc.edge != nil && sc.edge.hasTarget {
		sc.SetCullTarget(Point{X: sc.Offset.X, Y: sc.edge.target}, true)
		return
	}
	if sc.by != (Point{}) {
		sc.SetCullTarget(Point{X: sc.Offset.X + sc.by.X, Y: sc.Offset.Y + sc.by.Y}, true)
		return
	}
	sc.SetCullTarget(Point{}, false)
}

func (sc *scrollNode) keyEdgeTarget() (Points, bool) {
	if sc.edge != nil && sc.edge.hasTarget {
		return sc.edge.target, true
	}
	return 0, false
}

// keyScrolled handles EventKeyScroll for scroll view n. Native desktops send
// vertical Home and End before moving a non-zooming scroll view so the core
// can mount the destination rows and scroll there in one batch. Other keys
// and the web report after moving so lists can follow End or release pins.
func (t *Tree) keyScrolled(n *node, move driver.KeyMove, postMove bool) {
	if n.scroll == nil {
		return
	}
	os := t.root.Env().os.GetUntracked()
	desktop := !postMove && (os == OSMacOS || os == OSWindows || os == OSLinux || os == "")
	if desktop {
		if t.keyEdge(n, move) {
			return
		}
		t.cancelKeyEdge(n)
		if move.Kind != driver.KeyMoveEnd {
			t.cancelListKeys(n)
			return
		}
	}
	ln := n.list
	if ln == nil || ln.st.parent || ln.st.inverted {
		return
	}
	if move.Kind == driver.KeyMoveEnd {
		t.queueListKey(n, listCommand{pin: &listPin{end: true}, animated: true})
		return
	}
	t.cancelListKeys(n)
}

// keyEdge handles a desktop vertical Home or End key before the host moves the
// native offset. For distant jumps (> KeyJumpPages viewports) or reduced
// motion, it pins the edge and triggers culling/list binding at the destination
// so the destination rows and the scroll command go out in one batch.
func (t *Tree) keyEdge(n *node, move driver.KeyMove) bool {
	var edge scrollEdge
	switch move.Kind {
	case driver.KeyMoveStart:
		edge = edgeStart
	case driver.KeyMoveEnd:
		edge = edgeEnd
	default:
		return false
	}
	sc := n.scroll
	if sc == nil || sc.config.Horizontal || sc.config.Zooms() {
		return false
	}
	lo, hi, ok := t.scrollBounds(n)
	if !ok {
		return false
	}
	to := lo
	if edge == edgeEnd {
		to = hi
	}
	far := abs32(to-sc.edgeOffset().Y) > Points(driver.KeyJumpPages)*n.frame.Size.Height
	animated := !far && !t.root.Env().reduce.GetUntracked()
	if sc.edge != nil && sc.edge.edge == edge && sc.edge.hasTarget {
		return true
	}
	// A parent-viewport list scrolls this same view; a later key takes over
	// from any earlier command or still-refining pin.
	for _, dep := range sc.dependents {
		if dep.view.deleted {
			continue
		}
		dep.st.pin = nil
		dep.cmds = slices.DeleteFunc(dep.cmds, func(c listCommand) bool { return c.transient })
	}
	if ln := n.list; ln != nil && !ln.st.parent {
		cmd := listCommand{to: Point{X: sc.Offset.X, Y: to}, animated: animated}
		if edge == edgeEnd && !ln.st.inverted {
			cmd = listCommand{pin: &listPin{end: true}, animated: animated}
		}
		t.queueListKey(n, cmd)
		return true
	}
	t.cancelKeyEdge(n)
	if !animated {
		sc.edge = &edgePin{edge: edge, moved: t.commits, hasTarget: true, target: to}
		sc.syncCullTarget()
		if !slices.Contains(t.edgePinned, n) {
			t.edgePinned = append(t.edgePinned, n)
		}
		sc.lastStep = Point{}
		t.cullMoved(n)
		// Wait for culling and dependent list layout in this commit before
		// emitting the final ItemScrollTo in emitKeyEdgeScrolls.
		sc.keyScrollPending = true
		sc.keyScrollAnimated = false
		sc.keyScrollTo = Point{X: sc.Offset.X, Y: to}
		t.mark(n)
		if len(sc.dependents) > 0 {
			for _, dep := range sc.dependents {
				if !dep.view.deleted {
					t.relayout(dep.view)
				}
			}
		}
		t.changed = true
		return true
	}
	sc.keyScrollPending = true
	sc.keyScrollAnimated = true
	sc.keyScrollTo = Point{X: sc.Offset.X, Y: to}
	t.mark(n)
	t.changed = true
	return true
}

func (t *Tree) queueListKey(n *node, cmd listCommand) {
	ln := n.list
	if ln == nil {
		return
	}
	cmd.transient = true
	queued := len(ln.cmds)
	repeat := false
	if k := len(ln.keyScrolls); k > 0 {
		last := ln.keyScrolls[k-1]
		if last+1 == queued && sameListCommand(ln.cmds[last], cmd) {
			repeat = true
		}
	} else if queued == 0 && cmd.pin != nil && cmd.pin.end && ln.st.pin != nil && ln.st.pin.end {
		repeat = true
	}
	if !repeat {
		ln.keyScrolls = append(ln.keyScrolls, queued)
		ln.cmds = append(ln.cmds, cmd)
		t.relayout(n)
	}
}

func sameListCommand(a, b listCommand) bool {
	if a.animated != b.animated || a.to != b.to || (a.pin == nil) != (b.pin == nil) {
		return false
	}
	if a.pin == nil {
		return true
	}
	return a.pin.end == b.pin.end && a.pin.nearest == b.pin.nearest && a.pin.index == b.pin.index &&
		a.pin.viewPosition == b.pin.viewPosition && a.pin.viewOffset == b.pin.viewOffset
}

func (t *Tree) cancelListKeys(n *node) {
	ln := n.list
	if ln == nil {
		return
	}
	ln.st.pin = nil
	if len(ln.keyScrolls) == 0 {
		return
	}
	for _, idx := range slices.Backward(ln.keyScrolls) {
		if idx >= 0 && idx < len(ln.cmds) {
			ln.cmds = slices.Delete(ln.cmds, idx, idx+1)
		}
	}
	ln.keyScrolls = ln.keyScrolls[:0]
}

// edgeReported updates n's edge pin after the platform reported a new offset.
// A user jump of more than a viewport that lands on an edge pins a plain
// vertical scroll view there while estimated content settles; any other user
// move releases the pin.
func (t *Tree) edgeReported(n *node, applied uint32, step Point) {
	sc := n.scroll
	if sc == nil || n.list != nil || sc.config.Horizontal || sc.config.Zooms() {
		return
	}
	if !sc.Settled() || applied < sc.Issued() || step.Y == 0 {
		return
	}
	lo, hi, ok := t.scrollBounds(n)
	if !ok {
		return
	}
	y := sc.Offset.Y
	if target, has := sc.keyEdgeTarget(); has {
		if abs32(y-target) > edgePinTolerance {
			t.cancelKeyEdge(n)
		}
		return
	}
	if len(sc.dependents) > 0 {
		return
	}
	jump := abs32(step.Y) > n.frame.Size.Height
	var pin *edgePin
	switch {
	case jump && hi > lo && abs32(y-hi) <= edgePinTolerance:
		pin = &edgePin{edge: edgeEnd, moved: t.commits}
	case jump && abs32(y-lo) <= edgePinTolerance:
		pin = &edgePin{edge: edgeStart, moved: t.commits}
	}
	was := sc.edge
	sc.edge = pin
	if pin != nil && was == nil && !slices.Contains(t.edgePinned, n) {
		t.edgePinned = append(t.edgePinned, n)
	}
}

// cancelKeyEdge drops a pending keyboard edge request or target so a later
// relative key, wheel/user move, or app scroll command takes over.
func (t *Tree) cancelKeyEdge(n *node) {
	if n == nil || n.scroll == nil {
		return
	}
	sc := n.scroll
	if sc.keyScrollPending || (sc.edge != nil && sc.edge.hasTarget) {
		sc.keyScrollPending = false
		sc.edge = nil
		sc.syncCullTarget()
		t.cullMoved(n)
		for _, dep := range sc.dependents {
			if !dep.view.deleted {
				t.relayout(dep.view)
			}
		}
	}
}

// edgeReleased drops any edge pin on n when an app scroll command takes over.
func (t *Tree) edgeReleased(n *node) {
	if n == nil || n.scroll == nil {
		return
	}
	sc := n.scroll
	if sc.edge != nil && !sc.keyScrollPending {
		sc.edge = nil
		sc.syncCullTarget()
	}
}

// keepEdgePins keeps every edge-pinned scroll view on its measured edge after
// layout and list updates, sending ScrollBy (or updating a pending keyboard
// edge target) and requesting culling at the updated offset in the same commit.
func (t *Tree) keepEdgePins() {
	if len(t.edgePinned) == 0 {
		return
	}
	pinned := t.edgePinned
	t.edgePinned = nil
	live := pinned[:0]
	for _, n := range pinned {
		if t.keepEdgePin(n) {
			live = append(live, n)
		}
	}
	clear(pinned[len(live):])
	t.edgePinned = append(live, t.edgePinned...)
}

func (t *Tree) keepEdgePin(n *node) bool {
	if n == nil || n.deleted || n.scroll == nil || n.scroll.edge == nil {
		return false
	}
	sc := n.scroll
	pin := sc.edge
	lo, hi, ok := t.scrollBounds(n)
	if !ok || sc.content == (Size{}) {
		return true
	}
	waiting := false
	if pin.hasTarget {
		for _, dep := range sc.dependents {
			if !dep.view.deleted && dep.view.created && !dep.view.hidden && !dep.st.viewportMeasured() {
				waiting = true
				break
			}
		}
	}
	to := lo
	if pin.edge == edgeEnd {
		to = hi
	}
	cur := sc.Offset.Y + sc.by.Y
	if pin.hasTarget {
		cur = pin.target
	}
	by := to - cur
	if abs32(by) < 0.01 {
		if t.commits > pin.moved && !waiting && (!pin.hasTarget || abs32(sc.Offset.Y-to) <= edgePinTolerance) {
			sc.edge = nil
			sc.syncCullTarget()
			return false
		}
		sc.syncCullTarget()
		return true
	}
	pin.moved = t.commits
	if pin.hasTarget {
		pin.target = to
		sc.keyScrollPending = true
		sc.keyScrollAnimated = false
		sc.keyScrollTo = Point{X: sc.Offset.X, Y: to}
		t.mark(n)
	} else {
		sc.by.Y += by
		t.mark(n)
	}
	sc.syncCullTarget()
	t.cullMoved(n)
	t.changed = true
	return true
}

// emitKeyEdgeScrolls flushes any pending desktop Home/End scroll commands once
// layout, dependent lists and culling have settled on the final round of the
// commit, so newly materialized destination rows and their single ItemScrollTo
// go out together in one MountBatch.
func (t *Tree) emitKeyEdgeScrolls() {
	for _, n := range t.scrolls {
		if n.deleted || n.scroll == nil || !n.scroll.keyScrollPending {
			continue
		}
		sc := n.scroll
		sc.keyScrollPending = false
		to := sc.keyScrollTo
		if lo, hi, ok := t.scrollBounds(n); ok {
			to.Y = min(max(to.Y, lo), hi)
		}
		anim := sc.keyScrollAnimated
		sc.Issue(true, anim, to)
		sc.syncCullTarget()
		t.items = append(t.items, driver.MountItem{Kind: driver.ItemScrollTo, ID: n.id, Point: to, Animated: anim})
		if !anim && t.overlayOps != nil {
			t.overlayOps.followAnchoredOverlays(t)
		}
	}
}
