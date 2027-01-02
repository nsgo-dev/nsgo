package scrollbar

import "github.com/nsgo-dev/nsgo/internal/driver"

// EdgeUnder returns how far content has scrolled under side's bars past where
// it rests: along the cross axis of a non-zooming scroll view, which does not
// scroll, it returns driver.SoftEdgeTail so the edge shows at full strength.
func EdgeUnder(c *driver.ScrollConfig, frame, content driver.Size, offset driver.Point, zoom float64, side driver.Side) driver.Points {
	horizontal := side == driver.SideLeft || side == driver.SideRight
	if horizontal != c.Horizontal && !c.Zooms() {
		return driver.SoftEdgeTail
	}
	if zoom <= 0 {
		zoom = 1
	}
	lo, hi := ZoomAxisLimits(c, frame, content, zoom, horizontal)
	at := offset.Y
	if horizontal {
		at = offset.X
	}
	if side == driver.SideTop || side == driver.SideLeft {
		return at - lo
	}
	return hi - at
}

// EdgeStrengths returns driver.EdgeStrength for each of the four sides.
func EdgeStrengths(c *driver.ScrollConfig, frame, content driver.Size, offset driver.Point, zoom float64) [4]float32 {
	var k [4]float32
	for side := range k {
		if c.Edges[side].Band() > 0 {
			k[side] = driver.EdgeStrength(EdgeUnder(c, frame, content, offset, zoom, driver.Side(side)))
		}
	}
	return k
}

// ContentFadeStops returns the combined linear-gradient alpha mask stops along
// a scroll view's primary axis from both EdgeEffects (for non-opaque
// backgrounds, driver.FadeStops) and Behavior.FadingEdge
// (driver.FadingEdgeStops), or nil when neither fades the content.
func ContentFadeStops(c *driver.ScrollConfig, frame, content driver.Size, offset driver.Point, zoom float64) []driver.GradientStop {
	if zoom <= 0 {
		zoom = 1
	}
	viewport := frame.Height
	if c.Horizontal {
		viewport = frame.Width
	}
	if viewport <= 0 {
		return nil
	}
	k := EdgeStrengths(c, frame, content, offset, zoom)
	edgeStops := driver.FadeStops(&c.Edges, k, viewport, c.Horizontal)
	var fadingStops []driver.GradientStop
	if !c.Behavior.FadingEdge.IsNone() {
		in := c.Behavior.ContentInset
		z := driver.Points(zoom)
		var total, at driver.Points
		if c.Horizontal {
			total = content.Width*z + in.Left + in.Right
			at = offset.X + in.Left
		} else {
			total = content.Height*z + in.Top + in.Bottom
			at = offset.Y + in.Top
		}
		start, end := driver.FadingEdges(c.Behavior.FadingEdge, viewport, total, at)
		fadingStops = driver.FadingEdgeStops(start, end, viewport)
	}
	return driver.CombineFadeStops(edgeStops, fadingStops)
}

// ContentFadeMask returns the linear-gradient alpha mask along a scroll view's
// primary axis combining EdgeEffects and Behavior.FadingEdge, or nil when
// neither fades the content.
func ContentFadeMask(c *driver.ScrollConfig, frame, content driver.Size, offset driver.Point, zoom float64) *driver.GradientPaint {
	stops := ContentFadeStops(c, frame, content, offset, zoom)
	if len(stops) == 0 {
		return nil
	}
	if c.Horizontal {
		return &driver.GradientPaint{X0: 0, Y0: 0.5, X1: 1, Y1: 0.5, Stops: stops}
	}
	return &driver.GradientPaint{X0: 0.5, Y0: 0, X1: 0.5, Y1: 1, Stops: stops}
}
