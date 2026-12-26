package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestEffectsWithPaletteConcreteAndDeferred(t *testing.T) {
	palette := DefaultTheme().Dark
	pal := palette.lookup()
	textColor := RGB(0x224466)
	size := Size{Width: 120, Height: 48}

	t.Run("non-nil empty slices return nil with zero allocs", func(t *testing.T) {
		s := Style{
			Shadows:         []BoxShadow{},
			Gradients:       []Gradient{},
			Filters:         []Filter{},
			BackdropFilters: []Filter{},
		}
		if got := s.effectsWithPalette(size, textColor, pal); got != nil {
			t.Fatalf("effectsWithPalette(empty slices) = %+v, want nil", got)
		}
		if got := s.viewStyleWithPalette(size, textColor, false, pal).Effects; got != nil {
			t.Fatalf("viewStyleWithPalette(empty slices).Effects = %+v, want nil", got)
		}
		if allocs := testing.AllocsPerRun(50, func() {
			if s.effectsWithPalette(size, textColor, pal) != nil {
				t.Fatal("expected nil")
			}
		}); allocs != 0 {
			t.Fatalf("empty slices allocated %.2f times, want 0", allocs)
		}
	})

	t.Run("transparent-only shadows return nil with zero allocs", func(t *testing.T) {
		s := Style{
			Shadows: []BoxShadow{
				{Blur: 4, Color: Transparent},
				{Blur: 8, Color: 0},
				{Blur: 6, Color: CurrentColor.Faded(0)},
			},
		}
		if got := s.effectsWithPalette(size, textColor, pal); got != nil {
			t.Fatalf("effectsWithPalette(transparent shadows) = %+v, want nil", got)
		}
		if allocs := testing.AllocsPerRun(50, func() {
			if s.effectsWithPalette(size, textColor, pal) != nil {
				t.Fatal("expected nil")
			}
		}); allocs != 0 {
			t.Fatalf("transparent-only shadows allocated %.2f times, want 0", allocs)
		}
	})

	t.Run("concrete shadows and filters reuse input slices without extra slice allocs", func(t *testing.T) {
		shadows := []BoxShadow{
			{Offset: Point{Y: 2}, Blur: 6, Color: RGBA(0, 0.2)},
			{Offset: Point{Y: 4}, Blur: 12, Color: RGBA(0, 0.1)},
		}
		filters := []Filter{
			Blur(4),
			{Kind: FilterDropShadow, Shadow: BoxShadow{Blur: 3, Color: RGBA(0x112233, 0.5)}},
		}
		backdrop := []Filter{Blur(12), Brightness(1.1)}
		s := Style{
			Shadows:         shadows,
			Filters:         filters,
			BackdropFilters: backdrop,
		}
		got := s.effectsWithPalette(size, textColor, pal)
		if got == nil {
			t.Fatal("effectsWithPalette returned nil")
		}
		if !slices.EqualFunc(got.Shadows, shadows, BoxShadow.Equal) {
			t.Fatalf("shadows = %+v, want %+v", got.Shadows, shadows)
		}
		if !slices.EqualFunc(got.Filters, filters, Filter.Equal) {
			t.Fatalf("filters = %+v, want %+v", got.Filters, filters)
		}
		if !slices.EqualFunc(got.BackdropFilters, backdrop, Filter.Equal) {
			t.Fatalf("backdropFilters = %+v, want %+v", got.BackdropFilters, backdrop)
		}
		if &got.Shadows[0] != &shadows[0] {
			t.Error("concrete Shadows slice was copied instead of reused")
		}
		if &got.Filters[0] != &filters[0] {
			t.Error("concrete Filters slice was copied instead of reused")
		}
		if &got.BackdropFilters[0] != &backdrop[0] {
			t.Error("concrete BackdropFilters slice was copied instead of reused")
		}
		// Only the *driver.Effects struct itself should allocate.
		if allocs := testing.AllocsPerRun(50, func() {
			if s.effectsWithPalette(size, textColor, pal) == nil {
				t.Fatal("expected non-nil")
			}
		}); allocs != 1 {
			t.Fatalf("concrete effects allocated %.2f times, want 1", allocs)
		}
	})

	t.Run("mixed concrete, deferred, and transparent shadows resolve without mutating source", func(t *testing.T) {
		orig := []BoxShadow{
			{Blur: 2, Color: Transparent},
			{Blur: 4, Color: RGB(0x112233)},
			{Spread: 2, Color: CurrentColor},
			{Blur: 6, Color: ColorAccent},
			{Blur: 8, Color: CurrentColor.Faded(0)},
		}
		s := Style{Shadows: orig}
		got := s.effectsWithPalette(size, textColor, pal)
		if got == nil {
			t.Fatal("effectsWithPalette returned nil")
		}
		want := []BoxShadow{
			{Blur: 4, Color: RGB(0x112233)},
			{Spread: 2, Color: textColor},
			{Blur: 6, Color: palette.Accent},
		}
		if !slices.EqualFunc(got.Shadows, want, BoxShadow.Equal) {
			t.Fatalf("shadows = %+v, want %+v", got.Shadows, want)
		}
		if !orig[2].Color.IsDeferred() || !orig[3].Color.IsDeferred() {
			t.Fatal("source Shadows slice was mutated")
		}
	})

	t.Run("deferred filter and backdrop filter shadow colors resolve without mutating source", func(t *testing.T) {
		origFilters := []Filter{
			Blur(2),
			{Kind: FilterDropShadow, Shadow: BoxShadow{Blur: 4, Color: CurrentColor}},
			{Kind: FilterDropShadow, Shadow: BoxShadow{Blur: 6, Color: ColorDanger}},
		}
		origBackdrop := []Filter{
			Blur(8),
			{Kind: FilterDropShadow, Shadow: BoxShadow{Blur: 2, Color: ColorAccent}},
		}
		s := Style{
			Filters:         origFilters,
			BackdropFilters: origBackdrop,
		}
		got := s.effectsWithPalette(size, textColor, pal)
		if got == nil {
			t.Fatal("effectsWithPalette returned nil")
		}
		if len(got.Filters) != 3 || got.Filters[0] != Blur(2) ||
			got.Filters[1].Shadow.Color != textColor || got.Filters[2].Shadow.Color != palette.Danger {
			t.Fatalf("filters = %+v", got.Filters)
		}
		if len(got.BackdropFilters) != 2 || got.BackdropFilters[0] != Blur(8) ||
			got.BackdropFilters[1].Shadow.Color != palette.Accent {
			t.Fatalf("backdropFilters = %+v", got.BackdropFilters)
		}
		if !origFilters[1].Shadow.Color.IsDeferred() || !origBackdrop[1].Shadow.Color.IsDeferred() {
			t.Fatal("source filter slices were mutated")
		}
	})

	t.Run("background clip text, gradients, mask, and clip path preserved", func(t *testing.T) {
		mask := LinearGradient(180, ColorText, Transparent)
		clip := ClipInset{Top: Pt(4), Right: Pct(10), Bottom: Pt(4), Left: Pct(10), Radii: AllCorners(6)}
		s := Style{
			BackgroundClip: BackgroundClipText,
			Gradients:      []Gradient{LinearGradient(90, ColorAccent, RGB(0x00ff00))},
			Mask:           &mask,
			ClipPath:       &clip,
		}
		got := s.effectsWithPalette(size, textColor, pal)
		if got == nil {
			t.Fatal("effectsWithPalette returned nil")
		}
		if !got.BackgroundClipText || len(got.Gradients) != 1 || got.Mask == nil || got.ClipPath == nil {
			t.Fatalf("unexpected effects = %+v", got)
		}
		if got.Gradients[0].Stops[0].Color != palette.Accent {
			t.Fatalf("gradient stop[0] = %#x, want %#x", got.Gradients[0].Stops[0].Color, palette.Accent)
		}
		if got.Mask.Stops[0].Color != palette.Text {
			t.Fatalf("mask stop[0] = %#x, want %#x", got.Mask.Stops[0].Color, palette.Text)
		}
	})
}

