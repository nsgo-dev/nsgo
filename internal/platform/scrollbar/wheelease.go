package scrollbar

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WheelBase returns the offset a wheel turn of delta moves on from while
// motion, the wheel's eased movement of the view, is pending: its
// destination clamped to the view's current limits, so fast turns keep
// their distance.
// A turn against motion is reversed and moves on from the displayed
// offset, even when it cannot move this view at all. A horizontal view
// takes a vertical turn only with horizontalFallback.
func WheelBase(c *driver.ScrollConfig, frame, content driver.Size, zoom float64, offset driver.Point, motion *OffsetAnimation, delta driver.Point, horizontalFallback bool) (base driver.Point, reversed bool) {
	if motion == nil {
		return offset, false
	}
	dx, dy := delta.X, delta.Y
	if !c.Zooms() {
		if c.Horizontal {
			if dx == 0 && horizontalFallback {
				dx = dy
			}
			dy = 0
		} else {
			dx = 0
		}
	}
	if (motion.To.X-offset.X)*dx < 0 || (motion.To.Y-offset.Y)*dy < 0 {
		return offset, true
	}
	if c.Zooms() {
		return ClampZoomOffset(c, frame, content, motion.To, zoom), false
	}
	return Clamp(c, frame, content, motion.To), false
}

// WheelLatchGap is the longest pause between a wheel's turns that keeps them
// on the view the last one moved, as on macOS and the web.
const WheelLatchGap = 200 * time.Millisecond

// WheelLatched reports whether a wheel's turn at now stays on v, which the
// turn at last moved: they come within WheelLatchGap and v is still among
// under, the views under the pointer. So a view at its edge stops the scroll
// rather than pass it on, and one the content brings under the pointer does
// not take a scroll already going.
func WheelLatched[V comparable](v V, last time.Time, under []V, now time.Time) bool {
	return now.Sub(last) <= WheelLatchGap && slices.Contains(under, v)
}
