package main

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/dock"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// dock.Area owns the workspace's behavior: tab drags into another
// group, to a group's edge (a new split) or along a tab bar, all run on
// the platform; the splits' and docks' handles; selection, closing and
// what may move. The layout is the app's data: the area reports every edit
// as the whole new layout and the app passes it back. Each panel's content
// is the app's too, rendered once per key, so it keeps its state wherever
// the panel moves.

// dockTitles are the panels' titles, by key.
var dockTitles = map[string]func(locales.Messages) string{"files": locales.Messages.DockFiles, "readme": func(locales.Messages) string { return "README.md" },
	"main": func(locales.Messages) string { return "main.go" }, "preview": locales.Messages.DockPreview, "terminal": locales.Messages.DockTerminal}

func dockTitle(tr locales.Messages, panel string) string {
	if t, ok := dockTitles[panel]; ok {
		return t(tr)
	}
	return panel
}

// dockNames are the docks' names, by placement.
var dockNames = map[dock.Placement]func(locales.Messages) string{dock.Left: locales.Messages.DockFiles, dock.Bottom: locales.Messages.DockTerminal}

// initialDock is the workspace at first: two editor groups side by side,
// the files on the left and a terminal under them.
func initialDock() dock.Layout {
	editors := dock.Tabs("readme", "main")
	editors.Active = 1
	center := dock.Split(base.Horizontal, editors, dock.Tabs("preview"))
	center.Sizes = []core.Points{300, 0}
	return dock.Layout{
		Center: center,
		Left:   &dock.Region{Root: dock.Tabs("files"), Size: 200},
		Bottom: &dock.Region{Root: dock.Tabs("terminal"), Size: 160},
	}
}

// describeDock is a layout as a line of text: row(...) and column(...)
// for splits, [a, b] for tab groups.
func describeNode(tr locales.Messages, n dock.Node) string {
	if n.Tabs {
		titles := make([]string, len(n.Panels))
		for i, p := range n.Panels {
			titles[i] = dockTitle(tr, p)
		}
		return "[" + strings.Join(titles, ", ") + "]"
	}
	parts := make([]string, len(n.Children))
	for i, c := range n.Children {
		parts[i] = describeNode(tr, c)
	}
	axis := "row"
	if n.Axis == base.Vertical {
		axis = "column"
	}
	return axis + "(" + strings.Join(parts, " ") + ")"
}

func describeRegion(tr locales.Messages, name string, r *dock.Region) string {
	if r == nil {
		return tr.DockRegionNone(name)
	}
	state := tr.DockOpen()
	if r.Closed {
		state = tr.DockClosedState()
	}
	return fmt.Sprintf("%s: %s %.0f pt, %s", name, describeNode(tr, r.Root), r.Size, state)
}

// firstSlot is the size of the center's first slot, when it is a split.
func firstSlot(n dock.Node) string {
	switch {
	case n.Tabs:
		return "—"
	case len(n.Sizes) == 0 || n.Sizes[0] == 0:
		return "auto"
	}
	return fmt.Sprintf("%.0f pt", n.Sizes[0])
}

// dockSources are the lines of an editor's file.
var dockSources = map[string][]string{
	"main":   {"package main", "", "func main() {", "    hopper.Run(hopper.App{})", "}"},
	"readme": {"# Hopper", "", "A dockable workspace: drag a tab", "to another group or to an edge."},
}

