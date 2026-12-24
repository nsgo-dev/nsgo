package driver

import (
	"math"
	"testing"
)

// A perspective moves by how strongly it bends the view, the reciprocal of its depth, as CSS and Core Animation move it: a depth near 0 on the way to or from none would throw the view out of shape.
func TestMixStylesMovesPerspective(t *testing.T) {
	at := func(from, to Points, p float64) float64 {
		a, b := DefaultViewStyle, DefaultViewStyle
		a.Transform.Perspective, b.Transform.Perspective = from, to
		return float64(MixStyles(a, b, p, TransitionTransform).Transform.Perspective)
	}
	for _, c := range []struct {
		from, to Points
		at, want float64
	}{
		{0, 400, 0, 0}, {0, 400, 0.01, 40000}, {0, 400, 0.5, 800}, {0, 400, 1, 400},
		{400, 0, 0, 400}, {400, 0, 0.5, 800}, {400, 0, 0.99, 40000}, {400, 0, 1, 0},
		{200, 400, 0.5, 800.0 / 3}, {300, 300, 0.3, 300}, {0, 0, 0.5, 0},
		// An overshooting curve bends a little further, and past none not at all.
		{400, 200, 1.1, 1 / (1.1/200 - 0.1/400)}, {400, 0, 1.1, 0}, {0, 400, -0.1, 0},
	} {
		if got := at(c.from, c.to, c.at); math.Abs(got-c.want) > c.want/1e4 {
			t.Errorf("%v of the way from %v to %v the depth is %v, want %v", c.at, c.from, c.to, got, c.want)
		}
	}

	// A plane turned towards the eye never bends more than at either end.
	a, b := DefaultViewStyle, DefaultViewStyle
	a.Transform.RotateY, b.Transform = 60, Transform{RotateY: 60, Perspective: 400}
	bend := func(s ViewStyle) float64 { return math.Abs(s.Transform.Matrix(Point{X: 50, Y: 50})[3]) }
	for p := 0.0; p <= 1; p += 0.05 {
		if got, most := bend(MixStyles(a, b, p, TransitionTransform)), bend(b); got > most*1.0001 {
			t.Errorf("%.2f of the way the view bends by %v, more than %v at the end", p, got, most)
		}
	}
}
