//go:build windows

package windows

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// touchRig is scrollByWindow's window, whose scroll view reports its drags to events.
func touchRig(t *testing.T) (w *window, scroll *view, events *[]driver.Event) {
	t.Helper()
	events = new([]driver.Event)
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { *events = append(*events, ev) },
	})
	t.Cleanup(eng.Close)
	w, scroll = scrollByWindow(eng)
	scroll.events = 1<<driver.EventScrollDragStart | 1<<driver.EventScrollDragEnd | 1<<driver.EventMomentumStart | 1<<driver.EventMomentumEnd | 1<<driver.EventScrollEnd
	return w, scroll, events
}

// A tap that stops the view springing back or snapping lets it go on to its edge or its page.
func TestATapThatStopsAScrollLetsItSettle(t *testing.T) {
	for _, tc := range []struct {
		paging   bool
		at, want driver.Points
	}{{false, -80, 0}, {true, 250, 400}} {
		w, v, _ := touchRig(t)
		v.ownScroll().Behavior.Paging = tc.paging
		v.offset.Y = tc.at
		v.scrolling = &scrollbar.OffsetAnimation{From: v.offset, To: driver.Point{Y: tc.want}, Start: time.Now(), Momentum: true}
		w.touchDown(1, driver.Point{X: 100, Y: 200})
		if v.scrolling != nil || !w.touchUp() {
			t.Fatal("the tap did not stop the scroll")
		}
		for now := time.Now(); v.glide != nil; {
			now = now.Add(time.Second)
			w.stepGlide(v, now, true)
		}
		if v.offset.Y != tc.want {
			t.Errorf("tapped at %v, the view rests at %v, want %v", tc.at, v.offset.Y, tc.want)
		}
	}
}

// Drags past an edge report offsets within the content, as the scrolls between them do.
func TestDragsPastTheTopReportItsOffset(t *testing.T) {
	w, _, events := touchRig(t)
	for _, y := range []driver.Points{100, 120, 240} {
		if y == 100 {
			w.touchDown(1, driver.Point{X: 100, Y: y})
			continue
		}
		w.touchMove(driver.Point{X: 100, Y: y})
	}
	w.touchUp()
	var kinds []driver.EventKind
	for _, e := range *events {
		if e.Kind != driver.EventScroll {
			kinds = append(kinds, e.Kind)
		}
		if e.Point.Y != 0 {
			t.Errorf("event %v reports the offset %v, want the top", e.Kind, e.Point.Y)
		}
	}
	if want := []driver.EventKind{driver.EventScrollDragStart, driver.EventScrollDragEnd, driver.EventMomentumStart}; !slices.Equal(kinds, want) {
		t.Errorf("events %v, want %v", kinds, want)
	}
}

// Content that grows while a finger holds the view past its top leaves it under the finger.
func TestACommitDuringAPullLeavesTheContentUnderTheFinger(t *testing.T) {
	w, v, _ := touchRig(t)
	w.touchDown(1, driver.Point{X: 100, Y: 100})
	w.touchMove(driver.Point{X: 100, Y: 120})
	w.touchMove(driver.Point{X: 100, Y: 240})
	held := v.offset.Y
	if held > -20 {
		t.Fatalf("the pull shows %v", held)
	}
	w.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 300, Height: 7000}}}})
	if v.size.Height != 7000 || v.offset.Y != held {
		t.Errorf("a commit took the held content from %v to %v, %v tall", held, v.offset.Y, v.size.Height)
	}
}

// A touch Windows takes from the window ends its drag, and the window follows the next.
func TestALostTouchLetsItsScrollViewGo(t *testing.T) {
	w, v, _ := touchRig(t)
	w.touchDown(7, driver.Point{X: 100, Y: 100})
	w.touchMove(driver.Point{X: 100, Y: 120})
	w.touchMove(driver.Point{X: 100, Y: 240})
	const hwnd = 0x7ffffff1 // no real window
	windows[hwnd] = w
	defer delete(windows, hwnd)
	wndProc(hwnd, wmPointerCaptureChanged, 8, 0)
	if w.touching == nil {
		t.Fatal("another touch's loss ended this one")
	}
	wndProc(hwnd, wmPointerCaptureChanged, 7, 0)
	if w.touching != nil {
		t.Fatal("the window still follows the touch it lost")
	}
	if v.glide == nil {
		t.Fatalf("the content stays at %v, past its top", v.offset.Y)
	}
	w.stepGlide(v, time.Now().Add(time.Second), true)
	if v.offset.Y != 0 {
		t.Errorf("the content went to %v, want its top", v.offset.Y)
	}
}

// A view hidden under the finger, or while it glides, keeps its offset and reports no other, as one at rest does.
func TestAHiddenViewKeepsItsOffsetWhileHeldOrGliding(t *testing.T) {
	for _, glides := range []bool{false, true} {
		w, v, events := touchRig(t)
		shown, tall := v.frame, v.size
		layout := func(frame driver.Bounds, content driver.Size) {
			w.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
				{Kind: driver.ItemFrame, ID: v.id, Frame: frame}, {Kind: driver.ItemScrollContent, ID: v.id, Size: content}}})
		}
		v.offset.Y = 1000
		if glides {
			m := v.touchView().Release(driver.Point{Y: 1}, time.Now())
			v.glide = &m
		} else {
			w.touchDown(1, driver.Point{X: 100, Y: 300})
			w.touchMove(driver.Point{X: 100, Y: 280})
			w.touchMove(driver.Point{X: 100, Y: 250})
		}
		at := v.offset.Y
		*events = nil
		layout(driver.Bounds{}, driver.Size{})
		if v.offset.Y != at {
			t.Errorf("gliding %v, hiding the view took it from %v to %v", glides, at, v.offset.Y)
		}
		if glides {
			w.stepGlide(v, time.Now().Add(time.Minute), true)
		} else {
			w.touchMove(driver.Point{X: 100, Y: 240})
			w.touchUp()
		}
		if v.glide != nil || v.offset.Y < at || !glides && v.offset.Y != at {
			t.Errorf("gliding %v, hidden the view went from %v to %v", glides, at, v.offset.Y)
		}
		at = v.offset.Y
		layout(shown, tall)
		if v.offset.Y != at {
			t.Errorf("gliding %v, showing the view took it from %v to %v", glides, at, v.offset.Y)
		}
		for _, e := range *events {
			if e.Point.Y < 1000 {
				t.Errorf("gliding %v, event %v reports %v", glides, e.Kind, e.Point.Y)
			}
		}
	}
}
