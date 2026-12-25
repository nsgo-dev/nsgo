//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestOverlayShowsPastItsWindow opens a menu below a trigger near the
// bottom of a 300 by 200 window. With a compositor it shows in a popover of
// its own, which the compositor places, the core taking where it went; a
// press on its row, past the window's bottom, goes to the row, which closes
// it, and its popover with it. Without one it stays in the window.
func TestOverlayShowsPastItsWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var pressed atomic.Int32
	app := func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30), Background: driver.RGB(0xcccccc)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(120), Height: core.Pt(150), Background: driver.RGB(0x2244aa)},
					Children: []core.Node{
						core.View{TestID: "row", OnPress: func(core.PressEvent) { pressed.Add(1); open.Set(false) },
							Style: core.Style{Position: core.Absolute, Top: core.Pt(100), Width: core.Pt(120), Height: core.Pt(30),
								Background: driver.RGB(0xaa2244)}},
					}}
			}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-overlay-past-window", Width: 300, Height: 200})

	var composited, told bool
	var menu *view
	var popup *overlayPopup
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			for _, v := range w.views {
				if v != nil && v.viewProps().TestID == "menu" {
					menu = v
				}
			}
			if len(w.overlayPopups) == 1 {
				popup = w.overlayPopups[0]
				told = popup.toldSet
			}
		})
		if menu != nil && (!composited || told) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the menu showed no popover the compositor placed (composited %v, menu %v, popover %v)", composited, menu != nil, popup != nil)
		}
	}
	if !composited {
		w.onLoop(t, func() {
			if menu.viewProps().BeyondWindow || len(w.overlayPopups) != 0 {
				t.Error("without a compositor the menu went past the window")
			}
		})
		return
	}
	// The compositor's placement, which the core takes, settles below the
	// trigger, where it was asked, unless the screen had no room there.
	var frame, box driver.Bounds
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() { frame, box = menu.frame, menu.viewProps().OverlayAnchor })
		if frame.Origin == (driver.Point{X: 20, Y: 180}) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the menu is at %v, want below its trigger at 20, 180, past the window", frame)
		}
	}
	if frame.Size != (driver.Size{Width: 120, Height: 150}) {
		t.Fatalf("the menu is %v, want its own size", frame.Size)
	}
	if box.Origin.X != 20 || box.Size.Width != 120 {
		t.Errorf("the box the popover goes beside is %v, want the menu's span from x 20", box)
	}

	// A press on the row, past the window's bottom, in the popover.
	w.onLoop(t, func() {
		gesture := gtkGestureClickNew()
		x, y := float64(60)+float64(popup.offX), float64(frame.Origin.Y+115)+float64(popup.offY)
		clickPressedCallback(gesture, 1, x, y, popup.handle)
		clickReleasedCallback(gesture, 1, x, y, popup.handle)
		gObjectUnref(gesture)
	})
	for deadline := time.Now().Add(3 * time.Second); pressed.Load() == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the row past the window did not take the press")
		}
	}
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		n := -1
		w.onLoop(t, func() { n = len(w.overlayPopups) })
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the popover stayed after its overlay closed")
		}
	}
}

