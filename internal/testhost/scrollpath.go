package testhost

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// leastTouchScroll is more than the 10 points UIKit and the 8 dp Android wait for before a finger drags.
const leastTouchScroll = 12

// TouchScroll returns the path of a finger that goes down at at and scrolls by delta, nil when there is nothing to scroll. A finger that moves less than the platform's slop is a tap on what is under it, so a short delta becomes the shortest one that drags.
func TouchScroll(at, delta driver.Point) []driver.Point {
	length := math.Hypot(float64(delta.X), float64(delta.Y))
	if length == 0 {
		return nil
	}
	if length < leastTouchScroll {
		by := driver.Points(leastTouchScroll / length)
		delta.X, delta.Y = delta.X*by, delta.Y*by
	}
	return []driver.Point{at, {X: at.X - delta.X, Y: at.Y - delta.Y}}
}
