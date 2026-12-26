// Package colorspace holds the color math the module shares: sRGB's transfer function and luminance, and conversions to and from OKLab, OKLCH and Material's HCT, which gradients, the color picker, plots and core's color schemes compute in. It imports only the standard library.
//
// An explicit float64 conversion rounds every product that is added or subtracted, as the Go specification requires to keep a compiler from fusing x*y + z into one multiply-add, which arm64's compiler does: the package's arithmetic then rounds the same on every architecture, in its functions and in each caller they are inlined into (#5914).
package colorspace

import "math"

// RGB is a color's gamma-encoded sRGB channels, from 0 to 1 inside the
// gamut.
type RGB [3]float64

// Linearize undoes sRGB's transfer function on a channel.
func Linearize(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// Delinearize applies sRGB's transfer function to a linear channel.
func Delinearize(c float64) float64 {
	if c <= 0.0031308 {
		return c * 12.92
	}
	return float64(1.055*math.Pow(c, 1/2.4)) - 0.055
}

// linearize8 maps each 8-bit sRGB channel to its linear value, matching
// Linearize(float64(i)/255) exactly.
var linearize8 = func() (t [256]float64) {
	for i := range t {
		t[i] = Linearize(float64(i) / 255)
	}
	return t
}()

// Linearize8 undoes sRGB's transfer function on an 8-bit channel.
func Linearize8(v uint8) float64 { return linearize8[v] }

// Luminance returns c's relative luminance from 0 to 1, as WCAG weighs it.
func (c RGB) Luminance() float64 {
	return LuminanceLinear(Linearize(c[0]), Linearize(c[1]), Linearize(c[2]))
}

// LuminanceLinear returns the relative luminance of linear sRGB channels.
func LuminanceLinear(r, g, b float64) float64 {
	return float64(0.2126*r) + float64(0.7152*g) + float64(0.0722*b)
}

// Luminance8 returns the relative luminance of 8-bit sRGB channels.
func Luminance8(r, g, b uint8) float64 {
	return LuminanceLinear(linearize8[r], linearize8[g], linearize8[b])
}

// gamutEpsilon absorbs the rounding of a round trip through another space.
const gamutEpsilon = 1e-6

// InGamut reports whether every channel lies within sRGB's range.
func (c RGB) InGamut() bool {
	for _, v := range c {
		if !(v >= -gamutEpsilon && v <= 1+gamutEpsilon) {
			return false
		}
	}
	return true
}

// Clamped returns c with each channel limited to sRGB's range.
func (c RGB) Clamped() RGB {
	for i, v := range c {
		c[i] = min(max(v, 0), 1)
	}
	return c
}
