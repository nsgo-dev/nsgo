package apple

import (
	"math"
	"slices"
	"testing"
	"time"
)

func makeRectElements(x, y, w, h float64, closed bool) []shadowElement {
	elems := []shadowElement{
		{Kind: shadowPathMoveTo, Points: [3]shadowPoint{{x, y}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x + w, y}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x + w, y + h}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x, y + h}}},
	}
	if closed {
		elems = append(elems, shadowElement{Kind: shadowPathClose})
	}
	return elems
}

func makeRoundedRectElements(x, y, w, h, r float64) []shadowElement {
	k := r * 0.5522847498
	return []shadowElement{
		{Kind: shadowPathMoveTo, Points: [3]shadowPoint{{x + r, y}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x + w - r, y}}},
		{Kind: shadowPathCurveTo, Points: [3]shadowPoint{{x + w - r + k, y}, {x + w, y + r - k}, {x + w, y + r}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x + w, y + h - r}}},
		{Kind: shadowPathCurveTo, Points: [3]shadowPoint{{x + w, y + h - r + k}, {x + w - r + k, y + h}, {x + w - r, y + h}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x + r, y + h}}},
		{Kind: shadowPathCurveTo, Points: [3]shadowPoint{{x + r - k, y + h}, {x, y + h - r + k}, {x, y + h - r}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{x, y + r}}},
		{Kind: shadowPathCurveTo, Points: [3]shadowPoint{{x, y + r - k}, {x + r - k, y}, {x + r, y}}},
		{Kind: shadowPathClose},
	}
}

func TestShadowShorten(t *testing.T) {
	const minLen = 21 * 64
	// 3.3 px over: 3 px removed, 0.3 rounds to a quarter.
	b, ok := shadowShorten(10, 10+minLen+3*64+19, minLen, 0, 4)
	if !ok || b.Removed != 3 || b.Len != minLen+16 || b.Shift != 3*64+3 {
		t.Fatalf("3.3px over = (%+v, %v), want removed=3 len=%d shift=%d", b, ok, minLen+16, 3*64+3)
	}
	// Image drawn 10/64 px short of shadow: far end accounts for error.
	b, ok = shadowShorten(10, 10+minLen+3*64+19, minLen, 10, 4)
	if !ok || b.Removed != 3 || b.Len != minLen+32 || b.Shift != 179 {
		t.Fatalf("with error=10 = (%+v, %v), want removed=3 len=%d shift=179", b, ok, minLen+32)
	}
	// 2.9 px over: rounds up to 3 whole pixels.
	b, ok = shadowShorten(0, minLen+2*64+58, minLen, 0, 4)
	if !ok || b.Removed != 3 || b.Len != minLen || b.Shift != 3*64-6 {
		t.Fatalf("2.9px over = (%+v, %v), want removed=3 len=%d shift=%d", b, ok, minLen, 3*64-6)
	}
	// Round half to even on an eighth of a pixel.
	if b, ok := shadowShorten(0, minLen+64+8, minLen, 0, 4); !ok || b.Len != minLen {
		t.Fatalf("half-to-even 0 = (%+v, %v), want len=%d", b, ok, minLen)
	}
	if b, ok := shadowShorten(0, minLen+64+24, minLen, 0, 4); !ok || b.Len != minLen+32 {
		t.Fatalf("half-to-even 1 = (%+v, %v), want len=%d", b, ok, minLen+32)
	}
	// Whole pixels for wide blurs (steps=1).
	b, ok = shadowShorten(0, minLen+5*64+40, minLen, 0, 1)
	if !ok || b.Removed != 6 || b.Len != minLen || b.Shift != 5*64+40 {
		t.Fatalf("wide blur = (%+v, %v), want removed=6 len=%d shift=%d", b, ok, minLen, 5*64+40)
	}
	// Less than a pixel over: not shortened.
	if _, ok := shadowShorten(0, minLen+30, minLen, 0, 4); ok {
		t.Fatal("< 1px over should not shorten")
	}
	if _, ok := shadowShorten(0, minLen-1, minLen, 0, 4); ok {
		t.Fatal("shorter than minLen should not shorten")
	}
}

