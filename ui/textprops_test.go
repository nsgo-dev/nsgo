package ui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

func TestControlTextFuncsKeepFocus(t *testing.T) {
	headless(t)
	var scope *core.Scope
	var busy *core.Signal[bool]
	var text, override *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope, busy = cx, core.NewSignal(cx, false)
		text, override = core.NewSignal(cx, "Copy"), core.NewSignal(cx, "")
		titles := func() string {
			if cx.Env().Locale() == "fr" {
				return "Titres"
			}
			return "Titles"
		}
		return core.View{Children: []core.Node{
			Button{TextFunc: text.Get, LabelFunc: override.Get, Busy: busy.Get, BusyLabel: "Copying", TestID: "copy",
				OnPress: func() { text.Set("Copied") }},
			Checkbox{TextFunc: titles, HintFunc: titles, TestID: "check"},
			base.Button{HintFunc: titles, TestID: "hinted"},
			Progress{LabelFunc: titles, TestID: "progress"},
			Popover{Trigger: Button{TextFunc: titles}, TestID: "popover"},
			Tabs[int]{LabelFunc: titles, TestID: "tabs", Options: []Option[int]{{LabelFunc: titles, TestID: "tab"}}},
			Select[int]{Label: "Options", TestID: "select", Value: func() int { return 1 },
				Options: []Option[int]{{Value: 1, LabelFunc: titles}}},
		}}
	})
	app.Focus("copy")
	button := app.Find("copy")
	buttonID, textID := button.ID, button.Children[0].Children[0].Children[0].Children[0].ID
	app.Key("space")
	button = app.Find("copy")
	if button.ID != buttonID || button.Props.Label != "Copied" || !button.Focused {
		t.Fatalf("button after activation = %+v, want its original focused view labeled Copied", button.Props)
	}
	restingText := button.Children[0].Children[0].Children[0].Children[0]
	if restingText.ID != textID || restingText.Text != "Copied" {
		t.Fatalf("resting text = %q on %v, want Copied on %v", restingText.Text, restingText.ID, textID)
	}
	app.Post(func() { busy.Set(true); override.Set("Copy to clipboard") })
	app.Settle()
	if app.Find("copy").Props.Label != "Copying" {
		t.Fatal("busy label did not override the resting label")
	}
	app.Post(func() { busy.Set(false) })
	app.Settle()
	if button = app.Find("copy"); button.ID != buttonID || button.Props.Label != "Copy to clipboard" || !button.Focused {
		t.Fatalf("button after busy state = %+v, want its original focused view with explicit label", button.Props)
	}

	app.Focus("tab")
	tab, list := app.Find("tab"), app.Find("tabs")
	tabID, listID, indicatorID := tab.ID, list.ID, list.Children[0].ID
	checkID, popoverID := app.Find("check").ID, app.Find("popover").ID
	app.Post(func() { scope.SetLocale("fr") })
	app.Settle()
	if tab = app.Find("tab"); tab.ID != tabID || tab.Props.Label != "Titres" || tab.Children[0].Text != "Titres" || !tab.Props.Selected || !tab.Focused {
		t.Fatalf("tab after translation = %+v, want its original focused and selected view", tab.Props)
	}
	if list = app.Find("tabs"); list.ID != listID || list.Props.Label != "Titres" || list.Children[0].ID != indicatorID {
		t.Fatal("translating the tab remounted the list or its indicator")
	}
	check := app.Find("check")
	if check.ID != checkID || check.Props.Label != "Titres" || check.Props.Hint != "Titres" || check.Children[1].Text != "Titres" {
		t.Fatalf("checkbox after translation = %+v", check.Props)
	}
	if pop := app.Find("popover"); pop.ID != popoverID || pop.Props.Label != "Titres" {
		t.Fatalf("popover after translation = %+v", pop.Props)
	}
	if app.Find("progress").Props.Label != "Titres" || app.FindMounted("id:hinted").Props.Hint != "Titres" {
		t.Fatal("the progress label or base button hint did not follow the locale")
	}
	app.Press("select")
	if row := app.Find("role:option Titres"); row.Props.Label != "Titres" {
		t.Fatalf("option after translation = %+v", row.Props)
	}
	app.Key("Escape")
	app.Focus("check")
	app.Post(func() { scope.SetLocale("en") })
	app.Settle()
	if check = app.Find("check"); check.ID != checkID || !check.Focused || check.Props.Label != "Titles" {
		t.Fatalf("locale change lost the focused checkbox or its label: %+v", check.Props)
	}
}

