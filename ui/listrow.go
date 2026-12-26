package ui

import (
	"cmp"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	listRowLeadingWidth core.Points = 18
	listRowSubIconSize  core.Points = 12
)

// ListRow is a compact one- or two-line row for a list or sidebar. Line 1
// places Leading or Icon in a fixed-width slot, a single-line truncated Title
// filling the remaining width, and optional Trailing content. When any subtitle
// field is set, line 2 places SubtitleLeading or SubtitleIcon centered in a
// slot of the same width directly under line 1's slot, a single-line truncated
// Subtitle, and optional SubtitleTrailing content.
//
// When Selected or OnPress is set, ListRow draws the list selection look
// (default and selected, with no hover or press fill) and takes presses;
// otherwise it renders its row content alone so ui.List or ui.Sidebar can
// supply the row's padding, selection and focus.
type ListRow struct {
	// Icon draws a leading glyph on line 1, read reactively. Leading replaces
	// Icon with a custom node.
	Icon    func() *core.SVG
	Leading core.Node
	// LeadingWidth is the width of the leading icon column shared by both
	// lines, 18 points when zero.
	LeadingWidth core.Points
	// IconTint colors Icon, the accent color when nil.
	IconTint func() core.Color
	// Title is line 1's single-line truncated label. TitleFunc replaces Title
	// and updates in place.
	Title     string
	TitleFunc func() string
	// Trailing ends line 1 without shrinking.
	Trailing core.Node
	// SubtitleIcon draws a small glyph centered under line 1's leading slot,
	// read reactively. SubtitleLeading replaces SubtitleIcon with a custom node.
	SubtitleIcon    func() *core.SVG
	SubtitleLeading core.Node
	// SubtitleIconTint colors SubtitleIcon, the muted color when nil.
	SubtitleIconTint func() core.Color
	// Subtitle is line 2's single-line truncated secondary text. SubtitleFunc
	// replaces Subtitle and updates in place.
	Subtitle     string
	SubtitleFunc func() string
	// SubtitleTrailing ends line 2 without shrinking.
	SubtitleTrailing core.Node
	// Selected marks the row chosen, drawing a faint fill of the text's color
	// with no hover or press fill.
	Selected func() bool
	// Dimmed fades the row's content while it returns true, for a done or muted
	// item; it stays selectable.
	Dimmed func() bool
	// OnPress runs when the row is pressed.
	OnPress  func()
	Disabled func() bool
	// Label names a pressable row for assistive technology, Title by default.
	// LabelFunc replaces Label and updates in place.
	Label     string
	LabelFunc func() string
	TestID    string
	Style     core.Style
	StyleFunc func() core.Style
}

