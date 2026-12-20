package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// specimenStage is the stage every specimen stands on: the card's light,
// without its drop shadow; read it in a StyleFunc.
func specimenStage(cx *core.Scope) core.Style {
	hl := ui.Inner(0, 1, 0, core.RGB(0xffffff))
	if cx.Dark() {
		hl = ui.Inner(0, 1, 0, ui.White(0.05))
	}
	return core.Style{Height: core.Pt(104), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: ui.RadiusControl,
		BorderCurve: core.BorderCurveContinuous, Gradients: ui.FinOf(cx).Card().Gradients, Shadows: []core.BoxShadow{hl}}.
		WithBg(core.ColorSurface).WithBorder(1, ui.ColorLine)
}

// specimen is a box the styles are tried on, s over it, for a StyleFunc.
func specimen(cx *core.Scope, s core.Style) core.Style {
	return core.Style{Width: core.Pt(112), Height: core.Pt(76), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}.
		WithBg(ui.ColorRaised).Merge(s)
}

// specimenOf is a specimen with s over it.
func specimenOf(cx *core.Scope, s core.Style) func() core.Style {
	return func() core.Style { return specimen(cx, s) }
}

func specimenLabel(s string, c func() core.Color) core.Node {
	return core.Text{Content: s, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}, StyleFunc: func() core.Style { return core.Style{}.WithColor(c()) }}
}

// tileProps are a specimen tile's texts: a label, the style it shows as
// code and a plain note.
type tileProps struct {
	label, code, note string
	labelFn           func() string
	onPress           func()
}

// tile is one cell of a two-column grid: the specimen on a stage and its
// texts.
func tile(cx *core.Scope, p tileProps, children ...core.Node) core.Node {
	st := core.View{StyleFunc: func() core.Style { return specimenStage(cx) }, Children: children}
	if p.onPress != nil {
		st.OnPress = func(core.PressEvent) { p.onPress() }
		st.Role = core.RoleButton
		st.Label = p.label
	}
	lbl := p.labelFn
	if lbl == nil {
		lbl = label(p.label)
	}
	texts := core.VStack(
		core.Style{Gap: 3, Padding: core.Symmetric(0, 2)},
		core.Text{ContentFunc: lbl, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium}.WithColor(core.ColorText)},
	)
	if p.code != "" {
		texts.Children = append(texts.Children, core.Text{Content: p.code, MaxLines: 1, Style: core.Style{FontSize: 12, FontFamily: ui.Mono}.WithColor(core.ColorTextMuted)})
	}
	if p.note != "" {
		texts.Children = append(texts.Children, core.Text{Content: p.note, MaxLines: 1, Style: core.Style{FontSize: 12}.WithColor(ui.ColorFaint)})
	}
	return core.VStack(core.Style{FlexGrow: 1, Gap: 8, FlexBasis: core.Pct(40)}, st, texts)
}

func grid(children ...core.Node) core.Node {
	return core.HStack(core.Style{AlignItems: core.AlignStretch, Wrap: core.Wrap, RowGap: 16, ColumnGap: 12}, children...)
}

func cornersCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	shapes := []struct {
		label string
		style core.Style
	}{
		{tr.StylesCircular(), core.Style{Width: core.Pt(60), Height: core.Pt(60), CornerRadius: 20}.WithBg(ui.ColorInfo)},
		{tr.StylesContinuous(), core.Style{Width: core.Pt(60), Height: core.Pt(60), CornerRadius: 20, BorderCurve: core.BorderCurveContinuous}.WithBg(ui.ColorInfo)},
		{tr.StylesOneCorner(), core.Style{Width: core.Pt(60), Height: core.Pt(60), CornerRadii: core.Corners{TopLeft: 4, TopRight: 20, BottomRight: 20, BottomLeft: 20},
			BorderCurve: core.BorderCurveContinuous}.WithBorder(2.5, core.ColorAccent)},
		{tr.StylesPill(), core.Style{Width: core.Pt(60), Height: core.Pt(28), CornerRadius: 14, BorderCurve: core.BorderCurveContinuous}.WithBg(core.ColorSuccess)},
	}
	var row []core.Node
	for _, s := range shapes {
		row = append(row, core.VStack(
			core.Style{AlignItems: core.AlignCenter, Gap: 10},
			core.VStack(core.Style{Height: core.Pt(64), JustifyContent: core.JustifyCenter}, core.View{Style: s.style}),
			core.Text{Content: s.label, Style: core.Style{FontSize: 12}.WithColor(core.ColorTextMuted)},
		))
	}
	return Card{Title: tr.StylesCorners(), Description: tr.StylesCornerradiusBordercurvePerCorner(), Children: []core.Node{
		core.HStack(core.Style{AlignItems: core.AlignStretch, JustifyContent: core.JustifySpaceBetween}, row...),
		Caption{Label: tr.StylesContinuousCornersEaseIntoThe(), Note: label(tr.StylesRadius20Pt())},
		grid(
			tile(cx, tileProps{label: tr.StylesTopCorners(), code: "CornerRadii", note: tr.Styles28Pt()},
				core.VStack(
					specimen(cx, core.Style{CornerRadii: core.Corners{TopLeft: 28, TopRight: 28}}.WithBorder(1.5, core.ColorAccent)),
					core.Text{Content: tr.Styles28Pt(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorAccent)},
				)),
			tile(cx, tileProps{label: tr.StylesMixedRadii(), note: tr.Styles446280Pt()},
				core.View{
					Style:     specimen(cx, core.Style{CornerRadii: core.Corners{TopLeft: 44, TopRight: 6, BottomRight: 28}}.WithBorder(2, ui.ColorInfo)),
					StyleFunc: func() core.Style { return core.Style{}.WithBg(tints.Info()) },
					Children: []core.Node{
						core.Text{Content: tr.StylesMixed(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(ui.ColorInfo)},
					},
				}),
		),
	}}
}

func bordersCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	return Card{Title: tr.StylesBorders(), Description: tr.StylesPerSideDashedDottedOutlines(), Children: []core.Node{
		grid(
			tile(cx, tileProps{label: tr.StylesPerSideBorders(), note: tr.Styles6241Pt()},
				core.View{Style: specimen(cx, core.Style{}).WithBorderTop(6, core.ColorDanger).WithBorderRight(2, core.ColorSuccess).WithBorderBottom(4, ui.ColorInfo).WithBorderLeft(1, core.ColorWarning)}),
			tile(cx, tileProps{label: tr.StylesDashedDotted(), code: "BorderStyle"},
				core.VStack(
					core.Style{Gap: 8},
					core.View{Style: core.Style{Width: core.Pt(112), Height: core.Pt(28), CornerRadius: 8, BorderStyle: core.BorderDashed}.WithBorder(1.5, ui.ColorInfo)},
					core.View{Style: core.Style{Width: core.Pt(112), Height: core.Pt(28), CornerRadius: 8, BorderStyle: core.BorderDotted}.WithBorder(3, core.ColorWarning)},
				)),
			tile(cx, tileProps{label: tr.StylesRings(), code: "Ring", note: tr.StylesBoxShadowsOfNoBlur()},
				core.View{StyleFunc: func() core.Style {
					return specimen(cx, core.Style{CornerRadius: 14, Shadows: []core.BoxShadow{core.Ring(3, colors.Surface()), core.Ring(5, colors.Accent())}})
				}}),
			tile(cx, tileProps{label: tr.StylesOutline(), code: "OutlineOffset", note: tr.StylesOutsideTheBorderBox()},
				core.View{Style: specimen(cx, core.Style{CornerRadius: 14, OutlineWidth: 2, OutlineOffset: 4, OutlineStyle: core.BorderDashed,
					DeferredColors: &core.DeferredColors{OutlineColor: ui.ColorInfo}})}),
		),
	}}
}

