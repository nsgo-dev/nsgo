package ios

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// selectionCaret is a caret segment in the selection area's drawn coordinates,
// from its line's top to its bottom.
type selectionCaret struct {
	top, bottom driver.Point
}

func finitePoint(p driver.Point) bool {
	x, y := float64(p.X), float64(p.Y)
	return !math.IsNaN(x) && !math.IsInf(x, 0) && !math.IsNaN(y) && !math.IsInf(y, 0)
}

func finiteBounds(b driver.Bounds) bool {
	ox, oy := float64(b.Origin.X), float64(b.Origin.Y)
	w, h := float64(b.Size.Width), float64(b.Size.Height)
	return !math.IsNaN(ox) && !math.IsInf(ox, 0) &&
		!math.IsNaN(oy) && !math.IsInf(oy, 0) &&
		!math.IsNaN(w) && !math.IsInf(w, 0) &&
		!math.IsNaN(h) && !math.IsInf(h, 0)
}

// newSelectionCaret builds a selectionCaret from its drawn top and bottom
// endpoints, returning false when either endpoint is non-finite or collapsed.
func newSelectionCaret(top, bottom driver.Point) (selectionCaret, bool) {
	if !finitePoint(top) || !finitePoint(bottom) {
		return selectionCaret{}, false
	}
	c := selectionCaret{top: top, bottom: bottom}
	if c.length() <= 0 {
		return selectionCaret{}, false
	}
	return c, true
}

// mid returns the midpoint of the caret segment in the area's coordinates.
func (c selectionCaret) mid() driver.Point {
	return driver.Point{
		X: (c.top.X + c.bottom.X) / 2,
		Y: (c.top.Y + c.bottom.Y) / 2,
	}
}

// length returns the drawn height of the caret segment in points.
func (c selectionCaret) length() float64 {
	return math.Hypot(float64(c.bottom.X-c.top.X), float64(c.bottom.Y-c.top.Y))
}

// angle returns the clockwise angle in radians from vertical (0, +1) to the
// caret segment, matching Core Animation's Z rotation in y-down coordinates.
func (c selectionCaret) angle() float64 {
	return math.Atan2(float64(c.top.X-c.bottom.X), float64(c.bottom.Y-c.top.Y))
}

// loupeRect returns an axis-aligned caret rectangle in the area's coordinates
// for UITextLoupeSession, guaranteed to be at least minSize along both axes
// and centered on the caret midpoint.
func (c selectionCaret) loupeRect(minSize float64) driver.Bounds {
	minX := min(float64(c.top.X), float64(c.bottom.X))
	maxX := max(float64(c.top.X), float64(c.bottom.X))
	minY := min(float64(c.top.Y), float64(c.bottom.Y))
	maxY := max(float64(c.top.Y), float64(c.bottom.Y))
	w, h := maxX-minX, maxY-minY
	mid := c.mid()
	if w < minSize {
		minX = float64(mid.X) - minSize/2
		w = minSize
	}
	if h < minSize {
		minY = float64(mid.Y) - minSize/2
		h = minSize
	}
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(minX), Y: driver.Points(minY)},
		Size:   driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
	}
}

// planeInvertible reports whether the image of unit basis vectors (0,0), (1,0),
// (0,1) under a view's transform spans a non-degenerate 2D area.
func planeInvertible(o, ex, ey driver.Point) bool {
	if !finitePoint(o) || !finitePoint(ex) || !finitePoint(ey) {
		return false
	}
	ux, uy := float64(ex.X-o.X), float64(ex.Y-o.Y)
	vx, vy := float64(ey.X-o.X), float64(ey.Y-o.Y)
	return math.Abs(ux*vy-uy*vx) > 1e-12
}

// untransformedLayoutRect returns a view's untransformed frame in its superview
// from its center (layer position), bounds size and layer anchor point.
func untransformedLayoutRect(center driver.Point, size driver.Size, anchor driver.Point) driver.Bounds {
	return driver.Bounds{
		Origin: driver.Point{
			X: driver.Points(float64(center.X) - float64(size.Width)*float64(anchor.X)),
			Y: driver.Points(float64(center.Y) - float64(size.Height)*float64(anchor.Y)),
		},
		Size: size,
	}
}

// zoomPlaneOrigin returns the layout origin of a zoomed UIScrollView's content
// view in the selection area from the scroll viewport's layout origin, its
// zoomed contentOffset and its zoomScale.
func zoomPlaneOrigin(viewport, contentOffset driver.Point, zoomScale float64) driver.Point {
	if zoomScale <= 0 {
		return viewport
	}
	return driver.Point{
		X: viewport.X - driver.Points(float64(contentOffset.X)/zoomScale),
		Y: viewport.Y - driver.Points(float64(contentOffset.Y)/zoomScale),
	}
}

// unionSelectionRects returns the bounding box covering all finite, non-empty
// rectangles in rects.
func unionSelectionRects(rects []driver.Bounds) (driver.Bounds, bool) {
	var minX, minY, maxX, maxY float64
	has := false
	for _, r := range rects {
		if !finiteBounds(r) || (r.Size.Width <= 0 && r.Size.Height <= 0) {
			continue
		}
		x0, y0 := float64(r.Origin.X), float64(r.Origin.Y)
		x1, y1 := x0+float64(r.Size.Width), y0+float64(r.Size.Height)
		if !has {
			minX, minY, maxX, maxY = min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)
			has = true
			continue
		}
		minX = min(minX, x0, x1)
		minY = min(minY, y0, y1)
		maxX = max(maxX, x0, x1)
		maxY = max(maxY, y0, y1)
	}
	if !has {
		return driver.Bounds{}, false
	}
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(minX), Y: driver.Points(minY)},
		Size:   driver.Size{Width: driver.Points(maxX - minX), Height: driver.Points(maxY - minY)},
	}, true
}

// unionSelectionPoints returns the bounding box covering all finite points in pts.
func unionSelectionPoints(pts ...driver.Point) (driver.Bounds, bool) {
	var minX, minY, maxX, maxY float64
	has := false
	for _, p := range pts {
		if !finitePoint(p) {
			continue
		}
		x, y := float64(p.X), float64(p.Y)
		if !has {
			minX, minY, maxX, maxY = x, y, x, y
			has = true
			continue
		}
		minX, minY = min(minX, x), min(minY, y)
		maxX, maxY = max(maxX, x), max(maxY, y)
	}
	if !has {
		return driver.Bounds{}, false
	}
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(minX), Y: driver.Points(minY)},
		Size:   driver.Size{Width: driver.Points(maxX - minX), Height: driver.Points(maxY - minY)},
	}, true
}
