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
	view := core.HStack().Gap(12).Padding(14).Bg(ui.ColorLight).RoundedContinuous(ui.RadiusInset+3).Opacity(0.001).
		With(core.Style{
			Position: core.Absolute, Top: core.Pt(10), Left: core.Pt(16), Right: core.Pt(16),
			Animated: &core.AnimatedStyle{
				Opacity:    core.Interpolate(t, core.Interpolation{Input: []float64{0, 0.3, 1}, Output: []float64{0, 1, 1}}),
				TranslateY: ui.Lerp(t, -90, 0), Scale: ui.Lerp(t, 0.92, 1),
			},
		}).
		Add(
			core.VStack().Size(34, 34).Rounded(17).Center().
				WithStyleFunc(func() core.Style {
					if message.Get().side == "sell" {
						return core.Style{}.WithBg(ui.ColorDown)
					}
					return core.Style{}.WithBg(core.ColorSuccess)
				}).
				Add(ui.Icon(lucide.Check, 18, check)),
			core.VStack().Grow().Gap(2).Add(
				core.Label(func() string { return message.Get().title }).Size(13).Semibold().Color(ui.ColorOnLight),
				core.Label(func() string { return message.Get().detail }).Size(13).Lines(1).WithStyleFunc(ui.Colored(detailColor)),
			),
		)
	view.PointerEvents = core.PointerEventsNone
	return banner{show: show, view: view}
}