// editorPanel is an editor: a count of its edits, which survives every
// move, over its file's lines.
func editorPanel(cx *core.Scope, panel string) core.Node {
	tr := locales.For(cx)
	fin := ui.FinOf(cx)
	edits := core.NewSignal(cx, 0)
	var lines []core.Node
	for i, l := range dockSources[panel] {
		lines = append(lines, core.HStack(
			core.Style{AlignItems: core.AlignStretch, Gap: 16},
			core.Text{Content: itoa(i + 1), Style: core.Style{Width: core.Pt(16), TextAlign: core.TextAlignEnd, FontFamily: ui.Mono, FontSize: 12, Color: ui.ColorFaint}},
			core.Text{Content: l, Style: core.Style{FlexGrow: 1, FontFamily: ui.Mono, FontSize: 12, Color: ui.ColorCode}},
		))
	}
	return core.VStack(
		core.Style{FlexGrow: 1, Gap: 16, Padding: core.All(16)},
		core.HStack(
			core.Style{Gap: 12},
			base.Button{OnPress: func(core.PressEvent) { edits.Update(func(n int) int { return n + 1 }) }, Label: tr.DockEdit() + dockTitle(tr, panel),
				Style: core.Style{Height: core.Pt(32), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, CornerRadius: 8, Padding: core.Symmetric(0, 12),
					Transition: core.Transition{Duration: 150e6}, Active: &core.Style{Transform: core.Transform{Scale: 0.97}}, Background: ui.ColorAccentFill},
				StyleFunc: func() core.Style { return fin.Accent().Style() },
				Children: []core.Node{
					core.Icon{SVGFunc: lucide.Plus, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: core.ColorAccentText}},
					core.Text{Content: tr.DockEdit2(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorAccentText}},
				}},
			core.Text{ContentFunc: func() string { return tr.DockEdits(dockTitle(tr, panel), edits.Get()) }, Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
		),
		core.VStack(core.Style{Gap: 4}, lines...),
	)
}

var dockFiles = []struct {
	name   string
	depth  int
	folder bool
}{{"cmd/", 0, true}, {"cmd/app.go", 1, false}, {"cmd/lib.go", 1, false}, {"go.mod", 0, false}}

// dockPanel is what a panel shows, by key.
func dockPanel(cx *core.Scope, panel string) core.Node {
	tr := locales.For(cx)
	switch panel {
	case "readme", "main":
		return editorPanel(cx, panel)
	case "files":
		var rows []core.Node
		for _, f := range dockFiles {
			var dot core.Color = ui.ColorFaint
			if f.folder {
				dot = core.ColorAccent
			}
			rows = append(rows, core.HStack(
				core.Style{Height: core.Pt(28), Gap: 8, CornerRadius: 6, Padding: core.Edges{Right: 8, Left: 8 + core.Points(f.depth)*14}},
				core.View{Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: dot}},
				core.Text{Content: f.name, Style: core.Style{FontFamily: ui.Mono, FontSize: 12, Color: core.ColorText}},
			))
		}
		return core.VStack(core.Style{FlexGrow: 1, Gap: 2, Padding: core.All(8)}, rows...)
	case "preview":
		return core.VStack(
			core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 12, Padding: core.All(16)},
			IconTile{Icon: lucide.Sparkles, Size: 40},
			core.VStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 2},
				core.Text{Content: tr.DockLivePreview(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
				core.Text{Content: tr.DockFollowsTheEditorBesideIt(), Style: core.Style{FontSize: 12, Color: core.ColorTextMuted}},
			),
		)
	}
	monoText := func(s string, c core.Color) core.Node {
		return core.Text{Content: s, Style: core.Style{FontFamily: ui.Mono, FontSize: 12, Color: c}}
	}
	return core.VStack(
		core.Style{FlexGrow: 1, Gap: 4, Padding: core.All(12)},
		monoText("$ go run .", core.ColorText),
		monoText("   building hopper", core.ColorTextMuted),
		monoText("Finished in 1.92s", core.ColorAccent),
	)
}