func TestShadowBandRoundedRectsShareKey(t *testing.T) {
	var sc shadowScratch

	sc.elements = makeRoundedRectElements(10, 20, 20, 100, 6)
	a, ok := shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok {
		t.Fatal("shape a failed")
	}
	keyA := slices.Clone(sc.key)

	sc.elements = makeRoundedRectElements(10, 20, 20, 357, 6)
	b, ok := shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok {
		t.Fatal("shape b failed")
	}
	if !slices.Equal(keyA, sc.key) {
		t.Fatalf("rounded rects of different heights produced different keys:\n%v\n%v", keyA, sc.key)
	}
	if a.hasBand[0] || !a.hasBand[1] || !b.hasBand[1] {
		t.Fatalf("bands: a=%v b=%v, want y-only band", a.hasBand, b.hasBand)
	}
	if b.bands[1].Removed-a.bands[1].Removed != 257 {
		t.Fatalf("removed diff = %d, want 257", b.bands[1].Removed-a.bands[1].Removed)
	}
	if math.Abs(a.size[0]-b.size[0]) > 1e-9 || math.Abs(a.size[1]-b.size[1]) > 1e-9 {
		t.Fatalf("canonical sizes differ: a=%v b=%v", a.size, b.size)
	}

	// Wide rounded rect shortens on both axes; 120.5 keeps its half-pixel distinct from 120.0.
	sc.elements = makeRoundedRectElements(10, 20, 300, 200, 6)
	c, ok := shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok || !c.hasBand[0] || !c.hasBand[1] {
		t.Fatalf("wide rect should shorten on both axes: ok=%v hasBand=%v", ok, c.hasBand)
	}
	wideKey := slices.Clone(sc.key)

	sc.elements = makeRoundedRectElements(10, 20, 120.5, 90, 6)
	if _, ok := shadowBuildShape(&sc, 0, 0, 4, true); !ok {
		t.Fatal("120.5 shape failed")
	}
	if slices.Equal(wideKey, sc.key) {
		t.Fatal("120.5 width must keep its half-pixel distinct from 300.0")
	}

	sc.elements = makeRoundedRectElements(10, 20, 120.0, 90, 6)
	if _, ok := shadowBuildShape(&sc, 0, 0, 4, true); !ok {
		t.Fatal("120.0 shape failed")
	}
	if !slices.Equal(wideKey, sc.key) {
		t.Fatal("120.0 x 90.0 should share banded key with 300.0 x 200.0")
	}
}

func TestShadowCurvesAndSlantedSidesProduceNoBand(t *testing.T) {
	var sc shadowScratch

	// Trapezoid with slanted right side: no y-band.
	sc.elements = []shadowElement{
		{Kind: shadowPathMoveTo, Points: [3]shadowPoint{{0, 0}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{40, 0}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{45, 300}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{0, 300}}},
	}
	s, ok := shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok || s.hasBand[1] {
		t.Fatalf("trapezoid should have no y-band: ok=%v hasBand=%v", ok, s.hasBand)
	}

	// Open rectangle subpath closes implicitly with a vertical line: has y-band.
	sc.elements = makeRectElements(0, 0, 40, 300, false)
	s, ok = shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok || !s.hasBand[1] {
		t.Fatalf("open rectangle should have y-band: ok=%v hasBand=%v", ok, s.hasBand)
	}

	// Curve spanning height: no y-band.
	sc.elements = []shadowElement{
		{Kind: shadowPathMoveTo, Points: [3]shadowPoint{{0, 0}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{40, 0}}},
		{Kind: shadowPathCurveTo, Points: [3]shadowPoint{{50, 100}, {50, 200}, {40, 300}}},
		{Kind: shadowPathLineTo, Points: [3]shadowPoint{{0, 300}}},
		{Kind: shadowPathClose},
	}
	s, ok = shadowBuildShape(&sc, 0, 0, 4, true)
	if !ok || s.hasBand[1] {
		t.Fatalf("bulging curve should have no y-band: ok=%v hasBand=%v", ok, s.hasBand)
	}
}

func TestShadowStretchMaskBytesAndSpans(t *testing.T) {
	// 3x3 mask, top row first:
	// row 0 (bottom y=2): 1, 2, 3
	// row 1 (bottom y=1): 4, 5, 6
	// row 2 (bottom y=0): 7, 8, 9
	src := []byte{
		1, 2, 3,
		4, 5, 6,
		7, 8, 9,
	}
	// Repeat col 1 by +2, bottom-origin row 1 (middle row) by +1.
	got := shadowStretchMaskBytes(src, 3, 3, [2]int32{1, 1}, [2]uint32{2, 1})
	want := []byte{
		1, 2, 2, 2, 3,
		4, 5, 5, 5, 6,
		4, 5, 5, 5, 6,
		7, 8, 8, 8, 9,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("stretched = %v, want %v", got, want)
	}

	spans, n := shadowSpans(10, 4, 3)
	if n != 3 || spans[0] != [4]uint32{0, 4, 0, 4} || spans[1] != [4]uint32{4, 1, 4, 4} || spans[2] != [4]uint32{5, 5, 8, 5} {
		t.Fatalf("spans = (%v, %d)", spans, n)
	}
}

func TestShadowCacheAdmitsRespectsInUse(t *testing.T) {
	now := time.Now()
	fresh := []shadowCacheAge{
		{pixels: 100, used: 1, usedAt: now.Add(-50 * time.Millisecond)},
		{pixels: 100, used: 2, usedAt: now.Add(-10 * time.Millisecond)},
	}
	// Full and all in-use: refuse admission.
	if shadowCacheAdmits(fresh, 200, 2, 1000, 100, now) {
		t.Fatal("should refuse eviction of in-use entry")
	}
	// Oldest is stale (> shadowInUse): admit.
	mixed := []shadowCacheAge{
		{pixels: 100, used: 1, usedAt: now.Add(-shadowInUse - time.Millisecond)},
		{pixels: 100, used: 2, usedAt: now.Add(-10 * time.Millisecond)},
	}
	if !shadowCacheAdmits(mixed, 200, 2, 1000, 100, now) {
		t.Fatal("should admit when oldest entry is stale")
	}
}
