package ui

import (
	"math"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestSwitchSlidesAcrossUnrelatedChanges finishes the knob's slide when
// what Checked reads changes during it without changing its value, as an
// app's revision does.
func TestSwitchSlidesAcrossUnrelatedChanges(t *testing.T) {
	headless(t)
	var app *nsgotest.App
	var tick *core.Signal[int]
	app, _ = start(t, desktopEnv, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		tick = core.NewSignal(cx, 0)
		return Switch{Label: "Keep awake", Checked: func() bool {
			tick.Get()
			return on.Get()
		}, OnChange: func(v bool) {
			on.Set(v)
			app.Post(func() { tick.Set(1) })
		}}
	})
	app.Press("role:switch Keep awake")
	const across = 15.2
	if x := app.Find("role:switch Keep awake").Children[0].Children[0].Animated.TranslateX; math.Abs(float64(x)-across) > 0.01 {
		t.Fatalf("knob at %v after its slide, want %v", x, across)
	}
}

// TestDisabledSwitchFades fades a disabled switch in ui's look as a disabled checkbox, on and off, in every size, for as long as Disabled says so.
func TestDisabledSwitchFades(t *testing.T) {
	headless(t)
	each(t, func(t *testing.T, e core.Environment) {
		for _, size := range []Size{SizeDefault, SizeSmall, SizeLarge} {
			for _, on := range []bool{false, true} {
				var disabled *core.Signal[bool]
				app, _ := start(t, e, func(cx *core.Scope) core.Node {
					disabled = core.NewSignal(cx, false)
					checked := func() bool { return on }
					return core.HStack(core.Style{Gap: 12},
						Switch{TestID: "switch", Label: "Sync", Size: size, Checked: checked, Disabled: disabled.Get},
						Checkbox{TestID: "check", Text: "Sync", Checked: checked, Disabled: disabled.Get})
				})
				track := func() *nsgotest.View { return app.Find("switch").Children[0] }
				enabled := track().Style
				if enabled.Opacity != 1 {
					t.Fatalf("size %v, on %v: an enabled track's opacity is %v, want 1", size, on, enabled.Opacity)
				}
				app.Post(func() { disabled.Set(true) })
				app.Settle()
				if got, want := track().Style.Opacity, app.Find("check").Children[0].Style.Opacity; got != want || got >= 1 {
					t.Fatalf("size %v, on %v: a disabled track's opacity is %v, want the checkbox's %v", size, on, got, want)
				}
				app.Post(func() { disabled.Set(false) })
				app.Settle()
				if got := track().Style; !reflect.DeepEqual(got, enabled) {
					t.Fatalf("size %v, on %v: enabled again, the track is %+v, want %+v", size, on, got, enabled)
				}
			}
		}
	})
}

func TestSystemSwitchIsThePlatformsOnApple(t *testing.T) {
	headless(t)
	for _, tc := range []struct {
		os     core.OS
		native bool
	}{{core.OSMacOS, true}, {core.OSIOS, true}, {core.OSAndroid, true}, {core.OSWindows, false}} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			on := core.NewSignal(cx, true)
			SetAdapt(cx, Adapt{System: SystemOn})
			return Switch{Checked: on.Get, OnChange: on.Set, Label: "Wi-Fi"}
		}, nsgotest.Environment(core.Environment{OS: tc.os}))
		v := app.FindMounted("label:Wi-Fi")
		if native := v.Component != ""; native != tc.native {
			t.Fatalf("%v: component %q, want native %v", tc.os, v.Component, tc.native)
		}
	}
}

// Headless, Press flips the system switch and calls OnChange, as a press on the platform's does, so one test passes headless and on a target.
func TestPressFlipsTheSystemSwitch(t *testing.T) {
	headless(t)
	for _, os := range []core.OS{core.OSMacOS, core.OSIOS} {
		var on *core.Signal[bool]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			on = core.NewSignal(cx, false)
			SetAdapt(cx, Adapt{System: SystemOn})
			return Switch{Checked: on.Get, OnChange: on.Set, Label: "Wi-Fi", TestID: "sw"}
		}, nsgotest.Environment(core.Environment{OS: os}))
		app.Press("id:sw")
		if !on.Get() {
			t.Fatalf("%v: a press left the system switch off", os)
		}
	}
}
