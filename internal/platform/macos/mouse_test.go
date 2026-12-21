//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// The window server counts a quick click where a pushed page has replaced the view that took the one before as a double click; the window makes it the new view's first click, and counts that view's clicks after it from there (#900).
func TestClicksRestartOnAnotherView(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 200, 100), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 200, Height: 100}, false)
		s.window = window
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()
		// The pages are Go views: the Go pick does not enter plain NSViews, as NSH's root_hit.
		var sides []objc.ID
		for i, x := range []float64{0, 100} {
			side := ffi.GetID(objc.ID(classView), selNew)
			ffi.SendRect(side, selSetFrame, apple.Rect(x, 0, 100, 100))
			ffi.SendID(s.native, sel("addSubview:"), side)
			views[side] = &view{id: driver.NodeID(i + 1), kind: driver.KindView, native: side, content: side, surface: s,
				frame:  driver.Bounds{Origin: driver.Point{X: driver.Points(x)}, Size: driver.Size{Width: 100, Height: 100}},
				framed: true, style: &driver.ViewStyle{Opacity: 1}}
			sides = append(sides, side)
			ffi.Send(side, selRelease)
		}
		defer func() {
			for _, side := range sides {
				delete(views, side)
			}
		}()
		const left, right = 50, 150
		for i, c := range []struct {
			kind      uint
			x         float64
			reported  int
			delivered int
		}{
			{evLeftDown, left, 1, 1},
			{evLeftDown, right, 2, 1}, // the page changed under the pointer
			{evLeftUp, right, 2, 2},
			{evLeftDown, right, 3, 2}, // a double click of the new view
			{evLeftDown, right, 1, 1},
			{evLeftDown, right, 2, 2}, // a double click on one view stays one
			{evLeftDown, left, 3, 1},
		} {
			event := ffi.GetIDOfUintPointUintFloatIntIDIntIntFloat32(objc.ID(apple.Class("NSEvent")), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), c.kind, apple.CGPoint{X: c.x, Y: 50}, uint(0), float64(i), ffi.GetInt(window, sel("windowNumber")), objc.ID(0), 0, c.reported, float32(1))
			if got := ffi.GetInt(s.restartClicks(event), sel("clickCount")); got != c.delivered {
				t.Errorf("event %d at %v: clickCount %d, want %d", i, c.x, got, c.delivered)
			}
		}
	})
}

// A view drawn outside its parent, as a card floating out of a collapsed sidebar's zero-width slot is, hears the
// pointer come, move and go where the hit test finds it: AppKit sends its tracking area no entry or move there.
func TestWindowHoversViewOutsideItsParent(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		var heard []driver.EventKind
		eng := engine.Start(actionEngine{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{Event: func(_ uint32, e driver.Event) {
			if e.Kind == driver.EventMouseEnter || e.Kind == driver.EventMouseMove || e.Kind == driver.EventMouseLeave {
				heard = append(heard, e.Kind)
			}
		}})
		defer eng.Close()
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 300, 200), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 300, Height: 200}, false)
		s.engine = eng
		s.views = make([]*view, 3)
		s.animator = driver.NewAnimator(func(driver.Event) {})
		s.window = window
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()

		slot := s.create(driver.KindView, 1)
		s.views[1] = slot
		ffi.SendRect(slot.native, selSetFrame, apple.Rect(0, 0, 0, 200))
		slot.frame, slot.framed = driver.Bounds{Size: driver.Size{Height: 200}}, true
		slot.overflow = driver.Bounds{Size: driver.Size{Width: 120, Height: 200}}
		ffi.SendID(s.native, selAddSubview, slot.native)
		card := s.create(driver.KindView, 2)
		s.views[2], card.up = card, slot
		ffi.SendRect(card.native, selSetFrame, apple.Rect(0, 0, 120, 200))
		card.frame, card.framed = driver.Bounds{Size: driver.Size{Width: 120, Height: 200}}, true
		ffi.SendID(slot.content, selAddSubview, card.native)
		card.setEvents(1<<driver.EventMouseEnter | 1<<driver.EventMouseMove | 1<<driver.EventMouseLeave)
		defer func() {
			s.delete(card, false)
			s.delete(slot, false)
		}()

		toWin := func(x, y float64) apple.CGPoint {
			return ffi.GetPointOfPointID(s.native, sel("convertPoint:toView:"), apple.CGPoint{X: x, Y: y}, objc.ID(0))
		}
		on, off := toWin(60, 100), toWin(200, 100)
		if !covers(card, s.hitAt(on)) {
			t.Fatal("the hit test misses the card outside its slot")
		}
		s.pick(on, true, true)
		if fmt.Sprint(heard) != fmt.Sprint([]driver.EventKind{driver.EventMouseEnter, driver.EventMouseMove}) {
			t.Fatalf("the pointer coming onto the card reported %v, want an enter and a move", heard)
		}
		s.pick(toWin(70, 100), true, true)
		s.pick(off, true, true)
		want := []driver.EventKind{driver.EventMouseEnter, driver.EventMouseMove, driver.EventMouseMove, driver.EventMouseLeave}
		if fmt.Sprint(heard) != fmt.Sprint(want) {
			t.Fatalf("the pointer moving on and leaving the card reported %v, want %v", heard, want)
		}
		if _, in := s.inside[card]; in || card.over {
			t.Fatal("the card stayed hovered once the pointer left it")
		}
	})
}

