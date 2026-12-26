//go:build ios && !tvos && nsgotest

package ios_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSheetResponderReceivesTouchesAndBlocksDismiss(t *testing.T) {
	const wait = 10 * time.Second
	var (
		mu              sync.Mutex
		opened          atomic.Bool
		starts          int
		moves           int
		releases        int
		dismissed       bool
		dismissReason   base.Reason
		lastLocal       core.Point
		lastPage        core.Point
		modalBlockedMid bool
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1},
			Children: []core.Node{
				base.Dialog{
					DefaultOpen:  true,
					Presentation: core.ModalPageSheet,
					PopupStyle:   core.Style{Width: core.Pct(100), Height: core.Pct(100), Padding: core.All(24)},
					OnOpen:       func() { opened.Store(true) },
					OnOpenChange: func(open bool, reason base.Reason) {
						if !open {
							mu.Lock()
							dismissed = true
							dismissReason = reason
							mu.Unlock()
						}
					},
					Children: []core.Node{
						core.View{
							TestID: "sheet-header",
							Style:  core.Style{Height: core.Pt(80), Background: core.RGB(0xeeeeee)},
						},
						core.Scroll{
							Style: core.Style{FlexGrow: 1},
							Children: []core.Node{
								core.View{
									TestID: "pad",
									Style:  core.Style{Height: core.Pt(260), Background: core.RGB(0x2266cc)},
									Responder: &core.Responder{
										Claims: []core.TouchClaim{{}},
										Keep:   true,
										OnStart: func(ev core.ResponderEvent) {
											mu.Lock()
											starts++
											lastLocal = ev.Position
											lastPage = ev.PagePosition
											mu.Unlock()
										},
										OnMove: func(ev core.ResponderEvent) {
											mu.Lock()
											moves++
											lastLocal = ev.Position
											lastPage = ev.PagePosition
											mu.Unlock()
										},
										OnRelease: func(core.ResponderEvent) {
											mu.Lock()
											releases++
											mu.Unlock()
										},
									},
								},
								core.View{Style: core.Style{Height: core.Pt(1200)}},
							},
						},
					},
				},
			},
		}
	})

	app.WaitUntil(wait, func() bool {
		return opened.Load() && ios.SheetStateForTest().Presented
	})
	app.WaitFor("id:pad", wait)
	app.Settle()

	pad := app.Find("id:pad")
	padBounds := pad.Bounds()
	startLocal := driver.Point{X: padBounds.Size.Width / 2, Y: 40}
	startWin, ok := ios.WindowPointForTest(pad.ID, startLocal)
	if !ok {
		t.Fatal("pad has no window coordinates")
	}

	initialOriginY := ios.SheetStateForTest().OriginY
	var maxShiftY float64

	stopPoll := make(chan struct{})
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		for {
			select {
			case <-stopPoll:
				return
			default:
				cur := ios.SheetStateForTest()
				mu.Lock()
				if cur.ModalInPresentation {
					modalBlockedMid = true
				}
				if cur.Presented && cur.OriginY-initialOriginY > maxShiftY {
					maxShiftY = cur.OriginY - initialOriginY
				}
				mu.Unlock()
				time.Sleep(8 * time.Millisecond)
			}
		}
	}()

	endWin := driver.Point{X: startWin.X + 20, Y: startWin.Y + 420}
	if err := ios.NativeSwipeWindowForTest(startWin, endWin); err != nil {
		close(stopPoll)
		<-pollDone
		t.Fatal(err)
	}
	close(stopPoll)
	<-pollDone
	app.Settle()
	time.Sleep(250 * time.Millisecond)
	app.Settle()

	mu.Lock()
	gotStarts, gotMoves, gotReleases := starts, moves, releases
	gotLocal, gotPage := lastLocal, lastPage
	gotDismissed := dismissed
	gotBlockedMid := modalBlockedMid
	gotShiftY := maxShiftY
	mu.Unlock()
	t.Logf("responder drag: starts=%d moves=%d releases=%d blockedMid=%v maxSheetShiftY=%.1f page=%v local=%v",
		gotStarts, gotMoves, gotReleases, gotBlockedMid, gotShiftY, gotPage, gotLocal)

	st := ios.SheetStateForTest()
	if gotStarts == 0 || gotMoves == 0 || gotReleases == 0 {
		t.Fatalf("sheet responder did not receive full touch drag: starts=%d moves=%d releases=%d (sheet presented=%v dismissed=%v)",
			gotStarts, gotMoves, gotReleases, st.Presented, gotDismissed)
	}
	if !gotBlockedMid {
		t.Errorf("isModalInPresentation was never true during responder drag inside pageSheet")
	}
	if gotShiftY > 1 {
		t.Errorf("pageSheet shifted %.1fpt during blocked responder drag, want <= 1pt", gotShiftY)
	}
	if !st.Presented || gotDismissed {
		t.Fatalf("downward responder drag dismissed the pageSheet: presented=%v dismissed=%v", st.Presented, gotDismissed)
	}
	if st.ModalInPresentation {
		t.Errorf("isModalInPresentation remained true after responder released")
	}
	dx := float64(gotPage.X - (padBounds.Origin.X + gotLocal.X))
	dy := float64(gotPage.Y - (padBounds.Origin.Y + gotLocal.Y))
	if dx < -4 || dx > 4 || dy < -4 || dy > 4 {
		t.Errorf("modal PagePosition mismatch: page=%v local=%v padOrigin=%v (delta=%.1f,%.1f)",
			gotPage, gotLocal, padBounds.Origin, dx, dy)
	}

	// After the responder releases, swiping downward on a non-responder area of
	// the sheet must still allow UIKit pull-to-dismiss cleanly.
	header := app.Find("id:sheet-header")
	hb := header.Bounds()
	headerStart, ok := ios.WindowPointForTest(header.ID, driver.Point{X: hb.Size.Width / 2, Y: hb.Size.Height / 2})
	if !ok {
		t.Fatal("sheet-header has no window coordinates")
	}
	if err := ios.NativeSwipeWindowForTest(headerStart, driver.Point{X: headerStart.X, Y: headerStart.Y + 420}); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(wait, func() bool {
		mu.Lock()
		d, r := dismissed, dismissReason
		mu.Unlock()
		return d && r == base.ReasonSwipe && !ios.SheetStateForTest().Presented
	})
}

