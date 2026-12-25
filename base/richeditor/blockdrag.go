package richeditor

import (
	"sort"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// Block drags are Tiptap's drag handle over ProseMirror's view.dragging:
// the view's handle (View.BlockHandle), or one of the app's through the
// session, carries the block at a position, or the siblings a selection
// covers, to a drop cursor between blocks, and the drop is one undo step.
// Until then nothing of the document or the selection changes, so a drag
// that is cancelled has nothing to take back.

const (
	// previewOffset is the preview's gap to the pointer, as a DragPreview's,
	// and previewHeight how much of what is carried it shows.
	previewOffset = 8
	previewHeight = 240
	// dragBand is how near the viewport's edges a drag scrolls, and
	// dragSpeed how fast at the edge, in points a second, as core's drags.
	dragBand  = 40
	dragSpeed = 640
)

// DragSource is what a handle at pos carries, from to to: the siblings the
// selection covers when pos is in a selection over several, else the block
// at pos, a defining parent standing for its first child, as a list item for
// its paragraph and a fold for its summary line. ok is false where there is no block.
func DragSource(s *State, pos int) (from, to int, ok bool) {
	r := s.Doc.Resolve(pos)
	depth := r.Depth
	if after := r.NodeAfter(); after != nil && after.IsBlock() {
		depth = r.Depth + 1
	}
	if depth == 0 {
		return 0, 0, false
	}
	for depth > 1 {
		parent := r.Node(depth - 1)
		role := detailsRole(parent.Type)
		if role == "details" {
			// Its parts go nowhere without it.
			depth--
			continue
		}
		if r.Index(depth-1) != 0 || role == "content" || !parent.Type.Spec.Defining || parent.Type.Spec.Isolating || tableRole(parent.Type) != "" {
			break
		}
		depth--
	}
	before := func(d int) int {
		if d == r.Depth+1 {
			return r.Pos
		}
		return r.Before(d)
	}
	after := func(d int) int {
		if d == r.Depth+1 {
			return r.Pos + r.NodeAfter().NodeSize()
		}
		return r.After(d)
	}
	from, to = before(depth), after(depth)
	sel := s.Selection
	if _, cells := sel.(*CellSelection); !cells && !sel.Empty() && sel.From() <= pos && pos <= sel.To() {
		if rng := sel.FromPos().BlockRange(sel.ToPos(), nil); rng != nil && rng.Depth == depth-1 && rng.EndIndex()-rng.StartIndex() > 1 {
			return rng.Start(), rng.End(), true
		}
	}
	return from, to, true
}

// MoveBlocks moves the blocks from from to to to target, a position between
// blocks outside them, as one transaction that selects what moved. Where the
// parent there does not take them, as the document a list item, they join the
// list beside target that does, else go in a copy of the parent they had.
func MoveBlocks(from, to, target int) Command {
	return func(s *State, dispatch func(*Transaction)) bool {
		if from < 0 || from >= to || to > s.Doc.Content.Size {
			return false
		}
		p, ok := placeBlocks(s.Doc, from, to, target)
		if !ok {
			return false
		}
		if dispatch == nil {
			return true
		}
		tr := s.Tr().DeleteRange(from, to)
		at := tr.Mapping.Map(p.at, 1)
		if p.at < from {
			at = tr.Mapping.Map(p.at, -1)
		}
		tr.Insert(at, p.content.Content...)
		if tr.Err != nil {
			return false
		}
		start, moved := at, p.content
		if p.wrapped {
			start, moved = at+1, p.content.Child(0).Content
		}
		if moved.ChildCount() == 1 && isNodeSelectable(moved.Child(0)) {
			tr.SetSelection(NodeSelectionAt(tr.Doc, start))
		} else {
			tr.SetSelection(TextSelectionBetween(tr.Doc.Resolve(start), tr.Doc.Resolve(start+moved.Size), 0))
		}
		tr.Origin = OriginDrop
		tr.SetMeta(uiEvent, "drop")
		dispatch(tr.ScrollIntoView())
		return true
	}
}

// acrossEdges keeps a box measured from the left there right to left.
var acrossEdges = core.PhysicalEdges{Margin: core.SideLeft | core.SideRight, Inset: core.SideLeft | core.SideRight}

// blockPlace is where moved blocks go and as what: wrapped says content is
// one copy of the parent they had, holding them.
type blockPlace struct {
	at      int
	content *Fragment
	wrapped bool
}

// placeBlocks is how the blocks from from to to go to target, ok false where
// they do not.
func placeBlocks(doc *Node, from, to, target int) (blockPlace, bool) {
	outside := func(pos int) bool { return pos >= 0 && pos <= doc.Content.Size && (pos < from || pos > to) }
	if !outside(target) {
		return blockPlace{}, false
	}
	content := doc.Slice(from, to, false).Content
	if canDrop(doc, target, content) {
		return blockPlace{at: target, content: content}, true
	}
	r := doc.Resolve(target)
	if r.Parent().InlineContent() || r.TextOffset() != 0 {
		return blockPlace{}, false
	}
	if n := r.NodeAfter(); n != nil && !n.IsLeaf() && canDrop(doc, target+1, content) {
		return blockPlace{at: target + 1, content: content}, outside(target + 1)
	}
	if n := r.NodeBefore(); n != nil && !n.IsLeaf() && canDrop(doc, target-1, content) {
		return blockPlace{at: target - 1, content: content}, outside(target - 1)
	}
	source := doc.Resolve(from)
	if source.Depth == 0 {
		return blockPlace{}, false
	}
	wrapped := FragmentFrom(source.Parent().Copy(content))
	return blockPlace{at: target, content: wrapped, wrapped: true}, source.Parent().Type.ValidContent(content) && canDrop(doc, target, wrapped)
}

// canDrop says the parent at pos, a position between blocks, takes content
// there.
func canDrop(doc *Node, pos int, content *Fragment) bool {
	r := doc.Resolve(pos)
	if r.Parent().InlineContent() || r.TextOffset() != 0 {
		return false
	}
	i := r.Index(r.Depth)
	return r.Parent().CanReplace(i, i, content, 0, -1)
}

// blockDrag is a drag of blocks: what it carries, where the pointer is in the
// surface, and where the blocks would land.
type blockDrag struct {
	from, to int
	// blocks are the carried ones, and width the room they had.
	blocks []*block
	width  float64
	at     *core.Signal[core.Point]
	drop   *core.Signal[dropSpot]
	// stop ends the scrolling near an edge, nil while it does not scroll.
	stop func() bool
}

// dropSpot is a place between blocks and the drop cursor's line there, pos
// negative for nowhere.
type dropSpot struct {
	pos  int
	line Rect2
}

var nowhere = dropSpot{pos: -1}

// pageOrigin is the content box's top left in the surface.
func (v *rv) pageOrigin() (float64, float64, bool) {
	b, ok := v.content.Bounds()
	return float64(b.Origin.X), float64(b.Origin.Y), ok
}

// PageCoordsAtPos implements pageGeometry: CoordsAtPos in surface points.
func (v *rv) PageCoordsAtPos(pos, side int) (Rect2, bool) {
	r, ok := v.CoordsAtPos(pos, side)
	x, y, have := v.pageOrigin()
	if !ok || !have {
		return Rect2{}, false
	}
	r.X, r.Y = r.X+x, r.Y+y
	return r, true
}

// PosAtPageCoords implements pageGeometry.
func (v *rv) PosAtPageCoords(x, y float64) (int, bool) {
	ox, oy, ok := v.pageOrigin()
	if !ok {
		return 0, false
	}
	return v.PosAtCoords(x-ox, y-oy)
}

func (v *rv) dragBlock(pos int, x, y float64) bool {
	v.cancelDrag()
	st := v.s.State()
	if !v.s.Editable() {
		return false
	}
	from, to, ok := DragSource(st, pos)
	if !ok {
		return false
	}
	d := &blockDrag{from: from, to: to, at: core.NewSignal(v.cx, core.Point{}), drop: core.NewSignal(v.cx, nowhere)}
	for _, b := range v.blocksIn(from, to) {
		if r, ok := v.boxOf(b); ok {
			d.blocks, d.width = append(d.blocks, b), max(d.width, r.Width)
		}
	}
	v.cx.Batch(func() {
		v.markCarried(d, true)
		v.blockDrag.Set(d)
		v.dragTo(x, y)
	})
	return true
}

// blocksIn are the sibling blocks from from to to.
func (v *rv) blocksIn(from, to int) []*block {
	first := findBlockAt(v.root, from)
	if first == nil {
		return nil
	}
	kids := first.parent.kids.GetUntracked()
	i := sort.Search(len(kids), func(i int) bool { return kids[i].pos >= from })
	j := sort.Search(len(kids), func(i int) bool { return kids[i].pos >= to })
	return kids[i:j]
}

func (v *rv) markCarried(d *blockDrag, on bool) {
	for _, b := range d.blocks {
		b.carried.Set(on)
	}
}

func (v *rv) dragTo(x, y float64) {
	d := v.blockDrag.GetUntracked()
	if d == nil {
		return
	}
	d.at.Set(core.Point{X: core.Points(x), Y: core.Points(y)})
	v.aimDrag(d)
	if d.stop == nil && v.dragScroll(d) != 0 {
		d.stop = v.cx.AfterFunc(edgeTick, v.dragTick)
	}
}

// aimDrag moves the drop cursor to where the pointer is over the document,
// which may have scrolled or changed under it.
func (v *rv) aimDrag(d *blockDrag) {
	at := d.at.GetUntracked()
	view, ok := v.vs.Bounds()
	if !ok || at.Y < view.Origin.Y || at.Y > view.Origin.Y+view.Size.Height {
		d.drop.Set(nowhere)
		return
	}
	origin, _ := v.content.Bounds()
	top := float64(v.scrollY.GetUntracked()) - v.contentTop()
	spot := v.dropAt(d, float64(at.X-origin.Origin.X), float64(at.Y-view.Origin.Y)+top)
	if spot.line.Y < top || spot.line.Y > top+float64(view.Size.Height) {
		// The line would be out of view, at the far end of a tall block.
		spot = nowhere
	}
	d.drop.Set(spot)
}

// dropAt is where the blocks d carries land when dropped at a point of the
// content box: before or after the innermost block at its height whose parent
// takes them, by the half the point is over, wherever it is across but over a
// table, whose cells take what is over them. Where no parent takes them as
// they are, it is where MoveBlocks finds them a list.
func (v *rv) dropAt(d *blockDrag, x, y float64) dropSpot {
	doc := v.s.State().Doc
	content := doc.Slice(d.from, d.to, false).Content
	spot, ok := v.dropIn(v.root, d, x, y, func(pos int) bool { return canDrop(doc, pos, content) })
	if !ok {
		spot, ok = v.dropIn(v.root, d, x, y, func(pos int) bool { _, ok := placeBlocks(doc, d.from, d.to, pos); return ok })
	}
	if !ok || spot.pos >= d.from && spot.pos <= d.to {
		return nowhere
	}
	return spot
}

// dropIn is dropAt among the blocks in b, ok false where fits takes none of
// their places at the point.
func (v *rv) dropIn(b *block, d *blockDrag, x, y float64, fits func(pos int) bool) (dropSpot, bool) {
	kids := b.kids.GetUntracked()
	if tableRole(b.typ) == "table" {
		for _, k := range kids {
			if r, ok := v.boxOf(k); ok && x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
				return v.dropIn(k, d, x, y, fits)
			}
		}
		return nowhere, false
	}
	// What a closed fold hides has no box, and is its last.
	i := sort.Search(len(kids), func(i int) bool { r, ok := v.boxOf(kids[i]); return !ok || r.Y > y })
	i = max(i-1, 0)
	if i >= len(kids) {
		return nowhere, false
	}
	k := kids[i]
	r, ok := v.boxOf(k)
	if !ok {
		return nowhere, false
	}
	before := dropSpot{pos: k.pos, line: Rect2{X: r.X, Y: r.Y, Width: r.Width}}
	after := dropSpot{pos: k.pos + k.nowNode.NodeSize(), line: Rect2{X: r.X, Y: r.Y + r.Height, Width: r.Width}}
	spot := after
	switch {
	case y < r.Y:
		spot = before
	case y < r.Y+r.Height:
		if k.pos >= d.from && k.pos < d.to {
			// Over itself.
			return nowhere, true
		}
		if in, ok := v.dropIn(k, d, x, y, fits); ok {
			return in, true
		}
		if y < r.Y+r.Height/2 {
			spot = before
		}
	case i+1 < len(kids):
		if next, ok := v.boxOf(kids[i+1]); ok && next.Y-y < y-r.Y-r.Height {
			spot.line = Rect2{X: next.X, Y: next.Y, Width: next.Width}
		}
	}
	return spot, fits(spot.pos)
}

