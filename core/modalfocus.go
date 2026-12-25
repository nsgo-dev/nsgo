package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// focusModal has modal n, which starts showing in this commit, take the keyboard focus to its first enabled control, as the web's <dialog> and the desktops' dialogs do. It waits for the commit to be out, after what the app posted while it rendered, such as base.Button's AutoFocus, and leaves alone a focus already in the modal or asked for there. Only desktops do it: a phone would raise its keyboard for a field, and a television's focus engine moves the focus itself.
func (t *Tree) focusModal(n *node) {
	h := n.hoist
	if h.focusing || h.modal.NoAutoFocus || t.remounting || t.root.Env().idiom.GetUntracked() != IdiomDesktop {
		return
	}
	h.focusing = true
	n.owner.Post(func() {
		h.focusing = false
		if n.deleted || t.activeModalHost() != n || n.holds(t.effectiveFocus()) ||
			n.holds(t.focusAsked) && takesAskedFocus(t.focusAsked) {
			return
		}
		if stops := t.focusStopsFrom(n); len(stops) > 0 {
			t.focusNoReveal = stops[0].n
			t.command(driver.ItemFocus, stops[0].n)
			t.modalFocus = stops[0].n
		}
	})
}

// holds reports whether c is n or inside it, where the app put it.
func (n *node) holds(c *node) bool {
	for ; c != nil && !c.deleted; c = c.parent {
		if c == n {
			return true
		}
	}
	return false
}

// takesAskedFocus reports whether a focus the app asks for on n can land: nothing disables it and it is no view kept out of the Tab stops.
func takesAskedFocus(n *node) bool {
	return !disabledInModal(n) && !(n.input != nil && n.input.config.Disabled) && !n.sentProps().NoFocus
}

// disabledInModal reports whether n or a view around it is disabled, up to the modal it is in: a modal is a focus scope of its own, which a disabled view that opened it does not disable.
func disabledInModal(n *node) bool {
	for ; n != nil; n = n.parent {
		if n.labelProps().Disabled {
			return true
		}
		if n.kind == driver.KindModal {
			break
		}
	}
	return false
}
