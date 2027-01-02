package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// TimeField is a time of day in a field 28 pt tall, edited a segment at a
// time: digits, the arrows, and a press on a segment. As Adapt.System says,
// on iOS one without TimeSecond or a Style.Background is the system's time
// picker (core.SystemDatePicker).
type TimeField struct {
	Value        func() base.TimeOfDay
	DefaultValue base.TimeOfDay
	Precision    base.TimePrecision
	HourCycle    base.HourCycle
	Disabled     func() bool
	OnChange     func(value base.TimeOfDay)
	// Label names it for assistive technology.
	Label     string
	LabelFunc func() string
	TestID    string
	// Style merges over the field's.
	Style core.Style
}

// timeBox is a time field's box and its segments' looks.
func timeBox() (core.Style, core.Style) {
	box := core.Style{Position: core.Relative, AlignItems: core.AlignCenter, AlignSelf: core.AlignStart, Height: core.Pt(ButtonHeight),
		Padding: core.Symmetric(0, 6), BorderWidth: 1, CornerRadius: RadiusControl, BorderCurve: core.BorderCurveContinuous, Disabled: Dimmed(),
		Background: ColorField, BorderColor: ColorFieldBorder, FocusWithin: &core.Style{BorderColor: core.ColorAccent}}
	segment := TypeBody.Merge(core.Style{Padding: core.Symmetric(1, 3), CornerRadius: 4,
		Color: core.ColorText, Focus: &core.Style{Background: ColorAccentFill, Color: core.ColorAccentText}})
	return box, segment
}

// Render implements core.Node.
func (t TimeField) Render(cx *core.Scope) core.Node {
	if !t.fitsSystem() {
		return t.own(cx)
	}
	return systemForm(cx, core.SystemDatePickerAvailable, t.own, t.system)
}

// own is the time field in ui's look.
func (t TimeField) own(_ *core.Scope) core.Node {
	box, segment := timeBox()
	label, labelFunc := textPair(t.Label, t.LabelFunc)
	return base.TimeField{Value: t.Value, DefaultValue: t.DefaultValue, Precision: t.Precision, HourCycle: t.HourCycle, Disabled: t.Disabled,
		OnChange: t.OnChange, Label: label, LabelFunc: labelFunc, TestID: t.TestID, Style: box.Merge(t.Style),
		SegmentStyle: segment, SeparatorStyle: TypeBody}
}
