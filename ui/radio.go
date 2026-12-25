package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Radio is one option of a RadioGroup, with Text or the app's Children
// beside its ring.
type Radio struct {
	// Ref and LabelledBy are the control view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	Invalid    func() bool
	Checked    func() bool
	Disabled   func() bool
	// OnChange receives true when the unchecked radio is pressed: check it
	// and uncheck the others.
	OnChange func(checked bool)
	Text     string
	TextFunc func() string
	// Children replace Text.
	Children []core.Node
	// Label is what assistive technology reads, Text when empty.
	Label     string
	LabelFunc func() string
	Hint      string
	HintFunc  func() string
	TestID    string
	Style     core.Style
	// OnFocusIn and OnFocusOut are base.Radio's.
	OnFocusIn, OnFocusOut func()
}

// Render implements core.Node.
func (r Radio) Render(cx *core.Scope) core.Node {
	dot := core.View{Style: core.Style{Width: core.Pt(iconSize * 3 / 8), Height: core.Pt(iconSize * 3 / 8), CornerRadius: RadiusFull,
		Display: core.DisplayNone, GroupStyle: &core.GroupStyle{Name: selectionGroup, Checked: &core.Style{Display: core.DisplayFlex}},
		Background: core.ColorAccentText,
	}}
	ring := core.View{Style: core.Style{Width: core.Pt(iconSize), Height: core.Pt(iconSize), CornerRadius: RadiusFull, BorderWidth: 1, FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick,
		BorderColor: ColorFieldBorder, Background: ColorField,
		GroupStyle: &core.GroupStyle{Name: selectionGroup, Hover: &core.Style{BorderColor: ColorFaint},
			Checked: &core.Style{Background: ColorAccentFill, BorderColor: ColorAccentFill}, AriaInvalid: invalidRim(),
			Disabled: &core.Style{Opacity: core.Alpha(0.45)}}},
		StyleFunc: func() core.Style { return core.Style{Shadows: FinOf(cx).Raised().Shadows} },
		Children:  []core.Node{dot}}
	label, labelFunc := textBinding(r.Label, r.LabelFunc, r.Text, r.TextFunc)
	return base.Radio{OnFocusIn: r.OnFocusIn, OnFocusOut: r.OnFocusOut, Ref: r.Ref, LabelledBy: r.LabelledBy, Invalid: r.Invalid, Checked: r.Checked, Disabled: r.Disabled, OnChange: r.OnChange,
		Style:    selectionRow.Merge(core.Style{FocusVisible: FocusRing(2)}).Merge(r.Style),
		Children: append([]core.Node{ring}, selectionLabel(cx, r.Text, r.TextFunc, r.Children)...), Label: label, LabelFunc: labelFunc, Hint: r.Hint, HintFunc: r.HintFunc, TestID: r.TestID}
}

// RadioGroup holds the Radios of one choice, stacked or in a row.
type RadioGroup struct {
	Horizontal bool
	Children   []core.Node
	// Label names the choice for assistive technology.
	Label     string
	LabelFunc func() string
	TestID    string
	Style     core.Style
}

// Render implements core.Node.
func (g RadioGroup) Render(*core.Scope) core.Node {
	s := core.Style{Gap: 4}
	if g.Horizontal {
		s = core.Style{Direction: core.Row, Wrap: core.Wrap, ColumnGap: 16, RowGap: 4}
	}
	return base.RadioGroup{Style: s.Merge(g.Style), Children: g.Children, Label: g.Label, LabelFunc: g.LabelFunc, TestID: g.TestID}
}
