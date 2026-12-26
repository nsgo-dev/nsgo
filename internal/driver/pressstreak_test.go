package driver

import (
	"testing"
	"time"
)

func TestPressStreak(t *testing.T) {
	const ms = time.Millisecond
	start := time.Unix(100, 0)
	type press struct {
		at      Point
		after   time.Duration // since the first press
		pointer PointerKind
	}
	first := Point{X: 50, Y: 50}
	for _, c := range []struct {
		name     string
		interval time.Duration
		opened   time.Duration
		first    PointerKind
		presses  []press
		want     []bool
	}{
		{name: "second click", opened: 20 * ms, presses: []press{{at: first, after: 200 * ms}}, want: []bool{true}},
		{name: "third click", opened: 20 * ms, presses: []press{{at: first, after: 400 * ms}, {at: first, after: 800 * ms}}, want: []bool{true, true}},
		{name: "counted from a slow opening", opened: 450 * ms, presses: []press{{at: first, after: 900 * ms}}, want: []bool{true}},
		{name: "later press", opened: 20 * ms, presses: []press{{at: first, after: 600 * ms}}, want: []bool{false}},
		{name: "press elsewhere", opened: 20 * ms, presses: []press{{at: Point{X: 60, Y: 50}, after: 100 * ms}}, want: []bool{false}},
		{name: "back from elsewhere", opened: 20 * ms, presses: []press{{at: Point{X: 60, Y: 50}, after: 100 * ms}, {at: first, after: 200 * ms}}, want: []bool{false, false}},
		{name: "second tap", opened: 20 * ms, first: PointerTouch, presses: []press{{at: Point{X: 80, Y: 50}, after: 100 * ms, pointer: PointerTouch}}, want: []bool{true}},
		{name: "opened by no press", opened: 700 * ms, presses: []press{{at: first, after: 750 * ms}}, want: []bool{false}},
		{name: "platform's interval", interval: 900 * ms, opened: 20 * ms, presses: []press{{at: first, after: 800 * ms}}, want: []bool{true}},
	} {
		var s PressStreak
		s.Press(first, c.first, start, c.interval)
		mark := s.Open(start.Add(c.opened), c.interval)
		for i, p := range c.presses {
			s.Press(p.at, p.pointer, start.Add(p.after), c.interval)
			if got := s.Carried(mark); got != c.want[i] {
				t.Errorf("%s: press %d carried = %v, want %v", c.name, i+2, got, c.want[i])
			}
		}
	}
	var s PressStreak
	mark := s.Open(start, 0)
	s.Press(first, 0, start, 0)
	if s.Carried(mark) {
		t.Error("the first press after an opening goes on a streak")
	}
}
