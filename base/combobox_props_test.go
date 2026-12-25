package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestComboboxAutoFocus(t *testing.T) {
	var queries []string
	var show *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			core.Input{TestID: "other", Label: "Search", AutoFocus: true, Style: core.Style{Width: core.Pt(160), Height: core.Pt(30)}},
			core.Show{When: show.Get, Then: func(*core.Scope) core.Node {
				return base.Combobox{
					TestID:    "combo",
					Label:     "Fruit",
					AutoFocus: true,
					Items: func() []base.SelectItem {
						return []base.SelectItem{{Value: "lime", Title: "Lime"}, {Value: "lemon", Title: "Lemon"}}
					},
					OnQueryChange: func(q string) { queries = append(queries, q) },
					Style:         core.Style{Width: core.Pt(180), Height: core.Pt(32)},
					InputStyle:    core.Style{FlexGrow: 1, Height: core.Pt(30)},
					ItemStyle:     core.Style{Height: core.Pt(28)},
				}
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))
	if !app.Find("id:other").Focused {
		t.Fatal("initial input did not take AutoFocus")
	}
	app.Post(func() { show.Set(true) })
	app.Settle()
	if !app.Find("role:combobox").Focused {
		t.Fatal("mounted Combobox with AutoFocus did not take focus")
	}
	if app.Find("id:other").Focused {
		t.Fatal("previous input kept focus after Combobox mounted with AutoFocus")
	}
	app.Type("role:combobox", "li")
	if len(queries) == 0 || queries[len(queries)-1] != "li" {
		t.Fatalf("queries = %v, want last query \"li\"", queries)
	}
}

func TestComboboxNoFilterAndLoading(t *testing.T) {
	var itemsSig *core.Signal[[]base.SelectItem]
	var loadingSig *core.Signal[bool]
	var querySig *core.Signal[*string]
	var chosen []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		itemsSig = core.NewSignalFunc(cx, []base.SelectItem{
			{Value: "a", Title: "Alpha"},
			{Value: "b", Title: "Beta"},
		}, slices.Equal)
		loadingSig = core.NewSignal(cx, false)
		querySig = core.NewSignal[*string](cx, nil)
		return base.Combobox{
			TestID:        "combo",
			Label:         "Server search",
			NoFilter:      true,
			Loading:       loadingSig.Get,
			Items:         itemsSig.Get,
			Query:         querySig.Get,
			OnChange:      func(v []string) { chosen = v },
			Empty:         core.Text{Content: "No results"},
			Style:         core.Style{Width: core.Pt(200), Height: core.Pt(32)},
			InputStyle:    core.Style{FlexGrow: 1, Height: core.Pt(30)},
			PopupStyle:    core.Style{Width: core.Pt(200)},
			ItemStyle:     core.Style{Height: core.Pt(28)},
			TriggerButton: core.Text{Content: "v"},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))

	// Typing a non-matching query still shows all items when NoFilter is true,
	// and highlights the first enabled item.
	app.Type("role:combobox", "zzz")
	if app.Query("role:option Alpha") == nil || app.Query("role:option Beta") == nil {
		t.Fatal("NoFilter hid items whose titles did not match the query")
	}
	app.Key("enter")
	if !slices.Equal(chosen, []string{"a"}) {
		t.Fatalf("chosen = %v, want [a] (first enabled item highlighted)", chosen)
	}

	// Controlled query update while open re-highlights the first enabled item.
	app.Press("role:button")
	app.Key("down")
	q := "server"
	app.Post(func() { querySig.Set(&q) })
	app.Settle()
	app.Key("enter")
	if !slices.Equal(chosen, []string{"a"}) {
		t.Fatalf("after controlled query change, chosen = %v, want [a]", chosen)
	}

	// Empty list shows Empty when not loading, hides Empty and marks listbox Busy while loading.
	app.Post(func() {
		itemsSig.Set(nil)
		loadingSig.Set(true)
	})
	app.Settle()
	app.Press("role:button")
	listbox := app.FindMounted("role:listbox")
	if !listbox.Props.Busy {
		t.Fatal("listbox is not marked Busy while Loading is true")
	}
	if app.Query("text:No results") != nil {
		t.Fatal("Empty showed while Loading is true")
	}
	app.Post(func() { loadingSig.Set(false) })
	app.Settle()
	if app.FindMounted("role:listbox").Props.Busy {
		t.Fatal("listbox stayed Busy after Loading turned false")
	}
	if app.Query("text:No results") == nil {
		t.Fatal("Empty did not show after Loading turned false with no items")
	}
}

