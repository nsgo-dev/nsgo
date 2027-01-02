package ui

import (
	"cmp"
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// NumberInput is base.NumberInput in ui's look, with buttons stacked at
// its end, or a minus and a plus in the touch form (SetAdapt) — UIKit's
// stepper (core.SystemStepper) on iOS under Adapt.System unless HideSteppers
// is set. What is typed is read as the field is left or Return pressed, and
// kept to the range and rounded unless NoSnap is set; text that is no number
// gives the value back. With Live, a number in range is reported as it is
// typed too. A drag across its Leading handle scrubs it.
type NumberInput struct {
	// Ref is the field's; LabelledBy and Invalid are a core.Input's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	Invalid    func() bool
	Value      func() float64
	OnChange   func(value float64)
	// OnSubmit receives the value on Return, after OnChange, as to send a form. Text that is no number gives the value back instead.
	OnSubmit func(value float64)
	// Min and Max are the range, when Max is above Min.
	Min, Max float64
	// Step is what the buttons, the keys and the scrub change the value
	// by; 1 when 0.
	Step float64
	// Precision is what typed values round to from Min; 0 uses Step.
	Precision float64
	// NoSnap leaves typed values unrounded, but still holds them to the range.
	NoSnap bool
	// Live reports a number in range as OnChange as it is typed, leaving
	// the field's text alone until the field is left or Return pressed.
	Live bool
	// Format writes the value, with the decimals of the rounding grid when
	// nil, or the shortest round-trip decimal with NoSnap. Changes to
	// signals Format reads refresh the shown value outside editing.
	// Parse reads it back, using strconv.ParseFloat when nil.
	Format func(value float64) string
	Parse  func(text string) (float64, bool)
	// Leading is the scrub handle's icon, or LeadingText its text, such
	// as "W"; without either the field has no handle. Its test ID is the
	// field's with "-scrub".
	Leading         func() *core.SVG
	LeadingText     string
	LeadingTextFunc func() string
	// HideSteppers leaves the buttons out.
	HideSteppers bool
	// IncrementLabel and DecrementLabel name the buttons for assistive
	// technology.
	IncrementLabel, DecrementLabel         string
	IncrementLabelFunc, DecrementLabelFunc func() string
	Disabled                               func() bool
	// Label names the field for assistive technology.
	Label string
	// LabelFunc binds a changing Label.
	LabelFunc func() string
	TestID    string
	Style     core.Style
	// OnFocusIn and OnFocusOut are base.NumberInput's.
	OnFocusIn, OnFocusOut func()
}

// step is the value's step.
func (n NumberInput) step() float64 {
	if n.Step > 0 {
		return n.Step
	}
	return 1
}

// precision is the positive finite explicit rounding grid, or zero to use Step.
func (n NumberInput) precision() float64 {
	if n.Precision > 0 && !math.IsNaN(n.Precision) && !math.IsInf(n.Precision, 0) {
		return n.Precision
	}
	return 0
}

// decimals is how many digits after the point step needs.
func decimals(step float64) int {
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// Render implements core.Node.
func (n NumberInput) Render(cx *core.Scope) core.Node {
	if !n.HideSteppers && touchForm(cx) {
		return systemForm(cx, core.SystemStepperAvailable, n.own, n.system)
	}
	return n.own(cx)
}

// own is the number input in ui's look.
func (n NumberInput) own(cx *core.Scope) core.Node {
	return n.look(cx, n.baseInput(cx))
}

func (n NumberInput) baseInput(_ *core.Scope) base.NumberInput {
	precision := n.precision()
	format := n.Format
	if format == nil {
		d := -1
		if !n.NoSnap {
			d = decimals(cmp.Or(precision, n.step()))
			if n.Max > n.Min {
				d = max(d, decimals(n.Min))
			}
		}
		format = func(v float64) string { return strconv.FormatFloat(v, 'f', d, 64) }
	}
	parse := n.Parse
	if parse == nil {
		parse = func(s string) (float64, bool) {
			v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
		}
	}
	number := func(v float64) func() *float64 { return func() *float64 { return &v } }
	label, labelFunc := textPair(n.Label, n.LabelFunc)
	incLabel, incLabelFunc := textPair(n.IncrementLabel, n.IncrementLabelFunc)
	decLabel, decLabelFunc := textPair(n.DecrementLabel, n.DecrementLabelFunc)
	in := base.NumberInput{OnFocusIn: n.OnFocusIn, OnFocusOut: n.OnFocusOut, Ref: n.Ref, LabelledBy: n.LabelledBy, Invalid: n.Invalid, Format: format, Parse: parse, OnCommit: true, Live: n.Live,
		Snap: !n.NoSnap, Precision: precision, Step: n.step, Disabled: n.Disabled, Label: label, LabelFunc: labelFunc, TestID: n.TestID,
		ControlsRight: true, IncrementLabel: incLabel, IncrementLabelFunc: incLabelFunc, DecrementLabel: decLabel, DecrementLabelFunc: decLabelFunc,
		Value: func() *float64 {
			v := 0.0
			if n.Value != nil {
				v = n.Value()
			}
			return &v
		},
		OnChange: func(v *float64) {
			if v != nil && n.OnChange != nil {
				n.OnChange(*v)
			}
		},
		OnSubmit: func(v *float64) {
			if v != nil && n.OnSubmit != nil {
				n.OnSubmit(*v)
			}
		}}
	if n.Max > n.Min {
		in.Min, in.Max = number(n.Min), number(n.Max)
	}
	return in
}

var numberInputTextStyle = core.Style{
	FontSize: TypeBody.FontSize, LineHeight: TypeBody.LineHeight,
	FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(32), Padding: core.Symmetric(0, 10),
	Color: core.ColorText, PlaceholderColor: ColorFaint, SelectionColor: core.ColorSelection, CaretColor: core.ColorAccent,
}

// look is in in ui's look: what a base form with a number input of its
// own takes, a scrub handle it brings included.
func (n NumberInput) look(cx *core.Scope, in base.NumberInput) base.NumberInput {
	in.InputStyle = numberInputTextStyle
	in.Style = mergeStyle(core.Style{Direction: core.Row, AlignItems: core.AlignStretch, Height: core.Pt(fieldHeight(cx)), Width: core.Pt(160),
		CornerRadius: RadiusControl, BorderWidth: 1, Overflow: core.Hidden, Transition: quick,
		BorderColor: ColorFieldBorder, Background: ColorField,
		Hover: &inputHoverStyle,
		Focus: &pickerFieldOpenBorderStyle, AriaInvalid: invalidRim(),
		Disabled: disabledField(n.Style)}, n.Style)
	if n.Leading != nil || n.LeadingText != "" || n.LeadingTextFunc != nil {
		in.Scrub = n.handle(cx)
		if n.TestID != "" {
			in.ScrubTestID = n.TestID + "-scrub"
		}
	}
	if in.Scrub != nil {
		in.ScrubStyle = TypeLabel.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, MinWidth: core.Pt(ButtonHeight - 6),
			Padding: core.Edges{Left: 8}, Cursor: core.CursorColResize,
			Color: core.ColorTextMuted,
		})
		in.InputStyle.Padding.Left = 4
	}
	if !n.HideSteppers {
		n.steppers(cx, &in)
	}
	in.Style.MinWidth = core.Pt(n.minWidth(cx, in.Scrub != nil))
	return in
}