// dockDemo is dock.Area: editor tabs in a center split, files in a
// left dock and a terminal in a bottom dock; tabs dragged between groups
// and to their edges, closed, the docks toggled and resized. Narrower
// than 600 pt it shows one group at a time and presents a dock at a time,
// as a drawer or a sheet over the editors.
func dockDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	fin := ui.FinOf(cx)
	layout := core.NewSignalFunc(cx, initialDock(), func(a, b dock.Layout) bool { return false })
	locked, closing := core.NewSignal(cx, false), core.NewSignal(cx, true)
	zoomed := core.NewSignal(cx, "")
	wide := core.Untracked(cx, cx.Env().Window).Width >= 600
	showLeft, showBottom := core.NewSignal(cx, wide), core.NewSignal(cx, wide)
	area := &dock.AreaRef{}
	// current is the panel shown last, whose group the zoom takes.
	current := "main"
	pointer := cx.Env().Desktop()
	status := func(fn func() string, strong bool) core.Node {
		var c core.Color = core.ColorTextMuted
		if strong {
			c = core.ColorText
		}
		return core.Text{ContentFunc: fn, Style: core.Style{FontFamily: ui.Mono, FontSize: 11, Color: c}}
	}
	return stagePage(cx,
		core.View{
			Style:     core.Style{FlexGrow: 1, MinHeight: core.Pt(0), CornerRadius: ui.RadiusCard, BorderCurve: core.BorderCurveContinuous, Padding: core.All(5), Gap: 5, BorderWidth: 1, BorderColor: core.ColorBorder, Background: core.ColorSurface},
			StyleFunc: func() core.Style { return fin.Card().Style() },
			Children: []core.Node{
				core.View{
					Style:     core.Style{FlexGrow: 1, Overflow: core.Hidden, CornerRadius: ui.RadiusInset, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1, BorderColor: ui.ColorLine, Background: ui.ColorInset},
					StyleFunc: func() core.Style { return fin.Inset().Style() },
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							panels := map[string]dock.PanelOptions{}
							if !closing.Get() {
								for k := range dockTitles {
									panels[k] = dock.PanelOptions{NoClose: true}
								}
							}
							return core.Func(func(cx *core.Scope) core.Node {
								return dockArea(cx, area, layout, locked, zoomed, showLeft, showBottom, panels, pointer, &current)
							})
						}),
					},
				},
			},
		},
		Section{Title: tr.TerminalOptions(), Note: "dock.Area", Children: []core.Node{
			SwitchRow{Label: tr.DockToggleFiles(), Code: "ToggleDock(Left)", Checked: showLeft.Get, OnChange: func(bool) { area.ToggleDock(dock.Left) }},
			SwitchRow{Label: tr.DockToggleTerminal(), Code: "ToggleDock(Bottom)", Checked: showBottom.Get, OnChange: func(bool) { area.ToggleDock(dock.Bottom) }},
			SwitchRow{Label: tr.DockLockTheLayout(), Code: "Locked", Checked: locked.Get, OnChange: locked.Set},
			SwitchRow{Label: tr.DockShowCloseButtons(), Code: "NoClose", Checked: closing.Get, OnChange: closing.Set},
			SwitchRow{Label: tr.DockZoomTheGroup(), Code: "ToggleZoom", Checked: func() bool { return zoomed.Get() != "" }, OnChange: func(bool) {
				if zoomed.GetUntracked() != "" {
					area.ToggleZoom(0)
				} else {
					g, _ := area.GroupOf(current)
					area.ToggleZoom(g)
				}
			}},
			ui.Button{Text: tr.DockResetTheLayout(), Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() { layout.Set(initialDock()) }},
			Note{Text: Hint(cx, tr.DockHoldATabToReorder(), tr.DockDragATabOntoAnother())},
		}},
		Section{Title: tr.TerminalStatus(), Note: "OnLayoutChange", Children: []core.Node{
			status(func() string { return tr.DockCenter() + describeNode(tr, layout.Get().Center) }, true),
			status(func() string { return tr.DockFirstSlot() + firstSlot(layout.Get().Center) }, false),
			status(func() string { return describeRegion(tr, tr.DockLeft(), layout.Get().Left) }, false),
			status(func() string { return describeRegion(tr, tr.DockBottom(), layout.Get().Bottom) }, false),
			status(func() string {
				var names []string
				if showLeft.Get() {
					names = append(names, tr.DockFiles())
				}
				if showBottom.Get() {
					names = append(names, tr.DockTerminal())
				}
				if len(names) == 0 {
					return tr.DockShowingDocksNone()
				}
				return tr.DockShowingDocks() + strings.Join(names, ", ")
			}, false),
			status(func() string {
				if z := zoomed.Get(); z != "" {
					return tr.DockZoomed() + dockTitle(tr, z)
				}
				return tr.DockZoomedNone()
			}, false),
		}})
}

