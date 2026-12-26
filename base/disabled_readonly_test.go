package base_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func disabledTestItems() []base.SelectItem {
	return []base.SelectItem{
		{Value: "apple", Title: "Apple"},
		{Value: "banana", Title: "Banana"},
		{Value: "cherry", Title: "Cherry"},
	}
}

func TestSelectDisabledGuardsAndRootPropagation(t *testing.T) {
	t.Run("disable_while_open_and_searchable", func(t *testing.T) {
		for _, searchable := range []bool{false, true} {
			name := "standard"
			if searchable {
				name = "searchable"
			}
			t.Run(name, func(t *testing.T) {
				var disabled *core.Signal[bool]
				var value *core.Signal[*string]
				changes := 0
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					disabled = core.NewSignal(cx, false)
					value = core.NewSignal[*string](cx, nil)
					return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(360)}, Children: []core.Node{
						base.Select{
							TestID:      "sel",
							Label:       "Fruit",
							Items:       disabledTestItems,
							Value:       value.Get,
							Disabled:    disabled.Get,
							Searchable:  func() bool { return searchable },
							SearchLabel: "Search fruit",
							Cleanable:   true,
							RootClass:   "disabled:opacity-50",
							RootStyle:   core.Style{Direction: core.Row},
							Style:       core.Style{Width: core.Pt(180), Height: core.Pt(36)},
							ItemStyle:   core.Style{Height: core.Pt(30)},
							Trigger:     core.Text{Content: "Pick"},
							ClearButton: core.Text{Content: "Clear"},
							OnChange: func(v *string) {
								changes++
								value.Set(v)
							},
						},
					}}
				}, nsgotest.Size(320, 360), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

				// Focus and open.
				app.Focus("id:sel")
				app.Press("id:sel")
				if !app.Exists("role:listbox") {
					t.Fatal("select did not open")
				}
				if !app.Find("id:sel").Props.Expanded {
					t.Fatal("open select did not report Expanded")
				}

				// Disabling while open closes the popup, drops focus, clears a11y state and blocks keys.
				app.Post(func() { disabled.Set(true) })
				app.Settle()
				if app.Exists("role:listbox") {
					t.Fatal("disabling open select left listbox mounted")
				}
				trig := app.Find("id:sel")
				if trig.Props.Expanded {
					t.Fatal("disabled select still reports Expanded")
				}
				if trig.Focused {
					t.Fatal("disabled select kept trigger focus")
				}
				if got := app.ActiveDescendant("id:sel"); got != nil {
					t.Fatalf("disabled select ActiveDescendant = %+v, want nil", got)
				}
				if root := trig.Parent; !root.Props.Disabled || root.Style.Opacity != 0.5 {
					t.Fatalf("root disabled=%v opacity=%v, want true and 0.5", root.Props.Disabled, root.Style.Opacity)
				}

				app.Key("down")
				app.Key("enter")
				app.Key("space")
				app.Key("b")
				if changes != 0 || value.GetUntracked() != nil {
					t.Fatalf("keys mutated disabled select: changes=%d value=%v", changes, value.GetUntracked())
				}

				// Re-enabling must not ghost-reopen an uncontrolled select, and normal opening works again.
				app.Post(func() { disabled.Set(false) })
				app.Settle()
				if app.Exists("role:listbox") {
					t.Fatal("re-enabling select ghost-reopened the listbox")
				}
				if root := app.Find("id:sel").Parent; root.Props.Disabled || root.Style.Opacity != 1 {
					t.Fatalf("re-enabled root disabled=%v opacity=%v, want false and 1", root.Props.Disabled, root.Style.Opacity)
				}
				app.Press("id:sel")
				if !app.Exists("role:listbox") {
					t.Fatal("re-enabled select failed to open")
				}
			})
		}
	})

	t.Run("default_open_and_controlled_open_while_disabled", func(t *testing.T) {
		var disabled, open *core.Signal[bool]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			disabled = core.NewSignal(cx, true)
			open = core.NewSignal(cx, true)
			return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(360)}, Children: []core.Node{
				base.Select{
					TestID:      "def",
					Items:       disabledTestItems,
					DefaultOpen: true,
					Disabled:    disabled.Get,
					Style:       core.Style{Width: core.Pt(180), Height: core.Pt(36)},
					ItemStyle:   core.Style{Height: core.Pt(30)},
					Trigger:     core.Text{Content: "Def"},
				},
				base.Select{
					TestID:    "ctl",
					Items:     disabledTestItems,
					Open:      open.Get,
					Disabled:  disabled.Get,
					Style:     core.Style{Width: core.Pt(180), Height: core.Pt(36)},
					ItemStyle: core.Style{Height: core.Pt(30)},
					Trigger:   core.Text{Content: "Ctl"},
				},
			}}
		}, nsgotest.Size(320, 360))

		if app.Exists("role:listbox") {
			t.Fatal("disabled selects mounted with listbox open")
		}
		app.Post(func() { disabled.Set(false) })
		app.Settle()
		// Uncontrolled DefaultOpen stays closed; controlled Open=true now shows.
		if app.Find("id:def").Props.Expanded {
			t.Fatal("uncontrolled DefaultOpen select ghost-opened when enabled")
		}
		if !app.Find("id:ctl").Props.Expanded || !app.Exists("role:listbox") {
			t.Fatal("controlled Open=true select did not show when enabled")
		}
	})
}

