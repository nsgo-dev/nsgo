package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestSelect shows the placeholder until a choice, then the chosen
// option's label, selected without a check in the menu it is chosen from.
func TestSelect(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var fruit *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			fruit = core.NewSignal(cx, "")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{TestID: "fruit", Label: "Fruit", Placeholder: "Pick a fruit", Value: fruit.Get, OnChange: fruit.Set,
					Options: []Option[string]{{Value: "apple", Label: "Apple"}, {Value: "pear", Label: "Pear"}}},
			}}
		})
		if !app.Exists("text:Pick a fruit") {
			t.Fatal("no placeholder before a choice")
		}
		app.Press("fruit")
		app.Press("role:option Pear")
		if fruit.Get() != "pear" || !app.Exists("text:Pear") || app.Exists("text:Pick a fruit") {
			t.Fatalf("chose %q, want pear shown in the field", fruit.Get())
		}
		app.Press("fruit")
		if !app.Find("role:option Pear").Props.Selected || app.Find("role:option Apple").Props.Selected {
			t.Fatal("the chosen option's row is not selected")
		}
		if n := len(app.Find("fruit-1").Children); n != 1 {
			t.Fatalf("a row has %d children, want its text, with no check", n)
		}
	})
}

func TestSelectPlaceholderFollowsLocaleInPlace(t *testing.T) {
	var scope *core.Scope
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope = cx
		value := core.NewSignal(cx, "")
		return Select[string]{TestID: "fruit", Options: fruitOptions(), Value: value.Get, OnChange: value.Set,
			PlaceholderFunc: func() string {
				if cx.Env().Locale() == "fr" {
					return "Choisir un fruit"
				}
				return "Pick a fruit"
			}}
	})
	app.Focus("id:fruit")
	field := app.Find("id:fruit")
	placeholder := app.Find(`text:"Pick a fruit"`)
	if !field.Focused || field.Props.Label != "Pick a fruit" {
		t.Fatalf("initial focus = %v, accessible name = %q", field.Focused, field.Props.Label)
	}
	app.Key("Down")
	list := app.Find("role:listbox")
	app.Post(func() { scope.SetLocale("fr") })
	app.Settle()

	after := app.Find("id:fruit")
	if after.ID != field.ID || !after.Focused || after.Props.Label != "Choisir un fruit" {
		t.Fatalf("after changing locale: same field = %v, focus = %v, accessible name = %q", after.ID == field.ID, after.Focused, after.Props.Label)
	}
	if app.Find(`text:"Choisir un fruit"`).ID != placeholder.ID || app.Exists(`text:"Pick a fruit"`) {
		t.Fatal("the existing placeholder did not update in place")
	}
	if app.Find("role:listbox").ID != list.ID {
		t.Fatal("changing the placeholder recreated the open list")
	}
	app.Key("Return")
	app.Find(`text:"Apple"`)
	app.Post(func() { scope.SetLocale("en-US") })
	app.Settle()
	app.Find(`text:"Apple"`)
	if app.Exists(`text:"Pick a fruit"`) || app.Exists(`text:"Choisir un fruit"`) {
		t.Fatal("the placeholder replaced the chosen option's text")
	}
}

