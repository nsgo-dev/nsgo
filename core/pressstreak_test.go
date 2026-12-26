package core

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A press is carried when it goes on the presses its modal opened on: by where and when it goes down, however long it is held, and never from the keyboard.
func TestPressCarriedIntoAModal(t *testing.T) {
	const ms = time.Millisecond
	first := Point{X: 100, Y: 100}
	for _, c := range []struct {
		name     string
		at       Point
		after    time.Duration
		held     time.Duration
		keyboard bool
		interval time.Duration
		want     bool
	}{
		{name: "second click", at: first, after: 200 * ms, want: true},
		{name: "second click held", at: first, after: 200 * ms, held: 900 * ms, want: true},
		{name: "later", at: first, after: 600 * ms},
		{name: "within the system's longer interval", at: first, after: 600 * ms, interval: 800 * ms, want: true},
		{name: "past the system's shorter interval", at: first, after: 400 * ms, interval: 300 * ms},
		{name: "elsewhere", at: Point{X: 100, Y: 110}, after: 200 * ms},
		{name: "keyboard", at: first, after: 200 * ms, keyboard: true},
	} {
		var open *Signal[bool]
		var got []bool
		h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
			open = NewSignal(cx, false)
			fill := Style{Width: Pct(100), Height: Pct(100)}
			return View{Style: fill, Children: []Node{
				View{TestID: "open", Style: fill, OnPress: func(PressEvent) { open.Set(true) }},
				Show{When: open.Get, Then: func(*Scope) Node {
					return Modal{Children: []Node{View{TestID: "backdrop", Style: fill, OnPressDown: func(PressEvent) {},
						OnPress: func(e PressEvent) { got = append(got, e.Carried) }}}}
				}},
			}}
		})
		h.tree.SetEnvironment(Environment{DoubleClickInterval: c.interval})
		h.commit()
		press := func(id string, at Point, held time.Duration) {
			n := h.find(id)
			h.tree.Dispatch(driver.Event{Kind: driver.EventPressDown, ID: n.id, Point: at, Page: at})
			h.clock.Advance(held)
			h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: n.id, Point: at, Page: at})
			h.commit()
		}
		press("open", first, 0)
		h.clock.Advance(c.after)
		if c.keyboard {
			h.tree.Dispatch(driver.Event{Kind: driver.EventInputModality, Count: driver.ModalityKeyboard})
		}
		press("backdrop", c.at, c.held)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: carried %v, want one %v", c.name, got, c.want)
		}
	}
}
