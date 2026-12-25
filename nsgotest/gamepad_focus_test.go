package nsgotest_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestGamepadFocusNavigationMenuAndCaptureInput(t *testing.T) {
	t.Parallel()
	var pressed []string
	var backs int
	var inGame *core.Signal[bool]
	var rawSouthFrames int

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		gamepad.EnableFocusNavigation(cx)
		inGame = core.NewSignal(cx, false)
		cx.OnBackPress(func() bool {
			backs++
			return true
		})

		return core.View{
			Style: core.Style{Direction: core.Column, Gap: 10, Padding: core.All(16)},
			Children: []core.Node{
				ui.Button{TestID: "play", Text: "Play", OnPress: func() { pressed = append(pressed, "play") }},
				ui.Button{TestID: "disabled", Text: "Locked", Disabled: func() bool { return true }, OnPress: func() { pressed = append(pressed, "disabled") }},
				ui.Button{TestID: "settings", Text: "Settings", OnPress: func() { pressed = append(pressed, "settings") }},
				ui.Button{TestID: "quit", Text: "Quit", OnPress: func() { pressed = append(pressed, "quit") }},
				core.Show{When: inGame.Get, Then: func(gcx *core.Scope) core.Node {
					gamepad.CaptureInput(gcx)
					var loop func(time.Time)
					loop = func(time.Time) {
						if p, ok := gamepad.State(gcx, 0); ok && p.Pressed(gamepad.ButtonSouth) {
							rawSouthFrames++
						}
						gcx.RequestAnimationFrame(loop)
					}
					gcx.RequestAnimationFrame(loop)
					return core.View{TestID: "game-canvas", Style: core.Style{Height: core.Pt(40)}}
				}},
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())

	app.ConnectGamepad(0, "Controller")

	// D-pad Down focuses the first stop ("play").
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:play").Focused {
		t.Fatalf("first D-pad Down did not focus play\n%s", app.Dump())
	}

	// Release D-pad Down, then press again: skips disabled button and lands on "settings".
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 0)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:settings").Focused {
		t.Fatalf("second D-pad Down did not skip disabled and focus settings\n%s", app.Dump())
	}
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 0)
	app.Advance(16 * time.Millisecond)

	// Left stick inside deadzone (0.4 < 0.5) must not move focus.
	app.SetGamepadAxis(0, gamepad.AxisLeftY, 0.4)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:settings").Focused {
		t.Fatal("left stick inside deadzone moved focus")
	}

	// Left stick past deadzone (0.75 >= 0.5) moves focus to "quit".
	app.SetGamepadAxis(0, gamepad.AxisLeftY, 0.75)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:quit").Focused {
		t.Fatalf("left stick down did not focus quit\n%s", app.Dump())
	}
	app.SetGamepadAxis(0, gamepad.AxisLeftY, 0)
	app.Advance(16 * time.Millisecond)

	// South button activates the focused ui.Button ("quit") once on rising edge.
	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)
	// Holding South across another frame must not re-fire.
	app.Advance(16 * time.Millisecond)
	if !slices.Equal(pressed, []string{"quit"}) {
		t.Fatalf("pressed = %v, want [quit]", pressed)
	}
	app.SetGamepadButton(0, gamepad.ButtonSouth, 0)
	app.Advance(16 * time.Millisecond)

	// East button triggers Back (OnBackPress).
	app.SetGamepadButton(0, gamepad.ButtonEast, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	if backs != 1 {
		t.Fatalf("backs = %d, want 1", backs)
	}
	app.SetGamepadButton(0, gamepad.ButtonEast, 0)
	app.Advance(16 * time.Millisecond)

	// Mount gameplay view with CaptureInput: focus navigation pauses completely, while raw gamepad.State still reaches the game view.
	app.Post(func() { inGame.Set(true) })
	app.Settle()
	app.Find("id:game-canvas")

	app.SetGamepadButton(0, gamepad.ButtonDPadUp, 1)
	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.SetGamepadButton(0, gamepad.ButtonEast, 1)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:quit").Focused {
		t.Fatal("CaptureInput did not pause focus movement")
	}
	if len(pressed) != 1 || backs != 1 {
		t.Fatalf("CaptureInput did not pause activation/back: pressed=%v backs=%d", pressed, backs)
	}
	if rawSouthFrames == 0 {
		t.Fatal("game view did not receive raw gamepad.State while CaptureInput was held")
	}

	// Unmount gameplay view while South is still held: CaptureInput releases automatically, held South must NOT misfire on resume, and new input works.
	app.SetGamepadButton(0, gamepad.ButtonDPadUp, 0)
	app.SetGamepadButton(0, gamepad.ButtonEast, 0)
	app.Post(func() { inGame.Set(false) })
	app.Settle()
	app.Advance(16 * time.Millisecond)
	if len(pressed) != 1 {
		t.Fatalf("held South misfired when resuming from CaptureInput: pressed=%v", pressed)
	}

	// Fresh D-pad Up moves focus back to "settings".
	app.SetGamepadButton(0, gamepad.ButtonSouth, 0)
	app.SetGamepadButton(0, gamepad.ButtonDPadUp, 1)
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:settings").Focused {
		t.Fatalf("focus navigation did not resume after CaptureInput release\n%s", app.Dump())
	}
}