func TestComboboxDisabledGuardsAndAffixSlots(t *testing.T) {
	var disabled *core.Signal[bool]
	var value *core.Signal[[]string]
	var ref base.ComboboxRef
	changes, queryChanges, prefixPresses, suffixPresses := 0, 0, 0, 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		value = core.NewSignalFunc[[]string](cx, nil, slices.Equal[[]string])
		return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(360)}, Children: []core.Node{
			base.Combobox{
				Ref:           &ref,
				TestID:        "combo",
				Label:         "Fruit",
				Items:         disabledTestItems,
				Value:         value.Get,
				Disabled:      disabled.Get,
				Cleanable:     true,
				Class:         "disabled:opacity-50",
				Style:         core.Style{Width: core.Pt(240), Height: core.Pt(36)},
				ItemStyle:     core.Style{Height: core.Pt(30)},
				ClearButton:   core.Text{Content: "X"},
				TriggerButton: core.Text{Content: "V"},
				Prefix: core.View{
					TestID:   "prefix-btn",
					Class:    "disabled:opacity-50",
					Style:    core.Style{Width: core.Pt(24), Height: core.Pt(24)},
					OnPress:  func(core.PressEvent) { prefixPresses++ },
					Children: []core.Node{core.Text{Content: "P"}},
				},
				Suffix: core.View{
					TestID:   "suffix-btn",
					Class:    "disabled:opacity-50",
					Style:    core.Style{Width: core.Pt(24), Height: core.Pt(24)},
					OnPress:  func(core.PressEvent) { suffixPresses++ },
					Children: []core.Node{core.Text{Content: "S"}},
				},
				OnChange: func(v []string) {
					changes++
					value.Set(v)
				},
				OnQueryChange: func(string) { queryChanges++ },
			},
		}}
	}, nsgotest.Size(320, 360), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Enabled affixes respond and do not have disabled opacity.
	app.Press("id:prefix-btn")
	app.Press("id:suffix-btn")
	if prefixPresses != 1 || suffixPresses != 1 {
		t.Fatalf("enabled affixes presses = %d,%d, want 1,1", prefixPresses, suffixPresses)
	}

	// Open combobox while focused.
	app.Focus("role:combobox")
	app.Key("down")
	if !app.Exists("role:listbox") || !app.Find("role:combobox").Focused {
		t.Fatal("combobox did not open with focus")
	}

	// Disable while open: closes list, blurs input, applies disabled to root and affix slots.
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	if app.Exists("role:listbox") {
		t.Fatal("disabling combobox left listbox open")
	}
	if app.Find("role:combobox").Focused || app.Find("role:combobox").Props.Expanded {
		t.Fatal("disabled combobox kept focus or Expanded")
	}
	for _, id := range []string{"id:combo", "id:prefix-btn", "id:suffix-btn"} {
		v := app.Find(id)
		if !v.Props.Disabled || v.Style.Opacity != 0.5 {
			t.Fatalf("%s disabled=%v opacity=%v, want true and 0.5", id, v.Props.Disabled, v.Style.Opacity)
		}
	}

	// Programmatic focus, affix taps, and keys are blocked while disabled.
	app.Post(func() { ref.Focus() })
	app.Settle()
	if app.Find("role:combobox").Focused {
		t.Fatal("ComboboxRef.Focus focused disabled combobox")
	}
	pf := app.Touch("id:prefix-btn", core.Point{X: 12, Y: 12})
	pf.Lift()
	sf := app.Touch("id:suffix-btn", core.Point{X: 12, Y: 12})
	sf.Lift()
	app.Key("down")
	app.Key("enter")
	if prefixPresses != 1 || suffixPresses != 1 || changes != 0 || queryChanges != 0 {
		t.Fatalf("disabled interactions fired: prefix=%d suffix=%d changes=%d query=%d", prefixPresses, suffixPresses, changes, queryChanges)
	}

	// Re-enabling does not ghost-reopen and restores normal selection and affixes.
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	if app.Exists("role:listbox") {
		t.Fatal("re-enabling combobox ghost-reopened listbox")
	}
	for _, id := range []string{"id:combo", "id:prefix-btn", "id:suffix-btn"} {
		v := app.Find(id)
		if v.Props.Disabled || v.Style.Opacity != 1 {
			t.Fatalf("re-enabled %s disabled=%v opacity=%v, want false and 1", id, v.Props.Disabled, v.Style.Opacity)
		}
	}
	app.Focus("role:combobox")
	app.Key("down")
	app.Key("enter")
	if !slices.Equal(value.GetUntracked(), []string{"apple"}) {
		t.Fatalf("after re-enable value = %v, want [apple]", value.GetUntracked())
	}
}

