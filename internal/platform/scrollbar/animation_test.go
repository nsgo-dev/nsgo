package scrollbar

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAnAnimatedScrollEasesOut(t *testing.T) {
	start := time.Unix(0, 0)
	for _, d := range []time.Duration{0, KeyAnimation} {
		a := OffsetAnimation{From: driver.Point{Y: 100}, To: driver.Point{Y: 1100}, Start: start, Duration: d}
		over := d
		if d == 0 {
			over = Animation
		}
		if at, done := a.At(start.Add(over / 2)); done || at.Y <= 800 || at.Y >= 1100 {
			t.Errorf("halfway through %v: %v, done %v, want most of the way", over, at, done)
		}
		if at, done := a.At(start.Add(over)); !done || at != a.To {
			t.Errorf("after %v: %v, done %v, want the end", over, at, done)
		}
	}
}

func TestWheelTurnsStayOnTheirView(t *testing.T) {
	last := time.Unix(1, 0)
	for _, tc := range []struct {
		name  string
		after time.Duration
		under []int
		want  bool
	}{
		{"soon", 100 * time.Millisecond, []int{1, 2}, true},
		{"later", 300 * time.Millisecond, []int{1, 2}, false},
		{"gone from under the pointer", 100 * time.Millisecond, []int{1, 3}, false},
	} {
		if got := WheelLatched(2, last, tc.under, last.Add(tc.after)); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
