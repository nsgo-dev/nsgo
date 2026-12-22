package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAuxClickBubblesAfterMouseUp(t *testing.T) {
	var log []string
	note := func(s string) func(core.AuxClickEvent) {
		return func(e core.AuxClickEvent) { log = append(log, s+":"+e.Button.String()) }
	}
	a := Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "outer", Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, OnAuxClick: note("outer"),
			Children: []core.Node{
				core.View{TestID: "card", Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}, OnAuxClick: note("card"),
					OnMouseUp: func(core.MouseButtonEvent) { log = append(log, "up") },
					Children: []core.Node{
						core.View{TestID: "inner", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}},
					}},
				core.View{TestID: "off", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}, Disabled: func() bool { return true },
					OnAuxClick: note("off")},
			}}
	}, Environment(driver.Environment{OS: driver.OSMacOS, Idiom: driver.IdiomDesktop}))

	for _, b := range []core.MouseButton{core.MouseButtonMiddle, core.MouseButtonBack, core.MouseButtonForward, core.MouseButtonRight} {
		log = nil
		a.MouseDown("id:inner", b)
		a.MouseUp("id:inner", b)
		want := []string{"up", "card:" + b.String(), "outer:" + b.String()}
		if len(log) != 3 || log[0] != want[0] || log[1] != want[1] || log[2] != want[2] {
			t.Errorf("%s click: %q, want %q", b, log, want)
		}
	}

	// The left button never clicks this way.
	log = nil
	a.MouseDown("id:inner", core.MouseButtonLeft)
	a.MouseUp("id:inner", core.MouseButtonLeft)
	if len(log) != 1 {
		t.Errorf("left click: %q, want only the mouse up", log)
	}

	// A release beside the press's view bubbles from what both share.
	log = nil
	a.MouseDownAt("id:inner", driver.Point{X: 36, Y: 36}, core.MouseButtonMiddle)
	a.MouseUpAt("id:card", driver.Point{X: 42, Y: 42}, core.MouseButtonMiddle)
	if len(log) != 3 || log[1] != "card:middle" || log[2] != "outer:middle" {
		t.Errorf("release beside the press: %q, want the card's up and the card's and outer view's clicks", log)
	}

	// A disabled view does not hear it.
	log = nil
	a.MouseDown("id:off", core.MouseButtonMiddle)
	a.MouseUp("id:off", core.MouseButtonMiddle)
	if len(log) != 1 || log[0] != "outer:middle" {
		t.Errorf("click on a disabled view: %q, want only the outer view's", log)
	}
}

func TestAuxClickEndsPastTheSlopAndOnBlur(t *testing.T) {
	clicks := 0
	a := Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "pad", Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)},
			OnAuxClick: func(core.AuxClickEvent) { clicks++ }}
	}, Environment(driver.Environment{OS: driver.OSWindows, Idiom: driver.IdiomDesktop}))

	a.MouseDownAt("id:pad", driver.Point{X: 50, Y: 50}, core.MouseButtonMiddle)
	a.HoverAt("id:pad", driver.Point{X: 70, Y: 50})
	// Coming back near where it went down does not revive it.
	a.HoverAt("id:pad", driver.Point{X: 52, Y: 50})
	a.MouseUpAt("id:pad", driver.Point{X: 52, Y: 50}, core.MouseButtonMiddle)
	if clicks != 0 {
		t.Errorf("a drag past 10 points clicked %d times", clicks)
	}

	a.MouseDownAt("id:pad", driver.Point{X: 50, Y: 50}, core.MouseButtonMiddle)
	a.HoverAt("id:pad", driver.Point{X: 56, Y: 56})
	a.MouseUpAt("id:pad", driver.Point{X: 56, Y: 56}, core.MouseButtonMiddle)
	if clicks != 1 {
		t.Errorf("a click moving 8.5 points clicked %d times, want 1", clicks)
	}

	a.MouseDown("id:pad", core.MouseButtonBack)
	a.BlurWindow()
	a.MouseDown("id:pad", core.MouseButtonForward)
	a.MouseUp("id:pad", core.MouseButtonForward)
	if clicks != 2 {
		t.Errorf("after a blur: %d clicks, want only the forward button's", clicks)
	}
}

func TestAuxClickEndsWhenMouseUpRemovesThePressedView(t *testing.T) {
	clicks := 0
	a := Start(t, func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, true)
		return core.View{TestID: "outer", Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)},
			OnAuxClick: func(core.AuxClickEvent) { clicks++ },
			Children: []core.Node{
				core.Show{When: shown.Get, Then: func(*core.Scope) core.Node {
					return core.View{TestID: "item", Style: core.Style{Width: core.Pt(50), Height: core.Pt(50)},
						OnMouseUp: func(core.MouseButtonEvent) { shown.Set(false) }}
				}},
			}}
	}, Environment(driver.Environment{OS: driver.OSLinux, Idiom: driver.IdiomDesktop}))
	a.MouseDown("id:item", core.MouseButtonMiddle)
	a.MouseUp("id:item", core.MouseButtonMiddle)
	if clicks != 0 || a.Exists("id:item") {
		t.Errorf("removing the pressed view in OnMouseUp: %d clicks, item still there %v", clicks, a.Exists("id:item"))
	}
}

func TestAuxClickGivesWayToAContextMenu(t *testing.T) {
	var clicks, menus int
	a := Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "row", Style: core.Style{Width: core.Pt(200), Height: core.Pt(40)},
			OnAuxClick:    func(core.AuxClickEvent) { clicks++ },
			OnContextMenu: func(core.ContextMenuEvent) { menus++ }}
	}, Environment(driver.Environment{OS: driver.OSMacOS, Idiom: driver.IdiomDesktop}))
	a.MouseDown("id:row", core.MouseButtonRight)
	a.MouseUp("id:row", core.MouseButtonRight)
	a.MouseDown("id:row", core.MouseButtonMiddle)
	a.MouseUp("id:row", core.MouseButtonMiddle)
	if clicks != 1 {
		t.Errorf("%d aux clicks, want only the middle button's: the context menu takes the right one", clicks)
	}
}
