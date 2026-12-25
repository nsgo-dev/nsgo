package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A wheel an OnWheel declines goes on to the views with OnWheel around it, then to the scroll view around them, as a platform chains it.
func TestHeadlessWheelPassesDeclinedEventsOn(t *testing.T) {
	var inner, outer []core.WheelEvent
	take := false
	a := Start(t, func(*core.Scope) core.Node {
		return core.Scroll{TestID: "page", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{TestID: "outer", Style: core.Style{Height: core.Pt(600)}, OnWheel: func(e core.WheelEvent) bool {
				outer = append(outer, e)
				return take
			}, Children: []core.Node{
				core.View{TestID: "inner", Style: core.Style{Height: core.Pt(100)}, OnWheel: func(e core.WheelEvent) bool {
					inner = append(inner, e)
					return false
				}},
			}},
		}}
	}, Size(200, 200))

	a.Wheel("id:inner", driver.Point{Y: -40}, driver.Modifiers{})
	if len(inner) != 1 || len(outer) != 1 {
		t.Fatalf("inner heard %d, outer %d; want each once", len(inner), len(outer))
	}
	if y := a.Find("id:page").Offset.Y; y != 40 {
		t.Fatalf("the page is at %v after both declined, want 40", y)
	}

	take = true
	a.Wheel("id:inner", driver.Point{Y: -40}, driver.Modifiers{})
	if y := a.Find("id:page").Offset.Y; y != 40 {
		t.Fatalf("the page moved to %v when the outer view took the wheel", y)
	}

	// A touchpad gesture follows its first event's answer.
	take = false
	outer = nil
	a.TouchpadScroll("id:inner", driver.Point{}, driver.Point{Y: -10}, driver.Point{Y: -20})
	if len(outer) != 1 || outer[0].Phase != core.GestureBegan {
		t.Fatalf("the outer view heard %+v of a gesture it declined, want only its start", outer)
	}
	if y := a.Find("id:page").Offset.Y; y != 70 {
		t.Fatalf("the page is at %v after a declined gesture of 30, want 70", y)
	}
}

func TestHeadlessWheelActivationFiltersBySourceAndHorizontalRatio(t *testing.T) {
	var notchesOnly, touchpadOnly, swipeRow []core.WheelEvent
	a := Start(t, func(*core.Scope) core.Node {
		return core.Scroll{TestID: "page", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			core.View{Style: core.Style{Height: core.Pt(800)}, Children: []core.Node{
				core.View{
					TestID:          "notches",
					Style:           core.Style{Height: core.Pt(60)},
					WheelActivation: core.WheelActivation{Source: core.WheelNotches},
					OnWheel: func(e core.WheelEvent) bool {
						notchesOnly = append(notchesOnly, e)
						return true
					},
				},
				core.View{
					TestID:          "touchpad",
					Style:           core.Style{Height: core.Pt(60)},
					WheelActivation: core.WheelActivation{Source: core.WheelTouchpad},
					OnWheel: func(e core.WheelEvent) bool {
						touchpadOnly = append(touchpadOnly, e)
						return true
					},
				},
				core.View{
					TestID:          "swipe",
					Style:           core.Style{Height: core.Pt(60)},
					WheelActivation: core.WheelActivation{Source: core.WheelTouchpad, MinHorizontalRatio: 2.5},
					OnWheel: func(e core.WheelEvent) bool {
						swipeRow = append(swipeRow, e)
						return true
					},
				},
			}},
		}}
	}, Size(200, 300))

	// 1. WheelNotches takes discrete wheel notches and leaves touchpad scrolls to the enclosing Scroll.
	a.Wheel("id:notches", driver.Point{Y: -40}, driver.Modifiers{})
	if len(notchesOnly) != 1 || notchesOnly[0].Touchpad || a.Find("id:page").Offset.Y != 0 {
		t.Fatalf("WheelNotches on discrete wheel: events=%+v page.Y=%v", notchesOnly, a.Find("id:page").Offset.Y)
	}
	a.TouchpadScroll("id:notches", driver.Point{}, driver.Point{Y: -15}, driver.Point{Y: -25})
	if len(notchesOnly) != 1 || a.Find("id:page").Offset.Y != 40 {
		t.Fatalf("WheelNotches on touchpad: events=%+v page.Y=%v, want 1 event and page.Y=40", notchesOnly, a.Find("id:page").Offset.Y)
	}

	// 2. WheelTouchpad leaves discrete wheel notches to the enclosing Scroll and takes touchpad scrolls.
	a.Wheel("id:touchpad", driver.Point{Y: -30}, driver.Modifiers{})
	if len(touchpadOnly) != 0 || a.Find("id:page").Offset.Y != 70 {
		t.Fatalf("WheelTouchpad on discrete wheel: events=%+v page.Y=%v, want 0 events and page.Y=70", touchpadOnly, a.Find("id:page").Offset.Y)
	}
	a.TouchpadScroll("id:touchpad", driver.Point{}, driver.Point{Y: -10}, driver.Point{Y: -15})
	if len(touchpadOnly) < 2 || touchpadOnly[0].Phase != core.GestureBegan || a.Find("id:page").Offset.Y != 70 {
		t.Fatalf("WheelTouchpad on touchpad: events=%+v page.Y=%v", touchpadOnly, a.Find("id:page").Offset.Y)
	}

	// 3. WheelTouchpad + MinHorizontalRatio passes discrete wheel and steep touchpad scrolls to Scroll,
	// and claims horizontal touchpad swipes (ignoring leading zero deltas and keeping later vertical drift).
	a.Wheel("id:swipe", driver.Point{X: -60}, driver.Modifiers{})
	if len(swipeRow) != 0 {
		t.Fatalf("swipe row took discrete wheel: %+v", swipeRow)
	}
	a.TouchpadScroll("id:swipe", driver.Point{}, driver.Point{X: -4, Y: -20}, driver.Point{X: -30, Y: 0})
	if len(swipeRow) != 0 || a.Find("id:page").Offset.Y != 90 {
		t.Fatalf("swipe row on steep touchpad: events=%+v page.Y=%v, want 0 events and page.Y=90", swipeRow, a.Find("id:page").Offset.Y)
	}
	a.TouchpadScroll("id:swipe", driver.Point{X: -120}, driver.Point{}, driver.Point{X: -20, Y: -2}, driver.Point{X: -3, Y: -12})
	if len(swipeRow) < 3 || swipeRow[0].Phase != core.GestureBegan || swipeRow[len(swipeRow)-1].Phase != core.GestureEnded {
		t.Fatalf("swipe row horizontal gesture events = %+v", swipeRow)
	}
	if a.Find("id:page").Offset.Y != 90 {
		t.Fatalf("page scrolled to %v during claimed horizontal swipe, want 90", a.Find("id:page").Offset.Y)
	}
}
