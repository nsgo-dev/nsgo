package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/mobile/locales"
)

// ShellTabVariant is how a ShellTab draws in the drawn tab bar.
type ShellTabVariant uint8

const (
	// ShellTabDefault draws the item in the bar's regular muted/accent style. It is the default.
	ShellTabDefault ShellTabVariant = iota
	// ShellTabAccent draws the item filled with the accent, such as a compose "+" action button in the bar.
	ShellTabAccent
)

// ShellTab is a top-level section of a TabShell, or an action button in its bar when OnPress is set.
type ShellTab struct {
	Text     string
	TextFunc func() string
	// Label is what assistive technology reads for the tab or action button, Text when empty: give it to an icon-only item.
	Label     string
	LabelFunc func() string
	// Icon draws the tab's SVG, in the system tab bar on iOS and Android too wherever SystemIcon names no SF Symbol or drawable there.
	Icon func() *core.SVG
	// SystemIcon is the platform's name for the tab's icon on iOS and Android, as mobile.TabBarItem's Icon.
	SystemIcon string
	// IconColor is the icon's own color, selected or not, on the system and drawn bars and in the sidebar, as mobile.TabBarItem's IconColor. Zero leaves the icon the bar's colors.
	IconColor func() core.Color
	// Badge is the mark at the tab's icon corner, or beside a text-only tab's label, on the system and drawn bars. The zero value clears it.
	Badge func() mobile.TabBadge
	// Content is the section, such as a base.Nav's stack of pages. It is
	// built when the tab is first selected and kept while others show.
	// Ignored when OnPress is set.
	Content func(cx *core.Scope) core.Node
	// OnPress makes this item an action button in the bar instead of a
	// selectable section: pressing it runs OnPress without changing
	// Selected, it maps to an accessibility button rather than a tab, and
	// a TabShell with an action item draws its bar on every platform.
	OnPress func()
	// Variant chooses how the item draws in the drawn bar (ShellTabDefault or ShellTabAccent).
	Variant ShellTabVariant
	// TestID names the tab or action button in the drawn bar and the item's identifier on the system bars.
	TestID string
	// SectionTestID names the section's container view.
	SectionTestID string
}

// TabShell is an app's top-level sections beside a drawn tab bar, which keeps clear of its edge's safe area, or the system's where every tab is a section with a SystemIcon or an Icon, on any edge on iOS and on the bottom edge on Android. A tab with OnPress set is an action button rather than a section, so a shell with an action draws its bar on every platform. On the bottom edge iOS's floats over the sections, which keep what they must show clear of it with TabBarInset. Every other bar takes room of its own, and the safe area of the sections on the bar's edge (core.Insets, core.EnvSafeArea) is 0 while it shows. Set Edge (or EdgeFunc) to mobile.TabBarLeading or mobile.TabBarTrailing to draw the bar vertically along that edge, or mobile.TabBarAutomatic to follow core.Env.VerticalBarEdge. The Selected tab's content fills the rest; Selected is the app's, set from OnChange. A bottom bar hides while the software keyboard shows, so content padded by core.EnvKeyboard meets the keyboard without an offset; a vertical bar and the sidebar stay beside the content.
//
// Form shows the tabs as a sidebar instead, and Widths chooses the form and the bar's edge by the window's width, such as a bottom bar on a phone, a rail on a tablet and a sidebar on a wide window; the shell takes no other form by device or width. A section keeps its state and navigation stack as the form changes.
type TabShell struct {
	Tabs     []ShellTab
	Selected func() int
	OnChange func(index int)
	// Edge places the tab bar along the bottom (the default), the leading
	// or trailing edge (drawn vertically), or lets the system choose via
	// core.Env.VerticalBarEdge (mobile.TabBarAutomatic). EdgeFunc binds it
	// reactively.
	Edge     mobile.TabBarEdge
	EdgeFunc func() mobile.TabBarEdge
	// Form is how the shell shows its tabs: a bar along Edge (the default) or a sidebar. FormFunc binds it reactively.
	Form     TabShellForm
	FormFunc func() TabShellForm
	// Widths, when set, chooses the form and the bar's edge by the window's width in place of Form and Edge: the last entry whose MinWidth the window reaches, in ascending order, with Form and Edge while the window is narrower than the first. The shell takes its new form as the window crosses a MinWidth.
	Widths []TabShellWidth
	// SidebarFooter is a bar pinned at the bottom of the sidebar in TabShellSidebar, with no line above it; ignored by the bar and rail forms.
	SidebarFooter []core.Node
	// BarHidden hides the system or drawn bar, or the sidebar, while it reports true, and restores the section's safe area and TabBarInset.
	BarHidden func() bool
	// LabelVisibility controls whether bar tabs show their labels under their
	// icons (mobile.TabLabelVisible by default, or mobile.TabLabelHidden for
	// centered icon-only tabs whose titles remain for assistive technology).
	// LabelVisibilityFunc binds it reactively.
	LabelVisibility     mobile.TabLabelVisibility
	LabelVisibilityFunc func() mobile.TabLabelVisibility
	// Label names the bar for assistive technology.
	Label     string
	LabelFunc func() string
	TestID    string
}

