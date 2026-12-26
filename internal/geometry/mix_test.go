package geometry

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
)

// referenceMixColors computes MixColors directly via the full float64 formula
// without 8-bit LUTs or fast-path short-circuits, for exact-parity testing.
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
	toSpaceRef := func(r, g, b float64) [3]float64 {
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
	x := toSpaceRef(ar, ag, ab)
	y := toSpaceRef(br, bg, bb)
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

func TestMixColorsParity(t *testing.T) {
	spaces := []ColorSpace{
		ColorSpaceOklab,
		ColorSpaceOklch,
		ColorSpaceLinearSRGB,
		ColorSpaceSRGB,
		BlendChannels,
		ColorSpace(99),
	}
	palette := []Color{
		0x00000000,
		Transparent,
		0xff000000,
		0x12345600,
		RGB(0x000000),
		RGB(0xffffff),
		RGB(0xff0000),
		RGB(0x00ff00),
		RGB(0x0000ff),
		RGB(0xffff00),
		RGB(0x00ffff),
		RGB(0xff00ff),
		RGB(0x010000),
		RGB(0x010101),
		RGB(0x808080),
		RGB(0x7f7f7f),
		RGB(0xfefefe),
		RGB(0xfffffe),
		RGB(0x2563eb),
		RGB(0xf97316),
		RGB(0x10b981),
		RGB(0xec4899),
		0x2563eb01,
		0x2563eb40,
		0x2563eb80,
		0x2563ebfe,
		0xf9731601,
		0xf9731680,
	}
	ts := []float32{
		0,
		float32(math.Copysign(0, -1)),
		1,
		0.5,
		0.37,
		0.001,
		0.999,
		1e-6,
		1 - 1e-6,
		-0.5,
		-1,
		1.5,
		2,
		math.Nextafter32(2, 0),
		100,
		-100,
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		float32(math.NaN()),
	}

	for _, sp := range spaces {
		for _, a := range palette {
			for _, b := range palette {
				for _, f := range ts {
					got := MixColors(a, b, f, sp)
					want := referenceMixColors(a, b, f, sp)
					if got != want {
						t.Fatalf("MixColors(%08x, %08x, %v, %d) = %08x, want %08x",
							uint32(a), uint32(b), f, sp, uint32(got), uint32(want))
					}
				}
			}
		}
	}

	// Verify grid of RGB triples across all edge fast-paths and general mixing.
	other := RGB(0x2563eb)
	for r := 0; r < 256; r += 17 {
		for g := 0; g < 256; g += 17 {
			for b := 0; b < 256; b += 17 {
				rgb := uint32(r<<16 | g<<8 | b)
				c := RGB(rgb)
				cLow := Color(rgb<<8 | 0x01)
				cMid := Color(rgb<<8 | 0x80)
				for _, sp := range spaces[:5] {
					pairs := [][3]any{
						{Transparent, c, float32(0.37)},
						{c, Transparent, float32(0.37)},
						{cLow, c, float32(0.37)},
						{cMid, cLow, math.Nextafter32(2, 0)},
						{c, other, float32(0)},
						{other, c, float32(1)},
						{c, other, float32(0.37)},
					}
					for _, p := range pairs {
						ca, cb, f := p[0].(Color), p[1].(Color), p[2].(float32)
						if got, want := MixColors(ca, cb, f, sp), referenceMixColors(ca, cb, f, sp); got != want {
							t.Fatalf("grid MixColors(%08x, %08x, %v, %d) = %08x, want %08x",
								uint32(ca), uint32(cb), f, sp, uint32(got), uint32(want))
						}
					}
				}
			}
		}
	}
}

func TestColorDarkParity(t *testing.T) {
	check := func(c Color) {
		r, g, b, _ := c.Components()
		want := colorspace.RGB{r, g, b}.Luminance() < 0.179
		if got := c.Dark(); got != want {
			t.Fatalf("%08x.Dark() = %t, want %t", uint32(c), got, want)
		}
	}
	for i := range 256 {
		check(RGB(uint32(i<<16 | i<<8 | i)))
		check(RGB(uint32(i << 16)))
		check(RGB(uint32(i << 8)))
		check(RGB(uint32(i)))
	}
	for r := 0; r < 256; r += 5 {
		for g := 0; g < 256; g += 5 {
			for b := 0; b < 256; b += 5 {
				check(RGB(uint32(r<<16 | g<<8 | b)))
			}
		}
	}
}