// dragScroll is how far a tick scrolls the document with the pointer near or
// past the viewport's top or bottom edge, the farther the faster.
func (v *rv) dragScroll(d *blockDrag) float64 {
	view, ok := v.vs.Bounds()
	if !ok {
		return 0
	}
	y, height := float64(d.at.GetUntracked().Y-view.Origin.Y), float64(view.Size.Height)
	band := min(dragBand, height/3)
	if band <= 0 {
		return 0
	}
	in := max(0, y-height+band) - max(0, band-y)
	return min(max(in/band, -2), 2) * dragSpeed * edgeTick.Seconds()
}

func (v *rv) dragTick() {
	d := v.blockDrag.GetUntracked()
	if d == nil {
		return
	}
	d.stop = nil
	was := v.scrollY.GetUntracked()
	by := v.dragScroll(d)
	if by == 0 || float64(v.scrollInside(float64(was)+by, v.viewportHeight(), false)) == float64(was) {
		return
	}
	v.aimDrag(d)
	d.stop = v.cx.AfterFunc(edgeTick, v.dragTick)
}

// followDrag keeps a drag on its blocks as trs change the document under it,
// and ends it once they are gone or can no longer be edited.
func (v *rv) followDrag(trs []*Transaction) {
	d := v.blockDrag.GetUntracked()
	if d == nil {
		return
	}
	if !v.s.Editable() {
		v.cancelDrag()
		return
	}
	changed := false
	for _, tr := range trs {
		if tr.DocChanged() {
			changed = true
			d.from, d.to = tr.Mapping.Map(d.from, 1), tr.Mapping.Map(d.to, -1)
		}
	}
	if !changed {
		return
	}
	v.markCarried(d, false)
	if d.blocks = v.blocksIn(d.from, d.to); d.from >= d.to || len(d.blocks) == 0 {
		v.cancelDrag()
		return
	}
	v.markCarried(d, true)
	// Until the next layout the places are the old document's.
	d.drop.Set(nowhere)
}