// TabShellForm is how a TabShell shows its tabs.
type TabShellForm uint8

const (
	// TabShellBar shows the tabs in a bar along the shell's Edge: at the bottom, or drawn vertically along the leading or trailing edge as a navigation rail. It is the default.
	TabShellBar TabShellForm = iota
	// TabShellSidebar shows the tabs as a sidebar's rows along the leading edge, each tab's Icon before its text and its badge at the row's end, drawn on every platform. The sidebar draws only Icon, the SVG: a tab with only a SystemIcon shows its text alone.
	TabShellSidebar
)

// TabShellWidth is the form a TabShell takes from a window width up, and the edge of its bar in TabShellBar.
type TabShellWidth struct {
	MinWidth core.Points
	Form     TabShellForm
	Edge     mobile.TabBarEdge
}

// tabBarInsetKey provides a floating tab bar's inset to its sections.
var tabBarInsetKey = core.NewKey[func() core.Points]("tabBarInset", nil)

// TabBarInset is how much of a TabShell section's bottom the floating tab
// bar covers, read in a StyleFunc: 0 where the bar takes room of its own.
func TabBarInset(cx *core.Scope) core.Points {
	if inset := tabBarInsetKey.Use(cx); inset != nil {
		return inset()
	}
	return 0
}

// Render implements core.Node.
func (s TabShell) Render(cx *core.Scope) core.Node {
	defaultSelected := 0
	for i, tab := range s.Tabs {
		if tab.OnPress == nil {
			defaultSelected = i
			break
		}
	}
	selected := func() int {
		if s.Selected == nil {
			return defaultSelected
		}
		return s.Selected()
	}
	change := func(i int) {
		if s.OnChange != nil {
			s.OnChange(i)
		}
	}
	env := cx.Env()
	form, resolvedEdge := s.layout(cx)
	hasSystem := s.hasSystemBar(cx)
	useNative := func() bool {
		if !hasSystem || form() != TabShellBar {
			return false
		}
		return env.OS() == core.OSIOS || resolvedEdge() == mobile.TabBarBottom
	}
	floating := func() bool {
		return env.OS() == core.OSIOS && hasSystem && resolvedEdge() == mobile.TabBarBottom
	}
	hidden := func() bool { return s.BarHidden != nil && s.BarHidden() }
	// Only a bottom bar gives way to the software keyboard; a vertical bar or sidebar stays beside the content being edited.
	keyboardHides := func() bool { return resolvedEdge() == mobile.TabBarBottom && env.KeyboardHeight() > 0 }
	var sections []core.Node
	for i, tab := range s.Tabs {
		if tab.OnPress != nil {
			continue
		}
		// A section is built when first selected, then hidden while others
		// show, keeping its state.
		seen := false
		sections = append(sections, core.View{TestID: tab.SectionTestID, Children: []core.Node{core.Show{
			When: func() bool { seen = seen || selected() == i; return seen },
			Then: func(cx *core.Scope) core.Node {
				if tab.Content == nil {
					return nil
				}
				// A bar that takes room of its own keeps clear of its edge's safe area itself, so the section ends beside it; while floating, hidden, or covered by the keyboard, the section keeps its safe area.
				outer := core.InsetsFunc(cx)
				core.ProvideInsets(cx, func() core.Edges {
					in := outer()
					if floating() || keyboardHides() || hidden() {
						return in
					}
					switch resolvedEdge() {
					case mobile.TabBarLeading:
						if env.RTL() {
							in.Right = 0
						} else {
							in.Left = 0
						}
					case mobile.TabBarTrailing:
						if env.RTL() {
							in.Left = 0
						} else {
							in.Right = 0
						}
					default:
						in.Bottom = 0
					}
					return in
				})
				return tab.Content(cx)
			}}},
			StyleFunc: func() core.Style {
				s := FillRest
				if selected() != i {
					s.Display = core.DisplayNone
				}
				return s
			}})
	}
	height := core.NewSignal(cx, core.Points(0))
	tabBarInsetKey.Provide(cx, func() core.Points {
		if !floating() || keyboardHides() || hidden() {
			return 0
		}
		return height.Get()
	})
	return core.View{TestID: s.TestID, Style: FillRest.Merge(core.Style{Background: core.ColorBackground, Color: core.ColorText}), StyleFunc: func() core.Style {
		switch resolvedEdge() {
		case mobile.TabBarLeading:
			return core.Style{Direction: core.RowReverse}
		case mobile.TabBarTrailing:
			return core.Style{Direction: core.Row}
		default:
			return core.Style{Direction: core.Column}
		}
	}, Children: []core.Node{
		core.View{Style: FillRest, Children: sections},
		core.View{Children: []core.Node{s.bar(cx, selected, change, form, resolvedEdge, useNative)}, OnLayout: func(b core.Bounds) {
			if core.Untracked(cx, floating) {
				height.Set(b.Size.Height)
			}
		},
			StyleFunc: func() core.Style {
				var st core.Style
				if floating() {
					st = core.Style{Position: core.Absolute, Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
				} else if resolvedEdge() != mobile.TabBarBottom {
					st = core.Style{Direction: core.Column}
				}
				if keyboardHides() || hidden() {
					st.Display = core.DisplayNone
				}
				return st
			}},
	}}
}

// layout is the form the shell takes now and its bar's resolved edge, the leading one for a sidebar: Widths' entry for the window's width when one is reached, else Form and Edge.
func (s TabShell) layout(cx *core.Scope) (form func() TabShellForm, edge func() mobile.TabBarEdge) {
	env := cx.Env()
	reached := func() int { return -1 }
	if len(s.Widths) > 0 {
		at := core.NewMemo(cx, func() int {
			width, at := env.Window().Width, -1
			var best core.Points
			for i, w := range s.Widths {
				if width >= w.MinWidth && (at < 0 || w.MinWidth >= best) {
					at, best = i, w.MinWidth
				}
			}
			return at
		})
		reached = at.Get
	}
	form = func() TabShellForm {
		if i := reached(); i >= 0 {
			return s.Widths[i].Form
		}
		if s.FormFunc != nil {
			return s.FormFunc()
		}
		return s.Form
	}
	edge = func() mobile.TabBarEdge {
		if form() == TabShellSidebar {
			return mobile.TabBarLeading
		}
		e := s.Edge
		if i := reached(); i >= 0 {
			e = s.Widths[i].Edge
		} else if s.EdgeFunc != nil {
			e = s.EdgeFunc()
		}
		return e.Resolve(env)
	}
	return form, edge
}

// bar is the tab bar: the tabs' icons over their text, the selected
// one in the accent; or the sidebar in TabShellSidebar.
func (s TabShell) bar(cx *core.Scope, selected func() int, change func(int), form func() TabShellForm, resolvedEdge func() mobile.TabBarEdge, useNative func() bool) core.Node {
	label := s.Label
	if s.LabelFunc != nil {
		label = ""
	}
	labelVis := func() mobile.TabLabelVisibility {
		if s.LabelVisibilityFunc != nil {
			return s.LabelVisibilityFunc()
		}
		return s.LabelVisibility
	}
	nativeBar := func(*core.Scope) core.Node {
		return mobile.TabBar{ItemsFunc: s.systemItems,
			Selected: selected, OnChange: change, EdgeFunc: resolvedEdge, LabelVisibilityFunc: labelVis, Label: label, LabelFunc: s.LabelFunc,
			Style: core.Style{FlexGrow: 1}, TestID: "tab-bar"}
	}
	drawnBar := func(cx *core.Scope) core.Node {
		var tabs []core.Node
		for i, tab := range s.Tabs {
			text := tab.Text
			if tab.TextFunc != nil {
				text = ""
			}
			hasText := tab.Text != "" || tab.TextFunc != nil
			var content []core.Node
			if tab.Icon != nil {
				content = append(content, shellTabBadge(core.Icon{SVGFunc: tab.Icon, Style: core.Style{Width: core.Pt(22), Height: core.Pt(22)}, StyleFunc: tab.iconStyle()}, tab.Badge, core.ColorDanger))
			}
			if hasText || tab.Icon == nil {
				caption := core.Text{Content: text, ContentFunc: tab.TextFunc,
					Style: TypeCaption.Merge(core.Style{FontWeight: Medium}), MaxLines: 1}
				if tab.Icon != nil {
					caption.StyleFunc = func() core.Style {
						if labelVis() == mobile.TabLabelHidden || (tab.TextFunc != nil && tab.TextFunc() == "") {
							return core.Style{Display: core.DisplayNone}
						}
						return core.Style{}
					}
				}
				var node core.Node = caption
				if tab.Icon == nil {
					node = shellTabBadge(node, tab.Badge, core.ColorDanger)
				}
				content = append(content, node)
			}
			itemLabel, itemLabelFunc := textBinding(tab.Label, tab.LabelFunc, tab.Text, tab.TextFunc)
			itemStyle := core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Gap: 2, CornerRadius: RadiusControl, BorderCurve: core.BorderCurveContinuous, Transition: quick}
			if tab.Variant == ShellTabAccent {
				itemStyle.Background = core.ColorAccent
				itemStyle.Color = core.ColorAccentText
				itemStyle.Hover = &core.Style{Background: core.ColorAccentHover}
				itemStyle.Active = &core.Style{Background: core.ColorAccentPressed}
				itemStyle.FocusVisible = FocusRing(2)
			} else {
				itemStyle.Color = core.ColorTextMuted
				itemStyle.Hover = &core.Style{Color: core.ColorText}
				itemStyle.Active = &core.Style{Background: core.ColorSurfacePressed}
				itemStyle.FocusVisible = FocusRing(-2)
				if tab.OnPress == nil {
					itemStyle.Selected = &core.Style{Color: core.ColorAccent}
				}
			}
			styleFunc := func() core.Style {
				if resolvedEdge() == mobile.TabBarBottom {
					return core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(RowHeight + 4)}
				}
				return core.Style{MinWidth: core.Pt(56), MinHeight: core.Pt(RowHeight + 12), Padding: core.Symmetric(6, 4)}
			}
			if tab.OnPress != nil {
				tabs = append(tabs, base.Button{
					Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
					OnPress:   func(core.PressEvent) { tab.OnPress() },
					Style:     itemStyle,
					StyleFunc: styleFunc,
					Children:  content,
				})
				continue
			}
			tabs = append(tabs, base.Tab{Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
				Selected:           func() bool { return selected() == i },
				AccessibilityValue: tab.badgeValue(cx),
				OnPress:            func(core.PressEvent) { change(i) },
				Style:              itemStyle,
				StyleFunc:          styleFunc,
				Children:           content})
		}
		return core.View{
			Style: core.Style{Background: core.ColorSurface},
			StyleFunc: func() core.Style {
				switch resolvedEdge() {
				case mobile.TabBarLeading:
					return core.Style{
						Direction:    core.Column,
						FlexGrow:     1,
						MinWidth:     core.Pt(72),
						Padding:      core.Symmetric(8, 6),
						Borders:      core.Edges{Right: 1},
						BorderColors: core.EdgeColors{Right: ColorLine},
						PaddingEnv:   core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea, Left: core.EnvSafeArea},
					}
				case mobile.TabBarTrailing:
					return core.Style{
						Direction:    core.Column,
						FlexGrow:     1,
						MinWidth:     core.Pt(72),
						Padding:      core.Symmetric(8, 6),
						Borders:      core.Edges{Left: 1},
						BorderColors: core.EdgeColors{Left: ColorLine},
						PaddingEnv:   core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea, Right: core.EnvSafeArea},
					}
				default:
					return core.Style{
						Direction:    core.Row,
						Padding:      core.Symmetric(4, 8),
						Borders:      core.Edges{Top: 1},
						BorderColors: core.EdgeColors{Top: ColorLine},
						PaddingEnv:   core.EnvEdges{Right: core.EnvSafeArea, Bottom: core.EnvSafeArea, Left: core.EnvSafeArea},
					}
				}
			}, Children: []core.Node{
				base.Tabs{Label: label, LabelFunc: s.LabelFunc, TestID: "tab-bar",
					StyleFunc: func() core.Style {
						if resolvedEdge() == mobile.TabBarBottom {
							return core.Style{Direction: core.Row, FlexGrow: 1, Gap: 4}
						}
						return core.Style{Direction: core.Column, FlexGrow: 1, JustifyContent: core.JustifyCenter, Gap: 4}
					}, Children: tabs},
			}}
	}
	sidebar := func(cx *core.Scope) core.Node { return s.sidebar(cx, selected, change, label) }
	return core.Show{When: func() bool { return form() == TabShellSidebar }, Then: sidebar,
		Else: func(*core.Scope) core.Node { return core.Show{When: useNative, Then: nativeBar, Else: drawnBar} }}
}

