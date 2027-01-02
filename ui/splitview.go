package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// glassSidebarKey tells ui.NavPage and ui.NavHeader that they render inside a
// glass SplitView sidebar so their default backgrounds stay transparent.
var glassSidebarKey = core.NewKey("glassSidebar", false)

var (
	splitGlassBackdrop    = []core.Filter{core.Blur(24)}
	splitGlassLightShadow = []core.BoxShadow{Shadow(0, 4, 16, 0, Black(0.12))}
	splitGlassDarkShadow  = []core.BoxShadow{Shadow(0, 4, 16, 0, Black(0.30))}
)

// splitGlassEdge returns the border color for an imitated glass sidebar:
// transparent on platforms whose Liquid Glass shader draws its own rim
// (Windows, macOS, iOS), else core.ColorBorder.
func splitGlassEdge(cx *core.Scope) core.Color {
	switch cx.Env().OS() {
	case core.OSMacOS, core.OSIOS, core.OSWindows:
		if !cx.Env().Simulated() && cx.Env().Idiom() != core.IdiomWatch {
			return core.Transparent
		}
	}
	return core.ColorBorder
}

// SplitView is base.SplitView in ui's look: a floating Liquid Glass sidebar
// (native UISplitViewController on iOS and NSSplitViewController on macOS,
// imitated as a rounded floating glass panel on Windows, Linux and the web),
// the content and the detail on the background, and hairlines between them
// with a thumb on touch screens. A part style the app sets merges over ui's.
type SplitView base.SplitView

// Render implements core.Node.
func (s SplitView) Render(cx *core.Scope) core.Node {
	out := base.SplitView(s)
	out.ContentStyle = core.Style{Background: core.ColorBackground}.Merge(s.ContentStyle)
	out.DetailStyle = core.Style{Background: core.ColorBackground}.Merge(s.DetailStyle)
	out.HandleStyle = core.Style{Background: core.ColorBorder}.Merge(s.HandleStyle)
	out.HandleThumbStyle = handleThumbStyled(cx).Merge(s.HandleThumbStyle)
	out.HandleLabel, out.HandleLabelFunc = textPair(s.HandleLabel, s.HandleLabelFunc)

	if base.SplitViewNative(cx) {
		out.SidebarStyle = s.SidebarStyle
		if s.Sidebar != nil {
			sidebar := s.Sidebar
			out.Sidebar = core.Func(func(cx *core.Scope) core.Node {
				glassSidebarKey.Provide(cx, true)
				return sidebar
			})
		}
		return out
	}

	// Non-native platforms (Windows, Linux, Web, Android) imitate macOS/iOS's
	// floating Liquid Glass sidebar when columns stand side by side, and drop
	// the floating inset when compact shows a single full-width column.
	env := cx.Env()
	compact := func() bool {
		return s.CompactWidth > 0 && env.Window().Width < s.CompactWidth
	}
	slotBg := core.ColorBackground
	if desktop.ShowsMaterial(cx) {
		slotBg = 0
	}
	out.SidebarStyle = core.Style{Background: slotBg}
	if s.Sidebar != nil {
		sidebar := s.Sidebar
		customStyle := s.SidebarStyle
		glassID := ""
		if s.TestID != "" {
			glassID = s.TestID + "-sidebar-glass"
		}
		out.Sidebar = core.Func(func(cx *core.Scope) core.Node {
			glassSidebarKey.Provide(cx, true)
			return core.View{
				Style: core.Style{FlexGrow: 1, Direction: core.Column, MinHeight: core.Pt(0)},
				StyleFunc: func() core.Style {
					if compact() {
						return core.Style{}
					}
					return core.Style{Padding: core.All(8)}
				},
				Children: []core.Node{
					core.View{
						TestID: glassID,
						Style:  core.Style{FlexGrow: 1, Direction: core.Column, MinHeight: core.Pt(0), Overflow: core.Hidden},
						StyleFunc: func() core.Style {
							if compact() {
								return core.Style{Background: ColorInset}.Merge(customStyle)
							}
							shadows := splitGlassLightShadow
							if cx.Dark() {
								shadows = splitGlassDarkShadow
							}
							glass := core.Style{
								Background:      Alpha(ColorInset, 0.72),
								BackdropFilters: splitGlassBackdrop,
								GlassEffect:     core.GlassRegular,
								CornerRadius:    RadiusCard,
								BorderWidth:     1,
								BorderColor:     splitGlassEdge(cx),
								Shadows:         shadows,
							}
							return glass.Merge(customStyle)
						},
						Children: []core.Node{sidebar},
					},
				},
			}
		})
	}
	return out
}
