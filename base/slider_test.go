package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var sliderDesktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// slider is a 200-point Slider whose thumb is "thumb".
func slider(s base.Slider) base.Slider {
	s.TestID, s.ThumbTestID, s.Label = "slider", "thumb", "Volume"
	s.Style = core.Style{Width: core.Pt(200), Height: core.Pt(20)}
	s.TrackStyle = core.Style{Height: core.Pt(20)}
	s.IndicatorStyle = core.Style{Height: core.Pct(100)}
	s.ThumbStyle = core.Style{Width: core.Pt(10), Height: core.Pt(10)}
	return s
}

// TestSliderPageKeys moves a thumb by a tenth of the range with the Page
// keys and Shift with an arrow, along the layout's direction.
func TestSliderPageKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		rtl  bool
		keys []string
		want float64
	}{
		{"page up", false, []string{"pageup"}, 60},
		{"page down", false, []string{"pagedown"}, 40},
		{"shift right", false, []string{"shift+right"}, 60},
		{"shift down", false, []string{"shift+down"}, 40},
		{"shift right to left", true, []string{"shift+right"}, 40},
		{"right", false, []string{"right"}, 51},
	} {
		t.Run(c.name, func(t *testing.T) {
			var value float64
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return slider(base.Slider{DefaultValue: base.SingleValue(50), OnChange: func(v base.SliderValue) { value = v.End }})
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, RTL: c.rtl}))
			app.Focus("id:thumb")
			for _, k := range c.keys {
				app.Key(k)
			}
			if value != c.want {
				t.Fatalf("%v gave %v, want %v", c.keys, value, c.want)
			}
		})
	}
}

// TestSliderDragFollowsTheValue shows the app's value during a drag, so
// a value it holds back or rewrites shows at once.
func TestSliderDragFollowsTheValue(t *testing.T) {
	var value *core.Signal[base.SliderValue]
	var asked, ended base.SliderValue
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, base.SingleValue(20))
		return slider(base.Slider{Value: value.Get, OnChangeEnd: func(v base.SliderValue) { ended = v },
			OnChange: func(v base.SliderValue) {
				asked = v
				// The app holds the value at 40.
				value.Set(base.SingleValue(min(v.End, 40)))
			}})
	}, sliderDesktop)
	// The thumb's left edge is its value's place, which its transform
	// centers it on.
	center := func() core.Points { return app.Find("id:thumb").Frame.Origin.X }
	finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
	finger.Move(core.Point{X: 25, Y: 5})
	if asked.End != 30 || center() != 60 {
		t.Fatalf("asked %v, thumb at %v; want 30 at 60", asked, center())
	}
	finger.Move(core.Point{X: 125, Y: 5})
	if asked.End != 80 || center() != 80 {
		t.Fatalf("asked %v, thumb at %v; want 80 asked and the thumb at the app's 40", asked, center())
	}
	app.Post(func() { value.Set(base.SingleValue(10)) })
	app.Settle()
	if center() != 20 {
		t.Fatalf("the thumb is at %v mid drag, want the app's new 10 at 20", center())
	}
	finger.Lift()
	if ended != base.SingleValue(80) {
		t.Fatalf("the drag ended at %v, want the value last asked for", ended)
	}
}