func TestGamepadFocusNavigationHeldRepeatAndOptIn(t *testing.T) {
	t.Parallel()
	// Without EnableFocusNavigation, gamepad input must not move focus.
	t.Run("disabled_by_default", func(t *testing.T) {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Column}, Children: []core.Node{
				ui.Button{TestID: "a", Text: "A"},
				ui.Button{TestID: "b", Text: "B"},
			}}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())
		app.ConnectGamepad(0, "Pad")
		app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
		app.Advance(32 * time.Millisecond)
		if app.Find("id:a").Focused || app.Find("id:b").Focused {
			t.Fatal("gamepad moved focus without EnableFocusNavigation")
		}
	})

	// Held D-pad repeats after initial delay at the configured repeat interval.
	t.Run("repeat_while_held", func(t *testing.T) {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			gamepad.EnableFocusNavigation(cx, gamepad.WithRepeatDelay(100*time.Millisecond, 50*time.Millisecond))
			return core.View{Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
				ui.Button{TestID: "b0", Text: "Zero"},
				ui.Button{TestID: "b1", Text: "One"},
				ui.Button{TestID: "b2", Text: "Two"},
			}}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())

		app.ConnectGamepad(0, "Pad")
		app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
		app.Advance(16 * time.Millisecond)
		if !app.Find("id:b0").Focused {
			t.Fatal("initial press did not focus b0")
		}
		// Before initial delay (100ms), focus stays on b0.
		app.Advance(64 * time.Millisecond)
		if !app.Find("id:b0").Focused {
			t.Fatal("repeated before initial delay")
		}
		// Past initial delay -> moves to b1.
		app.Advance(48 * time.Millisecond)
		if !app.Find("id:b1").Focused {
			t.Fatal("did not repeat to b1 after initial delay")
		}
		// Past repeat interval (50ms) -> moves to b2.
		app.Advance(64 * time.Millisecond)
		if !app.Find("id:b2").Focused {
			t.Fatal("did not repeat to b2 after repeat interval")
		}
	})
}

func TestGamepadFocusNavigationOnAndroidEnvironment(t *testing.T) {
	t.Parallel()
	var pressed []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		gamepad.EnableFocusNavigation(cx)
		return core.View{Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
			ui.Button{TestID: "one", Text: "One", OnPress: func() { pressed = append(pressed, "one") }},
			ui.Button{TestID: "two", Text: "Two", OnPress: func() { pressed = append(pressed, "two") }},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Gamepads: true}), nsgotest.ManualFrames())

	app.ConnectGamepad(0, "Android Controller")
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 0)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 1)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonDPadDown, 0)
	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)

	if !slices.Equal(pressed, []string{"two"}) {
		t.Fatalf("Android gamepad focus activation pressed = %v, want [two]", pressed)
	}
}

