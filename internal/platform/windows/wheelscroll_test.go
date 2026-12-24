//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func wheelRig(t *testing.T) (*window, *view) {
	t.Helper()
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{})
	t.Cleanup(eng.Close)
	return scrollByWindow(eng)
}

// A press where the bar has faded out is the content's.
func TestAFadedBarLeavesThePressToTheContent(t *testing.T) {
	w, v := wheelRig(t)
	v.offset.Y = 100
	if w.pressBar(driver.Point{X: 295, Y: 300}) || v.offset.Y != 100 {
		t.Errorf("the faded bar took the press, at %v", v.offset.Y)
	}
}

// Turns that keep coming stay on the view they began on, and find another after a pause.
func TestWheelTurnsStayOnTheViewTheyBeganOn(t *testing.T) {
	w, page := wheelRig(t)
	list := &view{id: 3, kind: driver.KindScroll, style: new(driver.ViewStyle{Opacity: 1}), parent: page,
		frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 300}}, size: driver.Size{Width: 300, Height: 320}}
	page.children = []*view{list}
	w.views = append(w.views, list)
	at := driver.Point{X: 150, Y: 100}
	for range 10 { // as a precision touchpad's turns, less than a notch each
		w.wheel(at, -0.25, false)
	}
	if list.offset.Y != 20 || page.offset.Y != 0 {
		t.Fatalf("one scroll moved the list to %v and the page to %v, want 20 and 0", list.offset.Y, page.offset.Y)
	}
	w.wheelLast = w.wheelLast.Add(-time.Second)
	w.wheel(at, -0.25, false)
	if page.offset.Y <= 0 {
		t.Error("after a pause the page did not take the next scroll")
	}
}

// An animated scroll past the end, as to an offset the app guessed, takes its whole time to the end.
func TestAnAnimatedScrollPastTheEndGlidesToIt(t *testing.T) {
	w, v := wheelRig(t)
	w.scrollAnimated(v, driver.Point{Y: 100000})
	if v.scrolling == nil || v.scrolling.To.Y != 5600 {
		t.Fatalf("the scroll goes by %+v, want to 5600", v.scrolling)
	}
}
