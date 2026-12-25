package driver

import "testing"

func TestStickyShiftAtBothEnds(t *testing.T) {
	for _, c := range []struct {
		name            string
		cell            StickyCell
		offsets, shifts []Points
	}{
		{"start", StickyCell{Start: 100, End: 300}, []Points{0, 100, 150, 400}, []Points{0, 0, 50, 200}},
		{"end", StickyCell{Start: 840, End: -160}, []Points{-500, 0, 500, 840, 1000}, []Points{-1000, -840, -340, 0, 0}},
		{"short", StickyCell{Start: -70, End: -170}, []Points{0, 100}, []Points{0, 0}},
		{"no travel", StickyCell{Start: 100, End: 100}, []Points{0, 100, 200}, []Points{0, 0, 0}},
		{"pinned", StickyCell{Pinned: true}, []Points{-60, -10, 0, 150, 5000}, []Points{-60, -10, 0, 150, 5000}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for i, offset := range c.offsets {
				if got := c.cell.StickyShift(offset); got != c.shifts[i] {
					t.Errorf("offset %v: shift %v, want %v", offset, got, c.shifts[i])
				}
			}
		})
	}
}

func TestStickyCellPinnedShifts2D(t *testing.T) {
	pinned := StickyCell{Cell: 4, Pinned: true}
	origin := Point{X: -24, Y: -60}
	if got := pinned.Shift(origin, false, 0); got != origin {
		t.Fatalf("vertical pinned shift = %v, want %v", got, origin)
	}
	if got := pinned.Shift(origin, true, 0); got != origin {
		t.Fatalf("horizontal pinned shift = %v, want %v", got, origin)
	}
	sticky := StickyCell{Cell: 6, Start: 100, End: 300}
	if got := sticky.Shift(Point{X: -24, Y: 180}, false, 0); got != (Point{Y: 80}) {
		t.Fatalf("ordinary vertical sticky shift = %v, want (0, 80)", got)
	}
}