func TestDatePickerDisabledGuards(t *testing.T) {
	day := base.NewDate(2026, 6, 10, base.TimeOfDay{})
	presetDay := base.NewDate(2026, 6, 15, base.TimeOfDay{})
	var disabled, open *core.Signal[bool]
	var value *core.Signal[base.DateValue]
	changes := 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		open = core.NewSignal(cx, true)
		value = core.NewSignal(cx, base.DateValue{Start: day})
		return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(440)}, Children: []core.Node{
			base.DatePicker{
				TestID:       "dp",
				Value:        value.Get,
				Disabled:     disabled.Get,
				Cleanable:    true,
				RootClass:    "disabled:opacity-50",
				Style:        core.Style{Width: core.Pt(180), Height: core.Pt(36)},
				Presets:      []base.DatePreset{{Label: "Mid June", Value: base.DateValue{Start: presetDay}}},
				Trigger:      core.Text{Content: "Date"},
				ClearButton:  core.Text{Content: "Clear"},
				DefaultMonth: day,
				OnChange: func(v base.DateValue) {
					changes++
					value.Set(v)
				},
			},
			base.DatePicker{
				TestID:   "dp-ctl",
				Open:     open.Get,
				Disabled: disabled.Get,
				Style:    core.Style{Width: core.Pt(180), Height: core.Pt(36)},
				Trigger:  core.Text{Content: "Ctl"},
			},
		}}
	}, nsgotest.Size(400, 440), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Focus("id:dp")
	app.Press("id:dp")
	if !app.Exists("text:Mid June") || !app.Find("id:dp").Props.Expanded {
		t.Fatal("date picker did not open")
	}

	app.Post(func() { disabled.Set(true) })
	app.Settle()
	if app.Exists("text:Mid June") {
		t.Fatal("disabling date picker left popup mounted")
	}
	if app.Find("id:dp").Focused || app.Find("id:dp").Props.Expanded {
		t.Fatal("disabled date picker kept focus or Expanded")
	}
	if app.Find("id:dp-ctl").Props.Expanded {
		t.Fatal("controlled open date picker stayed expanded while disabled")
	}
	if root := app.Find("id:dp").Parent; !root.Props.Disabled || root.Style.Opacity != 0.5 {
		t.Fatalf("date picker root disabled=%v opacity=%v, want true and 0.5", root.Props.Disabled, root.Style.Opacity)
	}
	app.Key("backspace")
	app.Key("enter")
	if changes != 0 || value.GetUntracked().Start != day {
		t.Fatalf("disabled date picker mutated: changes=%d value=%+v", changes, value.GetUntracked())
	}

	// Re-enabling keeps uncontrolled dp closed and shows controlled dp-ctl.
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	if app.Find("id:dp").Props.Expanded {
		t.Fatal("re-enabling uncontrolled date picker ghost-reopened it")
	}
	if !app.Find("id:dp-ctl").Props.Expanded {
		t.Fatal("re-enabling controlled open date picker did not show it")
	}
}

