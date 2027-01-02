package richeditor

import (
	"math"
	"time"
	"unicode"

	"github.com/nsgo-dev/nsgo/core"
)

const (
	// doubleTapWindow is how soon a second tap makes a double tap.
	doubleTapWindow = 300 * time.Millisecond
	// doubleTapSlop is how far from the first tap, in points, a second one still counts.
	doubleTapSlop = 24.0
	// sweepSlop is how far a long press's finger moves, in points, before it sweeps.
	sweepSlop = 8.0
	// wordSlop is how far beside a word's box a long press still lands on the word.
	wordSlop = 4.0
	// handleWidth is the width of a handle's touch hit area, centered on its end.
	handleWidth = 32.0
	// knobRoom is the room a handle's knob hangs in, above the start's line and below the end's.
	knobRoom = 16.0
	// knobSize is the knob's default diameter.
	knobSize = 10.0
	// stemWidth is the width of the bar a handle draws along the selection's edge.
	stemWidth = 2.0
	// handleSlop is how far beyond its box a handle still takes a touch.
	handleSlop = 8.0
	// caretHitWidth is the horizontal touch target centered on a collapsed caret for direct pickup.
	caretHitWidth = 32.0
	// caretHitSlopY expands the vertical touch target above and below a collapsed caret's line.
	caretHitSlopY = 8.0
	// caretDragSlop is how far a finger on the caret or after a blank-space long press moves before dragging the caret.
	caretDragSlop = 4.0
)

type handleEdge uint8

const (
	edgeStart handleEdge = iota
	edgeEnd
)

type handleDrag struct {
	// fixed is the other end of the selection, which stays put.
	fixed int
	// anchor is the middle of the dragged end's line at grant, in the content box.
	anchor core.Point
	// origin is the finger at grant, in the surface.
	origin core.Point
	// top is where the content box was in the surface at grant, as the editor
	// and the page around it scroll text under the finger.
	top core.Points
	// moved says the drag changed the selection.
	moved bool
}

type caretDrag struct {
	// anchor is the middle of the caret's line at grant, in the content box.
	anchor core.Point
	// origin is the finger at grant, in the surface.
	origin core.Point
	// vsTop is where the scroll view was in the surface at grant, and scrollY
	// its offset, so internal and outer scrolling both compensate without lag.
	vsTop          core.Points
	scrollY        core.Points
	contentOffsetY core.Points
	// lastPage is the latest finger surface position, for edge scrolling.
	lastPage core.Point
	// head is the caret position last placed by this drag.
	head int
	// direct maps page coordinates directly onto content (for blank-space long press drags).
	direct bool
	// fromHandle says the drag began on the Android insertion handle.
	fromHandle bool
	// active says the drag is moving the caret and showing the loupe.
	active bool
	// moved says the finger moved past slop or changed the caret.
	moved bool
	// menuWasOpen records whether the caret edit menu was open when the insertion handle was touched.
	menuWasOpen bool
}

type menuKind uint8

const (
	menuClosed menuKind = iota
	menuSelection
	menuCaret
)

type editMenuState struct {
	kind     menuKind
	from, to int
	editable bool
}

// touchState holds a View's touch selection, handles, caret drag, long-press sweep and edit menu state.
type touchState struct {
	hasRange      bool
	from, to      int
	drag          *handleDrag
	caretDrag     *caretDrag
	draggingCaret bool
	loupe         bool
	hasSweep      bool
	hasCaretSweep bool
	sweepFrom     int
	sweepTo       int
	// dragged says the touch now ending was a handle's or caret drag's: the platform may report it as a tap of the content where it went down.
	dragged bool
	// pressPage is where on the page the long press that armed the sweep is held.
	pressPage       core.Point
	hasLastTap      bool
	lastTap         core.Point
	lastTapAt       time.Time
	tapCount        int
	menu            editMenuState
	menuOnLift      bool
	sweeping        bool
	hideCaretHandle bool
	caretEdgeStop   func() bool
	rev             *core.Signal[int]
}

func nearPoint(a, b core.Point, slop float64) bool {
	dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
	return dx*dx+dy*dy <= slop*slop
}

func rectContains(r Rect2, pt core.Point, slop float64) bool {
	x, y := float64(pt.X), float64(pt.Y)
	return x >= r.X-slop && x <= r.X+r.Width+slop && y >= r.Y-slop && y <= r.Y+r.Height+slop
}

// sweepSelection keeps the initial range and extends it to the target range.
func sweepSelection(wordFrom, wordTo, atFrom, atTo int) (anchor, head int) {
	switch {
	case atTo > wordTo:
		return wordFrom, atTo
	case atFrom < wordFrom:
		return wordTo, atFrom
	default:
		return wordFrom, wordTo
	}
}

// handleSelection is the selection dragging a handle to pos makes from the fixed end; ok is false where it would collapse to empty (a handle stops at the other end until the finger passes it).
func handleSelection(fixed, pos int) (anchor, head int, ok bool) {
	if pos == fixed {
		return 0, 0, false
	}
	return fixed, pos, true
}

// handleBox is the hit area of edge's handle over caret (the end's caret box in the content box): the line's height plus knobRoom above the start or below the end.
func handleBox(edge handleEdge, caret Rect2) Rect2 {
	top := caret.Y
	if edge == edgeStart {
		top -= knobRoom
	}
	return Rect2{
		X:      caret.X - handleWidth/2,
		Y:      top,
		Width:  handleWidth,
		Height: caret.Height + knobRoom,
	}
}

// caretHitBox is the touch target around a collapsed caret for direct caret pickup.
func caretHitBox(caret Rect2) Rect2 {
	return Rect2{
		X:      caret.X - caretHitWidth/2,
		Y:      caret.Y - caretHitSlopY,
		Width:  caretHitWidth,
		Height: caret.Height + caretHitSlopY*2,
	}
}

