package driver

import (
	"math"
	"testing"
)

// TestImageSourceKeyNamesDataByItsBytes keys inline data by its bytes, not its address: a collected buffer's address can come back in a new buffer of the same length, whose other bytes must not name the cached image of the old ones (#738).
func TestImageSourceKeyNamesDataByItsBytes(t *testing.T) {
	data := []byte{1, 2, 3}
	before := ImageSource{Data: data}.Key()
	if again := (ImageSource{Data: append([]byte(nil), data...)}).Key(); again != before {
		t.Fatalf("the same bytes in another buffer have another key: %q, not %q", again, before)
	}
	data[0]++
	if after := (ImageSource{Data: data}).Key(); after == before {
		t.Fatalf("other bytes at the same address keep the key %q", after)
	}
}

// TestImageSourceSameAndKeyCoverVariants: sources differing only in
// their per-scale variant URIs load different images at those scales,
// so Same must say false and Key must differ, in both directions
// against a variant-less source.
func TestImageSourceSameAndKeyCoverVariants(t *testing.T) {
	a := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,AA"}}
	same := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,AA"}}
	diff := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,BB"}}
	none := ImageSource{URI: "bundle:cover"}
	emptyMap := ImageSource{URI: "bundle:cover", Variants: map[float32]string{}}
	if !a.Same(same) {
		t.Error("identical variants are not Same")
	}
	if a.Same(diff) {
		t.Error("different 2x variant is Same")
	}
	if a.Same(none) || none.Same(a) {
		t.Error("variant against no variant is Same")
	}
	if !none.Same(emptyMap) || !emptyMap.Same(none) {
		t.Error("nil and empty Variants maps are not Same")
	}
	if a.Key() != same.Key() {
		t.Error("identical variants have different keys")
	}
	if a.Key() == diff.Key() || a.Key() == none.Key() {
		t.Error("different variants share a key")
	}
	if none.Key() != emptyMap.Key() {
		t.Errorf("nil and empty Variants maps have different keys: %q vs %q", none.Key(), emptyMap.Key())
	}

	// -0.0 and +0.0 are equal map keys in Go (Same == true), so Key must agree.
	negZero := float32(math.Copysign(0, -1))
	posZeroSrc := ImageSource{URI: "bundle:cover", Variants: map[float32]string{0: "data:image/png;base64,AA"}}
	negZeroSrc := ImageSource{URI: "bundle:cover", Variants: map[float32]string{negZero: "data:image/png;base64,AA"}}
	if !posZeroSrc.Same(negZeroSrc) {
		t.Error("+0 and -0 variant scales are not Same")
	}
	if posZeroSrc.Key() != negZeroSrc.Key() {
		t.Errorf("+0 and -0 variant scales have different keys: %q vs %q", posZeroSrc.Key(), negZeroSrc.Key())
	}

	// NaN variant keys must keep their URI digests rather than dropping values on map lookup.
	nan := float32(math.NaN())
	nanA := ImageSource{URI: "bundle:cover", Variants: map[float32]string{nan: "data:image/png;base64,AA"}}
	nanB := ImageSource{URI: "bundle:cover", Variants: map[float32]string{nan: "data:image/png;base64,BB"}}
	if nanA.Key() == nanB.Key() {
		t.Errorf("NaN variant entries with different URIs share a key: %q", nanA.Key())
	}

	// Delimiter characters and null bytes inside variant URIs must not collide across entries.
	delimA := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "a;3=b\x00|v:"}}
	delimB := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "a", 3: "b\x00|v:"}}
	if delimA.Same(delimB) || delimA.Key() == delimB.Key() {
		t.Errorf("delimiter-bearing variant URIs collided: %q vs %q", delimA.Key(), delimB.Key())
	}

	// Empty base sources keep an empty key even when Variants is populated.
	if empty := (ImageSource{Variants: map[float32]string{2: "data:image/png;base64,AA"}}); empty.Key() != "" {
		t.Errorf("empty source with variants key = %q, want empty", empty.Key())
	}
}

// TestClipBoxIsThePaddingBox checks that a view clips its children inside its border: the box less each side's width, and each corner less the widths of the sides it joins, elliptical where they differ, fitted to the box first, as CSS clips overflow.
func TestClipBoxIsThePaddingBox(t *testing.T) {
	type radii = [4][2]float64
	for _, c := range []struct {
		name       string
		vs         ViewStyle
		x, y, w, h float64
		radii      radii
	}{
		{"no border", ViewStyle{CornerRadius: 16}, 0, 0, 100, 60, radii{{16, 16}, {16, 16}, {16, 16}, {16, 16}}},
		{"one width", ViewStyle{CornerRadius: 20, BorderWidth: 3}, 3, 3, 94, 54, radii{{17, 17}, {17, 17}, {17, 17}, {17, 17}}},
		{"sides", ViewStyle{CornerRadius: 12, Borders: Edges{Top: 4, Right: 1, Bottom: 1, Left: 2}}, 2, 4, 97, 55,
			radii{{10, 8}, {11, 8}, {11, 11}, {10, 11}}},
		{"wider than the corner", ViewStyle{CornerRadius: 2, BorderWidth: 5}, 5, 5, 90, 50, radii{}},
		{"fitted", ViewStyle{CornerRadius: 100, BorderWidth: 10}, 10, 10, 80, 40, radii{{20, 20}, {20, 20}, {20, 20}, {20, 20}}},
	} {
		x, y, w, h, r := c.vs.ClipBox(Size{Width: 100, Height: 60})
		near := x == c.x && y == c.y && w == c.w && h == c.h
		for i := range r {
			for j := range r[i] {
				near = near && math.Abs(r[i][j]-c.radii[i][j]) < 1e-4
			}
		}
		if !near {
			t.Errorf("%s: ClipBox = (%v, %v, %v, %v) %v, want (%v, %v, %v, %v) %v", c.name, x, y, w, h, r, c.x, c.y, c.w, c.h, c.radii)
		}
	}
}
