package driver

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// KeyLayout remembers whether the keyboard layout types Latin letters, from the keys pressed, so shortcuts named after Latin letters work on layouts without them. The zero value takes the layout for a Latin one.
type KeyLayout struct {
	nonLatin bool
}

// Saw notes the character a key types without modifiers. Punctuation says nothing: Hebrew types some where a US keyboard has letters, as Dvorak does.
func (l *KeyLayout) Saw(char string) {
	r, size := utf8.DecodeRuneInString(char)
	if size == 0 || size != len(char) && !otherScript(char) || !unicode.IsLetter(r) {
		return
	}
	l.nonLatin = !unicode.Is(unicode.Latin, r)
}

// otherScript reports whether char, what a key types, is of a script other than Latin, as Cyrillic's and Hebrew's letters and Thai's vowel signs are. A key may type several characters, as Arabic's lam-alef.
func otherScript(char string) bool {
	r, _ := utf8.DecodeRuneInString(char)
	return r >= utf8.RuneSelf && r != utf8.RuneError && !unicode.In(r, unicode.Latin, unicode.Common, unicode.Inherited)
}

// LatinName returns the US keyboard's name of the key at a physical position (KeyboardEvent.code) whose name the layout gives (Saw takes it first), by which shortcuts match it too, or "" when it has the one name: a key that types a letter of another script, any letter key of a layout of such letters, and a digit key that types no letter or digit, as on a French keyboard.
func (l *KeyLayout) LatinName(name, code string) string {
	r, size := utf8.DecodeRuneInString(name)
	if size == 0 || size != len(name) && !otherScript(name) || code == "" {
		return "" // a named key, such as "enter"
	}
	ascii := r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r))
	switch {
	case ascii:
		return ""
	case otherScript(name),
		l.nonLatin && strings.HasPrefix(code, "Key"),
		strings.HasPrefix(code, "Digit"):
		if latin := USKeyName(code); latin != name {
			return latin
		}
	}
	return ""
}

// ShortcutNames returns the spellings of a press of the key name at the physical position code with mods, as the function ShortcutNames does, followed by those of its LatinName.
func (l *KeyLayout) ShortcutNames(name, code string, mods Modifiers, apple bool) []string {
	names := ShortcutNames(name, mods, apple)
	if latin := l.LatinName(name, code); latin != "" {
		names = append(names, ShortcutNames(latin, mods, apple)...)
	}
	return names
}
