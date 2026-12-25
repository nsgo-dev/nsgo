package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// The panels are base's types under these names: they take every field
// of base's, and a part style the app sets merges over ui's.

// ResizablePanelGroup is base.ResizablePanelGroup with ui's handles: a hairline, with a thumb on touch screens.
type ResizablePanelGroup base.ResizablePanelGroup

// Render implements core.Node.
func (g ResizablePanelGroup) Render(cx *core.Scope) core.Node {
	out := base.ResizablePanelGroup(g)
	out.HandleStyle = core.Style{Background: core.ColorBorder}.Merge(g.HandleStyle)
	out.HandleThumbStyle = handleThumbStyled(cx).Merge(g.HandleThumbStyle)
	return out
}

// over is a part's style function: ui's, then the app's style
// and style function over it, as base merges a style function over a
// style. Either function may be nil.
func over(look func() core.Style, style core.Style, app func() core.Style) func() core.Style {
	if look == nil {
		return app
	}
	return func() core.Style {
		s := look().Merge(style)
		if app != nil {
			s = s.Merge(app())
		}
		return s
	}
}
