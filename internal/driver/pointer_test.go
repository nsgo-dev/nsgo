package driver

import (
	"math"
	"testing"
)

func TestPenAnglesBecomeTheDOMsTilt(t *testing.T) {
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }
	for _, c := range []struct {
		name              string
		altitude, azimuth float64
		x, y              float32
	}{
		{"upright", math.Pi / 2, 1, 0, 0},
		{"leaning right", math.Pi / 4, 0, 45, 0},
		{"leaning down", math.Pi / 4, math.Pi / 2, 0, 45},
		{"leaning left", math.Pi / 3, math.Pi, -30, 0},
		{"leaning up and right", math.Pi / 4, -math.Pi / 4, 35.26, -35.26},
		{"flat, right", 0, 0, 90, 0},
		{"flat, up", 0, -math.Pi / 2, 0, -90},
	} {
		x, y := TiltFromAngles(c.altitude, c.azimuth)
		if !near(x, c.x) || !near(y, c.y) {
			t.Errorf("%s: tilt (%v, %v), want (%v, %v)", c.name, x, y, c.x, c.y)
		}
	}
}

func TestTouchesStayComparableWithTheirSamples(t *testing.T) {
	a := Touch{ID: 1}
	if a.Coalesced() != nil || a != (Touch{ID: 1}) {
		t.Fatal("a touch without samples is not the plain touch")
	}
	a.SetCoalesced([]PointerSample{{Pressure: 0.5}})
	if got := a.Coalesced(); len(got) != 1 || got[0].Pressure != 0.5 {
		t.Fatalf("coalesced = %+v", got)
	}
	if a.SetCoalesced(nil); a.Coalesced() != nil || a != (Touch{ID: 1}) {
		t.Fatal("clearing the samples left them")
	}
	if DefaultPressure(true) != 0.5 || DefaultPressure(false) != 0 {
		t.Fatal("the DOM's default pressure is 0.5 down and 0 up")
	}
}
