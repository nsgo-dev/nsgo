package core

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// typingField is a field FocusOnTyping named for owner. shown is whether what owner shows did, uncovered, as the last keymap was sent.
type typingField struct {
	owner *Scope
	field *Ref
	shown bool
}

// FocusOnTyping has the text input field take the keyboard focus when the user starts typing while nothing in the window has it, as after a click on an empty area, and take that first key too, so a chat's or a search's field types wherever the user last clicked. The platform moves the focus before the key reaches the input method, so a composition starts in the field, and dead keys and the keyboard layout work, as if the field had had the focus. The caret goes where Ref.Focus puts it.
//
// It takes keys that type text without a command modifier, but not Space, which scrolls the page. A focused view keeps its keys, and a key of OnKey runs its binding. It rests as a binding of OnKey does, while the user cannot see what the current owner shows or a modal covers it, and while the field is not shown, disabled or read-only, and ends with the owner. Of several, the newest that does not rest takes the key. What Confine holds never takes it.
//
// macOS, Windows, Linux, the web and the terminal follow it. A browser hands a first key typed with an input method to the field as the letter on the key, as its input method only runs in a field.
func (cx *Scope) FocusOnTyping(field *Ref) {
	owner := cx.current()
	t := owner.tree()
	if t == nil || field == nil || confinement(owner) != nil {
		return
	}
	f := &typingField{owner: owner, field: field}
	t.typings = append(t.typings, f)
	t.keysChanged, t.changed = true, true
	owner.addCleanup(func() {
		t.typings = slices.DeleteFunc(t.typings, func(o *typingField) bool { return o == f })
		t.keysChanged, t.changed = true, true
	})
}

// typingField is the field the next keymap names, 0 for none. It looks where the owners of the fields show, which typingMoved goes by until the keymap changes again.
func (t *Tree) typingField() NodeID {
	if len(t.typings) > 0 {
		round, mark := t.markKeyPlaces()
		for _, f := range t.typings {
			for s := f.owner; s != nil; s = s.parent {
				mark(s)
			}
		}
		places := t.keyPlacesOf(round)
		for _, f := range t.typings {
			f.shown = !f.owner.Disposed() && places.shows(f.owner, false)
		}
	}
	t.typingSent = t.newestTyping()
	return t.typingSent
}

// typingMoved reports whether another field than the last keymap named takes typed text now, as one came, went or was disabled.
func (t *Tree) typingMoved() bool {
	return !t.keysChanged && len(t.typings) > 0 && t.newestTyping() != t.typingSent
}

func (t *Tree) newestTyping() NodeID {
	for _, f := range slices.Backward(t.typings) {
		if f.shown && f.field.t == t && f.field.placed() && takesTyping(f.field.n) {
			return f.field.n.id
		}
	}
	return 0
}

// takesTyping reports whether n is a text input that shows and can be edited.
func takesTyping(n *node) bool {
	return n.kind == driver.KindInput && n.input != nil && !n.input.config.Readonly && takesAskedFocus(n) && !hiddenIn(n)
}
