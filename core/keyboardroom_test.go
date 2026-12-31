package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// keyboardOver focuses testID in h's 400 by 800 surface with a 300 high keyboard over it, on a platform that gives the scroll view around it the room.
func keyboardOver(h *host, os OS, testID string) {
	h.t.Helper()
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find(testID).id})
	h.tree.SetEnvironment(Environment{OS: os, KeyboardHeight: 300, KeyboardScrollRoom: true})
	for range 3 {
		h.commit()
		h.drain()
	}
}

// scrolls are the scrolls to an offset sent to testID in the next commits, each reported back as the platform does.
func (h *host) scrolls(testID string) []Point {
	h.t.Helper()
	n := h.find(testID)
	var to []Point
	for range 3 {
		for _, it := range h.commit().Items {
			if it.ID == n.id && it.Kind == driver.ItemScrollTo {
				to = append(to, it.Point)
			}
		}
		h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: n.id, Point: n.scroll.Offset, Count: n.scroll.Issued()})
		h.drain()
	}
	return to
}

// ScrollToEnd ends where a drag does with the keyboard up: past the content by what the keyboard covers of the scroll view around the focused input (#7517).
func TestScrollToEndAboveKeyboard(t *testing.T) {
	for _, c := range []struct {
		name   string
		os     OS
		focus  string
		env    Environment
		height Length
		want   Points
	}{
		{name: "Android", os: OSAndroid, focus: "field", want: 1500},
		{name: "iOS", os: OSIOS, focus: "field", want: 1500},
		{name: "Android with an accessory bar", os: OSAndroid, focus: "barred", want: 1540},
		{name: "iOS with an accessory bar", os: OSIOS, focus: "barred", want: 1500},
		{name: "a field outside", os: OSAndroid, focus: "outside", want: 1200},
		{name: "partly covered", os: OSAndroid, focus: "field", height: Pt(700), want: 1500},
		{name: "above the keyboard", os: OSAndroid, focus: "field", height: Pt(500), want: 1500},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ref Ref
			height := c.height
			if height == (Length{}) {
				height = Pt(800)
			}
			h := newHost(t, Size{Width: 400, Height: 800}, func(*Scope) Node {
				return View{Style: Style{Height: Pt(800)}, Children: []Node{
					Scroll{Ref: &ref, TestID: "scroll", Style: Style{Height: height}, Children: []Node{
						Input{TestID: "field", Style: Style{Height: Pt(50)}},
						Input{TestID: "barred", InputAccessoryViewID: "bar", Style: Style{Height: Pt(50)}},
						View{Style: Style{Height: Pt(1900)}},
					}},
					Input{TestID: "outside", Style: Style{Position: Absolute, Top: Pt(0), Height: Pt(20)}},
					InputAccessoryView{ID: "bar", Children: []Node{View{Style: Style{Height: Pt(40)}}}},
				}}
			})
			keyboardOver(h, c.os, c.focus)
			ref.ScrollToEnd(false)
			if to := h.scrolls("scroll"); len(to) != 1 || to[0].Y != c.want {
				t.Errorf("ScrollToEnd went to %v, want %v", to, c.want)
			}
			h.tree.SetEnvironment(Environment{OS: c.os, KeyboardScrollRoom: true})
			ref.ScrollToEnd(false)
			if to := h.scrolls("scroll"); len(to) != 1 || to[0].Y != 2000-h.find("scroll").frame.Size.Height {
				t.Errorf("without the keyboard ScrollToEnd went to %v", to)
			}
		})
	}
}

// A platform that leaves the scroll view as it is keeps the end where it was.
func TestScrollToEndWithoutKeyboardRoom(t *testing.T) {
	var ref Ref
	h := newHost(t, Size{Width: 400, Height: 800}, func(*Scope) Node {
		return Scroll{Ref: &ref, TestID: "scroll", Style: Style{Height: Pt(800)}, Children: []Node{
			Input{TestID: "field", Style: Style{Height: Pt(50)}},
			View{Style: Style{Height: Pt(1950)}},
		}}
	})
	keyboardOver(h, OSWeb, "field")
	h.tree.SetEnvironment(Environment{OS: OSWeb, KeyboardHeight: 300})
	ref.ScrollToEnd(false)
	if to := h.scrolls("scroll"); len(to) != 1 || to[0].Y != 1200 {
		t.Errorf("ScrollToEnd went to %v, want 1200", to)
	}
}

