package driver

import "unicode/utf8"

// InputPassesKey reports whether a focused text input lets key go on to
// the views around it that hear keys (View.OnKeyDown and OnKeyUp), key
// named as EventKeyDown names it ("tab", "f5"): the keys the field does
// not use. A function key, F1 to F24 with any modifiers, always passes;
// Tab, alone or with Shift, passes a single-line field, which uses it only
// to move the focus. No key passes while an input method composes, as
// the key may end the composition. A backend that reports a passed key
// does so before the field and its Tab handling see it, with the field's
// ID, and leaves the key to the field when nothing consumes it.
func InputPassesKey(key string, mods Modifiers, multiline, composing bool) bool {
	if composing {
		return false
	}
	if n, ok := functionKey(key); ok {
		return n >= 1 && n <= 24
	}
	return key == "tab" && !multiline && !mods.Control && !mods.Alt && !mods.Platform
}

// functionKey returns n for key "fn", n one or two digits.
func functionKey(key string) (int, bool) {
	if len(key) < 2 || len(key) > 3 || key[0] != 'f' {
		return 0, false
	}
	n := 0
	for _, c := range key[1:] {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, key[1] != '0'
}

// KeyTypes reports whether a key going down types text, so that it goes to the field ItemKeymap names (MountItem.Field) while nothing has the focus: name is the key's as NormalizeKey writes it without modifiers, "" for a dead key, which the layout gives no name and code, its KeyboardEvent.code, tells. Space does not, as it scrolls the page while nothing has the focus, nor does a key held with a command modifier; on an Apple keyboard Option is none, as it types other characters.
func KeyTypes(name, code string, mods Modifiers, apple bool) bool {
	if mods.HoldsShortcut(apple && !mods.Control && !mods.Platform) {
		return false
	}
	if name == "" {
		name = USKeyName(code)
	}
	return utf8.RuneCountInString(name) == 1
}