// cancelDrag ends a drag, leaving the blocks where they are.
func (v *rv) cancelDrag() {
	d := v.blockDrag.GetUntracked()
	if d == nil {
		return
	}
	if d.stop != nil {
		d.stop()
	}
	v.cx.Batch(func() {
		v.markCarried(d, false)
		v.blockDrag.Set(nil)
	})
}

func (v *rv) endDrag() bool {
	d := v.blockDrag.GetUntracked()
	if d == nil {
		return false
	}
	moved := false
	v.cx.Batch(func() {
		v.cancelDrag()
		target := d.drop.GetUntracked().pos
		moved = target >= 0 && v.s.Editable() && v.s.Run(MoveBlocks(d.from, d.to, target))
	})
	return moved
}

// dropCursor is the line where dragged blocks will land.
func (v *rv) dropCursor() core.Node {
	spot := func() dropSpot {
		if d := v.blockDrag.Get(); d != nil {
			return d.drop.Get()
		}
		return nowhere
	}
	return core.Show{When: func() bool { return spot().pos >= 0 }, Then: func(cx *core.Scope) core.Node {
		return core.View{Class: v.p.Classes.DropCursor, TestID: "rich-editor-drop-cursor", PointerEvents: core.PointerEventsNone,
			StyleFunc: func() core.Style {
				l := spot().line
				return core.Style{Position: core.Absolute, PhysicalEdges: acrossEdges, Left: core.Pt(core.Points(l.X)), Top: core.Pt(core.Points(l.Y) - 1),
					Width: core.Pt(core.Points(l.Width)), Height: core.Pt(2)}.Merge(v.looks.Get().DropCursor)
			}}
	}}
}

