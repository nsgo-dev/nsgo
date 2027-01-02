package core_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSystemSliderFollowsTheApp(t *testing.T) {
	var val, maxSig, stepSig *core.Signal[float64]
	var off *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		val = core.NewSignal(cx, 25.0)
		maxSig = core.NewSignal(cx, 100.0)
		stepSig = core.NewSignal(cx, 5.0)
		off = core.NewSignal(cx, false)
		return core.SystemSlider{
			TestID:    "slider",
			Label:     "Volume",
			Value:     val.Get,
			OnChange:  val.Set,
			Min:       0,
			MaxFunc:   maxSig.Get,
			StepFunc:  stepSig.Get,
			Disabled:  off.Get,
			ValueText: func(v float64) string { return "level" },
		}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSIOS, Idiom: driver.IdiomPhone}))

	v := app.FindMounted("id:slider")
	if v.Component != driver.SliderComponent || v.NativeProps["value"] != 25.0 || v.NativeProps["min"] != 0.0 ||
		v.NativeProps["max"] != 100.0 || v.NativeProps["step"] != 5.0 || v.NativeProps["valueText"] != "level" ||
		v.Props.Label != "Volume" || v.Props.Role != core.RoleAdjustable {
		t.Fatalf("slider props = %v, viewProps = %+v", v.NativeProps, v.Props)
	}
	// Snaps to step from Min.
	app.Emit("id:slider", "change", 37.4)
	if val.GetUntracked() != 35.0 || app.FindMounted("id:slider").NativeProps["value"] != 35.0 {
		t.Fatalf("value = %v, prop = %v; want 35", val.GetUntracked(), app.FindMounted("id:slider").NativeProps["value"])
	}
	// Disabled ignores changes.
	app.Post(func() { off.Set(true) })
	app.Settle()
	app.Emit("id:slider", "change", 80.0)
	if val.GetUntracked() != 35.0 || app.FindMounted("id:slider").NativeProps["value"] != 35.0 {
		t.Fatalf("disabled slider changed to %v (prop %v)", val.GetUntracked(), app.FindMounted("id:slider").NativeProps["value"])
	}
}

func TestSystemStepperFollowsTheApp(t *testing.T) {
	var val *core.Signal[float64]
	var off *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		val = core.NewSignal(cx, 2.0)
		off = core.NewSignal(cx, false)
		return core.SystemStepper{
			TestID:   "stepper",
			Label:    "Copies",
			Value:    val.Get,
			OnChange: val.Set,
			Min:      1,
			Max:      5,
			Step:     1,
			Wraps:    true,
			Disabled: off.Get,
		}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSIOS, Idiom: driver.IdiomPhone}))

	v := app.FindMounted("id:stepper")
	if v.Component != driver.StepperComponent || v.NativeProps["value"] != 2.0 || v.NativeProps["min"] != 1.0 ||
		v.NativeProps["max"] != 5.0 || v.NativeProps["step"] != 1.0 || v.NativeProps["wraps"] != true ||
		v.Props.Label != "Copies" || v.Props.Role != core.RoleSpinButton {
		t.Fatalf("stepper props = %v, viewProps = %+v", v.NativeProps, v.Props)
	}
	app.Emit("id:stepper", "change", 3.0)
	if val.GetUntracked() != 3.0 || app.FindMounted("id:stepper").NativeProps["value"] != 3.0 {
		t.Fatalf("value = %v, prop = %v; want 3", val.GetUntracked(), app.FindMounted("id:stepper").NativeProps["value"])
	}
	// Out-of-range emission clamps to [Min, Max].
	app.Emit("id:stepper", "change", 99.0)
	if val.GetUntracked() != 5.0 {
		t.Fatalf("clamped value = %v, want 5", val.GetUntracked())
	}
	app.Post(func() { off.Set(true) })
	app.Settle()
	app.Emit("id:stepper", "change", 1.0)
	if val.GetUntracked() != 5.0 {
		t.Fatalf("disabled stepper changed to %v", val.GetUntracked())
	}
}

