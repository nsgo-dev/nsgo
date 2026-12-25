package driver

import "testing"

func TestWheelActivationAndTakesWheel(t *testing.T) {
	if !(WheelActivation{}).IsZero() {
		t.Fatal("zero WheelActivation should report IsZero() == true")
	}
	if (WheelActivation{MinHorizontalRatio: -1}).IsZero() == false {
		t.Fatal("negative MinHorizontalRatio with WheelAny should report IsZero() == true")
	}
	if (WheelActivation{Source: WheelNotches}).IsZero() {
		t.Fatal("WheelNotches should report IsZero() == false")
	}
	if (WheelActivation{Source: WheelTouchpad}).IsZero() {
		t.Fatal("WheelTouchpad should report IsZero() == false")
	}
	if (WheelActivation{MinHorizontalRatio: 1.5}).IsZero() {
		t.Fatal("positive MinHorizontalRatio should report IsZero() == false")
	}

	wheelMask := EventMask(1 << EventWheel)
	if !TakesWheel(wheelMask, nil, false) || !TakesWheel(wheelMask, nil, true) {
		t.Fatal("TakesWheel with nil ViewProps should accept both notches and touchpad")
	}
	if TakesWheel(0, &ViewProps{}, false) || TakesWheel(0, &ViewProps{}, true) {
		t.Fatal("TakesWheel without EventWheel should return false")
	}

	notchesProps := &ViewProps{WheelActivation: WheelActivation{Source: WheelNotches}}
	if !TakesWheel(wheelMask, notchesProps, false) || TakesWheel(wheelMask, notchesProps, true) {
		t.Fatal("WheelNotches should accept precise=false and reject precise=true")
	}

	touchpadProps := &ViewProps{WheelActivation: WheelActivation{Source: WheelTouchpad}}
	if TakesWheel(wheelMask, touchpadProps, false) || !TakesWheel(wheelMask, touchpadProps, true) {
		t.Fatal("WheelTouchpad should reject precise=false and accept precise=true")
	}

	cases := []struct {
		name     string
		act      WheelActivation
		touchpad bool
		dx, dy   float64
		want     bool
	}{
		{"zero_notch_vertical", WheelActivation{}, false, 0, -100, true},
		{"zero_touchpad_zero", WheelActivation{}, true, 0, 0, true},
		{"notches_accepts_notch", WheelActivation{Source: WheelNotches}, false, 0, 99, true},
		{"notches_rejects_touchpad", WheelActivation{Source: WheelNotches}, true, 20, 0, false},
		{"touchpad_accepts_touchpad", WheelActivation{Source: WheelTouchpad}, true, 0, 12, true},
		{"touchpad_rejects_notch", WheelActivation{Source: WheelTouchpad}, false, 100, 0, false},
		{"ratio_zero_delta_rejects", WheelActivation{MinHorizontalRatio: 2.5}, true, 0, 0, false},
		{"ratio_pure_vertical_rejects", WheelActivation{MinHorizontalRatio: 2.5}, true, 0, 10, false},
		{"ratio_steep_diagonal_rejects", WheelActivation{MinHorizontalRatio: 2.5}, true, 9.9, 4, false},
		{"ratio_exact_boundary_accepts", WheelActivation{MinHorizontalRatio: 2.5}, true, 10, 4, true},
		{"ratio_negative_shallow_accepts", WheelActivation{Source: WheelTouchpad, MinHorizontalRatio: 2.5}, true, -15, -2, true},
		{"ratio_notch_wrong_source_rejects", WheelActivation{Source: WheelTouchpad, MinHorizontalRatio: 2.5}, false, -30, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.act.Matches(tc.touchpad, tc.dx, tc.dy); got != tc.want {
				t.Fatalf("%+v.Matches(%v, %v, %v) = %v, want %v", tc.act, tc.touchpad, tc.dx, tc.dy, got, tc.want)
			}
		})
	}
}
