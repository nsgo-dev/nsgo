package testhost

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTouchScrollDragsPastTheSlop(t *testing.T) {
	at := driver.Point{X: 100, Y: 200}
	if path := TouchScroll(at, driver.Point{}); path != nil {
		t.Errorf("nothing to scroll, yet the finger goes along %v", path)
	}
	for _, tc := range []struct{ delta, to driver.Point }{
		{driver.Point{Y: 3}, driver.Point{X: 100, Y: 188}},
		{driver.Point{Y: -0.5}, driver.Point{X: 100, Y: 212}},
		{driver.Point{X: 3, Y: 4}, driver.Point{X: 92.8, Y: 190.4}},
		{driver.Point{X: -12}, driver.Point{X: 112, Y: 200}},
		{driver.Point{Y: 80}, driver.Point{X: 100, Y: 120}},
	} {
		path := TouchScroll(at, tc.delta)
		if len(path) != 2 || path[0] != at || math.Abs(float64(path[1].X-tc.to.X)) > 0.01 || math.Abs(float64(path[1].Y-tc.to.Y)) > 0.01 {
			t.Errorf("scroll by %v goes along %v, want to %v", tc.delta, path, tc.to)
		}
	}
}
