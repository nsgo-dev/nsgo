package scrollbar

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// OffsetAnimation is a scroll toward an offset. A user snap ends momentum
// when it finishes. Duration is optional; zero means Animation.
type OffsetAnimation struct {
	From, To driver.Point
	Start    time.Time
	Duration time.Duration
	Momentum bool
}

// At returns where a shows the offset at now, easing out so it responds on
// the first frame, as macOS's scrolls do, and whether it arrived.
func (a *OffsetAnimation) At(now time.Time) (driver.Point, bool) {
	d := a.Duration
	if d <= 0 {
		d = Animation
	}
	x := min(max(float64(now.Sub(a.Start))/float64(d), 0), 1)
	if x >= 1 {
		return a.To, true
	}
	e := driver.Points(EaseOut(x))
	return driver.Point{
		X: a.From.X + (a.To.X-a.From.X)*e,
		Y: a.From.Y + (a.To.Y-a.From.Y)*e,
	}, false
}

// RebaseOffset carries a scroll or thumb drag along with an unclamped
// ItemScrollBy, so a change above the viewport preserves the content in view.
func RebaseOffset(config *driver.ScrollConfig, offset, delta driver.Point, moving *OffsetAnimation, drag *Drag) driver.Point {
	if moving != nil {
		moving.From = shiftOffset(moving.From, delta)
		moving.To = shiftOffset(moving.To, delta)
	}
	if drag != nil {
		drag.Shift(Along(config, delta))
	}
	return shiftOffset(offset, delta)
}

func shiftOffset(offset, delta driver.Point) driver.Point {
	return driver.Point{X: offset.X + delta.X, Y: offset.Y + delta.Y}
}
