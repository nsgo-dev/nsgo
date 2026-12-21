package web

import "strconv"

// This file builds on every system so tests can check the alert's sizes
// without a browser.

// alertPx returns n CSS pixels of an alert's text or its room at the
// app's text size (driver.AlertConfig.FontScale, 1 where unset).
func alertPx(n, scale float32) string {
	if !(scale > 0) {
		scale = 1
	}
	return strconv.FormatFloat(float64(n*scale), 'f', -1, 32) + "px"
}