// dragPreview is what a drag carries, by the pointer: the blocks drawn once
// more, their first previewHeight points. While it is up Escape cancels the
// drag, wherever the keyboard is.
func (v *rv) dragPreview() core.Node {
	look := func() core.Style {
		// The text's look, off the room it has in the editor.
		st := v.looks.Get().Content
		st.Padding, st.Margin, st.Background = core.Edges{}, core.Edges{}, core.Color(0)
		st.Width, st.Height, st.MinWidth, st.MinHeight, st.MaxWidth = core.Length{}, core.Length{}, core.Length{}, core.Length{}, core.Length{}
		return st
	}
	return core.Dynamic(func(cx *core.Scope) core.Node {
		d := v.blockDrag.Get()
		if d == nil {
			return nil
		}
		cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, v.cancelDrag)
		// The document may be laid out again under a resting pointer.
		cx.Effect(func() {
			v.geo.Get()
			cx.Untrack(func() { v.aimDrag(d) })
		})
		kids := core.Untracked(cx, func() []core.Node { return v.previewBlocks(cx, d) })
		rtl := cx.Env().RTL
		return core.Overlay{Topmost: true, PointerEvents: core.PointerEventsNone, TestID: "rich-editor-drag-preview", Class: v.p.Classes.DragPreview,
			AccessibilityElementsHidden: func() bool { return true },
			StyleFunc: func() core.Style {
				at := d.at.Get()
				// After the pointer as the app reads: Left is the right there
				// right to left.
				left := at.X
				if rtl() {
					left = cx.Env().Window().Width - at.X
				}
				return core.Style{Position: core.Absolute, Overflow: core.Hidden, Left: core.Pt(left + previewOffset), Top: core.Pt(at.Y + previewOffset),
					MaxHeight: core.Pt(previewHeight)}.Merge(v.looks.Get().DragPreview)
			},
			// Disabled, the controls of what it shows are no Tab stops.
			Children: []core.Node{core.View{Class: v.p.Classes.Content, Disabled: func() bool { return true }, StyleFunc: look, Children: kids}}}
	})
}

