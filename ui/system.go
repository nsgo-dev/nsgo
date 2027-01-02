package ui

import (
	"cmp"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// systemForm builds a control as the platform's own where Adapt.System asks for it and available says the platform has one, else in ui's look.
func systemForm(cx *core.Scope, available func(*core.Scope) bool, own, system func(*core.Scope) core.Node) core.Node {
	if !systemControls(cx) {
		return own(cx)
	}
	return core.Show{When: func() bool { return available(cx) }, Then: system, Else: own}
}

// systemLayout is style without the look a system control draws itself.
func systemLayout(style core.Style) core.Style {
	style.Padding, style.CornerRadius, style.BorderWidth, style.BorderColor, style.Color = core.Edges{}, 0, 0, 0, 0
	style.Hover, style.Active, style.FocusVisible, style.Disabled = nil, nil, nil, nil
	return style
}

// fitsSystem reports whether the system's button can show all of b's look.
func (b Button) fitsSystem() bool { return b.TextStyle.IsZero() && b.Style.Background == 0 }

// system is the button as the platform's own.
func (b Button) system(cx *core.Scope) core.SystemButton {
	style := core.Style{FlexGrow: b.Flex, FlexShrink: core.Shrink(b.Flex)}
	touch := touchForm(cx)
	if touch {
		style.Height = core.Pt(b.Size.heightFor(true))
	}
	alone := b.Text == "" && b.TextFunc == nil
	if alone {
		if side := cmp.Or(b.Side, sized[core.Points](b.Size, 34, 28, 48)); b.Side != 0 || !touch {
			style.Width, style.Height = core.Pt(side), core.Pt(side)
		} else {
			style.Width = style.Height
		}
	}
	out := core.SystemButton{Ref: b.Ref, LabelledBy: b.LabelledBy, TextFunc: func() string {
		if is(b.Busy) {
			if text := b.busyLabel(); text != "" {
				return text
			}
		}
		return textValue(b.Text, b.TextFunc)
	}, Icon: b.Icon, Symbol: b.Symbol, Disabled: b.Disabled, Busy: b.Busy, OnPress: b.OnPress, Size: sized(b.Size, "", "small", "large"),
		TestID: b.TestID, TestIDFunc: b.TestIDFunc, Style: systemLayout(mergeStyle(style, b.Style))}
	if b.Label != "" || b.LabelFunc != nil {
		out.LabelFunc = func() string {
			if is(b.Busy) {
				if text := b.busyLabel(); text != "" {
					return text
				}
			}
			return textValue(b.Label, b.LabelFunc)
		}
	}
	switch b.Variant {
	case ButtonPrimary:
		out.Variant = core.SystemButtonProminent
	case ButtonGhost, ButtonGhostTinted, ButtonGhostDanger:
		out.Variant = core.SystemButtonPlain
	default:
		if barKey.Use(cx) != nil {
			out.Variant = core.SystemButtonPlain
		}
	}
	// An icon alone stays in the middle of its square.
	out.FlushEnd = out.Variant == core.SystemButtonPlain && !alone && rowEndKey.Use(cx)
	if b.Variant != ButtonPrimary {
		fg := buttonLookFor(b.Variant).fg
		out.Tint = func() core.Color { return fg }
		if alone && b.Tint != nil {
			out.Tint = b.Tint
		}
	}
	return out
}

// system is the button as the platform's own.
func (b IconButton) system(cx *core.Scope) core.Node {
	size := b.Size
	if size == 0 {
		size = 34
		if touchForm(cx) {
			size = 44
		}
	}
	out := core.SystemButton{Icon: b.Icon, Symbol: b.Symbol, Label: b.Label, LabelFunc: b.LabelFunc, Tint: b.Tint, Disabled: b.Disabled, OnPress: b.OnPress,
		TestID: b.TestID, TestIDFunc: b.TestIDFunc, Style: systemLayout(mergeStyle(core.Style{Width: core.Pt(size), Height: core.Pt(size)}, b.Style))}
	switch b.Variant {
	case IconButtonGhost:
		out.Variant = core.SystemButtonPlain
	case IconButtonPrimary:
		// Its Tint is the glyph's color, which the system picks for its fill.
		out.Variant, out.Tint = core.SystemButtonProminent, nil
	default:
		if barKey.Use(cx) != nil {
			out.Variant = core.SystemButtonPlain
		}
	}
	return out
}

// system is the menu as the platform's own.
func (m Menu) system(cx *core.Scope) core.Node {
	b := m.Trigger.system(cx)
	b.Menu = func() []core.MenuItem { return systemMenuItems(m.Children) }
	b.OnPress, b.Disabled = nil, nil
	if m.Label != "" || m.LabelFunc != nil {
		b.Label, b.LabelFunc = m.Label, m.LabelFunc
	}
	b.TestID, b.TestIDFunc = m.TestID, nil
	return b
}

// systemMenuFits reports whether the system's menu can hold children.
func systemMenuFits(children []core.Node) bool {
	return !slices.ContainsFunc(children, func(n core.Node) bool {
		switch n := n.(type) {
		case nil, MenuSeparator:
			return false
		case MenuItem:
			return n.Leading != nil || n.Trailing != nil || n.NoCloseOnSelect
		case Submenu:
			return !systemMenuFits(n.Children)
		case core.Group:
			return !systemMenuFits(n)
		}
		return true
	})
}

// systemMenuItems are children, which systemMenuFits, as the system's menu has them.
func systemMenuItems(children []core.Node) []core.MenuItem {
	var items []core.MenuItem
	for _, n := range children {
		switch n := n.(type) {
		case MenuSeparator:
			items = append(items, core.MenuItem{Separator: true})
		case MenuItem:
			items = append(items, core.MenuItem{Label: textValue(n.Text, n.TextFunc), Icon: systemMenuIcon(n.Icon), Symbol: n.Symbol, Destructive: n.Variant == MenuItemDanger,
				Checkable: n.Checked != nil, Checked: is(n.Checked), Disabled: is(n.Disabled), OnSelect: selectOf(n.OnSelect)})
		case Submenu:
			it := core.MenuItem{Label: textValue(n.Text, n.TextFunc), Icon: systemMenuIcon(n.Icon), Symbol: n.Symbol}
			if is(n.Disabled) {
				it.Disabled = true
			} else {
				it.Items = systemMenuItems(n.Children)
			}
			items = append(items, it)
		case core.Group:
			items = append(items, systemMenuItems(n)...)
		}
	}
	return items
}

// selectOf is fn, or one that does nothing, as an item without one cannot be chosen.
func selectOf(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	return fn
}

func systemMenuIcon(icon func() *core.SVG) core.MenuIcon {
	if icon == nil {
		return core.MenuIcon{}
	}
	return core.MenuIcon{SVG: icon()}
}

// barKey tells a control it stands in the system's header, whose glass holds the system's buttons that have no fill of their own, and what the header's TintColor is; nil elsewhere.
var barKey = core.NewKey[func() core.Color]("ui.bar", nil)

// rowEndKey tells a control it stands at the end of a FormRow, where the system's pop-up button has no glass of its own and ends where the row's values do.
var rowEndKey = core.NewKey("ui.rowEnd", false)

// system is the select as the platform's own pop-up button.
func (s Select[T]) system(cx *core.Scope) core.Node {
	options := func() []Option[T] {
		if s.OptionsFunc != nil {
			return s.OptionsFunc()
		}
		return s.Options
	}
	chosen := func(options []Option[T]) int {
		if s.Value == nil {
			return -1
		}
		v := s.Value()
		return slices.IndexFunc(options, func(o Option[T]) bool { return o.Value == v })
	}
	style := core.Style{}
	if touchForm(cx) {
		style.Height = core.Pt(SizeDefault.heightFor(true))
	}
	out := core.SystemButton{Ref: s.Ref, LabelledBy: s.LabelledBy, Invalid: s.Invalid, Disabled: s.Disabled, PopUp: true, TestID: s.TestID,
		AlignStart: s.Style.Width != (core.Length{}), Style: systemLayout(mergeStyle(style, s.Style)),
		TextFunc: func() string {
			options := options()
			if i := chosen(options); i >= 0 {
				return options[i].label()
			}
			return textValue(s.Placeholder, s.PlaceholderFunc)
		},
		Menu: func() []core.MenuItem {
			options := options()
			at := chosen(options)
			items := make([]core.MenuItem, len(options))
			for i, o := range options {
				items[i] = core.MenuItem{Label: o.label(), Checkable: true, Radio: true, Checked: i == at, Disabled: is(o.Disabled), OnSelect: func() {
					if s.OnChange != nil {
						s.OnChange(o.Value)
					}
				}}
			}
			return items
		}}
	// What it chooses for, before what is chosen, as the button's text is only the latter.
	if label, labelFunc := textBinding(s.Label, s.LabelFunc, "", nil); label != "" || labelFunc != nil {
		text := out.TextFunc
		out.LabelFunc = func() string {
			name, value := textValue(label, labelFunc), text()
			if name == "" || value == "" {
				return name + value
			}
			return name + ", " + value
		}
	}
	if tint := barKey.Use(cx); tint != nil {
		out.Variant, out.Tint = core.SystemButtonPlain, tint
	}
	if rowEndKey.Use(cx) {
		out.Variant, out.AlignStart, out.FlushEnd = core.SystemButtonPlain, false, true
		out.Style.Width = core.Length{}
		out.Tint = func() core.Color { return core.ColorTextMuted }
	}
	if invalid := s.Invalid; invalid != nil {
		tint := out.Tint
		out.Tint = func() core.Color {
			switch {
			case invalid():
				return core.ColorDanger
			case tint != nil:
				return tint()
			}
			return core.ColorText
		}
	}
	return out
}

// system is the tab list as the platform's own segmented control.
func (t Tabs[T]) system(cx *core.Scope) core.Node {
	options := func() []Option[T] {
		if t.OptionsFunc != nil {
			return t.OptionsFunc()
		}
		return t.Options
	}
	selected := func() int {
		if t.Value == nil {
			return 0
		}
		v := t.Value()
		return slices.IndexFunc(options(), func(o Option[T]) bool { return o.Value == v })
	}
	style := core.Style{}
	if !t.Equal {
		style.AlignSelf = core.AlignStart
	}
	return core.SystemSegmented{Label: t.Label, LabelFunc: t.LabelFunc, TestID: t.TestID, Style: systemLayout(mergeStyle(style, t.Style)), Selected: selected,
		Segments: func() []core.SystemSegment {
			options := options()
			out := make([]core.SystemSegment, len(options))
			for i, o := range options {
				out[i] = core.SystemSegment{Label: o.label(), Disabled: is(o.Disabled)}
				if o.Icon != nil {
					out[i].Icon = o.Icon()
				}
			}
			return out
		},
		OnChange: func(i int) {
			options := core.Untracked(cx, options)
			if t.OnChange != nil && i >= 0 && i < len(options) && i != core.Untracked(cx, selected) {
				t.OnChange(options[i].Value)
			}
		}}
}

// fitsSystem reports whether the system's slider can show s.
func (s Slider) fitsSystem() bool {
	return s.High == nil && s.OnHighChange == nil && s.Axis != base.Vertical && !s.Inverted && s.Style.Background == 0
}

// system is the slider as the platform's own.
func (s Slider) system(_ *core.Scope) core.Node {
	label, labelFunc := textPair(s.Label, s.LabelFunc)
	out := core.SystemSlider{
		Ref: s.ThumbRef, LabelledBy: s.LabelledBy, Invalid: s.Invalid,
		Value: s.Value, OnChange: s.OnChange,
		MinFunc:   func() float64 { lo, _ := s.bounds(); return lo },
		MaxFunc:   func() float64 { _, hi := s.bounds(); return hi },
		StepFunc:  s.step,
		ValueText: s.ValueText,
		Disabled:  s.Disabled,
		Label:     label, LabelFunc: labelFunc,
		TestID: s.TestID,
		Style:  systemLayout(mergeStyle(core.Style{MinWidth: core.Pt(80)}, s.Style)),
	}
	if invalid := s.Invalid; invalid != nil {
		out.Tint = func() core.Color {
			if invalid() {
				return core.ColorDanger
			}
			return core.ColorAccent
		}
	}
	return out
}

// system is the touch-form number input with UIKit's stepper beside its field.
func (n NumberInput) system(cx *core.Scope) core.Node {
	in := n.baseInput(cx)
	in.TestID = ""
	in.OnFocusIn, in.OnFocusOut = nil, nil
	in = n.look(cx, in)
	in.ControlsStyle = core.Style{Display: core.DisplayNone}
	handle := in.Scrub != nil
	fieldMin := core.Points(34)
	if handle {
		fieldMin += ButtonHeight - 6
	}
	in.Style.Width = core.Length{}
	in.Style.FlexGrow = 1
	in.Style.FlexShrink = core.Shrink(1)
	in.Style.MinWidth = core.Pt(fieldMin)
	in.Style.Margin = core.Edges{}

	const stepperGap core.Points = 8
	const stepperWidth core.Points = 94
	stepperID := ""
	if n.TestID != "" {
		stepperID = n.TestID + "-stepper"
	}
	lo, hi := n.Min, n.Max
	if !(hi > lo) {
		lo, hi = -1e9, 1e9
	}
	// Leave Label on the field itself so label: selectors stay unambiguous; UIStepper's minus and plus keep UIKit's own accessibility labels.
	stepper := core.SystemStepper{
		Value:    n.Value,
		OnChange: n.OnChange,
		Min:      lo,
		Max:      hi,
		Step:     n.step(),
		Disabled: n.Disabled,
		Invalid:  n.Invalid,
		TestID:   stepperID,
		Style:    core.Style{FlexShrink: core.NoShrink},
	}
	if invalid := n.Invalid; invalid != nil {
		stepper.Tint = func() core.Color {
			if invalid() {
				return core.ColorDanger
			}
			return core.ColorAccent
		}
	}
	rowStyle := mergeStyle(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: stepperGap, Width: core.Pt(160)}, systemLayout(n.Style))
	rowStyle.MinWidth = core.Pt(fieldMin + stepperGap + stepperWidth)
	return core.View{TestID: n.TestID, Style: rowStyle, Disabled: n.Disabled, Invalid: n.Invalid, OnFocusIn: n.OnFocusIn, OnFocusOut: n.OnFocusOut,
		Children: []core.Node{in, stepper}}
}

