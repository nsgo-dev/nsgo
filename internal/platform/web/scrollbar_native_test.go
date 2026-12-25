//go:build js && wasm && nsgotest

package web

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// tall is content that scrolls in the probe's app.
func tall() core.Node { return core.View{Style: core.Style{Height: core.Pt(1500)}} }

// What covers a scroll view covers its bar, and takes the presses there.
func TestScrollBarStaysUnderWhatCoversIt(t *testing.T) {
	t.Run("sibling", func(t *testing.T) {
		p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
			return stage(core.Scroll{TestID: "scroll", Style: boxStyle(0, 0, 200, 300), Children: []core.Node{tall()}},
				p.presses("cover", boxStyle(150, 0, 100, 200)))
		})
		p.find("scroll").Set("scrollTop", 30) // shows the bar
		time.Sleep(100 * time.Millisecond)
		p.op("press", 196, 15)
		p.want("a press on what covers the thumb", "down-cover up-cover press-cover")
	})
	t.Run("field", func(t *testing.T) {
		text := ""
		for range 100 {
			text += "line\n"
		}
		p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
			return stage(core.Input{TestID: "field", Multiline: true, DefaultValue: text, Style: boxStyle(0, 0, 200, 300)},
				p.presses("cover", boxStyle(150, 0, 100, 200)))
		})
		p.find("field").Set("scrollTop", 30)
		p.op("hover", 196, 250)
		p.op("hover", 197, 252)
		p.op("press", 196, 15)
		p.want("a press on what covers the thumb", "down-cover up-cover press-cover")
	})
}

// A press on the thumb is the bar's, not that of the views it scrolls in.
func TestScrollThumbPressesNothingAround(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		card := p.presses("card", core.Style{Width: core.Pt(300), Height: core.Pt(300)},
			core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)}, Children: []core.Node{tall()}})
		card.OnTouch = func(e core.TouchEvent) { p.add("touch%d", e.Phase) }
		card.OnMouseDown = func(core.MouseButtonEvent) { p.add("mousedown") }
		card.OnMouseUp = func(core.MouseButtonEvent) { p.add("mouseup") }
		return card
	})
	p.op("hover", 294, 20)
	p.op("hover", 295, 22) // shows the bar
	p.take()
	p.op("mouseDown", 295, 22, "button", "left")
	p.op("mouseUp", 295, 22, "button", "left")
	p.want("a click on the thumb", "")
	p.op("hover", 295, 22)
	p.path("drag", 295, 22, 295, 60, 150, 90)
	p.want("a drag of the thumb", "")
	if top := p.find("scroll").Get("scrollTop").Float(); top <= 0 {
		t.Errorf("the thumb's drag scrolled to %v", top)
	}
	p.op("press", 100, 100)
	if got := p.take(); got != "touch1 down-card mousedown touch3 up-card mouseup press-card" {
		t.Errorf("a click on the content after it: heard %q", got)
	}
}
