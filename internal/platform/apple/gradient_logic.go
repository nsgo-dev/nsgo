package apple

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// CAGradientLayer works its colors out over a unit square and stretches the result over the layer, so in a box that is not square a slanted gradient's lines of equal color turn, and a conic one's angles bunch up. These functions move a gradient's line or stops so the stretched result is the one asked for.

// unitLine is where the line of linear gradient p over a w by h box starts and ends in the unit square.
func unitLine(p *driver.GradientPaint, w, h float64) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = float64(p.X0), float64(p.Y0), float64(p.X1), float64(p.Y1)
	dx, dy := (x1-x0)*w, (y1-y0)*h
	// The color changes by gx along the box's width and by gy along its height.
	gx, gy := w*dx, h*dy
	n := gx*gx + gy*gy
	if n == 0 {
		return
	}
	k := (dx*dx + dy*dy) / n
	return x0, y0, x0 + gx*k, y0 + gy*k
}

// conicStep is the widest turn, as a fraction of a full one, that the unit square's angles are taken to change evenly over.
const conicStep = 1.0 / 90

// unitConic is where conic gradient p over a w by h box starts, as a direction from its center, in the unit square, and its stops there.
func unitConic(p *driver.GradientPaint, w, h float64) (dx, dy float64, stops []driver.GradientStop) {
	w, h = max(w, 1), max(h, 1)
	start := float64(p.Angle) / 360
	// unit is the turn from the start in the unit square of turn t, from 0 to 1, in the box.
	angle := func(t float64) float64 {
		s, c := math.Sincos(2 * math.Pi * t)
		return math.Atan2(s/w, c/h) / (2 * math.Pi)
	}
	from := angle(start)
	unit := func(t float64) float64 {
		if t <= 0 || t >= 1 {
			return min(max(t, 0), 1)
		}
		u := angle(start+t) - from
		return u - math.Floor(u)
	}
	s, c := math.Sincos(2 * math.Pi * from)
	dx, dy = s/2, -c/2
	if w == h {
		return dx, dy, p.Stops
	}
	for i, to := range p.Stops {
		if i > 0 {
			at := p.Stops[i-1]
			span := float64(to.Offset - at.Offset)
			if at.Color != to.Color {
				n := math.Ceil(span / conicStep)
				for j := 1.0; j < n; j++ {
					stops = append(stops, driver.GradientStop{Color: mixChannels(at.Color, to.Color, j/n), Offset: float32(unit(float64(at.Offset) + span*j/n))})
				}
			}
		}
		stops = append(stops, driver.GradientStop{Color: to.Color, Offset: float32(unit(float64(to.Offset)))})
	}
	return dx, dy, stops
}

// mixChannels is a color t of the way from a to b, channel by channel, as platforms blend a gradient's stops.
func mixChannels(a, b driver.Color, t float64) driver.Color {
	var c driver.Color
	for shift := 0; shift < 32; shift += 8 {
		x, y := float64(a>>shift&0xff), float64(b>>shift&0xff)
		c |= driver.Color(math.Round(x+(y-x)*t)) << shift
	}
	return c
}
