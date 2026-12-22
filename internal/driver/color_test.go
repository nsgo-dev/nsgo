package driver

import (
	"hash/maphash"
	"math"
	"strconv"
	"testing"
)

func TestFadesReuseBaseExpression(t *testing.T) {
	const ink = Color(0x123456ff)
	if got, want := ResolveColor(CurrentColor.Faded(0.7), ink, nil), ink.Faded(0.7); got != want {
		t.Fatalf("deferred fade = %#x, literal fade = %#x", got, want)
	}
	zero := ColorAccent.Faded(0)
	if zero == 0 || !zero.IsDeferred() {
		t.Fatalf("ColorAccent.Faded(0) = %#x, want non-zero deferred color", zero)
	}
	if neg := ColorAccent.Faded(-1); neg != zero {
		t.Fatalf("ColorAccent.Faded(-1) = %#x, want %#x", neg, zero)
	}
	if nan := ColorAccent.Faded(float32(math.NaN())); nan != zero {
		t.Fatalf("ColorAccent.Faded(NaN) = %#x, want %#x", nan, zero)
	}
	bases := []Color{ColorAccent, CurrentColor, ThemeColor("custom")}
	before := deferredLen.Load()
	for _, base := range bases {
		baseID := uint32(base >> 32)
		for i := range 10000 {
			faded := base.Faded(float32(i) / 9999).Faded(0.5)
			if uint32(faded>>32) != baseID {
				t.Fatalf("fade step %d replaced the base expression", i)
			}
		}
	}
	if after := deferredLen.Load(); after != before {
		t.Fatalf("deferred table grew during fades: %d -> %d", before, after)
	}
}

func TestDeferredColorsBeyond16BitIDs(t *testing.T) {
	colors := make([]Color, 1<<16)
	for i := range colors {
		colors[i] = ThemeColor("role-" + strconv.Itoa(i))
		if !colors[i].IsDeferred() {
			t.Fatalf("role %d was dropped", i)
		}
	}
	for i, color := range colors {
		name := "role-" + strconv.Itoa(i)
		if deferredValue(uint32(color>>32)).name != name || color != ThemeColor(name) {
			t.Fatalf("role %d lost its identity", i)
		}
	}
}

// TestModernCSSColors reads oklab(), oklch() and color-mix() as browsers
// do.
func TestModernCSSColors(t *testing.T) {
	for _, c := range []struct {
		css  string
		want Color
	}{
		{"oklch(0.145 0 0)", 0x0a0a0aff},
		{"oklch(1 0 0)", 0xffffffff},
		{"oklab(0.628 0.225 0.126)", 0xff0000ff},
		{"color-mix(in srgb, #ff0000 10%, transparent)", 0xff00001a},
		{"color-mix(in oklab, red 50%, blue)", 0x8c53a2ff},
		{"color-mix(in srgb, red, blue)", 0x800080ff},
		{"color-mix(in srgb, red 30%, blue 30%)", 0x80008099},
		{"#010203", 0x010203ff},
		{"rgba(0, 0, 0, 0.004)", 0x00000001},
	} {
		got, err := ParseColor(c.css)
		if err != nil || colorDistance(got, c.want) > 1 {
			t.Errorf("%s = %#x, %v; want %#x", c.css, got, err, c.want)
		}
	}
	if _, err := ParseColor("color-mix(in srgb, undefined 10%, transparent)"); err == nil {
		t.Error("a mix of no color reads")
	}
	for _, deferred := range []string{
		"currentColor",
		"color-mix(in srgb, currentColor, white)",
		"color-mix(in oklab, color-mix(in srgb, currentColor 40%, blue), white)",
	} {
		c, err := ParseColor(deferred)
		if err != nil || !c.IsDeferred() {
			t.Errorf("ParseColor(%q) = %#x, %v; want deferred Color without error", deferred, c, err)
		}
	}
}

