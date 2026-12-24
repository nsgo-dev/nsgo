//go:build js && wasm

package web

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// The browser moves a perspective, to and from none too, as driver.MixStyles does for the backends that step their transitions.
func TestPerspectiveTransitionsMatchDriver(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	el := doc.Call("createElement", "div")
	setStyle(el, map[string]string{"width": "100px", "height": "100px"})
	doc.Get("body").Call("appendChild", el)
	defer el.Call("remove")
	for _, depths := range [][2]driver.Points{{0, 400}, {400, 0}, {200, 400}} {
		for _, turn := range []float32{0, 60} {
			from, to := driver.DefaultViewStyle, driver.DefaultViewStyle
			from.Transform = driver.Transform{TranslateX: 10, RotateY: turn, Perspective: depths[0]}
			to.Transform = driver.Transform{TranslateX: 10, RotateY: turn, Perspective: depths[1]}
			a := el.Call("animate", []any{map[string]any{"transform": webstyle.Transform(from.Transform)}, map[string]any{"transform": webstyle.Transform(to.Transform)}}, 1000)
			a.Call("pause")
			for _, at := range []float64{0.05, 0.5, 0.95} {
				a.Set("currentTime", at*1000)
				m := js.Global().Get("DOMMatrix").New(js.Global().Call("getComputedStyle", el).Get("transform"))
				want := driver.MixStyles(from, to, at, driver.TransitionTransform).Transform.Matrix(driver.Point{})
				for i, name := range []string{"m14", "m34"} {
					got, want := m.Get(name).Float(), want[3+8*i]
					if math.Abs(got-want) > 2e-5 {
						t.Errorf("%v to %v turned by %v, %v of the way: %s is %v in the browser, %v in MixStyles", depths[0], depths[1], turn, at, name, got, want)
					}
				}
			}
			a.Call("cancel")
		}
	}
}
