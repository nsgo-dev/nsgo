package geometry

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
)

// ColorSpace is where a gradient's colors mix between stops.
type ColorSpace uint8

const (
	// ColorSpaceOklab, the zero value, mixes perceptually, without the
	// grey middle sRGB gives complementary colors; Tailwind's gradients
	// mix in it.
	ColorSpaceOklab ColorSpace = iota
	// ColorSpaceSRGB mixes the channels, as CSS's gradients of plain
	// colors do.
	ColorSpaceSRGB
	ColorSpaceLinearSRGB
	// ColorSpaceOklch mixes lightness, chroma and hue, the hue the
	// shorter way round.
	ColorSpaceOklch
)

// BlendChannels mixes colors channel by channel, unpremultiplied, as
// platforms blend gradient stops.
const BlendChannels ColorSpace = 255

// MixColors returns the color t of the way from a to b, mixed in space
// with premultiplied alpha, as CSS's gradients and color-mix() mix.
// When either operand is a deferred color, the mix is deferred until resolution.
func MixColors(a, b Color, t float32, space ColorSpace) Color {
	if a.IsDeferred() || b.IsDeferred() {
		return makeDeferredColor(deferredColor{
			kind:        deferredMix,
			a:           a,
			b:           b,
			t:           canonicalFloat32(t),
			scale:       1,
			space:       space,
			usesPalette: ColorUsesPalette(a) || ColorUsesPalette(b),
		})
	}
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
	if t == 0 {
		return PackColor([4]float64{ar, ag, ab, aa})
	}
	if t == 1 {
		return PackColor([4]float64{br, bg, bb, ba})
	}
	if finite := !math.IsNaN(f) && !math.IsInf(f, 0); finite {
		if a>>8 == b>>8 {
			return PackColor([4]float64{ar, ag, ab, alpha})
		}
		if aa == 0 {
			return PackColor([4]float64{br, bg, bb, alpha})
		}
		if ba == 0 {
			return PackColor([4]float64{ar, ag, ab, alpha})
		}
	}
	x := toSpace8(uint8(a>>24), uint8(a>>16), uint8(a>>8), space)
	y := toSpace8(uint8(b>>24), uint8(b>>16), uint8(b>>8), space)
	// A transparent end takes the other's color, so no grey creeps in.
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
		// Hues take the shorter way, without premultiplying.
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

// toSpace8 converts 8-bit sRGB channels to space's coordinates.
func toSpace8(r, g, b uint8, space ColorSpace) [3]float64 {
	switch space {
	case ColorSpaceSRGB:
		return [3]float64{float64(r) / 255, float64(g) / 255, float64(b) / 255}
	case ColorSpaceLinearSRGB:
		return [3]float64{colorspace.Linearize8(r), colorspace.Linearize8(g), colorspace.Linearize8(b)}
	}
	lab := colorspace.OKLabFromLinear(colorspace.Linearize8(r), colorspace.Linearize8(g), colorspace.Linearize8(b))
	if space == ColorSpaceOklch {
		lch := lab.LCh()
		return [3]float64{lch.L, lch.C, lch.H}
	}
	return [3]float64{lab.L, lab.A, lab.B}
}

// fromSpace converts space's coordinates to sRGB channels, unclamped.
func fromSpace(c [3]float64, space ColorSpace) (r, g, b float64) {
	switch space {
	case ColorSpaceSRGB:
		return c[0], c[1], c[2]
	case ColorSpaceLinearSRGB:
		return colorspace.Delinearize(c[0]), colorspace.Delinearize(c[1]), colorspace.Delinearize(c[2])
	}
	lab := colorspace.Lab{L: c[0], A: c[1], B: c[2]}
	if space == ColorSpaceOklch {
		lab = colorspace.LCh{L: c[0], C: c[1], H: c[2]}.Lab()
	}
	rgb := lab.RGB()
	return rgb[0], rgb[1], rgb[2]
}
