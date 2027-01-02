package editor

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const (
	// touchSweepSlop is how far a long press's finger moves, in points,
	// before it transitions into a continuous word-by-word selection sweep.
	touchSweepSlop = 4.0
	// touchWordSlop is how far beside a word a long press still lands on it.
	touchWordSlop = 4.0
	// touchHandleWidth is the width of a selection handle's touch target.
	touchHandleWidth = 32.0
	// touchKnobRoom is the vertical room above the start handle or below the
	// end handle for the circular knob.
	touchKnobRoom = 16.0
	// touchKnobSize is the knob's diameter.
	touchKnobSize = 10.0
	// touchStemWidth is the vertical bar width drawn along the selection edge.
	touchStemWidth = 2.0
	// touchHandleSlop expands a handle's touch hit box outward away from the
	// opposite handle.
	touchHandleSlop = 8.0
	// touchCaretHitWidth is the horizontal touch target centered on a collapsed
	// caret for direct pickup.
	touchCaretHitWidth = 32.0
	// touchCaretHitSlopY expands the vertical touch target above and below a
	// collapsed caret's line.
	touchCaretHitSlopY = 8.0
	// touchCaretDragSlop is how far a finger on the caret or after a blank-space
	// long press moves before dragging the caret.
	touchCaretDragSlop = 4.0
)

type touchHandleDrag struct {
	// fixed is the opposite selection endpoint locked when the handle drag begins.
	fixed pos
	// anchor is the dragged endpoint's line midpoint in box coordinates at grant.
	anchor core.Point
	// origin is the finger's PagePosition at grant.
	origin core.Point
	// top is box.Origin.Y at grant, compensating for scrolling during drag.
	top core.Points
}

type touchCaretDrag struct {
	// anchor is the caret's line midpoint in box coordinates at grant.
	anchor core.Point
	// origin is the finger's PagePosition at grant.
	origin core.Point
	// vsLeft, vsTop, scrollX, scrollY and boxInVS* track both internal and outer
	// scrolling so drag coordinates stay accurate even on immediate edge-scroll ticks.
	vsLeft   core.Points
	vsTop    core.Points
	scrollX  core.Points
	scrollY  core.Points
	boxInVSX core.Points
	boxInVSY core.Points
	// lastPage is the most recent finger surface position, for edge scrolling.
	lastPage core.Point
	// direct maps page coordinates directly onto box (for blank-space long-press drags).
	direct bool
	// fromHandle says the drag began on the Android insertion handle.
	fromHandle bool
	// active says the drag is moving the caret and showing the loupe.
	active bool
	// moved says the finger moved past slop or changed the caret position.
	moved bool
	// menuWasOpen records whether the edit menu was open when the handle was touched.
	menuWasOpen bool
}

type touchState struct {
	drag            *touchHandleDrag
	caretDrag       *touchCaretDrag
	loupe           bool
	hasSweep        bool
	hasCaretSweep   bool
	sweepFrom       pos
	sweepTo         pos
	pressPage       core.Point
	sweeping        bool
	menuOnLift      bool
	dragged         bool
	menuOpen        bool
	hideCaretHandle bool
	caretEdgeStop   func() bool
	rev             *core.Signal[int]
}

func nearTouchPoint(a, b core.Point, slop float64) bool {
	dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
	return dx*dx+dy*dy <= slop*slop
}

// sweepSelectionPos keeps the initial long-pressed range [wordFrom, wordTo]
// anchored and extends forward to atTo or backward to atFrom.
func sweepSelectionPos(wordFrom, wordTo, atFrom, atTo pos) (anchor, head pos) {
	switch {
	case wordTo.less(atTo):
		return wordFrom, atTo
	case atFrom.less(wordFrom):
		return wordTo, atFrom
	default:
		return wordFrom, wordTo
	}
}

