//go:build ios

package ios

import "testing"

func TestTouchForceBecomesPressure(t *testing.T) {
	for _, c := range []struct {
		force, max float64
		down       bool
		want       float32
	}{
		{0, 0, true, 0.5},      // a screen without force
		{0, 0, false, 0},       // lifted
		{1.2, 4.8, true, 0.25}, // a Pencil
		{6, 4.8, true, 1},      // clamped
		{2.4, 4.8, false, 0},   // lifted Pencil
	} {
		if got := touchPressure(c.force, c.max, c.down); got != c.want {
			t.Errorf("touchPressure(%v, %v, %v) = %v, want %v", c.force, c.max, c.down, got, c.want)
		}
	}
}
