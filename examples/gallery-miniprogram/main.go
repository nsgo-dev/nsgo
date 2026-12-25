// Command gallery-miniprogram is the gallery for mini programs: the components a mini program shows, in examples/gallery's look, small enough for the 2 MB package WeChat, QQ, Alipay and Douyin hold a mini program's module to, which examples/gallery is far past. An index of the demos by group pushes each demo over it, a page of cards under a header that goes back. Build it with go tool nsgo build examples/gallery-miniprogram, which builds the four mini programs, and add -target miniprogram_wechat -run to open WeChat's in its DevTools.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func main() { nsgo.Run(Root, nsgo.WindowSize(390, 760)) }

// demo is an entry of the index: name is its ID and title, mark the letters on its tile, and screen its page's cards.
type demo struct {
	name, mark, detail string
	screen             func(cx *core.Scope, g *gallery) []core.Node
}

// group is demos by what they show.
type group struct {
	name  string
	demos []demo
}

// groups are the demos, grouped as examples/gallery groups its own.
var groups = []group{
	{"Actions", []demo{
		{"Button", "Bt", "Variants, sizes and a counter", buttonDemo},
	}},
	{"Inputs", []demo{
		{"Input", "In", "Text fields and what they hold", inputDemo},
		{"Toggles", "Tg", "Switches, checkboxes and radios", togglesDemo},
		{"Slider", "Sl", "A value dragged along a track", sliderDemo},
	}},
	{"Display", []demo{
		{"Badge", "Bd", "Badges, avatars and progress", badgeDemo},
		{"Image", "Im", "Pictures from the package and the web", imageDemo},
	}},
	{"Data", []demo{
		{"List", "Li", "A long list that selects a row", listDemo},
	}},
	{"Layout", []demo{
		{"Layout", "Ly", "Rows, growing and wrapping", layoutDemo},
	}},
	{"Navigation", []demo{
		{"Tabs", "Tb", "Tabs that switch a view", tabsDemo},
		{"NavStack", "Nv", "Pages pushed and popped", navigationDemo},
	}},
	{"Platform", []demo{
		{"Services", "Sv", "Alerts, the clipboard and storage", servicesDemo},
	}},
}

// findDemo returns the demo named name.
func findDemo(name string) (demo, bool) {
	for _, g := range groups {
		for _, d := range g.demos {
			if d.name == name {
				return d, true
			}
		}
	}
	return demo{}, false
}

// route is a page of the stack: the index (no demo), a demo, or a page the NavStack demo pushed, depth deep.
type route struct {
	demo  string
	depth int
}

// gallery is what the pages share: the stack they are on.
type gallery struct {
	nav *base.Nav[route]
}

// Root is the gallery: the index, with the demos pushed over it.
func Root(cx *core.Scope) core.Node {
	g := &gallery{nav: base.NewNav(cx, route{})}
	return core.VStack(fillPage.Merge(core.Style{Background: core.ColorBackground, Color: core.ColorText}),
		g.nav.Stack(fillPage, func(cx *core.Scope, r route, _ func() int) base.NavPage {
			switch {
			case r.depth > 0:
				return g.page("Page "+itoa(r.depth), "page-"+itoa(r.depth), cards(pushedPage(g, r.depth)))
			case r.demo != "":
				d, _ := findDemo(r.demo)
				return g.page(d.name, "screen-"+d.name, cards(d.screen(cx, g)))
			}
			// The index is under the platform's navigation bar, which names the app.
			p := g.page("Gallery", "index", g.index())
			p.Header = nil
			return p
		}),
	)
}

// page is a page of the stack under its header.
func (g *gallery) page(title, id string, content core.Node) base.NavPage {
	return base.NavPage{Title: title, TestID: id, Header: g.header(title),
		HeaderStyle: core.Style{Background: core.ColorBackground, Color: core.ColorText, TintColor: core.ColorAccent},
		Style:       core.Style{Background: core.ColorBackground},
		Children:    []core.Node{content}}
}

