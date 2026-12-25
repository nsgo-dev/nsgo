package press_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Each mouse button's release reaches the view it went down on.
func TestMouseUpReachesTheViewItWentDownOn(t *testing.T) {
	switch nsgotest.Target() {
	case "android", "ios_simulator", "ios":
		t.Skip("phones report no mouse buttons")
	}
	var log []string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			TestID:      "pad",
			Style:       core.Style{Width: core.Pt(200), Height: core.Pt(120)},
			OnMouseDown: func(e core.MouseButtonEvent) { log = append(log, "down:"+e.Button.String()) },
			OnMouseUp:   func(e core.MouseButtonEvent) { log = append(log, "up:"+e.Button.String()) },
		}
	}, nsgotest.Size(200, 120))
	for _, b := range []core.MouseButton{core.MouseButtonLeft, core.MouseButtonMiddle, core.MouseButtonRight} {
		log = nil
		app.MouseDown("pad", b)
		app.MouseUp("pad", b)
		app.Settle()
		if want := []string{"down:" + b.String(), "up:" + b.String()}; !slices.Equal(log, want) {
			t.Errorf("%s button: %q, want %q", b, log, want)
		}
	}
}
