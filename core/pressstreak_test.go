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

// An overlay or a modal opened again on its way out opens on the presses there are then, and one that goes for good leaves the streak alone.
func TestReopeningMarksThePressesAnew(t *testing.T) {
	const ms = time.Millisecond
	at := Point{X: 100, Y: 100}
	for name, popup := range map[string]func(closing func() bool, content []Node) Node{
		"overlay": func(closing func() bool, content []Node) Node { return Overlay{Closing: closing, Children: content} },
		"modal":   func(closing func() bool, content []Node) Node { return Modal{Closing: closing, Children: content} },
	} {
		var shown, closing *Signal[bool]
		h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
			shown, closing = NewSignal(cx, true), NewSignal(cx, false)
			return View{Children: []Node{
				View{TestID: "open", OnPress: func(PressEvent) {}},
				Show{When: shown.Get, Then: func(*Scope) Node { return popup(closing.Get, []Node{View{TestID: "inside"}}) }},
			}}
		})
		press := func() {
			h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: h.find("open").id, Point: at, Page: at})
			h.commit()
		}
		press()
		if h.tree.pressCarried(h.find("inside")) {
			t.Errorf("%s: a press after it opened is carried", name)
		}
		closing.Set(true)
		h.commit()
		closing.Set(false)
		h.clock.Advance(300 * ms) // the commit that shows it comes late
		h.commit()
		h.clock.Advance(400 * ms)
		press()
		if !h.tree.pressCarried(h.find("inside")) {
			t.Errorf("%s: the press after the one that opened it again is not carried", name)
		}
		closing.Set(true)
		h.commit()
		h.clock.Advance(300 * ms)
		before := h.tree.streak
		h.root.Batch(func() { closing.Set(false); shown.Set(false) })
		h.commit()
		if h.tree.streak != before {
			t.Errorf("%s: its leaving held the streak", name)
		}
	}
}
