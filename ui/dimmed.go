package ui

import "github.com/nsgo-dev/nsgo/core"

// dimmedOpacity is how far a dimmed destination fades, as a disabled
// control does.
const dimmedOpacity = 0.45

// dimmed is a destination's icon and text, faded while fade returns true.
// Opacity rather than a tint fades marks drawn in their own colors too.
func dimmed(fade func() bool, icon core.Icon, text core.Text) []core.Node {
	if fade != nil {
		icon.StyleFunc, text.StyleFunc = fading(fade, icon.StyleFunc), fading(fade, text.StyleFunc)
	}
	return []core.Node{icon, text}
}

func fading(fade func() bool, style func() core.Style) func() core.Style {
	return func() core.Style {
		var s core.Style
		if style != nil {
			s = style()
		}
		if fade() {
			s.Opacity = core.Alpha(dimmedOpacity)
		}
		return s
	}
}
