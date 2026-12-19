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
