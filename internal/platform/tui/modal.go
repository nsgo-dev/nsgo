package tui

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// cover is a presented modal and the focus it took from what it covers.
type cover struct {
	modal, focus *view
}

// attached reports whether v is in the tree the root shows.
func (t *tree) attached(v *view) bool {
	for p := v; p != nil; p = p.parent {
		if p.id == t.root && t.views[p.id] == p {
			return true
		}
	}
	return false
}

// within reports whether v is host or inside it.
func within(v, host *view) bool {
	for p := v; p != nil; p = p.parent {
		if p == host {
			return true
		}
	}
	return false
}

// topModal is the newest modal shown, which takes the keys and the
// pointer, or nil.
func (t *tree) topModal() *view {
	for _, c := range slices.Backward(t.covers) {
		if t.attached(c.modal) && visible(c.modal) {
			return c.modal
		}
	}
	return nil
}

// present takes the focus into a modal the batch presented, its first
// control in tree order, unless the app focused one in it already; an
// empty modal holds no focus.
func (t *tree) present(m *view) {
	t.emit(driver.Event{Kind: driver.EventModalShown, ID: m.id})
	if t.topModal() != m || t.focus != nil && within(t.focus, m) {
		return
	}
	var first *view
	var visit func(*view)
	visit = func(v *view) {
		if first != nil || !visible(v) || v != m && v.kind == driver.KindModal {
			return
		}
		if focusable(v) {
			first = v
			return
		}
		for _, c := range v.children {
			visit(c)
		}
	}
	visit(m)
	if first != nil {
		t.setFocus(first)
	} else {
		t.setFocus(nil)
	}
}

// dismiss gives the focus back to what modal c covered when it still
// shows and takes the focus, and otherwise leaves none, rather than
// moving it to another control of the page.
func (t *tree) dismiss(c cover) {
	t.emit(driver.Event{Kind: driver.EventModalDismissed, ID: c.modal.id})
	if t.focus != nil && t.attached(t.focus) && !within(t.focus, c.modal) {
		return
	}
	saved := c.focus
	if saved != nil && t.views[saved.id] == saved && t.attached(saved) && enabled(saved) {
		if top := t.topModal(); top == nil || within(saved, top) {
			t.setFocus(saved)
			return
		}
	}
	t.setFocus(nil)
}