// TestSliderFractionalMaximumAndContinuousText checks that a shorter final
// interval ending at a fractional Max is reachable by drag, keyboard and
// accessibility actions, and that accessibility text matches endpoints,
// continuous values and interior decimal steps for single and range sliders.
func TestSliderFractionalMaximumAndContinuousText(t *testing.T) {
	t.Run("single fractional max", func(t *testing.T) {
		var value base.SliderValue
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return slider(base.Slider{
				DefaultValue: base.SingleValue(2),
				Min:          func() float64 { return 0 },
				Max:          func() float64 { return 2.4 },
				Step:         func() float64 { return 1 },
				OnChange:     func(v base.SliderValue) { value = v },
			})
		}, sliderDesktop)
		app.Focus("id:thumb")
		app.Key("right")
		if value != base.SingleValue(2.4) {
			t.Fatalf("Right from 2 gave %v, want 2.4", value)
		}
		if v := app.Find("id:thumb").Props.Value; v.Now != float32(2.4) || v.Text != "2.4" {
			t.Fatalf("a11y at max = %+v, want Now=2.4 Text=%q", v, "2.4")
		}
		app.Key("left")
		if value != base.SingleValue(2) {
			t.Fatalf("Left from 2.4 gave %v, want 2", value)
		}
		if v := app.Find("id:thumb").Props.Value; v.Now != 2 || v.Text != "2" {
			t.Fatalf("a11y after stepping back = %+v, want Now=2 Text=%q", v, "2")
		}
		// Drag to the end of the 200-point track.
		finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
		finger.Move(core.Point{X: 100, Y: 5})
		finger.Lift()
		if value != base.SingleValue(2.4) {
			t.Fatalf("drag to end gave %v, want 2.4", value)
		}
		if v := app.Find("id:thumb").Props.Value; v.Now != float32(2.4) || v.Text != "2.4" {
			t.Fatalf("a11y after drag to max = %+v, want Now=2.4 Text=%q", v, "2.4")
		}
	})

	t.Run("continuous value text", func(t *testing.T) {
		var value base.SliderValue
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return slider(base.Slider{
				DefaultValue: base.SingleValue(0),
				Min:          func() float64 { return 0 },
				Max:          func() float64 { return 1 },
				Step:         func() float64 { return 0 },
				OnChange:     func(v base.SliderValue) { value = v },
			})
		}, sliderDesktop)
		// 50 pt along a 200-point track is 0.25.
		finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
		finger.Move(core.Point{X: 55, Y: 5})
		finger.Lift()
		if value != base.SingleValue(0.25) {
			t.Fatalf("drag to quarter gave %v, want 0.25", value)
		}
		if v := app.Find("id:thumb").Props.Value; v.Now != 0.25 || v.Text != "0.25" {
			t.Fatalf("continuous a11y = %+v, want Now=0.25 Text=%q", v, "0.25")
		}
	})

	t.Run("decimal step rounding", func(t *testing.T) {
		var value base.SliderValue
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return slider(base.Slider{
				DefaultValue: base.SingleValue(0),
				Min:          func() float64 { return 0 },
				Max:          func() float64 { return 1 },
				Step:         func() float64 { return 0.1 },
				OnChange:     func(v base.SliderValue) { value = v },
			})
		}, sliderDesktop)
		app.Focus("id:thumb")
		app.Key("right")
		app.Key("right")
		app.Key("right")
		if value != base.SingleValue(0.3) {
			t.Fatalf("three 0.1 steps gave %v, want 0.3", value)
		}
		if v := app.Find("id:thumb").Props.Value; v.Now != float32(0.3) || v.Text != "0.3" {
			t.Fatalf("decimal step a11y = %+v, want Now=0.3 Text=%q", v, "0.3")
		}
	})

	t.Run("range slider fractional max and continuous", func(t *testing.T) {
		var ranged base.SliderValue
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			return slider(base.Slider{
				DefaultValue:     base.RangeValue(1, 2),
				Min:              func() float64 { return 0 },
				Max:              func() float64 { return 2.4 },
				Step:             func() float64 { return 1 },
				StartThumbTestID: "start",
				StartLabel:       "Minimum",
				OnChange:         func(v base.SliderValue) { ranged = v },
			})
		}, sliderDesktop)
		app.AccessibilityAction("id:thumb", core.ActionIncrement)
		if ranged != base.RangeValue(1, 2.4) {
			t.Fatalf("increment range end from 2 gave %v, want [1, 2.4]", ranged)
		}
		if hi, lo := app.Find("id:thumb").Props.Value, app.Find("id:start").Props.Value; hi.Now != float32(2.4) || hi.Text != "2.4" || lo.Max != float32(2.4) || lo.Text != "1" {
			t.Fatalf("range a11y at max = start %+v, end %+v", lo, hi)
		}
		app.AccessibilityAction("id:thumb", core.ActionDecrement)
		if ranged != base.RangeValue(1, 2) {
			t.Fatalf("decrement range end from 2.4 gave %v, want [1, 2]", ranged)
		}
		// Drag the end thumb to the end of the track.
		finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
		finger.Move(core.Point{X: 100, Y: 5})
		finger.Lift()
		if ranged != base.RangeValue(1, 2.4) {
			t.Fatalf("drag range end to max gave %v, want [1, 2.4]", ranged)
		}
		if hi := app.Find("id:thumb").Props.Value; hi.Now != float32(2.4) || hi.Text != "2.4" {
			t.Fatalf("range end a11y after drag = %+v, want Now=2.4 Text=%q", hi, "2.4")
		}

		// Continuous range slider reports fractional accessibility text on both thumbs.
		contApp := nsgotest.Start(t, func(*core.Scope) core.Node {
			return slider(base.Slider{
				DefaultValue:     base.RangeValue(0.25, 0.75),
				Min:              func() float64 { return 0 },
				Max:              func() float64 { return 1 },
				Step:             func() float64 { return 0 },
				StartThumbTestID: "start",
				StartLabel:       "Minimum",
			})
		}, sliderDesktop)
		if lo, hi := contApp.Find("id:start").Props.Value, contApp.Find("id:thumb").Props.Value; lo.Text != "0.25" || hi.Text != "0.75" {
			t.Fatalf("continuous range a11y = start %+v, end %+v; want 0.25 and 0.75", lo, hi)
		}
	})
}