func TestSwitchLabelFuncOnNativeAndDrawnViews(t *testing.T) {
	headless(t)
	for _, os := range []core.OS{core.OSMacOS, core.OSWindows} {
		var label *core.Signal[string]
		app, _ := start(t, core.Environment{OS: os, Idiom: core.IdiomDesktop}, func(cx *core.Scope) core.Node {
			label = core.NewSignal(cx, "Wi-Fi")
			SetAdapt(cx, Adapt{System: SystemOn})
			return Switch{Checked: func() bool { return false }, LabelFunc: label.Get, TestID: "radio"}
		})
		before := app.FindMounted("id:radio").ID
		app.Post(func() { label.Set("Réseau sans fil") })
		app.Settle()
		if after := app.FindMounted("id:radio"); after.ID != before || after.Props.Label != "Réseau sans fil" {
			t.Fatalf("%v: switch label = %q on %v, want new label on %v", os, after.Props.Label, after.ID, before)
		}
	}
}

func TestBaseSliderStartLabelFuncFallsBack(t *testing.T) {
	headless(t)
	var startLabel *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		startLabel = core.NewSignal(cx, "Start")
		return base.Slider{Value: func() base.SliderValue { return base.RangeValue(20, 60) }, Label: "Range", StartLabelFunc: startLabel.Get,
			StartThumbTestID: "start", ThumbTestID: "end",
			Style:      core.Style{Width: core.Pt(210), Height: core.Pt(40)},
			TrackStyle: core.Style{Height: core.Pct(100)}, ThumbStyle: core.Style{Width: core.Pt(16), Height: core.Pt(16)}}
	})
	app.Focus("start")
	before := app.Find("start").ID
	if initial := app.Find("start").Props.Label; initial != "Start" {
		t.Fatalf("start name = %q, want Start", initial)
	}
	app.Post(func() { startLabel.Set("") })
	app.Settle()
	if after := app.Find("start"); after.ID != before || !after.Focused || after.Props.Label != "Range" {
		t.Fatalf("start after an empty label = %+v, focused %v", after.Props, after.Focused)
	}
}

func TestRadioAndGroupTextFuncsKeepFocus(t *testing.T) {
	headless(t)
	var scope *core.Scope
	var override, extra *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope = cx
		override = core.NewSignal(cx, "")
		extra = core.NewSignal(cx, "Static override")
		groupLabel := func() string {
			if cx.Env().Locale() == "fr" {
				return "Forfait"
			}
			return "Plan"
		}
		optionText := func() string {
			if cx.Env().Locale() == "fr" {
				return "Annuel"
			}
			return "Annual"
		}
		optionHint := func() string {
			if cx.Env().Locale() == "fr" {
				return "Facturation annuelle"
			}
			return "Billed yearly"
		}
		return RadioGroup{TestID: "group", LabelFunc: groupLabel, Children: []core.Node{
			Radio{TestID: "radio-dynamic", Checked: func() bool { return true },
				Text: "Fallback text", TextFunc: optionText,
				Label: "Ignored label", LabelFunc: override.Get,
				HintFunc: optionHint},
			Radio{TestID: "radio-text-fallback", Checked: func() bool { return false },
				Text: "Monthly", LabelFunc: extra.Get},
		}}
	})

	groupBefore := app.Find("group")
	radioBefore := app.Find("radio-dynamic")
	textBefore := radioBefore.Children[1]
	app.Focus("radio-dynamic")

	if groupBefore.Props.Label != "Plan" {
		t.Fatalf("initial group label = %q, want Plan", groupBefore.Props.Label)
	}
	if textBefore.Text != "Annual" || radioBefore.Props.Label != "Annual" || radioBefore.Props.Hint != "Billed yearly" {
		t.Fatalf("initial radio text=%q label=%q hint=%q", textBefore.Text, radioBefore.Props.Label, radioBefore.Props.Hint)
	}
	if fallback := app.Find("radio-text-fallback"); fallback.Props.Label != "Static override" {
		t.Fatalf("initial explicit LabelFunc = %q, want Static override", fallback.Props.Label)
	}

	app.Post(func() {
		scope.SetLocale("fr")
		extra.Set("")
	})
	app.Settle()

	groupAfter := app.Find("group")
	if groupAfter.ID != groupBefore.ID || groupAfter.Props.Label != "Forfait" {
		t.Fatalf("group after locale change = %+v on %v, want Forfait on %v", groupAfter.Props, groupAfter.ID, groupBefore.ID)
	}
	radioAfter := app.Find("radio-dynamic")
	if radioAfter.ID != radioBefore.ID || !radioAfter.Focused {
		t.Fatalf("radio lost identity or focus: id=%v (was %v) focused=%v", radioAfter.ID, radioBefore.ID, radioAfter.Focused)
	}
	if radioAfter.Children[1].ID != textBefore.ID || radioAfter.Children[1].Text != "Annuel" {
		t.Fatalf("radio visible text = %q on %v, want Annuel on %v", radioAfter.Children[1].Text, radioAfter.Children[1].ID, textBefore.ID)
	}
	if radioAfter.Props.Label != "Annuel" || radioAfter.Props.Hint != "Facturation annuelle" {
		t.Fatalf("radio after locale change: label=%q hint=%q", radioAfter.Props.Label, radioAfter.Props.Hint)
	}
	if fallback := app.Find("radio-text-fallback"); fallback.Props.Label != "Monthly" {
		t.Fatalf("empty LabelFunc fallback = %q, want Monthly", fallback.Props.Label)
	}

	app.Post(func() { override.Set("Abonnement annuel") })
	app.Settle()
	radioOverride := app.Find("radio-dynamic")
	if radioOverride.ID != radioBefore.ID || !radioOverride.Focused || radioOverride.Props.Label != "Abonnement annuel" || radioOverride.Children[1].Text != "Annuel" {
		t.Fatalf("radio after LabelFunc override = label:%q text:%q focused:%v", radioOverride.Props.Label, radioOverride.Children[1].Text, radioOverride.Focused)
	}
}

