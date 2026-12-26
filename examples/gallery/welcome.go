package main

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// sourceURL is NSGo's repository.
const sourceURL = "https://github.com/nsgo-dev/nsgo"

// welcomeDemo is the page the gallery opens on: what NSGo is, in the middle
// of welcomeArt, with the ways to its source and to every demo.
func welcomeDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	title := core.Style{FontSize: 72, LineHeight: 80, LetterSpacing: -2.5}
	if !shell.desktop() {
		title = core.Style{FontSize: 60, LineHeight: 68, LetterSpacing: -2}
	}
	centered := core.Style{AlignItems: core.AlignCenter, TextAlign: core.TextAlignCenter}
	blocks := []core.Node{
		// The shadow's box stays within the icon, whose corners are its own.
		core.View{Children: []core.Node{
			core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8), Bottom: core.Pt(8), Left: core.Pt(8), CornerRadius: 24,
				Shadows: []core.BoxShadow{{Offset: core.Point{Y: 12}, Blur: 24, Color: core.ColorAccent.Faded(0.25)}}}},
			core.Image{Source: core.ImageSource{Data: logoPNG}, ElementsHidden: true, Style: core.Style{Width: core.Pt(88), Height: core.Pt(88)}},
		}},
		core.VStack(
			centered.Merge(core.Style{Gap: 10, Padding: core.Edges{Top: 28}}),
			core.Text{Content: "NSGo", Role: core.RoleHeader, TestID: "welcome-title", Style: title.Merge(core.Style{FontWeight: 800, Color: core.ColorText})},
			core.Text{Content: tr.WelcomeTagline(), Style: core.Style{FontSize: 20, LineHeight: 28, FontWeight: core.FontWeightSemibold, Color: core.ColorText}},
			core.Text{Content: tr.WelcomeSummary(), Style: core.Style{MaxWidth: core.Pt(440), FontSize: 15, LineHeight: 23, Color: core.ColorTextMuted}},
		),
	}
	// A TV has neither a browser nor the demos' search.
	if core.Untracked(cx, cx.Env().Idiom) != core.IdiomTV {
		pill := core.Style{CornerRadius: 24, BorderCurve: core.BorderCurveCircular}
		blocks = append(blocks, core.HStack(
			core.Style{Wrap: core.Wrap, JustifyContent: core.JustifyCenter, Gap: 12, Padding: core.Edges{Top: 30}},
			ui.Button{Text: "github.com/nsgo-dev/nsgo", Icon: lucide.GitBranch, Variant: ui.ButtonOutline, Size: ui.SizeLarge, TestID: "welcome-source",
				Style: pill.Merge(core.Style{Background: core.ColorSurface}), OnPress: func() { cx.OpenURL(sourceURL, nil) }},
			ui.Button{Text: tr.AppSearchDemos(), Icon: lucide.Search, Shortcut: searchKey, Size: ui.SizeLarge, TestID: "welcome-search",
				Style: pill, OnPress: func() { shell.searchOpen.Set(true) }},
		))
	}
	var platforms []core.Node
	for _, name := range []string{"macOS", "Windows", "Linux", "iOS", "Android", "Web"} {
		platforms = append(platforms, ui.Badge{Text: name, Style: core.Style{Background: core.Transparent, BorderColor: core.ColorBorder}})
	}
	blocks = append(blocks, core.HStack(core.Style{Wrap: core.Wrap, JustifyContent: core.JustifyCenter, Gap: 8, Padding: core.Edges{Top: 28}}, platforms...))
	for i, b := range blocks {
		blocks[i] = Appear{Index: i * 2, Children: []core.Node{core.VStack(centered, b)}}
	}
	return core.Scroll{TestID: "demo-scroll", FlexContent: true, Style: fillPage, Children: []core.Node{
		core.View{Style: centered.Merge(core.Style{FlexGrow: 1, JustifyContent: core.JustifyCenter}), Children: blocks, StyleFunc: func() core.Style {
			return core.Style{Padding: core.Edges{Top: 24, Right: 24, Bottom: core.Insets(cx).Bottom + 56, Left: 24}}
		}},
	}}
}