func TestNumberInputReadonlyAndDisabledGuards(t *testing.T) {
	t.Run("readonly_keeps_out_of_range_and_yields_step_keys", func(t *testing.T) {
		lo, hi, initVal := 0.0, 10.0, 50.0
		changes, ends, outerKeys := 0, 0, 0
		var ref core.Ref
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.OnKeyWith("up", core.KeyOptions{When: core.KeyAlways}, func() { outerKeys++ })
			cx.OnKeyWith("down", core.KeyOptions{When: core.KeyAlways}, func() { outerKeys++ })
			cx.OnKeyWith("pageup", core.KeyOptions{When: core.KeyAlways}, func() { outerKeys++ })
			cx.OnKeyWith("pagedown", core.KeyOptions{When: core.KeyAlways}, func() { outerKeys++ })
			return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
				base.NumberInput{
					Ref:          &ref,
					TestID:       "num",
					Label:        "Qty",
					DefaultValue: &initVal,
					Min:          func() *float64 { return &lo },
					Max:          func() *float64 { return &hi },
					Readonly:     func() bool { return true },
					OnChange:     func(*float64) { changes++ },
					OnChangeEnd:  func() { ends++ },
				},
				core.View{TestID: "other", Focusable: func() bool { return true }, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20)}},
			}}
		}, nsgotest.Size(300, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

		app.Post(func() { ref.Focus() })
		app.Settle()
		if !app.Find("label:Qty").Focused {
			t.Fatal("readonly NumberInput did not take Ref.Focus")
		}
		app.Key("up")
		app.Key("down")
		app.Key("pageup")
		app.Key("pagedown")
		if outerKeys != 4 {
			t.Fatalf("readonly NumberInput swallowed step keys: outerKeys=%d, want 4", outerKeys)
		}
		app.Focus("id:other")
		if got := app.Find("label:Qty").Text; got != "50" {
			t.Fatalf("readonly out-of-range text = %q, want 50", got)
		}
		if changes != 0 || ends != 0 {
			t.Fatalf("readonly blur emitted changes=%d ends=%d, want 0,0", changes, ends)
		}
	})

	t.Run("return_submits_readonly_as_it_is", func(t *testing.T) {
		hi, value := 10.0, 50.0
		var ref core.Ref
		var log []string
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return base.NumberInput{Ref: &ref, Label: "Qty", DefaultValue: &value, Max: func() *float64 { return &hi }, Readonly: func() bool { return true },
				OnChange: func(*float64) { log = append(log, "change") }, OnChangeEnd: func() { log = append(log, "end") },
				OnSubmit: func(v *float64) { log = append(log, fmt.Sprint("submit ", *v)) }}
		}, nsgotest.Size(300, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		app.Post(func() { ref.Focus() })
		app.Settle()
		app.Key("enter")
		if want := []string{"submit 50"}; !slices.Equal(log, want) {
			t.Fatalf("Return ran %q, want %q", log, want)
		}
	})

	t.Run("disabled_drops_focus_and_propagates_to_affixes", func(t *testing.T) {
		for _, right := range []bool{false, true} {
			name := "split"
			if right {
				name = "controls-right"
			}
			t.Run(name, func(t *testing.T) {
				var disabled *core.Signal[bool]
				initVal := 5.0
				blurs, submits, changes, prefixPresses, suffixPresses := 0, 0, 0, 0, 0
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					disabled = core.NewSignal(cx, false)
					return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
						base.NumberInput{
							TestID:        "num",
							Label:         "Qty",
							DefaultValue:  &initVal,
							ControlsRight: right,
							Disabled:      disabled.Get,
							Class:         "disabled:opacity-50",
							Style:         core.Style{Width: core.Pt(200), Height: core.Pt(36)},
							Prefix: core.View{
								TestID:   "prefix-btn",
								Class:    "disabled:opacity-50",
								Style:    core.Style{Width: core.Pt(24), Height: core.Pt(24)},
								OnPress:  func(core.PressEvent) { prefixPresses++ },
								Children: []core.Node{core.Text{Content: "$"}},
							},
							Suffix: core.View{
								TestID:   "suffix-btn",
								Class:    "disabled:opacity-50",
								Style:    core.Style{Width: core.Pt(24), Height: core.Pt(24)},
								OnPress:  func(core.PressEvent) { suffixPresses++ },
								Children: []core.Node{core.Text{Content: "kg"}},
							},
							OnChange: func(*float64) { changes++ },
							OnBlur:   func() { blurs++ },
							OnSubmit: func(*float64) { submits++ },
						},
					}}
				}, nsgotest.Size(300, 200))

				app.Focus("label:Qty")
				if !app.Find("label:Qty").Focused {
					t.Fatal("NumberInput did not focus")
				}
				app.Post(func() { disabled.Set(true) })
				app.Settle()

				if app.Find("label:Qty").Focused {
					t.Fatal("disabled NumberInput stayed focused")
				}
				if blurs != 1 {
					t.Fatalf("OnBlur count = %d, want 1", blurs)
				}
				for _, id := range []string{"id:num", "id:prefix-btn", "id:suffix-btn"} {
					v := app.Find(id)
					if !v.Props.Disabled || v.Style.Opacity != 0.5 {
						t.Fatalf("%s disabled=%v opacity=%v, want true and 0.5", id, v.Props.Disabled, v.Style.Opacity)
					}
				}
				pf := app.Touch("id:prefix-btn", core.Point{X: 12, Y: 12})
				pf.Lift()
				sf := app.Touch("id:suffix-btn", core.Point{X: 12, Y: 12})
				sf.Lift()
				app.Key("enter")
				if prefixPresses != 0 || suffixPresses != 0 || submits != 0 || changes != 0 {
					t.Fatalf("disabled NumberInput handled interaction: prefix=%d suffix=%d submits=%d changes=%d", prefixPresses, suffixPresses, submits, changes)
				}

				app.Post(func() { disabled.Set(false) })
				app.Settle()
				app.Press("id:prefix-btn")
				app.Press("id:suffix-btn")
				if prefixPresses != 1 || suffixPresses != 1 {
					t.Fatalf("re-enabled affixes presses = %d,%d, want 1,1", prefixPresses, suffixPresses)
				}
			})
		}
	})
}

