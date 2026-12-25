package android

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// What follows the seventh capability byte, as DynamicColors.java writes it (Protocol.DYNAMIC_COLORS_*).
const (
	dynamicColorsNone = iota
	// dynamicColorsRoles is Material 3's roles, in driver.ColorScheme's order, in light then dark: Android 14 and later name them.
	dynamicColorsRoles
	// dynamicColorsPalettes is the five tonal palettes, accent1 to 3 and neutral1 and 2, each from shade 0 to 1000: Android 12 and 13 have only these.
	dynamicColorsPalettes
)

// schemeRoles is how many colors a driver.ColorScheme holds.
const schemeRoles = 25

// paletteShades are the shades of a tonal palette, android.R.color.system_accent1_0 to _1000: shade s is Material's tone 100 - s/10.
var paletteShades = [...]int{0, 10, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 1000}

// readDynamicColors returns nil where the device has no palette or the runtime wrote none.
func readDynamicColors(r *reader) *driver.DynamicColors {
	if len(r.buf) == 0 {
		return nil
	}
	color := func() driver.Color {
		argb := r.u32()
		return driver.Color(argb<<8 | argb>>24)
	}
	switch r.byte() {
	case dynamicColorsRoles:
		if len(r.buf) < 2*schemeRoles*4 {
			return nil
		}
		var roles [2][schemeRoles]driver.Color
		for i := range roles {
			for j := range roles[i] {
				roles[i][j] = color()
			}
		}
		return &driver.DynamicColors{Light: schemeOf(roles[0]), Dark: schemeOf(roles[1])}
	case dynamicColorsPalettes:
		if len(r.buf) < 5*len(paletteShades)*4 {
			return nil
		}
		var palettes [5]tonalPalette
		for i := range palettes {
			for j := range palettes[i] {
				palettes[i][j] = color()
			}
		}
		return schemesOfPalettes(palettes)
	}
	return nil
}

// schemeOf is the scheme of roles in driver.ColorScheme's order.
func schemeOf(c [schemeRoles]driver.Color) driver.ColorScheme {
	return driver.ColorScheme{
		Primary: c[0], OnPrimary: c[1], PrimaryContainer: c[2], OnPrimaryContainer: c[3],
		Secondary: c[4], OnSecondary: c[5], SecondaryContainer: c[6], OnSecondaryContainer: c[7],
		Tertiary: c[8], OnTertiary: c[9], TertiaryContainer: c[10], OnTertiaryContainer: c[11],
		Surface: c[12], OnSurface: c[13], SurfaceVariant: c[14], OnSurfaceVariant: c[15],
		SurfaceDim: c[16], SurfaceBright: c[17],
		SurfaceContainerLowest: c[18], SurfaceContainerLow: c[19], SurfaceContainer: c[20],
		SurfaceContainerHigh: c[21], SurfaceContainerHighest: c[22],
		Outline: c[23], OutlineVariant: c[24],
	}
}

// tonalPalette is one of the system's palettes, by paletteShades.
type tonalPalette [len(paletteShades)]driver.Color

// tone is the palette's color at Material's tone t, CIELAB's L*: a shade's own, else between the two shades around it, mixed in CIELAB at lightness t. The float64 conversions here, in toLab and in fromLab round each product before the add, so arm64 fuses none into a multiply-add and the colors match amd64's (#6079).
func (p tonalPalette) tone(t float64) driver.Color {
	// Shades run from tone 100 down to 0.
	for i := 1; i < len(paletteShades); i++ {
		hi, lo := 100-float64(paletteShades[i-1])/10, 100-float64(paletteShades[i])/10
		switch {
		case t == hi:
			return p[i-1]
		case t == lo:
			return p[i]
		case t < hi && t > lo:
			f := (hi - t) / (hi - lo)
			_, a1, b1 := toLab(p[i-1])
			_, a2, b2 := toLab(p[i])
			return fromLab(t, a1+float64((a2-a1)*f), b1+float64((b2-b1)*f))
		}
	}
	return p[len(p)-1]
}

