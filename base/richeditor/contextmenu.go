package richeditor

import (
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// contextMenu is the content's secondary click on the desktops: an app's menu around the editor (base.ContextMenu, core.ProvideInputContextMenu) opens if there is one; otherwise a click inside a non-empty selection keeps it, one elsewhere moves the caret there, and the edit menu opens at the pointer as the platform's own context menu, offering what menuActions leaves, as the touch edit menu does.
func (v *rv) contextMenu(app func(core.ContextMenuEvent)) func(core.ContextMenuEvent) {
	return func(e core.ContextMenuEvent) {
		v.link.hide()
		if app != nil {
			app(e)
			return
		}
		v.sinkRef.Focus()
		v.secondaryPress(e.Position)
		st := v.s.State()
		actions := menuActions(!st.Selection.Empty(), v.s.Editable(), allSelected(st))
		if actions == 0 {
			return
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
		v.cx.PopupMenu(items, e.PagePosition, nil)
	}
}

// secondaryPress keeps a non-empty selection the click at pt, in the content's points, falls inside any range of, such as any cell of a cell selection, and otherwise selects there as a press does: the node a selectable leaf is, else the caret.
func (v *rv) secondaryPress(pt core.Point) {
	x, y := float64(pt.X), float64(pt.Y)
	pos, ok := v.PosAtCoords(x, y)
	if !ok {
		return
	}
	st := v.s.State()
	if sel := st.Selection; !sel.Empty() {
		for _, r := range sel.Ranges() {
			if pos >= r.From.Pos && pos <= r.To.Pos {
				return
			}
		}
	}
	if l := v.leafAt(x, y); l != nil && isNodeSelectable(l.nowNode) {
		v.s.Dispatch(st.Tr().SetSelection(NodeSelectionAt(st.Doc, l.pos)))
		return
	}
	v.s.Dispatch(st.Tr().SetSelection(NewTextSelection(st.Doc.Resolve(pos), nil)))
}