// Render implements core.Node.
func (r ListRow) Render(_ *core.Scope) core.Node {
	hasLeading := r.Leading != nil || r.Icon != nil
	hasSubLeading := r.SubtitleLeading != nil || r.SubtitleIcon != nil
	slotW := cmp.Or(r.LeadingWidth, listRowLeadingWidth)

	line1Children := make([]core.Node, 0, 3)
	if hasLeading {
		lead := r.Leading
		if lead == nil {
			sz := min(iconSize, slotW)
			if r.IconTint != nil {
				lead = core.Icon{SVGFunc: r.Icon, Style: core.Style{Width: core.Pt(sz), Height: core.Pt(sz)}, StyleFunc: func() core.Style { return core.Style{Color: r.IconTint()} }}
			} else {
				lead = core.Icon{SVGFunc: r.Icon, Style: core.Style{Width: core.Pt(sz), Height: core.Pt(sz), Color: core.ColorAccent}}
			}
		}
		line1Children = append(line1Children, core.View{
			Style: core.Style{
				Width:          core.Pt(slotW),
				FlexShrink:     core.NoShrink,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{lead},
		})
	}
	titleText, titleFunc := textPair(r.Title, r.TitleFunc)
	line1Children = append(line1Children, core.Text{
		Content:     titleText,
		ContentFunc: titleFunc,
		MaxLines:    1,
		Style:       TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Color: core.ColorText}),
	})
	if r.Trailing != nil {
		line1Children = append(line1Children, core.View{
			Style:    core.Style{FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{r.Trailing},
		})
	}
	line1 := core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: line1Children,
	}

	buildLine2 := func() core.Node {
		line2Children := make([]core.Node, 0, 3)
		if hasLeading || hasSubLeading {
			slotStyle := core.Style{
				FlexShrink:     core.NoShrink,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			}
			subSlotW := slotW
			if !hasLeading && r.LeadingWidth == 0 {
				if r.SubtitleLeading == nil {
					subSlotW = listRowSubIconSize
					slotStyle.Width = core.Pt(subSlotW)
				}
			} else {
				slotStyle.Width = core.Pt(subSlotW)
			}
			var slotChildren []core.Node
			if r.SubtitleLeading != nil {
				slotChildren = []core.Node{r.SubtitleLeading}
			} else if r.SubtitleIcon != nil {
				sz := min(listRowSubIconSize, subSlotW)
				if r.SubtitleIconTint != nil {
					slotChildren = []core.Node{core.Icon{SVGFunc: r.SubtitleIcon, Style: core.Style{Width: core.Pt(sz), Height: core.Pt(sz)}, StyleFunc: func() core.Style { return core.Style{Color: r.SubtitleIconTint()} }}}
				} else {
					slotChildren = []core.Node{core.Icon{SVGFunc: r.SubtitleIcon, Style: core.Style{Width: core.Pt(sz), Height: core.Pt(sz), Color: core.ColorTextMuted}}}
				}
			}
			line2Children = append(line2Children, core.View{
				Style:    slotStyle,
				Children: slotChildren,
			})
		}
		subText, subFunc := textPair(r.Subtitle, r.SubtitleFunc)
		line2Children = append(line2Children, core.Text{
			Content:     subText,
			ContentFunc: subFunc,
			MaxLines:    1,
			Style:       core.Style{FontSize: 11.5, FontWeight: Regular, LineHeight: 15, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Color: core.ColorTextMuted},
		})
		if r.SubtitleTrailing != nil {
			line2Children = append(line2Children, core.View{
				Style:    core.Style{FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				Children: []core.Node{r.SubtitleTrailing},
			})
		}
		return core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
			Children: line2Children,
		}
	}

	lines := make([]core.Node, 1, 2)
	lines[0] = line1
	hasSubStatic := r.Subtitle != "" || r.SubtitleIcon != nil || r.SubtitleLeading != nil || r.SubtitleTrailing != nil
	if hasSubStatic {
		lines = append(lines, buildLine2())
	} else if r.SubtitleFunc != nil {
		lines = append(lines, core.Show{
			When: func() bool { return r.SubtitleFunc() != "" },
			Then: func(*core.Scope) core.Node { return buildLine2() },
		})
	}

	interactive := r.Selected != nil || r.OnPress != nil
	if !interactive {
		var styleFunc func() core.Style
		if r.Dimmed != nil || r.StyleFunc != nil {
			styleFunc = func() core.Style {
				var s core.Style
				if r.Dimmed != nil && r.Dimmed() {
					s.Opacity = core.Alpha(dimmedOpacity)
				}
				if r.StyleFunc != nil {
					s = s.Merge(r.StyleFunc())
				}
				return s
			}
		}
		return core.View{
			TestID:    r.TestID,
			Style:     core.Style{Width: core.Pct(100), Gap: 2, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}.Merge(r.Style),
			StyleFunc: styleFunc,
			Children:  lines,
		}
	}

	content := lines
	if r.Dimmed != nil {
		content = []core.Node{core.View{
			Style: core.Style{Gap: 2, MinWidth: core.Pt(0)},
			StyleFunc: func() core.Style {
				if r.Dimmed() {
					return core.Style{Opacity: core.Alpha(dimmedOpacity)}
				}
				return core.Style{}
			},
			Children: lines,
		}}
	}

	rootStyle := core.Style{
		Width:        core.Pct(100),
		Gap:          2,
		MinWidth:     core.Pt(0),
		Padding:      core.Symmetric(6, 8),
		CornerRadius: RadiusControl,
		Cursor:       core.CursorDefault,
		Selected:     &core.Style{Background: core.ColorText.Faded(0.1)},
		FocusVisible: FocusRing(-2),
	}.Merge(r.Style)
	rootStyleFunc := r.StyleFunc
	if r.OnPress == nil {
		return core.View{
			TestID:    r.TestID,
			Selected:  r.Selected,
			Style:     rootStyle,
			StyleFunc: rootStyleFunc,
			Children:  content,
		}
	}
	if rootStyle.Disabled == nil {
		rootStyle.Disabled = Dimmed()
	}
	if r.Selected != nil && r.Disabled != nil {
		rootStyleFunc = func() core.Style {
			var s core.Style
			if r.StyleFunc != nil {
				s = r.StyleFunc()
			}
			if r.Disabled() && r.Selected() {
				// A disabled view leaves its Selected style out.
				s = s.Merge(*rootStyle.Merge(s).Selected)
			}
			return s
		}
	}
	label, labelFunc := textBinding(r.Label, r.LabelFunc, r.Title, r.TitleFunc)
	return base.Button{
		Label:     label,
		LabelFunc: labelFunc,
		Selected:  r.Selected,
		Disabled:  r.Disabled,
		TestID:    r.TestID,
		OnPress:   func(core.PressEvent) { r.OnPress() },
		Style:     rootStyle,
		StyleFunc: rootStyleFunc,
		Children:  content,
	}
}
