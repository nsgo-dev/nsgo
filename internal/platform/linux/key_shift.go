package linux

import (
	"slices"
	"strings"
	"unicode"
)

// keyShiftLayout abstracts keyboard layout queries for shifted shortcut
// matching so non-US layouts (German QWERTZ, French AZERTY, etc.) can be
// tested deterministically without a live GDK display.
type keyShiftLayout struct {
	available  bool
	baseKeyval func(keycode uint32) uint32
	hasLevel0  func(keyval uint32) bool
}

// usShiftedPunct maps a US level-0 punctuation keyval (plus Tab) to the keyval
// typed with Shift on the US layout. Digits are excluded so layouts where
// digits live at level 1 (such as French AZERTY) keep `mod+shift+1` on `1`
// rather than falling back to `!`.
func usShiftedPunct(keyval uint32) (uint32, bool) {
	switch keyval {
	case '/':
		return '?', true
	case '=':
		return '+', true
	case '-':
		return '_', true
	case '[':
		return '{', true
	case ']':
		return '}', true
	case '\\':
		return '|', true
	case ';':
		return ':', true
	case '\'':
		return '"', true
	case ',':
		return '<', true
	case '.':
		return '>', true
	case '`':
		return '~', true
	case 0xff09: // GDK_KEY_Tab
		return 0xfe20, true // GDK_KEY_ISO_Left_Tab
	default:
		return 0, false
	}
}

// usUnshiftedPunct maps a US shifted punctuation keyval back to its US level-0
// base punctuation keyval. Digits' shifted symbols (!@#$%^&*()) are excluded.
func usUnshiftedPunct(keyval uint32) (uint32, bool) {
	switch keyval {
	case '?':
		return '/', true
	case '+':
		return '=', true
	case '_':
		return '-', true
	case '{':
		return '[', true
	case '}':
		return ']', true
	case '|':
		return '\\', true
	case ':':
		return ';', true
	case '"':
		return '\'', true
	case '<':
		return ',', true
	case '>':
		return '.', true
	case '~':
		return '`', true
	default:
		return 0, false
	}
}

// resolveShiftedKey returns the keyval a shifted shortcut for base keyval
// matches on a layout whose level-0 shift mapping is layoutShifted and whose
// level-0 membership is hasLevel0, and whether the trigger keeps Shift.
// When keyval has no level-0 base on the active layout, it falls back to
// usShiftedPunct and drops Shift when that fallback itself lives at level 0
// (such as `+` on German QWERTZ for `mod+shift+=`).
func resolveShiftedKey(
	keyval uint32,
	layoutShifted func(uint32) (uint32, bool),
	hasLevel0 func(uint32) bool,
) (shifted uint32, keepShift bool, ok bool) {
	if hasLevel0 != nil && hasLevel0(keyval) {
		if layoutShifted == nil {
			return 0, false, false
		}
		kv, found := layoutShifted(keyval)
		if !found {
			return 0, false, false
		}
		return kv, true, true
	}
	fb, found := usShiftedPunct(keyval)
	if !found {
		return 0, false, false
	}
	return fb, hasLevel0 == nil || !hasLevel0(fb), true
}

func isASCIIKeyval(kv uint32) bool {
	return kv >= 0x21 && kv <= 0x7e
}

func isASCIIDigitKeyval(kv uint32) bool {
	return kv >= '0' && kv <= '9'
}

func isASCIILetterKeyval(kv uint32) bool {
	return (kv >= 'a' && kv <= 'z') || (kv >= 'A' && kv <= 'Z')
}