// handleSelectionPos computes the selection when dragging a handle to p with
// the opposite end pinned at fixed. It returns ok=false if p == fixed so a
// handle stops at the opposite end instead of collapsing the selection to empty
// before the finger crosses over to invert it.
func handleSelectionPos(fixed, p pos) (selection, bool) {
	if p == fixed {
		return selection{}, false
	}
	return selection{anchor: fixed, head: p, goal: -1}, true
}

func (e *ed) bumpTouch() {
	if e.touch.rev != nil {
		e.touch.rev.Update(inc)
	}
}

func (e *ed) setHideCaretHandle(hide bool) {
	if e.touch.hideCaretHandle == hide {
		return
	}
	e.touch.hideCaretHandle = hide
	e.bumpTouch()
}

func (e *ed) hasTouchCaret() bool {
	return e.focused.GetUntracked() && len(e.st.sels) == 1 && e.st.primary().empty() && e.st.disp.count() > 0 && e.composing.GetUntracked() == ""
}

func (e *ed) hasInsertionHandle() bool {
	e.selRev.Get()
	e.textRev.Get()
	e.composing.Get()
	if e.touch.rev != nil {
		e.touch.rev.Get()
	}
	if e.cx.Env().Desktop() || e.cx.Env().OS() != core.OSAndroid || !e.focused.Get() || e.composing.Get() != "" || e.touch.hideCaretHandle {
		return false
	}
	return len(e.st.sels) == 1 && e.st.primary().empty() && e.st.disp.count() > 0
}

func (e *ed) hasInsertionHandleUntracked() bool {
	if core.Untracked(e.cx, e.cx.Env().Desktop) || core.Untracked(e.cx, e.cx.Env().OS) != core.OSAndroid || !e.hasTouchCaret() || e.touch.hideCaretHandle {
		return false
	}
	return true
}

func (e *ed) stopCaretEdge() {
	if e.touch.caretEdgeStop != nil {
		e.touch.caretEdgeStop()
		e.touch.caretEdgeStop = nil
	}
}

func (e *ed) clearTouchInteraction() {
	e.stopCaretEdge()
	e.touch.drag = nil
	e.touch.caretDrag = nil
	e.touch.hasSweep = false
	e.touch.hasCaretSweep = false
	e.touch.sweeping = false
	e.touch.menuOnLift = false
	e.hideLoupe()
	e.closeEditMenu()
}

func (e *ed) touchDown() {
	e.touch.dragged = false
	e.touch.hasSweep = false
	e.touch.hasCaretSweep = false
	e.touch.sweeping = false
	e.touch.menuOnLift = false
	if e.touch.caretDrag == nil || !e.touch.caretDrag.active {
		e.hideLoupe()
	}
}

func (e *ed) touchUp() {
	draggingCaret := e.touch.caretDrag != nil && e.touch.caretDrag.active
	if !e.touch.sweeping && !draggingCaret {
		e.touch.hasSweep = false
		e.touch.hasCaretSweep = false
		e.hideLoupe()
	}
	open := e.touch.menuOnLift && !e.touch.sweeping && !draggingCaret
	e.touch.menuOnLift = false
	if open {
		e.openEditMenu()
		e.contextMenuAt()
	}
}

func (e *ed) sweepArmed(page core.Point) bool {
	return e.touch.hasSweep && !nearTouchPoint(e.touch.pressPage, page, touchSweepSlop)
}

func (e *ed) caretSweepArmed(page core.Point) bool {
	return e.touch.hasCaretSweep && !nearTouchPoint(e.touch.pressPage, page, touchCaretDragSlop)
}

func (e *ed) caretPickupArmed(pt core.Point) bool {
	if !e.hasTouchCaret() {
		return false
	}
	p := e.st.primary().head
	row := e.st.disp.rowOf(p)
	cx := e.xOf(p)
	top := e.rowTop(row)
	rh := e.rowHeight(row)
	x, y := float64(pt.X), float64(pt.Y)
	return x >= float64(cx)-touchCaretHitWidth/2 && x <= float64(cx)+touchCaretHitWidth/2 &&
		y >= float64(top)-touchCaretHitSlopY && y <= float64(top+rh)+touchCaretHitSlopY
}

