package nsgotest

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// splitSurface is a phone's surface, whose collapsed split covers covered. Back is the engine's, unless the app has no use for it, and BackColumn uncovers the first column.
type splitSurface struct {
	recordingSurface
	a              *App
	first, last    driver.NodeID
	covered        []driver.NodeID
	takes          bool
	backs, columns int
}

func (s *splitSurface) CoveredColumns() []driver.NodeID { return s.covered }

func (s *splitSurface) Back() error {
	s.backs++
	if !s.takes {
		s.a.BackUnhandled++
	}
	return nil
}

func (s *splitSurface) BackColumn() bool {
	if s.covered[0] != s.first {
		return false
	}
	s.columns++
	s.covered = []driver.NodeID{s.last}
	return true
}

// UIKit shows one column of a collapsed split, whose others the app leaves mounted at the same place, so a target's steps must leave those out, and Back must go back to the column before (#6129).
func TestTargetLeavesOutTheColumnsACollapsedSplitCovers(t *testing.T) {
	column := func(id string) core.Node {
		return core.View{TestID: id, Style: core.Style{Position: core.Absolute, Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{TestID: id + "-row", Style: core.Style{Height: core.Pt(60)}, OnPress: func(core.PressEvent) {}},
		}}
	}
	a := Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "split", Style: core.Style{FlexGrow: 1}, Children: []core.Node{column("sidebar"), column("detail")}}
	}, Size(400, 800))
	surface := &splitSurface{a: a, first: a.Find("id:sidebar").ID, last: a.Find("id:detail").ID}
	surface.covered = []driver.NodeID{surface.first}
	a.target = &target{a: a, surface: surface}
	defer func() { a.target = nil }()
	a.Settle()

	shows := func(shown, covered string) {
		t.Helper()
		if !a.Exists("id:"+shown+"-row") || a.Exists("id:"+covered+"-row") || a.Exists("id:"+covered) {
			t.Errorf("the %s or not only it shows:\n%s", shown, a.Dump())
		}
		if v := a.pressableAt(driver.Point{X: 200, Y: 30}); v != a.Find("id:"+shown+"-row") {
			t.Errorf("the point in the row finds %v, want the %s's", v, shown)
		}
		for _, n := range a.LayoutTree().Children[0].Children {
			if id := n.View.Props.TestID; n.Hidden != (id == covered) {
				t.Errorf("LayoutTree has the %s hidden = %v", id, n.Hidden)
			}
		}
		if a.FindMounted("id:"+covered+"-row") == nil {
			t.Errorf("the %s is not mounted", covered)
		}
		msg := fails(t, func(tb testing.TB) {
			a.t = tb
			defer func() { a.t = t }()
			a.Press("id:" + covered + "-row")
		})
		if !strings.Contains(msg, covered+"-row") {
			t.Errorf("a press on the covered %s failed with %q", covered, msg)
		}
	}
	shows("detail", "sidebar")

	surface.takes = true
	a.Back()
	shows("detail", "sidebar")
	surface.takes = false
	a.Back()
	shows("sidebar", "detail")
	if a.BackUnhandled != 0 {
		t.Errorf("BackUnhandled = %d after going back a column, want 0", a.BackUnhandled)
	}
	a.Back()
	shows("sidebar", "detail")
	if surface.backs != 3 || surface.columns != 1 || a.BackUnhandled != 1 {
		t.Errorf("3 backs were %d on the surface, %d of them a column's, %d unhandled; want 3, 1 and 1", surface.backs, surface.columns, a.BackUnhandled)
	}
	if len(surface.presses) != 0 {
		t.Errorf("steps on covered views pressed %v", surface.presses)
	}
	a.Press("id:sidebar-row")
	if want := []driver.Point{{X: 200, Y: 30}}; !slices.Equal(surface.presses, want) {
		t.Errorf("presses landed at %v, want %v", surface.presses, want)
	}

	// An expanded split covers none.
	surface.covered = nil
	a.Settle()
	if !a.Exists("id:sidebar-row") || !a.Exists("id:detail-row") {
		t.Errorf("a column does not show with none covered:\n%s", a.Dump())
	}
}
