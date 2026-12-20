package core

import (
	"testing"
	"time"
)

var benchFluentNodeSink Node

func BenchmarkViewCardLiteral(b *testing.B) {
	a := Text{Content: "Alice"}
	c := Text{Content: "alice@example.com"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchFluentNodeSink = View{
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

func BenchmarkFluentHStackCard(b *testing.B) {
	a := Label("Alice")
	c := Label("alice@example.com")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchFluentNodeSink = HStack(a, c).Gap(12).Padding(16).Bg(ColorSurface).Rounded(12)
	}
}

func BenchmarkFluentHStackCardLiteralColor(b *testing.B) {
	a := Label("Alice")
	c := Label("alice@example.com")
	bg := RGB(0xffffff)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchFluentNodeSink = HStack(a, c).Gap(12).Padding(16).Bg(bg).Rounded(12)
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
		benchFluentNodeSink = View{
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

func BenchmarkFullCardFluentInline(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchFluentNodeSink = HStack(
			Label(name).Size(16).Semibold().Color(ColorText),
			Label(email).Size(13).Color(ColorTextMuted),
		).Gap(12).Padding(16).Bg(ColorSurface).Rounded(12)
	}
}

func BenchmarkFullCardFluentAdd(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchFluentNodeSink = HStack().Gap(12).Padding(16).Bg(ColorSurface).Rounded(12).Add(
			Label(name).Size(16).Semibold().Color(ColorText),
			Label(email).Size(13).Color(ColorTextMuted),
		)
	}
}

func BenchmarkFullCardFluentLiteralColors(b *testing.B) {
	textCol := RGB(0x111111)
	mutedCol := RGB(0x666666)
	bg := RGB(0xffffff)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		name := benchCardNames[i&1]
		email := benchCardEmails[i&1]
		benchFluentNodeSink = HStack().Gap(12).Padding(16).Bg(bg).Rounded(12).Add(
			Label(name).Size(16).Semibold().Color(textCol),
			Label(email).Size(13).Color(mutedCol),
		)
	}
}

func BenchmarkFluentThemeSwitchSteadyState(b *testing.B) {
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		return VStack(
			HStack(
				VStack().Size(48, 48).Bg(ColorAccent).Rounded(24),
				VStack().Size(120, 40).Bg(ColorSurface).Border(1, ColorBorder).Rounded(8),
				Spacer(),
				VStack().Size(64, 28).Bg(ColorSurfaceHover).Rounded(6),
			).Gap(12).Padding(16).Bg(ColorSurface).Rounded(12),
		).Padding(16)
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

func BenchmarkFluentSignalStyleSteadyState(b *testing.B) {
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	var gap *Signal[Points]
	tree.Mount(func(cx *Scope) Node {
		gap = NewSignal(cx, Points(8))
		return VStack(
			HStack(
				VStack().Size(40, 40).Bg(ColorSurface),
				VStack().Size(40, 40).Bg(ColorSurface),
			).WithStyleFunc(func() Style {
				return Style{Gap: gap.Get()}
			}),
		).Padding(16)
	})
	tree.CommitShared()
	gap.Set(16)
	tree.CommitShared()
	gap.Set(8)
	tree.CommitShared()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			gap.Set(16)
		} else {
			gap.Set(8)
		}
		tree.CommitShared()
	}
}

func BenchmarkFluentSignalSemanticColorSteadyState(b *testing.B) {
	root := NewRoot(RootOptions{
		Post:         func(func()) {},
		Clock:        NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Resize(Size{Width: 400, Height: 300}, Geometry{})
	var active *Signal[bool]
	tree.Mount(func(cx *Scope) Node {
		active = NewSignal(cx, false)
		return VStack(
			HStack(
				VStack().Size(40, 40).Bg(ColorSurface),
			).Padding(12).Rounded(8).WithStyleFunc(func() Style {
				if active.Get() {
					return Style{}.WithBg(ColorAccent)
				}
				return Style{}.WithBg(ColorSurface)
			}),
		).Padding(16)
	})
	tree.CommitShared()
	active.Set(true)
	tree.CommitShared()
	active.Set(false)
	tree.CommitShared()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		active.Set(i%2 == 0)
		tree.CommitShared()
	}
}

func BenchmarkFluentLabelfIntSteadyState(b *testing.B) {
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
		return HStack(Labelf("Count: %d", count).Color(ColorText)).Padding(8)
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