// minWidth holds the field's least width, the handle and the steppers with the border, so a width an app gives for one form, such as the desktop's narrow chevron column, grows to fit the touch form's square buttons instead of clipping the plus.
func (n NumberInput) minWidth(cx *core.Scope, handle bool) core.Points {
	w := core.Points(32 + 2)
	if handle {
		w += ButtonHeight - 6
	}
	switch {
	case n.HideSteppers:
	case touchForm(cx):
		w += 2 * fieldHeight(cx)
	default:
		w += 22
	}
	return w
}

// handle is what the leading handle shows.
func (n NumberInput) handle(_ *core.Scope) core.Node {
	if n.Leading != nil {
		return core.Icon{SVGFunc: n.Leading, Style: core.Style{Width: core.Pt(iconSize - 2), Height: core.Pt(iconSize - 2), Color: core.ColorTextMuted}}
	}
	return textLine(n.LeadingText, n.LeadingTextFunc, TypeLabel.Merge(core.Style{Color: core.ColorTextMuted}), 1)
}

// steppers draws in's buttons: stacked chevrons, or a minus and a plus in
// the touch form.
func (n NumberInput) steppers(cx *core.Scope, in *base.NumberInput) {
	face := core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Transition: quick, Borders: core.Edges{Left: 1},
		Color: core.ColorTextMuted, BorderColors: core.EdgeColors{Left: ColorLine, Top: ColorLine},
		Hover: &core.Style{Background: core.ColorSurfaceHover, Color: core.ColorText}, Active: &core.Style{Background: core.ColorSurfacePressed},
		FocusVisible: FocusRing(-2), Disabled: &core.Style{Cursor: core.CursorDefault, Color: ColorFaint, Background: transparent}}
	icon := func(svg func() *core.SVG) core.Node { return glyph(svg, iconSize-4) }
	if !touchForm(cx) {
		half := face.Merge(core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(22)})
		in.IncrementButton, in.DecrementButton = icon(lucide.ChevronUp), icon(lucide.ChevronDown)
		in.IncrementButtonStyle, in.DecrementButtonStyle = half, half.Merge(core.Style{Borders: core.Edges{Left: 1, Top: 1}})
		return
	}
	square := face.Merge(core.Style{Width: core.Pt(fieldHeight(cx))})
	in.IncrementButton, in.DecrementButton = icon(lucide.Plus), icon(lucide.Minus)
	in.IncrementButtonStyle, in.DecrementButtonStyle = square, square
	// The column's two buttons in a row, the minus first.
	in.ControlsStyle = core.Style{Direction: core.RowReverse}
}
