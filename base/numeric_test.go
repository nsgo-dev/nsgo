package base

import (
	"math"
	"testing"
)

func TestNumberRange(t *testing.T) {
	linear := func(lo, hi, step float64) numberRange { return newNumberRange(lo, hi, step, linearScale) }
	for _, c := range []struct {
		got, want float64
	}{
		{linear(0, 100, 1).snap(49.5), 50},
		{linear(1, 9, 2).snap(2.2), 3},
		{linear(0, 1, 0.1).snap(0.1 + 0.2), 0.3},
		{linear(0, 10, 3).snap(9.6), 10},
		{linear(-5, 5, 1).snap(math.NaN()), -5},
		{linear(0, 2.4, 1).snap(linear(0, 2.4, 1).valueAt(1)), 2.4},
		{linear(0, 2.4, 1).snap(2.2), 2.4},
		{linear(0, 2.4, 1).snap(2.19), 2},
		{linear(0, 2.4, 1).stepBy(2, 1), 2.4},
		{linear(0, 2.4, 1).stepBy(2.4, -1), 2},
		{linear(0, 2.4, 1).stepBy(2.4, -2), 1},
		{linear(0.5, 2.25, 1).snap(linear(0.5, 2.25, 1).valueAt(1)), 2.25},
		{linear(0.5, 2.25, 1).stepBy(1.5, 1), 2.25},
		{linear(0.5, 2.25, 1).stepBy(2.25, -1), 1.5},
		{linear(0, 1.7, 0.1).snap(1.7), 1.7},
		{linear(0, 1.7, 0.1).stepBy(1.7, -1), 1.6},
		{linear(0, 10, 3).stepBy(9, 1), 10},
		{linear(0, 10, 3).stepBy(10, -1), 9},
		{linear(0, 100, 5).stepBy(42, 1), 45},
		{linear(0, 100, 5).stepBy(42, -1), 40},
		{linear(0, 100, 1).page(40, 1), 50},
		{linear(0, 10, 5).page(0, 1), 5},
		{newNumberRange(1, 1000, 1, logScale).page(10, 1), 20},
		{newNumberRange(0, 100, 1, logScale).fraction(50), 0.5},
	} {
		if c.got != c.want {
			t.Errorf("got %v, want %v", c.got, c.want)
		}
	}
	for _, c := range []struct {
		got, want string
	}{
		{linear(0, 10, 0.5).format(2.5), "2.5"},
		{linear(-1, 1, 1).format(math.Copysign(0, -1)), "0"},
		{linear(0, 2.4, 1).format(2.4), "2.4"},
		{linear(0, 2.4, 1).format(2), "2"},
		{linear(0, 2.4, 1).format(0), "0"},
		{linear(0, 2.4, 1).format(1.5), "1.5"},
		{linear(0.5, 2.25, 1).format(2.25), "2.25"},
		{linear(0, 1, 0.1).format(0.1 + 0.2), "0.3"},
		{linear(0, 1, 0).format(0.25), "0.25"},
		{linear(0, 1, 0).format(math.Copysign(0, -1)), "0"},
		{linear(0, 1, 0).format(1), "1"},
	} {
		if c.got != c.want {
			t.Errorf("format = %q, want %q", c.got, c.want)
		}
	}
}

func TestNumberText(t *testing.T) {
	for _, ok := range []string{"", "-", "+", ".", "-.", "1.", ".5", "+1234567.89", "007"} {
		if !isNumberText(ok) {
			t.Errorf("%q is on the way to a number", ok)
		}
	}
	for _, bad := range []string{"+-", "+-1", "12-3", "1.2.3", "1e5", "abc", "1,5"} {
		if isNumberText(bad) {
			t.Errorf("%q is no number", bad)
		}
	}
	if v, ok := parseNumber("1."); !ok || v != 1 {
		t.Errorf("1. reads as %v %v", v, ok)
	}
	if _, ok := parseNumber("-"); ok {
		t.Error("- reads as a number")
	}
	if got := normalizeNumberText("－1，5"); got != "-1.5" {
		t.Errorf("normalized %q", got)
	}
	if got := normalizeNumberText("1,234.5"); got != "1,234.5" {
		t.Errorf("normalized %q", got)
	}
	ten, hundred := 10.0, 100.0
	for _, c := range []struct {
		text   string
		up     bool
		step   float64
		lo, hi *float64
		want   string
		ok     bool
	}{
		{"", true, 1, nil, nil, "1", true},
		{"0.1", true, 0.2, nil, nil, "0.3", true},
		{"", false, 1, &ten, nil, "10", true},
		{"99.5", true, 1, nil, &hundred, "100.0", true},
		{"10", false, 1, &ten, nil, "", false},
		{"-0.5", true, 0.5, nil, nil, "0.0", true},
	} {
		if got, ok := stepText(c.text, c.up, c.step, c.lo, c.hi); got != c.want || ok != c.ok {
			t.Errorf("step of %q = %q %v, want %q %v", c.text, got, ok, c.want, c.ok)
		}
	}
}

func TestNumberCtlFitFractionalMin(t *testing.T) {
	for _, tc := range []struct {
		name     string
		min, max float64
		step     float64
		in, want float64
	}{
		{"positive_on_grid", 0.25, 5.25, 1, 1.25, 1.25},
		{"positive_snap_down", 0.25, 5.25, 1, 1.6, 1.25},
		{"positive_snap_up", 0.25, 5.25, 1, 1.8, 2.25},
		{"positive_clamp_min", 0.25, 5.25, 1, -1, 0.25},
		{"positive_clamp_max", 0.25, 5.25, 1, 10, 5.25},
		{"negative_on_grid", -2.25, 2.25, 1, -1.25, -1.25},
		{"negative_cross_zero", -2.25, 2.25, 1, 0.75, 0.75},
		{"negative_snap_up", -2.25, 2.25, 1, -0.6, -0.25},
		{"negative_snap_down", -2.25, 2.25, 1, -0.8, -1.25},
		{"finer_min_than_step", 0.005, 10, 0.1, 1.105, 1.105},
		{"finer_min_snap", 0.005, 10, 0.1, 1.16, 1.205},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lo, hi := tc.min, tc.max
			step := tc.step
			implicit := numberCtl{n: NumberInput{
				Snap: true,
				Min:  func() *float64 { return &lo },
				Max:  func() *float64 { return &hi },
				Step: func() float64 { return step },
			}}
			explicit := implicit
			explicit.n.Precision = step
			gotImplicit := implicit.fit(tc.in)
			gotExplicit := explicit.fit(tc.in)
			if gotImplicit != tc.want {
				t.Fatalf("fit(%v) with Precision=0 = %v, want %v", tc.in, gotImplicit, tc.want)
			}
			if gotExplicit != tc.want {
				t.Fatalf("fit(%v) with Precision=%v = %v, want %v", tc.in, step, gotExplicit, tc.want)
			}
			if gotImplicit != gotExplicit {
				t.Fatalf("Precision=0 (%v) != Precision=%v (%v)", gotImplicit, step, gotExplicit)
			}
		})
	}

	lo, hi := 0.25, 5.25
	noSnap := numberCtl{n: NumberInput{
		Snap: false,
		Min:  func() *float64 { return &lo },
		Max:  func() *float64 { return &hi },
		Step: func() float64 { return 1 },
	}}
	if got := noSnap.fit(1.375); got != 1.375 {
		t.Fatalf("NoSnap fit(1.375) = %v, want 1.375", got)
	}
	if got := noSnap.fit(0.1); got != 0.25 {
		t.Fatalf("NoSnap fit(0.1) = %v, want 0.25", got)
	}
}
