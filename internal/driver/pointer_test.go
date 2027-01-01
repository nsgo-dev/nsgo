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

func TestSensedPressureDefaultsWhatIsNotSensed(t *testing.T) {
	for _, c := range []struct {
		in   float64
		down bool
		want float32
	}{
		{0.25, true, 0.25}, {1.7, true, 1}, {0, true, 0.5}, {-1, true, 0.5},
		{math.NaN(), true, 0.5}, {0.25, false, 0},
	} {
		if got := SensedPressure(c.in, c.down); got != c.want {
			t.Errorf("SensedPressure(%v, %v) = %v, want %v", c.in, c.down, got, c.want)
		}
	}
}

func TestUnprojectFindsTheDrawnPlane(t *testing.T) {
	for _, tr := range []Transform{
		{TranslateY: -100}, {ScaleX: -2, ScaleY: .5, Rotate: 37},
		{RotateX: 30, RotateY: -25, Perspective: 300}, {SkewX: 28},
	} {
		m := tr.Matrix(Point{X: 40, Y: 30})
		x, y := m.Apply(13, 29)
		p, ok := m.Unproject(Point{X: Points(x), Y: Points(y)})
		if !ok || math.Abs(float64(p.X)-13) > .001 || math.Abs(float64(p.Y)-29) > .001 {
			t.Errorf("%+v: unproject = %+v, %v", tr, p, ok)
		}
	}
	for _, m := range []Matrix3D{{}, {1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
		Transform{RotateY: 90}.Matrix(Point{}), Translate3D(math.Inf(1), 0, 0)} {
		if p, ok := m.Unproject(Point{X: 1, Y: 2}); ok {
			t.Errorf("collapsed or non-finite plane %v hit at %+v", m, p)
		}
	}
}

func TestReachTransformedChildrenOutsideTheLayoutBounds(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        PointerEvents
		transformed bool
		area        Bounds
		want        bool
	}{
		{"auto", PointerEventsAuto, true, Bounds{}, true},
		{"box-none", PointerEventsBoxNone, true, Bounds{}, true},
		{"box-only", PointerEventsBoxOnly, true, Bounds{}, false},
		{"none", PointerEventsNone, true, Bounds{}, false},
		// Untransformed children are pruned by their layout area.
		{"untransformed", PointerEventsAuto, false, Bounds{}, false},
		{"untransformed-area", PointerEventsAuto, false, Bounds{Origin: Point{Y: -100}, Size: Size{Width: 40, Height: 140}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			self, children, _ := ReachView(Size{Width: 40, Height: 40}, &ViewProps{PointerEvents: tc.mode}, tc.area, tc.transformed, nil, Point{X: 10, Y: -90})
			if self || children != tc.want {
				t.Fatalf("reach outside bounds = (%v, %v), want (false, %v)", self, children, tc.want)
			}
		})
	}
}
