package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWatchBoundsTracksAncestorMoveAndModalHost(t *testing.T) {
	var sidebarW *Signal[Points]
	var showModal *Signal[bool]
	var mainEvents []BoundsEvent
	var modalEvents []BoundsEvent

	h := newHost(t, Size{Width: 600, Height: 400}, func(cx *Scope) Node {
		sidebarW = NewSignal(cx, Points(200))
		showModal = NewSignal(cx, false)
		mainRef := new(Ref)
		cx.WatchBounds(func() *Ref { return mainRef }, func(e BoundsEvent) {
			mainEvents = append(mainEvents, e)
		})
		return View{
			Style: Style{Width: Pt(600), Height: Pt(400)},
			Children: []Node{
				View{Style: Style{Height: Pt(40)}},
				View{
					Style: Style{Direction: Row, Height: Pt(300)},
					Children: []Node{
						View{StyleFunc: func() Style { return Style{Width: Pt(sidebarW.Get()), Height: Pt(300)} }},
						// Wrapper moves when sidebar resizes while mainRef's local frame stays (0,0,300x300).
						View{
							Style: Style{Width: Pt(300), Height: Pt(300)},
							Children: []Node{
								View{Ref: mainRef, Style: Style{Width: Pt(300), Height: Pt(300)}},
							},
						},
					},
				},
				Show{When: showModal.Get, Then: func(cx *Scope) Node {
					mRef := new(Ref)
					cx.WatchBounds(func() *Ref { return mRef }, func(e BoundsEvent) {
						modalEvents = append(modalEvents, e)
					})
					return Modal{
						Style: Style{Padding: Edges{Top: 20, Left: 30}},
						Children: []Node{
							View{Ref: mRef, Style: Style{Width: Pt(250), Height: Pt(180)}},
						},
					}
				}},
			},
		}
	})
	h.commit()

	want0 := BoundsEvent{
		Frame:   Bounds{Origin: Point{X: 200, Y: 40}, Size: Size{Width: 300, Height: 300}},
		Host:    Size{Width: 600, Height: 400},
		InModal: false,
	}
	if len(mainEvents) == 0 || mainEvents[len(mainEvents)-1] != want0 {
		t.Fatalf("initial main WatchBounds = %+v, want last %+v", mainEvents, want0)
	}

	// Resizing the sidebar moves the wrapper without changing mainRef's local frame.
	before := len(mainEvents)
	sidebarW.Set(120)
	h.commit()
	want1 := BoundsEvent{
		Frame:   Bounds{Origin: Point{X: 120, Y: 40}, Size: Size{Width: 300, Height: 300}},
		Host:    Size{Width: 600, Height: 400},
		InModal: false,
	}
	if len(mainEvents) <= before || mainEvents[len(mainEvents)-1] != want1 {
		t.Fatalf("after ancestor move main WatchBounds = %+v, want last %+v", mainEvents, want1)
	}

	// Inside a Modal, WatchBounds reports modal-relative Frame, Host and InModal=true.
	showModal.Set(true)
	h.commit()
	wantModal := BoundsEvent{
		Frame:   Bounds{Origin: Point{X: 30, Y: 20}, Size: Size{Width: 250, Height: 180}},
		Host:    Size{Width: 600, Height: 400},
		InModal: true,
	}
	if len(modalEvents) == 0 || modalEvents[len(modalEvents)-1] != wantModal {
		t.Fatalf("modal WatchBounds = %+v, want last %+v", modalEvents, wantModal)
	}

	// Platform-sized modal updates Host and keeps InModal=true.
	var modalID driver.NodeID
	for _, n := range h.tree.nodes {
		if n != nil && !n.deleted && n.kind == driver.KindModal {
			modalID = n.id
			break
		}
	}
	if modalID == 0 {
		t.Fatal("modal node not found")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventModalSize, ID: modalID, Size: Size{Width: 400, Height: 300}})
	h.commit()
	wantModal.Host = Size{Width: 400, Height: 300}
	if modalEvents[len(modalEvents)-1] != wantModal {
		t.Fatalf("after EventModalSize modal WatchBounds = %+v, want %+v", modalEvents[len(modalEvents)-1], wantModal)
	}

	// Closing the modal disposes its watch so later commits do not report to it.
	modalCount := len(modalEvents)
	showModal.Set(false)
	h.commit()
	h.tree.Resize(Size{Width: 700, Height: 500}, Geometry{})
	h.commit()
	if len(modalEvents) != modalCount {
		t.Fatalf("disposed modal WatchBounds received %d extra events", len(modalEvents)-modalCount)
	}
}