// touchWordUnder reports the word under box point pt at p, rejecting empty
// lines, whitespace, and blank space past a line's end.
func (e *ed) touchWordUnder(pt core.Point, p pos) (int, int, bool) {
	line := e.st.line(p.line)
	a, b := e.st.lang.wordAt(line, p.col)
	if a >= b {
		return 0, 0, false
	}
	row := e.st.disp.rowOf(p)
	top := e.rowTop(row)
	rh := e.rowHeight(row)
	if float64(pt.Y) < float64(top)-touchWordSlop || float64(pt.Y) > float64(top+rh)+touchWordSlop {
		return 0, 0, false
	}
	rowA := e.st.disp.rowOf(pos{p.line, a})
	rowB := e.st.disp.rowOf(pos{p.line, b})
	x := float64(pt.X)
	if rowA == row && x < float64(e.xOf(pos{p.line, a}))-touchWordSlop {
		return 0, 0, false
	}
	if rowB == row && x > float64(e.xOf(pos{p.line, b}))+touchWordSlop {
		return 0, 0, false
	}
	return a, b, true
}

func (e *ed) grantTouchResponder(ev core.ResponderEvent) {
	switch {
	case e.sweepArmed(ev.PagePosition):
		e.beginSweep()
		e.sweepTo(ev.PagePosition)
	case e.caretSweepArmed(ev.PagePosition):
		e.beginLongPressCaretDrag(ev.PagePosition)
	default:
		e.armCaretPickup(ev.PagePosition)
	}
}

func (e *ed) moveTouchResponder(ev core.ResponderEvent) {
	if e.touch.caretDrag != nil {
		e.moveCaretDrag(ev.PagePosition)
		return
	}
	if e.touch.sweeping {
		e.sweepTo(ev.PagePosition)
		return
	}
	if e.sweepArmed(ev.PagePosition) {
		e.beginSweep()
		e.sweepTo(ev.PagePosition)
		return
	}
	if e.caretSweepArmed(ev.PagePosition) {
		e.beginLongPressCaretDrag(ev.PagePosition)
	}
}

func (e *ed) releaseTouchResponder() {
	if e.touch.caretDrag != nil {
		e.endCaretDrag(false)
		return
	}
	if e.touch.sweeping {
		e.endSweep()
	}
}

func (e *ed) terminateTouchResponder() {
	if e.touch.caretDrag != nil {
		e.endCaretDrag(true)
		return
	}
	if e.touch.sweeping {
		e.endSweep()
	}
}

func (e *ed) newCaretDrag(page core.Point, direct, fromHandle, active bool) *touchCaretDrag {
	p := e.st.primary().head
	row := e.st.disp.rowOf(p)
	anchor := core.Point{
		X: core.Points(e.xOf(p)),
		Y: core.Points(e.rowTop(row) + e.rowHeight(row)/2),
	}
	box, _ := e.box.Bounds()
	vsBox, hasVS := e.vs.Bounds()
	sx, sy := e.scrollX.GetUntracked(), e.scrollY.GetUntracked()
	vsLeft, vsTop := box.Origin.X+sx, box.Origin.Y+sy
	boxInVSX, boxInVSY := core.Points(0), core.Points(0)
	if hasVS {
		vsLeft, vsTop = vsBox.Origin.X, vsBox.Origin.Y
		boxInVSX = box.Origin.X + sx - vsBox.Origin.X
		boxInVSY = box.Origin.Y + sy - vsBox.Origin.Y
	}
	return &touchCaretDrag{
		anchor:     anchor,
		origin:     page,
		vsLeft:     vsLeft,
		vsTop:      vsTop,
		scrollX:    sx,
		scrollY:    sy,
		boxInVSX:   boxInVSX,
		boxInVSY:   boxInVSY,
		lastPage:   page,
		direct:     direct,
		fromHandle: fromHandle,
		active:     active,
	}
}

