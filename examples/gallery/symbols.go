package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// The Icon page: core.Icon's SVGs and its native SF Symbols. Each Lucide
// icon named here is linked into the gallery, so it names a dozen, most
// of which other pages already use, and never the whole pack.

// iconSet is the Icon playground's icons.
var iconSet = []func() *core.SVG{
	lucide.Search, lucide.Settings, lucide.Star, lucide.Heart, lucide.Bell, lucide.Folder, lucide.User,
	lucide.Send, lucide.Copy, lucide.Trash, lucide.Sun, lucide.Moon, lucide.Globe,
}

// symbolPair is an SF Symbol and the Lucide icon that stands for it where
// it does not show.
type symbolPair struct {
	name string
	svg  func() *core.SVG
}

// symbolNames are the Symbol playground's names, each with its fallback.
var symbolNames = []symbolPair{
	{"heart.fill", lucide.Heart}, {"star.fill", lucide.Star}, {"bell.badge.fill", lucide.Bell},
	{"speaker.wave.3.fill", lucide.Volume2}, {"sun.max.fill", lucide.Sun}, {"play.fill", lucide.Play},
}

// iconInk is a color the Icon playground's text takes.
type iconInk struct {
	name  string
	color func() core.Color
}

func iconPlayground(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	size := core.NewSignal(cx, 24.0)
	inks := []iconInk{{"Text", colors.Text}, {"Muted", colors.Muted}, {"Accent", colors.Accent}, {"Danger", colors.Danger}}
	color := core.NewSignal(cx, 0)
	return Playground{Title: "Icon", Stage: func() core.Node {
		icons := make([]core.Node, len(iconSet))
		for i, svg := range iconSet {
			icons[i] = core.Icon{SVGFunc: svg, TestID: fmt.Sprintf("icon-%d", i)}
		}
		ink := inks[color.Get()].color
		return core.View{TestID: "icons", Style: core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter, Gap: 16,
			FontSize: core.Points(size.Get())}, StyleFunc: ui.Colored(ink), Children: icons}
	}, Knobs: []core.Node{
		numberKnob("FontSize", size, 12, 64, 2),
		choiceKnob("Color", color, options([]int{0, 1, 2, 3}, inks[0].name, inks[1].name, inks[2].name, inks[3].name)...),
	}}
}

func symbolPlayground(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	name := core.NewSignal(cx, 0)
	mode := core.NewSignal(cx, core.SymbolMonochrome)
	palette := core.NewSignal(cx, 0)
	weight := core.NewSignal(cx, 400.0)
	scale := core.NewSignal(cx, core.SymbolScaleMedium)
	variable := core.NewSignal(cx, false)
	value := core.NewSignal(cx, 0.5)
	effect := core.NewSignal(cx, core.SymbolNoEffect)
	size := core.NewSignal(cx, 48.0)
	var ref core.Ref
	palettes := [][]func() core.Color{nil, {colors.Accent}, {colors.Danger, colors.Accent}, {colors.Accent, colors.Danger, colors.Warn}}
	names := make([]string, len(symbolNames))
	for i, p := range symbolNames {
		names[i] = p.name
	}
	play := func(e core.SymbolEffect, label string) core.Node {
		return ui.Button{Text: label, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "play-" + label,
			OnPress: func() { ref.PlaySymbolEffect(e) }}
	}
	return Playground{Title: "Symbol", Note: tr.IconSymbolNote(), Stage: func() core.Node {
		return core.Icon{TestID: "symbol", Ref: &ref, LabelFunc: func() string { return names[name.Get()] },
			Style: core.Style{FontSize: core.Points(size.Get())}, StyleFunc: ui.Colored(colors.Text),
			SVGFunc: func() *core.SVG { return symbolNames[name.Get()].svg() },
			SymbolFunc: func() *core.Symbol {
				var ink []core.Color
				for _, c := range palettes[palette.Get()] {
					ink = append(ink, c())
				}
				return &core.Symbol{Name: names[name.Get()], Mode: mode.Get(), Colors: ink, Weight: core.FontWeight(weight.Get()),
					Scale: scale.Get(), Variable: variable.Get(), Value: value.Get(), Effect: effect.Get()}
			}}
	}, Knobs: []core.Node{
		choiceKnob("Name", name, options([]int{0, 1, 2, 3, 4, 5}, names...)...),
		choiceKnob("Mode", mode, options([]core.SymbolMode{core.SymbolMonochrome, core.SymbolHierarchical, core.SymbolPalette, core.SymbolMulticolor},
			"Monochrome", "Hierarchical", "Palette", "Multicolor")...),
		choiceKnob("Colors", palette, options([]int{0, 1, 2, 3}, "Inherited", "Accent", "Danger, Accent", "Accent, Danger, Warn")...),
		numberKnob("Weight", weight, 100, 900, 100),
		choiceKnob("Scale", scale, options([]core.SymbolScale{core.SymbolScaleSmall, core.SymbolScaleMedium, core.SymbolScaleLarge}, "Small", "Medium", "Large")...),
		boolKnob("Variable", variable),
		numberKnob("Value", value, 0, 1, 0.05),
		choiceKnob("Effect", effect, options([]core.SymbolEffect{core.SymbolNoEffect, core.SymbolPulse, core.SymbolVariableColor, core.SymbolBreathe,
			core.SymbolRotate, core.SymbolBounce, core.SymbolWiggle, core.SymbolScaleUp, core.SymbolScaleDown},
			"None", "Pulse", "VariableColor", "Breathe", "Rotate", "Bounce", "Wiggle", "ScaleUp", "ScaleDown")...),
		numberKnob("FontSize", size, 12, 96, 4),
		Knob{Name: "PlaySymbolEffect", Tight: true, Control: core.View{Style: core.Style{Direction: core.Row, Gap: 6}, Children: []core.Node{
			play(core.SymbolBounce, "Bounce"), play(core.SymbolWiggle, "Wiggle"), play(core.SymbolPulse, "Pulse"),
		}}},
	}}
}

