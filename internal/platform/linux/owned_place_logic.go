package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// displayVisibleArea chooses the connected display whose frame contains
// parent's center (or the nearest display when parent lies outside every
// display) and returns its usable visible area.
func displayVisibleArea(parent driver.Bounds, screens []driver.DisplayInfo) (driver.Bounds, bool) {
	if len(screens) == 0 {
		return driver.Bounds{}, false
	}
	frameOf := func(d driver.DisplayInfo) driver.Bounds {
		if d.Frame.Size.Width > 0 && d.Frame.Size.Height > 0 {
			return d.Frame
		}
		return d.VisibleFrame
	}
	visibleOf := func(d driver.DisplayInfo) driver.Bounds {
		if d.VisibleFrame.Size.Width > 0 && d.VisibleFrame.Size.Height > 0 {
			return d.VisibleFrame
		}
		return d.Frame
	}
	center := driver.Point{
		X: parent.Origin.X + parent.Size.Width/2,
		Y: parent.Origin.Y + parent.Size.Height/2,
	}
	for _, d := range screens {
		f := frameOf(d)
		if center.X >= f.Origin.X && center.X < f.Origin.X+f.Size.Width &&
			center.Y >= f.Origin.Y && center.Y < f.Origin.Y+f.Size.Height {
			return visibleOf(d), true
		}
	}
	best, bestDist := screens[0], math.Inf(1)
	for _, d := range screens {
		f := frameOf(d)
		dx := max(max(float64(f.Origin.X-center.X), float64(center.X-(f.Origin.X+f.Size.Width))), 0)
		dy := max(max(float64(f.Origin.Y-center.Y), float64(center.Y-(f.Origin.Y+f.Size.Height))), 0)
		if dist := dx*dx + dy*dy; dist < bestDist {
			best, bestDist = d, dist
		}
	}
	return visibleOf(best), true
}

// centerOverParentPosition returns the visual top-left corner for a child
// window of outer size child centered over parent and clamped into the visible
// area of the parent's display so its top-left stays reachable.
func centerOverParentPosition(parent driver.Bounds, child driver.Size, screens []driver.DisplayInfo) driver.Point {
	pos := driver.Point{
		X: parent.Origin.X + (parent.Size.Width-child.Width)/2,
		Y: parent.Origin.Y + (parent.Size.Height-child.Height)/2,
	}
	area, ok := displayVisibleArea(parent, screens)
	if !ok || area.Size.Width <= 0 || area.Size.Height <= 0 {
		return pos
	}
	pos.X = max(min(pos.X, area.Origin.X+area.Size.Width-child.Width), area.Origin.X)
	pos.Y = max(min(pos.Y, area.Origin.Y+area.Size.Height-child.Height), area.Origin.Y)
	return pos
}