func TestTimeFieldDisabledBlocksEditsDropsFocusAndPendingDigit(t *testing.T) {
	var disabled *core.Signal[bool]
	var value *core.Signal[base.TimeOfDay]
	changes := 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		value = core.NewSignal(cx, base.TimeOfDay{Hour: 9, Minute: 30})
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(120)}, Children: []core.Node{
			base.TimeField{
				TestID:    "tf",
				Label:     "Alarm",
				HourCycle: base.HourCycle23,
				Value:     value.Get,
				Disabled:  disabled.Get,
				Style:     core.Style{Width: core.Pt(160), Height: core.Pt(36)},
				OnChange: func(v base.TimeOfDay) {
					changes++
					value.Set(v)
				},
			},
		}}
	}, nsgotest.Size(300, 120), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Focus hour segment and type half a two-digit hour ("1" -> 01:30, pending=1).
	app.Press("text:09 >> nth=1")
	app.Type("label:Alarm", "1")
	if got := value.GetUntracked(); got != (base.TimeOfDay{Hour: 1, Minute: 30}) {
		t.Fatalf("after typing 1 time = %+v, want 01:30", got)
	}

	// Disable while focused: native input becomes readonly, drops focus, and drops pending digit.
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	in := app.Find("label:Alarm")
	if in.Focused {
		t.Fatal("disabled TimeField stayed focused")
	}
	if !in.Input.Readonly {
		t.Fatal("disabled TimeField hidden input is not Readonly")
	}
	before := changes
	app.Key("up")
	if changes != before || value.GetUntracked() != (base.TimeOfDay{Hour: 1, Minute: 30}) {
		t.Fatalf("disabled TimeField accepted key edit: changes=%d time=%+v", changes, value.GetUntracked())
	}

	// Re-enable, focus via Tab (keeping hour selected), and type "2": must be 02:30, not 12:30.
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	app.Key("tab")
	app.Type("label:Alarm", "2")
	if got := value.GetUntracked(); got != (base.TimeOfDay{Hour: 2, Minute: 30}) {
		t.Fatalf("after re-enable typing 2 time = %+v, want 02:30 (stale pending digit leaked)", got)
	}
}