func (e *ed) armCaretPickup(page core.Point) {
	if !e.hasTouchCaret() {
		return
	}
	e.stopCaretEdge()
	e.touch.caretDrag = e.newCaretDrag(page, false, false, false)
}

func (e *ed) beginLongPressCaretDrag(page core.Point) {
	e.stopCaretEdge()
	e.touch.hasCaretSweep = false
	e.touch.menuOnLift = false
	e.closeEditMenu()
	e.setHideCaretHandle(false)
	d := e.newCaretDrag(page, true, false, true)
	d.moved = true
	e.touch.caretDrag = d
	e.caretDragTo(page)
}

func (e *ed) beginCaretHandleDrag(page core.Point) {
	if !e.hasTouchCaret() {
		return
	}
	e.stopCaretEdge()
	menuWasOpen := e.touch.menuOpen
	e.closeEditMenu()
	e.setHideCaretHandle(false)
	d := e.newCaretDrag(page, false, true, true)
	d.menuWasOpen = menuWasOpen
	e.touch.caretDrag = d
	e.showLoupe(page, e.st.primary().head)
}

func (e *ed) moveCaretDrag(page core.Point) {
	d := e.touch.caretDrag
	if d == nil {
		return
	}
	d.lastPage = page
	if !d.active {
		if nearTouchPoint(d.origin, page, touchCaretDragSlop) {
			return
		}
		d.active = true
		d.moved = true
		e.box.CancelPress()
		e.closeEditMenu()
		e.setHideCaretHandle(false)
	}
	e.caretDragTo(page)
}

func (e *ed) caretDragPoint(d *touchCaretDrag, page core.Point) (core.Point, bool) {
	box, hasBox := e.box.Bounds()
	vsBox, hasVS := e.vs.Bounds()
	if !hasBox && !hasVS {
		return core.Point{}, false
	}
	sx, sy := e.scrollX.GetUntracked(), e.scrollY.GetUntracked()
	if d.direct {
		ox, oy := box.Origin.X, box.Origin.Y
		if hasVS {
			ox = vsBox.Origin.X + d.boxInVSX - sx
			oy = vsBox.Origin.Y + d.boxInVSY - sy
		}
		return core.Point{X: page.X - ox, Y: page.Y - oy}, true
	}
	scrolledX := sx - d.scrollX
	scrolledY := sy - d.scrollY
	if hasVS {
		scrolledX += d.vsLeft - vsBox.Origin.X
		scrolledY += d.vsTop - vsBox.Origin.Y
	} else {
		scrolledX += d.vsLeft - (box.Origin.X + sx)
		scrolledY += d.vsTop - (box.Origin.Y + sy)
	}
	return core.Point{
		X: d.anchor.X + (page.X - d.origin.X) + scrolledX,
		Y: d.anchor.Y + (page.Y - d.origin.Y) + scrolledY,
	}, true
}

func (e *ed) caretDragTo(page core.Point) {
	d := e.touch.caretDrag
	if d == nil || !d.active {
		return
	}
	d.lastPage = page
	if !d.moved && !nearTouchPoint(d.origin, page, touchCaretDragSlop) {
		d.moved = true
	}
	at, ok := e.caretDragPoint(d, page)
	if !ok {
		return
	}
	p := e.posAt(at)
	cur := e.st.primary()
	if len(e.st.sels) == 1 && cur.empty() && cur.head == p {
		e.showLoupe(page, p)
		e.scheduleCaretEdge()
		return
	}
	d.moved = true
	e.st.setSels([]selection{caret(p)})
	e.touchSel = nil
	if !e.sinkFits() {
		e.clearSink()
	}
	e.selRev.Update(inc)
	e.reveal(p, false)
	e.showLoupe(page, p)
	e.reportSelection()
	e.scheduleCaretEdge()
}

