package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Checkbox is checked, unchecked or indeterminate, with Text or the app's
// Children beside its box.
type Checkbox struct {
	// Ref and LabelledBy are the control view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	Invalid    func() bool
	Checked    func() bool
	// Indeterminate is neither checked nor unchecked, as "select all" over
	// a partial selection; a press then asks for checked.
	Indeterminate func() bool
	Disabled      func() bool
	// OnChange receives the value a press asks for.
	OnChange func(checked bool)
	// OnChangeEvent receives the requested value and the originating press, including its modifier keys. When set, it replaces OnChange.
	OnChangeEvent func(checked bool, press core.PressEvent)
	Text          string
	TextFunc      func() string
	// Children replace Text.
	Children []core.Node
	// Label is what assistive technology reads, Text when empty.
	Label     string
	LabelFunc func() string
	Hint      string
	HintFunc  func() string
	TestID    string
	Style     core.Style
	// OnFocusIn and OnFocusOut are base.Checkbox's.
	OnFocusIn, OnFocusOut func()
}

// Render implements core.Node.
func (c Checkbox) Render(cx *core.Scope) core.Node {
	shown := func(on func(*core.GroupStyle, *core.Style)) core.Style {
		gs := &core.GroupStyle{Name: selectionGroup}
		on(gs, &core.Style{Display: core.DisplayFlex})
		return core.Style{Display: core.DisplayNone, GroupStyle: gs}
	}
	checkSize := core.Points(iconSize - 4)
	check := core.View{Style: shown(func(gs *core.GroupStyle, s *core.Style) { gs.Checked = s }),
		Children: []core.Node{core.Canvas{
			Style: core.Style{Width: core.Pt(checkSize), Height: core.Pt(checkSize)},
			Draw: func(d *core.Drawing, s core.Size) {
				scale := float32(min(s.Width, s.Height)) / 24
				var p core.Path
				p.MoveTo(20*scale, 6*scale)
				p.LineTo(9*scale, 17*scale)
				p.LineTo(4*scale, 12*scale)
				d.SetStrokeColor(cx.ResolveColor(core.ColorAccentText))
				d.SetLineWidth(2 * scale)
				d.SetLineCap(core.CapRound)
				d.SetLineJoin(core.JoinRound)
				d.StrokePath(&p)
			},
		}}}
	dash := core.View{Style: core.Style{Width: core.Pt(iconSize / 2), Height: core.Pt(2), CornerRadius: 1, Background: core.ColorAccentText}.
		Merge(shown(func(gs *core.GroupStyle, s *core.Style) { gs.Indeterminate = s }))}
	on := &core.Style{Background: ColorAccentFill, BorderColor: ColorAccentFill}
	box := core.Style{Width: core.Pt(iconSize), Height: core.Pt(iconSize), CornerRadius: RadiusSmall, BorderWidth: 1,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick, Disabled: &core.Style{Opacity: core.Alpha(0.45)},
		BorderColor: ColorFieldBorder, Background: ColorField,
		GroupStyle: &core.GroupStyle{Name: selectionGroup, Hover: &core.Style{BorderColor: ColorFaint}},
		Checked:    on, Indeterminate: on, AriaInvalid: invalidRim()}
	label, labelFunc := textBinding(c.Label, c.LabelFunc, c.Text, c.TextFunc)
	return base.Checkbox{OnFocusIn: c.OnFocusIn, OnFocusOut: c.OnFocusOut, Ref: c.Ref, LabelledBy: c.LabelledBy, Invalid: c.Invalid, Checked: c.Checked, Indeterminate: c.Indeterminate, Disabled: c.Disabled, OnChange: c.OnChange, OnChangeEvent: c.OnChangeEvent,
		Style:          selectionRow.Merge(core.Style{FocusVisible: FocusRing(2)}).Merge(c.Style),
		IndicatorStyle: box, IndicatorStyleFunc: func() core.Style { return core.Style{Shadows: FinOf(cx).Raised().Shadows} },
		Indicator: core.View{Children: []core.Node{check, dash}},
		Children:  selectionLabel(cx, c.Text, c.TextFunc, c.Children), Label: label, LabelFunc: labelFunc, Hint: c.Hint, HintFunc: c.HintFunc, TestID: c.TestID}
}
