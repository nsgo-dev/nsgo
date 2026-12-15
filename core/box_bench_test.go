package core

import "testing"

var benchBoxViewSink View

func BenchmarkViewWithStyleLiteral(b *testing.B) {
	style := Style{Padding: All(8), Gap: 8}
	a := Text{Content: "a"}
	child := Text{Content: "b"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchBoxViewSink = View{Style: style, Children: []Node{a, child}}
	}
}

func BenchmarkStyleBox(b *testing.B) {
	style := Style{Padding: All(8), Gap: 8}
	a := Text{Content: "a"}
	child := Text{Content: "b"}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchBoxViewSink = style.Box(a, child)
	}
}