func (e *ed) caretEdgeDelta() (dx, dy float32) {
	d := e.touch.caretDrag
	if d == nil || !d.active {
		return 0, 0
	}
	vsBox, ok := e.vs.Bounds()
	if !ok {
		return 0, 0
	}
	vp := e.viewport.GetUntracked()
	vy := float32(d.lastPage.Y - vsBox.Origin.Y)
	dy = edgeSpeed(vy, float32(vp.Height))
	if !e.softWrap() {
		vx := float32(d.lastPage.X - (vsBox.Origin.X + d.boxInVSX))
		dx = edgeSpeed(vx, float32(vp.Width)-e.gutterWidth())
	}
	return dx, dy
}

func (e *ed) scheduleCaretEdge() {
	if e.touch.caretEdgeStop != nil {
		return
	}
	if dx, dy := e.caretEdgeDelta(); dx != 0 || dy != 0 {
		e.touch.caretEdgeStop = e.cx.AfterFunc(edgeTick, e.caretEdgeScroll)
	}
}

func (e *ed) caretEdgeScroll() {
	e.touch.caretEdgeStop = nil
	d := e.touch.caretDrag
	if d == nil || !d.active || !e.focused.GetUntracked() {
		return
	}
	dx, dy := e.caretEdgeDelta()
	if dx == 0 && dy == 0 {
		return
	}
	vp := e.viewport.GetUntracked()
	y := float32(e.scrollY.GetUntracked())
	toY := max(min(y+dy, e.contentHeight()-float32(vp.Height)), 0)
	x := float32(e.scrollX.GetUntracked())
	toX := max(min(x+dx, core.Untracked(e.cx, e.boxWidth)-(float32(vp.Width)-e.gutterWidth())), 0)
	if toY == y && toX == x {
		return
	}
	if toY != y {
		e.vs.ScrollTo(core.Point{Y: core.Points(toY)}, false)
		e.scrollY.Set(core.Points(toY))
	}
	if toX != x {
		e.hs.ScrollTo(core.Point{X: core.Points(toX)}, false)
		e.scrollX.Set(core.Points(toX))
	}
	e.caretDragTo(d.lastPage)
}

func (e *ed) endCaretDrag(terminated bool) {
	d := e.touch.caretDrag
	if d == nil {
		return
	}
	e.stopCaretEdge()
	e.touch.caretDrag = nil
	if !d.active {
		return
	}
	e.lastTap = time.Time{}
	e.touch.dragged = true
	e.hideLoupe()
	e.recordSelections()
	_ = terminated
}

func (e *ed) liftCaretHandle(page core.Point) {
	d := e.touch.caretDrag
	if d == nil {
		return
	}
	tapped := !d.moved && nearTouchPoint(d.origin, page, touchSweepSlop)
	menuWasOpen := d.menuWasOpen
	e.endCaretDrag(false)
	if tapped && !menuWasOpen {
		e.openEditMenu()
	}
}

func (e *ed) beginSweep() {
	e.touch.sweeping = true
	e.touch.menuOnLift = false
	e.closeEditMenu()
}

func (e *ed) sweepTo(page core.Point) {
	if !e.touch.hasSweep {
		return
	}
	box, ok := e.box.Bounds()
	if !ok {
		return
	}
	at := core.Point{X: page.X - box.Origin.X, Y: page.Y - box.Origin.Y}
	p := e.posAt(at)
	a, b := e.st.lang.wordAt(e.st.line(p.line), p.col)
	atFrom, atTo := pos{p.line, a}, pos{p.line, b}
	if a == b {
		atFrom, atTo = p, p
	}
	anchor, head := sweepSelectionPos(e.touch.sweepFrom, e.touch.sweepTo, atFrom, atTo)
	next := selection{anchor: anchor, head: head, goal: -1}
	cur := e.st.primary()
	if len(e.st.sels) == 1 && cur.anchor == next.anchor && cur.head == next.head {
		e.showLoupe(page, cur.head)
		return
	}
	e.st.setSels([]selection{next})
	e.touchSel = &next
	e.selRev.Update(inc)
	e.reveal(head, false)
	e.showLoupe(page, head)
	e.reportSelection()
}

