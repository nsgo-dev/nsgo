package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/dock"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// DockArea is dock.Area in ui's look: tab bars on the inset
// color with the selected tab on the surface, hairline handles, the
// selection where a dragged tab would land, and drawers and a sheet as
// the touch-screen popups are. A tab shows its key unless RenderTab says
// else; DockTabLabel is the label with a close button.
type DockArea dock.Area

// Render implements core.Node.
func (d DockArea) Render(cx *core.Scope) core.Node {
	out := dock.Area(d)
	out.Style = core.Style{Background: core.ColorBackground}.Merge(d.Style)
	out.GroupStyle = core.Style{Background: core.ColorSurface}.Merge(d.GroupStyle)
	out.TabBarStyle = core.Style{AlignItems: core.AlignStretch, MinHeight: core.Pt(ButtonHeight + 4), Borders: core.Edges{Bottom: 1},
		Background: ColorInset, BorderColors: core.EdgeColors{Bottom: ColorLine}}.Merge(d.TabBarStyle)
	out.TabStyle = TypeLabel.Merge(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Symmetric(0, 12),
		Borders: core.Edges{Top: 2, Right: 1}, Margin: core.Edges{Bottom: -1},
		Color: core.ColorTextMuted, BorderColors: core.EdgeColors{Top: transparent, Right: ColorLine},
		Hover:    &core.Style{Color: core.ColorText, Background: core.ColorSurfaceHover},
		Selected: &core.Style{Color: core.ColorText, Background: core.ColorSurface, BorderColors: core.EdgeColors{Top: core.ColorAccent, Right: ColorLine}}}).Merge(d.TabStyle)
	out.ContentStyle = core.Style{Background: core.ColorSurface}.Merge(d.ContentStyle)
	out.DropIndicatorStyle = core.Style{BorderWidth: 2, CornerRadius: RadiusControl, Background: core.ColorSelection, BorderColor: ColorInfo}.Merge(d.DropIndicatorStyle)
	out.HandleStyle = core.Style{Background: core.ColorBorder}.Merge(d.HandleStyle)
	out.HandleThumbStyle = handleThumbStyled(cx).Merge(d.HandleThumbStyle)
	out.DockStyle = core.Style{Background: core.ColorSurface}.Merge(d.DockStyle)
	out.DrawerStyleFunc = over(func() core.Style { return sheetPanel(cx, core.PlaceLeft) }, d.DrawerStyle, d.DrawerStyleFunc)
	out.SheetStyle = core.Style{Height: core.Pct(60)}.Merge(d.SheetStyle)
	out.SheetStyleFunc = over(func() core.Style { return sheetPanel(cx, core.PlaceBottom) }, d.SheetStyle, d.SheetStyleFunc)
	out.BackdropStyle = scrim.Merge(d.BackdropStyle)
	if out.RenderTab == nil {
		out.RenderTab = func(cx *core.Scope, tab dock.Tab) core.Node { return DockTabLabel{Tab: tab, Text: tab.Key} }
	}
	return out
}

// DockTabLabel is what a DockArea's tab shows: an icon, the text, and
// while its panel may close, a button named CloseLabel that closes it.
type DockTabLabel struct {
	Tab        dock.Tab
	Text       string
	Icon       func() *core.SVG
	CloseLabel string
}

// Render implements core.Node.
func (l DockTabLabel) Render(_ *core.Scope) core.Node {
	var out []core.Node
	if l.Icon != nil {
		out = append(out, core.Icon{SVGFunc: l.Icon, Style: core.Style{Width: core.Pt(iconSize), Height: core.Pt(iconSize)}})
	}
	out = append(out, line(l.Text, core.Style{}, 1))
	if l.CloseLabel != "" && l.Tab.Closable != nil {
		out = append(out, core.Show{When: l.Tab.Closable, Then: func(cx *core.Scope) core.Node {
			return base.Button{Label: l.CloseLabel, OnPress: func(core.PressEvent) { l.Tab.Close() },
				Style: core.Style{Width: core.Pt(iconSize + 2), Height: core.Pt(iconSize + 2), AlignItems: core.AlignCenter,
					JustifyContent: core.JustifyCenter, CornerRadius: RadiusSmall, Margin: core.Edges{Right: -4},
					Color: core.ColorTextMuted, Hover: &core.Style{Background: core.ColorSurfacePressed, Color: core.ColorText}},
				Children: []core.Node{core.Icon{SVGFunc: lucide.X, Style: core.Style{Width: core.Pt(iconSize - 4), Height: core.Pt(iconSize - 4)}}}}
		}})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: out}
}