func TestGamepadFocusScopeNestedModalAndOutside(t *testing.T) {
	t.Parallel()
	var showModal *core.Signal[bool]
	var hud, o1, i1, i2, o2, footer, mOuter, ms1, ms2 core.Ref
	hudTaps := 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		gamepad.EnableFocusNavigation(cx, gamepad.WithWrap(true))
		showModal = core.NewSignal(cx, false)
		row := core.Style{Width: core.Pt(120), Height: core.Pt(36)}
		btn := func(id string, ref *core.Ref, onPress func()) core.Node {
			return core.View{
				TestID:  id,
				Ref:     ref,
				Style:   row,
				OnPress: func(core.PressEvent) { onPress() },
			}
		}
		noop := func() {}
		return core.View{Style: core.Style{Direction: core.Column, Gap: 8, Padding: core.All(12)}, Children: []core.Node{
			btn("hud", &hud, func() { hudTaps++ }),
			core.View{TestID: "outer", FocusScope: true, Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
				btn("o1", &o1, noop),
				core.View{TestID: "inner", FocusScope: true, Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
					btn("i1", &i1, noop),
					btn("i2", &i2, noop),
				}},
				btn("o2", &o2, noop),
			}},
			btn("footer", &footer, noop),
			core.Show{
				When: showModal.Get,
				Then: func(*core.Scope) core.Node {
					return core.Modal{
						Children: []core.Node{
							core.View{Style: core.Style{Direction: core.Column, Gap: 8, Padding: core.All(12)}, Children: []core.Node{
								btn("mOuter", &mOuter, noop),
								core.View{TestID: "modal-scope", FocusScope: true, Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
									btn("ms1", &ms1, noop),
									btn("ms2", &ms2, noop),
								}},
							}},
						},
					}
				},
			},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())

	app.ConnectGamepad(0, "Controller")

	tapDPad := func(btn gamepad.Button) {
		app.SetGamepadButton(0, btn, 1)
		app.Advance(16 * time.Millisecond)
		app.SetGamepadButton(0, btn, 0)
		app.Advance(16 * time.Millisecond)
	}
	tiltStickY := func(y float32) {
		app.SetGamepadAxis(0, gamepad.AxisLeftY, y)
		app.Advance(16 * time.Millisecond)
		app.SetGamepadAxis(0, gamepad.AxisLeftY, 0)
		app.Advance(16 * time.Millisecond)
	}

	// Focus inside inner scope: D-pad and left stick wrap strictly within inner (i1 <-> i2).
	app.Post(func() { i1.Focus() })
	app.Settle()
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:i2").Focused {
		t.Fatalf("D-pad Down inside inner scope did not focus i2\n%s", app.Dump())
	}
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:i1").Focused {
		t.Fatalf("D-pad Down wrap inside inner scope escaped to wrong view\n%s", app.Dump())
	}
	tiltStickY(-0.8)
	if !app.Find("id:i2").Focused {
		t.Fatalf("left stick Up wrap inside inner scope escaped to wrong view\n%s", app.Dump())
	}

	// Non-modal FocusScope still allows pointer taps outside.
	app.Press("id:hud")
	if hudTaps != 1 {
		t.Fatalf("hudTaps = %d, want 1", hudTaps)
	}

	// Focus inside outer scope (outside inner): wraps inside outer, never reaches hud/footer.
	app.Post(func() { o2.Focus() })
	app.Settle()
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:o1").Focused {
		t.Fatalf("D-pad Down wrap from o2 did not wrap to o1 inside outer scope\n%s", app.Dump())
	}

	// Focus outside every scope: wraps across full tree (footer -> hud).
	app.Post(func() { footer.Focus() })
	app.Settle()
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:hud").Focused {
		t.Fatalf("D-pad Down wrap from unscoped footer did not reach hud\n%s", app.Dump())
	}

	// Modal over scopes takes precedence; scope inside modal confines inside modal.
	app.Post(func() { i1.Focus() })
	app.Settle()
	app.Post(func() { showModal.Set(true) })
	app.Settle()
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:mOuter").Focused {
		t.Fatalf("D-pad Down with modal over outer scope did not focus mOuter\n%s", app.Dump())
	}
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:ms1").Focused {
		t.Fatalf("D-pad Down from mOuter did not focus ms1\n%s", app.Dump())
	}
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:ms2").Focused {
		t.Fatalf("D-pad Down inside modal-scope did not focus ms2\n%s", app.Dump())
	}
	tapDPad(gamepad.ButtonDPadDown)
	if !app.Find("id:ms1").Focused {
		t.Fatalf("D-pad Down wrap inside modal-scope did not stay in ms1\n%s", app.Dump())
	}
}

