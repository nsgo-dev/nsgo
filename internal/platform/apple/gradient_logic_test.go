package apple

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestUnitLineKeepsTheAngle holds the color the unit square's line gives each point to its place along the line in the box.
func TestUnitLineKeepsTheAngle(t *testing.T) {
	const w, h = 90.0, 60.0
	for _, angle := range []float32{0, 45, 90, 135, 200} {
		g := driver.Gradient{Angle: angle, Stops: []driver.ColorStop{{Color: 0xff}, {Color: 0xff0000ff}}}
		p, _ := g.Paint(driver.Size{Width: w, Height: h})
		x0, y0, x1, y1 := unitLine(&p, w, h)
		along := func(x, y, x0, y0, x1, y1 float64) float64 {
			dx, dy := x1-x0, y1-y0
			return ((x-x0)*dx + (y-y0)*dy) / (dx*dx + dy*dy)
		}
		for _, at := range [][2]float64{{0, 0}, {1, 0}, {.3, .8}, {.5, .5}} {
			got := along(at[0], at[1], x0, y0, x1, y1)
			want := along(at[0]*w, at[1]*h, float64(p.X0)*w, float64(p.Y0)*h, float64(p.X1)*w, float64(p.Y1)*h)
			if math.Abs(got-want) > 1e-5 {
				t.Errorf("%v degrees at %v: %v along the line, want %v", angle, at, got, want)
			}
		}
	}
}

// TestUnitConicKeepsAngles holds the color the unit square's stops give each direction to the one asked for in the box.
func TestUnitConicKeepsAngles(t *testing.T) {
	const w, h = 200.0, 50.0
	p := driver.GradientPaint{Kind: driver.GradientConic, CX: .5, CY: .5, Angle: 30, Stops: []driver.GradientStop{
		{Color: 0x000000ff}, {Color: 0xff0000ff, Offset: .5}, {Color: 0x0000ffff, Offset: .5}, {Color: 0x0000ffff, Offset: 1}}}
	dx, dy, stops := unitConic(&p, w, h)
	start := math.Atan2(dx, -dy)
	for turn := .01; turn < 1; turn += .03 {
		s, c := math.Sincos((float64(p.Angle)/360 + turn) * 2 * math.Pi)
		u := (math.Atan2(s/w, c/h) - start) / (2 * math.Pi)
		u -= math.Floor(u)
		var got float64
		for i := 1; i < len(stops); i++ {
			a, b := stops[i-1], stops[i]
			if u >= float64(a.Offset) && u <= float64(b.Offset) && b.Offset > a.Offset {
				got = float64(mixChannels(a.Color, b.Color, (u-float64(a.Offset))/float64(b.Offset-a.Offset)) >> 24)
			}
		}
		want := 255 * turn / .5
		if turn > .5 {
			want = 0
		}
		if math.Abs(got-want) > 3 {
			t.Errorf("red %.2f of the way around is %v, want %v", turn, got, want)
		}
	}
	for i := 1; i < len(stops); i++ {
		if stops[i].Offset < stops[i-1].Offset {
			t.Errorf("stop %d at %v comes after one at %v", i, stops[i].Offset, stops[i-1].Offset)
		}
	}
}