// symbolPairsCard shows SF Symbols beside the Lucide icons that stand for
// them: native on Apple platforms, the SVG twice elsewhere.
func symbolPairsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	tile := func(note string, symbol core.Icon) core.Node {
		symbol.TestID = "symbol-" + note
		symbol.Style = core.Style{FontSize: 28}
		svg := core.Icon{SVGFunc: symbol.SVGFunc, Style: symbol.Style}
		pair := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 14},
			StyleFunc: ui.Colored(colors.Text), Children: []core.Node{symbol, svg}}
		return imageTile(cx, note, true, 0, pair)
	}
	return Card{Title: tr.IconSymbolPairs(), Description: tr.IconSymbolPairsNote(), Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, Gap: 12}, Children: []core.Node{
			tile("Palette", core.Icon{SVGFunc: lucide.Heart, SymbolFunc: func() *core.Symbol {
				return &core.Symbol{Name: "heart.fill", Mode: core.SymbolPalette, Colors: []core.Color{colors.Danger()}}
			}}),
			tile("Hierarchical", core.Icon{SVGFunc: lucide.Bell, SymbolFunc: func() *core.Symbol {
				return &core.Symbol{Name: "bell.badge.fill", Mode: core.SymbolHierarchical, Colors: []core.Color{colors.Accent()}}
			}}),
			tile("Multicolor", core.Icon{SVGFunc: lucide.Sun, Symbol: &core.Symbol{Name: "sun.max.fill", Mode: core.SymbolMulticolor}}),
		}},
		core.View{Style: core.Style{Direction: core.Row, Gap: 12}, Children: []core.Node{
			tile("Value 0.5", core.Icon{SVGFunc: lucide.Volume2, Symbol: &core.Symbol{Name: "speaker.wave.3.fill", Variable: true, Value: 0.5}}),
			tile("Pulse", core.Icon{SVGFunc: lucide.Star, Symbol: &core.Symbol{Name: "star.fill", Effect: core.SymbolPulse}}),
			tile("Rotate", core.Icon{SVGFunc: lucide.RefreshCw, Symbol: &core.Symbol{Name: "arrow.clockwise", Effect: core.SymbolRotate}}),
		}},
		core.Text{TestID: "symbol-inline", Style: core.Style{FontSize: 17}, StyleFunc: ui.Colored(colors.Text), Spans: []core.Span{
			{Content: tr.IconSymbolInText() + " "},
			{Attachment: core.Icon{SVGFunc: lucide.CircleCheck, Symbol: &core.Symbol{Name: "checkmark.circle.fill", Mode: core.SymbolHierarchical}}},
		}},
	}}
}