func TestSheetEditorTouchSelectionHandleDragsWithoutDismiss(t *testing.T) {
	const wait = 10 * time.Second
	var (
		ref       editor.Ref
		opened    atomic.Bool
		mu        sync.Mutex
		dismissed bool
	)
	text := "alpha beta gamma delta\nsecond line of code here\nthird line of code here\nfourth line of code here\nfifth line of code here\n"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1},
			Children: []core.Node{
				base.Dialog{
					DefaultOpen:  true,
					Presentation: core.ModalPageSheet,
					PopupStyle:   core.Style{Width: core.Pct(100), Height: core.Pct(100), Padding: core.All(20)},
					OnOpen:       func() { opened.Store(true) },
					OnOpenChange: func(open bool, _ base.Reason) {
						if !open {
							mu.Lock()
							dismissed = true
							mu.Unlock()
						}
					},
					Children: []core.Node{
						editor.Editor{
							Ref:           &ref,
							DefaultValue:  text,
							ReadOnly:      true,
							NoLineNumbers: true,
							Style:         core.Style{FlexGrow: 1, FontSize: 20},
						},
					},
				},
			},
		}
	})

	onGraph := func(fn func()) {
		t.Helper()
		done := make(chan struct{})
		app.Post(func() {
			defer close(done)
			fn()
		})
		app.Settle()
		select {
		case <-done:
		case <-time.After(wait):
			t.Fatal("app goroutine did not run")
		}
	}
	primarySelection := func() editor.Selection {
		var s editor.Selection
		onGraph(func() {
			if sels := ref.Selections(); len(sels) > 0 {
				s = sels[len(sels)-1]
			}
		})
		return s
	}

	app.WaitUntil(wait, func() bool {
		return opened.Load() && ios.SheetStateForTest().Presented
	})
	app.WaitFor("id:editor-text", wait)
	app.Settle()

	edView := app.Find("id:editor-text")
	wordWin, ok := ios.WindowPointForTest(edView.ID, driver.Point{X: 90, Y: 14})
	if !ok {
		t.Fatal("editor-text has no window coordinates")
	}
	if err := ios.NativePressWindowForTest(wordWin, 750*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	app.WaitFor("id:selection-handle-start", wait)
	app.WaitFor("id:selection-handle-end", wait)
	app.Settle()

	initial := primarySelection()
	if initial.Anchor == initial.Head {
		t.Fatalf("long press inside pageSheet editor produced empty selection: %+v", initial)
	}

	handle := app.Find("id:selection-handle-end")
	hb := handle.Bounds()
	handleWin, ok := ios.WindowPointForTest(handle.ID, driver.Point{X: hb.Size.Width / 2, Y: hb.Size.Height - 6})
	if !ok {
		t.Fatal("selection-handle-end has no window coordinates")
	}

	initialOriginY := ios.SheetStateForTest().OriginY
	var maxShiftY float64
	stopPoll := make(chan struct{})
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		for {
			select {
			case <-stopPoll:
				return
			default:
				cur := ios.SheetStateForTest()
				mu.Lock()
				if cur.Presented && cur.OriginY-initialOriginY > maxShiftY {
					maxShiftY = cur.OriginY - initialOriginY
				}
				mu.Unlock()
				time.Sleep(8 * time.Millisecond)
			}
		}
	}()

	// Drag the end handle downward across multiple lines.
	targetWin := driver.Point{X: handleWin.X + 40, Y: handleWin.Y + 140}
	if err := ios.NativeDragWindowForTest([]driver.Point{handleWin, targetWin}, 0); err != nil {
		close(stopPoll)
		<-pollDone
		t.Fatal(err)
	}
	close(stopPoll)
	<-pollDone
	app.Settle()
	time.Sleep(250 * time.Millisecond)
	app.Settle()

	after := primarySelection()
	st := ios.SheetStateForTest()
	mu.Lock()
	gotDismissed := dismissed
	gotShiftY := maxShiftY
	mu.Unlock()

	if !st.Presented || gotDismissed {
		t.Fatalf("dragging editor selection handle dismissed the pageSheet: presented=%v dismissed=%v", st.Presented, gotDismissed)
	}
	if gotShiftY > 1 {
		t.Errorf("pageSheet shifted %.1fpt while dragging editor selection handle, want <= 1pt", gotShiftY)
	}
	if after.Head.Line <= initial.Head.Line {
		t.Fatalf("dragging selection-handle-end downward did not extend selection across lines: initial=%+v after=%+v", initial, after)
	}
	if st.ModalInPresentation {
		t.Errorf("isModalInPresentation remained true after selection handle drag ended")
	}
}

