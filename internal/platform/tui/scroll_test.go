package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellWheelStopsAtSnapPoints(t *testing.T) {
	for _, tc := range []struct {
		name     string
		behavior driver.ScrollBehavior
		want     []driver.Points // offsets after each notch down, then one up
	}{
		{"free", driver.ScrollBehavior{}, []driver.Points{48, 96, 48}},
		{"paging", driver.ScrollBehavior{Paging: true}, []driver.Points{160, 320, 160}},
		{"interval", driver.ScrollBehavior{SnapToInterval: 100}, []driver.Points{100, 200, 100}},
		{"offsets", driver.ScrollBehavior{SnapToOffsets: []driver.Points{30, 250}}, []driver.Points{250, 640, 250}},
	} {
		tr, events := contentTree(driver.KindScroll, driver.Size{Width: 160, Height: 160},
			driver.MountItem{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{Behavior: tc.behavior}},
			driver.MountItem{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: 160, Height: 800}})
		at := driver.Point{X: 40, Y: 40}
		var got []driver.Points
		for _, d := range []driver.Points{48, 48, -48} {
			tr.wheel(at, driver.Point{Y: d}, driver.Modifiers{})
			got = append(got, tr.views[2].offset.Y)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: offsets %v, want %v", tc.name, got, tc.want)
			}
		}
		if last := (*events)[len(*events)-1]; last.Kind != driver.EventScrollEnd || last.Point.Y != got[2] {
			t.Fatalf("%s: last event %+v", tc.name, last)
		}
	}
}

func TestCellWheelDispatchesToNearestListenerAndChainsOnDecline(t *testing.T) {
	var seen []driver.Event
	tr := newTree(nil)
	consume := true
	tr.dispatchWheel = func(ev driver.Event) bool {
		seen = append(seen, ev)
		return consume
	}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 160}}},
		// Scroll view (ID 2)
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 64}}},
		{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: 320, Height: 320}},
		// Enabled child wheel listener (ID 3) inside scroll
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 3, Parent: 2},
		{Kind: driver.ItemFrame, ID: 3, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 16}, Size: driver.Size{Width: 80, Height: 32}}},
		{Kind: driver.ItemEvents, ID: 3, Events: 1 << driver.EventWheel},
		// Disabled grandchild wheel listener (ID 4) inside ID 3
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 4, Parent: 3},
		{Kind: driver.ItemFrame, ID: 4, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 0}, Size: driver.Size{Width: 40, Height: 16}}},
		{Kind: driver.ItemEvents, ID: 4, Events: 1 << driver.EventWheel},
		{Kind: driver.ItemViewProps, ID: 4, ViewProps: &driver.ViewProps{Disabled: true}},
	}})

	// 1. Wheel over disabled child skips ID 4 and reaches enabled parent ID 3 with original delta & modifiers.
	at := driver.Point{X: 20, Y: 24}
	mods := driver.Modifiers{Shift: true, Alt: true}
	if !tr.wheel(at, driver.Point{Y: 48}, mods) {
		t.Fatal("wheel over enabled listener was not handled")
	}
	if len(seen) != 1 || seen[0].ID != 3 || seen[0].Delta != (driver.Point{Y: -48}) || seen[0].Modifiers != mods || seen[0].Point != (driver.Point{X: 12, Y: 8}) || seen[0].Page != at {
		t.Fatalf("wheel event = %+v", seen)
	}
	if tr.views[2].offset != (driver.Point{}) {
		t.Fatalf("consumed wheel still scrolled parent: %+v", tr.views[2].offset)
	}

	// 2. When listener declines, Shift+wheel scrolls parent Scroll horizontally.
	seen = nil
	consume = false
	if !tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{Shift: true}) {
		t.Fatal("declined wheel did not fall through to scroll")
	}
	if len(seen) != 1 || seen[0].ID != 3 || seen[0].Delta != (driver.Point{Y: -48}) {
		t.Fatalf("declined listener saw %+v", seen)
	}
	if tr.views[2].offset != (driver.Point{X: 48, Y: 0}) {
		t.Fatalf("Shift+wheel offset = %+v, want {48, 0}", tr.views[2].offset)
	}

	// 3. Ctrl+wheel reaches listener, and if declined does NOT scroll regular Scroll views.
	seen = nil
	if tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{Control: true}) {
		t.Fatal("declined Ctrl+wheel should not scroll regular Scroll")
	}
	if len(seen) != 1 || !seen[0].Modifiers.Control {
		t.Fatalf("Ctrl+wheel listener saw %+v", seen)
	}
	if tr.views[2].offset != (driver.Point{X: 48, Y: 0}) {
		t.Fatalf("Ctrl+wheel moved Scroll: %+v", tr.views[2].offset)
	}
}