// TestOverlayDrawsIconsPastItsWindow opens a menu off each edge of its
// window, each with an icon, in popovers of their own: an icon the
// compositor put past the window is in sight there and draws, rather than
// waiting on as a canvas outside the window would. A compositor that keeps
// popups within their window, or a screen with no room around it, as for a
// tiled window, leaves nothing to check.
func TestOverlayDrawsIconsPastItsWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	icon := core.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))
	app := func(cx *core.Scope) core.Node {
		edge := func(style core.Style, place core.Placement, id string) []core.Node {
			var trigger core.Ref
			style.Position, style.Width, style.Height, style.Background = core.Absolute, core.Pt(40), core.Pt(20), driver.RGB(0xcccccc)
			return []core.Node{
				core.View{Ref: &trigger, Style: style},
				core.Overlay{Anchor: &trigger, Placement: place, Align: core.AlignStart,
					Style: core.Style{Width: core.Pt(60), Height: core.Pt(60), Background: driver.RGB(0x2244aa)},
					Children: []core.Node{
						core.Icon{SVG: icon, TestID: id, Style: core.Style{Position: core.Absolute, Left: core.Pt(22), Top: core.Pt(22),
							Width: core.Pt(16), Height: core.Pt(16), Color: driver.RGB(0xffffff)}},
					}},
			}
		}
		var children []core.Node
		children = append(children, edge(core.Style{Left: core.Pt(0), Top: core.Pt(100)}, core.PlaceLeft, "left")...)
		children = append(children, edge(core.Style{Right: core.Pt(0), Top: core.Pt(100)}, core.PlaceRight, "right")...)
		children = append(children, edge(core.Style{Left: core.Pt(100), Top: core.Pt(0)}, core.PlaceTop, "top")...)
		children = append(children, edge(core.Style{Left: core.Pt(100), Bottom: core.Pt(0)}, core.PlaceBottom, "bottom")...)
		return core.View{Style: core.Style{FlexGrow: 1, Background: driver.RGB(0xffffff)}, Children: children}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-overlay-icons-past-window", Width: 300, Height: 200})

	type seen struct{ past, inSight, waiting bool }
	var composited, placed bool
	var icons map[string]seen
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			root := w.view(w.root)
			placed = len(w.overlayPopups) == 4 && root != nil
			icons = map[string]seen{}
			for _, p := range w.overlayPopups {
				placed = placed && p.toldSet && p.node != 0
				if root == nil {
					continue
				}
				width, height := driver.Points(gtkWidgetGetWidth(root.widget)), driver.Points(gtkWidgetGetHeight(root.widget))
				for _, v := range w.views {
					if v == nil || v.parent != p.v || v.viewProps().TestID == "" {
						continue
					}
					// Past the window where the compositor put its menu.
					at := driver.Point{X: p.v.frame.Origin.X + v.frame.Origin.X, Y: p.v.frame.Origin.Y + v.frame.Origin.Y}
					size := v.frame.Size
					past := at.X+size.Width <= 0 || at.Y+size.Height <= 0 || at.X >= width || at.Y >= height
					icons[v.viewProps().TestID] = seen{past: past, inSight: w.inSight(v), waiting: v.canvas.hidden}
				}
			}
		})
		if !composited {
			t.Skip("no compositor: overlays stay in the window")
		}
		ok, anyPast := placed && len(icons) == 4, false
		for _, ic := range icons {
			if ic.past {
				anyPast = true
				ok = ok && ic.inSight && !ic.waiting
			}
		}
		if ok && anyPast {
			return
		}
		if time.Now().After(deadline) {
			if placed && !anyPast {
				t.Skip("the compositor put no menu past the window")
			}
			t.Fatalf("an icon past the window is not drawn (placed %v): %+v", placed, icons)
		}
	}
}

