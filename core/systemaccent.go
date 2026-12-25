package core

import "math"

// withSystemAccent returns a copy of t whose light and dark accent families are
// derived from accent. Neutral and semantic roles stay untouched.
func (t *Theme) withSystemAccent(accent Color) *Theme {
	c := t.Clone()
	accent |= 0xff
	applySystemAccent(&c.Light, accent, false)
	applySystemAccent(&c.Dark, accent, true)
	return c
}

// applySystemAccent derives the Accent family (fill, hover/pressed states,
// foreground text by luminance, selection, focus ring and ui's accentFill
// role) from an opaque system accent color. The mixing weights reproduce
// DefaultTheme's built-in light and dark blue roles.
func applySystemAccent(p *Palette, accent Color, dark bool) {
	p.Accent = accent
	p.AccentText = accentTextColor(accent)
	if dark {
		p.AccentHover = RGB(0xffffff).Faded(0.12).Over(accent)
		p.AccentPressed = RGB(0x000000).Faded(0.12).Over(accent)
		p.Selection = accent.Faded(0.24)
		p.Focus = accent.Faded(0.8)
	} else {
		p.AccentHover = RGB(0x000000).Faded(0.12).Over(accent)
		p.AccentPressed = RGB(0x000000).Faded(0.25).Over(accent)
		p.Selection = accent.Faded(0.22)
		p.Focus = accent.Faded(0.55)
	}
	p.SetColor("accentFill", accent)
}

// accentTextColor picks readable foreground text on an accent fill: white up
// through mid-luminance accents (including macOS blue and GNOME's Adwaita
// accents) and dark ink on bright accents such as yellow.
func accentTextColor(accent Color) Color {
	if relativeLuminance(accent) > 0.36 {
		return RGB(0x1f1f1f)
	}
	return RGB(0xffffff)
}

// relativeLuminance computes the WCAG 2.x relative luminance of c in [0, 1].
func relativeLuminance(c Color) float64 {
	linear := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.Components()
	// The float64 conversions round each product before the add, so arm64 fuses none into a multiply-add and the foreground picked matches amd64's (#6079).
	return float64(0.2126*linear(r)) + float64(0.7152*linear(g)) + float64(0.0722*linear(b))
}