// shadowsCard is shadows that read on a dark page: colored glows rather
// than black.
func shadowsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	tints := ui.TintsOf(cx)
	offsetBg := func() core.Color {
		if cx.Dark() {
			return core.RGB(0x1d2740)
		}
		return core.RGB(0xe7edfb)
	}
	shade := func() float32 {
		if cx.Dark() {
			return 0.6
		}
		return 0.22
	}
	return Card{Title: tr.StylesShadowsAndGlow(), Description: tr.StylesShadowcolorBoxShadowsTextShadow(), Children: []core.Node{
		grid(
			tile(cx, tileProps{label: tr.StylesGlow(), code: "ShadowColor", note: tr.StylesAColoredShadow()},
				core.View{
					StyleFunc: func() core.Style {
						return specimen(cx, core.Style{CornerRadius: 16, BorderCurve: core.BorderCurveContinuous, Background: colors.AccentFill(),
							ShadowColor: ui.Alpha(colors.AccentFill(), 0.55), ShadowRadius: 9, ShadowOffset: core.Point{Y: 6}})
					},
					Children: []core.Node{
						core.Text{Content: tr.StylesGlow(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorAccentText)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesOffsetShadow(), code: "ShadowOffset", note: tr.Styles48PtRadius10()},
				core.View{
					StyleFunc: func() core.Style {
						return specimen(cx, core.Style{Background: offsetBg(), CornerRadii: core.Corners{TopLeft: 30, BottomRight: 30}, BorderWidth: 1, BorderColor: colors.Info(),
							ShadowColor: ui.Alpha(colors.Info(), 0.45), ShadowRadius: 5, ShadowOffset: core.Point{X: 4, Y: 8}})
					},
					Children: []core.Node{
						core.Text{Content: tr.StylesOffset(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(ui.ColorInfo)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesImageCorners(), note: tr.StylesTwoRadiiAndAShadow()},
				core.Image{Source: core.Src("https://picsum.photos/seed/nsh/300/220"), Style: core.Style{Width: core.Pt(112), Height: core.Pt(76),
					CornerRadii: core.Corners{TopLeft: 28, BottomRight: 28}, ShadowRadius: 6, ShadowOffset: core.Point{Y: 8}}.WithBg(ui.ColorRaised),
					StyleFunc: func() core.Style { return core.Style{ShadowColor: ui.Black(shade())} }}),
			tile(cx, tileProps{label: tr.StylesTextShadow(), code: "TextShadowColor"},
				core.Text{Content: tr.StylesShadow(), Style: core.Style{FontSize: 24, FontWeight: core.FontWeight(800), LetterSpacing: -0.5, TextShadowRadius: 4}.WithColor(core.ColorText), StyleFunc: func() core.Style { return core.Style{TextShadowColor: ui.Alpha(colors.Danger(), 0.9)} }}),
			tile(cx, tileProps{label: tr.StylesTextCorners(), note: tr.StylesASpanSBackgroundAnd()},
				core.Text{Spans: []core.Span{{Content: tr.StylesTextCorners2(), StyleFunc: func() core.Style { return core.Style{Background: tints.Up(), CornerRadius: 10} }}},
					Style: core.Style{FontSize: 15, FontWeight: ui.Semibold, LineHeight: 30}.WithColor(core.ColorSuccess)}),
			tile(cx, tileProps{label: tr.StylesLayered(), code: "Shadows", note: tr.StylesTwoBoxShadowsAndAn()},
				core.View{
					StyleFunc: func() core.Style {
						return specimen(cx, core.Style{CornerRadius: 16, Background: colors.Surface(), Shadows: []core.BoxShadow{
							ui.Inner(0, -2, 6, ui.Alpha(colors.Accent(), 0.35)), ui.Shadow(0, 1, 2, 0, ui.Black(0.08)), ui.Shadow(0, 10, 24, -4, ui.Black(shade()))}})
					},
					Children: []core.Node{
						core.Text{Content: tr.StylesLayered(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
					},
				}),
		),
	}}
}

// layersCard is clipping, stacking order and opacity, each a press away.
func layersCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	clip := core.NewSignal(cx, true)
	front := core.NewSignal(cx, 0)
	opacity := core.NewAnimatedValue(cx, 0.45)
	level := core.NewSignal(cx, "0.45")
	stack := []core.ColorSource{core.ColorDanger, ui.ColorInfo, core.ColorSuccess}
	var cards []core.Node
	for i, c := range stack {
		cards = append(cards, core.View{
			Style: core.Style{Width: core.Pt(64), Height: core.Pt(52), CornerRadius: 12, BorderCurve: core.BorderCurveContinuous}.WithBg(c),
			StyleFunc: func() core.Style {
				shade := float32(0.18)
				if cx.Dark() {
					shade = 0.5
				}
				s := core.Style{Position: core.Absolute, Left: core.Pt(4 + core.Points(i)*28), Top: core.Pt(2 + core.Points(i)*14),
					ShadowColor: ui.Black(shade), ShadowRadius: 3, ShadowOffset: core.Point{Y: 3}}
				if front.Get() == i {
					s = s.WithBorder(2, core.ColorText)
					s.ZIndex = 10
				}
				return s
			},
		})
	}
	onBlue := func() core.Color {
		if cx.Dark() {
			return core.RGB(0x0c1020)
		}
		return core.RGB(0xffffff)
	}
	return Card{Title: tr.StylesClippingAndLayers(), Description: tr.StylesOverflowZindexOpacity(), Actions: []core.Node{ui.Switch{Checked: clip.Get, OnChange: clip.Set, Label: tr.StylesClip()}}, Children: []core.Node{
		grid(
			tile(cx, tileProps{labelFn: func() string {
				if clip.Get() {
					return tr.StylesClipped()
				}
				return tr.StylesVisible()
			}, code: "Overflow: Hidden / Visible", note: Hint(cx, tr.StylesTapToSwitch(), tr.StylesClickToSwitch()), onPress: func() { toggled(clip) }},
				core.View{
					StyleFunc: func() core.Style {
						o := core.Hidden
						if !clip.Get() {
							o = core.Visible
						}
						return specimen(cx, core.Style{Background: tints.Warn(), CornerRadius: 22, Overflow: o}.WithBorder(1.5, core.ColorWarning))
					},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(72), Height: core.Pt(72), CornerRadius: 36, Position: core.Absolute, Left: core.Pt(-26), Top: core.Pt(-26)}.WithBg(core.ColorDanger)},
						core.Text{Content: Hint(cx, tr.StylesTap(), tr.StylesClick()), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorWarning)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesStackingOrder(), code: "ZIndex", note: Hint(cx, tr.StylesTapToRaiseTheNext(), tr.StylesClickToRaiseTheNext()), onPress: func() { front.Update(func(n int) int { return (n + 1) % 3 }) }},
				core.VStack(core.Style{Width: core.Pt(130), Height: core.Pt(84)}, cards...)),
		),
		core.HStack(
			core.Style{Gap: 12},
			core.VStack(
				core.Style{Width: core.Pt(64), Height: core.Pt(64), CornerRadius: 14, BorderCurve: core.BorderCurveContinuous, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Animated: &core.AnimatedStyle{Opacity: opacity}}.WithBg(ui.ColorInfo),
				core.Text{ContentFunc: level.Get, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightBold}, StyleFunc: func() core.Style { return core.Style{}.WithColor(onBlue()) }},
			),
			core.VStack(
				core.Style{FlexGrow: 1, Gap: 8},
				Caption{Label: tr.StylesOpacity(), Note: label(tr.StylesAnimatedNatively())},
				ui.Tabs[string]{Equal: true, Options: []ui.Option[string]{{Value: "0.2", Label: "0.2"}, {Value: "0.45", Label: "0.45"}, {Value: "1", Label: "1"}}, Value: level.Get, OnChange: func(v string) {
					level.Set(v)
					to := map[string]float64{"0.2": 0.2, "0.45": 0.45, "1": 1}[v]
					ui.Timing(cx, opacity, to, core.TimingConfig{Duration: ms(260), Easing: ui.EaseOutCubic})
				}},
			),
		),
	}}
}

// flipCard is two faces back to back: each hides while turned away.
func flipCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	angle := core.NewAnimatedValue(cx, 0)
	flipped := false
	flip := func() {
		flipped = !flipped
		to := 0.0
		if flipped {
			to = 180
		}
		ui.Spring(cx, angle, to, core.SpringConfig{Stiffness: 140, Damping: 16})
	}
	// A face's background, gradient and rim, light then dark.
	type paint struct{ bg, from, to, border core.Color }
	face := func(light, dark paint, rotate core.AnimatedNode, badgeText string, t Tone, degrees, title, body string) core.Node {
		return core.View{
			Style: core.Style{CornerRadius: ui.RadiusCard, BorderCurve: core.BorderCurveContinuous, Padding: core.All(16), JustifyContent: core.JustifySpaceBetween, Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), BorderWidth: 1, BackfaceHidden: true, Transform: core.Transform{Perspective: 800}, Animated: &core.AnimatedStyle{RotateY: rotate}},
			StyleFunc: func() core.Style {
				p, sh := light, []core.BoxShadow{ui.Inner(0, 1, 0, core.RGB(0xffffff)), ui.Shadow(0, 8, 20, 0, ui.Black(0.10))}
				if cx.Dark() {
					p, sh = dark, []core.BoxShadow{ui.Inner(0, 1, 0, ui.White(0.07)), ui.Shadow(0, 10, 24, 0, ui.Black(0.4))}
				}
				return core.Style{BorderColor: p.border, Background: p.bg, Gradients: []core.Gradient{core.LinearGradient(180, p.from, p.to)}, Shadows: sh}
			},
			Children: []core.Node{
				core.HStack(
					core.Style{AlignItems: core.AlignStretch, JustifyContent: core.JustifySpaceBetween},
					ui.Badge{Text: badgeText, Variant: t.Badge()},
					core.Text{Content: degrees, Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)},
				),
				core.VStack(
					core.Style{Gap: 2},
					core.Text{Content: title, Style: core.Style{FontSize: 20, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
					core.Text{Content: body, Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)},
				),
			},
		}
	}
	front := face(paint{core.RGB(0xeef2fc), core.RGB(0xf0f4fd), core.RGB(0xebf0fb), core.RGB(0xcdd8f3)},
		paint{core.RGB(0x1a2134), core.RGB(0x1e263b), core.RGB(0x1a2134), core.RGB(0x2b3a5c)},
		angle, "front", ToneInfo, "0°", Hint(cx, tr.StylesTapToFlip(), tr.StylesClickToFlip()), tr.StylesASpringTurnsItOn())
	back := face(paint{core.RGB(0xfbefe6), core.RGB(0xfcf2ea), core.RGB(0xfaebe0), core.RGB(0xf0cdb3)},
		paint{core.RGB(0x2a1d14), core.RGB(0x2f2116), core.RGB(0x291c13), core.RGB(0x4e3423)},
		core.Add(angle, core.Constant(180)), "back", ToneAccent, "180°", "BackfaceHidden", tr.StylesEachFaceHidesWhileTurned())
	return ui.Press{OnPress: flip, Scale: 0.98, Label: tr.StylesFlipTheCard(), Children: []core.Node{core.VStack(core.Style{Height: core.Pt(132)}, front, back)}}
}

func transformsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	// A slow sway on the platform, so the perspective reads as depth.
	sway := core.NewAnimatedValue(cx, -30)
	sine := ease(core.EasingSin, core.EaseModeInOut)
	run := cx.StartAnimation(core.Loop(core.Sequence(
		core.Timing(sway, 30, core.TimingConfig{Duration: ms(2200), Easing: sine}),
		core.Timing(sway, -30, core.TimingConfig{Duration: ms(2200), Easing: sine}),
	), 0), nil)
	cx.Cleanup(run.Stop)
	return Card{Title: tr.Styles3dTransforms(), Description: tr.StylesPerspectiveRotatexYSkewOrigin(), Children: []core.Node{
		flipCard(cx),
		grid(
			tile(cx, tileProps{label: tr.StylesPerspective(), code: "RotateY", note: tr.StylesSwayingDrivenNatively()},
				core.View{
					Style:     specimen(cx, core.Style{CornerRadius: 14, Transform: core.Transform{Perspective: 400}, Animated: &core.AnimatedStyle{RotateY: sway}}.WithBorder(1, ui.ColorInfo)),
					StyleFunc: func() core.Style { return core.Style{}.WithBg(tints.Info()) },
					Children: []core.Node{
						core.Text{Content: tr.StylesYAxis(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(ui.ColorInfo)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesTilt(), code: "RotateX: 40"},
				core.View{
					Style:     specimen(cx, core.Style{CornerRadius: 14, Transform: core.Transform{Perspective: 400, RotateX: 40}}.WithBorder(1, core.ColorAccent)),
					StyleFunc: func() core.Style { return core.Style{}.WithBg(tints.Accent()) },
					Children: []core.Node{
						core.Text{Content: tr.StylesXAxis(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorAccent)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesSkew(), code: "SkewX: -12"},
				core.View{
					Style:     specimen(cx, core.Style{CornerRadius: 10, Transform: core.Transform{SkewX: -12}}.WithBorder(1, core.ColorWarning)),
					StyleFunc: func() core.Style { return core.Style{}.WithBg(tints.Warn()) },
					Children: []core.Node{
						core.Text{Content: tr.StylesSkew(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorWarning)},
					},
				}),
			tile(cx, tileProps{label: tr.StylesOrigin(), code: "TransformOrigin", note: tr.StylesTopLeftRotated30()},
				core.VStack(
					core.Style{Width: core.Pt(112), Height: core.Pt(84)},
					core.View{Style: core.Style{Width: core.Pt(54), Height: core.Pt(54), CornerRadius: 6, Position: core.Absolute, Left: core.Pt(30), Top: core.Pt(14), BorderStyle: core.BorderDashed}.WithBorder(1, ui.ColorFaint)},
					core.View{Style: core.Style{Width: core.Pt(54), Height: core.Pt(54), CornerRadius: 6, Position: core.Absolute, Left: core.Pt(30), Top: core.Pt(14), Transform: core.Transform{Rotate: 30}, TransformOrigin: core.ObjectPosition{X: core.PositionAxis{Offset: core.Pct(0)}, Y: core.PositionAxis{Offset: core.Pct(0)}}}.WithBg(core.ColorDanger.Faded(0.55))},
					core.View{Style: core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: 4, Position: core.Absolute, Left: core.Pt(26), Top: core.Pt(10)}.WithBg(core.ColorText)},
				)),
		),
	}}
}

// numeralsCard is figures in their proportional and tabular widths, then
// small capitals and oldstyle figures: the font's OpenType features.
func numeralsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	figure := func(s string, v core.FontVariant) core.Node {
		t := core.Text{Content: s, Style: core.Style{FontSize: 22, FontWeight: core.FontWeightMedium}.WithColor(core.ColorText)}
		t.Style.FontVariant = v
		return t
	}
	column := func(head core.Node, v core.FontVariant) core.Node {
		return core.VStack(
			core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0), Gap: 4},
			head,
			figure("1,111.11", v),
			figure("8,888.88", v),
		)
	}
	tabular := core.Text{Content: "tabular-nums", Style: core.Style{FontSize: 12, FontFamily: ui.Mono}.WithColor(core.ColorAccent)}
	feature := func(label string, v core.FontVariant, name string) core.Node {
		l := core.Text{Content: label, Style: core.Style{FontSize: 18, FlexGrow: 1, FontVariant: v}.WithColor(core.ColorText)}
		return core.HStack(
			core.Style{AlignItems: core.AlignBaseline, Gap: 8},
			l,
			core.Text{Content: name, Style: core.Style{FontSize: 13, FontFamily: ui.Mono}.WithColor(ui.ColorFaint)},
		)
	}
	return Card{Title: tr.StylesNumerals(), Description: "FontVariant", Children: []core.Node{
		core.HStack(
			core.Style{AlignItems: core.AlignStretch, Gap: 12},
			column(core.Text{Content: tr.StylesProportional(), Style: core.Style{FontSize: 12}.WithColor(core.ColorTextMuted)}, 0),
			core.View{Style: core.Style{Width: core.Pt(1)}.WithBg(ui.ColorLine)},
			column(tabular, core.FontTabularNums),
		),
		core.View{Style: core.Style{Height: core.Pt(1)}.WithBg(ui.ColorLine)},
		feature(tr.StylesSmallCaps(), core.FontSmallCaps, "small-caps"),
		feature(tr.StylesOldstyle1234567890(), core.FontOldstyleNums, "oldstyle-nums"),
	}}
}

