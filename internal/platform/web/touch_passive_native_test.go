//go:build js && wasm && nsgotest

package web

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// What only watches touches, such as a context menu's trigger or a view with a tooltip, leaves scroll views their drags; what handles them does not.
func TestWatchingTouchesLeavesScrolling(t *testing.T) {
	size := core.Style{Width: core.Pt(300), Height: core.Pt(900)}
	row := core.View{Style: size}
	heard := func(p *probe) func(core.TouchEvent) {
		return func(e core.TouchEvent) {
			if e.Phase != core.TouchMove {
				p.add("touch%d", e.Phase)
			}
		}
	}
	for _, c := range []struct {
		name    string
		node    func(p *probe) core.Node
		scrolls bool
		heard   string
	}{
		{"context menu", func(*probe) core.Node {
			return base.ContextMenu{Trigger: row, Children: []core.Node{core.Text{Content: "item"}}}
		}, true, ""},
		{"tooltip", func(*probe) core.Node { return core.View{Style: size, Tooltip: core.Text{Content: "tip"}} }, true, ""},
		{"swipe actions", func(*probe) core.Node {
			return base.SwipeActions{Trailing: []base.SwipeAction{{Label: "Delete"}}, Style: size, Child: row}
		}, true, ""},
		{"passive", func(p *probe) core.Node { return core.View{Style: size, TouchPassive: true, OnTouch: heard(p)} }, true, "touch1 touch4"},
		{"handler", func(p *probe) core.Node { return core.View{Style: size, OnTouch: heard(p)} }, false, "touch1 touch3"},
		{"passive in a handler", func(p *probe) core.Node {
			return core.View{Style: size, OnTouch: heard(p), Children: []core.Node{core.View{Style: size, Tooltip: core.Text{Content: "tip"}}}}
		}, false, "touch1 touch3"},
		{"responder", func(*probe) core.Node {
			return core.View{Style: size, TouchPassive: true, Responder: &core.Responder{Claims: []core.TouchClaim{{}}}}
		}, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
				return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{c.node(p)}}
			})
			p.path("touchDrag", 150, 250, 150, 100)
			time.Sleep(200 * time.Millisecond)
			if top := p.find("scroll").Get("scrollTop").Float(); top > 0 != c.scrolls {
				t.Errorf("a drag scrolled to %v, want scrolling %v", top, c.scrolls)
			}
			p.want("the drag", c.heard)
		})
	}
}

// Watching touches and taking only some scrolls go together on a view: a finger's drag scrolls around it as TouchPassive says, and OnWheel hears what WheelActivation lets through.
func TestTouchPassiveWithWheelActivation(t *testing.T) {
	const notch, touchpad = 100, 12
	for _, c := range []struct {
		name            string
		passive         bool
		source          core.WheelSource
		notches, swipes bool
	}{
		{"passive, notches", true, core.WheelNotches, true, false},
		{"passive, touchpad", true, core.WheelTouchpad, false, true},
		{"passive, any", true, core.WheelAny, true, true},
		{"handler, notches", false, core.WheelNotches, true, false},
		{"handler, touchpad", false, core.WheelTouchpad, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
				return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{
					core.View{TestID: "v", Style: core.Style{Width: core.Pt(300), Height: core.Pt(900)},
						TouchPassive: c.passive, OnTouch: func(core.TouchEvent) {},
						WheelActivation: core.WheelActivation{Source: c.source},
						OnWheel:         func(core.WheelEvent) bool { p.add("wheel"); return true }}}}
			})
			v, scroll := p.find("v"), p.find("scroll")
			for _, w := range []struct {
				name  string
				delta float64
				taken bool
			}{{"a notch", notch, c.notches}, {"a touchpad's scroll", touchpad, c.swipes}} {
				dispatchWheel(v, map[string]any{"clientX": 190, "clientY": 190, "deltaY": w.delta, "deltaMode": 0})
				want := ""
				if w.taken {
					want = "wheel"
				}
				p.want(w.name, want)
				// Past the scroll's latch and glide.
				time.Sleep((wheelLockGap + 300) * time.Millisecond)
			}
			scroll.Set("scrollTop", 0)
			time.Sleep(100 * time.Millisecond)
			p.path("touchDrag", 150, 250, 150, 100)
			time.Sleep(200 * time.Millisecond)
			if top := scroll.Get("scrollTop").Float(); top > 0 != c.passive {
				t.Errorf("a finger's drag scrolled to %v, want scrolling %v", top, c.passive)
			}
			p.want("a finger's drag", "")
		})
	}
}