// A view that stops hearing hovers while the pointer is over it, as a button whose selected look drops its hover
// style does, leaves at once: the core would otherwise keep the hover and show it again once the view hears
// hovers again, with the pointer gone.
func TestWindowViewLeavesWhenItStopsHearingHovers(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		var heard []driver.EventKind
		eng := engine.Start(actionEngine{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{Event: func(_ uint32, e driver.Event) {
			if e.Kind == driver.EventMouseEnter || e.Kind == driver.EventMouseLeave {
				heard = append(heard, e.Kind)
			}
		}})
		defer eng.Close()
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 300, 200), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 300, Height: 200}, false)
		s.engine = eng
		s.views = make([]*view, 2)
		s.animator = driver.NewAnimator(func(driver.Event) {})
		s.window = window
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()

		button := s.create(driver.KindView, 1)
		s.views[1] = button
		ffi.SendRect(button.native, selSetFrame, apple.Rect(0, 0, 120, 200))
		button.frame, button.framed = driver.Bounds{Size: driver.Size{Width: 120, Height: 200}}, true
		ffi.SendID(s.native, selAddSubview, button.native)
		hovers := driver.EventMask(1<<driver.EventMouseEnter | 1<<driver.EventMouseLeave)
		button.setEvents(hovers)
		defer s.delete(button, false)

		on := ffi.GetPointOfPointID(s.native, sel("convertPoint:toView:"), apple.CGPoint{X: 60, Y: 100}, objc.ID(0))
		s.pick(on, true, true)
		if fmt.Sprint(heard) != fmt.Sprint([]driver.EventKind{driver.EventMouseEnter}) {
			t.Fatalf("the pointer coming onto the button reported %v, want an enter", heard)
		}
		button.setEvents(0)
		want := []driver.EventKind{driver.EventMouseEnter, driver.EventMouseLeave}
		if fmt.Sprint(heard) != fmt.Sprint(want) {
			t.Fatalf("the button that stopped hearing hovers reported %v, want %v", heard, want)
		}
		if _, in := s.inside[button]; in || button.over {
			t.Fatal("the button stayed hovered once it stopped hearing hovers")
		}
		button.setEvents(hovers)
		s.pick(on, true, true)
		want = append(want, driver.EventMouseEnter)
		if fmt.Sprint(heard) != fmt.Sprint(want) {
			t.Fatalf("the pointer resting on the button once it heard hovers again reported %v, want %v", heard, want)
		}
	})
}
