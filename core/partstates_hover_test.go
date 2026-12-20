package core_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestPartStatesHoveredStylesClassAndStyle(t *testing.T) {
	var hovered *core.Signal[bool]
	red := core.RGB(0xff0000)
	blue := core.RGB(0x0000ff)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		hovered = core.NewSignal(cx, false)
		states := func() core.PartStates { return core.PartStates{Hovered: hovered.Get()} }
		return core.View{Children: []core.Node{
			core.View{
				TestID:     "classed",
				Class:      "bg-[#ff0000] hover:bg-[#0000ff]",
				PartStates: states,
				Style:      core.Style{Width: core.Pt(20), Height: core.Pt(20)},
			},
			core.View{
				TestID:     "styled",
				PartStates: states,
				Style: core.Style{
					Width:      core.Pt(20),
					Height:     core.Pt(20),
					Background: red,
					Hover:      &core.Style{Background: blue},
				},
			},
		}}
	}, nsgotest.Idiom(core.IdiomDesktop))
	if got := app.Find("id:classed").Style.Background; got != red {
		t.Fatalf("initial classed background = %#x, want %#x", got, red)
	}
	if got := app.Find("id:styled").Style.Background; got != red {
		t.Fatalf("initial styled background = %#x, want %#x", got, red)
	}
	app.Post(func() { hovered.Set(true) })
	app.Settle()
	if got := app.Find("id:classed").Style.Background; got != blue {
		t.Fatalf("hovered classed background = %#x, want %#x", got, blue)
	}
	if got := app.Find("id:styled").Style.Background; got != blue {
		t.Fatalf("hovered styled background = %#x, want %#x", got, blue)
	}
	app.Post(func() { hovered.Set(false) })
	app.Settle()
	if got := app.Find("id:classed").Style.Background; got != red {
		t.Fatalf("unhovered classed background = %#x, want %#x", got, red)
	}
	if got := app.Find("id:styled").Style.Background; got != red {
		t.Fatalf("unhovered styled background = %#x, want %#x", got, red)
	}
}