// caretHandleBox is the hit area of the Android insertion handle directly below caret.
func caretHandleBox(caret Rect2) Rect2 {
	return Rect2{
		X:      caret.X - handleWidth/2,
		Y:      caret.Y + caret.Height,
		Width:  handleWidth,
		Height: knobRoom,
	}
}

// menuBoundsAroundHandles grows r vertically by knobRoom above and below so the system edit menu and the bubble menu leave both handles' knobs free to touch.
func menuBoundsAroundHandles(r Rect2) Rect2 {
	return Rect2{
		X:      r.X,
		Y:      r.Y - knobRoom,
		Width:  r.Width,
		Height: r.Height + knobRoom*2,
	}
}

// menuBoundsAboveCaretHandle grows r downward by knobRoom so the caret edit menu leaves the Android insertion handle free to touch.
func menuBoundsAboveCaretHandle(r Rect2) Rect2 {
	return Rect2{
		X:      r.X,
		Y:      r.Y,
		Width:  r.Width,
		Height: r.Height + knobRoom,
	}
}

// menuActions returns the system edit menu actions applicable to the current editor state.
func menuActions(hasSelection, editable, allSelected bool) core.EditAction {
	var actions core.EditAction
	if hasSelection && editable {
		actions |= core.EditCut
	}
	if hasSelection {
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

// allSelected reports whether st's selection covers the whole document, or the document is empty: Select All has nothing left to select.
func allSelected(st *State) bool {
	doc, sel := st.Doc, st.Selection
	all := NewAllSelection(doc)
	emptyDoc := doc.ChildCount() == 1 && doc.FirstChild().IsTextblock() && doc.FirstChild().Content.Size == 0
	return emptyDoc ||
		(sel.From() == all.From() && sel.To() == all.To()) ||
		(sel.From() <= SelectionAtStart(doc).From() && sel.To() >= SelectionAtEnd(doc).To())
}

func (v *rv) bumpTouch() {
	v.touch.rev.Update(func(n int) int { return n + 1 })
}

// touchRange returns the touch selection's range while it matches the session's selection.
func (v *rv) touchRange() (from, to int, ok bool) {
	if !v.touch.hasRange {
		return 0, 0, false
	}
	sel := v.s.State().Selection
	if sel.From() == v.touch.from && sel.To() == v.touch.to && sel.From() < sel.To() {
		return v.touch.from, v.touch.to, true
	}
	return 0, 0, false
}

// hasTextHandles reports whether draggable start/end selection handles should show.
func (v *rv) hasTextHandles() bool {
	if _, _, ok := v.touchRange(); !ok {
		return false
	}
	switch v.s.State().Selection.(type) {
	case *TextSelection, *AllSelection:
		return true
	}
	return false
}

// hasTextCaret reports whether the view is focused and editable with a collapsed text caret (and not composing).
func (v *rv) hasTextCaret() bool {
	if !v.focused.GetUntracked() || !v.s.Editable() || v.composing.GetUntracked() != "" {
		return false
	}
	t, ok := v.s.State().Selection.(*TextSelection)
	return ok && t.Empty()
}

// hasInsertionHandle reports reactively whether the Android insertion handle should show under the caret.
func (v *rv) hasInsertionHandle() bool {
	v.rev.Get()
	v.touch.rev.Get()
	v.composing.Get()
	if v.cx.Env().Desktop() || v.cx.Env().OS() != core.OSAndroid || !v.focused.Get() || !v.s.Editable() || v.composing.Get() != "" || v.touch.hideCaretHandle {
		return false
	}
	t, ok := v.s.State().Selection.(*TextSelection)
	return ok && t.Empty()
}

func (v *rv) hasInsertionHandleUntracked() bool {
	if core.Untracked(v.cx, v.cx.Env().Desktop) || core.Untracked(v.cx, v.cx.Env().OS) != core.OSAndroid || !v.hasTextCaret() || v.touch.hideCaretHandle {
		return false
	}
	return true
}

func (v *rv) setHideCaretHandle(hide bool) {
	if v.touch.hideCaretHandle == hide {
		return
	}
	v.touch.hideCaretHandle = hide
	v.bumpTouch()
}

func (v *rv) stopCaretEdge() {
	if v.touch.caretEdgeStop != nil {
		v.touch.caretEdgeStop()
		v.touch.caretEdgeStop = nil
	}
}

func (v *rv) clearTouchInteraction() {
	v.stopCaretEdge()
	v.touch.drag = nil
	v.touch.caretDrag = nil
	v.touch.hasSweep = false
	v.touch.hasCaretSweep = false
	v.touch.sweeping = false
	v.touch.menuOnLift = false
	v.hideLoupe()
	v.closeEditMenu()
}

// touchFollow reconciles touch state when the session state changes: any change to a different selection drops the touch selection, its handles and a stale menu.
func (v *rv) touchFollow(docChanged bool) {
	sel := v.s.State().Selection
	if docChanged && !v.touch.draggingCaret {
		v.forgetTap()
		v.setHideCaretHandle(true)
	}
	if v.touch.hasRange && (v.touch.from != sel.From() || v.touch.to != sel.To()) {
		v.touch.hasRange = false
		v.touch.drag = nil
		v.touch.hasSweep = false
		v.touch.sweeping = false
		v.hideLoupe()
		v.bumpTouch()
	}
	if v.touch.caretDrag != nil && !v.touch.draggingCaret {
		t, isText := sel.(*TextSelection)
		if docChanged || !isText || !t.Empty() || sel.Head() != v.touch.caretDrag.head {
			wasActive := v.touch.caretDrag.active
			v.stopCaretEdge()
			v.touch.caretDrag = nil
			if wasActive && !v.touch.hasSweep && !v.touch.hasCaretSweep {
				v.hideLoupe()
			}
		}
	}
	if v.touch.hasCaretSweep && !sel.Empty() {
		v.touch.hasCaretSweep = false
	}
	stale := false
	switch v.touch.menu.kind {
	case menuSelection:
		stale = v.touch.menu.from != sel.From() || v.touch.menu.to != sel.To()
	case menuCaret:
		stale = !sel.Empty() || v.touch.menu.from != sel.Head()
	}
	if stale {
		v.closeEditMenu()
	} else if v.touch.menu.kind != menuClosed && v.touch.menu.editable != v.s.Editable() {
		v.openEditMenu()
	}
}

func (v *rv) forgetTap() {
	v.touch.hasLastTap = false
	v.touch.tapCount = 0
}

// tap handles a tap on a touch screen: single tap places the caret (or reopens the edit menu on the current touch selection / toggles it on the caret), double tap selects a word and triple tap selects the textblock.
func (v *rv) tap(pt, page core.Point, mods core.Modifiers, clicks int) {
	if v.touch.dragged {
		v.touch.dragged = false
		return
	}
	now := v.cx.Now()
	var n int
	if v.touch.hasLastTap {
		if now.Sub(v.touch.lastTapAt) <= doubleTapWindow && nearPoint(v.touch.lastTap, page, doubleTapSlop) {
			v.touch.tapCount = min(v.touch.tapCount+1, 3)
			n = max(clicks, v.touch.tapCount)
		} else {
			v.touch.tapCount = 1
			n = 1
		}
	} else {
		v.touch.tapCount = max(min(clicks, 3), 1)
		n = v.touch.tapCount
	}
	v.touch.hasLastTap, v.touch.lastTap, v.touch.lastTapAt = true, page, now
	if n >= 3 {
		v.forgetTap()
	}
	if n >= 2 {
		v.pressDown(pt, n, mods)
		v.takeTouchSelection()
		return
	}
	// A tap on the active touch selection or on one of its handles reopens the edit menu.
	if from, to, ok := v.touchRange(); ok {
		onHandle := false
		for _, edge := range []handleEdge{edgeStart, edgeEnd} {
			if b, ok := v.handleAt(edge); ok && rectContains(b, pt, 0) {
				onHandle = true
				break
			}
		}
		inside := false
		for _, r := range v.rangeRects(from, to) {
			if rectContains(r, pt, 0) {
				inside = true
				break
			}
		}
		if !inside {
			if pos, ok := v.PosAtCoords(float64(pt.X), float64(pt.Y)); ok && pos > from && pos < to {
				inside = true
			}
		}
		if onHandle || inside {
			v.openEditMenu()
			return
		}
	}
	stBefore := v.s.State()
	selBefore := stBefore.Selection
	_, wasText := selBefore.(*TextSelection)
	hadCaret := v.focused.GetUntracked() && selBefore.Empty() && wasText
	beforeHead := selBefore.Head()
	wasOpen := v.touch.menu.kind != menuClosed

	v.closeEditMenu()
	v.setHideCaretHandle(false)
	v.pressDown(pt, 1, mods)

	// A tap on the caret toggles its edit menu, matching native inputs.
	selNow := v.s.State().Selection
	if !wasOpen && hadCaret && selNow.Empty() && selNow.Head() == beforeHead {
		v.openEditMenu()
	}
}

// longPress selects the word (or selectable leaf) under the finger, or places the caret on blank space, arms a word-by-word sweep or caret drag, and opens the edit menu on lift.
func (v *rv) longPress(pt, page core.Point) {
	// Focus is applied after layout. Queue it during the long press, while
	// user activation still lets a confined editor take focus.
	defer v.sinkRef.Focus()
	v.forgetTap()
	v.stopCaretEdge()
	v.touch.caretDrag = nil
	v.touch.pressPage = page
	x, y := float64(pt.X), float64(pt.Y)
	st := v.s.State()
	doc := st.Doc

	var sel Selection
	var hasWord bool
	var wordFrom, wordTo int
	if l := v.leafAt(x, y); l != nil && isNodeSelectable(l.nowNode) {
		sel = NodeSelectionAt(doc, l.pos)
	} else {
		pos, ok := v.PosAtCoords(x, y)
		if !ok {
			return
		}
		if a, z, ok := v.wordUnder(pt, pos); ok {
			sel = TextSelectionAt(doc, a, z)
			hasWord, wordFrom, wordTo = true, a, z
		} else {
			sel = NewTextSelection(doc.Resolve(pos), nil)
		}
	}
	v.closeEditMenu()
	if !sel.Empty() {
		v.touch.hasRange, v.touch.from, v.touch.to = true, sel.From(), sel.To()
	} else {
		v.touch.hasRange = false
	}
	v.touch.drag = nil
	v.touch.hasSweep, v.touch.sweepFrom, v.touch.sweepTo = hasWord, wordFrom, wordTo
	v.touch.hasCaretSweep = false
	v.touch.menuOnLift = true
	v.touch.hideCaretHandle = false
	v.dispatchPointerSelection(st, sel)
	// Re-sync range in case a plugin adjusted the selection.
	after := v.s.State().Selection
	if !after.Empty() {
		v.touch.hasRange, v.touch.from, v.touch.to = true, after.From(), after.To()
	} else {
		v.touch.hasRange = false
		if _, isText := after.(*TextSelection); isText && v.s.Editable() {
			v.touch.hasCaretSweep = true
		}
	}
	if caret, hasCaret := v.caretAt(after.Head()); hasCaret {
		v.showLoupe(page, caret, true)
	}
	v.bumpTouch()
}

// wordUnder returns the word (or inline leaf) at pos when pt lands on it, rejecting whitespace and blank space past a line's end.
func (v *rv) wordUnder(pt core.Point, pos int) (int, int, bool) {
	doc := v.s.State().Doc
	r := doc.Resolve(pos)
	if !r.Parent().InlineContent() {
		return 0, 0, false
	}
	a, z := v.wordAt(pt, pos)
	if a >= z {
		return 0, 0, false
	}
	text := doc.TextBetween(a, z, "", "￼")
	allSpace := true
	for _, ch := range text {
		if !unicode.IsSpace(ch) {
			allSpace = false
			break
		}
	}
	if allSpace {
		return 0, 0, false
	}
	for _, box := range v.rangeRects(a, z) {
		if rectContains(box, pt, wordSlop) {
			return a, z, true
		}
	}
	return 0, 0, false
}

// takeTouchSelection records the current selection as a touch selection and opens the edit menu.
func (v *rv) takeTouchSelection() {
	sel := v.s.State().Selection
	if !sel.Empty() {
		v.touch.hasRange, v.touch.from, v.touch.to = true, sel.From(), sel.To()
	} else {
		v.touch.hasRange = false
	}
	v.bumpTouch()
	v.openEditMenu()
}

// sweepArmed reports whether a move to page sweeps on from a long press: its finger has left where it pressed. The content moving under a finger held still, as when the keyboard the press brings up scrolls the page, sweeps nothing.
func (v *rv) sweepArmed(page core.Point) bool {
	return v.touch.hasSweep && !nearPoint(v.touch.pressPage, page, sweepSlop)
}

// caretSweepArmed reports whether a move to page drags the caret placed by a blank-space long press.
func (v *rv) caretSweepArmed(page core.Point) bool {
	return v.touch.hasCaretSweep && !nearPoint(v.touch.pressPage, page, caretDragSlop)
}

// caretPickupArmed reports whether a finger landing at content point pt can pick up the collapsed caret directly.
func (v *rv) caretPickupArmed(pt core.Point) bool {
	if !v.hasTextCaret() {
		return false
	}
	caret, ok := v.caretAt(v.s.State().Selection.Head())
	return ok && rectContains(caretHitBox(caret), pt, 0)
}

func (v *rv) touchDown() {
	v.touch.dragged = false
	v.touch.hasSweep = false
	v.touch.hasCaretSweep = false
	v.touch.sweeping = false
	v.touch.menuOnLift = false
	if v.touch.caretDrag == nil || !v.touch.caretDrag.active {
		v.hideLoupe()
	}
}

func (v *rv) touchUp() {
	// A sweep extends the word of a long press while its finger stays down: a later touch scrolls or taps. The press also ends as the sweep takes its touch.
	draggingCaret := v.touch.caretDrag != nil && v.touch.caretDrag.active
	if !v.touch.sweeping && !draggingCaret {
		v.touch.hasSweep = false
		v.touch.hasCaretSweep = false
		v.hideLoupe()
	}
	open := v.touch.menuOnLift && !v.touch.sweeping && !draggingCaret
	v.touch.menuOnLift = false
	if open {
		v.openEditMenu()
	}
}

func (v *rv) grantContentResponder(e core.ResponderEvent) {
	switch {
	case v.sweepArmed(e.PagePosition):
		v.beginSweep()
		v.sweepTo(e.PagePosition)
	case v.caretSweepArmed(e.PagePosition):
		v.beginLongPressCaretDrag(e.PagePosition)
	default:
		v.armCaretPickup(e.PagePosition)
	}
}

func (v *rv) moveContentResponder(e core.ResponderEvent) {
	if v.touch.caretDrag != nil {
		v.moveCaretDrag(e.PagePosition)
		return
	}
	if v.touch.sweeping {
		v.sweepTo(e.PagePosition)
		return
	}
	if v.sweepArmed(e.PagePosition) {
		v.beginSweep()
		v.sweepTo(e.PagePosition)
		return
	}
	if v.caretSweepArmed(e.PagePosition) {
		v.beginLongPressCaretDrag(e.PagePosition)
	}
}

func (v *rv) releaseContentResponder() {
	if v.touch.caretDrag != nil {
		v.endCaretDrag(false)
		return
	}
	if v.touch.sweeping {
		v.endSweep()
	}
}

func (v *rv) terminateContentResponder() {
	if v.touch.caretDrag != nil {
		v.endCaretDrag(true)
		return
	}
	if v.touch.sweeping {
		v.endSweep()
	}
}

func (v *rv) newCaretDrag(page core.Point, direct, fromHandle, active bool) *caretDrag {
	head := v.s.State().Selection.Head()
	caret, _ := v.caretAt(head)
	box, _ := v.content.Bounds()
	vsBox, hasVS := v.vs.Bounds()
	scrollY := v.scrollY.GetUntracked()
	vsTop := box.Origin.Y + scrollY
	contentOffsetY := core.Points(0)
	if hasVS {
		vsTop = vsBox.Origin.Y
		contentOffsetY = box.Origin.Y + scrollY - vsBox.Origin.Y
	}
	return &caretDrag{
		anchor:         core.Point{X: core.Points(caret.X), Y: core.Points(caret.Y + caret.Height/2)},
		origin:         page,
		vsTop:          vsTop,
		scrollY:        scrollY,
		contentOffsetY: contentOffsetY,
		lastPage:       page,
		head:           head,
		direct:         direct,
		fromHandle:     fromHandle,
		active:         active,
	}
}

func (v *rv) armCaretPickup(page core.Point) {
	if !v.hasTextCaret() {
		return
	}
	v.stopCaretEdge()
	v.touch.caretDrag = v.newCaretDrag(page, false, false, false)
}

func (v *rv) beginLongPressCaretDrag(page core.Point) {
	v.stopCaretEdge()
	v.touch.hasCaretSweep = false
	v.touch.menuOnLift = false
	v.closeEditMenu()
	v.setHideCaretHandle(false)
	d := v.newCaretDrag(page, true, false, true)
	d.moved = true
	v.touch.caretDrag = d
	v.caretDragTo(page)
}

func (v *rv) beginCaretHandleDrag(page core.Point) {
	if !v.hasTextCaret() {
		return
	}
	v.stopCaretEdge()
	menuWasOpen := v.touch.menu.kind != menuClosed
	v.closeEditMenu()
	v.setHideCaretHandle(false)
	d := v.newCaretDrag(page, false, true, true)
	d.menuWasOpen = menuWasOpen
	v.touch.caretDrag = d
	if caret, ok := v.caretAt(d.head); ok {
		v.showLoupe(page, caret, true)
	}
}

func (v *rv) moveCaretDrag(page core.Point) {
	d := v.touch.caretDrag
	if d == nil {
		return
	}
	d.lastPage = page
	if !d.active {
		if nearPoint(d.origin, page, caretDragSlop) {
			return
		}
		d.active = true
		d.moved = true
		v.content.CancelPress()
		v.closeEditMenu()
		v.setHideCaretHandle(false)
	}
	v.caretDragTo(page)
}

func (v *rv) caretDragPoint(d *caretDrag, page core.Point) (core.Point, bool) {
	box, hasBox := v.content.Bounds()
	vsBox, hasVS := v.vs.Bounds()
	if !hasBox && !hasVS {
		return core.Point{}, false
	}
	scrollY := v.scrollY.GetUntracked()
	if d.direct {
		originX := box.Origin.X
		originY := box.Origin.Y
		if hasVS {
			originY = vsBox.Origin.Y + d.contentOffsetY - scrollY
		}
		return core.Point{X: page.X - originX, Y: page.Y - originY}, true
	}
	scrolled := scrollY - d.scrollY
	if hasVS {
		scrolled += d.vsTop - vsBox.Origin.Y
	} else {
		scrolled += d.vsTop - (box.Origin.Y + scrollY)
	}
	return core.Point{
		X: d.anchor.X + (page.X - d.origin.X),
		Y: d.anchor.Y + (page.Y - d.origin.Y) + scrolled,
	}, true
}

func (v *rv) caretDragTo(page core.Point) {
	d := v.touch.caretDrag
	if d == nil || !d.active {
		return
	}
	d.lastPage = page
	if !d.moved && !nearPoint(d.origin, page, caretDragSlop) {
		d.moved = true
	}
	at, ok := v.caretDragPoint(d, page)
	if !ok {
		return
	}
	pos, ok := v.PosAtCoords(float64(at.X), float64(at.Y))
	if !ok {
		v.showLoupe(page, Rect2{}, false)
		v.scheduleCaretEdge()
		return
	}
	st := v.s.State()
	if st.Selection.Empty() && st.Selection.Head() == pos {
		d.head = pos
		caret, hasCaret := v.caretAt(pos)
		v.showLoupe(page, caret, hasCaret)
		v.scheduleCaretEdge()
		return
	}
	d.head = pos
	d.moved = true
	v.touch.draggingCaret = true
	v.s.Dispatch(st.Tr().SetSelection(NewTextSelection(st.Doc.Resolve(pos), nil)).ScrollIntoView())
	v.touch.draggingCaret = false
	if v.touch.caretDrag != nil {
		v.touch.caretDrag.head = v.s.State().Selection.Head()
	}
	caret, hasCaret := v.caretAt(v.s.State().Selection.Head())
	v.showLoupe(page, caret, hasCaret)
	v.scheduleCaretEdge()
}

func (v *rv) caretEdgeSpeed() float64 {
	d := v.touch.caretDrag
	if d == nil || !d.active {
		return 0
	}
	vsBox, ok := v.vs.Bounds()
	if !ok {
		return 0
	}
	height := float64(v.viewport.GetUntracked().Height)
	if height <= 0 {
		return 0
	}
	y := float64(d.lastPage.Y - vsBox.Origin.Y)
	over, dir := 0.0, 0.0
	switch {
	case y < edgeZone:
		over, dir = edgeZone-y, -1
	case y > height-edgeZone:
		over, dir = y-(height-edgeZone), 1
	default:
		return 0
	}
	return dir * (edgeMin + (edgeMax-edgeMin)*min(over/edgeRamp, 1))
}

func (v *rv) scheduleCaretEdge() {
	if v.touch.caretEdgeStop == nil && v.caretEdgeSpeed() != 0 {
		v.touch.caretEdgeStop = v.cx.AfterFunc(edgeTick, v.caretEdgeTick)
	}
}

func (v *rv) caretEdgeTick() {
	v.touch.caretEdgeStop = nil
	d := v.touch.caretDrag
	if d == nil || !d.active || !v.focused.GetUntracked() {
		return
	}
	speed := v.caretEdgeSpeed()
	if speed == 0 {
		return
	}
	curY := float64(v.scrollY.GetUntracked())
	y := curY + speed
	if box, ok := v.content.Frame(); ok {
		y = min(y, float64(box.Size.Height)-float64(v.viewport.GetUntracked().Height))
	}
	y = max(y, 0)
	if core.Points(y) == v.scrollY.GetUntracked() {
		return
	}
	v.vs.ScrollTo(core.Point{Y: core.Points(y)}, false)
	v.scrollY.Set(core.Points(y))
	v.caretDragTo(d.lastPage)
}

func (v *rv) endCaretDrag(terminated bool) {
	d := v.touch.caretDrag
	if d == nil {
		return
	}
	v.stopCaretEdge()
	v.touch.caretDrag = nil
	if !d.active {
		return
	}
	v.forgetTap()
	v.touch.dragged = true
	v.hideLoupe()
	_ = terminated
}

func (v *rv) liftCaretHandle(page core.Point) {
	d := v.touch.caretDrag
	if d == nil {
		return
	}
	tapped := !d.moved && nearPoint(d.origin, page, sweepSlop)
	menuWasOpen := d.menuWasOpen
	v.endCaretDrag(false)
	if tapped && !menuWasOpen {
		v.openEditMenu()
	}
}

func (v *rv) beginSweep() {
	v.touch.sweeping = true
	v.touch.menuOnLift = false
	v.closeEditMenu()
}

func (v *rv) sweepTo(page core.Point) {
	if !v.touch.hasSweep {
		return
	}
	origin, ok := v.content.Bounds()
	if !ok {
		return
	}
	at := core.Point{X: page.X - origin.Origin.X, Y: page.Y - origin.Origin.Y}
	pos, ok := v.PosAtCoords(float64(at.X), float64(at.Y))
	if !ok {
		v.showLoupe(page, Rect2{}, false)
		return
	}
	st := v.s.State()
	doc := st.Doc
	r := doc.Resolve(pos)
	a, z := pos, pos
	if r.Parent().InlineContent() {
		wa, wz := v.wordAt(at, pos)
		if wa < wz {
			a, z = wa, wz
		}
	}
	anchor, head := sweepSelection(v.touch.sweepFrom, v.touch.sweepTo, a, z)
	sel := TextSelectionBetween(doc.Resolve(anchor), doc.Resolve(head), 0)
	if sel.From() == st.Selection.From() && sel.To() == st.Selection.To() {
		caret, hasCaret := v.caretAt(st.Selection.Head())
		v.showLoupe(page, caret, hasCaret)
		return
	}
	v.touch.hasRange, v.touch.from, v.touch.to = true, sel.From(), sel.To()
	v.s.Dispatch(st.Tr().SetSelection(sel).ScrollIntoView())
	caret, hasCaret := v.caretAt(v.s.State().Selection.Head())
	v.showLoupe(page, caret, hasCaret)
	v.bumpTouch()
}

func (v *rv) endSweep() {
	swept := v.touch.hasSweep
	v.touch.sweeping = false
	v.touch.hasSweep = false
	v.hideLoupe()
	if swept {
		v.takeTouchSelection()
	}
}

// endCaret returns the caret box at edge of the active touch selection in content coordinates.
func (v *rv) endCaret(edge handleEdge) (Rect2, bool) {
	from, to, ok := v.touchRange()
	if !ok {
		return Rect2{}, false
	}
	doc := v.s.State().Doc
	var pos int
	if edge == edgeStart {
		pos = v.hiddenRanges().shown(SelectionNear(doc.Resolve(from), 1).From())
	} else {
		pos = v.hiddenRanges().shown(SelectionNear(doc.Resolve(to), -1).To())
	}
	return v.caretAt(pos)
}

func (v *rv) handleAt(edge handleEdge) (Rect2, bool) {
	if !v.focused.GetUntracked() || !v.hasTextHandles() {
		return Rect2{}, false
	}
	caret, ok := v.endCaret(edge)
	if !ok {
		return Rect2{}, false
	}
	return handleBox(edge, caret), true
}

// handleUnder is the handle a finger that landed at page on edge's takes: the other one where the two overlap, as around a short word, and its middle is nearer.
func (v *rv) handleUnder(edge handleEdge, page core.Point) handleEdge {
	other := edgeStart
	if edge == edgeStart {
		other = edgeEnd
	}
	origin, ok := v.content.Bounds()
	mine, ok1 := v.handleAt(edge)
	its, ok2 := v.handleAt(other)
	at := core.Point{X: page.X - origin.Origin.X, Y: page.Y - origin.Origin.Y}
	if !ok || !ok1 || !ok2 || !rectContains(its, at, 0) {
		return edge
	}
	from := func(r Rect2) float64 {
		return math.Hypot(r.X+r.Width/2-float64(at.X), r.Y+r.Height/2-float64(at.Y))
	}
	if from(its) < from(mine) {
		return other
	}
	return edge
}

func (v *rv) beginHandleDrag(edge handleEdge, page core.Point) {
	from, to, ok := v.touchRange()
	if !ok {
		return
	}
	caret, ok := v.endCaret(edge)
	if !ok {
		return
	}
	doc := v.s.State().Doc
	var fixed int
	if edge == edgeStart {
		fixed = v.hiddenRanges().shown(SelectionNear(doc.Resolve(to), -1).Head())
	} else {
		fixed = SelectionNear(doc.Resolve(from), 1).Head()
	}
	v.closeEditMenu()
	box, _ := v.content.Bounds()
	v.touch.drag = &handleDrag{
		fixed:  fixed,
		anchor: core.Point{X: core.Points(caret.X), Y: core.Points(caret.Y + caret.Height/2)},
		origin: page,
		top:    box.Origin.Y,
	}
	v.showLoupe(page, caret, true)
	v.bumpTouch()
}

func (v *rv) showLoupe(page core.Point, caret Rect2, hasCaret bool) {
	var c core.Bounds
	if hasCaret {
		if box, ok := v.content.Bounds(); ok {
			c = core.Bounds{
				Origin: core.Point{X: box.Origin.X + core.Points(caret.X), Y: box.Origin.Y + core.Points(caret.Y)},
				Size:   core.Size{Width: core.Points(max(caret.Width, stemWidth)), Height: core.Points(caret.Height)},
			}
		}
	}
	v.touch.loupe = true
	v.content.ShowTextLoupe(page, c)
}

func (v *rv) hideLoupe() {
	if !v.touch.loupe {
		return
	}
	v.touch.loupe = false
	v.content.HideTextLoupe()
}

func (v *rv) handleDragTo(page core.Point) {
	if v.touch.drag == nil {
		return
	}
	drag := *v.touch.drag
	box, _ := v.content.Bounds()
	scrolled := drag.top - box.Origin.Y
	at := core.Point{
		X: drag.anchor.X + (page.X - drag.origin.X),
		Y: drag.anchor.Y + (page.Y - drag.origin.Y) + scrolled,
	}
	pos, ok := v.PosAtCoords(float64(at.X), float64(at.Y))
	if !ok {
		v.showLoupe(page, Rect2{}, false)
		return
	}
	anchor, head, ok := handleSelection(drag.fixed, pos)
	if !ok {
		caret, hasCaret := v.caretAt(pos)
		v.showLoupe(page, caret, hasCaret)
		return
	}
	st := v.s.State()
	sel := TextSelectionBetween(st.Doc.Resolve(anchor), st.Doc.Resolve(head), 0)
	from, to := sel.From(), sel.To()
	if from == to {
		caret, hasCaret := v.caretAt(pos)
		v.showLoupe(page, caret, hasCaret)
		return
	}
	if curFrom, curTo, has := v.touchRange(); has && curFrom == from && curTo == to {
		caret, hasCaret := v.caretAt(sel.Head())
		v.showLoupe(page, caret, hasCaret)
		return
	}
	v.touch.hasRange, v.touch.from, v.touch.to = true, from, to
	v.s.Dispatch(st.Tr().SetSelection(sel).ScrollIntoView())
	drag.moved = true
	v.touch.drag = &drag
	caret, hasCaret := v.caretAt(v.s.State().Selection.Head())
	v.showLoupe(page, caret, hasCaret)
	v.bumpTouch()
}

// liftHandle ends the touch of a handle at page. One that dragged nothing is a tap of the text under the handle, as the last of a triple tap on a word its handles cover.
func (v *rv) liftHandle(page core.Point) {
	drag := v.touch.drag
	origin, ok := v.content.Bounds()
	if drag == nil || drag.moved || !ok || !nearPoint(drag.origin, page, sweepSlop) {
		v.endHandleDrag()
		return
	}
	v.touch.drag = nil
	v.hideLoupe()
	v.bumpTouch()
	v.touch.dragged = false
	v.tap(core.Point{X: page.X - origin.Origin.X, Y: page.Y - origin.Origin.Y}, page, core.Modifiers{}, 1)
	v.touch.dragged = true
}

func (v *rv) endHandleDrag() {
	if v.touch.drag == nil {
		return
	}
	v.touch.drag = nil
	v.touch.dragged = true
	v.hideLoupe()
	v.bumpTouch()
	v.openEditMenu()
}

// visibleSelectionBox returns the selection's box in content coordinates clamped to the viewport.
func (v *rv) visibleSelectionBox() (Rect2, bool) {
	b, ok := v.SelectionRect()
	if !ok {
		return Rect2{}, false
	}
	top := float64(v.scrollY.GetUntracked())
	height := float64(v.viewport.GetUntracked().Height)
	if height <= 0 {
		return b, true
	}
	y0 := max(b.Y, top)
	y1 := min(b.Y+b.Height, top+height)
	if y1 <= y0 {
		return b, true
	}
	return Rect2{X: b.X, Y: y0, Width: b.Width, Height: y1 - y0}, true
}

// openEditMenu opens the platform's touch edit menu on the sink clear of the selection (including handle knobs when handles show) or at the caret.
func (v *rv) openEditMenu() {
	st := v.s.State()
	sel := st.Selection
	hasSelection := !sel.Empty()
	var menu editMenuState
	var bounds Rect2
	var ok bool
	if hasSelection {
		bounds, ok = v.visibleSelectionBox()
		if ok && v.hasTextHandles() {
			bounds = menuBoundsAroundHandles(bounds)
		}
		menu = editMenuState{kind: menuSelection, from: sel.From(), to: sel.To()}
	} else {
		bounds, ok = v.caretAt(sel.Head())
		if ok && v.hasInsertionHandleUntracked() {
			bounds = menuBoundsAboveCaretHandle(bounds)
		}
		menu = editMenuState{kind: menuCaret, from: sel.Head()}
	}
	origin, have := v.content.Bounds()
	if !ok || !have {
		return
	}
	actions := menuActions(hasSelection, v.s.Editable(), allSelected(st))
	if actions == 0 {
		v.closeEditMenu()
		return
	}
	page := core.Bounds{
		Origin: core.Point{X: origin.Origin.X + core.Points(bounds.X), Y: origin.Origin.Y + core.Points(bounds.Y)},
		Size:   core.Size{Width: core.Points(bounds.Width), Height: core.Points(bounds.Height)},
	}
	menu.editable = v.s.Editable()
	v.touch.menu = menu
	v.sinkRef.OpenEditMenu(page, actions)
}

func (v *rv) closeEditMenu() {
	if v.touch.menu.kind == menuClosed {
		return
	}
	v.touch.menu = editMenuState{kind: menuClosed}
	v.sinkRef.CloseEditMenu()
}

// editAction runs an action from the system's edit menu or undo manager.
func (v *rv) editAction(act core.EditAction) {
	v.touch.menu = editMenuState{kind: menuClosed}
	switch act {
	case core.EditCopy:
		v.copy()
	case core.EditCut:
		v.cut()
	case core.EditUndo:
		if v.s.Editable() {
			v.s.Run(Undo)
		}
	case core.EditRedo:
		if v.s.Editable() {
			v.s.Run(Redo)
		}
	case core.EditSelectAll:
		v.s.Run(SelectAll)
		v.takeTouchSelection()
	}
}

// handles renders the draggable start and end knobs while a touch text selection is active, and the Android insertion handle under a collapsed caret.
func (v *rv) handles() core.Node {
	shown := func() bool {
		v.rev.Get()
		v.touch.rev.Get()
		return v.focused.Get() && v.hasTextHandles()
	}
	return core.Group{
		core.Show{When: shown, Then: func(cx *core.Scope) core.Node {
			return core.Group{v.handleView(cx, edgeStart), v.handleView(cx, edgeEnd)}
		}},
		core.Show{When: v.hasInsertionHandle, Then: func(cx *core.Scope) core.Node {
			cx.Cleanup(func() {
				if v.touch.caretDrag != nil && v.touch.caretDrag.fromHandle {
					v.endCaretDrag(true)
				}
			})
			return v.caretHandleView(cx)
		}},
	}
}

func (v *rv) caretHandleView(cx *core.Scope) core.Node {
	type boxState struct {
		r  Rect2
		ok bool
	}
	at := core.NewMemo(cx, func() boxState {
		v.rev.Get()
		v.geo.Get()
		v.touch.rev.Get()
		if !v.hasTextCaret() {
			return boxState{}
		}
		caret, ok := v.caretAt(v.s.State().Selection.Head())
		if !ok {
			return boxState{}
		}
		return boxState{caretHandleBox(caret), true}
	})
	stem := core.View{
		Class:         v.p.Classes.SelectionHandle,
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			return v.looks.Get().SelectionHandle.Merge(core.Style{Width: core.Pt(stemWidth), Height: core.Pt(4), CornerRadius: stemWidth / 2})
		},
	}
	knob := core.View{
		Class:         v.p.Classes.SelectionHandle,
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			return core.Style{Width: core.Pt(knobSize), Height: core.Pt(knobSize), CornerRadius: knobSize / 2}.Merge(v.looks.Get().SelectionHandle)
		},
	}
	return core.View{
		TestID:  "rich-editor-caret-handle",
		HitSlop: core.Edges{Left: handleSlop, Right: handleSlop, Bottom: handleSlop},
		StyleFunc: func() core.Style {
			s := at.Get()
			st := core.Style{
				Position:       core.Absolute,
				Left:           core.Pt(core.Points(s.r.X)),
				Top:            core.Pt(core.Points(s.r.Y)),
				Width:          core.Pt(handleWidth),
				Height:         core.Pt(knobRoom),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyStart,
				PhysicalEdges:  core.PhysicalEdges{Inset: core.SideLeft | core.SideRight},
			}
			if !s.ok {
				st.Opacity = core.Alpha(0)
			}
			return st
		},
		Responder: &core.Responder{
			Claims:      []core.TouchClaim{{Ask: func(core.ResponderEvent) bool { return at.GetUntracked().ok }}},
			Keep:        true,
			OnGrant:     func(e core.ResponderEvent) { v.beginCaretHandleDrag(e.PagePosition) },
			OnMove:      func(e core.ResponderEvent) { v.moveCaretDrag(e.PagePosition) },
			OnRelease:   func(e core.ResponderEvent) { v.liftCaretHandle(e.PagePosition) },
			OnTerminate: func(core.ResponderEvent) { v.endCaretDrag(true) },
		},
		Children: []core.Node{stem, knob},
	}
}

