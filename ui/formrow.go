package ui

import (
	"cmp"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// FormRowVariant is a FormRow's look.
type FormRowVariant uint8

const (
	// FormRowDefault is a setting: the title in the text's color, and a
	// chevron at the end when it can be pressed.
	FormRowDefault FormRowVariant = iota
	// FormRowAccent is an action: the title in the accent.
	FormRowAccent
	// FormRowDanger is a destructive action, or what went wrong: the
	// title in the danger color.
	FormRowDanger
)

// FormRow is a row of a FormSection: Leading or an Icon on a tile, Title over Detail, then Value in the muted color and the Control. Of the text and the Value, the shorter keeps its words whole while the longer gives way, and two long ones share the row evenly. With OnPress it is a button; core.RoleRadio gives it base.Radio's controlled selection and keyboard behavior within a base.RadioGroup.
type FormRow struct {
	Icon func() *core.SVG
	// TileSize is the side of the icon tile in points, 24 when zero.
	TileSize core.Points
	// Leading replaces the icon. LeadingWidth is the width reserved for
	// it in points, 24 when zero, and aligns the section's divider.
	Leading       core.Node
	LeadingWidth  core.Points
	Title, Detail string
	// TitleFunc and DetailFunc update text without rebuilding the row.
	TitleFunc, DetailFunc   func() string
	TitleStyle, DetailStyle core.Style
	// Below follows the title and detail in their text column.
	Below core.Node
	// TitleMaxLines limits the title; zero leaves it unlimited.
	TitleMaxLines int
	// MinHeight overrides the row's minimum height in points; zero keeps its default.
	MinHeight core.Points
	// Role overrides the row's role. core.RoleRadio uses base.Radio behavior in a base.RadioGroup, with Checked supplying the controlled state.
	Role     core.Role
	Checked  func() bool
	Value    func() string
	Control  core.Node
	OnPress  func()
	Disabled func() bool
	Variant  FormRowVariant
	// Label names a pressable row for assistive technology, Title by default.
	Label string
	// LabelFunc binds an explicit accessible name; an empty name uses Title.
	LabelFunc func() string
	TestID    string
	// Style merges over the row's. A pressable row has no look under the pointer unless it sets Hover; its Active replaces the press fill, and its Checked marks the chosen core.RoleRadio row.
	Style core.Style
}

// Render implements core.Node.
func (r FormRow) Render(cx *core.Scope) core.Node {
	m := formMeasuresOf(cx)
	tint := core.ColorText
	switch r.Variant {
	case FormRowAccent:
		tint = core.ColorAccent
	case FormRowDanger:
		tint = core.ColorDanger
	}
	var children []core.Node
	width := r.leadingWidth(m)
	if r.Leading != nil {
		children = append(children, core.View{Style: core.Style{Width: core.Pt(width), FlexShrink: core.NoShrink,
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, Children: []core.Node{r.Leading}})
	} else if r.Icon != nil {
		fill := ColorAccentFill
		if r.Variant == FormRowDanger {
			fill = core.ColorDanger
		}
		children = append(children, core.View{Style: core.Style{Width: core.Pt(width), Height: core.Pt(width), FlexShrink: core.NoShrink,
			CornerRadius: width / 4, BorderCurve: core.BorderCurveContinuous, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Background: fill,
		},
			Children: []core.Node{core.Icon{SVGFunc: r.Icon, Style: core.Style{Width: core.Pt(width * 14 / formIconTile), Height: core.Pt(width * 14 / formIconTile), Color: core.ColorAccentText}}}})
	}
	titleStyle := core.Style{FontSize: m.title, LineHeight: m.titleLine, Color: tint}
	titleStyle = mergeStyle(titleStyle, r.TitleStyle)
	texts := make([]core.Node, 1, 3)
	texts[0] = core.Text{Content: r.Title, ContentFunc: r.TitleFunc, MaxLines: r.TitleMaxLines, Style: titleStyle}
	if r.Detail != "" || r.DetailFunc != nil {
		detailStyle := mergeStyle(core.Style{FontSize: m.detail, FontWeight: Regular, LineHeight: m.detailLine, Color: core.ColorTextMuted}, r.DetailStyle)
		texts = append(texts, core.Show{When: func() bool { return textValue(r.Detail, r.DetailFunc) != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{Content: r.Detail, ContentFunc: r.DetailFunc, Style: detailStyle}
		}})
	}
	if r.Below != nil {
		texts = append(texts, r.Below)
	}
	children = append(children, core.View{Style: core.Style{Gap: 1, Padding: core.Symmetric(m.textPad, 0), FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: texts})
	if r.Value != nil {
		children = append(children, core.Text{
			ContentFunc: r.Value,
			MaxLines:    1,
			Style:       core.Style{FontSize: m.value, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Color: core.ColorTextMuted},
		})
	}
	if r.Control != nil {
		children = append(children, core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{core.Func(func(cx *core.Scope) core.Node {
			rowEndKey.Provide(cx, true)
			return r.Control
		})}})
	}
	if r.OnPress != nil && r.Role != core.RoleRadio && r.Variant == FormRowDefault {
		children = append(children, core.Icon{SVGFunc: lucide.ChevronRight, Style: core.Style{Width: core.Pt(m.chevron), Height: core.Pt(m.chevron), Color: ColorFaint}})
	}
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: m.gap, MinHeight: core.Pt(cmp.Or(r.MinHeight, m.height)),
		Padding: core.Symmetric(m.padY, m.pad)}
	if r.Value != nil {
		// A flex row would take from the title and the value by their widths, breaking a short one beside a long one. These two columns instead grow evenly up to their content, so the shorter stays whole and the longer takes what is left, and then the text's fills the row.
		style.Display, style.GridAutoFlow, style.GridAutoColumns = core.DisplayGrid, core.FlowColumn, "max-content"
		style.GridTemplateColumns = "minmax(0, auto) minmax(0, max-content)"
		if width != 0 {
			style.GridTemplateColumns = "max-content " + style.GridTemplateColumns
		}
	}
	label, labelFunc := textBinding(r.Label, r.LabelFunc, r.Title, r.TitleFunc)
	if r.Role == core.RoleRadio {
		style.FocusVisible = FocusRing(-2)
		style.Disabled = Dimmed()
		style = mergeStyle(style, r.Style)
		return base.Radio{Label: label, LabelFunc: labelFunc, TestID: r.TestID, Checked: r.Checked, Disabled: r.Disabled,
			OnChange: func(bool) {
				if r.OnPress != nil {
					r.OnPress()
				}
			}, Style: style,
			Children: children}
	}
	if r.OnPress == nil {
		if r.Role == core.RoleNone {
			label, labelFunc = "", nil
		}
		return core.View{TestID: r.TestID, Role: r.Role, Label: label, LabelFunc: labelFunc, Style: mergeStyle(style, r.Style), Children: children}
	}
	style.Active = &surfaceHoverStyle
	style.FocusVisible = FocusRing(-2)
	style.Disabled = Dimmed()
	return base.Button{Role: r.Role, Label: label, LabelFunc: labelFunc, TestID: r.TestID, Disabled: r.Disabled, OnPress: func(core.PressEvent) { r.OnPress() },
		Style:    mergeStyle(style, r.Style),
		Children: children}
}

// leadingWidth is the slot used by both the row and its hairline.
func (r FormRow) leadingWidth(m *formMeasures) core.Points {
	switch {
	case r.Leading != nil:
		return cmp.Or(r.LeadingWidth, m.tile)
	case r.Icon != nil:
		return cmp.Or(r.TileSize, m.tile)
	default:
		return 0
	}
}
