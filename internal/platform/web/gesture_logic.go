package web

import "math"

// scrollBounds snapshots a scroll view's scroll state for touch pan yielding.
type scrollBounds struct {
	enabled, horizontal, zooms bool
	scrollLeft, scrollTop      float64
	maxX, maxY                 float64
}

// scrollTakes reports whether any scroll view in scrolls can scroll for a
// touch drag translated by (dx, dy), matching Android's Box.scrollTakes and
// iOS's nested scroll-view precedence: an ancestor pan yields when an inner
// scroll view can still scroll in the drag's direction.
func scrollTakes(scrolls []scrollBounds, dx, dy float64) bool {
	if len(scrolls) == 0 {
		return false
	}
	ax, ay := math.Abs(dx), math.Abs(dy)
	const eps = 0.5
	for _, sc := range scrolls {
		if !sc.enabled {
			continue
		}
		canX := (dx < 0 && sc.scrollLeft < sc.maxX-eps) || (dx > 0 && sc.scrollLeft > eps)
		canY := (dy < 0 && sc.scrollTop < sc.maxY-eps) || (dy > 0 && sc.scrollTop > eps)
		if sc.zooms {
			if (ax >= ay && canX) || (ay > ax && canY) {
				return true
			}
			continue
		}
		if sc.horizontal {
			if ax > ay && canX {
				return true
			}
		} else if ay > ax && canY {
			return true
		}
	}
	return false
}
