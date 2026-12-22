package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so tests can check the alert's sizes
// without Windows.

// alertButtonMinH is the height of an alert's buttons at the default text
// size, the least it takes.
const alertButtonMinH = 32

// alertMetrics are the sizes of an alert's text and buttons at the app's
// text size (driver.AlertConfig.FontScale, 1 where unset): its title's
// and message's fonts, and its buttons' height, which grows with their
// labels but never shrinks below the content dialog's 32 points.
func alertMetrics(scale float32) (title, message driver.Font, buttonH float32) {
	if !(scale > 0) {
		scale = 1
	}
	title = driver.Font{Size: driver.Points(20 * scale), Weight: driver.FontWeightSemibold}
	message = driver.Font{Size: driver.Points(14 * scale)}
	return title, message, alertButtonMinH * max(scale, 1)
}