// previewBlocks are copies of the blocks d carries, wrapping where they did:
// as wide as they were, or as their text where that is all they hold, an item
// of a list with the room its marker takes before it.
func (v *rv) previewBlocks(cx *core.Scope, d *blockDrag) []core.Node {
	if len(d.blocks) == 0 {
		return nil
	}
	first, _ := v.boxOf(d.blocks[0])
	room := core.Style{MaxWidth: core.Pt(core.Points(d.width))}
	// Tables and lines take the room they are given.
	fills := func(t *NodeType) bool {
		return tableRole(t) != "" || t.IsBlock() && t.IsLeaf() || v.p.NodeViews[t.Name] != nil && t.IsBlock()
	}
	for _, b := range d.blocks {
		wide := fills(b.typ)
		b.nowNode.Descendants(func(n *Node, _ int, _ *Node, _ int) bool {
			wide = wide || fills(n.Type)
			return !wide
		})
		if wide {
			room.Width = room.MaxWidth
		}
	}
	if p := d.blocks[0].parent; isListType(p.typ) {
		if r, ok := v.boxOf(p); ok {
			left, right := core.Points(first.X-r.X), core.Points(r.X+r.Width-first.X-first.Width)
			room.Margin, room.PhysicalEdges = core.Edges{Left: left, Right: right}, acrossEdges
		}
	}
	var kids []core.Node
	for _, b := range d.blocks {
		if c := v.copyBlock(b, b.parent, first.Y+previewHeight); c != nil {
			c.lead = true
			kids = append(kids, core.View{Style: room, Children: []core.Node{v.blockView(cx, c)}})
		}
	}
	return kids
}

// copyBlock is another block of what b shows, to draw it a second time, and
// what is in it down to end in the content box; nil for one below that.
func (v *rv) copyBlock(b, parent *block, end float64) *block {
	if r, ok := v.boxOf(b); !ok || r.Y > end {
		return nil
	}
	c := v.newBlock(b.nowNode, parent)
	c.pos, c.runs, c.pieces = b.pos, b.runs, b.pieces
	c.rect.Set(b.rect.GetUntracked())
	c.listIndex.Set(b.listIndex.GetUntracked())
	c.decoClass.Set(b.decoClass.GetUntracked())
	if c.open != nil {
		c.open.Set(b.open.GetUntracked())
	}
	var kids []*block
	for _, k := range b.kids.GetUntracked() {
		if k := v.copyBlock(k, c, end); k != nil {
			kids = append(kids, k)
		}
	}
	c.kids.Set(kids)
	return c
}

