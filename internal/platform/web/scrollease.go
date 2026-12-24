//go:build js && wasm

package web

import (
	"math"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// An app's animated scroll runs here, easing out over scrollbar.Animation as
// on macOS, rather than as the browser's smooth scroll. A list sends a new
// target each time rows on the way measure otherwise than estimated, and a
// browser starts its ease over from rest for each: Chromium took 24 seconds
// to a row 300 rows away. Easing out, the way left shrinks from the first
// frame.

// easing is an animated scroll in flight, in scrollLeft and scrollTop.
type easing struct {
	from, to [2]float64
	at       [2]float64 // where it last put the view, unrounded
	start    float64
	frame    js.Value
	step     js.Func
}

// scrolledTo is v's scrollLeft and scrollTop.
func (v *view) scrolledTo() [2]float64 {
	return [2]float64{v.el.Get("scrollLeft").Float(), v.el.Get("scrollTop").Float()}
}

// within keeps at within what v can scroll to.
func (v *view) within(at [2]float64) [2]float64 {
	return [2]float64{
		min(max(at[0], 0), v.el.Get("scrollWidth").Float()-v.el.Get("clientWidth").Float()),
		min(max(at[1], 0), v.el.Get("scrollHeight").Float()-v.el.Get("clientHeight").Float()),
	}
}

// easeTo scrolls v to to, animated.
func (s *surface) easeTo(v *view, to [2]float64) {
	at := v.scrolledTo()
	e := &easing{from: at, to: to, at: at, start: now()}
	e.step = js.FuncOf(func(_ js.Value, args []js.Value) any {
		s.easeFrame(v, e, args[0].Float())
		return nil
	})
	v.sc.ease = e
	v.sc.driven++
	e.frame = js.Global().Call("requestAnimationFrame", e.step)
}

func (s *surface) easeFrame(v *view, e *easing, t float64) {
	// Something else moved the view, such as the browser for a key: it has it now, and its scrollend is the end.
	if at, was := v.scrolledTo(), v.within(e.at); math.Abs(at[0]-was[0]) > 1 || math.Abs(at[1]-was[1]) > 1 {
		s.dropEase(v)
		return
	}
	x := (t - e.start) / float64(scrollbar.Animation.Milliseconds())
	k := scrollbar.EaseOut(max(x, 0))
	e.at = [2]float64{e.from[0] + (e.to[0]-e.from[0])*k, e.from[1] + (e.to[1]-e.from[1])*k}
	v.el.Set("scrollLeft", e.at[0])
	v.el.Set("scrollTop", e.at[1])
	if x < 1 {
		e.frame = js.Global().Call("requestAnimationFrame", e.step)
		return
	}
	s.dropEase(v)
	v.quietScroll()
	s.ownEnd(v)
}

// dropEase stops v's animated scroll where it is.
func (s *surface) dropEase(v *view) {
	e := v.sc.ease
	if e == nil {
		return
	}
	js.Global().Call("cancelAnimationFrame", e.frame)
	e.step.Release()
	v.sc.ease = nil
	v.sc.driven--
}
