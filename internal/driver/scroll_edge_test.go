package driver

import (
	"math"
	"testing"
)

func TestEdgeStrengthFollowsTheContentUnder(t *testing.T) {
	for _, c := range []struct {
		under Points
		want  float32
	}{{-10, 0}, {0, 0}, {SoftEdgeTail / 4, 0.25}, {SoftEdgeTail, 1}, {200, 1}} {
		if got := EdgeStrength(c.under); got != c.want {
			t.Errorf("EdgeStrength(%v) = %v, want %v", c.under, got, c.want)
		}
	}
}

// opacityAt returns the opacity stops give at offset at, between the two
// stops around it.
func opacityAt(stops []GradientStop, at float32) float32 {
	alpha := func(c Color) float32 { return float32(c&0xff) / 255 }
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if at <= b.Offset {
			if b.Offset == a.Offset {
				return alpha(a.Color)
			}
			t := (at - a.Offset) / (b.Offset - a.Offset)
			return alpha(a.Color) + (alpha(b.Color)-alpha(a.Color))*t
		}
	}
	return alpha(stops[len(stops)-1].Color)
}

func TestSoftFadeLeavesTheContentPastTheBarsClear(t *testing.T) {
	var edges [4]ScrollEdge
	edges[SideTop] = ScrollEdge{Effect: EdgeEffectSoft, Extent: 60}
	const length = 400
	near := func(got, want float32) bool { return math.Abs(float64(got-want)) < 0.01 }

	if stops := FadeStops(&edges, [4]float32{}, length, false); stops != nil {
		t.Fatalf("at rest: %v, want no fade", stops)
	}
	stops := FadeStops(&edges, [4]float32{SideTop: 1}, length, false)
	if stops == nil {
		t.Fatal("scrolled under: no fade")
	}
	for i := 1; i < len(stops); i++ {
		if stops[i].Offset < stops[i-1].Offset {
			t.Fatalf("stops out of order at %d: %v", i, stops)
		}
	}
	if got := opacityAt(stops, 0); !near(got, 1-EdgeTint) {
		t.Errorf("at the side: opacity %v, want %v", got, 1-EdgeTint)
	}
	if got := opacityAt(stops, float32((60-SoftEdgeTail)/length)); !near(got, 1-EdgeTint) {
		t.Errorf("%v short of the bars' end: opacity %v, want %v", SoftEdgeTail, got, 1-EdgeTint)
	}
	if got := opacityAt(stops, float32(60.0/length)); got <= 1-EdgeTint || got >= 1 {
		t.Errorf("at the bars' end: opacity %v, want between %v and 1", got, 1-EdgeTint)
	}
	if got := opacityAt(stops, float32((60+SoftFadeTail)/length)); !near(got, 1) {
		t.Errorf("%v past the bars: opacity %v, want 1", SoftFadeTail, got)
	}
	if got := opacityAt(stops, 1); !near(got, 1) {
		t.Errorf("at the far side: opacity %v, want 1", got)
	}

	half := FadeStops(&edges, [4]float32{SideTop: 0.5}, length, false)
	if got := opacityAt(half, 0); !near(got, 1-EdgeTint/2) {
		t.Errorf("half under: opacity at the side %v, want %v", got, 1-EdgeTint/2)
	}

	edges[SideTop].Tint = RGB(0xffffff)
	if stops := FadeStops(&edges, [4]float32{SideTop: 1}, length, false); stops != nil {
		t.Fatalf("over an opaque background: %v, want the tint alone", stops)
	}
}

func TestFadesAtBothEndsAndAHardEdge(t *testing.T) {
	var edges [4]ScrollEdge
	edges[SideLeft] = ScrollEdge{Effect: EdgeEffectSoft, Extent: 40}
	edges[SideRight] = ScrollEdge{Effect: EdgeEffectHard, Extent: 30}
	const length = 300
	near := func(got, want float32) bool { return math.Abs(float64(got-want)) < 0.01 }
	stops := FadeStops(&edges, [4]float32{SideLeft: 1, SideRight: 1}, length, true)
	if stops == nil || stops[0].Offset != 0 || stops[len(stops)-1].Offset != 1 {
		t.Fatalf("stops %v, want the whole length", stops)
	}
	if got := opacityAt(stops, 0.5); !near(got, 1) {
		t.Errorf("between the bands: opacity %v, want 1", got)
	}
	if got := opacityAt(stops, 1-29.0/length); !near(got, 1-EdgeTint) {
		t.Errorf("under the hard edge's bars: opacity %v, want %v", got, 1-EdgeTint)
	}
	if got := opacityAt(stops, 1-31.0/length); !near(got, 1) {
		t.Errorf("past the hard edge's bars: opacity %v, want 1", got)
	}
	// The vertical edges take no part in a horizontal view's fade.
	edges[SideTop] = ScrollEdge{Effect: EdgeEffectSoft, Extent: 40}
	if got := FadeStops(&edges, [4]float32{SideTop: 1}, length, true); got != nil {
		t.Fatalf("a vertical edge faded a horizontal view: %v", got)
	}
}