func TestSheetResponderPreservesNoCloseOnSwipe(t *testing.T) {
	const wait = 10 * time.Second
	var opened atomic.Bool
	var moves atomic.Int32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{FlexGrow: 1},
			Children: []core.Node{
				base.Dialog{
					DefaultOpen:    true,
					Presentation:   core.ModalPageSheet,
					NoCloseOnSwipe: true,
					PopupStyle:     core.Style{Width: core.Pct(100), Height: core.Pct(100), Padding: core.All(24)},
					OnOpen:         func() { opened.Store(true) },
					Children: []core.Node{
						core.View{
							TestID: "locked-pad",
							Style:  core.Style{Height: core.Pt(200), Background: core.RGB(0x2266cc)},
							Responder: &core.Responder{
								Claims: []core.TouchClaim{{}},
								Keep:   true,
								OnMove: func(core.ResponderEvent) { moves.Add(1) },
							},
						},
					},
				},
			},
		}
	})
	app.WaitUntil(wait, func() bool { return opened.Load() && ios.SheetStateForTest().Presented })
	app.WaitFor("id:locked-pad", wait)
	app.Settle()

	pad := app.Find("id:locked-pad")
	pb := pad.Bounds()
	startWin, ok := ios.WindowPointForTest(pad.ID, driver.Point{X: pb.Size.Width / 2, Y: pb.Size.Height / 2})
	if !ok {
		t.Fatal("locked-pad has no window coordinates")
	}
	if err := ios.NativeDragWindowForTest([]driver.Point{startWin, {X: startWin.X, Y: startWin.Y + 120}}, 0); err != nil {
		t.Fatal(err)
	}
	app.Settle()

	if moves.Load() == 0 {
		t.Fatal("responder inside NoCloseOnSwipe sheet received no moves")
	}
	st := ios.SheetStateForTest()
	if !st.Presented {
		t.Fatal("NoCloseOnSwipe sheet unexpectedly dismissed")
	}
	if !st.ModalInPresentation {
		t.Fatal("NoCloseOnSwipe sheet lost isModalInPresentation=true after responder release")
	}
}

