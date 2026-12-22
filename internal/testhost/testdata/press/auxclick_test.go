package press_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAuxClickFollowsMouseUp(t *testing.T) {
	switch nsgotest.Target() {
	case "android", "ios_simulator", "ios":
		t.Skip("phones report no aux clicks")
	}
	var log []string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			TestID: "pad", Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)},
			OnMouseUp:  func(e core.MouseButtonEvent) { log = append(log, "up:"+e.Button.String()) },
			OnAuxClick: func(e core.AuxClickEvent) { log = append(log, "aux:"+e.Button.String()) },
			Children: []core.Node{core.View{
				TestID: "inner", Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)},
				OnAuxClick: func(e core.AuxClickEvent) {
					log = append(log, "inner:"+e.Button.String())
					if e.Position.X < 49 || e.Position.X > 51 || e.Position.Y < 49 || e.Position.Y > 51 {
						t.Errorf("inner's aux click at %v, want its middle", e.Position)
					}
				},
			}},
		}
	}, nsgotest.Size(300, 200))
	for _, b := range []core.MouseButton{core.MouseButtonMiddle, core.MouseButtonRight, core.MouseButtonBack, core.MouseButtonForward} {
		log = nil
		app.MouseDown("inner", b)
		app.MouseUp("inner", b)
		app.Settle()
		want := []string{"up:" + b.String(), "inner:" + b.String(), "aux:" + b.String()}
		if !slices.Equal(log, want) {
			t.Errorf("%s click = %q, want %q", b, log, want)
		}
	}
	log = nil
	app.MouseDown("inner", core.MouseButtonLeft)
	app.MouseUp("inner", core.MouseButtonLeft)
	app.Settle()
	if !slices.Equal(log, []string{"up:left"}) {
		t.Errorf("left click = %q, want only its mouse up", log)
	}
	log = nil
	app.MouseDownAt("pad", core.Point{X: 150, Y: 100}, core.MouseButtonMiddle)
	app.HoverAt("pad", core.Point{X: 200, Y: 100})
	app.MouseUpAt("pad", core.Point{X: 200, Y: 100}, core.MouseButtonMiddle)
	app.Settle()
	if !slices.Equal(log, []string{"up:middle"}) {
		t.Errorf("a middle drag = %q, want no aux click", log)
	}
}