func TestSelectPlaceholderDoesNotOverrideExplicitLabel(t *testing.T) {
	headless(t)
	var label, placeholder *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "Dynamic name")
		placeholder = core.NewSignal(cx, "Pick a fruit")
		return core.Group{
			Select[string]{TestID: "static", Label: "Static name", PlaceholderFunc: placeholder.Get},
			Select[string]{TestID: "dynamic", Label: "Unused name", LabelFunc: label.Get, Placeholder: "Old prompt", PlaceholderFunc: placeholder.Get},
		}
	})
	if got := app.Find("id:dynamic").Props.Label; got != "Dynamic name" {
		t.Fatalf("name = %q, want the explicit label function", got)
	}
	app.Post(func() { label.Set(""); placeholder.Set("Choose again") })
	app.Settle()
	if got := app.Find("id:static").Props.Label; got != "Static name" {
		t.Fatalf("name = %q, want the explicit static label", got)
	}
	if got := app.Find("id:dynamic").Props.Label; got != "Choose again" {
		t.Fatalf("name = %q, want the live placeholder after clearing the explicit label", got)
	}
	app.Post(func() { placeholder.Set("") })
	app.Settle()
	if got := app.Find("id:dynamic").Props.Label; got != "" {
		t.Fatalf("name = %q, want no label when both functions are empty", got)
	}
	if app.Exists(`text:"Old prompt"`) || app.Exists(`text:"Choose again"`) {
		t.Fatal("an empty placeholder function did not clear the rendered text")
	}
}

func TestSelectLabelFuncKeepsFocus(t *testing.T) {
	var label *core.Signal[string]
	app, _ := start(t, core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "Language")
		return Select[string]{TestID: "language", LabelFunc: label.Get, Placeholder: "Pick a language"}
	})
	app.Focus("language")
	before := app.Find("language")
	if before.Props.Label != "Language" {
		t.Fatalf("initial label = %q, want Language", before.Props.Label)
	}
	for _, change := range []struct{ label, want string }{{"Langue", "Langue"}, {"", "Pick a language"}} {
		app.Post(func() { label.Set(change.label) })
		app.Settle()
		after := app.Find("language")
		if after.Props.Label != change.want || after.ID != before.ID || !after.Focused {
			t.Fatalf("after setting %q: label = %q, same view = %t, focused = %t", change.label, after.Props.Label, after.ID == before.ID, after.Focused)
		}
	}
}

// TestSelectOptionGroups shows adjacent options of a group under a header that cannot be chosen or focused, and options with no group under none.
func TestSelectOptionGroups(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var selected *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			selected = core.NewSignal(cx, "")
			return Select[string]{TestID: "service", Label: "Service", Value: selected.Get, OnChange: selected.Set,
				Options: []Option[string]{{Value: "one", Label: "One"}, {Value: "two", Label: "Two", Group: "Built in"}, {Value: "three", Label: "Three", Group: "Built in"}, {Value: "four", Label: "Four", Group: "Plugins"}}}
		})
		app.Press("service")
		if n := len(app.Query("role:header")); n != 2 {
			t.Fatalf("%d headers, want Built in and Plugins", n)
		}
		header := app.Find("role:header Plugins")
		if header.Props.Focusable || header.Events.Has(driver.EventPress) {
			t.Fatal("a group's header can be focused or pressed")
		}
		app.Press("role:option Four")
		if selected.Get() != "four" {
			t.Fatalf("selected %q, want four", selected.Get())
		}
	})
}

// TestSelectOptionSlots shows an option's Leading in its row and in the
// field while chosen, and its Trailing only in its row, where a button
// leaves the choice and the menu alone.
func TestSelectOptionSlots(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var sound *core.Signal[string]
		played := ""
		option := func(id string) Option[string] {
			return Option[string]{Value: id, Label: id, Leading: core.View{TestID: "mark-" + id, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}},
				Trailing: IconButton{Icon: lucide.Play, Label: "Play " + id, Size: 24, TestID: "play-" + id, OnPress: func() { played = id }}}
		}
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			sound = core.NewSignal(cx, "bell")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{TestID: "sound", Label: "Sound", Value: sound.Get, OnChange: sound.Set,
					Options: []Option[string]{option("bell"), option("chime")}},
			}}
		})
		if !app.Exists("mark-bell") || app.Exists("mark-chime") || app.Exists("play-bell") {
			t.Fatal("the field does not show just the chosen option's Leading")
		}
		app.Press("sound")
		if !app.Exists("mark-chime") {
			t.Fatal("no Leading in the menu")
		}
		if n := len(app.Find("sound-1").Children); n != 3 {
			t.Fatalf("a row has %d children, want Leading, text and Trailing", n)
		}
		app.Press("play-chime")
		if played != "chime" || sound.Get() != "bell" || !app.Exists("role:option chime") {
			t.Fatalf("played %q with %q chosen, want chime played, bell chosen and the menu open", played, sound.Get())
		}
		app.Press("role:option chime")
		if sound.Get() != "chime" || !app.Exists("mark-chime") || app.Exists("mark-bell") {
			t.Fatalf("chose %q, want chime's Leading in the field", sound.Get())
		}
	})
}