// rightToLeft is rows, start margins and text under a right-to-left
// layout: the app's language decides it, and LayoutDirection sets a
// view's own.
func rightToLeft(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	rtl := core.NewSignal(cx, false)
	tones := []core.ColorSource{core.ColorDanger, ui.ColorInfo, core.ColorSuccess}
	onTile := func() core.Color {
		if cx.Dark() {
			return core.RGB(0x151412)
		}
		return core.RGB(0xffffff)
	}
	var boxes []core.Node
	for i, c := range tones {
		b := core.VStack(
			core.Style{Width: core.Pt(44), Height: core.Pt(44), CornerRadius: 10, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadii: core.Corners{TopLeft: 22, TopRight: 10, BottomRight: 10, BottomLeft: 10}}.WithBg(c),
			core.Text{Content: itoa(i + 1), Style: core.Style{FontSize: 15, FontWeight: core.FontWeightBold}, StyleFunc: func() core.Style { return core.Style{}.WithColor(onTile()) }},
		)
		if i == 0 {
			b.Style.Margin = core.Edges{Left: 16}
		}
		boxes = append(boxes, b)
	}
	chip := func(c core.ColorSource, bg func() core.Color, n int) core.Node {
		return core.View{
			Style:     core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 10, BorderCurve: core.BorderCurveContinuous, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			StyleFunc: func() core.Style { return core.Style{}.WithBg(bg()) },
			Children:  []core.Node{core.Text{Content: itoa(n), Style: core.Style{FontSize: 13}.WithColor(c)}},
		}
	}
	var chips []core.Node
	for n := 1; n <= 12; n++ {
		chips = append(chips, chip(ui.ColorInfo, tints.Info, n))
	}
	monoNote := func(s string) func() string { return label(s) }
	return Card{Title: tr.StylesRightToLeft(), Description: "", Actions: []core.Node{
		ui.Button{Text: tr.StylesFlip(), Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() { toggled(rtl) }},
	}, Children: []core.Node{
		core.View{
			Style: core.Style{Gap: 12},
			StyleFunc: func() core.Style {
				d := core.DirectionLTR
				if rtl.Get() {
					d = core.DirectionRTL
				}
				return core.Style{LayoutDirection: d}
			},
			Children: []core.Node{
				Caption{LabelFunc: func() string {
					if rtl.Get() {
						return "LayoutDirection: RTL"
					}
					return "LayoutDirection: LTR"
				}},
				core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 8}, boxes...),
				core.Text{Content: tr.StylesTextAlignsToTheStart(), Style: core.Style{FontSize: 15, LineHeight: 21}.WithColor(core.ColorText)},
				Caption{Label: tr.StylesHorizontalScrollView(), Note: monoNote("Scroll")},
				core.Scroll{Horizontal: true, HideIndicator: true, Style: core.Style{Height: core.Pt(40)}, Children: []core.Node{
					core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 6}, chips...)}},
				Caption{Label: tr.StylesHorizontalList(), Note: monoNote("List")},
				core.List{Count: func() int { return 30 }, Horizontal: true, EstimatedSize: 46, HideIndicator: true, Gap: 6, Style: core.Style{Height: core.Pt(40)},
					Row: func(cx *core.Scope, r core.ListRow) core.Node {
						tints := ui.TintsOf(cx)
						return core.View{
							Style:     core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 10, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
							StyleFunc: func() core.Style { return core.Style{}.WithBg(tints.Accent()) },
							Children: []core.Node{
								core.Text{ContentFunc: func() string { return itoa(r.Index() + 1) }, Style: core.Style{FontSize: 13}.WithColor(core.ColorAccent)},
							},
						}
					}},
				core.View{Style: core.Style{Height: core.Pt(1)}.WithBg(ui.ColorLine)},
				core.Text{Content: tr.StylesTextalignstartTheStartSideRight(), Style: core.Style{FontSize: 13, TextAlign: core.TextAlignStart}.WithColor(core.ColorTextMuted)},
				core.Text{Content: "مرحبا بالعالم — WritingDirection RTL", Style: core.Style{FontSize: 13, WritingDirection: core.WritingRTL}.WithColor(core.ColorTextMuted)},
			},
		},
	}}
}

func gradientsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	tints := ui.TintsOf(cx)
	blue, yellow, pink := core.RGB(0x2563eb), core.RGB(0xfacc15), core.RGB(0xec4899)
	return Card{Title: tr.StylesGradients(), Description: tr.StylesLinearRadialAndConicMixed(), Actions: []core.Node{ui.Badge{Text: "NSGo"}}, Children: []core.Node{
		grid(
			tile(cx, tileProps{label: tr.StylesLinear(), code: "LinearGradient(90, …)"}, core.View{StyleFunc: specimenOf(cx, core.Style{CornerRadius: 14, Gradients: []core.Gradient{core.LinearGradient(90, blue, pink)}})}),
			tile(cx, tileProps{label: tr.StylesToACorner(), code: "ToTopRight"}, core.View{StyleFunc: specimenOf(cx, core.Style{CornerRadius: 14,
				Gradients: []core.Gradient{{ToCorner: core.ToTopRight, Stops: []core.ColorStop{{Color: blue}, {Color: yellow}}}}})}),
			tile(cx, tileProps{label: tr.StylesOklab(), note: tr.StylesNoGrayInTheMiddle()}, core.View{StyleFunc: specimenOf(cx, core.Style{CornerRadius: 14, Gradients: []core.Gradient{core.LinearGradient(90, blue, yellow)}})}),
			tile(cx, tileProps{label: "sRGB", code: "ColorSpaceSRGB"}, core.View{StyleFunc: specimenOf(cx, core.Style{CornerRadius: 14,
				Gradients: []core.Gradient{{Angle: 90, Space: core.ColorSpaceSRGB, Stops: []core.ColorStop{{Color: blue}, {Color: yellow}}}}})}),
			tile(cx, tileProps{label: tr.StylesRadial(), code: "RadialGradient"}, core.View{StyleFunc: specimenOf(cx, core.Style{CornerRadius: 14, Gradients: []core.Gradient{core.RadialGradient(yellow, pink, blue)}})}),
			tile(cx, tileProps{label: tr.StylesConicRepeating(), code: "ConicGradient · Repeating"}, core.HStack(
				core.Style{AlignItems: core.AlignStretch, Gap: 8},
				core.View{Style: core.Style{Width: core.Pt(64), Height: core.Pt(64), CornerRadius: 32, Gradients: []core.Gradient{core.ConicGradient(0, pink, yellow, blue, pink)}}},
				core.View{
					Style: core.Style{Width: core.Pt(64), Height: core.Pt(64), CornerRadius: 12},
					StyleFunc: func() core.Style {
						return core.Style{Gradients: []core.Gradient{{Angle: 45, Repeating: true, Space: core.ColorSpaceSRGB,
							Stops: []core.ColorStop{{Color: colors.Raised(), At: core.Pt(0)}, {Color: colors.Raised(), At: core.Pt(8)}, {Color: tints.Accent(), At: core.Pt(8)}, {Color: tints.Accent(), At: core.Pt(16)}}}}}
					},
				},
			)),
		),
	}}
}

func filtersCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	paint := []core.Gradient{core.LinearGradient(135, core.RGB(0xf43f5e), core.RGB(0xf59e0b), core.RGB(0x10b981), core.RGB(0x3b82f6))}
	art := func(name string, f ...core.Filter) core.Node {
		return core.VStack(
			core.Style{AlignItems: core.AlignCenter, Gap: 6},
			core.View{Style: core.Style{Width: core.Pt(56), Height: core.Pt(56), CornerRadius: 12, Gradients: paint, Filters: f}},
			core.Text{Content: name, Style: core.Style{FontSize: 12}.WithColor(core.ColorTextMuted)},
		)
	}
	stripes := func() core.Style {
		accent, surface := colors.Accent(), colors.Surface()
		return core.Style{Gradients: []core.Gradient{{Angle: 90, Repeating: true, Space: core.ColorSpaceSRGB, Stops: []core.ColorStop{
			{Color: accent, At: core.Pt(0)}, {Color: accent, At: core.Pt(6)}, {Color: surface, At: core.Pt(6)}, {Color: surface, At: core.Pt(12)}}}}}
	}
	pane := func(name string, s core.Style) core.Node {
		return core.VStack(
			core.Style{Width: core.Pt(88), Height: core.Pt(60), CornerRadius: 12, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}.Merge(s),
			core.Text{Content: name, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold}.WithColor(core.ColorText)},
		)
	}
	return Card{Title: tr.StylesFiltersBackdropsAndMasks(), Description: tr.StylesFiltersBackdropfiltersMaskBlendmode(), Actions: []core.Node{ui.Badge{Text: "NSGo"}}, Children: []core.Node{
		core.HStack(
			core.Style{AlignItems: core.AlignStretch, Wrap: core.Wrap, Gap: 10},
			art("none"),
			art("grayscale", core.Grayscale(1)),
			art("sepia", core.Sepia(1)),
			art(tr.StylesHue120(), core.HueRotate(120)),
			art("invert", core.Invert(1)),
			art(tr.StylesBlur4(), core.Blur(4)),
		),
		core.View{
			Style:     core.Style{Direction: core.Row, AlignItems: core.AlignStretch, Wrap: core.Wrap, Gap: 10, Padding: core.All(12), CornerRadius: ui.RadiusControl},
			StyleFunc: stripes,
			Children: []core.Node{
				pane("frosted", core.Style{BackdropFilters: []core.Filter{core.Blur(8)}}.WithBg(core.ColorSurface.Faded(0.4))),
				pane("glass", core.Style{BackdropFilters: []core.Filter{core.Blur(12)}, GlassEffect: core.GlassRegular, CornerRadius: 24}.WithBg(core.ColorSurface.Faded(0.3))),
				pane("masked", core.Style{Mask: &core.Gradient{Angle: 90, Stops: []core.ColorStop{{Color: core.RGB(0)}, {Color: 0}}}}.WithBg(ui.ColorInfo)),
				pane("multiply", core.Style{Background: core.RGB(0x60a5fa), BlendMode: core.BlendMultiply}),
			},
		},
	}}
}

func keyframesCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	dot := func(name string, k core.Keyframes, s core.Style) core.Node {
		return core.VStack(
			core.Style{AlignItems: core.AlignCenter, Gap: 8, Width: core.Pt(64)},
			core.View{Style: s.Merge(core.Style{Width: core.Pt(32), Height: core.Pt(32), Margin: core.Edges{Top: 8}, Animation: core.KeyframeAnimation{Keyframes: k}})},
			core.Text{Content: name, Style: core.Style{FontSize: 12}.WithColor(core.ColorTextMuted)},
		)
	}
	hoverBg := core.Style{}.WithBg(core.ColorAccent)
	hoverText := core.Style{}.WithColor(core.ColorText)
	return Card{Title: tr.StylesKeyframesAndGroupStyles(), Description: tr.StylesAnimationGroupstyle(), Actions: []core.Node{ui.Badge{Text: "NSGo"}}, Children: []core.Node{
		core.HStack(
			core.Style{AlignItems: core.AlignStretch, JustifyContent: core.JustifySpaceAround},
			dot("spin", core.KeyframesSpin, core.Style{CornerRadius: 16}.WithBorder(4, ui.ColorRaised).WithBorderTop(4, core.ColorAccent)),
			dot("ping", core.KeyframesPing, core.Style{CornerRadius: 16}.WithBg(core.ColorAccent)),
			dot("pulse", core.KeyframesPulse, core.Style{CornerRadius: 6}.WithBg(core.ColorAccent)),
			dot("bounce", core.KeyframesBounce, core.Style{CornerRadius: 16}.WithBg(core.ColorAccent)),
		),
		core.View{
			Role:    core.RoleButton,
			Label:   tr.StylesHoverThisRow(),
			OnPress: func(core.PressEvent) {},
			Style:   core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(12), CornerRadius: ui.RadiusControl, Group: "row"}.WithBorder(1, ui.ColorLine).WithHover(core.Style{}.WithBorderColor(core.ColorAccent)),
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 14, Transition: core.Transition{Duration: 150 * time.Millisecond}, GroupStyle: &core.GroupStyle{Name: "row", Hover: &hoverBg, Active: &core.Style{Transform: core.Transform{Scale: 0.85}}}}.WithBg(ui.ColorRaised)},
				core.Text{Content: Hint(cx, tr.StylesPressThisRowItsDot(), tr.StylesHoverThisRowItsDot()), Style: core.Style{FontSize: 14, GroupStyle: &core.GroupStyle{Name: "row", Hover: &hoverText}}.WithColor(core.ColorTextMuted)},
			},
		},
	}}
}

// stylesDemo is how views draw: corners, borders, shadows, clipping,
// stacking, 3D transforms, numerals and direction, then NSGo's
// gradients, filters, keyframes and group styles.
func stylesDemo(cx *core.Scope) core.Node {
	return demoPage(cx, pageProps{}, cornersCard, bordersCard, shadowsCard, layersCard, transformsCard, numeralsCard, rightToLeft,
		gradientsCard, filtersCard, keyframesCard)
}
