package core

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SystemSegment is a choice of a SystemSegmented: its Label, or its Icon alone, as the system's control shows one of them.
type SystemSegment struct {
	Label    string
	Icon     *SVG
	Disabled bool
}

// SystemSegmented is the platform's own segmented control: a UISegmentedControl on iOS and an NSSegmentedControl on macOS, native components the backends register; ui.Tabs shows it there under ui.Adapt.System. Elsewhere it shows nothing, and SystemSegmentedAvailable says whether it shows. It shows the user's choice at once, as the system's does.
type SystemSegmented struct {
	Ref *Ref
	// Segments are the choices, tracked.
	Segments func() []SystemSegment
	// Selected is the chosen one's index, none when negative.
	Selected func() int
	// OnChange receives the index the user chose. When Selected stays another, the control goes back to it.
	OnChange func(index int)
	Disabled func() bool
	// Label is what assistive technology reads for the control.
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemSegmentedAvailable reports whether the platform has a SystemSegmented: macOS, or iOS (not a watch or a TV).
func SystemSegmentedAvailable(cx *Scope) bool { return systemControlsOn(cx) }

// Render implements Node.
func (s SystemSegmented) Render(cx *Scope) Node { return systemOrNothing(cx, s.TestID, s.native) }

func (s SystemSegmented) native(cx *Scope) Node {
	env := cx.Env()
	return Native{Component: driver.SegmentedComponent, Style: s.Style, Label: s.Label, LabelFunc: s.LabelFunc, TestID: s.TestID, Ref: s.Ref, role: RoleTabList, control: true, chosen: "selectedIndex",
		PropsFunc: func() map[string]any {
			var items []driver.SegmentItem
			if s.Segments != nil {
				for _, seg := range s.Segments() {
					items = append(items, driver.SegmentItem{Title: seg.Label, Icon: driver.MenuIcon{SVG: seg.Icon}, Disabled: seg.Disabled})
				}
			}
			selected := -1
			if s.Selected != nil {
				selected = s.Selected()
			}
			return map[string]any{"items": items, "selectedIndex": selected, "disabled": s.Disabled != nil && s.Disabled(), "fontScale": env.FontScale()}
		},
		OnEvent: func(name string, data any) {
			if i, ok := data.(int); ok && name == "change" && s.OnChange != nil {
				s.OnChange(i)
			}
		}}
}

// SystemSpinner is the platform's own mark of work of unknown length: a UIActivityIndicatorView on iOS, a native component the backend registers; ui.Spinner shows it there under ui.Adapt.System. Elsewhere it shows nothing, and SystemSpinnerAvailable says whether it shows. Its size is the system's.
type SystemSpinner struct {
	Large bool
	// Tint colors it, the system's gray when nil.
	Tint      func() Color
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemSpinnerAvailable reports whether the platform has a SystemSpinner: iOS, not a watch or a TV.
func SystemSpinnerAvailable(cx *Scope) bool { return iosControlsOn(cx) }

// Render implements Node.
func (s SystemSpinner) Render(cx *Scope) Node { return iosOrNothing(cx, s.TestID, s.native) }

func (s SystemSpinner) native(cx *Scope) Node {
	return Native{Component: driver.SpinnerComponent, Style: s.Style, Label: s.Label, LabelFunc: s.LabelFunc, TestID: s.TestID, role: RoleProgressBar, control: true,
		PropsFunc: func() map[string]any {
			props := map[string]any{}
			if s.Large {
				props["size"] = "large"
			}
			if s.Tint != nil {
				props["tint"] = cx.ResolveColor(s.Tint())
			}
			return props
		}}
}

// SystemProgress is the platform's own bar of how far a task is: a UIProgressView on iOS and an NSProgressIndicator on macOS, native components the backends register; ui.Progress and ui.Meter show it there under ui.Adapt.System. Elsewhere it shows nothing, and SystemProgressAvailable says whether it shows.
type SystemProgress struct {
	// Value is from 0 to 1.
	Value func() float64
	// Tint colors what is filled, the accent when nil.
	Tint      func() Color
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemProgressAvailable reports whether the platform has a SystemProgress: macOS, or iOS (not a watch or a TV).
func SystemProgressAvailable(cx *Scope) bool { return systemControlsOn(cx) }

// Render implements Node.
func (p SystemProgress) Render(cx *Scope) Node { return systemOrNothing(cx, p.TestID, p.native) }

func (p SystemProgress) native(cx *Scope) Node {
	return Native{Component: driver.ProgressComponent, Style: p.Style, Label: p.Label, LabelFunc: p.LabelFunc, TestID: p.TestID, role: RoleProgressBar, control: true,
		PropsFunc: func() map[string]any {
			value, tint := 0.0, ColorAccent
			if p.Value != nil {
				value = min(max(p.Value(), 0), 1)
			}
			if p.Tint != nil {
				tint = p.Tint()
			}
			return map[string]any{"value": value, "tint": cx.ResolveColor(tint)}
		}}
}

// SystemSlider is the platform's own slider: a UISlider on iOS, a native component the backend registers; ui.Slider shows it there under ui.Adapt.System. Elsewhere it shows nothing, and SystemSliderAvailable says whether it shows. It shows the user's choice at once, as the system's does, and its height is the system's where the style leaves it open.
type SystemSlider struct {
	Ref        *Ref
	LabelledBy []*Ref
	Invalid    func() bool
	Value      func() float64
	// OnChange receives the value the user chose. When Value stays another, the slider goes back to it.
	OnChange func(value float64)
	// Min and Max are the range, 0 to 1 when Max is not above Min and neither MinFunc nor MaxFunc is set.
	Min, Max         float64
	MinFunc, MaxFunc func() float64
	// Step snaps chosen values to steps from Min when positive; 0 leaves the slider continuous.
	Step     float64
	StepFunc func() float64
	// ValueText is what assistive technology reads as the value; the system's own when nil.
	ValueText func(value float64) string
	// Tint colors the filled track, the accent when nil.
	Tint      func() Color
	Disabled  func() bool
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemSliderAvailable reports whether the platform has a SystemSlider: iOS, not a watch or a TV.
func SystemSliderAvailable(cx *Scope) bool { return systemControlsOn(cx) }

// Render implements Node.
func (s SystemSlider) Render(cx *Scope) Node { return systemOrNothing(cx, s.TestID, s.native) }

func (s SystemSlider) bounds() (lo, hi float64) {
	lo, hi = s.Min, s.Max
	if s.MinFunc == nil && s.MaxFunc == nil && !(hi > lo) {
		lo, hi = 0, 1
	}
	if s.MinFunc != nil {
		lo = s.MinFunc()
	}
	if s.MaxFunc != nil {
		hi = s.MaxFunc()
	}
	if math.IsNaN(lo) || math.IsInf(lo, 0) {
		lo = 0
	}
	if math.IsNaN(hi) || math.IsInf(hi, 0) || hi < lo {
		hi = lo
	}
	return lo, hi
}

func (s SystemSlider) step() float64 {
	st := s.Step
	if s.StepFunc != nil {
		st = s.StepFunc()
	}
	if !(st > 0) || math.IsNaN(st) || math.IsInf(st, 0) {
		return 0
	}
	return st
}

func (s SystemSlider) native(cx *Scope) Node {
	return Native{Component: driver.SliderComponent, Style: s.Style, Label: s.Label, LabelFunc: s.LabelFunc, TestID: s.TestID,
		Ref: s.Ref, LabelledBy: s.LabelledBy, Invalid: s.Invalid, role: RoleAdjustable, control: true, chosen: "value",
		PropsFunc: func() map[string]any {
			lo, hi := s.bounds()
			st := s.step()
			val := lo
			if s.Value != nil {
				v := s.Value()
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					val = v
				}
			}
			val = min(max(val, lo), hi)
			tint := ColorAccent
			if s.Tint != nil {
				tint = s.Tint()
			}
			props := map[string]any{
				"value":    val,
				"min":      lo,
				"max":      hi,
				"step":     st,
				"tint":     cx.ResolveColor(tint),
				"disabled": s.Disabled != nil && s.Disabled(),
			}
			if s.ValueText != nil {
				props["valueText"] = s.ValueText(val)
			}
			return props
		},
		OnEvent: func(name string, data any) {
			if name != "change" || s.OnChange == nil || (s.Disabled != nil && Untracked(cx, s.Disabled)) {
				return
			}
			v, ok := data.(float64)
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
				return
			}
			var lo, hi, st float64
			cx.Untrack(func() {
				lo, hi = s.bounds()
				st = s.step()
			})
			s.OnChange(snapToStep(v, lo, hi, st))
		}}
}

// SystemStepper is the platform's own stepper: a UIStepper on iOS, a native component the backend registers; ui.NumberInput shows it there in its touch form under ui.Adapt.System. Elsewhere it shows nothing, and SystemStepperAvailable says whether it shows. It shows the user's choice at once, as the system's does, and its size is the system's where the style leaves it open.
type SystemStepper struct {
	Ref        *Ref
	LabelledBy []*Ref
	Invalid    func() bool
	Value      func() float64
	// OnChange receives the value the user chose. When Value stays another, the stepper goes back to it.
	OnChange func(value float64)
	// Min and Max bound the value, 0 to 100 when Max is not above Min and neither MinFunc nor MaxFunc is set.
	Min, Max         float64
	MinFunc, MaxFunc func() float64
	// Step is how far each press moves Value, 1 when not positive.
	Step     float64
	StepFunc func() float64
	// Wraps loops past Max back to Min and past Min back to Max.
	Wraps bool
	// Tint colors the stepper, the accent when nil.
	Tint      func() Color
	Disabled  func() bool
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemStepperAvailable reports whether the platform has a SystemStepper: iOS, not a watch or a TV.
func SystemStepperAvailable(cx *Scope) bool { return systemControlsOn(cx) }

// Render implements Node.
func (s SystemStepper) Render(cx *Scope) Node { return systemOrNothing(cx, s.TestID, s.native) }

func (s SystemStepper) bounds() (lo, hi float64) {
	lo, hi = s.Min, s.Max
	if s.MinFunc == nil && s.MaxFunc == nil && !(hi > lo) {
		lo, hi = 0, 100
	}
	if s.MinFunc != nil {
		lo = s.MinFunc()
	}
	if s.MaxFunc != nil {
		hi = s.MaxFunc()
	}
	if math.IsNaN(lo) || math.IsInf(lo, 0) {
		lo = 0
	}
	if math.IsNaN(hi) || math.IsInf(hi, 0) || hi < lo {
		hi = lo
	}
	return lo, hi
}

func (s SystemStepper) step() float64 {
	st := s.Step
	if s.StepFunc != nil {
		st = s.StepFunc()
	}
	if !(st > 0) || math.IsNaN(st) || math.IsInf(st, 0) {
		return 1
	}
	return st
}

func (s SystemStepper) native(cx *Scope) Node {
	return Native{Component: driver.StepperComponent, Style: s.Style, Label: s.Label, LabelFunc: s.LabelFunc, TestID: s.TestID,
		Ref: s.Ref, LabelledBy: s.LabelledBy, Invalid: s.Invalid, role: RoleSpinButton, control: true, chosen: "value",
		PropsFunc: func() map[string]any {
			lo, hi := s.bounds()
			st := s.step()
			val := lo
			if s.Value != nil {
				v := s.Value()
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					val = v
				}
			}
			val = min(max(val, lo), hi)
			tint := ColorAccent
			if s.Tint != nil {
				tint = s.Tint()
			}
			return map[string]any{
				"value":    val,
				"min":      lo,
				"max":      hi,
				"step":     st,
				"wraps":    s.Wraps,
				"tint":     cx.ResolveColor(tint),
				"disabled": s.Disabled != nil && s.Disabled(),
			}
		},
		OnEvent: func(name string, data any) {
			if name != "change" || s.OnChange == nil || (s.Disabled != nil && Untracked(cx, s.Disabled)) {
				return
			}
			v, ok := data.(float64)
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
				return
			}
			var lo, hi float64
			cx.Untrack(func() { lo, hi = s.bounds() })
			s.OnChange(min(max(v, lo), hi))
		}}
}

// SystemDatePickerMode is what a SystemDatePicker picks.
type SystemDatePickerMode uint8

const (
	// SystemDatePickerDate picks a calendar day. It is the default.
	SystemDatePickerDate SystemDatePickerMode = iota
	// SystemDatePickerTime picks a time of day, hours and minutes.
	SystemDatePickerTime
	// SystemDatePickerDateAndTime picks a calendar day and its time of day.
	SystemDatePickerDateAndTime
)

// SystemDatePickerVariant is how a SystemDatePicker shows itself.
type SystemDatePickerVariant uint8

const (
	// SystemDatePickerCompact shows a button that opens UIKit's calendar or time popover. It is the default.
	SystemDatePickerCompact SystemDatePickerVariant = iota
	// SystemDatePickerInline shows the calendar or time picker in place.
	SystemDatePickerInline
	// SystemDatePickerWheels shows UIKit's spinning wheels.
	SystemDatePickerWheels
)

// SystemDatePicker is the platform's own date or time picker: a UIDatePicker on iOS, a native component the backend registers; ui.DatePicker and ui.TimeField show it there under ui.Adapt.System. Elsewhere it shows nothing, and SystemDatePickerAvailable says whether it shows. It shows the user's choice at once, as the system's does, and its size is the system's where the style leaves it open.
type SystemDatePicker struct {
	Ref        *Ref
	LabelledBy []*Ref
	Invalid    func() bool
	// Value is the shown date and time, whose Location is preserved when OnChange reports a choice (UTC when zero).
	Value func() time.Time
	// OnChange receives the time the user chose. When Value stays another, the picker goes back to it.
	OnChange func(value time.Time)
	Mode     SystemDatePickerMode
	Variant  SystemDatePickerVariant
	// Min and Max bound the selectable dates when non-zero; MinFunc and MaxFunc take precedence.
	Min, Max         time.Time
	MinFunc, MaxFunc func() time.Time
	// HourCycle forces "12" or "24" hour clocks, or "" for the user's locale.
	HourCycle string
	// Tint colors the selection highlight and accent, the accent when nil.
	Tint      func() Color
	Disabled  func() bool
	Label     string
	LabelFunc func() string
	Style     Style
	TestID    string
}

// SystemDatePickerAvailable reports whether the platform has a SystemDatePicker: iOS, not a watch or a TV.
func SystemDatePickerAvailable(cx *Scope) bool { return systemControlsOn(cx) }

// Render implements Node.
func (d SystemDatePicker) Render(cx *Scope) Node { return systemOrNothing(cx, d.TestID, d.native) }

var (
	systemDatePickerModes    = [...]string{SystemDatePickerDate: "date", SystemDatePickerTime: "time", SystemDatePickerDateAndTime: "dateAndTime"}
	systemDatePickerVariants = [...]string{SystemDatePickerCompact: "compact", SystemDatePickerInline: "inline", SystemDatePickerWheels: "wheels"}
)

func (d SystemDatePicker) native(cx *Scope) Node {
	env := cx.Env()
	fallback := time.Now().UTC().Truncate(time.Minute)
	loc := time.UTC
	return Native{Component: driver.DatePickerComponent, Style: d.Style, Label: d.Label, LabelFunc: d.LabelFunc, TestID: d.TestID,
		Ref: d.Ref, LabelledBy: d.LabelledBy, Invalid: d.Invalid, role: RoleCombobox, control: true, chosen: "value",
		PropsFunc: func() map[string]any {
			v := fallback
			if d.Value != nil {
				if got := d.Value(); !got.IsZero() {
					v = got
				}
			}
			if l := v.Location(); l != nil {
				loc = l
			} else {
				loc = time.UTC
			}
			_, tzOffset := v.Zone()
			tint := ColorAccent
			if d.Tint != nil {
				tint = d.Tint()
			}
			props := map[string]any{
				"value":     float64(v.Unix()),
				"mode":      systemDatePickerModes[min(d.Mode, SystemDatePickerDateAndTime)],
				"style":     systemDatePickerVariants[min(d.Variant, SystemDatePickerWheels)],
				"tzOffset":  tzOffset,
				"tint":      cx.ResolveColor(tint),
				"disabled":  d.Disabled != nil && d.Disabled(),
				"fontScale": env.FontScale(),
			}
			if d.HourCycle == "12" || d.HourCycle == "24" {
				props["hourCycle"] = d.HourCycle
			}
			lo := d.Min
			if d.MinFunc != nil {
				lo = d.MinFunc()
			}
			if !lo.IsZero() {
				props["min"] = float64(lo.Unix())
			}
			hi := d.Max
			if d.MaxFunc != nil {
				hi = d.MaxFunc()
			}
			if !hi.IsZero() {
				props["max"] = float64(hi.Unix())
			}
			return props
		},
		OnEvent: func(name string, data any) {
			if name != "change" || d.OnChange == nil || (d.Disabled != nil && Untracked(cx, d.Disabled)) {
				return
			}
			sec, ok := data.(float64)
			if !ok || math.IsNaN(sec) || math.IsInf(sec, 0) {
				return
			}
			d.OnChange(time.Unix(int64(math.Round(sec)), 0).In(loc))
		}}
}

// snapToStep snaps v to the nearest step from lo and clamps to [lo, hi].
func snapToStep(v, lo, hi, step float64) float64 {
	if hi < lo {
		hi = lo
	}
	if step > 0 && !math.IsNaN(step) && !math.IsInf(step, 0) && hi > lo {
		digits := max(stepDecimals(step), stepDecimals(lo))
		snapped := lo + math.Round((v-lo)/step)*step
		if digits <= 12 {
			scale := math.Pow(10, float64(digits))
			if r := math.Round(snapped*scale) / scale; !math.IsNaN(r) && !math.IsInf(r, 0) {
				snapped = r
			}
		}
		v = snapped
	}
	return min(max(v, lo), hi)
}

func stepDecimals(v float64) int {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
