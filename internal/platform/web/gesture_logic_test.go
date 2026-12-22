package web

import "testing"

func TestScrollTakes(t *testing.T) {
	horizMid := scrollBounds{enabled: true, horizontal: true, scrollLeft: 40, maxX: 200}
	horizLeft := scrollBounds{enabled: true, horizontal: true, scrollLeft: 0, maxX: 200}
	horizRight := scrollBounds{enabled: true, horizontal: true, scrollLeft: 200, maxX: 200}
	vertMid := scrollBounds{enabled: true, scrollTop: 50, maxY: 300}
	vertTop := scrollBounds{enabled: true, scrollTop: 0, maxY: 300}
	disabled := scrollBounds{enabled: false, horizontal: true, scrollLeft: 40, maxX: 200}
	zoomed := scrollBounds{enabled: true, zooms: true, scrollLeft: 30, scrollTop: 0, maxX: 100, maxY: 100}

	for _, tc := range []struct {
		name    string
		scrolls []scrollBounds
		dx, dy  float64
		want    bool
	}{
		{"empty", nil, 20, 0, false},
		{"horizontal scrolls right toward start", []scrollBounds{horizMid}, 20, 2, true},
		{"horizontal scrolls left toward end", []scrollBounds{horizMid}, -20, 2, true},
		{"horizontal at left edge yields right swipe to drawer", []scrollBounds{horizLeft}, 20, 2, false},
		{"horizontal at left edge takes left swipe", []scrollBounds{horizLeft}, -20, 2, true},
		{"horizontal at right edge yields left swipe", []scrollBounds{horizRight}, -20, 2, false},
		{"horizontal yields vertical drag", []scrollBounds{horizMid}, 2, 20, false},
		{"vertical scrolls down toward top", []scrollBounds{vertMid}, 2, 20, true},
		{"vertical at top edge yields pull-down to sheet", []scrollBounds{vertTop}, 2, 20, false},
		{"vertical at top edge takes upward scroll", []scrollBounds{vertTop}, 2, -20, true},
		{"disabled scroll yields", []scrollBounds{disabled}, 20, 0, false},
		{"zoomed takes horizontal when x dominates", []scrollBounds{zoomed}, 20, 5, true},
		{"zoomed takes vertical when y dominates", []scrollBounds{zoomed}, 5, -20, true},
		{"zoomed at top yields pull-down", []scrollBounds{zoomed}, 5, 20, false},
		{"outer inner scroll takes if innermost at edge", []scrollBounds{horizLeft, horizMid}, 20, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := scrollTakes(tc.scrolls, tc.dx, tc.dy); got != tc.want {
				t.Errorf("scrollTakes(%+v, %v, %v) = %v, want %v", tc.scrolls, tc.dx, tc.dy, got, tc.want)
			}
		})
	}
}
