//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A one-shot keyframe animation shows what its fill says during its delay
// and after its end: the view's own style without one, the first step
// backwards and the last forwards. Run in a browser: nsgo test -target web.
func TestKeyframeFillHoldsTheEnds(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	s := &surface{doc: doc}
	fall := driver.CustomKeyframes(
		driver.KeyframeStep{Offset: 0, Opacity: driver.Alpha(0.5)},
		driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(0), TranslateY: 3},
	)
	for _, tc := range []struct {
		fill         driver.KeyframeFill
		delay, ended float64
		endedMoved   bool
	}{
		{driver.FillNone, 1, 1, false},
		{driver.FillForwards, 1, 0, true},
		{driver.FillBackwards, 0.5, 1, false},
		{driver.FillBoth, 0.5, 0, true},
	} {
		el := doc.Call("createElement", "div")
		el.Get("style").Set("cssText", "position:fixed;left:0;top:0;width:12px;height:12px;background:red")
		doc.Get("body").Call("appendChild", el)
		v := &view{el: el, style: &driver.ViewStyle{Opacity: 1}}
		s.setKeyframes(v, driver.KeyframeAnimation{Keyframes: fall, Duration: 900 * time.Millisecond,
			Delay: 500 * time.Millisecond, Iterations: 1, Fill: tc.fill})
		at := func(ms float64) (opacity float64, moved bool) {
			for _, anim := range v.running {
				anim.Call("pause")
				anim.Set("currentTime", ms)
			}
			style := js.Global().Call("getComputedStyle", el)
			return js.Global().Call("parseFloat", style.Get("opacity")).Float(), style.Get("translate").String() != "none"
		}
		if o, _ := at(200); o != tc.delay {
			t.Errorf("fill %d during the delay: opacity %g, want %g", tc.fill, o, tc.delay)
		}
		if o, moved := at(5000); o != tc.ended || moved != tc.endedMoved {
			t.Errorf("fill %d after the end: opacity %g moved %v, want %g moved %v", tc.fill, o, moved, tc.ended, tc.endedMoved)
		}
		v.stopKeyframes()
		el.Call("remove")
	}
}
