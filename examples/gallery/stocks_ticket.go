package main

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"math"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

type side string

// buyingPower is the simulated buying power.
const buyingPower = 250_000

var quantities = []float64{100, 500, 1000, 5000}

// banner is a confirmation that drops in from the top and leaves by
// itself.
type banner struct {
	show func(title, detail string, s side)
	view core.Node
}

func newBanner(cx *core.Scope) banner {
	colors := ui.ColorsOf(cx)
	t := core.NewAnimatedValue(cx, 0)
	type msg struct {
		title, detail string
		side          side
	}
	message := core.NewSignal(cx, msg{side: "buy"})
	show := func(title, detail string, s side) {
		message.Set(msg{title, detail, s})
		cx.StartAnimation(core.Sequence(
			core.Spring(t, 1, core.SpringConfig{Stiffness: 260, Damping: 22}),
			core.Delay(ms(2200)),
			core.Timing(t, 0, core.TimingConfig{Duration: ms(260), Easing: ease(core.EasingCubic, core.EaseModeIn)}),
		), nil)
	}
	check := func() core.Color {
		if cx.Dark() {
			return colors.OnLight()
		}
		return core.RGB(0xffffff)
	}
	detailColor := func() core.Color {
		if cx.Dark() {
			return ui.Mix(colors.Faint(), colors.Background(), 0.5)
		}
		return colors.Faint()
	}
	view := core.HStack(
		core.Style{Gap: 12, Padding: core.All(14), CornerRadius: ui.RadiusInset + 3, BorderCurve: core.BorderCurveContinuous, Opacity: core.Alpha(0.001), Position: core.Absolute, Top: core.Pt(10), Left: core.Pt(16), Right: core.Pt(16), Animated: &core.AnimatedStyle{
			Opacity:    core.Interpolate(t, core.Interpolation{Input: []float64{0, 0.3, 1}, Output: []float64{0, 1, 1}}),
			TranslateY: ui.Lerp(t, -90, 0), Scale: ui.Lerp(t, 0.92, 1),
		}}.WithBg(ui.ColorLight),
		core.View{
			Style: core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 17, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			StyleFunc: func() core.Style {
				if message.Get().side == "sell" {
					return core.Style{}.WithBg(ui.ColorDown)
				}
				return core.Style{}.WithBg(core.ColorSuccess)
			},
			Children: []core.Node{
				core.Icon{SVGFunc: lucide.Check, Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)}, StyleFunc: func() core.Style { return core.Style{}.WithColor(check()) }},
			},
		},
		core.VStack(
			core.Style{FlexGrow: 1, Gap: 2},
			core.Text{ContentFunc: func() string { return message.Get().title }, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(ui.ColorOnLight)},
			core.Text{ContentFunc: func() string { return message.Get().detail }, MaxLines: 1, Style: core.Style{FontSize: 13}, StyleFunc: func() core.Style { return core.Style{}.WithColor(detailColor()) }},
		),
	)
	view.PointerEvents = core.PointerEventsNone
	return banner{show: show, view: view}
}

// ticketLine is a line of the review: a label and a value.
func ticketLine(lbl string, value func() string, strong bool) core.Node {
	val := core.Text{ContentFunc: value, Style: core.Style{FontSize: 14, FontVariant: core.FontTabularNums}.WithColor(core.ColorText)}
	if strong {
		val.Style.FontSize = 17
		val.Style.FontWeight = core.FontWeightSemibold
	}
	return core.HStack(
		core.Style{AlignItems: core.AlignBaseline, MinHeight: core.Pt(24)},
		core.Text{Content: lbl, Style: core.Style{FontSize: 13, FlexGrow: 1}.WithColor(core.ColorTextMuted)},
		val,
	)
}