func TestCellWheelScrollInsideListenerAndAfterMove(t *testing.T) {
	var seen []driver.Event
	tr := newTree(nil)
	tr.dispatchWheel = func(ev driver.Event) bool {
		seen = append(seen, ev)
		return true
	}
	// Outer listener (ID 2) wraps inner Scroll (ID 3) with max Y offset = 16.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 160}}},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 16}, Size: driver.Size{Width: 80, Height: 48}}},
		{Kind: driver.ItemEvents, ID: 2, Events: 1 << driver.EventWheel},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindScroll},
		{Kind: driver.ItemInsert, ID: 3, Parent: 2},
		{Kind: driver.ItemFrame, ID: 3, Frame: driver.Bounds{Size: driver.Size{Width: 80, Height: 32}}},
		{Kind: driver.ItemScrollContent, ID: 3, Size: driver.Size{Width: 80, Height: 48}},
	}})

	at := driver.Point{X: 20, Y: 24}
	// First notch scrolls inner Scroll from 0 -> 16 without firing outer listener.
	if !tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{}) {
		t.Fatal("inner scroll did not take wheel")
	}
	if tr.views[3].offset.Y != 16 || len(seen) != 0 {
		t.Fatalf("inner scroll offset=%v seen=%+v", tr.views[3].offset, seen)
	}
	// At the inner Scroll's edge, the next notch chains out to outer listener ID 2.
	if !tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{}) {
		t.Fatal("chained wheel did not reach outer listener")
	}
	if len(seen) != 1 || seen[0].ID != 2 || seen[0].Point != (driver.Point{X: 12, Y: 8}) {
		t.Fatalf("outer listener saw %+v", seen)
	}
	// Move listener ID 2 down by 16pt and verify updated local coordinates.
	seen = nil
	tr.views[2].frame.Origin.Y = 32
	if !tr.wheel(driver.Point{X: 20, Y: 40}, driver.Point{Y: 48}, driver.Modifiers{}) {
		t.Fatal("moved listener did not take wheel")
	}
	if len(seen) != 1 || seen[0].ID != 2 || seen[0].Point != (driver.Point{X: 12, Y: 8}) {
		t.Fatalf("moved listener saw %+v", seen)
	}
	// A modal above blocks wheel events to views behind it.
	seen = nil
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindModal},
		{Kind: driver.ItemInsert, ID: 4, Parent: 1},
		{Kind: driver.ItemFrame, ID: 4, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 160}}},
	}})
	if tr.wheel(driver.Point{X: 20, Y: 40}, driver.Point{Y: 48}, driver.Modifiers{}) || len(seen) != 0 {
		t.Fatalf("wheel passed behind active modal: %+v", seen)
	}
}

func TestCellWheelHonorsWheelActivation(t *testing.T) {
	var seen []driver.Event
	tr := newTree(nil)
	tr.dispatchWheel = func(ev driver.Event) bool {
		seen = append(seen, ev)
		return true
	}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 160}}},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 64}}},
		{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: 320, Height: 320}},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 3, Parent: 2},
		{Kind: driver.ItemFrame, ID: 3, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 320}}},
		{Kind: driver.ItemEvents, ID: 3, Events: 1 << driver.EventWheel},
		{Kind: driver.ItemViewProps, ID: 3, ViewProps: &driver.ViewProps{
			WheelActivation: driver.WheelActivation{Source: driver.WheelTouchpad},
		}},
	}})

	at := driver.Point{X: 20, Y: 20}
	// WheelTouchpad passes discrete terminal wheel turns through to the enclosing Scroll.
	if !tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{}) {
		t.Fatal("WheelTouchpad did not fall through to enclosing Scroll")
	}
	if len(seen) != 0 || tr.views[2].offset.Y != 48 {
		t.Fatalf("after WheelTouchpad: seen=%+v offset=%+v, want none and Y=48", seen, tr.views[2].offset)
	}

	// WheelNotches with MinHorizontalRatio passes vertical notches through and takes horizontal turns.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemViewProps, ID: 3, ViewProps: &driver.ViewProps{
			WheelActivation: driver.WheelActivation{Source: driver.WheelNotches, MinHorizontalRatio: 2},
		}},
	}})
	if !tr.wheel(at, driver.Point{Y: 48}, driver.Modifiers{}) {
		t.Fatal("vertical notch over horizontal-ratio listener did not fall through to Scroll")
	}
	if len(seen) != 0 || tr.views[2].offset.Y != 96 {
		t.Fatalf("after vertical notch: seen=%+v offset=%+v, want none and Y=96", seen, tr.views[2].offset)
	}
	if !tr.wheel(at, driver.Point{X: 48}, driver.Modifiers{}) {
		t.Fatal("horizontal notch did not reach matching WheelNotches listener")
	}
	if len(seen) != 1 || seen[0].ID != 3 || seen[0].Delta != (driver.Point{X: -48}) {
		t.Fatalf("horizontal notch seen = %+v", seen)
	}
}