// TestSliderThumbsReportTheAxis gives each thumb, a range's start too,
// the slider's axis as its orientation for screen readers.
func TestSliderThumbsReportTheAxis(t *testing.T) {
	for _, c := range []struct {
		axis base.Axis
		want core.AccessibilityOrientation
	}{
		{base.Horizontal, core.AccessibilityHorizontal},
		{base.Vertical, core.AccessibilityVertical},
	} {
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			s := slider(base.Slider{Axis: c.axis, DefaultValue: base.RangeValue(20, 60)})
			s.StartThumbTestID = "start"
			return s
		}, sliderDesktop)
		for _, id := range []string{"id:thumb", "id:start"} {
			if got := app.Find(id).Props.Orientation; got != c.want {
				t.Errorf("axis %v: %s reports %v, want %v", c.axis, id, got, c.want)
			}
		}
	}
}

func TestSliderDragCancelsEnclosingPressable(t *testing.T) {
	var value float64
	cardPresses := 0
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			TestID:  "card",
			Style:   core.Style{Width: core.Pt(240), Height: core.Pt(80), Padding: core.All(10)},
			OnPress: func(core.PressEvent) { cardPresses++ },
			Children: []core.Node{
				slider(base.Slider{
					DefaultValue: base.SingleValue(20),
					OnChange:     func(v base.SliderValue) { value = v.End },
				}),
			},
		}
	}, nsgotest.Size(260, 100), sliderDesktop)

	// Pressing or dragging the slider inside a pressable card must not fire card.OnPress on release.
	app.PressAt("id:slider", core.Point{X: 120, Y: 10})
	if cardPresses != 0 {
		t.Fatalf("tapping slider fired enclosing card OnPress %d times, want 0", cardPresses)
	}
	if value < 55 || value > 65 {
		t.Fatalf("slider value after tap = %v, want ~60", value)
	}
	app.DragAt("id:slider", core.Point{X: 120, Y: 10}, core.Point{X: 40})
	if cardPresses != 0 {
		t.Fatalf("dragging slider fired enclosing card OnPress %d times, want 0", cardPresses)
	}
	if value < 75 || value > 85 {
		t.Fatalf("slider value after drag = %v, want ~80", value)
	}
	// Tapping the card outside the slider still fires OnPress normally.
	app.PressAt("id:card", core.Point{X: 10, Y: 65})
	if cardPresses != 1 {
		t.Fatalf("tapping card outside slider fired OnPress %d times, want 1", cardPresses)
	}
}