func systemHourCycle(c base.HourCycle) string {
	switch c {
	case base.HourCycle12:
		return "12"
	case base.HourCycle23:
		return "24"
	}
	return ""
}

// fitsSystem reports whether the system's date picker can show d.
func (d DatePicker) fitsSystem() bool {
	return !d.Range && d.TimePrecision != base.TimeSecond && len(d.Presets) == 0 && d.NumberOfMonths <= 1 &&
		d.FirstDayOfWeek == 0 && d.DisabledMatcher == nil && d.DateFormat == "" && !d.Cleanable &&
		d.Open == nil && d.OnOpenChange == nil && d.Style.Background == 0
}

// system is the date picker as the platform's own.
func (d DatePicker) system(cx *core.Scope) core.Node {
	own := core.NewSignal(cx, d.DefaultValue)
	today := time.Now().UTC()
	fallbackDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if !d.DefaultMonth.IsZero() {
		fallbackDay = time.Date(d.DefaultMonth.Year(), d.DefaultMonth.Month(), d.DefaultMonth.Day(), 0, 0, 0, 0, time.UTC)
	}
	fallback := base.NewDate(fallbackDay.Year(), fallbackDay.Month(), fallbackDay.Day(), d.DefaultTime)
	mode := core.SystemDatePickerDate
	if d.TimePrecision == base.TimeMinute {
		mode = core.SystemDatePickerDateAndTime
	}
	label, labelFunc := textBinding(d.Label, d.LabelFunc, d.Placeholder, d.PlaceholderFunc)
	style := systemLayout(d.Style)
	if style.AlignSelf == 0 {
		style.AlignSelf = core.AlignStart
	}
	return core.SystemDatePicker{
		Mode:      mode,
		HourCycle: systemHourCycle(d.HourCycle),
		Disabled:  d.Disabled,
		Label:     label, LabelFunc: labelFunc,
		TestID: d.TestID,
		Style:  style,
		Value: func() time.Time {
			var v base.DateValue
			if d.Value != nil {
				v = d.Value()
			} else {
				v = own.Get()
			}
			if !v.IsSet() {
				return fallback
			}
			return v.Start
		},
		OnChange: func(t time.Time) {
			u := t.UTC()
			tod := d.DefaultTime
			if d.TimePrecision == base.TimeMinute {
				tod = base.TimeOfDay{Hour: u.Hour(), Minute: u.Minute()}
			}
			next := base.DateValue{Start: base.NewDate(u.Year(), u.Month(), u.Day(), tod)}
			if d.Value == nil {
				own.Set(next)
			}
			if d.OnChange != nil {
				d.OnChange(next)
			}
		},
	}
}

