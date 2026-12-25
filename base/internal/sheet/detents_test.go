package sheet

import "testing"

func TestSettle(t *testing.T) {
	// The largest detent at 0 and a smaller 400 below it, on an 800-point
	// panel.
	offsets := []float64{0, 400}
	for _, c := range []struct {
		name         string
		at, velocity float64
		canClose     bool
		want         int
		wantStay     bool
	}{
		{"a slow release nearer the top", 150, 0, false, 0, true},
		{"a slow release nearer the smaller", 260, 100, false, 1, true},
		{"a flick up goes on to the larger", 380, -600, false, 0, true},
		{"a flick down goes on to the smaller", 40, 600, false, 1, true},
		{"a flick past the last stays at it", 500, 600, false, 1, true},
		{"a flick above the first stays at it", -20, -600, false, 0, true},
		{"far below the smallest closes", 540, 0, true, 0, false},
		{"fast below the smallest closes", 420, 900, true, 0, false},
		{"just below the smallest stays", 420, 0, true, 1, true},
		{"far below it stays when it may not close", 540, 0, false, 1, true},
		{"a fast drag from the largest goes to the smaller first", 200, 1500, true, 1, true},
	} {
		got, stay := settle(offsets, 800, c.at, c.velocity, c.canClose)
		if stay != c.wantStay || stay && got != c.want {
			t.Errorf("%s: settle = %d, %v; want %d, %v", c.name, got, stay, c.want, c.wantStay)
		}
	}
}