func TestSliderDragDoesNotActivateEnclosingPan(t *testing.T) {
	var panPhases []core.GesturePhase
	var value float64
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			TestID:        "canvas",
			Style:         core.Style{Width: core.Pt(240), Height: core.Pt(120)},
			PanActivation: core.PanActivation{ActiveOffsetX: 2, ActiveOffsetY: 2},
			OnPan: func(e core.PanEvent) {
				panPhases = append(panPhases, e.Phase)
			},
			Children: []core.Node{
				base.Slider{
					TestID:         "slider",
					DefaultValue:   base.SingleValue(50),
					Style:          core.Style{Width: core.Pt(200), Height: core.Pt(24)},
					TrackStyle:     core.Style{Height: core.Pt(24)},
					IndicatorStyle: core.Style{Height: core.Pt(24)},
					OnChange:       func(v base.SliderValue) { value = v.End },
				},
			},
		}
	}, nsgotest.Size(240, 120))

	app.DragAt("id:slider", core.Point{X: 100, Y: 12}, core.Point{X: 40, Y: 0})
	if len(panPhases) != 0 {
		t.Fatalf("dragging slider activated enclosing OnPan: %v", panPhases)
	}
	if value < 65 || value > 75 {
		t.Fatalf("slider value after drag = %v, want ~70", value)
	}
	// Dragging the canvas outside the slider still pans normally.
	app.DragAt("id:canvas", core.Point{X: 20, Y: 80}, core.Point{X: 30, Y: 10})
	if len(panPhases) == 0 || panPhases[0] != core.GestureBegan {
		t.Fatalf("dragging canvas outside slider did not pan: %v", panPhases)
	}
}

// TestSliderHeldKeyEndsOnce reports one change for a key held through its repeats, ended as it comes up, as the thumb loses the focus or as the slider is disabled.
func TestSliderHeldKeyEndsOnce(t *testing.T) {
	var changes int
	var ended []float64
	var disabled *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			slider(base.Slider{DefaultValue: base.SingleValue(20), Disabled: disabled.Get,
				OnChange:    func(base.SliderValue) { changes++ },
				OnChangeEnd: func(v base.SliderValue) { ended = append(ended, v.End) }}),
			base.Button{Label: "Other", TestID: "other", Style: core.Style{Height: core.Pt(20)}},
		}}
	}, sliderDesktop)
	expect := func(what string, wantChanges int, want ...float64) {
		t.Helper()
		if changes != wantChanges || !slices.Equal(ended, want) {
			t.Fatalf("%s: %d changes, ends %v; want %d, %v", what, changes, ended, wantChanges, want)
		}
		changes, ended = 0, nil
	}
	app.Focus("id:thumb")
	for range 10 {
		app.KeyDown("right")
	}
	expect("held", 10)
	app.KeyUp("right")
	expect("released", 0, 30)
	// Letting Shift go leaves the arrow held.
	app.KeyDown("shift")
	app.KeyDown("right")
	app.KeyUp("shift")
	expect("shift released", 1)
	app.KeyDown("right")
	app.KeyUp("right")
	expect("released after shift", 1, 41)
	app.KeyDown("home")
	app.KeyDown("home")
	app.KeyUp("home")
	expect("home", 1, 0)
	app.KeyDown("left")
	app.KeyUp("left")
	expect("at the minimum", 0)
	// A screen reader's step is a whole change.
	app.AccessibilityAction("id:thumb", core.ActionIncrement)
	expect("increment", 1, 1)
	app.KeyDown("right")
	app.Focus("id:other")
	expect("blurred", 1, 2)
	app.KeyUp("right")
	expect("released elsewhere", 0)
	app.Focus("id:thumb")
	app.KeyDown("right")
	changes = 0
	disabled.Set(true)
	app.Settle()
	expect("disabled", 0, 3)
	app.KeyUp("right")
	expect("released disabled", 0)
}