func TestOKLCHAndOKLabValidation(t *testing.T) {
	for _, bad := range []string{
		"oklch(0.7 0.1 banana)",
		"oklch(0.7 0.1 30foo)",
		"oklch(0.7 0.1 45%)",
		"oklch(0.7 0.1 NaN)",
		"oklch(0.7 0.1 Inf)",
		"oklch(0.7 0.1 1e308turn)",
		"oklch(0.7deg 0.1 120)",
		"oklch(0.7 0.1deg 120)",
		"oklch(0.7 0.1 nonedeg)",
		"oklch(Inf 0.1 120)",
		"oklch(0.7 NaN 120)",
		"oklch(0.7 0.1 120 / Inf)",
		"oklab(0.6deg 0.1 0.1)",
		"oklab(0.6 0.1deg 0.1)",
		"oklab(0.6 0.1 0.1deg)",
		"oklab(NaN 0.1 0.1)",
		"oklab(0.6 Inf 0.1)",
		"rgb(Inf 0 0)",
		"rgb(255 0 0 / Inf)",
	} {
		if got, err := ParseColor(bad); err == nil {
			t.Errorf("ParseColor(%q) = %#x, nil; want error", bad, got)
		}
	}

	// Angle units (deg, rad, grad, turn), bare numbers and case-insensitive none stay valid.
	zeroHue, err := ParseColor("oklch(0.7 0.1 0)")
	if err != nil {
		t.Fatalf("oklch(0.7 0.1 0): %v", err)
	}
	for _, eq := range []string{
		"oklch(0.7 0.1 none)",
		"oklch(0.7 0.1 NONE)",
		"oklch(0.7 0.1 0deg)",
		"oklch(0.7 0.1 0rad)",
		"oklch(0.7 0.1 0grad)",
		"oklch(0.7 0.1 0turn)",
	} {
		got, err := ParseColor(eq)
		if err != nil || got != zeroHue {
			t.Errorf("ParseColor(%q) = (%#x, %v), want (%#x, nil)", eq, got, err, zeroHue)
		}
	}
	halfTurn, err := ParseColor("oklch(0.7 0.1 180deg)")
	if err != nil {
		t.Fatalf("oklch(0.7 0.1 180deg): %v", err)
	}
	for _, eq := range []string{
		"oklch(0.7 0.1 0.5turn)",
		"oklch(0.7 0.1 200grad)",
		"oklch(0.7 0.1 3.141592653589793rad)",
		"oklch(0.7 0.1 180)",
	} {
		got, err := ParseColor(eq)
		if err != nil || colorDistance(got, halfTurn) > 1 {
			t.Errorf("ParseColor(%q) = (%#x, %v), want ~%#x", eq, got, err, halfTurn)
		}
	}
}

