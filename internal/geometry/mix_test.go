package geometry

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
)

// referenceToSpace is the full-precision sRGB transfer path MixColors used
// before the 8-bit lookup table and short-circuits.
func referenceToSpace(r, g, b float64, space ColorSpace) [3]float64 {
	switch space {
	case ColorSpaceSRGB:
		return [3]float64{r, g, b}
	case ColorSpaceLinearSRGB:
		return [3]float64{colorspace.Linearize(r), colorspace.Linearize(g), colorspace.Linearize(b)}
	}
	lab := colorspace.RGB{r, g, b}.OKLab()
	if space == ColorSpaceOklch {
		lch := lab.LCh()
		return [3]float64{lch.L, lch.C, lch.H}
	}
	return [3]float64{lab.L, lab.A, lab.B}
}

// referenceMixColors computes the original, uncached result for concrete colors.
func referenceMixColors(a, b Color, t float32, space ColorSpace) Color {
	ar, ag, ab, aa := a.Components()
	br, bg, bb, ba := b.Components()
	f := float64(t)
	lerp := func(x, y float64) float64 { return x + float64((y-x)*f) }
	if space == BlendChannels {
		return PackColor([4]float64{lerp(ar, br), lerp(ag, bg), lerp(ab, bb), lerp(aa, ba)})
	}
	alpha := lerp(aa, ba)
	if alpha <= 0 {
		return 0
	}
	x := referenceToSpace(ar, ag, ab, space)
	y := referenceToSpace(br, bg, bb, space)
	if aa == 0 {
		x = y
	}
	if ba == 0 {
		y = x
	}
	var m [3]float64
	for i := range m {
		xa := float64(x[i] * aa)
		m[i] = (xa + float64((float64(y[i]*ba)-xa)*f)) / alpha
	}
	if space == ColorSpaceOklch {
		hx, hy := x[2], y[2]
		if d := hy - hx; d > 180 {
			hx += 360
		} else if d < -180 {
			hy += 360
		}
		m[2] = math.Mod(lerp(hx, hy)+360, 360)
		if x[1] < 1e-4 {
			m[2] = y[2]
		} else if y[1] < 1e-4 {
			m[2] = x[2]
		}
	}
	r, g, bl := fromSpace(m, space)
	return PackColor([4]float64{r, g, bl, alpha})
}

func TestMixColorsMatchesReference(t *testing.T) {
	spaces := []ColorSpace{ColorSpaceOklab, ColorSpaceOklch, ColorSpaceLinearSRGB, ColorSpaceSRGB, BlendChannels}
	check := func(a, b Color, amount float32, space ColorSpace) {
		t.Helper()
		if got, want := MixColors(a, b, amount, space), referenceMixColors(a, b, amount, space); got != want {
			t.Errorf("MixColors(%08x, %08x, %v, %d) = %08x, want %08x", uint32(a), uint32(b), amount, space, uint32(got), uint32(want))
		}
	}
	// Cover every possible 8-bit channel value in each channel and alpha.
	for i := range 256 {
		u := uint32(i)
		a := Color(u<<24 | (255-u)<<16 | (u*7&0xff)<<8 | 0x80)
		b := Color((u*3&0xff)<<24 | u<<16 | (255-u*5&0xff)<<8 | (u * 11 & 0xff))
		for _, space := range spaces {
			for _, tt := range []float32{0.2, 0.5, 0.8} {
				check(a, b, tt, space)
			}
		}
	}
	// Fast paths: transparent endpoints, equal RGB, and boundary t.
	for i := range 256 {
		u := uint32(i)
		rgb := u<<24 | (255-u)<<16 | (u*13&0xff)<<8
		opaque := Color(rgb | 0xff)
		transparentStart := Color(rgb)
		transparentEnd := Color(rgb | 0)
		equalA := Color(rgb | 0x40)
		equalB := Color(rgb | 0xc0)
		other := RGB(0x123456)
		for _, space := range spaces {
			for _, tt := range []float32{-0.5, 0, 0.25, 0.5, 0.75, 1, 1.5} {
				check(transparentStart, other, tt, space)
				check(other, transparentEnd, tt, space)
				check(equalA, equalB, tt, space)
				check(opaque, RGB(0xfedcba), tt, space)
				check(RGB(0xfedcba), opaque, tt, space)
			}
		}
	}
}

func TestColorDarkMatchesLuminance(t *testing.T) {
	for i := range 256 {
		u := uint32(i)
		for _, c := range []Color{
			Color(u<<24 | 0xffffff),
			Color(0xffffff<<8 | u),
			Color(u<<24 | (255-u)<<16 | u<<8 | 0xff),
		} {
			r, g, b, _ := c.Components()
			want := colorspace.RGB{r, g, b}.Luminance() < 0.179
			if got := c.Dark(); got != want {
				t.Errorf("%08x.Dark() = %t, want %t", uint32(c), got, want)
			}
		}
	}
}
