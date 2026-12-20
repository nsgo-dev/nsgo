package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCarriedNodeReadsWhereItWasMade(t *testing.T) {
	place := NewKey("place", "none")
	maker := NewKey("maker", "none")
	both := NewKey("both", "none")
	reader := Func(func(cx *Scope) Node {
		return Text{TestID: "read", Content: place.Use(cx) + " " + maker.Use(cx) + " " + both.Use(cx)}
	})
	var page *Signal[Node]
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		page = NewSignalFunc[Node](cx, nil, nil)
		place.Provide(cx, "stack")
		both.Provide(cx, "stack")
		return View{Children: []Node{
			// A stack above the view that pushes onto it.
			Dynamic(func(*Scope) Node { return page.Get() }),
			Func(func(cx *Scope) Node {
				maker.Provide(cx, "caller")
				both.Provide(cx, "caller")
				return View{TestID: "push", Style: Style{Width: Pt(10), Height: Pt(10)}, OnPress: func(PressEvent) {
					page.Set(cx.Carry(reader))
				}}
			}),
		}}
	})
	defer h.root.Dispose()
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("push").id})
	h.commit()
	if got := h.find("read").text.content; got != "stack caller stack" {
		t.Fatalf("carried read %q, want the place's values, then the caller's", got)
	}
	// Made by the place without Carry, it reads only the place's.
	page.Set(reader)
	h.commit()
	if got := h.find("read").text.content; got != "stack none stack" {
		t.Fatalf("placed read %q", got)
	}
}