// iconStyle binds the drawn icon's color to IconColor, nil without one.
func (tab ShellTab) iconStyle() func() core.Style {
	if tab.IconColor == nil {
		return nil
	}
	return func() core.Style { return core.Style{Color: tab.IconColor()} }
}

// badgeValue is what assistive technology reads for the tab's badge.
func (tab ShellTab) badgeValue(cx *core.Scope) func() core.AccessibilityValue {
	return func() core.AccessibilityValue {
		if tab.Badge == nil {
			return core.AccessibilityValue{}
		}
		badge := tab.Badge()
		if badge.Text == "" && badge.Dot {
			return core.AccessibilityValue{Text: locales.TabBadgeNew(cx)}
		}
		return core.AccessibilityValue{Text: badge.Text}
	}
}

// sidebar is the tabs as a sidebar's rows, a Sidebar's look: each tab's icon in the accent before its text, the selected one on a faint fill of the text's color, its badge at the row's end; an action item keeps its variant.
func (s TabShell) sidebar(cx *core.Scope, selected func() int, change func(int), label string) core.Node {
	var rows []core.Node
	for i, tab := range s.Tabs {
		accent := tab.Variant == ShellTabAccent
		ink, iconInk := core.ColorText, core.ColorAccent
		if accent {
			ink, iconInk = core.ColorAccentText, core.ColorAccentText
		}
		var content []core.Node
		if tab.Icon != nil {
			content = append(content, core.Icon{SVGFunc: tab.Icon, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: iconInk}, StyleFunc: tab.iconStyle()})
		}
		text := tab.Text
		if tab.TextFunc != nil {
			text = ""
		}
		caption := core.Text{Content: text, ContentFunc: tab.TextFunc, MaxLines: 1,
			Style: core.Style{FontSize: 13, FlexGrow: 1, FlexShrink: core.Shrink(1), Color: ink}}
		content = append(content, caption)
		if tab.Badge != nil {
			content = append(content, shellRowBadge(tab.Badge, core.ColorDanger))
		}
		itemLabel, itemLabelFunc := textBinding(tab.Label, tab.LabelFunc, tab.Text, tab.TextFunc)
		style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(32), MinWidth: core.Pt(0),
			Padding: core.Symmetric(0, 8), CornerRadius: 8, BorderCurve: core.BorderCurveContinuous, Cursor: core.CursorDefault}
		if accent {
			style.Background, style.FocusVisible = core.ColorAccent, FocusRing(2)
		} else {
			style.Selected, style.FocusVisible = &core.Style{Background: core.ColorText.Faded(0.1)}, FocusRing(-2)
		}
		if tab.OnPress != nil {
			rows = append(rows, base.Button{Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
				OnPress: func(core.PressEvent) { tab.OnPress() }, Style: style, Children: content})
			continue
		}
		rows = append(rows, base.Tab{Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
			Selected:           func() bool { return selected() == i },
			AccessibilityValue: tab.badgeValue(cx),
			OnPress:            func(core.PressEvent) { change(i) },
			Style:              style, Children: content})
	}
	// The leading safe area pads the sidebar's edge outside its width, as a bar's does; the top and bottom ones pad the rows inside the scroll view, which scroll under the status bar and home indicator, except when SidebarFooter takes the bottom edge.
	tabsEnv := core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea}
	if len(s.SidebarFooter) > 0 {
		tabsEnv.Bottom = 0
	}
	children := []core.Node{
		core.Scroll{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(defaultSidebarWidth)}, Children: []core.Node{
			base.Tabs{Label: label, LabelFunc: s.LabelFunc, TestID: "tab-bar",
				Style: core.Style{Direction: core.Column, Gap: 2, Padding: core.Symmetric(10, 10),
					PaddingEnv: tabsEnv}, Children: rows}}},
	}
	if len(s.SidebarFooter) > 0 {
		children = append(children, core.View{
			TestID: "sidebar-footer",
			Style: core.Style{
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Gap:        4,
				Width:      core.Pt(defaultSidebarWidth),
				FlexShrink: core.NoShrink,
				Padding:    core.All(8),
				PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea},
			},
			Children: []core.Node{core.Func(func(cx *core.Scope) core.Node {
				core.ProvideInsets(cx, func() core.Edges { return core.Edges{} })
				return core.Group(s.SidebarFooter)
			})},
		})
	}
	return core.View{TestID: "tab-sidebar",
		Style: core.Style{Direction: core.Column, FlexGrow: 1,
			Borders: core.Edges{Right: 1}, BorderColors: core.EdgeColors{Right: ColorLine}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea}},
		StyleFunc: func() core.Style {
			return core.Style{Background: Chrome(cx)}
		},
		Children: children}
}

