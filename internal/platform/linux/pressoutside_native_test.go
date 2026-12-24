//go:build linux && !android

package linux

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPressesOutsideAnOverlay presses what is outside an open overlay, a title bar included, GTK's and one of NSGo's caption buttons, and a child of the overlay drawn past its frame, which is inside.
func TestPressesOutsideAnOverlay(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	for _, bar := range []driver.TitleBarStyle{driver.TitleBarDefault, driver.TitleBarHidden} {
		t.Run(fmt.Sprintf("title bar %d", bar), func(t *testing.T) {
			var outside, badge atomic.Int32
			w := startTestWindow(t, func(cx *core.Scope) core.Node {
				anchor := new(core.Ref)
				cx.Effect(func() { cx.SetTitle("outside|ready") })
				return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
					core.View{Ref: anchor, Style: abs(20, 40, 60, 20, core.RGB(0x888888))},
					core.Overlay{Anchor: anchor, Placement: core.PlaceBottom, Align: core.AlignStart, Offset: 40,
						Style:          core.Style{Width: driver.Pt(100), Height: driver.Pt(60), Background: driver.RGB(0xdddddd)},
						OnPressOutside: func(core.Point) { outside.Add(1) },
						Children: []core.Node{core.View{Style: abs(90, -15, 30, 30, core.RGB(0xcc0000)),
							OnPress: func(core.PressEvent) { badge.Add(1) }}}},
				}}
			}, Options{Title: "outside|start", Width: 400, Height: 300, TitleBar: bar})
			waitForTitle(t, w, "outside|ready")
			pointerWait(t, "the window to lay out", func() bool {
				var ready bool
				w.onLoop(t, func() { ready = gtkWidgetGetMapped(w.surface) != 0 && gtkWidgetGetWidth(w.surface) >= 400 })
				return ready
			})
			check := func(what string, wantOutside, wantBadge int32) {
				t.Helper()
				w.engine.Sync()
				if o, b := outside.Swap(0), badge.Swap(0); o != wantOutside || b != wantBadge {
					t.Errorf("a press on %s: %d outside and %d on the badge, want %d and %d", what, o, b, wantOutside, wantBadge)
				}
			}
			press := func(at driver.Point) {
				w.onLoop(t, func() { w.pointerDown(at, 1, 0, 0, 1); w.pointerUp(at) })
			}
			press(driver.Point{X: 200, Y: 250})
			check("the window", 1, 0)
			// The overlay is at (20, 100), 100 by 60: the badge spans 110 to 140 and 85 to 115.
			press(driver.Point{X: 130, Y: 92})
			check("a child past the overlay's frame", 0, 1)

			if bar == driver.TitleBarHidden {
				var at driver.Point
				w.onLoop(t, func() {
					for x := driver.Points(399); x > 0 && at.X == 0; x-- {
						if p := (driver.Point{X: x, Y: 15}); w.captionAt(p) != 0 {
							at = p
						}
					}
					w.pointerDown(at, 1, 0, 0, 1)
					w.pointerUp(driver.Point{X: 200, Y: 250})
				})
				if at.X == 0 {
					t.Fatal("the window has no caption buttons")
				}
				check("a caption button", 1, 0)
				return
			}
			// The limits put GTK's title bar in the window under a window manager that draws its own.
			w.onLoop(t, func() { w.setConstraints(driver.WindowConstraints{NoMinimize: true}) })
			var top graphenePoint
			pointerWait(t, "GTK's title bar to lay out", func() bool {
				w.onLoop(t, func() { gtkWidgetComputePoint(w.surface, w.win, &graphenePoint{}, &top) })
				return top.y > 4
			})
			w.onLoop(t, func() {
				framePressedCallback(0, 1, float64(top.x)+100, float64(top.y)/2, w.handle)
				framePressedCallback(0, 1, float64(top.x)+200, float64(top.y)+250, w.handle)
			})
			check("GTK's title bar, then the window", 1, 0)
		})
	}
}

// TestADragRegionLeavesViewsTheirPresses checks that in a drag region the views that take presses keep them, as on macOS and Windows.
func TestADragRegionLeavesViewsTheirPresses(t *testing.T) {
	getSurface, getNative := gtkNativeGetSurface, gtkWidgetGetNative
	t.Cleanup(func() { gtkNativeGetSurface, gtkWidgetGetNative = getSurface, getNative })
	gtkNativeGetSurface, gtkWidgetGetNative = func(uintptr) uintptr { return 1 }, func(uintptr) uintptr { return 1 }
	region := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, props: &driver.ViewProps{WindowDrag: driver.WindowDragOn},
		frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 40}}}
	for name, tc := range map[string]struct {
		child view
		moves bool
	}{
		"text":              {view{kind: driver.KindText}, true},
		"scroll view":       {view{kind: driver.KindScroll}, false},
		"view pressed down": {view{events: 1 << driver.EventPressDown}, false},
		"view held":         {view{events: 1 << driver.EventLongPress}, false},
		"view with a menu":  {view{events: 1 << driver.EventContextMenu}, false},
	} {
		child := &tc.child
		child.id, child.parent, child.style, child.frame = 2, region, region.style, region.frame
		region.children = []*view{child}
		w := &window{root: 1, views: []*view{nil, region, child}, transparent: true}
		if got := w.beginWindowDrag(1, 1, driver.Point{X: 10, Y: 10}); got != tc.moves {
			t.Errorf("a press on a %s in a drag region moves the window: %v, want %v", name, got, tc.moves)
		}
	}
}