// fitsSystem reports whether the system's time picker can show t.
func (t TimeField) fitsSystem() bool {
	return t.Precision != base.TimeSecond && t.Style.Background == 0
}

// system is the time field as the platform's own time picker.
func (t TimeField) system(cx *core.Scope) core.Node {
	own := core.NewSignal(cx, t.DefaultValue)
	label, labelFunc := textPair(t.Label, t.LabelFunc)
	style := systemLayout(t.Style)
	if style.AlignSelf == 0 {
		style.AlignSelf = core.AlignStart
	}
	return core.SystemDatePicker{
		Mode:      core.SystemDatePickerTime,
		HourCycle: systemHourCycle(t.HourCycle),
		Disabled:  t.Disabled,
		Label:     label, LabelFunc: labelFunc,
		TestID: t.TestID,
		Style:  style,
		Value: func() time.Time {
			v := t.DefaultValue
			if t.Value != nil {
				v = t.Value()
			} else {
				v = own.Get()
			}
			return base.NewDate(2000, 1, 1, base.TimeOfDay{Hour: v.Hour, Minute: v.Minute})
		},
		OnChange: func(picked time.Time) {
			u := picked.UTC()
			next := base.TimeOfDay{Hour: u.Hour(), Minute: u.Minute()}
			if t.Value == nil {
				own.Set(next)
			}
			if t.OnChange != nil {
				t.OnChange(next)
			}
		},
	}
}
