package nsgotest

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// barSurface is a phone's surface, whose system bar has the header views at places, or cannot say where with err.
type barSurface struct {
	recordingSurface
	places map[driver.NodeID]driver.Point
	err    error
}

func (s *barSurface) PlacedViews(ids []driver.NodeID) (map[driver.NodeID]driver.Point, error) {
	places := map[driver.NodeID]driver.Point{}
	for _, id := range ids {
		if at, ok := s.places[id]; ok {
			places[id] = at
		}
	}
	return places, s.err
}

// The core lays header views out at 0, 0 and the platform places them in its bar, so a target's steps must press where the bar has them, not the surface's corner (#6063).
func TestTargetFindsHeaderViewsInTheSystemBar(t *testing.T) {
	button := func(id string) core.Node {
		return core.View{Style: core.Style{Padding: core.All(4)}, Children: []core.Node{
			core.View{TestID: id, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20)}, OnPress: func(core.PressEvent) {}, OnPan: func(core.PanEvent) {}},
		}}
	}
	a := Start(t, func(*core.Scope) core.Node {
		return core.Stack{Style: core.Style{FlexGrow: 1}, Children: []core.Node{core.Screen{Title: "Inbox", TestID: "page", HeaderLeft: button("close"), HeaderRight: button("add"),
			Children: []core.Node{core.View{TestID: "under", Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) {}}}}}}
	}, Size(400, 800), Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, HeaderHeight: 44, LargeHeaderHeight: 96}))
	screen := a.Find("id:page").Screen
	surface := &barSurface{places: map[driver.NodeID]driver.Point{screen.Left: {X: 16, Y: 50}, screen.Right: {X: 336, Y: 50}}}
	a.target = &target{a: a, surface: surface}
	defer func() { a.target = nil }()
	a.Settle()

	a.Press("id:close")
	a.Press("id:add")
	if want := []driver.Point{{X: 40, Y: 64}, {X: 360, Y: 64}}; !slices.Equal(surface.presses, want) {
		t.Fatalf("presses landed at %v, want %v", surface.presses, want)
	}
	a.PressAt("id:add", core.Point{X: 1, Y: 2})
	if want := (driver.Point{X: 341, Y: 56}); surface.presses[2] != want {
		t.Errorf("the press at a point landed at %v, want %v", surface.presses[2], want)
	}
	a.Pan("id:add", core.Point{X: -10})
	if want := []driver.Point{{X: 360, Y: 64}, {X: 350, Y: 64}}; len(surface.drags) != 1 || !slices.Equal(surface.drags[0], want) {
		t.Errorf("the pan went along %v, want %v", surface.drags, want)
	}
	add := a.Find("id:add")
	if want := (core.Bounds{Origin: core.Point{X: 340, Y: 54}, Size: core.Size{Width: 40, Height: 20}}); add.Bounds() != want || add.WindowFrame() != want {
		t.Errorf("Bounds = %v and WindowFrame = %v, want %v", add.Bounds(), add.WindowFrame(), want)
	}
	if v := a.pressableAt(driver.Point{X: 360, Y: 64}); v != add {
		t.Errorf("the point in the bar finds %v, want the header's button", v)
	}
	if v := a.pressableAt(driver.Point{X: 200, Y: 400}); v != a.Find("id:under") {
		t.Errorf("the point below the bar finds %v, want the content", v)
	}

	// The bar no longer shows the trailing view: its place is unknown, so no step may act for it.
	presses := len(surface.presses)
	for _, tc := range []struct {
		name, want string
		err        error
	}{
		{name: "not shown", want: "the screen's header does not show the view"},
		{name: "no answer", want: "the runtime closed", err: errors.New("the runtime closed")},
	} {
		delete(surface.places, screen.Right)
		surface.err = tc.err
		a.Settle()
		for step, run := range map[string]func(){
			"Press":     func() { a.Press("id:add") },
			"PressAt":   func() { a.PressAt("id:add", core.Point{}) },
			"LongPress": func() { a.LongPress("id:add") },
			"Pan":       func() { a.Pan("id:add", core.Point{X: -10}) },
		} {
			msg := fails(t, func(tb testing.TB) {
				a.t = tb
				defer func() { a.t = t }()
				run()
			})
			if !strings.Contains(msg, tc.want) || !strings.Contains(msg, "id:add") {
				t.Errorf("%s, %s: failed with %q, want it to say %q", tc.name, step, msg, tc.want)
			}
		}
	}
	if len(surface.presses) != presses || len(surface.drags) != 1 {
		t.Errorf("steps on a view the bar does not show pressed %v and dragged %v", surface.presses[presses:], surface.drags[1:])
	}
}