// TestPopupDrawsTopmostOverlayAboveIt opens a menu past its window, then a
// Topmost overlay in the window over it, as a drag's preview: the menu's
// popover draws that overlay over its own while it shows, and lets go of it
// as it goes.
func TestPopupDrawsTopmostOverlayAboveIt(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var top *core.Signal[bool]
	var root *core.Scope
	ready := make(chan struct{})
	app := func(cx *core.Scope) core.Node {
		top, root = core.NewSignal(cx, false), cx
		close(ready)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(20),
				Width: core.Pt(80), Height: core.Pt(30), Background: driver.RGB(0xcccccc)}},
			core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart,
				Style: core.Style{Width: core.Pt(120), Height: core.Pt(100), Background: driver.RGB(0x2244aa)}},
			core.Show{When: top.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Topmost: true, PointerEvents: core.PointerEventsNone,
					Style: core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(70), Width: core.Pt(32), Height: core.Pt(32), Background: driver.RGB(0xaa2244)}}
			}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-popup-topmost", Width: 300, Height: 200})
	<-ready

	// wait polls the menu's popover until cond holds of it.
	wait := func(what string, cond func(p *overlayPopup) bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			ok := false
			w.onLoop(t, func() {
				if !popupsEnabled(w.surface) {
					ok = true
					return
				}
				ok = len(w.overlayPopups) == 1 && cond(w.overlayPopups[0])
			})
			if ok {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	wait("the menu showed no popover", func(p *overlayPopup) bool { return p.node != 0 })
	var composited bool
	w.onLoop(t, func() { composited = popupsEnabled(w.surface) })
	if !composited {
		t.Skip("no compositor: overlays stay in the window")
	}
	root.Post(func() { top.Set(true) })
	wait("the popover did not draw the Topmost overlay over the menu", func(p *overlayPopup) bool { return len(p.above) == 1 })
	root.Post(func() { top.Set(false) })
	wait("the popover kept the Topmost overlay after it went", func(p *overlayPopup) bool { return len(p.above) == 0 })
}

// TestOverlayPopupFlippedShadowMenuResizeStaysOnFlippedSide reproduces a large
// shadow context menu anchored near the bottom-right of a 1200x670 window: once
// the compositor flips it above the anchor, unrelated state updates and
// clicking an item that resizes the menu to 320x380 must keep it on the flipped
// side without jumping across the anchor or accumulating horizontal slide into
// the popover offset.
func TestOverlayPopupFlippedShadowMenuResizeStaysOnFlippedSide(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var (
		mu        sync.Mutex
		positions []core.OverlayPosition
		expanded  *core.Signal[bool]
		hoverTick *core.Signal[int]
		rootScope *core.Scope
		ready     = make(chan struct{})
	)
	anchor := core.Bounds{Origin: core.Point{X: 1100, Y: 610}}
	app := func(cx *core.Scope) core.Node {
		expanded = core.NewSignal(cx, false)
		hoverTick = core.NewSignal(cx, 0)
		rootScope = cx
		close(ready)
		return core.View{
			Style: core.Style{Width: core.Pt(1200), Height: core.Pt(670), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Overlay{
					TestID:       "ctx-menu",
					AnchorBounds: func() core.Bounds { return anchor },
					Placement:    core.PlaceBottom,
					Align:        core.AlignStart,
					Offset:       4,
					Margin:       8,
					StyleFunc: func() core.Style {
						w, h := core.Points(220), core.Points(300)
						if expanded.Get() {
							w, h = 320, 380
						}
						bg := driver.RGB(0x2244aa)
						if hoverTick.Get()%2 == 1 {
							bg = driver.RGB(0x2255bb)
						}
						return core.Style{
							Width:      core.Pt(w),
							Height:     core.Pt(h),
							Background: bg,
							Shadows:    []core.BoxShadow{{Offset: core.Point{Y: 6}, Blur: 18, Color: driver.RGBA(0x000000, 0.25)}},
						}
					},
					OnPosition: func(p core.OverlayPosition) {
						mu.Lock()
						positions = append(positions, p)
						mu.Unlock()
					},
					Children: []core.Node{
						core.View{
							TestID:  "toggle-size",
							OnPress: func(core.PressEvent) { expanded.Set(true) },
							Style:   core.Style{Position: core.Absolute, Left: core.Pt(10), Top: core.Pt(10), Width: core.Pt(180), Height: core.Pt(40), Background: driver.RGB(0xaa2244)},
						},
					},
				},
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-popup-flip-resize", Width: 1200, Height: 670})
	<-ready

	var composited bool
	var popup *overlayPopup
	var menu *view
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var told bool
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			for _, v := range w.views {
				if v != nil && v.viewProps().TestID == "ctx-menu" {
					menu = v
				}
			}
			if len(w.overlayPopups) == 1 {
				popup = w.overlayPopups[0]
				told = popup.toldSet && popup.node != 0
			}
		})
		if menu != nil && (!composited || told) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("menu popup did not settle (composited=%v menu=%v popup=%v)", composited, menu != nil, popup != nil)
		}
	}
	if !composited {
		t.Skip("no compositor: overlays stay in the window")
	}

	// Wait for the core to consume the initial EventOverlayPlaced and settle.
	var initial core.OverlayPosition
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var frameOrigin driver.Point
		var toldOrigin driver.Point
		w.onLoop(t, func() {
			frameOrigin = menu.frame.Origin
			toldOrigin = popup.told.Point
		})
		mu.Lock()
		n := len(positions)
		if n > 0 {
			initial = positions[n-1]
		}
		mu.Unlock()
		if n > 0 && frameOrigin == toldOrigin {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("initial placement did not converge: frame=%v told=%v lastPos=%+v", frameOrigin, toldOrigin, initial)
		}
	}

	// Verify OverlaySide sent to Linux stays at the requested Bottom even if flipped.
	w.onLoop(t, func() {
		if menu.viewProps().OverlaySide != driver.OverlaySideBottom {
			t.Fatalf("OverlaySide = %d, want requested Bottom(%d)", menu.viewProps().OverlaySide, driver.OverlaySideBottom)
		}
	})

	// Trigger an unrelated state update and make sure position does not jump.
	mu.Lock()
	positions = nil
	mu.Unlock()
	rootScope.Post(func() { hoverTick.Set(1) })
	time.Sleep(150 * time.Millisecond)

	// Click the item inside the popover to grow the menu from 220x300 to 320x380.
	w.onLoop(t, func() {
		var at graphenePoint
		pt := graphenePoint{float32(menu.frame.Origin.X+50) + popup.offX, float32(menu.frame.Origin.Y+25) + popup.offY}
		if gtkWidgetComputePoint(popup.painter, popup.popover, &pt, &at) != 0 {
			pt = at
		}
		gesture := gtkGestureClickNew()
		clickPressedCallback(gesture, 1, float64(pt.x), float64(pt.y), popup.handle)
		clickReleasedCallback(gesture, 1, float64(pt.x), float64(pt.y), popup.handle)
		gObjectUnref(gesture)
	})

	// Wait for the resized 320x380 placement to settle.
	var resized core.OverlayPosition
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var frame driver.Bounds
		var toldOrigin driver.Point
		w.onLoop(t, func() {
			frame = menu.frame
			toldOrigin = popup.told.Point
		})
		mu.Lock()
		n := len(positions)
		if n > 0 {
			resized = positions[n-1]
		}
		mu.Unlock()
		if frame.Size == (driver.Size{Width: 320, Height: 380}) && frame.Origin == toldOrigin && n > 0 && resized.Bounds.Size == frame.Size {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("resized menu did not settle: frame=%v told=%v positions=%+v", frame, toldOrigin, positions)
		}
	}

	mu.Lock()
	seen := append([]core.OverlayPosition(nil), positions...)
	mu.Unlock()
	t.Logf("initial=%+v resized=%+v seen=%d", initial, resized, len(seen))
	if initial.Placement == core.PlaceTop {
		for _, pos := range seen {
			if pos.Placement != core.PlaceTop {
				t.Fatalf("flipped menu jumped across anchor during resize: initial=%+v seen=%+v", initial, seen)
			}
		}
		if bottom := resized.Bounds.Origin.Y + resized.Bounds.Size.Height; bottom > anchor.Origin.Y+4 {
			t.Fatalf("resized flipped menu bottom = %v, want <= anchor.Y (%v) (resized=%+v)", bottom, anchor.Origin.Y, resized)
		}
		// Horizontal slide must not be double-applied into gtkPopoverSetOffset:
		// a 320pt menu on a 1280pt screen anchored at x=1100 should stay near
		// the right edge (~960), not jump far left.
		if resized.Bounds.Origin.X < initial.Bounds.Origin.X-120 {
			t.Fatalf("resized flipped+slid menu drifted left: initial.X=%v resized.X=%v", initial.Bounds.Origin.X, resized.Bounds.Origin.X)
		}
	}
	w.onLoop(t, func() {
		if popup.node == 0 {
			t.Fatal("popup lost render node after resize")
		}
		dx, dy := popup.drawOffset()
		if dx != popup.marginX-float32(popup.nodeOrigin.X) || dy != popup.marginY-float32(popup.nodeOrigin.Y) {
			t.Fatalf("drawOffset (%v, %v) out of sync with nodeOrigin %v", dx, dy, popup.nodeOrigin)
		}
	})
}