// TestSliderFollowsTheTracksDirection runs a slider the way the subtree around it lays out, whatever the app's direction, and turns it in place.
func TestSliderFollowsTheTracksDirection(t *testing.T) {
	for _, appRTL := range []bool{false, true} {
		var value float64
		var rtl *core.Signal[bool]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			rtl = core.NewSignal(cx, false)
			return core.View{StyleFunc: func() core.Style {
				if rtl.Get() {
					return core.Style{LayoutDirection: core.DirectionRTL}
				}
				return core.Style{LayoutDirection: core.DirectionLTR}
			}, Children: []core.Node{
				slider(base.Slider{DefaultValue: base.SingleValue(20), OnChange: func(v base.SliderValue) { value = v.End }}),
			}}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, RTL: appRTL}))
		for _, c := range []struct {
			rtl               bool
			thumb             core.Points
			press, right, far float64
		}{
			{false, 40, 25, 26, 36},
			{true, 160, 75, 74, 64},
			{false, 40, 25, 26, 36},
		} {
			rtl.Set(c.rtl)
			app.Settle()
			app.Focus("id:thumb")
			for _, key := range []string{"home", "pageup", "pageup"} {
				app.Key(key)
			}
			// The thumb's left edge is its value's place, which its transform centers it on.
			if got := app.Find("id:thumb").Frame.Origin.X; value != 20 || got != c.thumb {
				t.Errorf("app %v, track %v: %v is at %v, want 20 at %v", appRTL, c.rtl, value, got, c.thumb)
			}
			app.Touch("id:slider", core.Point{X: 50, Y: 10}).Lift()
			if value != c.press {
				t.Errorf("app %v, track %v: a press gave %v, want %v", appRTL, c.rtl, value, c.press)
			}
			app.Focus("id:thumb")
			app.Key("right")
			if value != c.right {
				t.Errorf("app %v, track %v: Right gave %v, want %v", appRTL, c.rtl, value, c.right)
			}
			app.Key("shift+right")
			if value != c.far {
				t.Errorf("app %v, track %v: Shift+Right gave %v, want %v", appRTL, c.rtl, value, c.far)
			}
		}
	}
}

// TestColorControlsHoldKeysAndFollowTheirDirection ends a held key's change of a color once and runs the hue's track the way it lays out.
func TestColorControlsHoldKeysAndFollowTheirDirection(t *testing.T) {
	for _, c := range []struct {
		name    string
		control core.Node
	}{
		{"slider", base.ColorSlider{ColorSpace: base.ColorHSB, Channel: base.ChannelSaturation, Label: "Control", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}, ThumbStyle: core.Style{Width: core.Pt(10), Height: core.Pt(10)}}},
		{"area", base.ColorArea{Label: "Control", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}, ThumbStyle: core.Style{Width: core.Pt(10), Height: core.Pt(10)}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var saturation []float32
			ends := 0
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return core.View{Style: core.Style{LayoutDirection: core.DirectionRTL, Width: core.Pt(200)}, Children: []core.Node{
					base.ColorPicker{DefaultValue: 0x804040ff, OnChange: func(v core.Color, _ string) {
						r, g := float32(v>>24&0xff), float32(v>>16&0xff)
						saturation = append(saturation, 1-g/r)
					}, OnChangeEnd: func(core.Color, string) { ends++ }, Children: []core.Node{c.control}},
				}}
			}, sliderDesktop)
			app.Focus("label:Control")
			for range 5 {
				app.KeyDown("left")
			}
			if ends != 0 || len(saturation) != 5 || saturation[4] <= saturation[0] {
				t.Fatalf("Left held: %d ends, saturation %v; want it raised and no end", ends, saturation)
			}
			app.KeyUp("left")
			if ends != 1 {
				t.Fatalf("%d ends after the release, want 1", ends)
			}
			// The least saturation is at the right.
			if x := app.Find("label:Control").Frame.Origin.X; x <= 0 || x >= 100 {
				t.Fatalf("the thumb of a saturation above half is at %v, want it in the left half", x)
			}
		})
	}
}