func TestToggleButtonTextAndLabelFuncsKeepFocus(t *testing.T) {
	headless(t)
	var scope *core.Scope
	var override *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope = cx
		override = core.NewSignal(cx, "")
		word := func() string {
			if cx.Env().Locale() == "fr" {
				return "Gras"
			}
			return "Bold"
		}
		return core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
			ToggleButton{TestID: "toggle", TextFunc: word, LabelFunc: override.Get, Icon: lucide.Bold},
			ToggleButton{TestID: "toggle-icon", Icon: lucide.Italic, LabelFunc: word},
		}}
	})

	btnBefore := app.Find("toggle")
	faceBefore := btnBefore.Children[0]
	textBefore := faceBefore.Children[1]
	iconOnlyBefore := app.Find("toggle-icon")
	app.Focus("toggle")

	if textBefore.Text != "Bold" || btnBefore.Props.Label != "Bold" {
		t.Fatalf("initial toggle text=%q label=%q, want Bold", textBefore.Text, btnBefore.Props.Label)
	}
	if faceBefore.Frame.Size.Width <= ButtonHeight {
		t.Fatalf("icon+TextFunc toggle width = %v, want wider than square icon-only %v", faceBefore.Frame.Size.Width, ButtonHeight)
	}
	if iconOnlyBefore.Props.Label != "Bold" {
		t.Fatalf("initial icon-only toggle label = %q, want Bold", iconOnlyBefore.Props.Label)
	}

	app.Post(func() { scope.SetLocale("fr") })
	app.Settle()

	btnAfter := app.Find("toggle")
	textAfter := btnAfter.Children[0].Children[1]
	if btnAfter.ID != btnBefore.ID || !btnAfter.Focused {
		t.Fatalf("toggle lost identity or focus: id=%v (was %v) focused=%v", btnAfter.ID, btnBefore.ID, btnAfter.Focused)
	}
	if textAfter.ID != textBefore.ID || textAfter.Text != "Gras" || btnAfter.Props.Label != "Gras" {
		t.Fatalf("toggle after locale change: text=%q (id %v vs %v) label=%q", textAfter.Text, textAfter.ID, textBefore.ID, btnAfter.Props.Label)
	}
	if iconAfter := app.Find("toggle-icon"); iconAfter.ID != iconOnlyBefore.ID || iconAfter.Props.Label != "Gras" {
		t.Fatalf("icon-only toggle after locale change: label=%q id=%v (was %v)", iconAfter.Props.Label, iconAfter.ID, iconOnlyBefore.ID)
	}

	app.Post(func() { override.Set("Mettre en gras") })
	app.Settle()
	btnOverride := app.Find("toggle")
	if btnOverride.ID != btnBefore.ID || !btnOverride.Focused || btnOverride.Props.Label != "Mettre en gras" || btnOverride.Children[0].Children[1].Text != "Gras" {
		t.Fatalf("toggle after LabelFunc override: label=%q text=%q focused=%v", btnOverride.Props.Label, btnOverride.Children[0].Children[1].Text, btnOverride.Focused)
	}
}

func TestNavHeaderBackLabelFuncUpdatesInPlace(t *testing.T) {
	headless(t)
	var scope *core.Scope
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope = cx
		title := func() string {
			if cx.Env().Locale() == "ja" {
				return "設定"
			}
			return "Settings"
		}
		back := func() string {
			if cx.Env().Locale() == "ja" {
				return "戻る"
			}
			return "Back"
		}
		return NavHeader{TestID: "header", TitleFunc: title, OnBack: func() {}, BackLabelFunc: back}
	})

	backBefore := app.Find("role:button Back")
	backID := backBefore.ID
	app.Hover("role:button Back")
	app.Advance(600 * time.Millisecond)
	app.Find("text:Back")

	app.Post(func() { scope.SetLocale("ja") })
	app.Settle()

	backAfter := app.Find("role:button 戻る")
	if backAfter.ID != backID || backAfter.Props.Label != "戻る" {
		t.Fatalf("back button after locale change: label=%q id=%v (was %v)", backAfter.Props.Label, backAfter.ID, backID)
	}
	app.Find("text:戻る")
	if app.Exists(`text:"Back"`) {
		t.Fatal("back button tooltip kept the old language")
	}
}
