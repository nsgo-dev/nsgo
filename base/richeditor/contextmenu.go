package richeditor

import (
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// popupMenus reports whether the platform shows Scope.PopupMenu's context
// menus for RichEditor's edit menu: macOS, Windows, Linux, the web, and any
// simulated OS running on the web.
func (v *rv) popupMenus() bool {
	env := v.cx.Env()
	if env.Simulated() {
		return true
	}
	switch core.Untracked(v.cx, env.OS) {
	case core.OSMacOS, core.OSWindows, core.OSLinux, core.OSWeb:
		return true
	}
	return false
}

// iosEditMenu reports whether a pointer secondary click opens the system edit
// menu on the sink (UIEditMenuInteraction on iOS and iPadOS, where
// Scope.PopupMenu has no native form).
func (v *rv) iosEditMenu() bool {
	env := v.cx.Env()
	if env.Simulated() || core.Untracked(v.cx, env.OS) != core.OSIOS {
		return false
	}
	switch core.Untracked(v.cx, env.Idiom) {
	case core.IdiomTV, core.IdiomWatch:
		return false
	}
	return true
}

// editMenuItems builds the localized edit menu items for the current editor
// state, offering what menuActions leaves, as the touch edit menu does.
func (v *rv) editMenuItems() []core.MenuItem {
	st := v.s.State()
	actions := menuActions(!st.Selection.Empty(), v.s.Editable(), allSelected(st))
	if actions == 0 {
		return nil
	}
	m := locales.For(v.cx)
	var items []core.MenuItem
	add := func(a core.EditAction, label string, run func()) {
		if actions&a != 0 {
			items = append(items, core.MenuItem{Label: label, OnSelect: run})
		}
	}
	add(core.EditCut, m.EditCut(), v.cut)
	add(core.EditCopy, m.EditCopy(), v.copy)
	// The sink's own paste, so OnPaste takes HTML and files as Mod+V does.
	add(core.EditPaste, m.EditPaste(), v.sinkRef.Paste)
	if actions&core.EditSelectAll != 0 && len(items) > 0 {
		items = append(items, core.MenuItem{Separator: true})
	}
	add(core.EditSelectAll, m.EditSelectAll(), func() { v.s.Run(SelectAll) })
	return items
}

// contextMenu is the content's secondary click: an app's menu around the
// editor (base.ContextMenu, core.ProvideInputContextMenu) opens if there is
// one; otherwise a click inside a non-empty selection keeps it, one elsewhere
// selects where it landed, and the edit menu opens at the pointer (through
// Scope.PopupMenu on desktops and the web, or Ref.OpenEditMenu on iOS/iPadOS).
func (v *rv) contextMenu(app func(core.ContextMenuEvent)) func(core.ContextMenuEvent) {
	return func(e core.ContextMenuEvent) {
		v.link.hide()
		if app != nil {
			app(e)
			return
		}
		v.sinkRef.Focus()
		v.secondaryPress(e.Position)
		if v.iosEditMenu() {
			v.openEditMenu()
			return
		}
		items := v.editMenuItems()
		if len(items) == 0 {
			return
		}
		v.cx.PopupMenu(items, e.PagePosition, nil)
	}
}

// sinkContextMenu is a context menu request on the focused hidden input sink
// (the Menu key or Shift+F10 on Windows, Linux and the web, or Control+Return
// on macOS): instead of letting the platform open its own menu on the hidden
// sink, it opens an enclosing app's menu or RichEditor's edit menu at the
// current caret without altering the selection.
func (v *rv) sinkContextMenu(app func(core.ContextMenuEvent)) func(core.ContextMenuEvent) {
	return func(e core.ContextMenuEvent) {
		v.link.hide()
		anchor, ok := v.caretMenuAnchor()
		if app != nil {
			if ok {
				e.Anchor = anchor
				e.PagePosition = core.Point{X: anchor.Origin.X, Y: anchor.Origin.Y + anchor.Size.Height}
			}
			app(e)
			return
		}
		items := v.editMenuItems()
		if len(items) == 0 {
			return
		}
		if ok {
			v.cx.PopupMenuBelow(items, anchor, nil)
			return
		}
		v.cx.PopupMenu(items, e.PagePosition, nil)
	}
}

// caretMenuAnchor returns the surface-coordinate box at the current caret (or
// selection for non-text selections such as all, node, cell or gap), clamped
// vertically into the editor's visible viewport so a keyboard menu stays in
// view.
func (v *rv) caretMenuAnchor() (core.Bounds, bool) {
	origin, have := v.content.Bounds()
	if !have {
		return core.Bounds{}, false
	}
	st := v.s.State()
	var r Rect2
	var ok bool
	switch sel := st.Selection.(type) {
	case *GapCursor:
		r, ok = v.gapBox(sel.Head())
		if ok {
			r.Width, r.Height = 1, max(r.Height, 2)
		}
	case *TextSelection:
		r, ok = v.caretAt(sel.Head())
		if !ok {
			r, ok = v.visibleSelectionBox()
		}
	default:
		r, ok = v.visibleSelectionBox()
		if !ok {
			r, ok = v.caretAt(sel.Head())
		}
	}
	if !ok {
		return core.Bounds{}, false
	}
	if height := float64(v.viewport.GetUntracked().Height); height > 0 {
		top := float64(v.scrollY.GetUntracked())
		if r.Y+r.Height < top {
			r.Y = top
		} else if r.Y > top+height {
			r.Y = max(top, top+height-r.Height)
		}
	}
	return core.Bounds{
		Origin: core.Point{X: origin.Origin.X + core.Points(r.X), Y: origin.Origin.Y + core.Points(r.Y)},
		Size:   core.Size{Width: core.Points(max(r.Width, 1)), Height: core.Points(max(r.Height, 1))},
	}, true
}

// secondaryPress keeps a non-empty selection the click at pt, in the content's points, falls inside any range of, such as any cell of a cell selection, and otherwise selects there as a press does: the node a selectable leaf is, else the caret.
func (v *rv) secondaryPress(pt core.Point) {
	x, y := float64(pt.X), float64(pt.Y)
	st := v.s.State()
	if l := v.leafAt(x, y); l != nil && isNodeSelectable(l.nowNode) {
		if sel := st.Selection; !sel.Empty() {
			for _, r := range sel.Ranges() {
				if l.pos >= r.From.Pos && l.pos+l.nowNode.NodeSize() <= r.To.Pos {
					return
				}
			}
		}
		v.s.Dispatch(st.Tr().SetSelection(NodeSelectionAt(st.Doc, l.pos)))
		return
	}
	pos, ok := v.PosAtCoords(x, y)
	if !ok {
		return
	}
	if sel := st.Selection; !sel.Empty() {
		for _, r := range sel.Ranges() {
			if pos >= r.From.Pos && pos <= r.To.Pos {
				return
			}
		}
	}
	v.dispatchPointerSelection(st, NewTextSelection(st.Doc.Resolve(pos), nil))
}