// header is a page's header where the app draws it, as mini programs have it: back while the page is above another, and the title.
func (g *gallery) header(title string) core.Node {
	heading := text(title, 15, semibold, core.ColorText)
	heading.MaxLines, heading.Role, heading.Style.FlexGrow, heading.Style.FlexShrink = 1, core.RoleHeader, 1, core.Shrink(1)
	return core.HStack(
		core.Style{Height: core.Pt(44), Gap: 8, Padding: core.Symmetric(0, 12), Borders: core.Edges{Bottom: 1},
			Background: core.ColorBackground, BorderColors: core.EdgeColors{Bottom: colorLine}},
		core.Show{When: func() bool { return g.nav.Depth() > 0 }, Then: func(*core.Scope) core.Node {
			return core.View{OnPress: func(core.PressEvent) { g.nav.Pop(1) }, Role: core.RoleButton, Label: "Back", TestID: "back", HitSlop: core.All(6),
				Style: core.Style{Height: core.Pt(32), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Edges{Left: 4, Right: 10}, CornerRadius: radiusControl,
					Active: &core.Style{Background: core.ColorSurfacePressed}},
				Children: []core.Node{text("‹", 22, regular, core.ColorAccent), text("Back", 13, medium, core.ColorAccent)}}
		}},
		heading,
	)
}

// index is the demos by group, each a card of rows, as the gallery's phone layout lists them.
func (g *gallery) index() core.Node {
	var nodes []core.Node
	for _, grp := range groups {
		var rows []core.Node
		for i, d := range grp.demos {
			rows = append(rows, demoRow(d, i == 0, func() { g.nav.Push(route{demo: d.name}) }))
		}
		nodes = append(nodes, core.View{TestID: "group-" + grp.name, Style: core.Style{Gap: 8}, Children: []core.Node{
			core.HStack(core.Style{AlignItems: core.AlignBaseline, Padding: core.Symmetric(0, 4)},
				core.Text{Content: grp.name, Role: core.RoleHeader, Style: core.Style{FlexGrow: 1, FontSize: 13, FontWeight: semibold,
					LetterSpacing: 0.4, TextTransform: core.TextTransformUppercase, Color: core.ColorTextMuted}},
				core.Text{Content: itoa(len(grp.demos)), Style: core.Style{FontSize: 12, FontFamily: core.FontMonospace, Color: colorFaint}},
			),
			core.VStack(core.Style{CornerRadius: radiusCard, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1, Overflow: core.Hidden,
				Background: core.ColorSurface, BorderColor: core.ColorBorder}, rows...),
		}})
	}
	return core.Scroll{TestID: "home", Style: fillPage, Children: []core.Node{
		core.VStack(core.Style{Gap: 20, Padding: core.All(16)}, nodes...),
	}}
}

// demoRow is a demo in the index: its tile, name and what it shows.
func demoRow(d demo, first bool, open func()) core.Node {
	s := core.Style{Gap: 14, Padding: core.All(12), BorderColors: core.EdgeColors{Top: colorLine}}
	if !first {
		s.Borders = core.Edges{Top: 1}
	}
	detail := text(d.detail, 13, regular, core.ColorTextMuted)
	detail.MaxLines = 2
	return core.View{OnPress: func(core.PressEvent) { open() }, Role: core.RoleButton, Label: d.name, TestID: "nav-" + d.name,
		Style: core.Style{Active: &core.Style{Background: core.ColorSurfacePressed}},
		Children: []core.Node{core.HStack(s,
			tile(d.mark, 38),
			core.VStack(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, text(d.name, 16, medium, core.ColorText), detail),
			text("›", 20, regular, colorFaint),
		)}}
}

// tile is a rounded tile size points square around a mark, where the gallery shows the demo's icon.
func tile(mark string, size core.Points) core.Node {
	return core.VStack(core.Style{Width: core.Pt(size), Height: core.Pt(size), CornerRadius: size * 0.25, BorderCurve: core.BorderCurveContinuous,
		BorderWidth: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
		BorderColor: core.ColorBorder, Background: colorRaised},
		text(mark, size*0.36, semibold, core.ColorAccent))
}
