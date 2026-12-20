package main

import (
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// edgeMessages are the feed the edge effects demo scrolls.
var edgeMessages = []struct {
	from, line string
	tone       Tone
}{
	{"Ada", "The engine notes are ready for review", ToneAccent},
	{"Grace", "Compiler build passed on all six targets", ToneUp},
	{"Linus", "Can we land the scheduler patch today?", ToneInfo},
	{"Margaret", "Flight software checklist, revision 4", ToneWarn},
	{"Alan", "Lunch at the usual place?", ToneDanger},
	{"Barbara", "Slides for Thursday's talk", ToneAccent},
	{"Dennis", "The new terminal font looks great", ToneInfo},
	{"Katherine", "Trajectory numbers attached", ToneUp},
	{"Ken", "Moving the meeting to 3 pm", ToneWarn},
	{"Radia", "Spanning tree diagram, final", ToneDanger},
}

// edgeEffects is a feed under a header and a toolbar, which its scroll
// view's edge effects set apart from the messages scrolling under them:
// iOS 26's own, elsewhere a blur that grows toward the edge, or frosts it.
func edgeEffects(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	effect := core.NewSignal(cx, core.EdgeEffectSoft)
	scroll := &core.Ref{}
	onTone := core.RGB(0xffffff)
	var rows []core.Node
	for i := range 3 * len(edgeMessages) {
		m := edgeMessages[i%len(edgeMessages)]
		rows = append(rows, core.HStack(
			core.Style{Gap: 12, Padding: core.All(12), CornerRadius: 14}.WithBg(m.tone.Role()),
			core.VStack(
				core.Style{Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 18, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}.WithBg(core.ColorSurface),
				core.Text{Content: m.from[:1], Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(m.tone.Role())},
			),
			core.VStack(
				core.Style{FlexGrow: 1, Gap: 2},
				core.Text{Content: m.from, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(onTone)},
				core.Text{ContentFunc: core.Format("%s · %d", m.line, i+1), Style: core.Style{FontSize: 13}.WithColor(onTone)},
			),
		))
	}
	bar := func(side core.Sides, children ...core.Node) core.Node {
		v := core.View{
			EdgeBar:  core.EdgeBar{Scroll: scroll, Side: side},
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(10, 14), Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0)},
			Children: children,
		}
		if side == core.SideTop {
			v.Style.Top = core.Pt(0)
		} else {
			v.Style.Bottom = core.Pt(0)
			v.Style.JustifyContent = core.JustifyCenter
		}
		return v
	}
	return core.VStack(
		core.Style{Gap: 12},
		core.View{
			Style:     surfaceBox(cx, 380).Merge(core.Style{Overflow: core.Hidden}),
			StyleFunc: surfaceInk(cx),
			Children: []core.Node{
				core.Dynamic(func(*core.Scope) core.Node {
					e := effect.Get()
					return core.Scroll{Ref: scroll, TestID: "edge-scroll", EdgeEffects: core.EdgeEffects{Top: e, Bottom: e}, Style: core.Style{FlexGrow: 1},
						Children: []core.Node{core.VStack(core.Style{Gap: 8, Padding: core.Edges{Top: 60, Right: 12, Bottom: 68, Left: 12}}, rows...)}}
				}),
				bar(core.SideTop,
					core.VStack(
						core.Style{FlexGrow: 1},
						core.Text{Content: tr.EdgesInbox(), Style: core.Style{FontSize: 22, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
					),
					ui.IconButton{Icon: lucide.Search, Label: tr.EdgesSearch(), Variant: ui.IconButtonRaised, Size: 36, OnPress: func() {}},
				),
				bar(core.SideBottom,
					ui.IconButton{Icon: lucide.Star, Label: tr.EdgesStarred(), Variant: ui.IconButtonRaised, Size: 40, OnPress: func() {}},
					ui.IconButton{Icon: lucide.Plus, Label: tr.EdgesNewMessage(), Variant: ui.IconButtonRaised, Size: 40, OnPress: func() {}},
					ui.IconButton{Icon: lucide.Bell, Label: tr.EdgesNotifications(), Variant: ui.IconButtonRaised, Size: 40, OnPress: func() {}},
				),
			},
		},
		ui.Tabs[core.EdgeEffect]{Equal: true, Options: []ui.Option[core.EdgeEffect]{{Value: core.EdgeEffectSoft, Label: tr.EdgesSoft()}, {Value: core.EdgeEffectHard, Label: tr.EdgesHard()},
			{Value: core.EdgeEffectHidden, Label: tr.EdgesHidden()}}, Value: effect.Get, OnChange: effect.Set},
	)
}
