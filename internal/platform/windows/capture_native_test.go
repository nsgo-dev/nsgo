//go:build windows

package windows

import (
	"slices"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// heard gathers what an app's handlers heard, in order.
type heard struct {
	mu  sync.Mutex
	got []string
}

func (h *heard) add(s string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.got = append(h.got, s)
}

func (h *heard) take() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	got := h.got
	h.got = nil
	return got
}

func abs(left, top, width, height driver.Points) core.Style {
	return core.Style{Position: core.Absolute, Left: driver.Pt(left), Top: driver.Pt(top), Width: driver.Pt(width), Height: driver.Pt(height)}
}

// sendMouse sends the window message with the buttons held at client point at, on the window's thread, and reports whether the window holds the mouse then.
func sendMouse(t *testing.T, hwnd uintptr, message uint32, held uintptr, at driver.Point) (captured bool) {
	t.Helper()
	onMain(t, hwnd, func(w *window) {
		x, y := int16(float64(at.X)*w.scale), int16(float64(at.Y)*w.scale)
		sendMessageW.Call(hwnd, uintptr(message), held, uintptr(uint16(x))|uintptr(uint16(y))<<16)
		holder, _, _ := getCapture.Call()
		captured = holder == hwnd
	})
	windows[hwnd].engine.Sync()
	return captured
}

// TestAHeldButtonKeepsTheMouse checks that the window holds the mouse from the first button's press to the last one's release, so Windows sends it a release outside the window: the press and the button end there, and nothing is pressed.
func TestAHeldButtonKeepsTheMouse(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var log heard
	hwnd := startApp(t, "nsgo-button-capture", func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{Style: abs(20, 20, 100, 60),
				OnPressDown: func(core.PressEvent) { log.add("press down") }, OnPressUp: func(core.PressEvent) { log.add("press up") },
				OnPress:     func(core.PressEvent) { log.add("press") },
				OnMouseDown: func(e core.MouseButtonEvent) { log.add("down") }, OnMouseUp: func(e core.MouseButtonEvent) { log.add("up") }}}}
	}, 320, 240)
	windows[hwnd].engine.Sync()
	on, outside := driver.Point{X: 60, Y: 50}, driver.Point{X: 900, Y: 700}

	if !sendMouse(t, hwnd, wmLButtonDown, mkLButton, on) {
		t.Error("a press left the mouse to the window under it")
	}
	sendMouse(t, hwnd, wmMouseMove, mkLButton, outside)
	if sendMouse(t, hwnd, wmLButtonUp, 0, outside) {
		t.Error("the window kept the mouse after the release")
	}
	if got, want := log.take(), []string{"down", "press down", "up", "press up"}; !slices.Equal(got, want) {
		t.Errorf("a press let go outside the window: heard %v, want %v", got, want)
	}

	sendMouse(t, hwnd, wmRButtonDown, mkRButton, on)
	sendMouse(t, hwnd, wmLButtonDown, mkLButton|mkRButton, on)
	if !sendMouse(t, hwnd, wmLButtonUp, mkRButton, on) {
		t.Error("the window let the mouse go while the right button was held")
	}
	if sendMouse(t, hwnd, wmRButtonUp, 0, outside) {
		t.Error("the window kept the mouse after the last release")
	}
	if got, want := log.take(), []string{"down", "down", "press down", "up", "press up", "press", "up"}; !slices.Equal(got, want) {
		t.Errorf("a click while the right button is held: heard %v, want %v", got, want)
	}
}

// TestAHeldButtonKeepsTheMousePastAPan checks that a pan that yields leaves the mouse to the button still held, and that one begun while another button holds the mouse goes on.
func TestAHeldButtonKeepsTheMousePastAPan(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var log heard
	hwnd := startApp(t, "nsgo-pan-capture", func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			OnMouseUp: func(core.MouseButtonEvent) { log.add("up") },
			OnPan: func(e core.PanEvent) {
				if e.Phase != core.GestureChanged {
					log.add(map[core.GesturePhase]string{core.GestureBegan: "began", core.GestureEnded: "ended", core.GestureCancelled: "cancelled"}[e.Phase])
				}
			}}
	}, 320, 240)
	windows[hwnd].engine.Sync()
	at := driver.Point{X: 60, Y: 50}

	sendMouse(t, hwnd, wmLButtonDown, mkLButton, at)
	onMain(t, hwnd, func(w *window) {
		w.setBlockNative(1 << 30)
		if holder, _, _ := getCapture.Call(); w.pan != nil || holder != hwnd {
			t.Errorf("a yielding pan: panning %v, the window holds the mouse %v; want false and true", w.pan != nil, holder == hwnd)
		}
		w.setBlockNative(0)
	})
	sendMouse(t, hwnd, wmLButtonUp, 0, at)
	if got := log.take(); !slices.Equal(got, []string{"up"}) {
		t.Errorf("a pan that yielded: heard %v, want [up]", got)
	}

	sendMouse(t, hwnd, wmRButtonDown, mkRButton, at)
	sendMouse(t, hwnd, wmLButtonDown, mkLButton|mkRButton, at)
	sendMouse(t, hwnd, wmMouseMove, mkLButton|mkRButton, driver.Point{X: 100, Y: 50})
	sendMouse(t, hwnd, wmLButtonUp, mkRButton, driver.Point{X: 100, Y: 50})
	sendMouse(t, hwnd, wmRButtonUp, 0, driver.Point{X: 900, Y: 50})
	if got, want := log.take(), []string{"began", "up", "ended", "up"}; !slices.Equal(got, want) {
		t.Errorf("a pan while the right button is held: heard %v, want %v", got, want)
	}
}

// TestALinkInSelectableTextPresses clicks a link of a selectable text, whose selection holds the mouse as the button goes down and lets it go first as it comes up.
func TestALinkInSelectableTextPresses(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var log heard
	hwnd := startApp(t, "nsgo-link-capture", func(*core.Scope) core.Node {
		return core.View{Selectable: true, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.Text{Style: abs(20, 20, 200, 30), Spans: []core.Span{{Content: "a link that is long", OnPress: func(core.PressEvent) { log.add("press") }}}}}}
	}, 320, 240)
	windows[hwnd].engine.Sync()
	at := driver.Point{X: 40, Y: 28}
	sendMouse(t, hwnd, wmLButtonDown, mkLButton, at)
	sendMouse(t, hwnd, wmLButtonUp, 0, at)
	if got := log.take(); !slices.Equal(got, []string{"press"}) {
		t.Errorf("a click on a link: heard %v, want [press]", got)
	}
}
