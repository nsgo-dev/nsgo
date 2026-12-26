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
	au, bu := uint32(a), uint32(b)
	f := float64(t)
	finite := f-f == 0
	if space == BlendChannels {
		if finite {
			if f == 0 || au == bu {
				return Color(au)
			}
			if f == 1 {
				return Color(bu)
			}
		}
		ar, ag, ab, aa := a.Components()
		br, bg, bb, ba := b.Components()
		return PackColor([4]float64{
			ar + float64((br-ar)*f),
			ag + float64((bg-ag)*f),
			ab + float64((bb-ab)*f),
			aa + float64((ba-aa)*f),
		})
	}
	alpha, c, done := mixShortcut(au, bu, f, finite)
	if done {
		return c
	}
	opaque := finite && uint8(au) == 0xff && uint8(bu) == 0xff
	if space == ColorSpaceSRGB && opaque {
		ar, ag, ab := float64(uint8(au>>24))/255, float64(uint8(au>>16))/255, float64(uint8(au>>8))/255
		br, bg, bb := float64(uint8(bu>>24))/255, float64(uint8(bu>>16))/255, float64(uint8(bu>>8))/255
		return PackColor([4]float64{
			ar + float64((br-ar)*f),
			ag + float64((bg-ag)*f),
			ab + float64((bb-ab)*f),
			1,
		})
	}
	x, y := mixEndpoints(au, bu, space)
	return mixCoords(x, y, au, bu, f, alpha, opaque, space)
}

// mixShortcut returns the premultiplied mix's alpha at f, and its color when no color-space conversion is needed for it.
func mixShortcut(au, bu uint32, f float64, finite bool) (alpha float64, c Color, done bool) {
	aa8, ba8 := uint8(au), uint8(bu)
	aa, ba := float64(aa8)/255, float64(ba8)/255
	alpha = aa + float64((ba-aa)*f)
	if alpha <= 0 {
		return alpha, 0, true
	}
	if finite {
		if f == 0 {
			return alpha, Color(au), true
		}
		if f == 1 {
			return alpha, Color(bu), true
		}
		if aa8 == 0 {
			return alpha, Color(bu&^0xff | packChannel(alpha)), true
		}
		if ba8 == 0 || au>>8 == bu>>8 {
			return alpha, Color(au&^0xff | packChannel(alpha)), true
		}
	}
	return alpha, 0, false
}

// mixEndpoints returns both colors' coordinates in space.
func mixEndpoints(au, bu uint32, space ColorSpace) (x, y [3]float64) {
	x = toSpaceByte(uint8(au>>24), uint8(au>>16), uint8(au>>8), space)
	y = toSpaceByte(uint8(bu>>24), uint8(bu>>16), uint8(bu>>8), space)
	// A transparent end takes the other's color, so no grey creeps in.
	if uint8(au) == 0 {
		x = y
	}
	if uint8(bu) == 0 {
		y = x
	}
	return x, y
}

// mixCoords mixes the coordinates x and y of the colors au and bu at f.
func mixCoords(x, y [3]float64, au, bu uint32, f, alpha float64, opaque bool, space ColorSpace) Color {
	aa, ba := float64(uint8(au))/255, float64(uint8(bu))/255
	var m [3]float64
	if opaque {
		for i := range m {
			m[i] = x[i] + float64((y[i]-x[i])*f)
		}
	} else {
		for i := range m {
			xa := float64(x[i] * aa)
			m[i] = (xa + float64((float64(y[i]*ba)-xa)*f)) / alpha
		}
	}
	if space == ColorSpaceOklch {
		// Hues take the shorter way, without premultiplying.
		hx, hy := x[2], y[2]
		if d := hy - hx; d > 180 {
			hx += 360
		} else if d < -180 {
			hy += 360
		}
		m[2] = math.Mod(hx+float64((hy-hx)*f)+360, 360)
		if x[1] < 1e-4 {
			m[2] = y[2]
		} else if y[1] < 1e-4 {
			m[2] = x[2]
		}
	}
	r, g, bl := fromSpace(m, space)
	return PackColor([4]float64{r, g, bl, alpha})
}

// PairMixer mixes one pair of colors at many points, converting them to the color space once. Its At returns exactly what MixColors returns.
type PairMixer struct {
	a, b      Color
	space     ColorSpace
	converted bool
	x, y      [3]float64
}

// NewPairMixer returns a mixer of a and b in space.
func NewPairMixer(a, b Color, space ColorSpace) PairMixer {
	return PairMixer{a: a, b: b, space: space}
}

// At returns MixColors(a, b, t, space).
func (p *PairMixer) At(t float32) Color {
	if p.space == BlendChannels || p.a.IsDeferred() || p.b.IsDeferred() {
		return MixColors(p.a, p.b, t, p.space)
	}
	au, bu := uint32(p.a), uint32(p.b)
	f := float64(t)
	finite := f-f == 0
	alpha, c, done := mixShortcut(au, bu, f, finite)
	if done {
		return c
	}
	if !p.converted {
		p.x, p.y = mixEndpoints(au, bu, p.space)
		p.converted = true
	}
	opaque := finite && uint8(au) == 0xff && uint8(bu) == 0xff
	return mixCoords(p.x, p.y, au, bu, f, alpha, opaque, p.space)
}

func packChannel(v float64) uint32 {
	return uint32(float64(min(max(v, 0), 1)*255) + 0.5)
}

// toSpaceByte converts 8-bit sRGB channels to space's coordinates using the
// precomputed 8-bit linearization table.
func toSpaceByte(r, g, b uint8, space ColorSpace) [3]float64 {
	switch space {
	case ColorSpaceSRGB:
		return [3]float64{float64(r) / 255, float64(g) / 255, float64(b) / 255}
	case ColorSpaceLinearSRGB:
		return [3]float64{colorspace.LinearizeByte(r), colorspace.LinearizeByte(g), colorspace.LinearizeByte(b)}
	}
	lab := colorspace.OKLabFromLinear(colorspace.LinearizeByte(r), colorspace.LinearizeByte(g), colorspace.LinearizeByte(b))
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
