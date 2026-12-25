package main

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

func always() bool { return true }

// accessibilityDemo is what screen readers read beyond roles and labels:
// values and hints, expanded states, actions, groups, hidden elements,
// live regions and focus. Turn on VoiceOver or TalkBack to hear it. NSH's
// gallery shows accessibility within its other demos; NSGo gives it a page.
func accessibilityDemo(cx *core.Scope) core.Node {
	values := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		n := core.NewSignal(cx, 2)
		adjust := func(by int) { n.Update(func(v int) int { return min(max(v+by, 0), 10) }) }
		step := func(name func() *core.SVG, by int, label string) core.Node {
			// The buttons are for the pointer; the screen reader adjusts
			// the quantity itself.
			v := core.VStack(
				core.Style{},
				ui.IconButton{Icon: name, Label: label, Variant: ui.IconButtonRaised, Size: 36, OnPress: func() { adjust(by) }},
			)
			v.AccessibilityElementsHidden = always
			return v
		}
		return Card{Title: tr.A11yValuesAndHints(), Description: tr.A11yAnAdjustableElementSwipeUp(), Children: []core.Node{
			core.View{
				Role:   core.RoleAdjustable,
				Label:  tr.A11yQuantity(),
				Hint:   tr.A11ySwipeUpOrDownTo(),
				TestID: "a11y-quantity",
				AccessibilityValue: func() core.AccessibilityValue {
					return core.AccessibilityValue{Max: 10, Now: float32(n.Get()), Text: tr.A11yItems(n.Get())}
				},
				AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
				OnAccessibilityAction: func(name string) {
					if name == core.ActionIncrement {
						adjust(1)
					} else {
						adjust(-1)
					}
				},
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 16},
				Children: []core.Node{
					step(lucide.Minus, -1, tr.A11yFewer()),
					Figure{Value: func() string { return itoa(n.Get()) }, Unit: "items"},
					step(lucide.Plus, 1, tr.A11yMore()),
				},
			},
			ui.Meter{Value: func() float64 { return float64(n.Get()) / 10 }, Variant: ui.MeterAccent},
			APILine{Label: tr.A11yARangeValueAndThe(), Names: "RoleAdjustable"},
		}}
	}

	expanded := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		open := core.NewSignal(cx, false)
		return Card{Title: tr.A11yExpandedState(), Description: tr.A11yScreenReadersSayWhetherIt(), Children: []core.Node{
			base.Button{Label: tr.A11yShippingDetails(), Expanded: open.Get, TestID: "a11y-disclosure", OnPress: func(core.PressEvent) { toggled(open) },
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinHeight: core.Pt(44), Active: &core.Style{Opacity: core.Alpha(0.7)}},
				Children: []core.Node{
					core.Text{Content: tr.A11yShippingDetails(), Style: core.Style{FlexGrow: 1, FontSize: 13, Color: core.ColorText}},
					core.View{
						StyleFunc: func() core.Style {
							s := core.Style{Transition: core.Transition{Duration: ms(150), Properties: core.TransitionTransform}}
							if open.Get() {
								s.Transform.Rotate = 90
							}
							return s
						},
						Children: []core.Node{
							core.Icon{SVGFunc: lucide.ChevronRight, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: core.ColorTextMuted}},
						},
					},
				}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node { return Note{Text: tr.A11yShipsInTwoDaysFrom()} }},
			APILine{Label: tr.A11yADisclosure(), Names: "Expanded"},
		}}
	}

	actions := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		fin := ui.FinOf(cx)
		last := core.NewSignal(cx, tr.A11yNoneYet())
		msg := core.View{
			TestID:    "a11y-message",
			Style:     core.Style{Padding: core.All(12), Gap: 4, CornerRadius: ui.RadiusControl, Background: ui.ColorRaised, BorderWidth: 1, BorderColor: core.ColorBorder},
			StyleFunc: func() core.Style { return fin.Raised().Style() },
			Children: []core.Node{
				core.Text{Content: "Ana", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
				core.Text{Content: tr.A11yLunchOnFriday(), Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
			},
		}
		msg.Accessible = true
		msg.AccessibilityActions = []core.AccessibilityAction{
			{Name: "archive", Label: tr.A11yArchive()}, {Name: "flag", Label: tr.A11yFlag()},
			{Name: core.ActionActivate}, {Name: core.ActionEscape}, {Name: core.ActionMagicTap},
		}
		msg.OnAccessibilityAction = last.Set
		return Card{Title: tr.A11yActions(), Description: tr.A11yInTheScreenReaderS(), Children: []core.Node{
			msg,
			Caption{Label: tr.A11yLastAction(), Note: last.Get},
			APILine{Label: tr.A11yCustomOnesActivateEscapeAnd(), Names: "AccessibilityActions"},
		}}
	}

	grouped := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		fin := ui.FinOf(cx)
		price := core.NewSignal(cx, 120)
		card := core.View{
			TestID:    "a11y-card",
			Style:     core.Style{Padding: core.All(12), Gap: 4, CornerRadius: ui.RadiusControl, Background: ui.ColorRaised, BorderWidth: 1, BorderColor: core.ColorBorder},
			StyleFunc: func() core.Style { return fin.Raised().Style() },
			Children: []core.Node{
				core.Text{Content: tr.A11yApples(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
				core.Text{ContentFunc: func() string { return tr.A11yAKilo(fmt.Sprintf("$%d.%02d", price.Get()/100, price.Get()%100)) }, Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
			},
		}
		card.Accessible = true
		return Card{Title: tr.A11yGroupedElements(), Description: tr.A11yOneElementLabelledWithThe(), Children: []core.Node{
			card,
			ui.Button{Text: tr.A11yChangeThePrice(), Variant: ui.ButtonSecondary, OnPress: func() { price.Update(func(p int) int { return p + 15 }) }},
		}}
	}

	hidden := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		h := core.NewSignal(cx, true)
		dec := core.View{
			TestID:   "a11y-hidden",
			Style:    core.Style{AlignItems: core.AlignCenter},
			Children: []core.Node{core.Text{Content: tr.A11yDecoration(), Style: core.Style{FontSize: 13, Color: ui.ColorFaint}}},
		}
		dec.AccessibilityElementsHidden = h.Get
		return Card{Title: tr.A11yHiddenElements(), Description: tr.A11yDecorationScreenReadersSkip(), Children: []core.Node{
			dec,
			SwitchRow{Label: tr.A11yHideTheDecoration(), Code: "AccessibilityElementsHidden", Checked: h.Get, OnChange: h.Set},
		}}
	}

	live := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		added := core.NewSignal(cx, 0)
		liveText := core.Text{ContentFunc: func() string { return tr.A11yInTheBasket(added.Get()) }, TestID: "a11y-live", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightMedium, Color: core.ColorText}}
		liveText.LiveRegion = core.LiveRegionPolite
		return Card{Title: tr.A11yLiveRegions(), Description: tr.A11yChangesAnnouncedWithoutMovingFocus(), Children: []core.Node{
			liveText,
			ui.Button{Text: tr.A11yAddToBasket(), Icon: lucide.Plus, OnPress: func() { added.Update(func(n int) int { return n + 1 }) }},
			APILine{Label: tr.A11yAnnouncedAsItChanges(), Names: "LiveRegionPolite"},
		}}
	}

	focus := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		result := &core.Ref{}
		resultText := core.Text{Content: tr.A11y3ResultsForApples(), TestID: "a11y-result", Style: core.Style{FontSize: 13, Color: core.ColorText}}
		resultText.Ref = result
		return Card{Title: tr.A11yFocus(), Description: tr.A11yMovingTheScreenReaderAs(), Children: []core.Node{
			ui.Button{Text: tr.A11ySearchApples(), Variant: ui.ButtonSecondary, TestID: "a11y-search", OnPress: result.SetAccessibilityFocus},
			resultText,
			APILine{Label: tr.A11yMovesTheReaderHere(), Names: "Ref.SetAccessibilityFocus"},
		}}
	}

	return demoPage(cx, pageProps{}, values, expanded, actions, grouped, hidden, live, focus)
}
