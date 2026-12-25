package web

import "strconv"

// This file builds on every system so tests can check alert sizing and
// WCAG AA contrast without a browser.

// alertColors holds the palette for browser alerts and action sheets.
// Every text and button foreground meets WCAG AA contrast (>= 4.5:1) against
// panel in both light and dark modes.
type alertColors struct {
	ink, panel, line, muted, danger string
}

func alertPalette(dark bool) alertColors {
	if dark {
		return alertColors{
			ink:    "#e6edf3",
			panel:  "#2d333b",
			line:   "#444c56",
			muted:  "#9da5ae",
			danger: "#ff7b72",
		}
	}
	return alertColors{
		ink:    "#1f2328",
		panel:  "#ffffff",
		line:   "#d0d7de",
		muted:  "#59636e",
		danger: "#cf222e",
	}
}

// alertPx returns n CSS pixels of an alert's text or its room at the
// app's text size (driver.AlertConfig.FontScale, 1 where unset).
func alertPx(n, scale float32) string {
	if !(scale > 0) {
		scale = 1
	}
	return strconv.FormatFloat(float64(n*scale), 'f', -1, 32) + "px"
}