// schemesOfPalettes is Material 3's roles in light and dark from the tonal palettes accent1 to 3 and neutral1 and 2, at the tones Material's tonal spot scheme takes them.
func schemesOfPalettes(p [5]tonalPalette) *driver.DynamicColors {
	a1, a2, a3, n1, n2 := p[0], p[1], p[2], p[3], p[4]
	light := driver.ColorScheme{
		Primary: a1.tone(40), OnPrimary: a1.tone(100), PrimaryContainer: a1.tone(90), OnPrimaryContainer: a1.tone(10),
		Secondary: a2.tone(40), OnSecondary: a2.tone(100), SecondaryContainer: a2.tone(90), OnSecondaryContainer: a2.tone(10),
		Tertiary: a3.tone(40), OnTertiary: a3.tone(100), TertiaryContainer: a3.tone(90), OnTertiaryContainer: a3.tone(10),
		Surface: n1.tone(98), OnSurface: n1.tone(10), SurfaceVariant: n2.tone(90), OnSurfaceVariant: n2.tone(30),
		SurfaceDim: n1.tone(87), SurfaceBright: n1.tone(98),
		SurfaceContainerLowest: n1.tone(100), SurfaceContainerLow: n1.tone(96), SurfaceContainer: n1.tone(94),
		SurfaceContainerHigh: n1.tone(92), SurfaceContainerHighest: n1.tone(90),
		Outline: n2.tone(50), OutlineVariant: n2.tone(80),
	}
	dark := driver.ColorScheme{
		Primary: a1.tone(80), OnPrimary: a1.tone(20), PrimaryContainer: a1.tone(30), OnPrimaryContainer: a1.tone(90),
		Secondary: a2.tone(80), OnSecondary: a2.tone(20), SecondaryContainer: a2.tone(30), OnSecondaryContainer: a2.tone(90),
		Tertiary: a3.tone(80), OnTertiary: a3.tone(20), TertiaryContainer: a3.tone(30), OnTertiaryContainer: a3.tone(90),
		Surface: n1.tone(6), OnSurface: n1.tone(90), SurfaceVariant: n2.tone(30), OnSurfaceVariant: n2.tone(80),
		SurfaceDim: n1.tone(6), SurfaceBright: n1.tone(24),
		SurfaceContainerLowest: n1.tone(4), SurfaceContainerLow: n1.tone(10), SurfaceContainer: n1.tone(12),
		SurfaceContainerHigh: n1.tone(17), SurfaceContainerHighest: n1.tone(22),
		Outline: n2.tone(60), OutlineVariant: n2.tone(30),
	}
	return &driver.DynamicColors{Light: light, Dark: dark}
}

// toLab is c in CIELAB, under D65.
func toLab(c driver.Color) (l, a, b float64) {
	r, g, bl, _ := c.Components()
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, bl = lin(r), lin(g), lin(bl)
	x := (float64(0.4124564*r) + float64(0.3575761*g) + float64(0.1804375*bl)) / 0.95047
	y := float64(0.2126729*r) + float64(0.7151522*g) + float64(0.0721750*bl)
	z := (float64(0.0193339*r) + float64(0.1191920*g) + float64(0.9503041*bl)) / 1.08883
	f := func(t float64) float64 {
		if t > 216.0/24389 {
			return math.Cbrt(t)
		}
		return (float64(24389.0/27*t) + 16) / 116
	}
	fx, fy, fz := f(x), f(y), f(z)
	return float64(116*fy) - 16, 500 * (fx - fy), 200 * (fy - fz)
}

// fromLab is the CIELAB color l, a, b in sRGB, each channel clamped.
func fromLab(l, a, b float64) driver.Color {
	fy := (l + 16) / 116
	fx, fz := fy+a/500, fy-b/200
	inv := func(t float64) float64 {
		if t3 := t * t * t; t3 > 216.0/24389 {
			return t3
		}
		return (float64(116*t) - 16) * 27 / 24389
	}
	x, y, z := inv(fx)*0.95047, inv(fy), inv(fz)*1.08883
	gamma := func(v float64) uint32 {
		v = min(max(v, 0), 1)
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = float64(1.055*math.Pow(v, 1/2.4)) - 0.055
		}
		return uint32(math.Round(v * 255))
	}
	r := gamma(float64(3.2404542*x) - float64(1.5371385*y) - float64(0.4985314*z))
	g := gamma(float64(-0.9692660*x) + float64(1.8760108*y) + float64(0.0415560*z))
	bl := gamma(float64(0.0556434*x) - float64(0.2040259*y) + float64(1.0572252*z))
	return driver.RGB(r<<16 | g<<8 | bl)
}
