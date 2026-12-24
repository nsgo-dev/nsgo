//go:build windows

package windows

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// uiaTree is a window's views without a window.
type uiaTree struct{ *window }

func (w uiaTree) add(id driver.NodeID, kind driver.ViewKind, parent *view, frame driver.Bounds, props driver.ViewProps) *view {
	v := &view{id: id, kind: kind, window: w.window, parent: parent, props: &props, style: &driver.ViewStyle{Opacity: 1}, frame: frame, size: frame.Size}
	if parent != nil {
		parent.children = append(parent.children, v)
	}
	for len(w.views) <= int(id) {
		w.views = append(w.views, nil)
	}
	w.views[id] = v
	return v
}

func uiaBox(x, y, width, height driver.Points) driver.Bounds {
	return driver.Bounds{Origin: driver.Point{X: x, Y: y}, Size: driver.Size{Width: width, Height: height}}
}

func TestUIABoundsFollowWhatShows(t *testing.T) {
	w := uiaTree{&window{root: 1, scale: 1}}
	root := w.add(1, driver.KindView, nil, uiaBox(0, 0, 400, 400), driver.ViewProps{})
	button := driver.ViewProps{Role: driver.RoleButton, Label: "b"}
	moved := w.add(2, driver.KindView, root, uiaBox(10, 10, 100, 40), button)
	moved.style.Transform.TranslateX = 200
	turned := w.add(3, driver.KindView, root, uiaBox(100, 100, 100, 40), button)
	turned.style.Transform.Rotate = 90
	scroll := w.add(4, driver.KindScroll, root, uiaBox(0, 200, 400, 100), driver.ViewProps{})
	scroll.offset.Y = 50
	inside := w.add(5, driver.KindView, scroll, uiaBox(0, 60, 100, 40), button)
	past := w.add(6, driver.KindView, scroll, uiaBox(0, 500, 100, 40), button)
	above := w.add(7, driver.KindView, scroll, uiaBox(0, 0, 100, 40), button)
	outside := w.add(8, driver.KindView, root, uiaBox(500, 0, 100, 40), button)
	popup := w.add(9, driver.KindView, root, uiaBox(500, 0, 100, 40), driver.ViewProps{Role: driver.RoleMenu, BeyondWindow: true})
	for _, c := range []struct {
		what string
		v    *view
		at   driver.Bounds
		off  bool
	}{
		{"translated", moved, uiaBox(210, 10, 100, 40), false},
		{"turned", turned, uiaBox(130, 70, 40, 100), false},
		{"scrolled", inside, uiaBox(0, 210, 100, 40), false},
		{"below the scroll view", past, uiaBox(0, 650, 100, 40), true},
		{"above the scroll view", above, uiaBox(0, 150, 100, 40), true},
		{"outside the window", outside, uiaBox(500, 0, 100, 40), true},
		{"a popup past the window", popup, uiaBox(500, 0, 100, 40), false},
	} {
		e := w.element(c.v.id, 0)
		got := e.screenBounds()
		for i, d := range []float64{got.left - float64(c.at.Origin.X), got.top - float64(c.at.Origin.Y), got.width - float64(c.at.Size.Width), got.height - float64(c.at.Size.Height)} {
			if math.Abs(d) > 0.01 {
				t.Errorf("%s: bounds %v, want %v (side %d)", c.what, got, c.at, i)
				break
			}
		}
		var off variant
		uiaGetPropertyValue(&e.simple, propIsOffscreen, &off)
		if (off.val != 0) != c.off {
			t.Errorf("%s: offscreen %v, want %v", c.what, off.val != 0, c.off)
		}
	}
}

// TestUIAExpandKeepsTheAskedState checks that Expand and Collapse press a control only to change its state, as a press toggles it.
func TestUIAExpandKeepsTheAskedState(t *testing.T) {
	events := make(chan driver.Event, 4)
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { events <- ev },
	})
	t.Cleanup(eng.Close)
	w := uiaTree{&window{root: 1, engine: eng}}
	v := w.add(1, driver.KindView, nil, uiaBox(0, 0, 100, 40), driver.ViewProps{Role: driver.RoleButton, Expandable: true})
	v.events = 1 << driver.EventPress
	for _, expanded := range []bool{false, true} {
		v.props = &driver.ViewProps{Role: driver.RoleButton, Expandable: true, Expanded: expanded}
		e := w.element(1, 0)
		same, change := uiaCollapse, uiaExpand
		if expanded {
			same, change = uiaExpand, uiaCollapse
		}
		same(&e.expand)
		select {
		case ev := <-events:
			t.Errorf("asking for the state it has (expanded %v) sent %v", expanded, ev.Kind)
		case <-time.After(200 * time.Millisecond):
		}
		change(&e.expand)
		select {
		case ev := <-events:
			if ev.Kind != driver.EventPress {
				t.Errorf("changing expanded %v sent %v, want a press", expanded, ev.Kind)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("changing expanded %v sent nothing", expanded)
		}
	}
}
