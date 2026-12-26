//go:build windows

package windows

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPressesOutsideAnOverlay presses what is outside an open overlay, the scroll bar, the caption buttons and the frame included, and a child of the overlay drawn past its frame, which is inside.
func TestPressesOutsideAnOverlay(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	outside, badge := 0, 0
	at := func(left, top, width, height driver.Points) core.Style {
		return core.Style{Position: core.Absolute, Left: driver.Pt(left), Top: driver.Pt(top), Width: driver.Pt(width), Height: driver.Pt(height)}
	}
	hwnd := startAppWith(t, func(*core.Scope) core.Node {
		anchor := new(core.Ref)
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.Scroll{Style: at(200, 60, 180, 200), Children: []core.Node{core.View{Style: core.Style{Height: driver.Pt(2000), FlexShrink: core.NoShrink}}}},
			core.View{Ref: anchor, Style: at(20, 40, 60, 20)},
			core.Overlay{Anchor: anchor, Placement: core.PlaceBottom, Align: core.AlignStart, Offset: 40,
				Style:          core.Style{Width: driver.Pt(100), Height: driver.Pt(60), Background: driver.RGB(0xdddddd)},
				OnPressOutside: func(core.Point) { outside++ },
				Children:       []core.Node{core.View{Style: at(90, -15, 30, 30), OnPress: func(core.PressEvent) { badge++ }}}},
		}}
	}, Options{Title: "nsgo-press-outside", Width: 400, Height: 300, TitleBar: driver.TitleBarHidden})
	eng := windows[hwnd].engine
	eng.Sync()
	send := func(message uint32, held uintptr, p driver.Point) {
		onMain(t, hwnd, func(w *window) {
			sendMessageW.Call(hwnd, uintptr(message), held, uintptr(uint16(w.px(p.X)))|uintptr(uint16(w.px(p.Y)))<<16)
		})
	}
	var bar, closeAt driver.Point
	onMain(t, hwnd, func(w *window) {
		w.applyBatches()
		for x := driver.Points(399); x > 200 && closeAt.X == 0; x-- {
			if w.captionAt(driver.Point{X: x, Y: 15}) == htClose {
				closeAt = driver.Point{X: x, Y: 15}
			}
		}
		for _, v := range w.views {
			if v == nil || v.kind != driver.KindScroll {
				continue
			}
			w.showBar(v)
			if thumb, _, ok := v.bar().Indicator(); ok {
				b, _ := w.surfaceBounds(v)
				bar = driver.Point{X: b.Origin.X + thumb.Origin.X + thumb.Size.Width/2, Y: b.Origin.Y + thumb.Origin.Y + thumb.Size.Height/2}
			}
		}
	})
	if bar.X == 0 || closeAt.X == 0 {
		t.Fatalf("scroll bar at %v, close button at %v", bar, closeAt)
	}
	check := func(what string, wantOutside, wantBadge int) {
		t.Helper()
		eng.Sync()
		if outside != wantOutside || badge != wantBadge {
			t.Errorf("a press on %s: %d outside and %d on the badge, want %d and %d", what, outside, badge, wantOutside, wantBadge)
		}
		outside, badge = 0, 0
	}
	away := driver.Point{X: 150, Y: 250}
	send(wmLButtonDown, mkLButton, bar)
	send(wmLButtonUp, 0, bar)
	check("the scroll bar", 1, 0)
	send(wmLButtonDown, mkLButton, closeAt)
	send(wmLButtonUp, 0, away)
	check("the close button", 1, 0)
	for _, press := range []struct {
		what    string
		message uint32
		wParam  uintptr
		want    int
	}{
		{"the frame", wmNCLButtonDown, 0, 1},
		{"the frame with the middle button", wmNCMButtonDown, 0, 1},
		{"the frame with the forward button", wmNCXButtonDown, xButtonForward << 16, 1},
		{"the frame with the back button, which goes back", wmNCXButtonDown, 1 << 16, 0},
	} {
		onMain(t, hwnd, func(w *window) {
			p := point{w.px(100), w.px(15)}
			clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&p)))
			w.popupMessage(press.message, press.wParam, screenParam(p))
		})
		check(press.what, press.want, 0)
	}
	// The overlay is at (20, 100), 100 by 60: the badge spans 110 to 140 and 85 to 115.
	past := driver.Point{X: 130, Y: 92}
	send(wmLButtonDown, mkLButton, past)
	send(wmLButtonUp, 0, past)
	check("a child past the overlay's frame", 0, 1)
	send(wmLButtonDown, mkLButton, away)
	send(wmLButtonUp, 0, away)
	check("the window", 1, 0)
	send(wmMButtonDown, mkMButton, away)
	send(wmMButtonUp, 0, away)
	check("the window with the middle button", 1, 0)
	send(wmXButtonDown, mkXButton2|xButtonForward<<16, away)
	send(wmXButtonUp, xButtonForward<<16, away)
	check("the window with the forward button", 1, 0)
	send(wmXButtonDown, mkXButton1|1<<16, away)
	send(wmXButtonUp, 1<<16, away)
	check("the window with the back button, which goes back", 0, 0)
}

func TestAWebViewInADragRegionTakesItsPresses(t *testing.T) {
	root := &view{id: 1, kind: driver.KindView, style: &driver.ViewStyle{Opacity: 1}, props: &driver.ViewProps{WindowDrag: driver.WindowDragOn},
		frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 40}}}
	page := &view{id: 2, kind: driver.KindWeb, parent: root, style: &driver.ViewStyle{Opacity: 1}, frame: root.frame}
	w := &window{root: 1, views: []*view{nil, root, page}}
	if !w.windowDragAt(driver.Point{X: 10, Y: 10}) {
		t.Fatal("the drag region does not drag the window")
	}
	root.children = []*view{page}
	if w.windowDragAt(driver.Point{X: 10, Y: 10}) {
		t.Error("a press on the page drags the window")
	}
}
