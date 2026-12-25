package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// SplitView is base.SplitView in ui's look: the sidebar on the window's
// chrome, the content and the detail on the background, and hairlines
// between them with a thumb on touch screens. As a UISplitViewController
// on iOS the sidebar stays clear, so the split's own Liquid Glass shows.
// A part style the app sets merges over ui's.
type SplitView base.SplitView

// Render implements core.Node.
func (s SplitView) Render(cx *core.Scope) core.Node {
	out := base.SplitView(s)
	sidebar := core.Style{Background: ColorInset}
	if base.SplitViewNative(cx) || desktop.ShowsMaterial(cx) {
		sidebar = core.Style{}
	}
	out.SidebarStyle = sidebar.Merge(s.SidebarStyle)
	out.ContentStyle = core.Style{Background: core.ColorBackground}.Merge(s.ContentStyle)
	out.DetailStyle = core.Style{Background: core.ColorBackground}.Merge(s.DetailStyle)
	out.HandleStyle = core.Style{Background: core.ColorBorder}.Merge(s.HandleStyle)
	out.HandleThumbStyle = handleThumbStyled(cx).Merge(s.HandleThumbStyle)
	return out
}