func TestParseColorDeferred(t *testing.T) {
	lit, err := ParseColor("#010203")
	if err != nil || lit.IsDeferred() || lit != 0x010203ff {
		t.Fatalf("ParseColor(#010203) = %#x, %v", lit, err)
	}
	cur, err := ParseColor("CURRENTCOLOR")
	if err != nil || !cur.IsDeferred() || cur != CurrentColor {
		t.Fatalf("ParseColor(CURRENTCOLOR) = %#x, %v", cur, err)
	}
	if got := ResolveColor(cur, RGB(0xff0000), nil); got != RGB(0xff0000) {
		t.Fatalf("ResolveColor(cur, red) = %#x, want %#x", got, RGB(0xff0000))
	}
	if PaintColor(CurrentColor) != PaintCurrentColor {
		t.Fatal("PaintColor(CurrentColor) != PaintCurrentColor")
	}

	mix1, err := ParseColor("color-mix(in srgb, currentColor, white)")
	if err != nil || !mix1.IsDeferred() {
		t.Fatalf("ParseColor(mix1) = %#x, %v", mix1, err)
	}
	if got := ResolveColor(mix1, RGB(0xff0000), nil); colorDistance(got, 0xff8080ff) > 1 {
		t.Errorf("mix1(red) = %#x, want ~0xff8080ff", got)
	}
	if got := ResolveColor(mix1, RGB(0x0000ff), nil); colorDistance(got, 0x8080ffff) > 1 {
		t.Errorf("mix1(blue) = %#x, want ~0x8080ffff", got)
	}

	nested, err := ParseColor("color-mix(in srgb, color-mix(in oklab, currentColor 40%, #0000ff), white 25%)")
	if err != nil || !nested.IsDeferred() {
		t.Fatalf("ParseColor(nested) = %#x, %v", nested, err)
	}
	wantRed := MixColors(MixColors(RGB(0xff0000), RGB(0x0000ff), 0.6, ColorSpaceOklab), RGB(0xffffff), 0.25, ColorSpaceSRGB)
	if got := ResolveColor(nested, RGB(0xff0000), nil); colorDistance(got, wantRed) > 1 {
		t.Errorf("nested(red) = %#x, want %#x", got, wantRed)
	}
	wantGreen := MixColors(MixColors(RGB(0x00ff00), RGB(0x0000ff), 0.6, ColorSpaceOklab), RGB(0xffffff), 0.25, ColorSpaceSRGB)
	if got := ResolveColor(nested, RGB(0x00ff00), nil); colorDistance(got, wantGreen) > 1 {
		t.Errorf("nested(green) = %#x, want %#x", got, wantGreen)
	}

	scaled, err := ParseColor("color-mix(in srgb, currentColor 30%, blue 30%)")
	if err != nil || !scaled.IsDeferred() {
		t.Fatalf("ParseColor(scaled) = %#x, %v", scaled, err)
	}
	if got := ResolveColor(scaled, RGB(0xff0000), nil); colorDistance(got, 0x80008099) > 1 {
		t.Errorf("scaled(red) = %#x, want ~0x80008099", got)
	}

	// Chained alpha modifiers combine accurately.
	faded := CurrentColor.Faded(0.5).Faded(0.2)
	if got := ResolveColor(faded, RGB(0xfb2c36), nil); got != Color(0xfb2c361a) {
		t.Errorf("faded(0.5*0.2) = %#x, want 0xfb2c361a", got)
	}

	// Two independently parsed identical mixes are equal and hash identically.
	mix1Again, err := ParseColor("color-mix(in srgb, currentColor, white)")
	if err != nil {
		t.Fatal(err)
	}
	if mix1 != mix1Again {
		t.Error("independently parsed identical deferred mixes did not compare equal")
	}
	if CurrentColor.Faded(0.5) != CurrentColor.Faded(0.5) {
		t.Error("identical Faded deferred colors did not compare == equal")
	}
	if PaintColor(mix1) != PaintColor(mix1Again) {
		t.Error("identical deferred paints did not compare == equal")
	}
	if (BoxShadow{Blur: 2, Color: mix1}) != (BoxShadow{Blur: 2, Color: mix1Again}) {
		t.Error("identical deferred box shadows did not compare == equal")
	}
	if (ColorStop{Color: mix1}) != (ColorStop{Color: mix1Again}) {
		t.Error("identical deferred color stops did not compare == equal")
	}
	if mix1 == nested {
		t.Error("different deferred mixes compared equal")
	}
	seed := maphash.MakeSeed()
	hashOf := func(p Paint) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		p.WriteHash(&h)
		return h.Sum64()
	}
	if hashOf(PaintColor(mix1)) != hashOf(PaintColor(mix1Again)) {
		t.Error("independently parsed identical deferred paints hashed differently")
	}

	// Non-finite and out-of-range color-mix percentages are rejected.
	for _, invalid := range []string{
		"color-mix(in srgb, currentColor NaN%, white)",
		"color-mix(in srgb, currentColor Inf%, white)",
		"color-mix(in srgb, currentColor -10%, white)",
		"color-mix(in srgb, currentColor 150%, white)",
	} {
		if got, err := ParseColor(invalid); err == nil {
			t.Errorf("ParseColor(%q) = %#x, nil; want error", invalid, got)
		}
	}
}

type stubLookup map[uint8]Color

func (s stubLookup) LookupColorRole(role uint8, _ string) Color { return s[role] }

