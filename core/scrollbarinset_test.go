package core

import "testing"

type fillTestBar struct{}

func (fillTestBar) Scrollbar(*Scope, *Ref, bool) Node {
	return View{TestID: "fill-bar", Style: Style{Position: Absolute, Left: Pt(0), Top: Pt(0), Right: Pt(0), Bottom: Pt(0)}}
}

// A scroll view's ScrollbarInset reaches the platform with its behavior,
// and keeps a bar of the app's within it, following it as it changes.
func TestScrollbarInsetKeepsTheBarClearOfFloatingBars(t *testing.T) {
	var inset *Signal[Edges]
	h := newHost(t, Size{Width: 300, Height: 600}, func(cx *Scope) Node {
		inset = NewSignal(cx, Edges{Top: 44, Bottom: 83, Right: -5})
		return Scroll{
			TestID:       "list",
			Bar:          fillTestBar{},
			BehaviorFunc: func() ScrollBehavior { return ScrollBehavior{ScrollbarInset: inset.Get()} },
			Style:        Style{Width: Pt(300), Height: Pt(600)},
			Children:     []Node{View{Style: Style{Height: Pt(2000)}}},
		}
	})
	h.commit()
	sc := h.find("list")
	if got := sc.scroll.config.Behavior.ScrollbarInset; got != (Edges{Top: 44, Bottom: 83, Right: -5}) {
		t.Fatalf("config's ScrollbarInset = %+v", got)
	}
	host := sc.scroll.barHost
	if host == nil {
		t.Fatal("no bar host")
	}
	// Negative edges count as 0.
	if want := (Bounds{Origin: Point{Y: 44}, Size: Size{Width: 300, Height: 600 - 44 - 83}}); host.frame != want {
		t.Fatalf("bar host frame = %+v, want %+v", host.frame, want)
	}
	if bar := h.find("fill-bar"); bar.frame.Size != host.frame.Size {
		t.Fatalf("bar = %+v, want the host's %+v", bar.frame.Size, host.frame.Size)
	}
	inset.Set(Edges{Left: 10})
	h.commit()
	h.commit()
	if want := (Bounds{Origin: Point{X: 10}, Size: Size{Width: 290, Height: 600}}); host.frame != want {
		t.Fatalf("bar host frame after the change = %+v, want %+v", host.frame, want)
	}
}