// ticket is the order ticket, the content of a sheet: side, a limit
// price stepper, quantity chips and the estimated cost; reviewing expands
// the ticket and placing calls onPlaced. Nothing is sent anywhere.
func ticket(cx *core.Scope, open func() bool, s *stock, sd *core.Signal[side], onPlaced func(title, detail string, s side)) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	fin := ui.FinOf(cx)
	limit := core.NewSignal(cx, core.Untracked(cx, s.quote.Get).last)
	quantity := core.NewSignal(cx, 500.0)
	review := core.NewSignal(cx, false)
	// Each opening starts from the last price, not reviewing.
	cx.Effect(func() {
		if !open() {
			return
		}
		cx.Untrack(func() {
			limit.Set(s.quote.GetUntracked().last)
			review.Set(false)
		})
	})
	p := func(v float64) string { return priceText(v, s) }
	cost := func() float64 { return limit.Get() * quantity.Get() }
	fee := func() float64 { return math.Max(1, cost()*0.0003) }
	expand := func(o bool) {
		cx.AnimateLayout(core.LayoutSpringPreset)
		review.Set(o)
	}
	nudge := func(steps float64) {
		limit.Set(math.Max(s.tick, math.Round(limit.GetUntracked()/s.tick+steps)*s.tick))
	}
	toneRole := func() core.ColorSource {
		if sd.Get() == "buy" {
			return core.ColorSuccess
		}
		return ui.ColorDown
	}
	verb := func() string {
		if sd.Get() == "buy" {
			return tr.StocksBuy()
		}
		return tr.StocksSell()
	}
	stepper := func(name func() *core.SVG, lbl string, by float64) core.Node {
		return ui.Press{OnPress: func() { nudge(by) }, Label: lbl, Children: []core.Node{
			core.View{
				Style:     core.Style{Width: core.Pt(44), Height: core.Pt(44), CornerRadius: ui.RadiusControl, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, BorderWidth: 1},
				StyleFunc: func() core.Style { return fin.Pill().Style() },
				Children: []core.Node{
					core.Icon{SVGFunc: name, Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)}.WithColor(core.ColorText)},
				},
			},
		}}
	}
	var chips []core.Node
	for _, q := range quantities {
		on := func() bool { return quantity.Get() == q }
		lbl := fmt.Sprintf("%.0f", q)
		if q >= 1000 {
			lbl = fmt.Sprintf("%.0fK", q/1000)
		}
		chips = append(chips, ui.Cell{Child: ui.Press{OnPress: func() { quantity.Set(q) }, Label: tr.StocksShares(int(q)), Selected: on, Children: []core.Node{
			core.View{
				Style: core.Style{Height: core.Pt(44), CornerRadius: ui.RadiusControl, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}.WithBorder(1, core.ColorBorder).WithBg(ui.ColorRaised),
				StyleFunc: func() core.Style {
					if on() {
						return core.Style{Background: tints.Accent()}.WithBorderColor(core.ColorAccent)
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.Text{Content: lbl, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText), StyleFunc: func() core.Style {
						if on() {
							return core.Style{}.WithColor(core.ColorAccent)
						}
						return core.Style{}
					}},
				},
			},
		}}})
	}
	return core.VStack(
		core.Style{Gap: 16, Padding: core.Edges{Top: 4}},
		core.HStack(
			core.Style{AlignItems: core.AlignBaseline, Gap: 8},
			core.Text{ContentFunc: func() string { return verb() + " " + s.code }, Style: core.Style{FontSize: 20, FontWeight: core.FontWeightSemibold, FlexGrow: 1}.WithColor(core.ColorText)},
			core.Text{Content: tr.StocksSimulatedNothingIsSent(), Style: core.Style{FontSize: 12, FontVariant: core.FontTabularNums}.WithColor(ui.ColorFaint)},
		),
		ui.Tabs[side]{Equal: true, Options: []ui.Option[side]{{Value: "buy", Label: tr.StocksBuy()}, {Value: "sell", Label: tr.StocksSell()}}, Value: sd.Get, OnChange: sd.Set},
		core.VStack(
			core.Style{Gap: 8},
			core.HStack(
				core.Style{AlignItems: core.AlignBaseline},
				core.Text{Content: tr.StocksLimitPrice(), Style: core.Style{FontSize: 13, FlexGrow: 1}.WithColor(core.ColorTextMuted)},
				core.Text{ContentFunc: func() string { return tr.StocksUseLast() + p(s.quote.Get().last) }, Role: core.RoleButton, OnPress: func(core.PressEvent) { limit.Set(s.quote.GetUntracked().last) }, Style: core.Style{FontSize: 13, FontVariant: core.FontTabularNums}.WithColor(core.ColorAccent)},
			),
			core.HStack(
				core.Style{Gap: 10},
				stepper(lucide.Minus, tr.StocksLowerThePrice(), -1),
				core.VStack(
					core.Style{FlexGrow: 1, Height: core.Pt(44), CornerRadius: ui.RadiusControl, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}.WithBg(ui.ColorInset).WithBorder(1, core.ColorBorder),
					core.Text{ContentFunc: func() string { return p(limit.Get()) }, Style: core.Style{FontSize: 20, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
				),
				stepper(lucide.Plus, tr.StocksRaiseThePrice(), 1),
			),
		),
		core.VStack(
			core.Style{Gap: 8},
			core.HStack(
				core.Style{AlignItems: core.AlignBaseline},
				core.Text{Content: tr.StocksQuantity(), Style: core.Style{FontSize: 13, FlexGrow: 1}.WithColor(core.ColorTextMuted)},
				core.Text{ContentFunc: func() string { return grouped(quantity.Get(), 0) + tr.StocksSh() }, Style: core.Style{FontSize: 13}.WithColor(ui.ColorFaint)},
			),
			core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 8}, chips...),
		),
		core.VStack(
			core.Style{Gap: 6, Padding: core.Edges{Top: 2}},
			core.HStack(
				core.Style{AlignItems: core.AlignBaseline},
				core.Text{ContentFunc: func() string {
					if sd.Get() == "buy" {
						return tr.StocksEstimatedCost()
					}
					return tr.StocksEstimatedProceeds()
				}, Style: core.Style{FontSize: 13, FlexGrow: 1}.WithColor(core.ColorTextMuted)},
				core.Text{ContentFunc: func() string { return grouped(cost(), 2) }, Style: core.Style{FontSize: 22, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
			),
			core.VStack(
				core.Style{Height: core.Pt(6), CornerRadius: 3, Overflow: core.Hidden}.WithBg(ui.ColorRaised),
				core.View{
					Style: core.Style{Height: core.Pt(6), CornerRadius: 3},
					StyleFunc: func() core.Style {
						c := toneRole()
						if cost() > buyingPower {
							c = core.ColorDanger
						}
						return core.Style{Width: core.Pct(float32(math.Min(100, cost()/buyingPower*100)))}.WithBg(c)
					},
				},
			),
			core.Text{ContentFunc: func() string {
				return tr.StocksOfBuyingPower(fmt.Sprintf("%.1f%%", cost()/buyingPower*100), grouped(buyingPower, 0))
			}, Style: core.Style{FontSize: 12}.WithColor(ui.ColorFaint)},
		),
		core.Show{When: review.Get,
			Else: func(*core.Scope) core.Node {
				return core.Dynamic(func(*core.Scope) core.Node {
					v := verb()
					return ui.Button{Text: tr.StocksReview() + lower(v), OnPress: func() { expand(true) }}
				})
			},
			Then: func(*core.Scope) core.Node {
				return core.View{
					Style: core.Style{Gap: 12, Padding: core.All(14), CornerRadius: ui.RadiusInset, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1},
					StyleFunc: func() core.Style {
						bg := tints.Up
						if sd.Get() == "sell" {
							bg = tints.Down
						}
						return core.Style{Background: bg()}.WithBorderColor(toneRole())
					},
					Children: []core.Node{
						core.HStack(
							core.Style{Gap: 8},
							core.Text{ContentFunc: func() string { return fmt.Sprintf("%s %s %s", verb(), grouped(quantity.Get(), 0), s.code) }, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, FlexGrow: 1}, StyleFunc: func() core.Style { return core.Style{}.WithColor(toneRole()) }},
							core.Text{Content: tr.StocksLimitDay(), Style: core.Style{FontSize: 12}.WithColor(core.ColorTextMuted)},
						),
						core.VStack(
							core.Style{Gap: 2},
							ticketLine(tr.StocksLimit(), func() string { return p(limit.Get()) }, false),
							ticketLine(tr.StocksFeesEst(), func() string { return grouped(fee(), 2) }, false),
							ticketLine(tr.StocksTotal2(), func() string {
								if sd.Get() == "buy" {
									return grouped(cost()+fee(), 2)
								}
								return grouped(cost()-fee(), 2)
							}, true),
						),
						core.HStack(
							core.Style{AlignItems: core.AlignStretch, Gap: 10},
							ui.Button{Text: tr.StocksEdit(), Variant: ui.ButtonSecondary, Flex: 1, OnPress: func() { expand(false) }},
							core.VStack(
								core.Style{FlexGrow: 2, FlexShrink: core.Shrink(2), FlexBasis: core.Pt(0)},
								core.Dynamic(func(*core.Scope) core.Node {
									v := verb()
									return ui.Button{Text: tr.StocksPlace() + lower(v) + tr.StocksOrder(), OnPress: func() {
										onPlaced(v+tr.StocksOrderPlaced(), tr.StocksPlacedDetail(grouped(quantity.GetUntracked(), 0), s.code, p(limit.GetUntracked())), sd.GetUntracked())
										expand(false)
									}}
								}),
							),
						),
					},
				}
			}},
	)
}

func lower(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]|0x20) + s[1:]
}
