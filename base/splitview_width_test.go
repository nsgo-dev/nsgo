package base

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestSplitColumnWidthNormalizesItsBounds(t *testing.T) {
	inf, nan := core.Points(math.Inf(1)), core.Points(math.NaN())
	for _, c := range []struct {
		name          string
		w             SplitColumnWidth
		ideal, lo, hi core.Points
	}{
		{"unset", SplitColumnWidth{}, 200, PanelMinSize, 0},
		{"not positive or finite", SplitColumnWidth{Min: -10, Ideal: nan, Max: inf}, 200, PanelMinSize, 0},
		{"min above max", SplitColumnWidth{Min: 300, Ideal: 250, Max: 180}, 180, 180, 180},
		{"ideal below min", SplitColumnWidth{Min: 180, Ideal: 120, Max: 300}, 180, 180, 300},
		{"ideal above max", SplitColumnWidth{Min: 180, Ideal: 420, Max: 300}, 300, 180, 300},
		{"a narrow rail", SplitColumnWidth{Ideal: 72}, 72, 72, 0},
		{"every bound", SplitColumnWidth{Min: 64, Ideal: 80, Max: 160}, 80, 64, 160},
		{"min alone lifts the default", SplitColumnWidth{Min: 260}, 260, 260, 0},
		{"max alone caps it", SplitColumnWidth{Max: 160}, 160, PanelMinSize, 160},
	} {
		ideal, lo, hi := c.w.resolve(200)
		if ideal != c.ideal || lo != c.lo || hi != c.hi {
			t.Errorf("%s: %v, %v, %v, want %v, %v, %v", c.name, ideal, lo, hi, c.ideal, c.lo, c.hi)
		}
	}
}

func TestColumnVisibilityShowsTheFirstColumnAlone(t *testing.T) {
	for _, c := range []struct {
		v      ColumnVisibility
		triple bool
		want   int
	}{
		{AllColumns, true, splitSidebar}, {DoubleColumn, true, splitContent}, {DetailOnly, true, splitDetail},
		{AllColumns, false, splitSidebar}, {DoubleColumn, false, splitSidebar}, {DetailOnly, false, splitDetail},
	} {
		if got := c.v.compactColumn(c.triple); got != c.want {
			t.Errorf("%v with three columns %v: column %d, want %d", c.v, c.triple, got, c.want)
		}
	}
}