func TestColorPickerDisabledGuards(t *testing.T) {
	t.Run("hex_and_channel_fields_discard_drafts_and_block_commits", func(t *testing.T) {
		var pickerOff, fieldOff *core.Signal[bool]
		var color *core.Signal[core.Color]
		changes, ends := 0, 0
		initial := core.RGB(0x3b82f6)

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			pickerOff = core.NewSignal(cx, false)
			fieldOff = core.NewSignal(cx, false)
			color = core.NewSignal(cx, initial)
			return core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)}, Children: []core.Node{
				base.ColorPicker{
					TestID:   "picker",
					Value:    color.Get,
					Format:   base.ColorFormatHex,
					Disabled: pickerOff.Get,
					OnChange: func(c core.Color, _ string) {
						changes++
						color.Set(c)
					},
					OnChangeEnd: func(core.Color, string) { ends++ },
					Children: []core.Node{
						base.ColorField{
							TestID:   "hex",
							Label:    "Hex",
							Format:   base.ColorFormatHex,
							Disabled: fieldOff.Get,
							Style:    core.Style{Width: core.Pt(140), Height: core.Pt(32)},
						},
						base.ColorField{
							TestID:     "red",
							Label:      "Red",
							ColorSpace: base.ColorRGB,
							Channel:    base.ChannelRed,
							Disabled:   fieldOff.Get,
							Style:      core.Style{Width: core.Pt(140), Height: core.Pt(32)},
						},
					},
				},
			}}
		}, nsgotest.Size(320, 240))

		// Type an uncommitted hex draft, then disable ColorField: draft must discard and never commit.
		app.Select("label:Hex", 0, 7)
		app.Type("label:Hex", "#ff0000")
		if got := app.Find("label:Hex").Text; got != "#ff0000" {
			t.Fatalf("hex draft = %q, want #ff0000", got)
		}
		app.Post(func() { fieldOff.Set(true) })
		app.Settle()
		if app.Find("label:Hex").Focused {
			t.Fatal("disabled hex ColorField stayed focused")
		}
		if got := app.Find("label:Hex").Text; got != "#3b82f6" {
			t.Fatalf("hex text after disable = %q, want #3b82f6", got)
		}
		if !app.Find("label:Hex").Input.Readonly {
			t.Fatal("disabled hex ColorField is not Readonly")
		}
		app.Key("enter")
		if changes != 0 || ends != 0 || color.GetUntracked() != initial {
			t.Fatalf("disabled hex field committed: changes=%d ends=%d color=%x", changes, ends, color.GetUntracked())
		}

		// Re-enable and repeat via parent ColorPicker.Disabled on channel mode:
		// 1) An invalid uncommitted draft ("abc") discards cleanly with 0 Change/ChangeEnd.
		app.Post(func() { fieldOff.Set(false) })
		app.Settle()
		app.Select("label:Red", 0, 4)
		app.Type("label:Red", "abc")
		if got := app.Find("label:Red").Text; got != "abc" {
			t.Fatalf("channel invalid draft = %q, want abc", got)
		}
		app.Post(func() { pickerOff.Set(true) })
		app.Settle()
		if app.Find("label:Red").Focused {
			t.Fatal("disabled channel ColorField stayed focused")
		}
		if got := app.Find("label:Red").Text; got != "59" {
			t.Fatalf("channel text after picker disable = %q, want 59", got)
		}
		app.Key("enter")
		if changes != 0 || ends != 0 || color.GetUntracked() != initial {
			t.Fatalf("disabled channel field committed invalid draft: changes=%d ends=%d color=%x", changes, ends, color.GetUntracked())
		}

		// 2) Live channel edits ("99") followed by an out-of-range draft ("999"):
		// disabling discards "999" back to "99" (never clamping to 255) and closes the live edit once.
		app.Post(func() { pickerOff.Set(false) })
		app.Settle()
		app.Select("label:Red", 0, 4)
		app.Type("label:Red", "999")
		if got := app.Find("label:Red").Text; got != "999" {
			t.Fatalf("channel out-of-range draft = %q, want 999", got)
		}
		beforeChanges := changes
		app.Post(func() { pickerOff.Set(true) })
		app.Settle()
		if got := app.Find("label:Red").Text; got != "99" {
			t.Fatalf("channel text after disable of out-of-range draft = %q, want 99", got)
		}
		if changes != beforeChanges || ends != 1 {
			t.Fatalf("after disable of live+out-of-range draft: changes=%d (want %d), ends=%d (want 1)", changes, beforeChanges, ends)
		}
	})

	t.Run("area_and_slider_cancel_drag_drop_focus_and_propagate_picker_disabled", func(t *testing.T) {
		var pickerOff *core.Signal[bool]
		ends := 0
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			pickerOff = core.NewSignal(cx, false)
			return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{
				base.ColorPicker{
					DefaultValue: core.RGB(0x3b82f6),
					Disabled:     pickerOff.Get,
					OnChangeEnd:  func(core.Color, string) { ends++ },
					Children: []core.Node{
						base.ColorArea{
							TestID:     "area",
							Label:      "Saturation",
							PanelClass: "disabled:opacity-50",
							Style:      core.Style{Width: core.Pt(120), Height: core.Pt(120)},
							ThumbStyle: core.Style{Width: core.Pt(12), Height: core.Pt(12)},
						},
						base.ColorSlider{
							TestID:     "hue",
							Label:      "Hue",
							ColorSpace: base.ColorHSB,
							Channel:    base.ChannelHue,
							TrackClass: "disabled:opacity-50",
							Style:      core.Style{Width: core.Pt(120), Height: core.Pt(20)},
							TrackStyle: core.Style{Width: core.Pt(120), Height: core.Pt(20)},
							ThumbStyle: core.Style{Width: core.Pt(12), Height: core.Pt(12)},
						},
					},
				},
			}}
		}, nsgotest.Size(300, 300))

		f := app.Touch("id:area", core.Point{X: 20, Y: 20})
		f.Move(core.Point{X: 60, Y: 60})
		app.Post(func() { pickerOff.Set(true) })
		app.Settle()
		f.Move(core.Point{X: 100, Y: 100})
		f.Lift()
		if ends != 0 {
			t.Fatalf("disabled ColorArea emitted OnChangeEnd %d times, want 0", ends)
		}
		if op := app.Find("id:area").Children[0].Style.Opacity; op != 0.5 {
			t.Fatalf("ColorArea panel opacity while picker disabled = %v, want 0.5", op)
		}
		if op := app.Find("id:hue").Children[0].Style.Opacity; op != 0.5 {
			t.Fatalf("ColorSlider track opacity while picker disabled = %v, want 0.5", op)
		}
	})
}

func TestPaginationEllipsisDisabledStyle(t *testing.T) {
	var disabled, compact *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, true)
		compact = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(80)}, Children: []core.Node{
			base.Pagination{
				TestID:     "pag",
				Page:       func() int { return 5 },
				TotalPages: func() int { return 10 },
				Compact:    compact.Get,
				Disabled:   disabled.Get,
				ItemClass:  "disabled:opacity-50",
				ItemStyle:  core.Style{Width: core.Pt(28), Height: core.Pt(28)},
			},
		}}
	}, nsgotest.Size(400, 80))

	ellipsisViews := func() []*nsgotest.View {
		return []*nsgotest.View{
			app.Find("text:… >> nth=0").Parent,
			app.Find("text:… >> nth=1").Parent,
		}
	}

	for i, e := range ellipsisViews() {
		if e.Style.Opacity != 0.5 {
			t.Fatalf("initial disabled ellipsis[%d] opacity = %v, want 0.5", i, e.Style.Opacity)
		}
		if e.Props.Disabled {
			t.Fatalf("ellipsis[%d] container should project disabled via PartStates without setting accessibility Disabled", i)
		}
	}

	app.Post(func() { disabled.Set(false) })
	app.Settle()
	for i, e := range ellipsisViews() {
		if e.Style.Opacity != 1 {
			t.Fatalf("enabled ellipsis[%d] opacity = %v, want 1", i, e.Style.Opacity)
		}
	}

	app.Post(func() { compact.Set(true); disabled.Set(true) })
	app.Settle()
	app.Post(func() { compact.Set(false) })
	app.Settle()
	for i, e := range ellipsisViews() {
		if e.Style.Opacity != 0.5 {
			t.Fatalf("re-shown disabled ellipsis[%d] opacity = %v, want 0.5", i, e.Style.Opacity)
		}
	}
}