func TestSoftTintStillReachesTheBandsEnd(t *testing.T) {
	e := ScrollEdge{Effect: EdgeEffectSoft, Extent: 60, Tint: RGB(0x202020)}
	stops := e.SoftTint(EdgeTint)
	if last := stops[len(stops)-1]; last.Offset != 1 || last.Color&0xff != 0 {
		t.Fatalf("the tint's last stop %v, want clear at the band's end", last)
	}
}

func TestFadingEdgesMathAndStops(t *testing.T) {
	fade := FadingEdge{Start: 12, End: 20}
	// At the top: nothing above, full fade below.
	top, bottom := FadingEdges(fade, 100, 300, 0)
	if top.IsVisible() || top.Strength != 0 {
		t.Fatalf("at top: start fade = %+v, want invisible", top)
	}
	if !bottom.IsVisible() || bottom.Length != 20 || bottom.Strength != 1 || bottom.EdgeOpacity() != 0 {
		t.Fatalf("at top: end fade = %+v, want length=20 strength=1", bottom)
	}
	// 6 points down: start fade half grown in.
	top, _ = FadingEdges(fade, 100, 300, 6)
	if top.Strength != 0.5 || top.EdgeOpacity() != 0.5 {
		t.Fatalf("at offset 6: start fade = %+v, want strength=0.5", top)
	}
	// At the end and overscrolled past it: no end fade.
	_, bottom = FadingEdges(fade, 100, 300, 200)
	if bottom.IsVisible() {
		t.Fatalf("at end: end fade = %+v, want invisible", bottom)
	}
	_, bottom = FadingEdges(fade, 100, 300, 230)
	if bottom.IsVisible() {
		t.Fatalf("overscrolled past end: end fade = %+v, want invisible", bottom)
	}
	// Content that fits never fades.
	top, bottom = FadingEdges(FadingEdgeBoth(12), 100, 80, 0)
	if top.IsVisible() || bottom.IsVisible() {
		t.Fatalf("fitting content faded: top=%+v bottom=%+v", top, bottom)
	}
	// Length is held to half the viewport.
	top, bottom = FadingEdges(FadingEdgeBoth(80), 100, 400, 150)
	if top.Length != 50 || bottom.Length != 50 {
		t.Fatalf("clamped lengths = (%v, %v), want (50, 50)", top.Length, bottom.Length)
	}
	// Stops and combining with another alpha mask.
	top, bottom = FadingEdges(FadingEdge{Start: 10, End: 40}, 200, 400, 5)
	stops := FadingEdgeStops(top, bottom, 200)
	if len(stops) != 4 || stops[0].Offset != 0 || stops[len(stops)-1].Offset != 1 {
		t.Fatalf("stops = %+v", stops)
	}
	if got := opacityAt(stops, 0); math.Abs(float64(got-0.5)) > 0.01 {
		t.Fatalf("opacity at 0 = %v, want 0.5", got)
	}
	if got := opacityAt(stops, 0.5); math.Abs(float64(got-1)) > 0.01 {
		t.Fatalf("opacity at 0.5 = %v, want 1", got)
	}
	if got := opacityAt(stops, 1); math.Abs(float64(got)) > 0.01 {
		t.Fatalf("opacity at 1 = %v, want 0", got)
	}
	// CombineFadeStops multiplies alphas cleanly.
	halfMask := []GradientStop{{Color: RGBA(0xffffff, 0.5), Offset: 0}, {Color: RGBA(0xffffff, 0.5), Offset: 1}}
	combined := CombineFadeStops(stops, halfMask)
	if got := opacityAt(combined, 0); math.Abs(float64(got-0.25)) > 0.02 {
		t.Fatalf("combined opacity at 0 = %v, want 0.25", got)
	}
	if got := opacityAt(combined, 0.5); math.Abs(float64(got-0.5)) > 0.02 {
		t.Fatalf("combined opacity at 0.5 = %v, want 0.5", got)
	}
}