func dockArea(cx *core.Scope, area *dock.AreaRef, layout *core.Signal[dock.Layout], locked *core.Signal[bool], zoomed *core.Signal[string],
	showLeft, showBottom *core.Signal[bool], panels map[string]dock.PanelOptions, pointer bool, current *string) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	return dock.Area{Ref: area, TestID: "dock", Layout: layout.Get, OnLayoutChange: layout.Set, Locked: locked.Get, Panels: panels,
		Compact: narrowDock(cx),
		OnPanelActiveChange: func(p string, active bool) {
			if active {
				*current = p
			}
		},
		OnZoomChange: zoomed.Set,
		OnDockOpenChange: func(p dock.Placement, open bool) {
			switch p {
			case dock.Left:
				showLeft.Set(open)
			case dock.Bottom:
				showBottom.Set(open)
			}
		},
		Style:        core.Style{FlexGrow: 1},
		GroupStyle:   core.Style{FlexGrow: 1, Background: ui.ColorInset},
		TabBarStyle:  core.Style{Direction: core.Row, Gap: 4, Borders: core.Edges{Bottom: 1}, BorderColor: ui.ColorLine},
		TabStyle:     core.Style{Group: "tab"},
		ContentStyle: core.Style{FlexGrow: 1},
		HandleLabel:  tr.DockResize(),
		// A hairline that stays as it is; the thumb, a pill on it, grows
		// in under the pointer and further while dragged.
		HandleStyle:      core.Style{Background: ui.ColorLine},
		HandleThumbStyle: ui.HandleThumb(cx), HandleThumbStyleFunc: ui.HandleThumbColor(cx),
		DockStyle: core.Style{Background: ui.ColorInset},
		DropIndicatorStyleFunc: func() core.Style {
			return core.Style{CornerRadius: 8, Background: tints.Accent(), BorderWidth: 2, BorderColor: core.ColorAccent}
		},
		DrawerStyle:   core.Style{Width: core.Pt(260), Borders: core.Edges{Right: 1}, BorderColor: core.ColorBorder, Background: core.ColorSurface},
		SheetStyle:    core.Style{Height: core.Pt(240), CornerRadii: core.Corners{TopLeft: 16, TopRight: 16}, Borders: core.Edges{Top: 1}, BorderColor: core.ColorBorder, Background: core.ColorSurface},
		BackdropStyle: core.Style{Background: ui.Black(0.4)},
		// Sized to its title, as wide on either side of it: the shown tab
		// is lit and underlined in the accent. With a pointer, the close
		// button fades in over the tab's end while the pointer is on it;
		// a touch screen keeps it beside the shown tab's title.
		RenderTab: func(cx *core.Scope, tab dock.Tab) core.Node {
			tr := locales.For(cx)
			hoverText := core.Style{Color: core.ColorText}
			children := []core.Node{
				core.Text{Content: dockTitle(tr, tab.Key), MaxLines: 1, StyleFunc: func() core.Style {
					s := core.Style{MaxWidth: core.Pt(160), FontSize: 13, FontWeight: ui.Medium, Transition: core.Transition{Duration: 150e6}, Color: core.ColorTextMuted}
					if tab.Selected() {
						s.Color = core.ColorText
					} else {
						s.GroupStyle = &core.GroupStyle{Name: "tab", Hover: &hoverText}
					}
					return s
				}},
			}
			closeStyle := core.Style{Width: core.Pt(20), Height: core.Pt(20), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: 6,
				Margin: core.Edges{Right: -6}, Active: &core.Style{Opacity: core.Alpha(0.7)}}
			if pointer {
				hoverBg := core.Style{Background: ui.ColorRaised}
				closeStyle = core.Style{Position: core.Absolute, Right: core.Pt(4), Top: core.Pt(8), Width: core.Pt(20), Height: core.Pt(20),
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: 6,
					Opacity: core.Alpha(0.001), Transition: core.Transition{Duration: 150e6},
					Hover:      &hoverBg,
					GroupStyle: &core.GroupStyle{Name: "tab", Hover: &core.Style{Opacity: core.Alpha(1)}}, Background: ui.ColorInset}
			}
			children = append(children, core.Show{When: func() bool { return tab.Closable() && (pointer || tab.Selected()) }, Then: func(*core.Scope) core.Node {
				return base.Button{OnPress: func(core.PressEvent) { area.ClosePanel(tab.Key) }, Label: tr.DockClose2() + dockTitle(tr, tab.Key), Style: closeStyle,
					Children: []core.Node{core.Text{Content: "×", Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}}}}
			}})
			children = append(children, core.Show{When: tab.Selected, Then: func(*core.Scope) core.Node {
				bar := core.View{Style: core.Style{Height: core.Pt(2), CornerRadius: 1, Position: core.Absolute, Bottom: core.Pt(0), Left: core.Pt(12), Right: core.Pt(12), Background: core.ColorAccent}}
				bar.PointerEvents = core.PointerEventsNone
				return bar
			}})
			return core.View{
				TestID:   "tab-" + tab.Key,
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(36), Gap: 4, Padding: core.Symmetric(0, 12)},
				Children: children,
			}
		},
		RenderDock: func(cx *core.Scope, d dock.Info) core.Node {
			tr := locales.For(cx)
			name := ""
			if f, ok := dockNames[d.Placement]; ok {
				name = f(tr)
			}
			hoverBg := core.Style{Background: core.ColorSurfaceHover}
			return core.HStack(
				core.Style{Height: core.Pt(32), Padding: core.Edges{Right: 4, Left: 12}, Borders: core.Edges{Bottom: 1}, BorderColors: core.EdgeColors{Bottom: ui.ColorLine}},
				core.Text{Content: name, Style: core.Style{FlexGrow: 1, FontSize: 11, FontWeight: core.FontWeightSemibold, TextTransform: core.TextTransformUppercase, LetterSpacing: 0.8, Color: ui.ColorFaint}},
				base.Button{OnPress: func(core.PressEvent) { area.ToggleDock(d.Placement) }, Label: tr.DockHide() + name,
					Style: core.Style{CornerRadius: 6, Padding: core.Symmetric(2, 8), Hover: &hoverBg, Active: &core.Style{Opacity: core.Alpha(0.7)}},
					Children: []core.Node{
						core.Text{Content: tr.DockHide2(), Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: core.ColorTextMuted}},
					}},
			)
		},
		RenderDragPreview: func(cx *core.Scope, tab dock.Tab) core.Node {
			fin := ui.FinOf(cx)
			return core.View{
				Style:     core.Style{CornerRadius: 8, Padding: core.Symmetric(6, 12), BorderWidth: 1, BorderColor: core.ColorBorder, Background: ui.ColorRaised},
				StyleFunc: func() core.Style { return fin.Raised().Style() },
				Children: []core.Node{
					core.Text{Content: dockTitle(tr, tab.Key), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: core.ColorText}},
				},
			}
		},
		RenderPanel: dockPanel,
		RenderEmpty: func(cx *core.Scope) core.Node {
			tr := locales.For(cx)
			return core.VStack(
				core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4},
				core.Text{Content: tr.DockEveryEditorIsClosed(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
				core.Text{Content: tr.DockResetBringsThemBack(), Style: core.Style{FontSize: 12, Color: core.ColorTextMuted}},
			)
		},
	}
}

// narrowDock is the gallery's choice of a compact dock: in a window
// narrower than Material 3's compact class, as on a phone.
func narrowDock(cx *core.Scope) func() bool {
	env := cx.Env()
	return core.NewMemo(cx, func() bool {
		w := env.Window().Width
		return w > 0 && w < 600
	}).Get
}