// TestOverlayPopupUnflippedShadowMenuStaysBelowAnchor verifies that a large
// shadow menu opened with ample room below its anchor settles on PlaceBottom
// flush at anchor.Y+offset (not falsely flipped to PlaceTop or offset by 2*my
// due to an unconfigured Wayland initial layout).
func TestOverlayPopupUnflippedShadowMenuStaysBelowAnchor(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var (
		mu        sync.Mutex
		positions []core.OverlayPosition
	)
	anchor := core.Bounds{Origin: core.Point{X: 300, Y: 120}}
	app := func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(1200), Height: core.Pt(670), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Overlay{
					TestID:       "below-menu",
					AnchorBounds: func() core.Bounds { return anchor },
					Placement:    core.PlaceBottom,
					Align:        core.AlignStart,
					Offset:       4,
					Margin:       8,
					Style: core.Style{
						Width:      core.Pt(220),
						Height:     core.Pt(300),
						Background: driver.RGB(0x2244aa),
						Shadows:    []core.BoxShadow{{Offset: core.Point{Y: 6}, Blur: 18, Color: driver.RGBA(0x000000, 0.25)}},
					},
					OnPosition: func(p core.OverlayPosition) {
						mu.Lock()
						positions = append(positions, p)
						mu.Unlock()
					},
				},
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-popup-unflipped", Width: 1200, Height: 670})

	var composited bool
	var popup *overlayPopup
	var menu *view
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var settled bool
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			for _, v := range w.views {
				if v != nil && v.viewProps().TestID == "below-menu" {
					menu = v
				}
			}
			if len(w.overlayPopups) == 1 {
				popup = w.overlayPopups[0]
				settled = popup.toldSet && menu != nil && menu.frame.Origin == popup.told.Point
			}
		})
		if menu != nil && (!composited || settled) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("unflipped menu did not settle (composited=%v menu=%v popup=%v)", composited, menu != nil, popup != nil)
		}
	}
	if !composited {
		t.Skip("no compositor: overlays stay in the window")
	}

	// Give any deferred layout callbacks time to settle.
	time.Sleep(150 * time.Millisecond)

	var frame driver.Bounds
	var applied uint8
	w.onLoop(t, func() {
		frame = menu.frame
		applied = popup.appliedSide
	})
	mu.Lock()
	last := positions[len(positions)-1]
	mu.Unlock()
	t.Logf("unflipped frame=%+v appliedSide=%d lastPos=%+v", frame, applied, last)
	if applied != driver.OverlaySideBottom || last.Placement != core.PlaceBottom {
		t.Fatalf("menu with room below flipped unexpectedly: appliedSide=%d lastPos=%+v", applied, last)
	}
	wantY := anchor.Origin.Y + 4
	if frame.Origin.Y < wantY-6 || frame.Origin.Y > wantY+6 {
		t.Fatalf("unflipped menu Y = %v, want near %v (frame=%+v)", frame.Origin.Y, wantY, frame)
	}
	if frame.Origin.X < anchor.Origin.X-6 || frame.Origin.X > anchor.Origin.X+6 {
		t.Fatalf("unflipped menu X = %v, want near %v (frame=%+v)", frame.Origin.X, anchor.Origin.X, frame)
	}
}