func TestGamepadFocusNavigationBackAndShoulderCallbacks(t *testing.T) {
	t.Parallel()
	var events []string
	consumeBack := true
	var inGame *core.Signal[bool]

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		inGame = core.NewSignal(cx, false)
		cx.OnBackPress(func() bool {
			events = append(events, "core-back")
			return true
		})
		gamepad.EnableFocusNavigation(
			cx,
			gamepad.WithOnBack(func() bool {
				events = append(events, "opt-back")
				return consumeBack
			}),
			gamepad.WithOnShoulder(
				func() { events = append(events, "lb") },
				func() { events = append(events, "rb") },
			),
		)
		return core.View{Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
			ui.Button{TestID: "a", Text: "A"},
			core.Show{When: inGame.Get, Then: func(gcx *core.Scope) core.Node {
				gamepad.CaptureInput(gcx)
				return core.View{TestID: "game"}
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())

	app.ConnectGamepad(0, "Pad")

	// ButtonEast consumed by WithOnBack does not trigger core.OnBackPress, and only fires on rising edge.
	app.SetGamepadButton(0, gamepad.ButtonEast, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonEast, 0)
	app.Advance(16 * time.Millisecond)

	// Returning false from WithOnBack delegates to core.TriggerBack.
	consumeBack = false
	app.SetGamepadButton(0, gamepad.ButtonEast, 1)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonEast, 0)
	app.Advance(16 * time.Millisecond)

	// LB and RB fire once per rising edge.
	app.SetGamepadButton(0, gamepad.ButtonLB, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, gamepad.ButtonLB, 0)
	app.SetGamepadButton(0, gamepad.ButtonRB, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	// Resuming from CaptureInput while RB is still held must not misfire.
	app.Post(func() { inGame.Set(true) })
	app.Settle()
	app.Advance(16 * time.Millisecond)
	app.Post(func() { inGame.Set(false) })
	app.Settle()
	app.Advance(16 * time.Millisecond)

	want := []string{"opt-back", "opt-back", "core-back", "lb", "rb"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

// pressPad presses button on pad 0 for one frame and releases it.
func pressPad(app *nsgotest.App, button gamepad.Button) {
	app.SetGamepadButton(0, button, 1)
	app.Advance(16 * time.Millisecond)
	app.SetGamepadButton(0, button, 0)
	app.Advance(16 * time.Millisecond)
}

func TestGamepadFocusNavigationStepsAFocusedSlider(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		rtl  bool
		// right is how the value moves on Right, which a right-to-left layout mirrors as the keyboard's arrows.
		right float64
	}{{"ltr", false, 1}, {"rtl", true, -1}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var value float64 = 50
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				gamepad.EnableFocusNavigation(cx)
				return core.View{Style: core.Style{Direction: core.Column, Gap: 10}, Children: []core.Node{
					base.Button{TestID: "above", Children: []core.Node{core.Text{Content: "Above"}}},
					base.Slider{Label: "Volume", ThumbTestID: "volume", DefaultValue: base.SliderValue{End: 50},
						OnChange: func(v base.SliderValue) { value = v.End },
						Style:    core.Style{Width: core.Pt(200), Height: core.Pt(20)}, ThumbStyle: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
					base.Button{TestID: "below", Children: []core.Node{core.Text{Content: "Below"}}},
				}}
			}, nsgotest.Environment(core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, Gamepads: true, RTL: c.rtl}), nsgotest.ManualFrames())
			app.ConnectGamepad(0, "Controller")

			app.Focus("id:volume")
			app.Key("right")
			want := 50 + c.right
			if value != want {
				t.Fatalf("keyboard Right: value %v, want %v", value, want)
			}

			pressPad(app, gamepad.ButtonDPadRight)
			want += c.right
			if value != want || !app.Find("id:volume").Focused {
				t.Fatalf("D-pad Right: value %v (want %v), slider focused %v", value, want, app.Find("id:volume").Focused)
			}
			pressPad(app, gamepad.ButtonDPadLeft)
			want -= c.right
			if value != want || !app.Find("id:volume").Focused {
				t.Fatalf("D-pad Left: value %v (want %v), slider focused %v", value, want, app.Find("id:volume").Focused)
			}

			// The left stick steps it too, and a held direction repeats after the initial delay.
			app.SetGamepadAxis(0, gamepad.AxisLeftX, 1)
			app.Advance(16 * time.Millisecond)
			app.Advance(400 * time.Millisecond)
			app.Advance(16 * time.Millisecond)
			app.SetGamepadAxis(0, gamepad.AxisLeftX, 0)
			app.Advance(16 * time.Millisecond)
			want += 2 * c.right
			if value != want || !app.Find("id:volume").Focused {
				t.Fatalf("held stick Right: value %v (want %v), slider focused %v", value, want, app.Find("id:volume").Focused)
			}

			// Up and Down run across the track, so they move the focus.
			pressPad(app, gamepad.ButtonDPadDown)
			if !app.Find("id:below").Focused || value != want {
				t.Fatalf("D-pad Down: below focused %v, value %v\n%s", app.Find("id:below").Focused, value, app.Dump())
			}
			pressPad(app, gamepad.ButtonDPadUp)
			pressPad(app, gamepad.ButtonDPadUp)
			if !app.Find("id:above").Focused || value != want {
				t.Fatalf("D-pad Up twice: above focused %v, value %v\n%s", app.Find("id:above").Focused, value, app.Dump())
			}
		})
	}
}

