package core

import (
	"testing"
	"time"
)

var benchLayoutNodeSink Node

func BenchmarkViewCardLiteral(b *testing.B) {
	a := Text{Content: "Alice"}
	c := Text{Content: "alice@example.com"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutNodeSink = View{
			Style: Style{
				Direction:    Row,
				AlignItems:   AlignCenter,
				Gap:          12,
				Padding:      All(16),
				Background:   RGB(0xffffff),
				CornerRadius: 12,
			},
			Children: []Node{a, c},
		}
	}
}

func BenchmarkHStackCard(b *testing.B) {
	a := Text{Content: "Alice"}
	c := Text{Content: "alice@example.com"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutNodeSink = HStack(
			Style{Gap: 12, Padding: All(16), Background: ColorSurface, CornerRadius: 12},
			a, c,
		)
	}
}

func BenchmarkHStackCardLiteralColor(b *testing.B) {
	a := Text{Content: "Alice"}
	c := Text{Content: "alice@example.com"}
	bg := RGB(0xffffff)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutNodeSink = HStack(
			Style{Gap: 12, Padding: All(16), Background: bg, CornerRadius: 12},
			a, c,
		)
	}
}

func BenchmarkHStackBorderTopNamedThemeColor(b *testing.B) {
	a := Text{Content: "Alice"}
	c := Text{Content: "alice@example.com"}
	line := ThemeColor("line")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutNodeSink = HStack(
			Style{Gap: 12, Padding: All(16), CornerRadius: 12, Borders: Edges{Top: 1}, BorderColors: EdgeColors{Top: line}},
			a, c,
		)
	}
}

var (
	benchCardNames  = []string{"Alice", "Bob"}
	benchCardEmails = []string{"alice@example.com", "bob@example.com"}
)

func BenchmarkFullCardLiteral(b *testing.B) {
	textCol := RGB(0x111111)
	mutedCol := RGB(0x666666)
	bg := RGB(0xffffff)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchLayoutNodeSink = View{
			Style: Style{
				Direction:    Row,
				AlignItems:   AlignCenter,
				Gap:          12,
				Padding:      All(16),
				Background:   bg,
				CornerRadius: 12,
			},
			Children: []Node{
				Text{Content: name, Style: Style{FontSize: 16, FontWeight: FontWeightSemibold, Color: textCol}},
				Text{Content: email, Style: Style{FontSize: 13, Color: mutedCol}},
			},
		}
	}
}

func BenchmarkFullCardHStack(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchLayoutNodeSink = HStack(
			Style{Gap: 12, Padding: All(16), Background: ColorSurface, CornerRadius: 12},
			Text{Content: name, Style: Style{FontSize: 16, FontWeight: FontWeightSemibold, Color: ColorText}},
			Text{Content: email, Style: Style{FontSize: 13, Color: ColorTextMuted}},
		)
	}
}

func BenchmarkFullCardHStackLiteralColors(b *testing.B) {
	textCol := RGB(0x111111)
	mutedCol := RGB(0x666666)
	bg := RGB(0xffffff)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchLayoutNodeSink = HStack(
			Style{Gap: 12, Padding: All(16), Background: bg, CornerRadius: 12},
			Text{Content: name, Style: Style{FontSize: 16, FontWeight: FontWeightSemibold, Color: textCol}},
			Text{Content: email, Style: Style{FontSize: 13, Color: mutedCol}},
		)
	}
}

func BenchmarkThemeSwitchSteadyState(b *testing.B) {
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		return VStack(Style{Padding: All(16)},
			HStack(Style{Gap: 12, Padding: All(16), Background: ColorSurface, CornerRadius: 12},
				View{Style: Style{Width: Pt(48), Height: Pt(48), CornerRadius: 24, Background: ColorAccent}},
				View{Style: Style{Width: Pt(120), Height: Pt(40), CornerRadius: 8, Background: ColorSurface, BorderWidth: 1, BorderColor: ColorBorder}},
				Spacer(),
				View{Style: Style{Width: Pt(64), Height: Pt(28), CornerRadius: 6, Background: ColorSurfaceHover}},
			),
		)
	})
	// Warm both light and dark interned ViewStyle entries before measuring steady state.
	tree.CommitShared()
	tree.SetAppearance(AppearanceDark)
	tree.CommitShared()
	tree.SetAppearance(AppearanceLight)
	tree.CommitShared()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			tree.SetAppearance(AppearanceDark)
		} else {
			tree.SetAppearance(AppearanceLight)
		}
		tree.CommitShared()
	}
}

func BenchmarkFormatIntSteadyState(b *testing.B) {
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	var count *Signal[int]
	tree.Mount(func(cx *Scope) Node {
		count = NewSignal(cx, 10)
		return HStack(Style{Padding: All(8)},
			Text{ContentFunc: Format("Count: %d", count), Style: Style{Color: ColorText}},
		)
	})
	tree.CommitShared()
	count.Set(11)
	tree.CommitShared()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		count.Set(10 + i&1)
		tree.CommitShared()
	}
}

func BenchmarkIconStaticFunc(b *testing.B) {
	svg := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M2 2h20v20H2z" fill="currentColor"/></svg>`))
	accessor := func() *SVG { return svg }
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchLayoutNodeSink = Icon{SVGFunc: accessor, Style: Style{Width: Pt(16), Height: Pt(16), Color: ColorText}}
	}
}

func BenchmarkIconStaticThemeSwitchSteadyState(b *testing.B) {
	svg := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M2 2h20v20H2z" fill="currentColor"/></svg>`))
	accessor := func() *SVG { return svg }
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		return HStack(Style{Gap: 8},
			Icon{SVGFunc: accessor, Style: Style{Width: Pt(16), Height: Pt(16), Color: ColorText}},
			Icon{SVG: svg, Style: Style{Width: Pt(16), Height: Pt(16), Color: ColorAccent}},
		)
	})
	tree.CommitShared()
	tree.SetAppearance(AppearanceDark)
	tree.CommitShared()
	tree.SetAppearance(AppearanceLight)
	tree.CommitShared()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			tree.SetAppearance(AppearanceDark)
		} else {
			tree.SetAppearance(AppearanceLight)
		}
		tree.CommitShared()
	}
}
