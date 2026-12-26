// Package geometry holds NSGo's value types, points, sizes and colors, with their color math, on the standard library and internal/colorspace alone, so that the public geometry package names them without linking the runtime. internal/driver and core alias them.
package geometry

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
)

// Points is a length in platform-independent points (iOS points, Android dp,
// CSS pixels at a zoom of 1).
type Points float32

// Auto marks a length the layout computes, such as a text engine's
// unbounded width. Styles use core.Length instead.
var Auto = Points(float32(math.NaN()))

// IsAuto reports whether p is Auto.
func (p Points) IsAuto() bool { return p != p }

// Point is a position in points.
type Point struct{ X, Y Points }

// Size is a width and a height in points.
type Size struct{ Width, Height Points }

// Bounds is a rectangle: its origin relative to the parent's and its size.
type Bounds struct {
	Origin Point
	Size   Size
}

// Contains reports whether p lies inside b.
func (b Bounds) Contains(p Point) bool {
	return p.X >= b.Origin.X && p.Y >= b.Origin.Y &&
		p.X < b.Origin.X+b.Size.Width && p.Y < b.Origin.Y+b.Size.Height
}

// Color is an sRGB color packed as 0xRRGGBBAA in its low 32 bits, or a
// semantic/deferred color expression packed in its high 32 bits (resolved
// by core before reaching platform backends). Its zero value is unset: no
// background, or text color inherited from the parent.
type Color uint64

// Transparent is a color that draws nothing but, unlike 0, is set: a border Transparent colors draws none, where one left 0 draws in the text color.
const Transparent Color = 0x00000100

// RGB returns an opaque color from 0xRRGGBB.
func RGB(hex uint32) Color { return Color(hex<<8 | 0xff) }

// RGBA returns a color from 0xRRGGBB and an alpha from 0 to 1.
func RGBA(hex uint32, alpha float32) Color {
	// The float32 conversion rounds the product before the add, so no target fuses them into one multiply-add and the alpha is the same on every architecture, in RGBA and in each caller it is inlined into (#5297).
	a := uint32(float32(min(max(alpha, 0), 1)*255) + 0.5)
	return Color(hex<<8 | a)
}

// IsDeferred reports whether c is a semantic theme color or CSS currentColor
// expression rather than a concrete 32-bit RGBA literal.
func (c Color) IsDeferred() bool { return uint32(c>>32) != 0 }

// Faded returns c with its alpha multiplied by f, from 0 to 1.
func (c Color) Faded(f float32) Color {
	if c.IsDeferred() {
		return fadeDeferredColor(c, f)
	}
	a := uint32(float32(float32(c&0xff)*min(max(f, 0), 1)) + 0.5)
	return Color(uint32(c)&^0xff | a)
}

// WithAlpha returns c with its alpha set to a, from 0 to 1.
func (c Color) WithAlpha(a float32) Color { return ColorWithAlpha(c, a) }

// Mix returns c mixed with other by t, from 0 (c) to 1 (other), alpha included.
func (c Color) Mix(other Color, t float32) Color { return MixColors(c, other, t, BlendChannels) }

// Over returns c drawn over an opaque under.
func (c Color) Over(under Color) Color {
	if c.IsDeferred() || under.IsDeferred() {
		return makeDeferredColor(deferredColor{
			kind:        deferredOver,
			a:           c,
			b:           under,
			usesPalette: ColorUsesPalette(c) || ColorUsesPalette(under),
		})
	}
	a := uint32(c & 0xff)
	mix := func(shift uint) Color {
		top, bottom := uint32(c>>shift&0xff), uint32(under>>shift&0xff)
		return Color((top*a + bottom*(255-a) + 127) / 255 << shift)
	}
	return mix(24) | mix(16) | mix(8) | 0xff
}

// Dark reports whether black text on c would contrast less than white text: its relative luminance, as WCAG computes it, is below the one at which both contrast the same.
func (c Color) Dark() bool {
	if c.IsDeferred() {
		panic("core: cannot read literal RGBA channels of unresolved semantic or currentColor Color; call Scope.ResolveColor first")
	}
	return colorspace.LuminanceFromLinear(
		colorspace.LinearizeByte(uint8(c>>24)),
		colorspace.LinearizeByte(uint8(c>>16)),
		colorspace.LinearizeByte(uint8(c>>8)),
	) < 0.179
}

// Components returns the red, green, blue and alpha channels from 0 to 1.
func (c Color) Components() (r, g, b, a float64) {
	if c.IsDeferred() {
		panic("core: cannot read literal RGBA channels of unresolved semantic or currentColor Color; call Scope.ResolveColor first")
	}
	return float64(c>>24&0xff) / 255, float64(c>>16&0xff) / 255,
		float64(c>>8&0xff) / 255, float64(c&0xff) / 255
}