// handlePos is a position whose DragSource the view's handle carries: the
// selection's start, or before the table around it, whose cells keep theirs.
func handlePos(s *State) int {
	r := s.Selection.FromPos()
	for d := 1; d <= r.Depth; d++ {
		if tableRole(r.Node(d).Type) == "table" {
			return r.Before(d)
		}
	}
	return r.Pos
}

// blockHandle is the handle in the margin before the text, beside the first
// line of the block the selection is in, clear of a fold's marker and a
// task's box, which are the text's.
func (v *rv) blockHandle() core.Node {
	if v.p.BlockHandle == nil {
		return core.Group{}
	}
	type place struct {
		box   Rect2
		shown bool
	}
	at := core.NewMemo(v.cx, func() place {
		v.rev.Get()
		v.geo.Get()
		if !v.s.Editable() {
			return place{}
		}
		box, ok := v.handleRoom()
		return place{box, ok}
	})
	return core.Show{When: func() bool { return at.Get().shown }, Then: func(cx *core.Scope) core.Node {
		return core.View{PointerEvents: core.PointerEventsBoxNone,
			StyleFunc: func() core.Style {
				b := at.Get().box
				return core.Style{Position: core.Absolute, Left: core.Pt(core.Points(b.X)), Top: core.Pt(core.Points(b.Y)), Width: core.Pt(core.Points(b.Width)), Height: core.Pt(core.Points(b.Height)),
					Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, PhysicalEdges: acrossEdges}
			},
			Children: []core.Node{core.View{TestID: "rich-editor-block-handle", Class: v.p.Classes.BlockHandle, NoFocus: true,
				Role: core.RoleButton, LabelFunc: func() string { return locales.For(v.cx).RichEditorMoveBlock() },
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(14), Height: core.Pt(20), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
						Cursor: core.CursorDefault}.Merge(v.looks.Get().BlockHandle)
				},
				// A press on the handle stays there, off the text beside it.
				OnPressDown: func(core.PressEvent) {},
				Responder: &core.Responder{Keep: true,
					Claims: []core.TouchClaim{{OnMove: true, Ask: gripMoved}},
					OnGrant: func(e core.ResponderEvent) {
						v.dragBlock(handlePos(v.s.State()), float64(e.PagePosition.X), float64(e.PagePosition.Y))
					},
					OnMove:      func(e core.ResponderEvent) { v.dragTo(float64(e.PagePosition.X), float64(e.PagePosition.Y)) },
					OnRelease:   func(core.ResponderEvent) { v.endDrag() },
					OnTerminate: func(core.ResponderEvent) { v.cancelDrag() }},
				Children: []core.Node{core.Dynamic(v.p.BlockHandle)}}}}
	}}
}

// handleRoom is the margin beside the first line of what the handle carries,
// before the document's blocks as it reads.
func (v *rv) handleRoom() (Rect2, bool) {
	st := v.s.State()
	from, to, ok := DragSource(st, handlePos(st))
	kids := v.root.kids.GetUntracked()
	if !ok || len(kids) == 0 {
		return Rect2{}, false
	}
	line, ok := Rect2{}, false
	if sel := SelectionFindFrom(st.Doc.Resolve(from), 1, true); sel != nil && sel.Head() < to {
		line, ok = v.coordsAtPos(sel.Head(), false)
	}
	if !ok {
		b := findBlockAt(v.root, from)
		if b == nil {
			return Rect2{}, false
		}
		if line, ok = v.boxOf(b); !ok {
			return Rect2{}, false
		}
		line.Height = min(line.Height, 28)
	}
	box, ok := v.content.Bounds()
	text, have := v.boxOf(kids[0])
	if !ok || !have {
		return Rect2{}, false
	}
	const gap = 2
	out := Rect2{Y: line.Y, Width: text.X - gap, Height: line.Height}
	if core.Untracked(v.cx, v.cx.Env().RTL) {
		out.X = text.X + text.Width + gap
		out.Width = float64(box.Size.Width) - out.X
	}
	return out, true
}