func TestGamepadFocusNavigationStepsAFocusedVerticalSlider(t *testing.T) {
	t.Parallel()
	var value float64 = 50
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		gamepad.EnableFocusNavigation(cx)
		return core.View{Style: core.Style{Direction: core.Row, Gap: 10}, Children: []core.Node{
			base.Button{TestID: "left", Children: []core.Node{core.Text{Content: "Left"}}},
			base.Slider{Label: "Volume", ThumbTestID: "volume", Axis: base.Vertical, DefaultValue: base.SliderValue{End: 50},
				OnChange: func(v base.SliderValue) { value = v.End },
				Style:    core.Style{Width: core.Pt(20), Height: core.Pt(200)}, ThumbStyle: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
			base.Button{TestID: "right", Children: []core.Node{core.Text{Content: "Right"}}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, Gamepads: true}), nsgotest.ManualFrames())
	app.ConnectGamepad(0, "Controller")

	app.Focus("id:volume")
	pressPad(app, gamepad.ButtonDPadUp)
	if value != 51 || !app.Find("id:volume").Focused {
		t.Fatalf("D-pad Up: value %v, slider focused %v", value, app.Find("id:volume").Focused)
	}
	pressPad(app, gamepad.ButtonDPadDown)
	pressPad(app, gamepad.ButtonDPadDown)
	if value != 49 || !app.Find("id:volume").Focused {
		t.Fatalf("D-pad Down twice: value %v, slider focused %v", value, app.Find("id:volume").Focused)
	}

	pressPad(app, gamepad.ButtonDPadRight)
	if !app.Find("id:right").Focused || value != 49 {
		t.Fatalf("D-pad Right: right focused %v, value %v\n%s", app.Find("id:right").Focused, value, app.Dump())
	}
	pressPad(app, gamepad.ButtonDPadLeft)
	pressPad(app, gamepad.ButtonDPadLeft)
	if !app.Find("id:left").Focused || value != 49 {
		t.Fatalf("D-pad Left twice: left focused %v, value %v\n%s", app.Find("id:left").Focused, value, app.Dump())
	}
}

func TestGamepadFocusNavigationBackButtons(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		opts []gamepad.FocusNavOption
		want []string
	}{
		{"default", nil, []string{"opt-back", "opt-back", "core-back"}},
		{"east and start", []gamepad.FocusNavOption{gamepad.WithBackButtons(gamepad.ButtonEast, gamepad.ButtonStart)}, []string{"opt-back", "opt-back", "core-back", "opt-back", "core-back"}},
		{"start alone", []gamepad.FocusNavOption{gamepad.WithBackButtons(gamepad.ButtonStart)}, []string{"opt-back", "core-back"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var events []string
			consumeBack := true
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				cx.OnBackPress(func() bool {
					events = append(events, "core-back")
					return true
				})
				gamepad.EnableFocusNavigation(cx, append([]gamepad.FocusNavOption{gamepad.WithOnBack(func() bool {
					events = append(events, "opt-back")
					return consumeBack
				})}, c.opts...)...)
				return ui.Button{TestID: "a", Text: "A"}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Gamepads: true}), nsgotest.ManualFrames())
			app.ConnectGamepad(0, "Pad")

			pressPad(app, gamepad.ButtonEast)
			// Unconsumed, a back button runs core.TriggerBack as well; held, it does not repeat, and a second one pressed meanwhile is a press of its own.
			consumeBack = false
			app.SetGamepadButton(0, gamepad.ButtonStart, 1)
			app.Advance(16 * time.Millisecond)
			app.Advance(16 * time.Millisecond)
			app.SetGamepadButton(0, gamepad.ButtonEast, 1)
			app.Advance(16 * time.Millisecond)
			app.SetGamepadButton(0, gamepad.ButtonEast, 0)
			app.SetGamepadButton(0, gamepad.ButtonStart, 0)
			app.Advance(16 * time.Millisecond)

			if !slices.Equal(events, c.want) {
				t.Fatalf("events = %v, want %v", events, c.want)
			}
		})
	}
}

