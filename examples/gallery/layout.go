package main

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// layoutDemo is the layout NSGo ports from Taffy: flexbox, wrapping,
// growing and shrinking, positioning, grid, intrinsic sizes, stacking,
// direction and block layout. NSH's gallery has no page of its own for
// it; this one is in its look.
func layoutDemo(cx *core.Scope) core.Node {
	tints := ui.TintsOf(cx)
	fin := ui.FinOf(cx)
	// paintedBox is a box of style, its colors fill's (raised when nil).
	paintedBox := func(label string, style core.Style, fill func() core.Style) core.Node {
		sf := func() core.Style { return fin.Raised().Style() }
		if fill != nil {
			sf = func() core.Style {
				s := fin.Raised().Over(core.Style{}).Merge(fill())
				s.Gradients = nil
				return s
			}
		}
		return core.View{
			Style:     core.Style{CornerRadius: 8, Padding: core.Symmetric(8, 12), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Background: ui.ColorRaised, BorderWidth: 1, BorderColor: core.ColorBorder}.Merge(style),
			StyleFunc: sf,
			Children: []core.Node{
				core.Text{Content: label, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: core.ColorText}},
			},
		}
	}
	box := func(label string, style core.Style) core.Node { return paintedBox(label, style, nil) }
	tinted := func() core.Style {
		return core.Style{Background: tints.Accent(), BorderColor: core.ColorAccent.Faded(0.4)}
	}
	tintedBox := func(label string, style core.Style) core.Node { return paintedBox(label, style, tinted) }
	frame := func(style core.Style, children ...core.Node) core.Node {
		return core.VStack(
			core.Style{CornerRadius: 10, Padding: core.All(8), Gap: 8, Background: core.ColorSurface, BorderWidth: 1, BorderColor: ui.ColorLine}.Merge(style),
			children...,
		)
	}

	rows := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		var justify []core.Node
		for _, j := range []struct {
			name string
			v    core.Justify
		}{{"JustifyStart", core.JustifyStart}, {"JustifyCenter", core.JustifyCenter}, {"JustifySpaceBetween", core.JustifySpaceBetween}, {"JustifySpaceEvenly", core.JustifySpaceEvenly}} {
			justify = append(justify, API{Text: j.name},
				frame(core.Style{Direction: core.Row, JustifyContent: j.v}, box("A", core.Style{}), box("B", core.Style{}), box("C", core.Style{})))
		}
		justify = append(justify, API{Text: "Column, AlignCenter"},
			frame(core.Style{AlignItems: core.AlignCenter}, box(tr.LayoutOne(), core.Style{}), box(tr.LayoutTwoWider(), core.Style{}), box(tr.LayoutThree(), core.Style{})))
		return Section{Title: tr.LayoutRowAndColumn(), Note: "Direction · JustifyContent", Children: justify}
	}

	wrapCard := func(cx *core.Scope) core.Node {
		var chips []core.Node
		for i, w := range []string{"flex", "wrap", "lays", "children", "onto", "more", "lines", "when", "they", "run", "out", "of", "room"} {
			if i%2 == 1 {
				chips = append(chips, tintedBox(w, core.Style{CornerRadius: 14}))
			} else {
				chips = append(chips, box(w, core.Style{CornerRadius: 14}))
			}
		}
		return Section{Title: "Wrap", Note: "Wrap", Children: []core.Node{frame(core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6}, chips...)}}
	}

	grow := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutGrowAndShrink(), Note: "FlexGrow · FlexShrink · AutoMargin", Children: []core.Node{
			frame(core.Style{Direction: core.Row}, box("1", core.Style{FlexGrow: 1}), box("2", core.Style{FlexGrow: 2}), box("3", core.Style{FlexGrow: 3})),
			frame(core.Style{Direction: core.Row}, box(tr.LayoutFixed120(), core.Style{Width: core.Pt(120)}), box(tr.Layout900WideShrinksToFit(), core.Style{Width: core.Pt(900), FlexShrink: core.Shrink(1)})),
			frame(core.Style{Direction: core.Row}, box(tr.LayoutStart(), core.Style{}), box(tr.LayoutPushedToTheEnd(), core.Style{AutoMargin: core.SideLeft})),
		}}
	}

	absolute := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutAbsolutePositioning(), Note: "Position: Absolute", Children: []core.Node{
			frame(core.Style{Height: core.Pt(120)},
				box(tr.LayoutTopLeft(), core.Style{Position: core.Absolute, Top: core.Pt(8), Left: core.Pt(8)}),
				box(tr.LayoutBottomRight(), core.Style{Position: core.Absolute, Bottom: core.Pt(8), Right: core.Pt(8)}),
				tintedBox(tr.LayoutCentered(), core.Style{Position: core.Absolute, Top: core.Pct(50), Left: core.Pct(50),
					Transform: core.Transform{TranslateXPercent: -50, TranslateYPercent: -50}}),
				core.VStack(
					core.Style{Width: core.Pt(20), Height: core.Pt(20), CornerRadius: 10, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Position: core.Absolute, Top: core.Pt(-6), Right: core.Pt(-6), Background: core.ColorDanger},
					core.Text{Content: "3", Style: core.Style{FontSize: 11, FontWeight: core.FontWeightBold, Color: core.RGB(0xffffff)}},
				),
			),
		}}
	}

	grid := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		var cells []core.Node
		for i := 1; i <= 7; i++ {
			cells = append(cells, box(itoa(i), core.Style{Height: core.Pt(44)}))
		}
		return Section{Title: tr.LayoutGrid(), Note: "DisplayGrid", Children: []core.Node{
			API{Text: `GridTemplateColumns: "repeat(3, 1fr)"`},
			core.View{
				Style: core.Style{Display: core.DisplayGrid, GridTemplateColumns: "repeat(3, 1fr)", GridAutoRows: "44px", Gap: 8},
				Children: []core.Node{
					tintedBox(tr.LayoutSpan2(), core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}),
					box("B", core.Style{}),
					box("C", core.Style{}),
					tintedBox(tr.Layout2Rows(), core.Style{GridRow: core.GridLines{Start: core.GridSpan(2)}}),
					box("E", core.Style{}),
					box("F", core.Style{}),
					box("G", core.Style{}),
					box("H", core.Style{}),
				},
			},
			API{Text: `"repeat(auto-fill, minmax(80px, 1fr))"`},
			core.View{Style: core.Style{Display: core.DisplayGrid, GridTemplateColumns: "repeat(auto-fill, minmax(80px, 1fr))", Gap: 8}, Children: cells},
		}}
	}

	positions := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		fin := ui.FinOf(cx)
		// Each group holds its rows, so its header stops at the group's
		// end.
		var groups []core.Node
		for _, name := range []string{tr.LayoutFruit(), tr.LayoutVegetables(), tr.LayoutGrains()} {
			g := []core.Node{
				core.VStack(
					core.Style{Padding: core.Symmetric(6, 10), Position: core.Sticky, Top: core.Pt(0), Background: ui.ColorRaised, Borders: core.Edges{Bottom: 1}, BorderColors: core.EdgeColors{Bottom: ui.ColorLine}},
					core.Text{Content: name, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorAccent}},
				),
			}
			for i := 1; i <= 4; i++ {
				g = append(g, core.Text{Content: name + " " + itoa(i), Style: core.Style{Padding: core.Symmetric(7, 10), FontSize: 13, Color: core.ColorText}})
			}
			groups = append(groups, core.VStack(core.Style{}, g...))
		}
		shown := core.NewSignal(cx, false)
		return Section{Title: tr.LayoutStaticStickyAndFixed(), Note: "Position", Children: []core.Node{
			Note{Text: tr.LayoutStaticIgnoresInsetsAndLets()},
			frame(core.Style{Height: core.Pt(80)},
				core.VStack(
					core.Style{Padding: core.All(4), Position: core.Static, Top: core.Pt(40)},
					box(tr.LayoutAbsoluteInTheFrame(), core.Style{Position: core.Absolute, Bottom: core.Pt(4), Right: core.Pt(4)}),
				),
			),
			core.Scroll{Style: surfaceBox(cx, 160).Merge(core.Style{Overflow: core.Hidden}), StyleFunc: surfaceInk(cx), Children: groups},
			ui.Button{Text: tr.LayoutShowAFixedNote(), Variant: ui.ButtonSecondary, OnPress: func() { toggled(shown) }},
			core.Show{When: shown.Get, Then: func(*core.Scope) core.Node {
				return core.View{
					Style:     core.Style{Padding: core.Symmetric(10, 14), CornerRadius: ui.RadiusControl, Position: core.Fixed, Right: core.Pt(24), Bottom: core.Pt(24), ZIndex: 10, Background: ui.ColorLight},
					StyleFunc: func() core.Style { return core.Style{Shadows: fin.Light().Shadows} },
					Children: []core.Node{
						core.Text{Content: tr.LayoutFixedToTheWindow(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: ui.ColorOnLight}},
					},
				}
			}},
		}}
	}

	intrinsic := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutIntrinsicSizes(), Note: "MinContent · MaxContent · FitContent", Children: []core.Node{
			frame(core.Style{AlignItems: core.AlignStart},
				tintedBox(tr.LayoutMinContentEachWordOn(), core.Style{Width: core.MinContent}),
				tintedBox(tr.LayoutMaxContentOneLine(), core.Style{Width: core.MaxContent}),
				tintedBox(tr.LayoutFitContentOneLineUp(), core.Style{Width: core.FitContent}),
			),
		}}
	}

	stacking := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutStacking(), Note: "ZIndex", Children: []core.Node{
			frame(core.Style{Direction: core.Row, Height: core.Pt(90)},
				tintedBox("ZIndex 2", core.Style{Width: core.Pt(100), Height: core.Pt(60), ZIndex: 2}),
				box("0", core.Style{Width: core.Pt(100), Height: core.Pt(60), Margin: core.Edges{Left: -30, Top: 20}}),
				paintedBox("ZIndex 1", core.Style{Width: core.Pt(100), Height: core.Pt(60), Margin: core.Edges{Left: -30}, ZIndex: 1}, func() core.Style { return core.Style{Background: ui.ColorInset} }),
			),
		}}
	}

	direction := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutDirection(), Note: "LayoutDirection · WritingDirection", Children: []core.Node{
			frame(core.Style{Direction: core.Row, LayoutDirection: core.DirectionRTL}, box("first", core.Style{}), box("second", core.Style{}), box("third", core.Style{})),
			frame(core.Style{},
				core.Text{Content: "שלום עולם, hello world", Style: core.Style{FontSize: 13, WritingDirection: core.WritingAuto, Color: core.ColorText}},
				core.Text{Content: "Hello world, שלום עולם", Style: core.Style{FontSize: 13, WritingDirection: core.WritingAuto, Color: core.ColorText}},
			),
		}}
	}

	block := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Section{Title: tr.LayoutBlock(), Note: "DisplayBlock", Children: []core.Node{
			frame(core.Style{Display: core.DisplayBlock},
				box(tr.LayoutMarginBottom16(), core.Style{Margin: core.Edges{Bottom: 16}}),
				box(tr.LayoutMarginTop16TheGap(), core.Style{Margin: core.Edges{Top: 16}}),
				box(tr.LayoutWidth60CenteredByAuto(), core.Style{Width: core.Pct(60), AutoMargin: core.SidesHorizontal, Margin: core.Edges{Top: 8}}),
			),
		}}
	}

	return demoPage(cx, pageProps{}, rows, wrapCard, grow, absolute, grid, positions, intrinsic, stacking, direction, block)
}
