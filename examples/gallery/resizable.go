package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// pane is a panel's title and what it does.
func pane(cx *core.Scope, title, detail string, size func() string) core.Node {
	v := core.VStack(
		core.Style{FlexGrow: 1, Gap: 4, Padding: core.All(16)},
		core.Text{Content: title, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
		core.Text{Content: detail, Style: core.Style{FontSize: 12, Color: core.ColorTextMuted}},
	)
	if size != nil {
		v.Children = append(v.Children, core.Text{ContentFunc: size, Style: core.Style{FontSize: 12, FontFamily: ui.Mono, Color: core.ColorText}})
	}
	return v
}

// resizableDemo is base's ResizablePanelGroup and ResizablePanel in an
// editor's frame, a sidebar beside an editor over a console, each handle
// dragged within the panels' ranges; the console can be hidden and comes
// back at its size. The drags run on the platform; the sizes the
// panels want are the knobs', which a double click on a line restores.
func resizableDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	// A phone leaves the editor room beside the sidebar.
	start := core.Points(220)
	if core.Untracked(cx, cx.Env().Window).Width < 600 {
		start = 130
	}
	sidebarValue, consoleValue := core.NewSignal(cx, float64(start)), core.NewSignal(cx, 140.0)
	sidebar := func() core.Points { return core.Points(sidebarValue.Get()) }
	consoleSize := func() core.Points { return core.Points(consoleValue.Get()) }
	// The sizes they are laid out at.
	sidebarNow, consoleNow := core.NewSignal(cx, core.Points(0)), core.NewSignal(cx, core.Points(0))
	measure := func(s *core.Signal[core.Points], vertical bool) func(core.Bounds) {
		return func(b core.Bounds) {
			if vertical {
				s.Set(b.Size.Height)
			} else {
				s.Set(b.Size.Width)
			}
		}
	}
	shown := core.NewSignal(cx, true)
	return stagePage(cx,
		core.VStack(
			core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Overflow: core.Hidden, CornerRadius: 8, BorderWidth: 1, BorderColor: core.ColorBorder, Background: core.ColorBackground},
			base.ResizablePanelGroup{TestID: "panels", HandleStyleFunc: ui.HandleLine(cx), HandleThumbStyle: ui.HandleThumb(cx), HandleThumbStyleFunc: ui.HandleThumbColor(cx), HandleLabel: tr.ResizableResizeTheSidebar(),
				Style: core.Style{FlexGrow: 1},
				Panels: []base.ResizablePanel{
					{Size: sidebar, MinSize: 120, MaxSize: 360, OnLayout: measure(sidebarNow, false), Style: core.Style{Background: ui.ColorRaised},
						Children: []core.Node{
							pane(cx, tr.ResizableFiles(), tr.Resizable120To360Pt(), func() string { return tr.ResizableSidebarPt(fmt.Sprintf("%.0f", sidebarNow.Get())) }),
						}},
					{MinSize: 160, Children: []core.Node{
						base.ResizablePanelGroup{Axis: base.Vertical, HandleStyleFunc: ui.HandleLine(cx), HandleThumbStyle: ui.HandleThumb(cx), HandleThumbStyleFunc: ui.HandleThumbColor(cx),
							HandleLabel: tr.ResizableResizeTheConsole(), Style: core.Style{FlexGrow: 1},
							Panels: []base.ResizablePanel{
								{MinSize: 80, Children: []core.Node{pane(cx, tr.ResizableEditor(), tr.ResizableTakesTheRoomTheOthers(), nil)}},
								{Size: consoleSize, MinSize: 60, Visible: shown.Get, OnLayout: measure(consoleNow, true), Style: core.Style{Background: ui.ColorRaised},
									Children: []core.Node{
										pane(cx, tr.ResizableConsole(), tr.ResizableHiddenItKeepsItsSize(), func() string { return tr.ResizableConsolePt(fmt.Sprintf("%.0f", consoleNow.Get())) }),
									}},
							}},
					}},
				}},
		),
		Section{Title: tr.TerminalOptions(), Note: "base.ResizablePanel", Children: []core.Node{
			SwitchRow{Label: tr.ResizableConsole(), Code: "Visible", Checked: shown.Get, OnChange: shown.Set},
			numberKnob(tr.ResizableFiles(), sidebarValue, 120, 360, 10),
			numberKnob(tr.ResizableConsole(), consoleValue, 60, 300, 10),
			Note{Text: Hint(cx, tr.ResizableDragALineBetweenTwo(), tr.ResizableDragALineBetweenTwo2())},
		}})
}