// TestOverlayPopupInputRegionFollowsPointerEvents checks that a popover lets
// the pointer through as its overlay starts to close in place, and takes it
// again as the overlay opens once more before it is gone: neither moves or
// sizes it, so no layout of the popover follows.
func TestOverlayPopupInputRegionFollowsPointerEvents(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var scope *core.Scope
	var closing *core.Signal[bool]
	app := func(cx *core.Scope) core.Node {
		scope, closing = cx, core.NewSignal(cx, false)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30), Background: driver.RGB(0xcccccc)}},
			core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
				Style: core.Style{Width: core.Pt(120), Height: core.Pt(150), Background: driver.RGB(0x2244aa)},
				StyleFunc: func() core.Style {
					if closing.Get() {
						return core.Style{PointerEvents: core.PointerEventsNone}
					}
					return core.Style{}
				}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-overlay-input-region", Width: 300, Height: 200})
	var popup *overlayPopup
	composited := true
	for deadline := time.Now().Add(5 * time.Second); popup == nil && composited; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			if len(w.overlayPopups) == 1 && w.overlayPopups[0].toldSet {
				popup = w.overlayPopups[0]
			}
		})
		if time.Now().After(deadline) {
			t.Fatal("the compositor placed no popover")
		}
	}
	if !composited {
		t.Skip("no compositor to show popovers")
	}
	var isEmpty func(region uintptr) int32
	purego.RegisterLibFunc(&isEmpty, cairoLib, "cairo_region_is_empty")
	// takes is whether the region last set on the popover's surface takes the pointer.
	var takes, set bool
	setRegion := gdkSurfaceSetInputRegion
	w.onLoop(t, func() {
		surface := gtkNativeGetSurface(gtkWidgetGetNative(popup.popover))
		gdkSurfaceSetInputRegion = func(s, region uintptr) {
			if s == surface {
				takes, set = region == 0 || isEmpty(region) == 0, true
			}
			setRegion(s, region)
		}
	})
	defer w.onLoop(t, func() { gdkSurfaceSetInputRegion = setRegion })
	for _, close := range []bool{true, false} {
		// Past the layouts of the popover's own appearing.
		time.Sleep(300 * time.Millisecond)
		w.onLoop(t, func() { set = false })
		scope.Post(func() { closing.Set(close) })
		for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			var ok bool
			w.onLoop(t, func() { ok = set && takes == !close })
			if ok {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("closing %v: the popover's input region is set %v, takes the pointer %v, want %v", close, set, takes, !close)
			}
		}
	}
}