func TestSliderDisabledCancelsDragAndDropsFocus(t *testing.T) {
	var disabled *core.Signal[bool]
	var last base.SliderValue
	changes, ends := 0, 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(80)}, Children: []core.Node{
			base.Slider{
				TestID:         "slider",
				ThumbTestID:    "thumb",
				DefaultValue:   base.SingleValue(20),
				Disabled:       disabled.Get,
				Style:          core.Style{Width: core.Pt(200), Height: core.Pt(32)},
				TrackStyle:     core.Style{Width: core.Pt(200), Height: core.Pt(32)},
				IndicatorStyle: core.Style{Width: core.Pt(200), Height: core.Pt(32)},
				ThumbStyle:     core.Style{Width: core.Pt(16), Height: core.Pt(16)},
				OnChange: func(v base.SliderValue) {
					changes++
					last = v
				},
				OnChangeEnd: func(base.SliderValue) { ends++ },
			},
		}}
	}, nsgotest.Size(240, 80), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Focus thumb and start dragging track.
	app.Focus("id:thumb")
	if !app.Find("id:thumb").Focused {
		t.Fatal("slider thumb did not focus")
	}
	f := app.Touch("id:slider", core.Point{X: 100, Y: 16})
	f.Move(core.Point{X: 120, Y: 16})
	beforeChanges := changes
	beforeVal := last

	// Disable mid-drag: cancels drag without OnChangeEnd, drops thumb focus, unbinds arrow keys.
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	if app.Find("id:thumb").Focused {
		t.Fatal("disabled slider thumb stayed focused")
	}
	f.Move(core.Point{X: 180, Y: 16})
	f.Lift()
	app.Key("right")
	if ends != 0 {
		t.Fatalf("disabled slider emitted OnChangeEnd %d times, want 0", ends)
	}
	if changes != beforeChanges || last != beforeVal {
		t.Fatalf("disabled slider changed after disable: changes %d->%d val %+v->%+v", beforeChanges, changes, beforeVal, last)
	}
}

func TestResizableDisabledCancelsDragClearsHoverAndDropsFocus(t *testing.T) {
	t.Run("panel_group", func(t *testing.T) {
		var disabled *core.Signal[bool]
		var states []base.ResizeHandleState
		var phases []core.GesturePhase
		resizes := 0

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			disabled = core.NewSignal(cx, false)
			return core.View{Style: core.Style{Width: core.Pt(260), Height: core.Pt(120)}, Children: []core.Node{
				base.ResizablePanelGroup{
					TestID:   "group",
					Disabled: disabled.Get,
					Style:    core.Style{Width: core.Pt(240), Height: core.Pt(100)},
					OnResize: func([]core.Points) { resizes++ },
					OnDrag:   func(d base.ResizeDrag) { phases = append(phases, d.Phase) },
					RenderHandle: func(_ *core.Scope, h base.ResizeHandleContext) core.Node {
						states = append(states, h.State)
						return nil
					},
					Panels: []base.ResizablePanel{
						{TestID: "p1", Size: func() core.Points { return 120 }, MinSize: 60},
						{TestID: "p2", MinSize: 60},
					},
				},
			}}
		}, nsgotest.Size(260, 120), nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}))

		// Focus divider via Tab and verify disabling drops focus and unbinds arrow keys.
		app.Key("tab")
		if !app.Find("id:group-handle-0").Focused {
			t.Fatal("desktop divider did not focus on Tab")
		}
		app.Hover("id:group-handle-0")
		if states[len(states)-1] != base.HandleHovered {
			t.Fatalf("hovered state = %v, want hovered", states[len(states)-1])
		}
		app.Post(func() { disabled.Set(true) })
		app.Settle()
		if app.Find("id:group-handle-0").Focused {
			t.Fatal("disabled divider kept keyboard focus")
		}
		if states[len(states)-1] != base.HandleIdle {
			t.Fatalf("disabled state = %v, want idle", states[len(states)-1])
		}
		app.Key("right")
		if resizes != 0 {
			t.Fatalf("disabled divider handled arrow key: resizes=%d", resizes)
		}
		// Hover while disabled is ignored.
		app.HoverOut()
		app.Hover("id:group-handle-0")
		if states[len(states)-1] != base.HandleIdle {
			t.Fatalf("hover while disabled changed state to %v", states[len(states)-1])
		}

		// Re-enable, start a drag, and disable mid-drag: cancels cleanly back to original sizes.
		app.Post(func() { disabled.Set(false) })
		app.Settle()
		f := app.Touch("id:group-handle-0", core.Point{X: 1, Y: 50})
		f.Move(core.Point{X: 31, Y: 50})
		if got := app.Find("id:p1").Frame.Size.Width; got <= 120 {
			t.Fatalf("mid-drag p1 width = %v, want > 120", got)
		}
		app.Post(func() { disabled.Set(true) })
		app.Settle()
		f.Move(core.Point{X: 61, Y: 50})
		f.Lift()
		if got := app.Find("id:p1").Frame.Size.Width; got != 120 {
			t.Fatalf("after disable mid-drag p1 width = %v, want restored 120", got)
		}
		if resizes != 0 {
			t.Fatalf("cancelled drag emitted OnResize %d times, want 0", resizes)
		}
		if len(phases) == 0 || phases[len(phases)-1] != core.GestureCancelled {
			t.Fatalf("drag phases = %v, want trailing GestureCancelled", phases)
		}
	})

	t.Run("standalone_handle", func(t *testing.T) {
		var disabled *core.Signal[bool]
		var lastState base.ResizeHandleState
		var ended []core.Points

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			disabled = core.NewSignal(cx, false)
			return core.View{Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}, Children: []core.Node{
				base.ResizeHandle{
					TestID:        "h",
					Edge:          base.HandleTrailing,
					Thickness:     10,
					Disabled:      disabled.Get,
					OnStateChange: func(s base.ResizeHandleState) { lastState = s },
					OnDragEnd:     func(off core.Points) { ended = append(ended, off) },
				},
			}}
		}, nsgotest.Size(100, 100))

		f := app.Touch("id:h", core.Point{X: 5, Y: 50})
		f.Move(core.Point{X: 25, Y: 50})
		app.Post(func() { disabled.Set(true) })
		app.Settle()
		f.Move(core.Point{X: 45, Y: 50})
		f.Lift()
		if lastState != base.HandleIdle {
			t.Fatalf("standalone handle state after disable = %v, want idle", lastState)
		}
		if len(ended) != 1 || ended[0] != 20 {
			t.Fatalf("standalone handle OnDragEnd = %v, want [20]", ended)
		}
	})
}

