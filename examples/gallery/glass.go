package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// glassDemo is ui.Glass over bright content that scrolls behind it: the
// system's Liquid Glass on macOS and iOS 26, NSGo's imitation on Windows
// and the web, which the tuning knobs tune, and a rimmed blur elsewhere.
// Zero leaves a tuning knob to the default the glass's size gives it.
func glassDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	variant := core.NewSignal(cx, ui.GlassRegular)
	interactive := core.NewSignal(cx, false)
	blur := core.NewSignal(cx, 0.0)
	bezel := core.NewSignal(cx, 0.0)
	refraction := core.NewSignal(cx, 0.0)
	rim := core.NewSignal(cx, 0.0)
	width := core.NewSignal(cx, 240.0)
	height := core.NewSignal(cx, 120.0)
	radius := core.NewSignal(cx, 32.0)

	pane := ui.Glass{TestID: "glass-pane", VariantFunc: variant.Get, InteractiveFunc: interactive.Get,
		TuningFunc: func() ui.GlassTuning {
			return ui.GlassTuning{Blur: core.Points(blur.Get()), Bezel: core.Points(bezel.Get()), Refraction: float32(refraction.Get()), Rim: float32(rim.Get())}
		},
		StyleFunc: func() core.Style {
			return core.Style{Position: core.Absolute, Width: core.Pt(core.Points(width.Get())), Height: core.Pt(core.Points(height.Get())),
				CornerRadius: core.Points(radius.Get()), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 6}
		},
		Children: []core.Node{
			core.Icon{SVG: lucide.Droplet(), Style: core.Style{Width: core.Pt(24), Height: core.Pt(24)}, StyleFunc: ui.Colored(colors.Text)},
			ui.Textf(tr.DemoGlass, 15, ui.Semibold, colors.Text),
		}}
	stage := core.View{StyleFunc: func() core.Style {
		return core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), CornerRadius: ui.RadiusInset, Overflow: core.Hidden,
			BorderWidth: 1, BorderColor: colors.Border(), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	}, Children: []core.Node{
		core.Scroll{TestID: "glass-backdrop", Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)},
			Children: []core.Node{glassBackdrop()}},
		pane,
	}}
	return stagePage(cx, stage,
		Section{Title: "Glass", Note: "ui.Glass", Children: []core.Node{
			choiceKnob("Variant", variant, options([]ui.GlassVariant{ui.GlassRegular, ui.GlassClear}, "Regular", "Clear")...),
			boolKnob("Interactive", interactive),
		}},
		Section{Title: tr.GlassImitation(), Note: tr.GlassZeroIsDefault(), Children: []core.Node{
			numberKnob("Blur", blur, 0, 24, 0.5),
			numberKnob("Bezel", bezel, 0, 60, 1),
			numberKnob("Refraction", refraction, 0, 4, 0.1),
			numberKnob("Rim", rim, 0, 1, 0.05),
		}},
		Section{Title: tr.GlassShape(), Note: "Style", Children: []core.Node{
			numberKnob("Width", width, 60, 400, 1),
			numberKnob("Height", height, 40, 300, 1),
			numberKnob("CornerRadius", radius, 0, 150, 1),
		}},
	)
}

// glassBackdrop is what scrolls behind the glass: bright bands, stripes
// and shapes whose edges show the lens bending them.
func glassBackdrop() core.Node {
	hues := []uint32{0xf43f5e, 0xf59e0b, 0x10b981, 0x3b82f6, 0x8b5cf6, 0xec4899}
	var icons []core.Node
	for i, icon := range []*core.SVG{lucide.Sun(), lucide.Cloud(), lucide.Leaf(), lucide.Droplets(), lucide.Star(), lucide.Heart()} {
		icons = append(icons, core.Icon{SVG: icon, Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), Color: core.RGB(hues[i])}})
	}
	var bands []core.Node
	for i := range 6 {
		a, b := hues[i], hues[(i+2)%len(hues)]
		bands = append(bands,
			core.View{Style: core.Style{Height: core.Pt(120), Gradients: []core.Gradient{core.LinearGradient(90, core.RGB(a), core.RGB(b))}}},
			core.View{Style: core.Style{Height: core.Pt(64), Gradients: []core.Gradient{{Angle: 45, Repeating: true, Space: core.ColorSpaceSRGB, Stops: []core.ColorStop{
				{Color: core.RGB(0x111827), At: core.Pt(0)}, {Color: core.RGB(0x111827), At: core.Pt(8)},
				{Color: core.RGB(0xf9fafb), At: core.Pt(8)}, {Color: core.RGB(0xf9fafb), At: core.Pt(16)}}}}}},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifySpaceAround, Padding: core.All(16), Gap: 16,
				Background: core.RGB(0xf9fafb)}, Children: icons},
		)
	}
	return core.View{Children: bands}
}
