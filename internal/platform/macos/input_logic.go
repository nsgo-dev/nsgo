package macos

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// continuousSpellCheckingEnabled reports whether AppKit's field editor should
// draw continuous spell-check underlines. Invisible HideCaret input sinks
// never display their native text, so spell-check underlines there can only
// bleed stray pixels onto the host editor.
func continuousSpellCheckingEnabled(c driver.InputConfig) bool {
	return !c.NoAutoCorrect && !c.HideCaret
}

// shouldFallbackCaretRect reports whether firstRectForCharacterRange:actualRange:
// should fall back from AppKit's returned rect to the editor's visible bounds.
// Degenerate zero-height rects (including non-zero-origin TextKit 2 rects) and
// point-wide keyboard sinks use the fallback only when the queried UTF-16 range
// lies within the editor's current text length.
func shouldFallbackCaretRect(rectHeight float64, rLoc, rLen, textLen uint, pointWide bool) bool {
	if !pointWide && rectHeight != 0 {
		return false
	}
	if rLoc > textLen || rLen > textLen-rLoc {
		return false
	}
	return true
}

// isIdleKeyboardSink reports whether an edited input is a caretless multiline
// keyboard sink (as used by base/editor, base/richeditor and base/terminal)
// with no active IME composition. While idle it draws no caret and rides an
// enclosing scroll view's layer transform instead of forcing live bounds updates.
func isIdleKeyboardSink(multiline, hideCaret, hasMarkedText bool) bool {
	return multiline && hideCaret && !hasMarkedText
}

// unionViewportBounds combines AppKit's TextKit 2 viewport rect with the text
// area's own scroll view documentVisibleRect so lines revealed mid-scroll under
// a layer transform still lay out and draw.
func unionViewportBounds(ownValid bool, ownX, ownY, ownW, ownH float64, shownValid bool, shownX, shownY, shownW, shownH float64) (x, y, w, h float64, ok bool) {
	ownEmpty := !ownValid || ownW <= 0 || ownH <= 0
	shownEmpty := !shownValid || shownW <= 0 || shownH <= 0
	switch {
	case !ownEmpty && !shownEmpty:
		x0 := min(ownX, shownX)
		y0 := min(ownY, shownY)
		x1 := max(ownX+ownW, shownX+shownW)
		y1 := max(ownY+ownH, shownY+shownH)
		return x0, y0, x1 - x0, y1 - y0, true
	case !ownEmpty:
		return ownX, ownY, ownW, ownH, true
	case !shownEmpty:
		return shownX, shownY, shownW, shownH, true
	case ownValid:
		return ownX, ownY, ownW, ownH, true
	default:
		return 0, 0, 0, 0, false
	}
}

// AppKit's function key characters of the keys core.NormalizeKey names.
var keyEquivalents = map[string]rune{
	"enter": '\r', "escape": 0x1b, "tab": '\t', "space": ' ',
	// AppKit's physical Backspace/Delete key sends NSDeleteCharacter (0x7F), not ASCII BS.
	"backspace": 0x7f, "delete": 0xF728,
	"up": 0xF700, "down": 0xF701, "left": 0xF702, "right": 0xF703, "insert": 0xF727,
	"home": 0xF729, "end": 0xF72B, "pageup": 0xF72C, "pagedown": 0xF72D, "printscreen": 0xF738,
	"plus": '=', "minus": '-',
}

// keyEquivalent returns a normalized shortcut's key equivalent and its
// modifier mask; mod is Command.
func keyEquivalent(shortcut string) (string, uint) {
	if shortcut == "" {
		return "", 0
	}
	modifiers, name := driver.SplitKeyStroke(shortcut)
	const shift, control, option, command = 1 << 17, 1 << 18, 1 << 19, 1 << 20
	var mods uint
	for _, m := range modifiers {
		switch m {
		case "mod", "meta":
			mods |= command
		case "ctrl":
			mods |= control
		case "alt":
			mods |= option
		case "shift":
			mods |= shift
		}
	}
	key := name
	if r, ok := keyEquivalents[name]; ok {
		key = string(r)
	} else if len(name) > 1 && name[0] == 'f' {
		n := 0
		for _, c := range name[1:] {
			if c < '0' || c > '9' {
				n = -1
				break
			}
			n = n*10 + int(c-'0')
		}
		if n >= 1 && n <= 35 {
			key = string(rune(0xF704 + n - 1))
		}
	}
	return key, mods
}

// editRoleBindingNames returns the normalized key-binding spellings on macOS
// corresponding to an Edit menu role.
func editRoleBindingNames(role driver.MenuRole) []string {
	switch role {
	case driver.MenuUndo:
		return []string{"mod+z", "meta+z"}
	case driver.MenuRedo:
		return []string{"mod+shift+z", "shift+meta+z"}
	case driver.MenuCut:
		return []string{"mod+x", "meta+x"}
	case driver.MenuCopy:
		return []string{"mod+c", "meta+c"}
	case driver.MenuPaste:
		return []string{"mod+v", "meta+v"}
	case driver.MenuSelectAll:
		return []string{"mod+a", "meta+a"}
	}
	return nil
}

// matchEditMenuBinding returns the newest active single-stroke key binding in
// keys that handles role for the current focus use when no IME composition is
// active.
func matchEditMenuBinding(keys []driver.KeyBinding, role driver.MenuRole, focus driver.KeyUse, composing bool) (uint32, bool) {
	if composing || len(keys) == 0 {
		return 0, false
	}
	names := editRoleBindingNames(role)
	if len(names) == 0 {
		return 0, false
	}
	for _, b := range slices.Backward(keys) {
		if b.Key == "" || driver.IsMultiStrokeKey(b.Key) || !b.FiresOver(focus) {
			continue
		}
		if slices.Contains(names, b.Key) {
			return b.ID, true
		}
	}
	return 0, false
}