func TestComboboxRefFocusDesktopDisabledAndTouch(t *testing.T) {
	t.Run("desktop focuses input without opening list", func(t *testing.T) {
		var ref base.ComboboxRef
		var opens []bool
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return base.Combobox{
				Ref:          &ref,
				TestID:       "combo",
				Label:        "Fruit",
				Items:        func() []base.SelectItem { return []base.SelectItem{{Value: "apple", Title: "Apple"}} },
				OnOpenChange: func(open bool, _ base.Reason) { opens = append(opens, open) },
				Style:        core.Style{Width: core.Pt(180), Height: core.Pt(32)},
				InputStyle:   core.Style{FlexGrow: 1, Height: core.Pt(30)},
				ItemStyle:    core.Style{Height: core.Pt(28)},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))
		app.Post(ref.Focus)
		app.Settle()
		if !app.Find("role:combobox").Focused {
			t.Fatal("ref.Focus did not focus the combobox input")
		}
		if len(opens) != 0 || app.Query("role:listbox") != nil {
			t.Fatalf("ref.Focus opened the list: opens=%v", opens)
		}
		app.Key("down")
		if app.Query("role:listbox") == nil {
			t.Fatal("Down did not open the focused combobox")
		}
	})

	t.Run("disabled stays unfocused", func(t *testing.T) {
		var ref base.ComboboxRef
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return base.Combobox{
				Ref:        &ref,
				Disabled:   func() bool { return true },
				Label:      "Fruit",
				Items:      func() []base.SelectItem { return []base.SelectItem{{Value: "apple", Title: "Apple"}} },
				Style:      core.Style{Width: core.Pt(180), Height: core.Pt(32)},
				InputStyle: core.Style{FlexGrow: 1, Height: core.Pt(30)},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))
		app.Post(ref.Focus)
		app.Settle()
		if app.Find("role:combobox").Focused {
			t.Fatal("ref.Focus focused a disabled combobox")
		}
	})

	t.Run("touch focuses input without opening list and subsequent tap opens", func(t *testing.T) {
		var ref base.ComboboxRef
		var opens []bool
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{Children: []core.Node{
				core.Input{TestID: "other", Label: "Other", Style: core.Style{Width: core.Pt(180), Height: core.Pt(30)}},
				base.Combobox{
					Ref:          &ref,
					TestID:       "combo",
					Label:        "Fruit",
					Items:        func() []base.SelectItem { return []base.SelectItem{{Value: "apple", Title: "Apple"}} },
					OnOpenChange: func(open bool, _ base.Reason) { opens = append(opens, open) },
					Style:        core.Style{Width: core.Pt(180), Height: core.Pt(32)},
					InputStyle:   core.Style{FlexGrow: 1, Height: core.Pt(30)},
					ItemStyle:    core.Style{Height: core.Pt(28)},
				},
			}}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, HardwareKeyboard: false}))
		app.Post(ref.Focus)
		app.Settle()
		if !app.Find("role:combobox").Focused {
			t.Fatal("ref.Focus did not focus the combobox input on phone")
		}
		if len(opens) != 0 || app.Query("role:listbox") != nil {
			t.Fatalf("ref.Focus opened the list on phone: opens=%v", opens)
		}
		// Move focus away, then focus by user interaction: now the list opens.
		app.Focus("id:other")
		app.Focus("role:combobox")
		if app.Query("role:listbox") == nil || !slices.Equal(opens, []bool{true}) {
			t.Fatalf("subsequent tap/focus did not open the list on phone: opens=%v", opens)
		}
	})
}

func TestComboboxClearButtonStaysClosedOnTouchAndFocusesOnDesktop(t *testing.T) {
	t.Run("phone stays closed and unfocused on clear", func(t *testing.T) {
		var opens []bool
		var val *core.Signal[[]string]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			val = core.NewSignalFunc(cx, []string{"apple"}, slices.Equal[[]string])
			return base.Combobox{
				Label:            "Fruit",
				Cleanable:        true,
				ClearButton:      core.Text{Content: "Clear"},
				ClearButtonLabel: "Clear",
				Value:            val.Get,
				OnChange:         val.Set,
				OnOpenChange:     func(open bool, _ base.Reason) { opens = append(opens, open) },
				Items:            func() []base.SelectItem { return []base.SelectItem{{Value: "apple", Title: "Apple"}} },
				Style:            core.Style{Width: core.Pt(200), Height: core.Pt(32)},
				InputStyle:       core.Style{FlexGrow: 1, Height: core.Pt(30)},
				ClearButtonStyle: core.Style{Width: core.Pt(32), Height: core.Pt(32)},
				ItemStyle:        core.Style{Height: core.Pt(28)},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, HardwareKeyboard: false}))

		app.Press("role:button Clear")
		if len(val.GetUntracked()) != 0 {
			t.Fatalf("value = %v, want cleared", val.GetUntracked())
		}
		if len(opens) != 0 || app.Query("role:listbox") != nil {
			t.Fatalf("clear button opened list on phone: opens=%v", opens)
		}
		if app.Find("role:combobox").Focused {
			t.Fatal("clear button focused input on phone")
		}
		// Tapping/focusing the input afterwards still opens the list.
		app.Focus("role:combobox")
		if app.Query("role:listbox") == nil {
			t.Fatal("focusing input after clear did not open list on phone")
		}
	})

	t.Run("desktop focuses input on clear", func(t *testing.T) {
		var opens []bool
		var val *core.Signal[[]string]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			val = core.NewSignalFunc(cx, []string{"apple"}, slices.Equal[[]string])
			return base.Combobox{
				Label:            "Fruit",
				Cleanable:        true,
				ClearButton:      core.Text{Content: "Clear"},
				ClearButtonLabel: "Clear",
				Value:            val.Get,
				OnChange:         val.Set,
				OnOpenChange:     func(open bool, _ base.Reason) { opens = append(opens, open) },
				Items:            func() []base.SelectItem { return []base.SelectItem{{Value: "apple", Title: "Apple"}} },
				Style:            core.Style{Width: core.Pt(200), Height: core.Pt(32)},
				InputStyle:       core.Style{FlexGrow: 1, Height: core.Pt(30)},
				ClearButtonStyle: core.Style{Width: core.Pt(32), Height: core.Pt(32)},
				ItemStyle:        core.Style{Height: core.Pt(28)},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, HardwareKeyboard: true}))

		app.Press("role:button Clear")
		if len(val.GetUntracked()) != 0 {
			t.Fatalf("value = %v, want cleared", val.GetUntracked())
		}
		if !app.Find("role:combobox").Focused {
			t.Fatal("clear button did not focus input on desktop")
		}
		if len(opens) != 0 {
			t.Fatalf("clear button opened list on desktop: opens=%v", opens)
		}
	})
}
