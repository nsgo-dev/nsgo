package driver

import (
	"hash/maphash"
	"strconv"
	"testing"
)

func TestFadesReuseBaseExpression(t *testing.T) {
	const ink = Color(0x123456ff)
	if got, want := CurrentColor.Faded(0.7).Resolve(ink), ink.Faded(0.7); got != want {
		t.Fatalf("deferred fade = %#x, literal fade = %#x", got, want)
	}
	for _, base := range []DeferredColor{ColorAccent, CurrentColor, ThemeColor("custom")} {
		for i := range 10000 {
			faded := base.Faded(float32(i) / 9999).Faded(0.5)
			if faded.expr != base.expr {
				t.Fatalf("fade step %d replaced the base expression", i)
			}
		}
	}
}

func TestDeferredColorsBeyond16BitIDs(t *testing.T) {
	colors := make([]DeferredColor, 1<<16)
	for i := range colors {
		colors[i] = ThemeColor("role-" + strconv.Itoa(i))
		if !colors[i].IsSet() {
			t.Fatalf("role %d was dropped", i)
		}
	}
	for i, color := range colors {
		name := "role-" + strconv.Itoa(i)
		if color.value().name != name || color != ThemeColor(name) {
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
		if c, err := ParseColor(deferred); err == nil {
			t.Errorf("ParseColor(%q) = %#x, nil; want error for deferred color", deferred, c)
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

func TestParseColorValueDeferred(t *testing.T) {
	lit, err := ParseColorValue("#010203")
	if err != nil || lit.IsDeferred() || lit.Color != 0x010203ff {
		t.Fatalf("ParseColorValue(#010203) = %+v, %v", lit, err)
	}
	cur, err := ParseColorValue("CURRENTCOLOR")
	if err != nil || !cur.IsDeferred() || !cur.Deferred.IsCurrentColor() || cur.Color != 0 {
		t.Fatalf("ParseColorValue(CURRENTCOLOR) = %+v, %v", cur, err)
	}
	if got := cur.Resolve(RGB(0xff0000)); got != RGB(0xff0000) {
		t.Fatalf("cur.Resolve(red) = %#x, want %#x", got, RGB(0xff0000))
	}

	mix1, err := ParseColorValue("color-mix(in srgb, currentColor, white)")
	if err != nil || !mix1.IsDeferred() || mix1.Color != 0 {
		t.Fatalf("ParseColorValue(mix1) = %+v, %v", mix1, err)
	}
	if got := mix1.Resolve(RGB(0xff0000)); colorDistance(got, 0xff8080ff) > 1 {
		t.Errorf("mix1(red) = %#x, want ~0xff8080ff", got)
	}
	if got := mix1.Resolve(RGB(0x0000ff)); colorDistance(got, 0x8080ffff) > 1 {
		t.Errorf("mix1(blue) = %#x, want ~0x8080ffff", got)
	}

	nested, err := ParseColorValue("color-mix(in srgb, color-mix(in oklab, currentColor 40%, #0000ff), white 25%)")
	if err != nil || !nested.IsDeferred() {
		t.Fatalf("ParseColorValue(nested) = %+v, %v", nested, err)
	}
	wantRed := MixColors(MixColors(RGB(0xff0000), RGB(0x0000ff), 0.6, ColorSpaceOklab), RGB(0xffffff), 0.25, ColorSpaceSRGB)
	if got := nested.Resolve(RGB(0xff0000)); colorDistance(got, wantRed) > 1 {
		t.Errorf("nested(red) = %#x, want %#x", got, wantRed)
	}
	wantGreen := MixColors(MixColors(RGB(0x00ff00), RGB(0x0000ff), 0.6, ColorSpaceOklab), RGB(0xffffff), 0.25, ColorSpaceSRGB)
	if got := nested.Resolve(RGB(0x00ff00)); colorDistance(got, wantGreen) > 1 {
		t.Errorf("nested(green) = %#x, want %#x", got, wantGreen)
	}

	scaled, err := ParseColorValue("color-mix(in srgb, currentColor 30%, blue 30%)")
	if err != nil || !scaled.IsDeferred() {
		t.Fatalf("ParseColorValue(scaled) = %+v, %v", scaled, err)
	}
	if got := scaled.Resolve(RGB(0xff0000)); colorDistance(got, 0x80008099) > 1 {
		t.Errorf("scaled(red) = %#x, want ~0x80008099", got)
	}

	// Chained alpha modifiers combine accurately.
	faded := CurrentColor.WithAlpha(0.5).WithAlpha(0.2)
	if got := faded.Resolve(RGB(0xfb2c36)); got != Color(0xfb2c361a) {
		t.Errorf("faded(0.5*0.2) = %#x, want 0xfb2c361a", got)
	}

	// Two independently parsed identical mixes are structurally equal (both == and Equal) and hash identically.
	mix1Again, err := ParseColorValue("color-mix(in srgb, currentColor, white)")
	if err != nil {
		t.Fatal(err)
	}
	if !mix1.Equal(mix1Again) || mix1 != mix1Again || mix1.Deferred != mix1Again.Deferred {
		t.Error("independently parsed identical deferred mixes did not compare equal")
	}
	if CurrentColor.WithAlpha(0.5) != CurrentColor.WithAlpha(0.5) {
		t.Error("identical WithAlpha deferred colors did not compare == equal")
	}
	if PaintDeferred(mix1.Deferred) != PaintDeferred(mix1Again.Deferred) {
		t.Error("identical deferred paints did not compare == equal")
	}
	if (BoxShadow{Blur: 2, DeferredColor: mix1.Deferred}) != (BoxShadow{Blur: 2, DeferredColor: mix1Again.Deferred}) {
		t.Error("identical deferred box shadows did not compare == equal")
	}
	if (ColorStop{DeferredColor: mix1.Deferred}) != (ColorStop{DeferredColor: mix1Again.Deferred}) {
		t.Error("identical deferred color stops did not compare == equal")
	}
	if mix1.Equal(nested) || mix1 == nested {
		t.Error("different deferred mixes compared Equal")
	}
	seed := maphash.MakeSeed()
	hashOf := func(d DeferredColor) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		d.WriteHash(&h)
		return h.Sum64()
	}
	if hashOf(mix1.Deferred) != hashOf(mix1Again.Deferred) {
		t.Error("independently parsed identical deferred mixes hashed differently")
	}

	// Non-finite and out-of-range color-mix percentages are rejected.
	for _, invalid := range []string{
		"color-mix(in srgb, currentColor NaN%, white)",
		"color-mix(in srgb, currentColor Inf%, white)",
		"color-mix(in srgb, currentColor -10%, white)",
		"color-mix(in srgb, currentColor 150%, white)",
	} {
		if got, err := ParseColorValue(invalid); err == nil {
			t.Errorf("ParseColorValue(%q) = %+v, nil; want error", invalid, got)
		}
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
