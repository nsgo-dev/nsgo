package ios

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// panYieldsToAncestor is shared by the native scroll pan and the zoom gate,
// which only intervenes for horizontal drags.
func panYieldsToAncestor(dx, dy float64, horizontalOnly bool, inner, ancestor func(horizontal bool, delta float64) bool) bool {
	horizontal := math.Abs(dx) > math.Abs(dy)
	delta := dy
	if horizontal {
		delta = dx
	}
	return delta != 0 && (!horizontalOnly || horizontal) && !inner(horizontal, delta) && ancestor(horizontal, delta)
}

func scrollAxisCanMove(offset, start, end, delta float64) bool {
	const slack = 0.5 // offsets land on fractions of a point
	// The content offset moves in the opposite direction to the finger.
	return delta > 0 && offset > start+slack || delta < 0 && offset < end-slack
}

// indicatorInset is a scroll indicator's inset on one side: app, the app's
// own, past what covers the view there (a header, the keyboard), less the
// part of covered in the safe area, which UIKit adds itself.
func indicatorInset(app, covered driver.Points, safe float64) float64 {
	return float64(app) + max(float64(covered)-safe, 0)
}
