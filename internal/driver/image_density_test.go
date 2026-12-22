package driver

import (
	"image"
	"math"
	"testing"
)

func TestImageDensityParsing(t *testing.T) {
	valid := []struct {
		uri  string
		want float32
		has  bool
	}{
		{"logo.png", 1, false},
		{"logo@2x.png", 2, true},
		{"logo@3x.png", 3, true},
		{"/images/logo@1.5x.png", 1.5, true},
		{"asset:/icons/star@0.5x.png", 0.5, true},
		{"asset:/icons/star@2.25x.png", 2.25, true},
		{"a/b@2x", 2, true},
		{"logo@2x.png?v=1#hash", 2, true},
		{"asset:/flag@infx@2x.png", 2, true},
		{"asset:/flag@0x@3x.png", 3, true},
	}
	for _, tc := range valid {
		if got := ImageDensity(tc.uri); got != tc.want {
			t.Errorf("ImageDensity(%q) = %v, want %v", tc.uri, got, tc.want)
		}
		if got := HasImageDensity(tc.uri); got != tc.has {
			t.Errorf("HasImageDensity(%q) = %v, want %v", tc.uri, got, tc.has)
		}
		if got := (ImageSource{URI: tc.uri}).Density(); got != tc.want {
			t.Errorf("ImageSource{%q}.Density() = %v, want %v", tc.uri, got, tc.want)
		}
	}

	invalid := []string{
		"",
		"logo@x.png",
		"logo@.x.png",
		"logo@.5x.png",
		"logo@2.x.png",
		"logo@0x.png",
		"logo@0.0x.png",
		"logo@-2x.png",
		"logo@+2x.png",
		"logo@nanx.png",
		"logo@NaNx.png",
		"logo@infx.png",
		"logo@InfX.png",
		"logo@infinityx.png",
		"logo@1e40x.png",
		"logo@1e-45x.png",
		"logo@1e-308x.png",
		"logo@0x10x.png",
		"logo@ 2 x.png",
		"logo@1..2x.png",
		"logo@3X.png",
		"logo@2.png",
		"logo@2xfoo.png",
		"logo@999999999999999999999999999999999999999999x.png",
		"logo@0.000000000000000000000000000001x.png",
		"logo@0.000000000000000000000000000000000000001x.png",
	}
	for _, uri := range invalid {
		if got := ImageDensity(uri); got != 1 {
			t.Errorf("ImageDensity(%q) = %v, want 1", uri, got)
		}
		if HasImageDensity(uri) {
			t.Errorf("HasImageDensity(%q) = true, want false", uri)
		}
	}
}

func TestValidImageDensity(t *testing.T) {
	for _, d := range []float32{0.5, 1, 1.5, 2, 3, 100} {
		if !ValidImageDensity(d) {
			t.Errorf("ValidImageDensity(%v) = false, want true", d)
		}
	}
	for _, d := range []float32{
		0,
		-1,
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		math.SmallestNonzeroFloat32,
		1e-35,
	} {
		if ValidImageDensity(d) {
			t.Errorf("ValidImageDensity(%v) = true, want false", d)
		}
	}
}

func TestValidImageSize(t *testing.T) {
	for _, s := range []Size{
		{Width: 1, Height: 1},
		{Width: 100, Height: 50},
		{Width: 0.5, Height: 0.25},
	} {
		if !ValidImageSize(s) {
			t.Errorf("ValidImageSize(%v) = false, want true", s)
		}
	}
	nan := Points(math.NaN())
	inf := Points(math.Inf(1))
	for _, s := range []Size{
		{},
		{Width: 0, Height: 10},
		{Width: 10, Height: 0},
		{Width: -1, Height: 10},
		{Width: 10, Height: -1},
		{Width: nan, Height: 10},
		{Width: 10, Height: nan},
		{Width: inf, Height: 10},
		{Width: 10, Height: inf},
		{Width: -inf, Height: 10},
		{Width: 1e38, Height: 1e-38},
		{Width: 1e-38, Height: 1e38},
	} {
		if ValidImageSize(s) {
			t.Errorf("ValidImageSize(%v) = true, want false", s)
		}
		// ResizeMode.Fit must fall back cleanly to box instead of producing NaN/Inf.
		box := Size{Width: 100, Height: 50}
		got := Contain.Fit(s, box, ObjectPosition{})
		if got != (Bounds{Size: box}) {
			t.Errorf("Contain.Fit(%v, %v) = %v, want %v", s, box, got, Bounds{Size: box})
		}
	}
}

func TestCustomCursorIgnoresInvalidDeclaredSize(t *testing.T) {
	px := image.NewRGBA(image.Rect(0, 0, 32, 16))
	c := CustomCursor{
		Image: ImageSource{
			Pixels: px,
			Size:   Size{Width: Points(math.NaN()), Height: 10},
		},
	}
	if got := c.LogicalSize(); got != (Size{Width: 32, Height: 16}) {
		t.Errorf("LogicalSize() = %v, want pixel fallback 32x16", got)
	}
	c2 := CustomCursor{
		Image: ImageSource{
			Pixels: px,
			Size:   Size{Width: 1e38, Height: 1e-38},
		},
	}
	if got := c2.LogicalSize(); got != (Size{Width: 32, Height: 16}) {
		t.Errorf("LogicalSize() with overflowing ratio = %v, want pixel fallback 32x16", got)
	}
}