// ticketLine is a line of the review: a label and a value.
func ticketLine(lbl string, value func() string, strong bool) core.Node {
	val := core.Label(value).Size(14).Tabular().Color(core.ColorText)
	if strong {
		val.Size(17).Semibold()
	}
	return core.HStack().AlignBaseline().MinHeight(24).Add(
		core.Label(lbl).Size(13).Color(core.ColorTextMuted).Grow(),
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
			core.VStack().Size(44, 44).Rounded(ui.RadiusControl).Center().With(core.Style{BorderWidth: 1}).
				WithStyleFunc(func() core.Style { return fin.Pill().Style() }).
				Add(core.Glyph(name()).Size(18).Color(core.ColorText)),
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
			core.VStack().Height(44).Rounded(ui.RadiusControl).Center().Border(1, core.ColorBorder).Bg(ui.ColorRaised).
				WithStyleFunc(func() core.Style {
					if on() {
						return core.Style{Background: tints.Accent()}.WithBorderColor(core.ColorAccent)
					}
					return core.Style{}
				}).
				Add(
					core.Label(lbl).Size(13).Semibold().Color(core.ColorText).WithStyleFunc(func() core.Style {
						if on() {
							return core.Style{}.WithColor(core.ColorAccent)
						}
						return core.Style{}
					}),
				),
		}}})
	}
	return core.VStack().Gap(16).Padding(4, 0, 0).Add(
		core.HStack().AlignBaseline().Gap(8).Add(
			core.Label(func() string { return verb() + " " + s.code }).Size(20).Semibold().Color(core.ColorText).Grow(),
			core.Label(tr.StocksSimulatedNothingIsSent()).Size(12).Tabular().Color(ui.ColorFaint),
		),
		ui.Tabs[side]{Equal: true, Options: []ui.Option[side]{{Value: "buy", Label: tr.StocksBuy()}, {Value: "sell", Label: tr.StocksSell()}}, Value: sd.Get, OnChange: sd.Set},
		core.VStack().Gap(8).Add(
			core.HStack().AlignBaseline().Add(
				core.Label(tr.StocksLimitPrice()).Size(13).Color(core.ColorTextMuted).Grow(),
				core.Label(func() string { return tr.StocksUseLast() + p(s.quote.Get().last) }).
					Size(13).Tabular().Color(core.ColorAccent).WithRole(core.RoleButton).
					WithOnPress(func(core.PressEvent) { limit.Set(s.quote.GetUntracked().last) }),
			),
			core.HStack().Gap(10).Add(
				stepper(lucide.Minus, tr.StocksLowerThePrice(), -1),
				core.VStack().Grow().Height(44).Rounded(ui.RadiusControl).Center().Bg(ui.ColorInset).Border(1, core.ColorBorder).Add(
					core.Label(func() string { return p(limit.Get()) }).Size(20).Semibold().Color(core.ColorText),
				),
				stepper(lucide.Plus, tr.StocksRaiseThePrice(), 1),
			),
		),
		core.VStack().Gap(8).Add(
			core.HStack().AlignBaseline().Add(
				core.Label(tr.StocksQuantity()).Size(13).Color(core.ColorTextMuted).Grow(),
				core.Label(func() string { return grouped(quantity.Get(), 0) + tr.StocksSh() }).Size(13).Color(ui.ColorFaint),
			),
			core.HStack(chips...).AlignStretch().Gap(8),
		),
		core.VStack().Gap(6).Padding(2, 0, 0).Add(
			core.HStack().AlignBaseline().Add(
				core.Label(func() string {
					if sd.Get() == "buy" {
						return tr.StocksEstimatedCost()
					}
					return tr.StocksEstimatedProceeds()
				}).Size(13).Color(core.ColorTextMuted).Grow(),
				core.Label(func() string { return grouped(cost(), 2) }).Size(22).Semibold().Color(core.ColorText),
			),
			core.VStack().Height(6).Rounded(3).Clip().Bg(ui.ColorRaised).Add(
				core.VStack().Height(6).Rounded(3).WithStyleFunc(func() core.Style {
					c := toneRole()
					if cost() > buyingPower {
						c = core.ColorDanger
					}
					return core.Style{Width: core.Pct(float32(math.Min(100, cost()/buyingPower*100)))}.WithBg(c)
				}),
			),
			core.Label(func() string {
				return tr.StocksOfBuyingPower(fmt.Sprintf("%.1f%%", cost()/buyingPower*100), grouped(buyingPower, 0))
			}).Size(12).Color(ui.ColorFaint),
		),
		core.Show{When: review.Get,
			Else: func(*core.Scope) core.Node {
				return core.Dynamic(func(*core.Scope) core.Node {
					v := verb()
					return ui.Button{Text: tr.StocksReview() + lower(v), OnPress: func() { expand(true) }}
				})
			},
			Then: func(*core.Scope) core.Node {
				return core.VStack().Gap(12).Padding(14).RoundedContinuous(ui.RadiusInset).
					With(core.Style{BorderWidth: 1}).
					WithStyleFunc(func() core.Style {
						bg := tints.Up
						if sd.Get() == "sell" {
							bg = tints.Down
						}
						return core.Style{Background: bg()}.WithBorderColor(toneRole())
					}).
					Add(
						core.HStack().Gap(8).Add(
							core.Label(func() string { return fmt.Sprintf("%s %s %s", verb(), grouped(quantity.Get(), 0), s.code) }).
								Size(13).Semibold().Grow().
								WithStyleFunc(func() core.Style { return core.Style{}.WithColor(toneRole()) }),
							core.Label(tr.StocksLimitDay()).Size(12).Color(core.ColorTextMuted),
						),
						core.VStack().Gap(2).Add(
							ticketLine(tr.StocksLimit(), func() string { return p(limit.Get()) }, false),
							ticketLine(tr.StocksFeesEst(), func() string { return grouped(fee(), 2) }, false),
							ticketLine(tr.StocksTotal2(), func() string {
								if sd.Get() == "buy" {
									return grouped(cost()+fee(), 2)
								}
								return grouped(cost()-fee(), 2)
							}, true),
						),
						core.HStack().AlignStretch().Gap(10).Add(
							ui.Button{Text: tr.StocksEdit(), Variant: ui.ButtonSecondary, Flex: 1, OnPress: func() { expand(false) }},
							core.VStack().Grow(2).With(core.Style{FlexShrink: core.Shrink(2), FlexBasis: core.Pt(0)}).Add(core.Dynamic(func(*core.Scope) core.Node {
								v := verb()
								return ui.Button{Text: tr.StocksPlace() + lower(v) + tr.StocksOrder(), OnPress: func() {
									onPlaced(v+tr.StocksOrderPlaced(), tr.StocksPlacedDetail(grouped(quantity.GetUntracked(), 0), s.code, p(limit.GetUntracked())), sd.GetUntracked())
									expand(false)
								}}
							})),
						),
					)
			}},
	)
}

func lower(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]|0x20) + s[1:]
}
