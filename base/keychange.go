package base

import "github.com/nsgo-dev/nsgo/core"

// keyChange makes the steps of a held key one change, as a drag's moves are: its end is reported once no key that steps is held. A step from a key whose down the view did not hear, such as a remote's button or one pressed before the focus came, ends at once, as nothing says it comes up.
type keyChange struct {
	held map[string]bool
	end  func()
}

// down is the view's OnKeyDown.
func (k *keyChange) down(e core.KeyEvent) bool {
	switch e.Key {
	case "left", "right", "up", "down", "pageup", "pagedown", "home", "end":
		if !e.Repeat {
			if k.held == nil {
				k.held = map[string]bool{}
			}
			k.held[e.Key] = true
		}
	}
	return false
}

// up is the view's OnKeyUp.
func (k *keyChange) up(e core.KeyEvent) {
	delete(k.held, e.Key)
	if len(k.held) == 0 {
		k.finish()
	}
}

// stepped says a key made a change, which end ends.
func (k *keyChange) stepped(end func()) {
	k.end = end
	if len(k.held) == 0 {
		k.finish()
	}
}

// finish ends the change, if one is under way.
func (k *keyChange) finish() {
	if end := k.end; end != nil {
		k.end = nil
		end()
	}
}

// release is finish as the view loses the focus or is disabled, which forgets the keys held.
func (k *keyChange) release() {
	clear(k.held)
	k.finish()
}