// shortcutNamesForKey returns the normalized shortcut candidates (both "mod+"
// and "ctrl+" spellings when Control is held) for a key press under layout.
func shortcutNamesForKey(keycode, keyval uint32, ctrl, alt, shift, meta bool, nameOf func(kv uint32, shifted bool) string, layout keyShiftLayout) []string {
	type stroke struct {
		shift bool
		name  string
	}
	var strokes []stroke
	addStroke := func(sh bool, name string) {
		if name == "" {
			return
		}
		s := stroke{shift: sh, name: name}
		if !slices.Contains(strokes, s) {
			strokes = append(strokes, s)
		}
	}

	if layout.available && layout.hasLevel0 != nil {
		var base uint32
		if keycode != 0 && layout.baseKeyval != nil {
			base = layout.baseKeyval(keycode)
		}
		if shift {
			switch {
			case isASCIIDigitKeyval(keyval) && !isASCIIDigitKeyval(base):
				// Layouts such as French AZERTY place digits at level 1: keep
				// `mod+shift+1` on the digit rather than its level-0 symbol.
				addStroke(true, nameOf(keyval, false))
			case base != 0 && base != keyval && isASCIIKeyval(base) && layout.hasLevel0(base):
				// The physical key has a level-0 ASCII base on this layout:
				// Shift+key matches shift+<base> (e.g. German Shift+. -> shift+.,
				// US Shift+/ -> shift+/).
				addStroke(true, nameOf(base, false))
				// If the typed punctuation has no level-0 key of its own (e.g.
				// `/` is Shift+7 on German QWERTZ), also allow matching the
				// unshifted `/` binding without stealing `shift+/`.
				if isASCIIKeyval(keyval) && !isASCIILetterKeyval(keyval) && !isASCIIDigitKeyval(keyval) && !layout.hasLevel0(keyval) {
					addStroke(false, nameOf(keyval, false))
				}
				// If the typed symbol is a US shifted punctuation whose US
				// base has no level-0 key on this layout (e.g. `:` typed via
				// Shift+. on German QWERTZ where `;` has no level-0 key),
				// also match `shift+<usBase>`.
				if usBase, ok := usUnshiftedPunct(keyval); ok && !layout.hasLevel0(usBase) {
					addStroke(true, nameOf(usBase, false))
				}
			default:
				// No ASCII level-0 base (e.g. German Shift+ß typing `?`, where
				// `/` has no level-0 base): fall back to US shifted punctuation.
				if usBase, ok := usUnshiftedPunct(keyval); ok && !layout.hasLevel0(usBase) {
					addStroke(true, nameOf(usBase, false))
				} else if keyval == 0xfe20 { // ISO_Left_Tab
					addStroke(true, nameOf(keyval, false))
				} else if isASCIIKeyval(keyval) && !isASCIILetterKeyval(keyval) && !isASCIIDigitKeyval(keyval) && !layout.hasLevel0(keyval) {
					// Shifted layout punctuation without a level-0 base (e.g. `/`
					// typed via Shift on a layout without keycode info) matches
					// the unshifted punctuation rather than `shift+/`.
					addStroke(false, nameOf(keyval, false))
				} else {
					addStroke(true, nameOf(keyval, false))
				}
			}
		} else {
			addStroke(false, nameOf(keyval, false))
			// When a US shifted punctuation character lives at level 0 on this
			// layout and its US base has no level-0 key (e.g. `+` on German
			// QWERTZ for `mod+shift+=`), also match `shift+<usBase>`.
			if usBase, ok := usUnshiftedPunct(keyval); ok && !layout.hasLevel0(usBase) && layout.hasLevel0(keyval) {
				addStroke(true, nameOf(usBase, false))
			}
		}
	} else {
		// Synthetic test events or unavailable display: use US keyval unshifting.
		name := nameOf(keyval, shift)
		addStroke(shift, name)
	}

	if len(strokes) == 0 {
		return nil
	}
	var names []string
	appendName := func(s string) {
		if !slices.Contains(names, s) {
			names = append(names, s)
		}
	}
	controls := []string{""}
	if ctrl {
		controls = []string{"mod", "ctrl"}
	}
	for _, st := range strokes {
		for _, control := range controls {
			var parts []string
			if control != "" {
				parts = append(parts, control)
			}
			if alt {
				parts = append(parts, "alt")
			}
			if st.shift {
				parts = append(parts, "shift")
			}
			if meta {
				parts = append(parts, "meta")
			}
			appendName(strings.Join(append(parts, st.name), "+"))
		}
	}
	return names
}

// asciiLowerRune lowercases printable ASCII/Unicode runes for keyName.
func asciiLowerRune(r rune) rune { return unicode.ToLower(r) }
