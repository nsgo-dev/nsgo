package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBackIgnoreEscapeAndForwardPress(t *testing.T) {
	var log []string
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		cx.OnBackPressWith(func() bool {
			log = append(log, "history-back")
			return true
		}, BackOptions{IgnoreEscape: true})
		cx.OnForwardPress(func() bool {
			log = append(log, "history-forward")
			return true
		})
		return View{}
	})

	// Escape must skip IgnoreEscape handlers.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Text: "escape"})
	if len(log) != 0 {
		t.Fatalf("Escape triggered IgnoreEscape back handler: %v", log)
	}

	// Non-escape EventBack (trackpad swipe / Cmd-[ / mouse back) triggers it.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	if len(log) != 1 || log[0] != "history-back" {
		t.Fatalf("EventBack log = %v, want [history-back]", log)
	}

	// EventForward triggers OnForwardPress.
	h.tree.Dispatch(driver.Event{Kind: driver.EventForward})
	if len(log) != 2 || log[1] != "history-forward" {
		t.Fatalf("EventForward log = %v, want [history-back history-forward]", log)
	}
}

func TestForwardPressNewestFirstAndCleanup(t *testing.T) {
	var log []string
	var showChild *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		showChild = NewSignal(cx, true)
		cx.OnForwardPress(func() bool {
			log = append(log, "root")
			return true
		})
		return View{
			Children: []Node{
				Show{
					When: showChild.Get,
					Then: func(cx *Scope) Node {
						cx.OnForwardPress(func() bool {
							log = append(log, "child")
							return true
						})
						return View{}
					},
				},
			},
		}
	})

	h.tree.Dispatch(driver.Event{Kind: driver.EventForward})
	if len(log) != 1 || log[0] != "child" {
		t.Fatalf("while child mounted: log = %v, want [child]", log)
	}

	showChild.Set(false)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventForward})
	if len(log) != 2 || log[1] != "root" {
		t.Fatalf("after child unmounted: log = %v, want [child root]", log)
	}
}

func TestOnSwipeNavReceivesLiveProgressAndCleanup(t *testing.T) {
	var events []SwipeNavEvent
	var mounted *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		mounted = NewSignal(cx, true)
		return View{
			Children: []Node{
				Show{
					When: mounted.Get,
					Then: func(cx *Scope) Node {
						cx.OnSwipeNav(func(ev SwipeNavEvent) {
							events = append(events, ev)
						})
						return View{}
					},
				},
			},
		}
	})

	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureBegan, Index: 0, Value: 0.2})
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureChanged, Index: 0, Value: 1.0})
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureEnded, Index: 0, Value: 1.0, Finished: true})
	if len(events) != 3 {
		t.Fatalf("got %d swipe nav events, want 3", len(events))
	}
	if events[0].Direction != SwipeNavBack || events[0].Phase != GestureBegan || events[0].Progress != 0.2 {
		t.Fatalf("unexpected began event: %+v", events[0])
	}
	if events[2].Phase != GestureEnded || !events[2].Committed {
		t.Fatalf("unexpected ended event: %+v", events[2])
	}

	mounted.Set(false)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureBegan, Index: 1, Value: 0.5})
	if len(events) != 3 {
		t.Fatalf("disposed OnSwipeNav still received events: %d", len(events))
	}
}

func TestOnSwipeNavSuppressedByHiddenViewModalAndOverlay(t *testing.T) {
	var rootEvents, hiddenEvents, modalEvents []SwipeNavEvent
	var showModal, showOverlay *Signal[bool]
	anchor := new(Ref)
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		showModal = NewSignal(cx, false)
		showOverlay = NewSignal(cx, false)
		cx.OnSwipeNav(func(ev SwipeNavEvent) {
			rootEvents = append(rootEvents, ev)
		})
		return View{
			Children: []Node{
				View{Ref: anchor, Style: Style{Width: Pt(40), Height: Pt(40)}},
				View{
					Style: Style{Display: DisplayNone},
					Children: []Node{
						Show{
							When: func() bool { return true },
							Then: func(cx *Scope) Node {
								cx.OnSwipeNav(func(ev SwipeNavEvent) {
									hiddenEvents = append(hiddenEvents, ev)
								})
								return View{}
							},
						},
					},
				},
				Show{
					When: showModal.Get,
					Then: func(cx *Scope) Node {
						return Modal{
							Children: []Node{
								Show{
									When: func() bool { return true },
									Then: func(cx *Scope) Node {
										cx.OnSwipeNav(func(ev SwipeNavEvent) {
											modalEvents = append(modalEvents, ev)
										})
										return View{Style: Style{Width: Pt(100), Height: Pt(100)}}
									},
								},
							},
						}
					},
				},
				Show{
					When: showOverlay.Get,
					Then: func(*Scope) Node {
						return Overlay{
							Anchor:   anchor,
							OnCancel: func() {},
							Children: []Node{View{Style: Style{Width: Pt(80), Height: Pt(40)}}},
						}
					},
				},
			},
		}
	})

	// Start a root swipe: hidden DisplayNone owner must not hear it.
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureBegan, Index: 0, Value: 0.3})
	if len(rootEvents) != 1 || len(hiddenEvents) != 0 {
		t.Fatalf("after began: root=%d hidden=%d, want 1 and 0", len(rootEvents), len(hiddenEvents))
	}

	// Opening a modal mid-swipe cancels the root swipe without sending orphaned mid-gesture events to the modal.
	showModal.Set(true)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureChanged, Index: 0, Value: 0.8})
	if len(rootEvents) != 2 || rootEvents[1].Phase != GestureCancelled {
		t.Fatalf("modal opening mid-swipe did not cancel root handler: %+v", rootEvents)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureEnded, Index: 0, Value: 1.0, Finished: true})
	if len(rootEvents) != 2 || len(modalEvents) != 0 {
		t.Fatalf("orphaned swipe events leaked after modal open: root=%+v modal=%+v", rootEvents, modalEvents)
	}

	// A fresh swipe started while the modal is open routes to the modal only, not the root behind it.
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureBegan, Index: 0, Value: 0.25})
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureEnded, Index: 0, Value: 1.0, Finished: true})
	if len(rootEvents) != 2 {
		t.Fatalf("root handler received events behind modal: %+v", rootEvents)
	}
	if len(modalEvents) != 2 || modalEvents[0].Phase != GestureBegan || modalEvents[1].Phase != GestureEnded || !modalEvents[1].Committed {
		t.Fatalf("modal handler did not receive swipe inside modal: %+v", modalEvents)
	}

	// While a cancel-listening overlay is open, swipes are suppressed.
	showModal.Set(false)
	showOverlay.Set(true)
	h.commit()
	rootEvents = nil
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureBegan, Index: 0, Value: 0.4})
	h.tree.Dispatch(driver.Event{Kind: driver.EventSwipeNav, Phase: GestureEnded, Index: 0, Value: 1.0, Finished: true})
	if len(rootEvents) != 0 {
		t.Fatalf("root handler received swipe while cancel overlay was open: %+v", rootEvents)
	}
}