func TestSelectAutoWidthTriggerAndPopupStyle(t *testing.T) {
	headless(t)

	t.Run("FitContent trigger opens wide enough for long options and updates across selections", func(t *testing.T) {
		var model *core.Signal[string]
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			model = core.NewSignal(cx, "low")
			return core.View{Style: core.Style{Padding: core.All(16), AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{
					TestID:   "effort",
					Label:    "Effort",
					Value:    model.Get,
					OnChange: model.Set,
					Style:    core.Style{Width: core.FitContent},
					Options: []Option[string]{
						{Value: "low", Label: "低"},
						{Value: "default", Label: "Default"},
						{Value: "extended", Label: "Claude Sonnet 4.5 (Extended Thinking)"},
					},
				},
			}}
		})

		narrowTrigger := app.Find("id:effort").Bounds().Size.Width
		if narrowTrigger >= 140 {
			t.Fatalf("FitContent trigger for short label is %v wide, expected narrow trigger", narrowTrigger)
		}

		app.Press("id:effort")
		popup := app.Find("role:listbox").Parent.Bounds()
		if popup.Size.Width <= narrowTrigger {
			t.Fatalf("popup width %v did not exceed narrow trigger width %v", popup.Size.Width, narrowTrigger)
		}
		longRow := app.Find("id:effort-2").Bounds()
		if longRow.Size.Width <= narrowTrigger {
			t.Fatalf("long option row width %v did not exceed narrow trigger width %v", longRow.Size.Width, narrowTrigger)
		}

		// Choosing the long option widens the trigger, and switching back to the
		// short option shrinks the trigger while reopening still widens the popup.
		app.Press("id:effort-2")
		wideTrigger := app.Find("id:effort").Bounds().Size.Width
		if wideTrigger <= narrowTrigger {
			t.Fatalf("trigger width %v did not widen after selecting long option (was %v)", wideTrigger, narrowTrigger)
		}
		app.Press("id:effort")
		app.Press("id:effort-0")
		if back := app.Find("id:effort").Bounds().Size.Width; back != narrowTrigger {
			t.Fatalf("trigger width %v did not return to %v after reselecting short option", back, narrowTrigger)
		}
		app.Press("id:effort")
		if reopened := app.Find("role:listbox").Parent.Bounds().Size.Width; reopened < popup.Size.Width {
			t.Fatalf("reopened popup width %v < original %v", reopened, popup.Size.Width)
		}
	})

	t.Run("FitContent trigger with short options stays compact rather than forcing 180pt", func(t *testing.T) {
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			v := core.NewSignal(cx, "low")
			return core.View{Style: core.Style{Padding: core.All(16), AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{
					TestID:   "level",
					Label:    "Level",
					Value:    v.Get,
					OnChange: v.Set,
					Style:    core.Style{Width: core.FitContent},
					Options: []Option[string]{
						{Value: "low", Label: "低"},
						{Value: "mid", Label: "中"},
						{Value: "high", Label: "高"},
					},
				},
			}}
		})

		triggerW := app.Find("id:level").Bounds().Size.Width
		app.Press("id:level")
		popupW := app.Find("role:listbox").Parent.Bounds().Size.Width
		if popupW < triggerW || popupW >= 180 {
			t.Fatalf("compact select popup width = %v, want in [%v, 180)", popupW, triggerW)
		}
	})

	t.Run("Searchable FitContent select does not squeeze search input", func(t *testing.T) {
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			v := core.NewSignal(cx, "off")
			return core.View{Style: core.Style{Padding: core.All(16), AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{
					TestID:            "mode",
					Label:             "Mode",
					Value:             v.Get,
					OnChange:          v.Set,
					Searchable:        true,
					SearchPlaceholder: "Filter modes",
					Style:             core.Style{Width: core.FitContent},
					Options: []Option[string]{
						{Value: "off", Label: "Off"},
						{Value: "default", Label: "Default"},
						{Value: "medium", Label: "Medium"},
					},
				},
			}}
		})

		triggerW := app.Find("id:mode").Bounds().Size.Width
		app.Press("id:mode")
		searchW := app.Find("role:textbox").Bounds().Size.Width
		if searchW < 160 || searchW <= triggerW {
			t.Fatalf("search input width = %v (trigger %v), want >= 160 and wider than trigger", searchW, triggerW)
		}
		openedW := app.Find("role:textbox").Parent.Bounds().Size.Width
		app.Type("role:textbox", "zzz")
		if afterW := app.Find("role:textbox").Parent.Bounds().Size.Width; afterW < openedW {
			t.Fatalf("searchable popup shrank from %v to %v when empty", openedW, afterW)
		}
	})

	t.Run("PopupStyle configures MinWidth and Width while respecting trigger floor and sheets", func(t *testing.T) {
		many := make([]Option[int], 200)
		for i := range many {
			many[i] = Option[int]{Value: i, Label: "Opt"}
		}
		many[180].Label = "Very Long Virtualized Option Below The Fold"

		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			v := core.NewSignal(cx, 0)
			return core.View{Style: core.Style{Padding: core.All(16), AlignItems: core.AlignStart, Gap: 8}, Children: []core.Node{
				Select[int]{
					TestID:     "virtual-min",
					Label:      "Virtual",
					Value:      v.Get,
					OnChange:   v.Set,
					Searchable: true,
					Style:      core.Style{Width: core.FitContent},
					PopupStyle: core.Style{MinWidth: core.Pt(260)},
					Options:    many,
				},
				Select[int]{
					TestID:     "fixed-width",
					Label:      "Fixed",
					Value:      v.Get,
					OnChange:   v.Set,
					Style:      core.Style{Width: core.FitContent},
					PopupStyle: core.Style{Width: core.Pt(220)},
					Options:    many[:3],
				},
				Select[int]{
					TestID:     "wide-trigger",
					Label:      "Wide",
					Value:      v.Get,
					OnChange:   v.Set,
					Style:      core.Style{Width: core.Pt(280)},
					PopupStyle: core.Style{MinWidth: core.Pt(160)},
					Options:    many[:3],
				},
			}}
		})

		app.Press("id:virtual-min")
		if w := app.Find("role:listbox").Parent.Bounds().Size.Width; w < 260 {
			t.Fatalf("virtualized popup width = %v, want >= 260 from PopupStyle.MinWidth", w)
		}
		app.Key("Escape")
		app.Settle()

		app.Press("id:fixed-width")
		if w := app.Find("role:listbox").Parent.Bounds().Size.Width; w != 220 {
			t.Fatalf("fixed popup width = %v, want 220 from PopupStyle.Width", w)
		}
		app.Key("Escape")
		app.Settle()

		app.Press("id:wide-trigger")
		if w := app.Find("role:listbox").Parent.Bounds().Size.Width; w < 280 {
			t.Fatalf("wide trigger popup width = %v, want >= 280 (trigger width floor)", w)
		}
	})

	t.Run("right-edge FitContent select aligns cleanly and stays inside viewport", func(t *testing.T) {
		for _, align := range []core.Align{core.AlignStart, core.AlignEnd} {
			app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
				SetAdapt(cx, Adapt{})
				v := core.NewSignal(cx, "low")
				return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pt(300), AlignItems: core.AlignEnd, Padding: core.Edges{Top: 120, Right: 16}}, Children: []core.Node{
					Select[string]{
						TestID:     "right-select",
						Label:      "Right",
						Value:      v.Get,
						OnChange:   v.Set,
						Align:      align,
						Style:      core.Style{Width: core.FitContent, AlignSelf: core.AlignEnd},
						PopupStyle: core.Style{MinWidth: core.Pt(220)},
						Options: []Option[string]{
							{Value: "low", Label: "低"},
							{Value: "long", Label: "A longer right-aligned option"},
						},
					},
				}}
			}, nsgotest.Size(400, 400))

			trigger := app.Find("id:right-select").Bounds()
			app.Press("id:right-select")
			popup := app.Find("role:listbox").Parent.Bounds()
			if popup.Size.Width < 220 {
				t.Fatalf("align %v: popup width = %v, want >= 220", align, popup.Size.Width)
			}
			if popup.Origin.X < 8 || popup.Origin.X+popup.Size.Width > 392 {
				t.Fatalf("align %v: popup %v exceeded viewport margin [8, 392]", align, popup)
			}
			if align == core.AlignEnd {
				if got, want := popup.Origin.X+popup.Size.Width, trigger.Origin.X+trigger.Size.Width; got != want {
					t.Fatalf("AlignEnd popup right %v != trigger right %v", got, want)
				}
			}
		}
	})

	t.Run("Compact sheet ignores PopupStyle width constraints", func(t *testing.T) {
		app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
			SetAdapt(cx, Adapt{Compact: CompactOn})
			v := core.NewSignal(cx, "low")
			return Select[string]{
				TestID:     "sheet-select",
				Label:      "Sheet",
				Value:      v.Get,
				OnChange:   v.Set,
				Style:      core.Style{Width: core.FitContent},
				PopupStyle: core.Style{Width: core.Pt(180)},
				Options:    []Option[string]{{Value: "low", Label: "低"}, {Value: "high", Label: "High"}},
			}
		})

		app.Press("id:sheet-select")
		sheet := app.Find("role:listbox").Parent.Bounds()
		if sheet.Size.Width < 300 {
			t.Fatalf("compact sheet width = %v, expected full window width rather than PopupStyle.Width", sheet.Size.Width)
		}
	})

	t.Run("Compact searchable sheet adapts to KeyboardHeight", func(t *testing.T) {
		e := phoneEnv
		e.SafeArea = core.Edges{Top: 47, Bottom: 34}
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			v := core.NewSignal(cx, "low")
			return Select[string]{
				TestID:     "sheet-select",
				Label:      "Sheet",
				Searchable: true,
				Value:      v.Get,
				OnChange:   v.Set,
				Options:    []Option[string]{{Value: "low", Label: "Low"}, {Value: "high", Label: "High"}},
			}
		})

		app.Press("id:sheet-select")
		list := app.Find("role:listbox")
		sheet := list.Parent.Bounds()
		if got := sheet.Origin.Y + sheet.Size.Height; got != 844 {
			t.Fatalf("initial select sheet bottom = %v, want 844", got)
		}
		if below := sheet.Origin.Y + sheet.Size.Height - (list.Bounds().Origin.Y + list.Bounds().Size.Height); below != 34+8 {
			t.Fatalf("select sheet bottom padding without keyboard = %v, want 42", below)
		}

		kb := e
		kb.KeyboardHeight = 300
		app.SetEnvironment(kb)
		list = app.Find("role:listbox")
		sheet = list.Parent.Bounds()
		if got := sheet.Origin.Y + sheet.Size.Height; got != 544 {
			t.Fatalf("raised select sheet bottom = %v, want 544", got)
		}
		if below := sheet.Origin.Y + sheet.Size.Height - (list.Bounds().Origin.Y + list.Bounds().Size.Height); below != 8 {
			t.Fatalf("select sheet bottom padding with keyboard = %v, want 8 (no SafeArea.Bottom duplication)", below)
		}
	})
}
