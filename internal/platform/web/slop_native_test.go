//go:build js && wasm && nsgotest

package web

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// A hit slop reaches as far around a view that clips its children or has a border, which stay as they were.
func TestHitSlopAroundClipAndBorder(t *testing.T) {
	var clipped *core.Signal[bool]
	p := newProbe(t, func(p *probe, cx *core.Scope) core.Node {
		clipped = core.NewSignal(cx, true)
		child := func(id string) core.Node {
			return core.View{TestID: id, Style: boxStyle(6, 6, 100, 100)}
		}
		view := func(name string, y core.Points, change func(*core.Style)) core.View {
			st := boxStyle(100, y, 60, 30)
			change(&st)
			v := p.presses(name, st, child(name+"-child"))
			v.TestID, v.HitSlop = name, core.All(10)
			return v
		}
		later := view("later", 260, func(*core.Style) {})
		later.StyleFunc = func() core.Style {
			if clipped.Get() {
				return core.Style{Overflow: core.Hidden}
			}
			return core.Style{}
		}
		return stage(view("plain", 20, func(s *core.Style) { s.Overflow = core.Visible }),
			view("clip", 100, func(s *core.Style) { s.Overflow = core.Hidden }),
			view("both", 180, func(s *core.Style) { s.Overflow, s.BorderWidth, s.CornerRadius = core.Hidden, 6, 12 }), later)
	})
	check := func(name string, y, in float64) {
		t.Helper()
		for _, x := range []float64{92, 168} {
			p.op("press", x, y+15)
			p.want(fmt.Sprint(name, " at ", x), fmt.Sprintf("down-%[1]s up-%[1]s press-%[1]s", name))
		}
		p.op("press", 88, y+15)
		p.want(name+" past its slop", "")
		a, b := p.find(name).Call("getBoundingClientRect"), p.find(name+"-child").Call("getBoundingClientRect")
		if dx, dy := b.Get("left").Float()-a.Get("left").Float(), b.Get("top").Float()-a.Get("top").Float(); dx != in || dy != in {
			t.Errorf("%s: its child is at %v, %v, want %[4]v, %[4]v", name, dx, dy, in)
		}
	}
	check("plain", 20, 6)
	check("clip", 100, 6)
	check("both", 180, 12)
	check("later", 260, 6)
	// The child, larger than its parent, shows and presses no further than the slop.
	p.op("press", 150, 145)
	p.want("the clipped part of a child", "")
	clipped.Set(false)
	p.take()
	p.op("press", 180, 280)
	p.want("the child once shown whole", "down-later up-later press-later")
}

// A hit slop gives a scroll view nothing to scroll to.
func TestHitSlopAddsNoScrollRange(t *testing.T) {
	var tall *core.Signal[float32]
	p := newProbe(t, func(p *probe, cx *core.Scope) core.Node {
		tall = core.NewSignal(cx, float32(300))
		b := p.presses("b", core.Style{Position: core.Absolute, Right: core.Pt(0), Bottom: core.Pt(0), Width: core.Pt(40), Height: core.Pt(40)})
		b.TestID, b.HitSlop = "b", core.All(20)
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{
			core.View{StyleFunc: func() core.Style { return core.Style{Height: core.Pt(core.Points(tall.Get()))} }, Children: []core.Node{b}}}}
	})
	for _, want := range []int{300, 500, 300} {
		tall.Set(float32(want))
		p.take()
		el := p.find("scroll")
		if w, h := el.Get("scrollWidth").Int(), el.Get("scrollHeight").Int(); w != 300 || h != want {
			t.Errorf("content of 300x%d scrolls over %dx%d", want, w, h)
		}
	}
	p.op("press", 245, 245)
	p.want("a press in the slop", "down-b up-b press-b")
}

// BoxNone takes a view's own box out, a text's words with it, and leaves its children.
func TestBoxNoneText(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(p.presses("under", boxStyle(0, 0, 300, 300)),
			core.Text{Content: "words words words", PointerEvents: core.PointerEventsBoxNone, Style: boxStyle(10, 10, 200, 40)},
			core.View{PointerEvents: core.PointerEventsBoxNone, Style: boxStyle(0, 100, 300, 100), Children: []core.Node{
				p.presses("child", boxStyle(0, 0, 50, 50))}})
	})
	p.op("press", 20, 18)
	p.want("a text", "down-under up-under press-under")
	p.op("press", 20, 180)
	p.want("a view", "down-under up-under press-under")
	p.op("press", 20, 120)
	p.want("its child", "down-child up-child press-child")
}
