package core

import (
	"slices"
	"testing"
)

// TestWatchDirectionFollowsStylesTheAppAndTheRef hears the direction a view resolves from its own style, the views around it and the app, and follows its ref to another view.
func TestWatchDirectionFollowsStylesTheAppAndTheRef(t *testing.T) {
	var stage *Signal[int]
	var heard []bool
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		stage = NewSignal(cx, 0)
		ref := new(Ref)
		cx.WatchDirection(func() *Ref { return ref }, func(rtl bool) { heard = append(heard, rtl) })
		return View{
			StyleFunc: func() Style {
				if stage.Get() >= 1 {
					return Style{LayoutDirection: DirectionRTL}
				}
				return Style{}
			},
			Children: []Node{
				Show{When: func() bool { return stage.Get() < 3 }, Then: func(*Scope) Node {
					return View{Ref: ref, StyleFunc: func() Style {
						if stage.Get() == 2 {
							return Style{LayoutDirection: DirectionLTR}
						}
						return Style{}
					}}
				}},
				Show{When: func() bool { return stage.Get() == 3 }, Then: func(*Scope) Node { return View{Ref: ref} }},
			},
		}
	})
	h.commit()
	want := []bool{false}
	for i, next := range []bool{true, false, true} {
		if !slices.Equal(heard, want) {
			t.Fatalf("stage %d heard %v, want %v", i, heard, want)
		}
		stage.Set(i + 1)
		h.commit()
		want = append(want, next)
	}
	h.commit()
	if !slices.Equal(heard, want) {
		t.Fatalf("heard %v, want %v", heard, want)
	}
}
