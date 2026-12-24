//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// TestPopupPositionCountsTheShadowItWasPlacedWith maximizes a window, which takes its shadow away, under a popup the compositor does not configure again.
func TestPopupPositionCountsTheShadowItWasPlacedWith(t *testing.T) {
	shadow, none := [2]float64{14, 12}, [2]float64{}
	for _, tc := range []struct {
		name string
		x11  bool
		at   [2]int32 // where GDK has the popup once the window is maximized, 22, 219 before
		want [2]float64
	}{
		{"Wayland keeps the position", false, [2]int32{22, 219}, shadow},
		{"Wayland configures the popup again", false, [2]int32{8, 207}, none},
		{"X11 places it at once", true, [2]int32{22, 219}, none},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p overlayPopup
			if x, y := p.shadowAt([2]int32{22, 219}, shadow, tc.x11); [2]float64{x, y} != shadow {
				t.Fatalf("the shadow as the popup opens is %v,%v", x, y)
			}
			if x, y := p.shadowAt(tc.at, none, tc.x11); [2]float64{x, y} != tc.want {
				t.Errorf("the shadow once maximized is %v,%v, want %v", x, y, tc.want)
			}
		})
	}
}

// TestPopupsFollowTheWindowManagersPlacing moves a window whose popup GDK placed before it knew where the window was: the popup is presented again and the core hears where it ends.
func TestPopupsFollowTheWindowManagersPlacing(t *testing.T) {
	present, allocate, anchor, x, y := gtkPopoverPresent, gtkWidgetQueueAllocate, gdkPopupGetRectAnchor, gdkPopupGetPositionX, gdkPopupGetPositionY
	native, surfaceOf, transform, point := gtkWidgetGetNative, gtkNativeGetSurface, gtkNativeGetSurfaceTransform, gtkWidgetComputePoint
	width, height, draw := gdkSurfaceGetWidth, gdkSurfaceGetHeight, gtkWidgetQueueDraw
	t.Cleanup(func() {
		gtkPopoverPresent, gtkWidgetQueueAllocate, gdkPopupGetRectAnchor, gdkPopupGetPositionX, gdkPopupGetPositionY = present, allocate, anchor, x, y
		gtkWidgetGetNative, gtkNativeGetSurface, gtkNativeGetSurfaceTransform, gtkWidgetComputePoint = native, surfaceOf, transform, point
		gdkSurfaceGetWidth, gdkSurfaceGetHeight, gtkWidgetQueueDraw = width, height, draw
	})
	// GDK has the popup off by the window's own place, 490, 305, until it is presented again, which a popover does only when it needs an allocation.
	at, needed := [2]int32{510, 485}, false
	gtkWidgetQueueAllocate = func(uintptr) { needed = true }
	gtkWidgetQueueDraw = func(uintptr) {}
	gtkPopoverPresent = func(uintptr) {
		if needed {
			at, needed = [2]int32{20, 180}, false
		}
	}
	gdkPopupGetRectAnchor = func(uintptr) int32 { return 7 } // south west
	gdkPopupGetPositionX, gdkPopupGetPositionY = func(uintptr) int32 { return at[0] }, func(uintptr) int32 { return at[1] }
	gtkWidgetGetNative, gtkNativeGetSurface = func(w uintptr) uintptr { return w }, func(w uintptr) uintptr { return w }
	gtkNativeGetSurfaceTransform = func(_ uintptr, x, y *float64) { *x, *y = 0, 0 }
	gtkWidgetComputePoint = func(_, _ uintptr, _, out *graphenePoint) int32 { *out = graphenePoint{}; return 1 }
	gdkSurfaceGetWidth, gdkSurfaceGetHeight = func(uintptr) int32 { return 120 }, func(uintptr) int32 { return 150 }

	var told []driver.Point
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventOverlayPlaced {
				told = append(told, ev.Point)
			}
		},
	})
	t.Cleanup(eng.Close)
	root, menu := &view{id: 1}, &view{id: 2, frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 180}, Size: driver.Size{Width: 120, Height: 150}}}
	w := &window{engine: eng, root: 1, views: []*view{nil, root, menu}, surface: 1}
	p := &overlayPopup{w: w, v: menu, popover: 2, painter: 3, placedOnce: true, size: menu.frame.Size, want: menu.frame.Origin,
		request: driver.Bounds{Origin: driver.Point{X: 20, Y: 150}, Size: driver.Size{Width: 120, Height: 30}},
		side:    driver.OverlaySideBottom, appliedSide: driver.OverlaySideBottom}
	w.overlayPopups = []*overlayPopup{p}
	p.placed(2)
	w.windowMoved()
	if len(told) != 2 || told[1] != menu.frame.Origin {
		t.Errorf("the core heard the popup at %v, want it to end at %v", told, menu.frame.Origin)
	}
	// A popup whose flip is on its way stays undrawn until it lands, wherever the window goes meanwhile.
	p.unplaced, p.flipAdjusted = true, true
	w.windowMoved()
	if !p.unplaced {
		t.Error("a move of the window drew a popup before its flip landed")
	}
}

// TestLosingTheFocusIsOnePressBeyondTheWindow takes the focus from a window with a popup open, whose windows' states GTK reports several times.
func TestLosingTheFocusIsOnePressBeyondTheWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	outside := 0
	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{core.Overlay{OnPressOutside: func(core.Point) { outside++ }, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20)}}}}
	}, Options{Title: "nsgo-press-beyond", Width: 200, Height: 100})
	waitFrameCondition(t, "the window did not show", func() (ok bool) {
		w.onLoop(t, func() { ok = gtkWidgetGetMapped(w.win) != 0 })
		return
	})
	w.engine.Sync()
	w.onLoop(t, func() {
		is, popups := gtkWindowIsActive, w.overlayPopups
		defer func() { gtkWindowIsActive, w.overlayPopups = is, popups }()
		if len(popups) == 0 {
			w.overlayPopups = []*overlayPopup{{w: w}} // as with a compositor, which the test's display may lack
		}
		focused := int32(1)
		gtkWindowIsActive = func(uintptr) int32 { return focused }
		activityCallback(0, 0, 0)
		focused = 0
		for range 3 {
			activityCallback(0, 0, 0)
		}
	})
	w.engine.Sync()
	if outside != 1 {
		t.Errorf("the overlay heard %d presses outside, want 1", outside)
	}
}