func TestSystemDatePickerFollowsTheApp(t *testing.T) {
	tz := time.FixedZone("UTC+8", 8*3600)
	initial := time.Date(2026, 6, 15, 9, 30, 0, 0, tz)
	minDate := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
	maxDate := time.Date(2026, 12, 31, 23, 59, 0, 0, tz)
	var val *core.Signal[time.Time]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		val = core.NewSignal(cx, initial)
		return core.SystemDatePicker{
			TestID:    "date",
			Label:     "Start",
			Mode:      core.SystemDatePickerDateAndTime,
			Variant:   core.SystemDatePickerCompact,
			HourCycle: "24",
			Min:       minDate,
			Max:       maxDate,
			Value:     val.Get,
			OnChange:  val.Set,
		}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSIOS, Idiom: driver.IdiomPhone}))

	v := app.FindMounted("id:date")
	if v.Component != driver.DatePickerComponent || v.NativeProps["mode"] != "dateAndTime" ||
		v.NativeProps["style"] != "compact" || v.NativeProps["hourCycle"] != "24" ||
		v.NativeProps["tzOffset"] != 8*3600 || v.NativeProps["value"] != float64(initial.Unix()) ||
		v.NativeProps["min"] != float64(minDate.Unix()) || v.NativeProps["max"] != float64(maxDate.Unix()) ||
		v.Props.Label != "Start" {
		t.Fatalf("date picker props = %v, viewProps = %+v", v.NativeProps, v.Props)
	}
	next := time.Date(2026, 7, 20, 14, 45, 0, 0, tz)
	app.Emit("id:date", "change", float64(next.Unix()))
	got := val.GetUntracked()
	if !got.Equal(next) || got.Location() != tz {
		t.Fatalf("picked = %v (%v), want %v (%v)", got, got.Location(), next, tz)
	}
}

func TestSystemSliderStepperDatePickerGoBackToTheApp(t *testing.T) {
	fixed := time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC)
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.Group{
			core.SystemSlider{TestID: "slider", Value: func() float64 { return 0.25 }, OnChange: func(float64) {}},
			core.SystemStepper{TestID: "stepper", Value: func() float64 { return 10 }, OnChange: func(float64) {}},
			core.SystemDatePicker{TestID: "date", Value: func() time.Time { return fixed }, OnChange: func(time.Time) {}},
		}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSIOS, Idiom: driver.IdiomPhone}))

	app.Emit("id:slider", "change", 0.9)
	if got := app.FindMounted("id:slider").NativeProps["value"]; got != 0.25 {
		t.Fatalf("refused slider shows %v, want 0.25", got)
	}
	app.Emit("id:stepper", "change", 40.0)
	if got := app.FindMounted("id:stepper").NativeProps["value"]; got != 10.0 {
		t.Fatalf("refused stepper shows %v, want 10", got)
	}
	other := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	app.Emit("id:date", "change", float64(other.Unix()))
	if got := app.FindMounted("id:date").NativeProps["value"]; got != float64(fixed.Unix()) {
		t.Fatalf("refused date picker shows %v, want %v", got, float64(fixed.Unix()))
	}
}

func TestSystemSliderStepperDatePickerUnavailableElsewhere(t *testing.T) {
	for _, env := range []driver.Environment{
		{OS: driver.OSAndroid, Idiom: driver.IdiomPhone},
		{OS: driver.OSWindows, Idiom: driver.IdiomDesktop},
		{OS: driver.OSIOS, Idiom: driver.IdiomWatch},
		{OS: driver.OSIOS, Idiom: driver.IdiomTV},
		{OS: driver.OSIOS, Idiom: driver.IdiomPhone, Simulated: true},
	} {
		var sAvail, stAvail, dAvail bool
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			sAvail = core.SystemSliderAvailable(cx)
			stAvail = core.SystemStepperAvailable(cx)
			dAvail = core.SystemDatePickerAvailable(cx)
			return core.Group{
				core.SystemSlider{TestID: "slider"},
				core.SystemStepper{TestID: "stepper"},
				core.SystemDatePicker{TestID: "date"},
			}
		}, nsgotest.Environment(env))
		if sAvail || stAvail || dAvail {
			t.Errorf("%+v: available slider=%v stepper=%v date=%v, want all false", env, sAvail, stAvail, dAvail)
		}
		for _, id := range []string{"slider", "stepper", "date"} {
			if got := app.FindMounted("id:" + id).Component; got != "" {
				t.Errorf("%+v: %s mounted component %q, want none", env, id, got)
			}
		}
	}
}
