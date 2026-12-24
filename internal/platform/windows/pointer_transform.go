//go:build windows

package windows

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// pointerMatrix follows place, including transitions and native values.
func (v *view) pointerMatrix() driver.Matrix3D {
	f := frameOf(v)
	m := v.shownStyle().Matrix(f.Size)
	if k, ok := v.keyframe(); ok {
		m = k.Matrix(f.Size).Mul(m)
	}
	if p := v.parent; p != nil {
		at := driver.Point{X: f.Origin.X - p.offset.X, Y: f.Origin.Y - p.offset.Y}
		m = driver.ChildPerspective(p.shownStyle().ChildPerspective, frameOf(p).Size, at).Mul(m)
	}
	if fd := v.fading; fd != nil && fd.phase.Transition().Property == driver.LayoutScale {
		cx, cy := float64(f.Size.Width)/2, float64(f.Size.Height)/2
		m = m.Mul(driver.Translate3D(cx, cy, 0)).Mul(driver.Matrix3D{fd.shown, 0, 0, 0, 0, fd.shown, 0, 0,
			0, 0, 1, 0, 0, 0, 0, 1}).Mul(driver.Translate3D(-cx, -cy, 0))
	}
	return m
}

func (v *view) local(p driver.Point) driver.Point {
	local, ok := driver.IntoView(frameOf(v), v.pointerMatrix(), p)
	if !ok {
		return driver.Point{X: driver.Points(math.Inf(1)), Y: driver.Points(math.Inf(1))}
	}
	return local
}

// surfacePoint maps a point of the window into v's viewport.
func (v *view) surfacePoint(p driver.Point) driver.Point {
	if parent := v.parent; parent != nil {
		p = parent.contentPoint(parent.surfacePoint(p))
	}
	return v.local(p)
}

// placed returns the box of the surface that box b of v's viewport shows in, through v's transforms and those, the scrolling and the zoom of the views around it, and the part of it that they and the window leave in sight. Both are empty when v shows nowhere, as edge-on in 3D.
func (v *view) placed(b driver.Bounds) (box, visible driver.Bounds) {
	corners := func(b driver.Bounds) [4]driver.Point {
		x0, y0, x1, y1 := b.Origin.X, b.Origin.Y, b.Origin.X+b.Size.Width, b.Origin.Y+b.Size.Height
		return [4]driver.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
	}
	at, visible, beyond := corners(b), b, false
	for p := v; p != nil; p = p.parent {
		seen := corners(visible)
		for i := range at {
			at[i], seen[i] = p.outward(at[i]), p.outward(seen[i])
		}
		var ok bool
		if visible, ok = driver.PointBounds(seen); !ok {
			return driver.Bounds{}, driver.Bounds{}
		}
		// An overlay past the window's edges shows whole, in a window of its own.
		beyond = beyond || p.viewProps().BeyondWindow
		around := p.parent
		switch {
		case beyond:
		case around == nil:
			visible = overlap(visible, driver.Bounds{Size: frameOf(p).Size})
		case around.kind == driver.KindScroll || around.shownStyle().Clip:
			visible = overlap(visible, driver.Bounds{Size: frameOf(around).Size})
		}
	}
	box, ok := driver.PointBounds(at)
	if !ok {
		return driver.Bounds{}, driver.Bounds{}
	}
	return box, visible
}

// outward maps a point of v's viewport into its parent's, or the surface: local's inverse.
func (v *view) outward(p driver.Point) driver.Point {
	f := frameOf(v)
	x, y := v.pointerMatrix().Apply(float64(p.X), float64(p.Y))
	p = driver.Point{X: driver.Points(x) + f.Origin.X, Y: driver.Points(y) + f.Origin.Y}
	if o := v.parent; o != nil {
		z := driver.Points(o.zoomScale())
		p = driver.Point{X: p.X*z - o.offset.X, Y: p.Y*z - o.offset.Y}
	}
	return p
}

// overlap returns what a and b share, empty for nothing.
func overlap(a, b driver.Bounds) driver.Bounds {
	x0, y0 := max(a.Origin.X, b.Origin.X), max(a.Origin.Y, b.Origin.Y)
	x1, y1 := min(a.Origin.X+a.Size.Width, b.Origin.X+b.Size.Width), min(a.Origin.Y+a.Size.Height, b.Origin.Y+b.Size.Height)
	if x1 <= x0 || y1 <= y0 {
		return driver.Bounds{}
	}
	return driver.Bounds{Origin: driver.Point{X: x0, Y: y0}, Size: driver.Size{Width: x1 - x0, Height: y1 - y0}}
}