func TestOtpInputDisabledBlocksRefFocusEditsAndCaret(t *testing.T) {
	var disabled *core.Signal[bool]
	var ref base.OtpInputRef
	var last string
	changes, completes, blurs := 0, 0, 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		disabled = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(260), Height: core.Pt(80)}, Children: []core.Node{
			base.OtpInput{
				Ref:        &ref,
				TestID:     "otp",
				Label:      "Code",
				Length:     4,
				Disabled:   disabled.Get,
				CaretStyle: core.Style{Width: core.Pt(2), Height: core.Pt(16), Background: core.RGB(0x000000)},
				CellStyle:  core.Style{Width: core.Pt(40), Height: core.Pt(40)},
				OnChange: func(v string) {
					changes++
					last = v
				},
				OnComplete: func(string) { completes++ },
				OnBlur:     func() { blurs++ },
			},
		}}
	}, nsgotest.Size(260, 80))

	app.Post(func() { ref.Focus() })
	app.Settle()
	if !app.Find("label:Code").Focused {
		t.Fatal("OtpInputRef.Focus did not focus enabled input")
	}
	app.Type("label:Code", "12")
	if last != "12" {
		t.Fatalf("code = %q, want 12", last)
	}

	// Disable while focused: drops focus, sets Readonly, emits OnBlur once, hides caret.
	app.Post(func() { disabled.Set(true) })
	app.Settle()
	in := app.Find("label:Code")
	if in.Focused {
		t.Fatal("disabled OtpInput stayed focused")
	}
	if !in.Input.Readonly {
		t.Fatal("disabled OtpInput hidden input is not Readonly")
	}
	if blurs != 1 {
		t.Fatalf("OnBlur count = %d, want 1", blurs)
	}
	// Caret must not be mounted in cell 2 while disabled.
	group := app.Find("id:otp").Children[0]
	if len(group.Children[2].Children) != 0 {
		t.Fatalf("disabled OtpInput still mounted caret in active cell: %d children", len(group.Children[2].Children))
	}

	// OtpInputRef.Focus is a no-op while disabled.
	app.Post(func() { ref.Focus() })
	app.Settle()
	if app.Find("label:Code").Focused {
		t.Fatal("OtpInputRef.Focus focused disabled OtpInput")
	}

	// Re-enable and complete entry.
	app.Post(func() { disabled.Set(false) })
	app.Settle()
	app.Post(func() { ref.Focus() })
	app.Settle()
	if !app.Find("label:Code").Focused {
		t.Fatal("re-enabled OtpInputRef.Focus did not focus")
	}
	app.Type("label:Code", "34")
	if last != "1234" || completes != 1 || changes == 0 {
		t.Fatalf("re-enabled OtpInput failed: last=%q completes=%d changes=%d", last, completes, changes)
	}
}