// shellRowBadge is a badge at the end of a sidebar's row.
func shellRowBadge(badge func() mobile.TabBadge, color core.Color) core.Node {
	return badgeMark(badge, color, core.Style{FlexShrink: core.NoShrink})
}

// badgeMark is a tab's badge placed by style: its text in a pill, or a dot, while it has one.
func badgeMark(badge func() mobile.TabBadge, color core.Color, style core.Style) core.Node {
	return core.Show{
		When: func() bool { return badge() != (mobile.TabBadge{}) },
		Then: func(*core.Scope) core.Node {
			return core.View{
				Style: style.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, MaxWidth: core.Pt(56), Background: color}),
				StyleFunc: func() core.Style {
					size, padding := core.Points(16), core.Points(4)
					if badge().Text == "" {
						size, padding = 6, 0
					}
					return core.Style{Height: core.Pt(size), MinWidth: core.Pt(size), Padding: core.Symmetric(0, padding),
						CornerRadius: size / 2}
				},
				PointerEvents: core.PointerEventsNone, AccessibilityElementsHidden: func() bool { return true },
				Children: []core.Node{core.Text{ContentFunc: func() string { return badge().Text },
					Style: core.Style{FontSize: 10, LineHeight: 12, FontWeight: Medium, Color: core.RGB(0xffffff)}, MaxLines: 1}},
			}
		},
	}
}

