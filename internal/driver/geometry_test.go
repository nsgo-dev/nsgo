package driver

import (
	"math"
	"testing"
)

func TestPlaceWindow(t *testing.T) {
	area := Bounds{Origin: Point{X: 0, Y: 25}, Size: Size{Width: 400, Height: 300}}
	panel := Size{Width: 100, Height: 80}
	for _, c := range []struct {
		name   string
		anchor Bounds
		side   WindowPlacement
		align  WindowAlign
		want   Point
		took   WindowPlacement
	}{
		{"below by default", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceDefault, WindowAlignCenter, Point{X: 70, Y: 86}, WindowPlaceBottom},
		{"above", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignCenter, Point{X: 70, Y: 114}, WindowPlaceTop},
		{"left", Bounds{Origin: Point{X: 200, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 94, Y: 70}, WindowPlaceLeft},
		{"right", Bounds{Origin: Point{X: 100, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignCenter, Point{X: 108, Y: 70}, WindowPlaceRight},
		{"below start", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignStart, Point{X: 100, Y: 86}, WindowPlaceBottom},
		{"below end", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignEnd, Point{X: 40, Y: 86}, WindowPlaceBottom},
		{"above start", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignStart, Point{X: 100, Y: 114}, WindowPlaceTop},
		{"above end", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignEnd, Point{X: 40, Y: 114}, WindowPlaceTop},
		{"left start", Bounds{Origin: Point{X: 200, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignStart, Point{X: 94, Y: 100}, WindowPlaceLeft},
		{"left end", Bounds{Origin: Point{X: 200, Y: 140}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignEnd, Point{X: 94, Y: 80}, WindowPlaceLeft},
		{"right start", Bounds{Origin: Point{X: 100, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignStart, Point{X: 108, Y: 100}, WindowPlaceRight},
		{"right end", Bounds{Origin: Point{X: 100, Y: 140}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignEnd, Point{X: 108, Y: 80}, WindowPlaceRight},
		{"a point", Bounds{Origin: Point{X: 200, Y: 100}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 150, Y: 106}, WindowPlaceBottom},
		{"flipped above at the bottom", Bounds{Origin: Point{X: 100, Y: 285}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 70, Y: 199}, WindowPlaceTop},
		{"flipped above keeps end align", Bounds{Origin: Point{X: 100, Y: 285}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignEnd, Point{X: 40, Y: 199}, WindowPlaceTop},
		{"flipped below at the top", Bounds{Origin: Point{X: 100, Y: 40}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignCenter, Point{X: 70, Y: 66}, WindowPlaceBottom},
		{"flipped right at the left edge", Bounds{Origin: Point{X: 20, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 28, Y: 70}, WindowPlaceRight},
		{"flipped right keeps start align", Bounds{Origin: Point{X: 20, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignStart, Point{X: 28, Y: 100}, WindowPlaceRight},
		// In a corner the side flips across and is clamped along: the panel must not cover the caret.
		{"flipped left in the top-right corner", Bounds{Origin: Point{X: 360, Y: 30}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignCenter, Point{X: 254, Y: 25}, WindowPlaceLeft},
		{"clamped along the side", Bounds{Origin: Point{X: 380, Y: 100}, Size: Size{Width: 10, Height: 10}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 300, Y: 116}, WindowPlaceBottom},
		{"clamped when neither side fits", Bounds{Origin: Point{X: -20, Y: 20}, Size: Size{Width: 10, Height: 10}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 0, Y: 25}, WindowPlaceLeft},
		{"an unknown side is below", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlacement(9), WindowAlignCenter, Point{X: 70, Y: 86}, WindowPlaceBottom},
		{"an unknown align centers", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlign(9), Point{X: 70, Y: 86}, WindowPlaceBottom},
	} {
		if got, took := PlaceWindow(c.anchor, panel, area, c.side, c.align); got != c.want || took != c.took {
			t.Errorf("%s: placed at %v on side %d, want %v on side %d", c.name, got, took, c.want, c.took)
		}
	}
	// Issue #2874 acceptance: 340pt panel end-aligned under a 24pt menu bar icon near the right screen edge.
	desktop := Bounds{Origin: Point{X: 0, Y: 25}, Size: Size{Width: 1440, Height: 875}}
	menuPanel := Size{Width: 340, Height: 220}
	icon := Bounds{Origin: Point{X: 1380, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, side := PlaceWindow(icon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 1064, Y: 30}) || side != WindowPlaceBottom {
		t.Errorf("end-aligned menu panel = %v on %d, want {1064 30} on bottom", got, side)
	}
	// Right edge past display clamps the panel's right edge to the display's right edge.
	edgeIcon := Bounds{Origin: Point{X: 1424, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, _ := PlaceWindow(edgeIcon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 1100, Y: 30}) {
		t.Errorf("clamped end-aligned menu panel = %v, want {1100 30}", got)
	}
	// Left edge past display clamps the panel's left edge to the display's left edge.
	leftIcon := Bounds{Origin: Point{X: 100, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, _ := PlaceWindow(leftIcon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 0, Y: 30}) {
		t.Errorf("left-clamped end-aligned menu panel = %v, want {0 30}", got)
	}
	// A panel larger than the area keeps its top-left corner in it.
	if got, _ := PlaceWindow(Bounds{Origin: Point{X: 100, Y: 100}}, Size{Width: 500, Height: 400}, area, WindowPlaceBottom, WindowAlignCenter); got != area.Origin {
		t.Errorf("a panel larger than the area is at %v, want %v", got, area.Origin)
	}
}

func TestPlaceWindowGap(t *testing.T) {
	area := Bounds{Origin: Point{X: 0, Y: 25}, Size: Size{Width: 400, Height: 300}}
	panel := Size{Width: 100, Height: 80}
	anchor := Bounds{Origin: Point{X: 100, Y: 120}, Size: Size{Width: 40, Height: 20}}

	for _, c := range []struct {
		name   string
		anchor Bounds
		side   WindowPlacement
		align  WindowAlign
		gap    Points
		want   Point
		took   WindowPlacement
	}{
		{"zero gap below", anchor, WindowPlaceBottom, WindowAlignCenter, 0, Point{X: 70, Y: 140}, WindowPlaceBottom},
		{"zero gap above", anchor, WindowPlaceTop, WindowAlignCenter, 0, Point{X: 70, Y: 40}, WindowPlaceTop},
		{"zero gap left", anchor, WindowPlaceLeft, WindowAlignStart, 0, Point{X: 0, Y: 120}, WindowPlaceLeft},
		{"zero gap right", anchor, WindowPlaceRight, WindowAlignEnd, 0, Point{X: 140, Y: 60}, WindowPlaceRight},
		{"custom gap below", anchor, WindowPlaceBottom, WindowAlignStart, 12, Point{X: 100, Y: 152}, WindowPlaceBottom},
		{"custom gap above", anchor, WindowPlaceTop, WindowAlignEnd, 10, Point{X: 40, Y: 30}, WindowPlaceTop},
		{"exact point zero gap", Bounds{Origin: Point{X: 150, Y: 90}}, WindowPlaceBottom, WindowAlignStart, 0, Point{X: 150, Y: 90}, WindowPlaceBottom},
		{"bottom-right corner flush", Bounds{Origin: Point{X: 400, Y: 325}}, WindowPlaceTop, WindowAlignEnd, 0, Point{X: 300, Y: 245}, WindowPlaceTop},
		{"zero gap fits where default gap would flip", Bounds{Origin: Point{X: 100, Y: 225}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignStart, 0, Point{X: 100, Y: 245}, WindowPlaceBottom},
		{"flipped with zero gap", Bounds{Origin: Point{X: 100, Y: 260}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignEnd, 0, Point{X: 40, Y: 180}, WindowPlaceTop},
		{"flipped with custom gap", Bounds{Origin: Point{X: 100, Y: 260}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignCenter, 10, Point{X: 70, Y: 170}, WindowPlaceTop},
		{"negative gap clamps to zero", anchor, WindowPlaceBottom, WindowAlignStart, -8, Point{X: 100, Y: 140}, WindowPlaceBottom},
		{"NaN gap clamps to zero", anchor, WindowPlaceBottom, WindowAlignStart, Points(math.NaN()), Point{X: 100, Y: 140}, WindowPlaceBottom},
		{"Inf gap clamps to zero", anchor, WindowPlaceBottom, WindowAlignStart, Points(math.Inf(1)), Point{X: 100, Y: 140}, WindowPlaceBottom},
	} {
		if got, took := PlaceWindowGap(c.anchor, panel, area, c.side, c.align, c.gap); got != c.want || took != c.took {
			t.Errorf("%s: placed at %v on side %d, want %v on side %d", c.name, got, took, c.want, c.took)
		}
	}
}

func TestWindowCommandPanelGap(t *testing.T) {
	if got := (WindowCommand{}).PanelGap(); got != DefaultPanelGap {
		t.Fatalf("unset AnchorGapSet = %v, want DefaultPanelGap (%v)", got, DefaultPanelGap)
	}
	if got := (WindowCommand{AnchorGap: 12}).PanelGap(); got != DefaultPanelGap {
		t.Fatalf("AnchorGap without AnchorGapSet = %v, want DefaultPanelGap", got)
	}
	if got := (WindowCommand{AnchorGap: 0, AnchorGapSet: true}).PanelGap(); got != 0 {
		t.Fatalf("explicit zero gap = %v, want 0", got)
	}
	if got := (WindowCommand{AnchorGap: 14, AnchorGapSet: true}).PanelGap(); got != 14 {
		t.Fatalf("explicit gap 14 = %v, want 14", got)
	}
	for _, bad := range []Points{-5, Points(math.NaN()), Points(math.Inf(1)), Points(math.Inf(-1))} {
		if got := (WindowCommand{AnchorGap: bad, AnchorGapSet: true}).PanelGap(); got != 0 {
			t.Fatalf("bad gap %v = %v, want 0", bad, got)
		}
	}
}