// Only the innermost scroll view gets the room, and a sheet the platform sized is at the bottom of the surface.
func TestScrollToEndAboveKeyboardInSheet(t *testing.T) {
	var outer, inner Ref
	h := newHost(t, Size{Width: 400, Height: 800}, func(*Scope) Node {
		return View{Children: []Node{Modal{TestID: "sheet", Presentation: ModalPageSheet, Children: []Node{
			Scroll{Ref: &outer, TestID: "outer", Style: Style{Height: Pt(740)}, Children: []Node{
				Scroll{Ref: &inner, TestID: "inner", Style: Style{Height: Pt(740)}, Children: []Node{
					Input{TestID: "field", Style: Style{Height: Pt(50)}},
					View{Style: Style{Height: Pt(1950)}},
				}},
				View{Style: Style{Height: Pt(260)}},
			}},
		}}}}
	})
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventModalSize, ID: h.find("sheet").id, Size: Size{Width: 400, Height: 740}})
	keyboardOver(h, OSIOS, "field")
	inner.ScrollToEnd(false)
	if to := h.scrolls("inner"); len(to) != 1 || to[0].Y != 2000-740+300 {
		t.Errorf("the inner view went to %v, want 1560", to)
	}
	outer.ScrollToEnd(false)
	if to := h.scrolls("outer"); len(to) != 1 || to[0].Y != 1000-740 {
		t.Errorf("the outer view went to %v, want 260", to)
	}
	// The outer view took the inner one up from the keyboard, all but 40 of it.
	inner.ScrollToEnd(false)
	if to := h.scrolls("inner"); len(to) != 1 || to[0].Y != 2000-740+40 {
		t.Errorf("scrolled up, the inner view went to %v, want 1300", to)
	}
}

// A list ends above the keyboard, with rows measured on the way there, and the keyboard alone does not move it: the platform scrolls the focused input clear.
func TestListEndAboveKeyboard(t *testing.T) {
	const estimated = 20
	field := Input{TestID: "field", Style: Style{Height: Pt(50)}}
	for _, c := range []struct {
		name string
		list List
		// open is the list's offset as it opens, behind where a row more takes it from there once the keyboard is up, and grown where one takes it from its end above the keyboard.
		open, behind, grown Points
	}{
		{"from its start", List{Header: field}, 0, 0, 1550},
		{"following its end", List{Alignment: ListAlignEnd, Footer: field}, 1250, 1600, 1600},
		// A chat keeps its distance from its end. Its new row, the furthest from there, is not measured yet.
		{"inverted", List{Inverted: true, Header: field}, 1250, 1250 + estimated, 1550 + estimated},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ref Ref
			var rows *Signal[int]
			h := newHost(t, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				rows = NewSignal(cx, 40)
				l := c.list
				l.Ref, l.TestID, l.Style, l.Count, l.EstimatedSize = &ref, "list", Style{Height: Pt(800)}, rows.Get, estimated
				l.Row = func(*Scope, ListRow) Node { return View{Style: Style{Height: Pt(50)}} }
				return l
			})
			at := func(what string, want Points) {
				t.Helper()
				h.scrolls("list")
				if got := h.find("list").scroll.Offset.Y; got != want {
					t.Fatalf("%s, the list is at %v, want %v", what, got, want)
				}
			}
			at("opened", c.open)
			keyboardOver(h, OSAndroid, "field")
			at("with the keyboard up", c.open)
			rows.Set(41)
			at("with a row more at its end behind the keyboard", c.behind)
			end := func() {
				rows.Set(40)
				h.scrolls("list")
				if ref.ScrollToEnd(false); c.list.Inverted {
					// The end of a chat's rows is its start, so the user drags it here.
					h.scrolls("list")
					h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: h.find("list").id, Point: Point{Y: 1550}, Count: h.find("list").scroll.Issued()})
				}
			}
			end()
			at("scrolled to its end", 1550)
			rows.Set(41)
			at("with a row more at its end", c.grown)
			end()
			at("scrolled to its end again", 1550)
			// The keyboard goes, and the platform holds the list to its end.
			n := h.find("list")
			h.tree.SetEnvironment(Environment{OS: OSAndroid, KeyboardScrollRoom: true})
			h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: n.id, Point: Point{Y: 1250}, Count: n.scroll.Issued()})
			at("without the keyboard", 1250)
		})
	}
}

func TestParentViewportListEndAboveKeyboard(t *testing.T) {
	var ref Ref
	h := newHost(t, Size{Width: 400, Height: 800}, func(*Scope) Node {
		return Scroll{TestID: "scroll", Style: Style{Height: Pt(800)}, Children: []Node{
			Input{TestID: "field", Style: Style{Height: Pt(50)}},
			List{Ref: &ref, Viewport: ListViewportParent, Count: func() int { return 40 }, EstimatedSize: 20,
				Row: func(*Scope, ListRow) Node { return View{Style: Style{Height: Pt(50)}} }},
			View{Style: Style{Height: Pt(100)}},
		}}
	})
	keyboardOver(h, OSAndroid, "field")
	ref.ScrollToEnd(false)
	h.scrolls("scroll")
	if got := h.find("scroll").scroll.Offset.Y; got != 2050-800+300 {
		t.Errorf("the scroll view is at %v, want the list's end above the keyboard at 1550", got)
	}
}