func TestSheetResponderUnmountMidDragRestoresSwipe(t *testing.T) {
	const wait = 10 * time.Second
	var (
		opened    atomic.Bool
		dismissed atomic.Bool
		showPad   *core.Signal[bool]
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		showPad = core.NewSignal(cx, true)
		return core.View{
			Style: core.Style{FlexGrow: 1},
			Children: []core.Node{
				base.Dialog{
					DefaultOpen:  true,
					Presentation: core.ModalPageSheet,
					PopupStyle:   core.Style{Width: core.Pct(100), Height: core.Pct(100), Padding: core.All(24)},
					OnOpen:       func() { opened.Store(true) },
					OnOpenChange: func(open bool, reason base.Reason) {
						if !open && reason == base.ReasonSwipe {
							dismissed.Store(true)
						}
					},
					Children: []core.Node{
						core.View{
							TestID: "unmount-header",
							Style:  core.Style{Height: core.Pt(80), Background: core.RGB(0xeeeeee)},
						},
						core.Show{
							When: showPad.Get,
							Then: func(*core.Scope) core.Node {
								return core.View{
									TestID: "ephemeral-pad",
									Style:  core.Style{Height: core.Pt(200), Background: core.RGB(0xcc4422)},
									Responder: &core.Responder{
										Claims: []core.TouchClaim{{}},
										Keep:   true,
										OnMove: func(core.ResponderEvent) { showPad.Set(false) },
									},
								}
							},
						},
					},
				},
			},
		}
	})
	app.WaitUntil(wait, func() bool { return opened.Load() && ios.SheetStateForTest().Presented })
	app.WaitFor("id:ephemeral-pad", wait)
	app.Settle()

	pad := app.Find("id:ephemeral-pad")
	pb := pad.Bounds()
	startWin, ok := ios.WindowPointForTest(pad.ID, driver.Point{X: pb.Size.Width / 2, Y: pb.Size.Height / 2})
	if !ok {
		t.Fatal("ephemeral-pad has no window coordinates")
	}
	if err := ios.NativeDragWindowForTest([]driver.Point{startWin, {X: startWin.X, Y: startWin.Y + 120}}, 0); err != nil {
		t.Fatal(err)
	}
	app.Settle()

	st := ios.SheetStateForTest()
	if !st.Presented || dismissed.Load() {
		t.Fatalf("sheet dismissed unexpectedly on mid-drag unmount: presented=%v dismissed=%v", st.Presented, dismissed.Load())
	}
	if st.ModalInPresentation {
		t.Fatal("isModalInPresentation remained true after responder unmounted mid-drag")
	}

	// Confirm swipe-to-dismiss works again after mid-drag unmount cleanup.
	header := app.Find("id:unmount-header")
	hb := header.Bounds()
	headerStart, ok := ios.WindowPointForTest(header.ID, driver.Point{X: hb.Size.Width / 2, Y: hb.Size.Height / 2})
	if !ok {
		t.Fatal("unmount-header has no window coordinates")
	}
	if err := ios.NativeSwipeWindowForTest(headerStart, driver.Point{X: headerStart.X, Y: headerStart.Y + 420}); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(wait, func() bool { return dismissed.Load() && !ios.SheetStateForTest().Presented })
}