func (v *rv) handleView(cx *core.Scope, edge handleEdge) core.Node {
	id := "rich-editor-selection-handle-end"
	if edge == edgeStart {
		id = "rich-editor-selection-handle-start"
	}
	type boxState struct {
		r  Rect2
		ok bool
	}
	at := core.NewMemo(cx, func() boxState {
		v.rev.Get()
		v.geo.Get()
		v.touch.rev.Get()
		r, ok := v.handleAt(edge)
		return boxState{r, ok}
	})
	knob := core.View{
		Class:         v.p.Classes.SelectionHandle,
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			return core.Style{Width: core.Pt(knobSize), Height: core.Pt(knobSize), CornerRadius: knobSize / 2}.Merge(v.looks.Get().SelectionHandle)
		},
	}
	slot := core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         core.Style{Height: core.Pt(knobRoom), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children:      []core.Node{knob},
	}
	// The stem runs along the selected text's edge, in the knob's color.
	stem := core.View{
		Class:         v.p.Classes.SelectionHandle,
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			return v.looks.Get().SelectionHandle.Merge(core.Style{Width: core.Pt(stemWidth), Height: core.Pct(100), CornerRadius: stemWidth / 2})
		},
	}
	line := core.View{
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			h := max(at.Get().r.Height-knobRoom, 0)
			return core.Style{Height: core.Pt(core.Points(h)), AlignItems: core.AlignCenter}
		},
		Children: []core.Node{stem},
	}
	kids := []core.Node{line, slot}
	slop := core.Edges{Right: handleSlop, Bottom: handleSlop}
	if edge == edgeStart {
		kids = []core.Node{slot, line}
		slop = core.Edges{Top: handleSlop, Left: handleSlop}
	}
	return core.View{
		TestID: id,
		// A finger finds a handle a little past its knob, away from the
		// other handle, which a short selection brings close.
		HitSlop: slop,
		StyleFunc: func() core.Style {
			s := at.Get()
			st := core.Style{
				Position:      core.Absolute,
				Left:          core.Pt(core.Points(s.r.X)),
				Top:           core.Pt(core.Points(s.r.Y)),
				Width:         core.Pt(handleWidth),
				Height:        core.Pt(core.Points(max(s.r.Height, knobRoom))),
				PhysicalEdges: core.PhysicalEdges{Inset: core.SideLeft | core.SideRight},
			}
			if !s.ok {
				st.Opacity = core.Alpha(0)
			}
			return st
		},
		Responder: &core.Responder{
			Claims:      []core.TouchClaim{{Ask: func(core.ResponderEvent) bool { return at.GetUntracked().ok }}},
			Keep:        true,
			OnGrant:     func(e core.ResponderEvent) { v.beginHandleDrag(v.handleUnder(edge, e.PagePosition), e.PagePosition) },
			OnMove:      func(e core.ResponderEvent) { v.handleDragTo(e.PagePosition) },
			OnRelease:   func(e core.ResponderEvent) { v.liftHandle(e.PagePosition) },
			OnTerminate: func(core.ResponderEvent) { v.endHandleDrag() },
		},
		Children: kids,
	}
}