func (e *ed) endSweep() {
	swept := e.touch.hasSweep
	e.touch.sweeping = false
	e.touch.hasSweep = false
	e.hideLoupe()
	if swept {
		e.touch.dragged = true
		e.openEditMenu()
		e.contextMenuAt()
	}
}

// showLoupe shows or moves the platform's text selection loupe for a touch
// handle drag at page over position p.
func (e *ed) showLoupe(page core.Point, p pos) {
	box, ok := e.box.Bounds()
	if !ok {
		return
	}
	row := e.st.disp.rowOf(p)
	caret := core.Bounds{
		Origin: core.Point{X: box.Origin.X + core.Points(e.xOf(p)), Y: box.Origin.Y + core.Points(e.rowTop(row))},
		Size:   core.Size{Width: touchStemWidth, Height: core.Points(e.rowHeight(row))},
	}
	e.touch.loupe = true
	e.box.ShowTextLoupe(page, caret)
}

func (e *ed) hideLoupe() {
	if !e.touch.loupe {
		return
	}
	e.touch.loupe = false
	e.box.HideTextLoupe()
}

// handleUnder reports whether a finger that landed at page on the start's handle (start), or the end's, takes the start's: the two overlap around a short selection, where the one whose middle is nearer takes the finger.
func (e *ed) handleUnder(start bool, page core.Point) bool {
	box, ok := e.box.Bounds()
	if !ok {
		return start
	}
	at := core.Point{X: page.X - box.Origin.X, Y: page.Y - box.Origin.Y}
	// away is how far at is from the middle of a handle, and whether it is on it.
	away := func(start bool) (float64, bool) {
		sel := e.st.primary()
		p, lift := sel.end(), 0.0
		if start {
			p, lift = sel.start(), touchKnobRoom
		}
		row := e.st.disp.rowOf(p)
		h := float64(e.rowHeight(row)) + touchKnobRoom
		dx, dy := float64(at.X)-float64(e.xOf(p)), float64(at.Y)-(float64(e.rowTop(row))-lift+h/2)
		return math.Hypot(dx, dy), math.Abs(dx) <= touchHandleWidth/2 && math.Abs(dy) <= h/2
	}
	mine, _ := away(start)
	if its, on := away(!start); on && its < mine {
		return !start
	}
	return start
}

func (e *ed) beginHandleDrag(start bool, page core.Point) {
	sel := e.st.primary()
	if sel.empty() {
		return
	}
	fixed, moving := sel.end(), sel.start()
	if !start {
		fixed, moving = sel.start(), sel.end()
	}
	row := e.st.disp.rowOf(moving)
	anchor := core.Point{
		X: core.Points(e.xOf(moving)),
		Y: core.Points(e.rowTop(row) + e.rowHeight(row)/2),
	}
	box, _ := e.box.Bounds()
	e.closeEditMenu()
	e.touch.drag = &touchHandleDrag{
		fixed:  fixed,
		anchor: anchor,
		origin: page,
		top:    box.Origin.Y,
	}
	e.showLoupe(page, moving)
}

func (e *ed) handleDragTo(page core.Point) {
	if e.touch.drag == nil {
		return
	}
	drag := *e.touch.drag
	box, _ := e.box.Bounds()
	scrolled := drag.top - box.Origin.Y
	at := core.Point{
		X: drag.anchor.X + (page.X - drag.origin.X),
		Y: drag.anchor.Y + (page.Y - drag.origin.Y) + scrolled,
	}
	p := e.posAt(at)
	next, ok := handleSelectionPos(drag.fixed, p)
	if !ok {
		e.showLoupe(page, p)
		return
	}
	cur := e.st.primary()
	if len(e.st.sels) == 1 && cur.anchor == next.anchor && cur.head == next.head {
		e.showLoupe(page, cur.head)
		return
	}
	e.st.setSels([]selection{next})
	e.touchSel = &next
	e.selRev.Update(inc)
	e.reveal(p, false)
	e.showLoupe(page, p)
	e.reportSelection()
}