func TestDeferredColorOperationsAndGuards(t *testing.T) {
	pal := stubLookup{
		PaletteRoleBackground: RGB(0x1f1f1f),
		PaletteRoleSurface:    RGB(0x292929),
		PaletteRoleBorder:     RGBA(0xeaeaea, 0.16),
		PaletteRoleText:       RGB(0xeaeaea),
		PaletteRoleAccent:     RGB(0x0a84ff),
	}

	// Color.WithAlpha / ColorWithAlpha replaces alpha on both literal and deferred colors.
	if got, want := RGBA(0x112233, 0.2).WithAlpha(0.5), RGBA(0x112233, 0.5); got != want {
		t.Errorf("literal WithAlpha = %#x, want %#x", got, want)
	}
	setAlpha := ColorBorder.WithAlpha(0.5)
	if !setAlpha.IsDeferred() || !ColorUsesPalette(setAlpha) {
		t.Fatalf("ColorBorder.WithAlpha(0.5) = %#x, want deferred palette color", setAlpha)
	}
	if got, want := ResolveColor(setAlpha, pal[PaletteRoleText], pal), RGBA(0xeaeaea, 0.5); got != want {
		t.Errorf("ResolveColor(ColorBorder.WithAlpha(0.5)) = %#x, want %#x", got, want)
	}
	if got, want := ResolveColor(setAlpha.Faded(0.5), pal[PaletteRoleText], pal), RGBA(0xeaeaea, 0.5).Faded(0.5); got != want {
		t.Errorf("ResolveColor(ColorBorder.WithAlpha(0.5).Faded(0.5)) = %#x, want %#x", got, want)
	}

	// Color.Mix and MixColors defer when either operand is deferred.
	chanMix := ColorBorder.Mix(ColorAccent, 0.35)
	if !chanMix.IsDeferred() || !ColorUsesPalette(chanMix) {
		t.Fatalf("ColorBorder.Mix(ColorAccent, 0.35) = %#x, want deferred palette color", chanMix)
	}
	if got, want := ResolveColor(chanMix, pal[PaletteRoleText], pal), pal[PaletteRoleBorder].Mix(pal[PaletteRoleAccent], 0.35); got != want {
		t.Errorf("ResolveColor(Color.Mix) = %#x, want %#x", got, want)
	}
	mixed := MixColors(ColorBackground, ColorAccent, 0.12, ColorSpaceSRGB)
	if !mixed.IsDeferred() || !ColorUsesPalette(mixed) {
		t.Fatalf("MixColors(ColorBackground, ColorAccent, 0.12) = %#x, want deferred palette color", mixed)
	}
	if got, want := ResolveColor(mixed, pal[PaletteRoleText], pal), MixColors(pal[PaletteRoleBackground], pal[PaletteRoleAccent], 0.12, ColorSpaceSRGB); got != want {
		t.Errorf("ResolveColor(MixColors) = %#x, want %#x", got, want)
	}

	// Over defers when either operand is deferred.
	over := ColorText.Faded(0.12).Over(ColorSurface)
	if !over.IsDeferred() || !ColorUsesPalette(over) {
		t.Fatalf("ColorText.Faded(0.12).Over(ColorSurface) = %#x, want deferred palette color", over)
	}
	if got, want := ResolveColor(over, pal[PaletteRoleText], pal), pal[PaletteRoleText].Faded(0.12).Over(pal[PaletteRoleSurface]); got != want {
		t.Errorf("ResolveColor(Over) = %#x, want %#x", got, want)
	}

	// Components() and Dark() panic on unresolved deferred colors.
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"Components(ColorAccent)", func() { _, _, _, _ = ColorAccent.Components() }},
		{"Dark(ColorAccent)", func() { _ = ColorAccent.Dark() }},
		{"Components(CurrentColor)", func() { _, _, _, _ = CurrentColor.Components() }},
		{"Dark(CurrentColor)", func() { _ = CurrentColor.Dark() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("%s did not panic", tc.name)
				}
			}()
			tc.fn()
		})
	}
}

// Dark picks the text color that contrasts more: white on dark grays and saturated blues, black on light grays and yellows (#2852).
func TestColorDark(t *testing.T) {
	for c, want := range map[Color]bool{
		RGB(0x000000): true, RGB(0x1e1e1e): true, RGB(0x005a9e): true, RGB(0x707070): true,
		RGB(0xffffff): false, RGB(0xf3f3f3): false, RGB(0xffcc00): false, RGB(0x8a8a8a): false,
	} {
		if got := c.Dark(); got != want {
			t.Errorf("%08x.Dark() = %t, want %t", uint32(c), got, want)
		}
	}
}