var benchEffectsSink *driver.Effects

func BenchmarkStyleEffectsWithPaletteConcrete(b *testing.B) {
	palette := DefaultTheme().Light
	pal := palette.lookup()
	size := Size{Width: 320, Height: 64}
	s := Style{
		Shadows: []BoxShadow{
			{Offset: Point{Y: 1}, Blur: 2, Color: RGBA(0, 0.08)},
			{Offset: Point{Y: 4}, Blur: 12, Color: RGBA(0, 0.06)},
		},
		Filters:         []Filter{Blur(4), Brightness(1.05)},
		BackdropFilters: []Filter{Blur(12)},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchEffectsSink = s.effectsWithPalette(size, RGB(0x111111), pal)
	}
}

func BenchmarkStyleEffectsWithPaletteDeferred(b *testing.B) {
	palette := DefaultTheme().Light
	pal := palette.lookup()
	size := Size{Width: 320, Height: 64}
	s := Style{
		Shadows: []BoxShadow{
			{Offset: Point{Y: 1}, Blur: 2, Color: RGBA(0, 0.08)},
			{Spread: 2, Color: ColorAccent},
		},
		Filters: []Filter{
			Blur(4),
			{Kind: FilterDropShadow, Shadow: BoxShadow{Blur: 3, Color: CurrentColor}},
		},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchEffectsSink = s.effectsWithPalette(size, RGB(0x111111), pal)
	}
}

func BenchmarkStyleEffectsWithPaletteTransparentOnly(b *testing.B) {
	palette := DefaultTheme().Light
	pal := palette.lookup()
	size := Size{Width: 320, Height: 64}
	s := Style{
		Shadows: []BoxShadow{
			{Blur: 4, Color: Transparent},
			{Blur: 8, Color: 0},
		},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchEffectsSink = s.effectsWithPalette(size, RGB(0x111111), pal)
	}
}

func BenchmarkStyleEffectsWithPaletteEmptySlices(b *testing.B) {
	palette := DefaultTheme().Light
	pal := palette.lookup()
	size := Size{Width: 320, Height: 64}
	s := Style{
		Shadows:         []BoxShadow{},
		Filters:         []Filter{},
		BackdropFilters: []Filter{},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchEffectsSink = s.effectsWithPalette(size, RGB(0x111111), pal)
	}
}