func (e *ed) endHandleDrag() {
	if e.touch.drag == nil {
		return
	}
	e.touch.drag = nil
	e.touch.dragged = true
	e.hideLoupe()
	e.openEditMenu()
	e.contextMenuAt()
}

func (e *ed) touchSelectionBounds() (core.Bounds, bool) {
	if e.touchSel == nil {
		return core.Bounds{}, false
	}
	sel := e.st.primary()
	if sel.empty() {
		return core.Bounds{}, false
	}
	box, ok := e.box.Bounds()
	if !ok {
		return core.Bounds{}, false
	}
	rs := e.spanRects(sel.start(), sel.end(), &e.styles().Selection, e.p.Classes.Selection, nil)
	if len(rs) == 0 {
		return core.Bounds{}, false
	}
	var b core.Bounds
	for i, r := range rs {
		rb := core.Bounds{
			Origin: core.Point{X: box.Origin.X + core.Points(r.x), Y: box.Origin.Y + core.Points(r.y)},
			Size:   core.Size{Width: core.Points(r.w), Height: core.Points(r.h)},
		}
		if i == 0 {
			b = rb
			continue
		}
		b = union(b, rb)
	}
	return b, true
}

func (e *ed) editMenuActions() core.EditAction {
	sel := e.st.primary()
	hasSel := !sel.empty()
	editable := !e.readOnly()
	docEnd := e.st.r().end()
	allSelected := docEnd == (pos{}) || (sel.start() == (pos{}) && sel.end() == docEnd)
	var actions core.EditAction
	if hasSel && editable {
		actions |= core.EditCut
	}
	if hasSel {
		actions |= core.EditCopy
	}
	if editable {
		actions |= core.EditPaste
	}
	if !allSelected {
		actions |= core.EditSelectAll
	}
	return actions
}

func (e *ed) openEditMenu() {
	if core.Untracked(e.cx, e.cx.Env().Desktop) {
		return
	}
	var bounds core.Bounds
	var ok bool
	if bounds, ok = e.touchSelectionBounds(); ok {
		// Leave vertical room for the start and end handle knobs so the system
		// edit menu does not cover them.
		bounds.Origin.Y -= core.Points(touchKnobRoom)
		bounds.Size.Height += core.Points(touchKnobRoom * 2)
	} else if e.st.primary().empty() {
		if _, hasBox := e.box.Bounds(); hasBox && e.st.disp.count() > 0 {
			bounds = e.caretPage()
			if e.hasInsertionHandleUntracked() {
				bounds.Size.Height += core.Points(touchKnobRoom)
			}
			ok = true
		}
	}
	if !ok {
		e.closeEditMenu()
		return
	}
	actions := e.editMenuActions()
	if actions == 0 {
		e.closeEditMenu()
		return
	}
	e.touch.menuOpen = true
	e.sinkRef.OpenEditMenu(bounds, actions)
}

func (e *ed) closeEditMenu() {
	if !e.touch.menuOpen {
		return
	}
	e.touch.menuOpen = false
	e.sinkRef.CloseEditMenu()
}

func (e *ed) editAction(act core.EditAction) {
	e.touch.menuOpen = false
	switch act {
	case core.EditCopy:
		e.run(Copy)
	case core.EditCut:
		if !e.readOnly() {
			e.run(Cut)
		}
	case core.EditPaste:
		if !e.readOnly() {
			e.run(Paste)
		}
	case core.EditSelectAll:
		e.run(SelectAll)
		sel := e.st.primary()
		if !sel.empty() {
			e.touchSel = &sel
			e.selRev.Update(inc)
			e.openEditMenu()
		}
	}
}