// shellTabBadge anchors the mark to the icon or, for a text-only tab, its label.
func shellTabBadge(face core.Node, badge func() mobile.TabBadge, color core.Color) core.Node {
	if badge == nil {
		return face
	}
	return core.View{Children: []core.Node{face,
		badgeMark(badge, color, core.Style{Position: core.Absolute, Top: core.Pt(-2), Right: core.Pt(-8)})}}
}

// hasSystemBar says whether the system's tab bar shows the tabs, checking action items and icon sources without reading reactive values.
func (s TabShell) hasSystemBar(cx *core.Scope) bool {
	if !mobile.IsAvailable(cx) {
		return false
	}
	for _, tab := range s.Tabs {
		if tab.OnPress != nil {
			return false
		}
		if tab.SystemIcon == "" && tab.Icon == nil {
			return false
		}
	}
	return true
}

// systemItems are the tabs for the system's tab bar. Each also carries its SVG, which the bar shows where SystemIcon names no SF Symbol on iOS or drawable on Android.
func (s TabShell) systemItems() []mobile.TabBarItem {
	items := make([]mobile.TabBarItem, len(s.Tabs))
	for i, tab := range s.Tabs {
		title := tab.Text
		if tab.TextFunc != nil {
			title = tab.TextFunc()
		}
		items[i] = mobile.TabBarItem{Title: title, Icon: tab.SystemIcon, TestID: tab.TestID}
		if tab.Badge != nil {
			items[i].Badge = tab.Badge()
		}
		if tab.IconColor != nil {
			items[i].IconColor = tab.IconColor()
		}
		if tab.Icon != nil {
			items[i].SVG = tab.Icon()
		}
	}
	return items
}