// welcomeScreen is p, the narrow layout's page of welcomeDemo, with its art
// under the header, the system's or the app's own.
func welcomeScreen(cx *core.Scope, p base.NavPage) base.NavPage {
	content := core.VStack(fillPage, core.Func(welcomeDemo))
	if os := cx.Env().OS(); (os == core.OSIOS || os == core.OSAndroid) && !cx.Env().Simulated() {
		p.HeaderTransparent, p.HeaderStyle = true, core.Style{Color: core.ColorText, TintColor: core.ColorAccent}
	} else {
		p.HeaderHidden = true
		content.Children = append([]core.Node{pageHeader(cx, pageHeaderProps{title: p.Title, transparent: true})}, content.Children...)
	}
	p.Header, p.Children = nil, []core.Node{core.Func(welcomeArt), content}
	return p
}

// welcomeArt is what lies behind the welcome page and the header over it: a
// slanted field of the demos' icons, faint and fading toward the middle,
// over a soft light from the top corner. The field is drawn at a size that
// changes only every welcomeStep points, so resizing the window clips it
// rather than drawing it again, and the light is the view's own gradient.
func welcomeArt(cx *core.Scope) core.Node {
	var icons []*core.SVG
	for _, d := range allDemos() {
		icons = append(icons, d.icon())
	}
	field := core.NewSignal(cx, core.Size{})
	fill := core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
	return core.View{TestID: "welcome-art", PointerEvents: core.PointerEventsNone, Style: fill.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Overflow: core.Hidden, Background: core.ColorBackground}),
		StyleFunc: func() core.Style {
			light := float32(0.06)
			if cx.Dark() {
				light = 0.08
			}
			accent := cx.Palette().Accent
			corner := core.RadialGradient(accent.Faded(light), accent.Faded(0))
			corner.Center = core.ObjectPosition{X: core.PositionAxis{Offset: core.Pct(100)}, Y: core.PositionAxis{Offset: core.Pct(0)}}
			return core.Style{Gradients: []core.Gradient{corner}}
		},
		OnLayout: func(b core.Bounds) {
			field.Set(core.Size{Width: welcomeSide(b.Size.Width), Height: welcomeSide(b.Size.Height)})
		},
		Children: []core.Node{
			core.Canvas{ElementsHidden: true, TestID: "welcome-icons", Style: core.Style{FlexShrink: core.NoShrink},
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(field.Get().Width), Height: core.Pt(field.Get().Height)}
				},
				Draw: func(d *core.Drawing, size core.Size) { drawWelcomeIcons(d, size, icons, ui.ColorsOf(cx).Text()) },
			},
		}}
}

// welcomeStep is what the welcome page's field of icons grows by.
const welcomeStep = 480

// welcomeSide is a side of the field that covers side.
func welcomeSide(side core.Points) core.Points {
	return core.Points(math.Ceil(float64(side)/welcomeStep) * welcomeStep)
}

// drawWelcomeIcons draws icons in slanted rows over size, fainter toward the
// middle.
func drawWelcomeIcons(d *core.Drawing, size core.Size, icons []*core.SVG, ink core.Color) {
	const step, side, slant = 76, 20, -14 * math.Pi / 180
	w, h := float64(size.Width), float64(size.Height)
	sin, cos := math.Sincos(slant)
	d.Translate(float32(w/2), float32(h/2)).Rotate(slant)
	n := int(math.Hypot(w, h)/2/step) + 1
	for row := -n; row <= n; row++ {
		for col := -n; col <= n; col++ {
			x, y := float64(col)*step, float64(row)*step
			if row%2 != 0 {
				x += step / 2
			}
			// across and down are where it lands, 1 at the edges.
			across, down := (x*cos-y*sin)/(w/2), (x*sin+y*cos)/(h/2)
			if math.Abs(across) > 1 || math.Abs(down) > 1 {
				continue
			}
			d.SetFillColor(ink.Faded(0.065 * float32(min(math.Hypot(across, down), 1))))
			// Each row starts elsewhere in the icons, so none line up.
			d.DrawSVGIn(icons[((row+n)*37+col+n)%len(icons)], float32(x)-side/2, float32(y)-side/2, side, side)
		}
	}
}