func TestGamepadFocusNavigationStepsAFocusedSpinButton(t *testing.T) {
	t.Parallel()
	start := 5.0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		gamepad.EnableFocusNavigation(cx)
		n := core.NewSignal(cx, &start)
		return core.View{Style: core.Style{Direction: core.Row, Gap: 10}, Children: []core.Node{
			base.NumberInput{Label: "Quantity", Value: n.Get, OnChange: n.Set, Style: core.Style{Width: core.Pt(120)}},
			base.Button{TestID: "next", Children: []core.Node{core.Text{Content: "Next"}}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, Gamepads: true}), nsgotest.ManualFrames())
	app.ConnectGamepad(0, "Controller")

	// A spin button runs vertically, as its arrow keys do.
	app.Focus("role:spinbutton Quantity")
	pressPad(app, gamepad.ButtonDPadUp)
	pressPad(app, gamepad.ButtonDPadUp)
	pressPad(app, gamepad.ButtonDPadDown)
	field := app.Find("role:spinbutton Quantity")
	if got := field.Props.Value.Now; got != 6 || !field.Focused {
		t.Fatalf("D-pad Up twice and Down: now %v, want 6, field focused %v", got, field.Focused)
	}
	pressPad(app, gamepad.ButtonDPadRight)
	if !app.Find("id:next").Focused || app.Find("role:spinbutton Quantity").Props.Value.Now != 6 {
		t.Fatalf("D-pad Right did not move the focus to next\n%s", app.Dump())
	}
}
