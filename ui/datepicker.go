package ui

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// DatePicker is a date, a range or with TimePrecision a date and time in a
// field that opens a Calendar: a popup at it, or a sheet in the touch form
// (SetAdapt). The popup is as wide as what it holds, not as the field. The
// field shows the value in DateFormat, strftime's, or Placeholder while there
// is none. As Adapt.System says, on iOS a single date or date-and-minute
// picker without Presets, Cleanable, DisabledMatcher, DateFormat, multiple
// months, FirstDayOfWeek, controlled Open, OnOpenChange or a Style.Background
// is the system's (core.SystemDatePicker).
type DatePicker struct {
	Value        func() base.DateValue
	DefaultValue base.DateValue
	Range        bool
	// TimePrecision edits a date's time too, HourCycle its clock.
	TimePrecision base.TimePrecision
	HourCycle     base.HourCycle
	// DefaultTime is a new date's time.
	DefaultTime base.TimeOfDay
	// TimeLabel says what the time field is, in the popup.
	TimeLabel     string
	TimeLabelFunc func() string
	// Presets are values offered beside the calendar.
	Presets        []base.DatePreset
	NumberOfMonths int
	// FirstDayOfWeek starts the weeks: 1 for Monday to 7 for Sunday, the
	// user's when 0.
	FirstDayOfWeek int
	// DisabledMatcher says which days take no press.
	DisabledMatcher func(day time.Time) bool
	// DefaultMonth is a day in the month shown first while there is no
	// value, today's when zero.
	DefaultMonth    time.Time
	DateFormat      string
	Placeholder     string
	PlaceholderFunc func() string
	// Cleanable shows a button in the field while a date is chosen.
	Cleanable    bool
	Disabled     func() bool
	OnChange     func(value base.DateValue)
	Open         func() bool
	OnOpenChange func(open bool, reason base.Reason)
	// Label names the field for assistive technology.
	Label     string
	LabelFunc func() string
	TestID    string
	// Style merges over the field's, 200 pt wide: its height, padding and
	// type reach the field, as Select's do.
	Style core.Style
}

// Render implements core.Node.
func (d DatePicker) Render(cx *core.Scope) core.Node {
	own := func(cx *core.Scope) core.Node { return compactForms(cx, d.render) }
	if !d.fitsSystem() {
		return own(cx)
	}
	return systemForm(cx, core.SystemDatePickerAvailable, own, d.system)
}

// render is the date picker in a small window's forms (Adapt.Compact) or not.
func (d DatePicker) render(cx *core.Scope, compact bool) core.Node {
	own := core.NewSignal(cx, d.DefaultValue)
	value := func() base.DateValue {
		if d.Value != nil {
			return d.Value()
		}
		return own.Get()
	}
	ownOpen := core.NewSignal(cx, false)
	open := d.Open
	if open == nil {
		open = ownOpen.Get
		if d.Disabled != nil {
			cx.Effect(func() {
				if d.Disabled() {
					cx.Untrack(func() { ownOpen.Set(false) })
				}
			})
		}
	}
	shown := func() bool { return open() && (d.Disabled == nil || !d.Disabled()) }
	format := d.DateFormat
	if format == "" {
		format = "%Y-%m-%d"
		if d.TimePrecision == base.TimeSecond {
			format += " %H:%M:%S"
		} else if d.TimePrecision != base.TimeNone {
			format += " %H:%M"
		}
	}
	text := func() string { return value().Format(format) }
	box, segment := timeBox()
	present := presentation(compact)
	popup, backdrop := pickerSurface(cx, present)
	panel := core.Style{Padding: core.All(12), Gap: 8}
	var end core.Style
	if present != base.PresentSheet {
		end = popupFaded
		// A calendar has one size, unlike a list's rows: a wide field's popup would hold it beside a blank.
		panel.Width = core.MaxContent
	}
	label, labelFunc := textBinding(d.Label, d.LabelFunc, d.Placeholder, d.PlaceholderFunc)
	timeLabel, timeLabelFunc := textPair(d.TimeLabel, d.TimeLabelFunc)
	root, field := pickerStyle(d.Style)
	b := base.DatePicker{Value: value, Range: d.Range, Open: open, Disabled: d.Disabled, Presentation: present, TimePrecision: d.TimePrecision, HourCycle: d.HourCycle,
		DefaultTime: d.DefaultTime, Presets: d.Presets, Cleanable: d.Cleanable,
		CalendarConfig: calendarConfig(cx, d.NumberOfMonths, d.FirstDayOfWeek, d.DisabledMatcher, d.DefaultMonth),
		CalendarStyle:  calendarStyle(d.NumberOfMonths),
		OnOpenChange: func(v bool, r base.Reason) {
			ownOpen.Set(v)
			if d.OnOpenChange != nil {
				d.OnOpenChange(v, r)
			}
		},
		OnChange: func(v base.DateValue) {
			own.Set(v)
			if d.OnChange != nil {
				d.OnChange(v)
			}
		},
		Offset: 4, Margin: 8, Label: label, LabelFunc: labelFunc, TestID: d.TestID, RootStyle: root,
		Style:          core.Style{Group: "button", CornerRadius: RadiusControl, FocusVisible: FocusRing(2)},
		Trigger:        pickerField(cx, field, nil, pickerText(cx, field, text, d.Placeholder, d.PlaceholderFunc), lucide.Calendar, shown),
		PopupStyle:     panel,
		PopupStyleFunc: popup, BackdropStyle: backdrop, EndingStyle: end, ContentStyle: core.Style{Direction: core.Row, Gap: 12},
		PresetsStyle: core.Style{Gap: 2, MinWidth: core.Pt(96)},
		PresetStyle: TypeBody.Merge(core.Style{Padding: core.Symmetric(6, 8), CornerRadius: RadiusControl - 2,
			Color: core.ColorText, Hover: &core.Style{Background: core.ColorSurfaceHover}, Active: &core.Style{Background: core.ColorSurfacePressed}, FocusVisible: FocusRing(-1)}),
		TimeStyle: core.Style{Margin: core.Edges{Top: 8}}, TimeFieldStyle: box,
		SegmentStyle: segment, SeparatorStyle: TypeBody, TimeFieldLabel: timeLabel, TimeFieldLabelFunc: timeLabelFunc}
	if timeLabel != "" || timeLabelFunc != nil {
		tl := core.Text{Content: timeLabel, ContentFunc: timeLabelFunc, Style: TypeBody.Merge(core.Style{Color: core.ColorTextMuted})}
		if timeLabelFunc != nil {
			tl.StyleFunc = func() core.Style {
				if timeLabelFunc() == "" {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			}
		}
		b.TimeLabel = tl
	}
	if d.Cleanable {
		b.ClearButton, b.ClearButtonStyle, b.ClearButtonLabelFunc = clearMark(cx), clearStyle, func() string { return locales.ListClear(cx) }
	}
	return b
}
