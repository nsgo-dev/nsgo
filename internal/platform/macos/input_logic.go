package macos

import "github.com/nsgo-dev/nsgo/internal/driver"

// continuousSpellCheckingEnabled reports whether AppKit's field editor should
// draw continuous spell-check underlines. Invisible HideCaret input sinks
// never display their native text, so spell-check underlines there can only
// bleed stray pixels onto the host editor.
func continuousSpellCheckingEnabled(c driver.InputConfig) bool {
	return !c.NoAutoCorrect && !c.HideCaret
}
