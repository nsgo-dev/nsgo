package nsgotest_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestPredictiveBackBottomSheetAndEdgeDrawer(t *testing.T) {
	var sheetOpen, drawerOpen *core.Signal[bool]
	var sheetProgress, drawerOffset *core.Signal[core.Points]
	var phases []core.BackProgress
	var sheetDismissed, drawerDismissed int

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sheetOpen = core.NewSignal(cx, true)
		drawerOpen = core.NewSignal(cx, false)
		sheetProgress = core.NewSignal[core.Points](cx, 0)
		drawerOffset = core.NewSignal[core.Points](cx, 0)

		// Edge drawer moves left or right depending on the swipe's starting edge.
		cx.OnBackPressWith(func() bool {
			drawerDismissed++
			drawerOpen.Set(false)
			drawerOffset.Set(0)
			return true
		}, core.BackOptions{
			Takes: drawerOpen.Get,
			OnProgress: func(p core.BackProgress) {
				phases = append(phases, p)
				dir := core.Points(1)
				if p.Edge == core.BackEdgeRight {
					dir = -1
				}
				switch p.Phase {
				case core.BackGestureStart, core.BackGestureMove:
					drawerOffset.Set(dir * core.Points(p.Progress) * 200)
				case core.BackGestureCancel:
					drawerOffset.Set(0)
				case core.BackGestureFinish:
					drawerOffset.Set(dir * 200)
				}
			},
		})

		// Bottom sheet moves vertically as the user swipes back in both directions.
		cx.OnBackPressWith(func() bool {
			sheetDismissed++
			sheetOpen.Set(false)
			sheetProgress.Set(0)
			return true
		}, core.BackOptions{
			Takes: sheetOpen.Get,
			OnProgress: func(p core.BackProgress) {
				phases = append(phases, p)
				switch p.Phase {
				case core.BackGestureStart, core.BackGestureMove:
					sheetProgress.Set(core.Points(p.Progress) * 300)
				case core.BackGestureCancel:
					sheetProgress.Set(0)
				case core.BackGestureFinish:
					sheetProgress.Set(300)
				}
			},
		})

		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.Show{When: sheetOpen.Get, Then: func(*core.Scope) core.Node {
				return core.View{
					TestID: "sheet",
					StyleFunc: func() core.Style {
						return core.Style{
							Height:    core.Pt(300),
							Transform: core.Transform{TranslateY: sheetProgress.Get()},
						}
					},
				}
			}},
			core.Show{When: drawerOpen.Get, Then: func(*core.Scope) core.Node {
				return core.View{
					TestID: "drawer",
					StyleFunc: func() core.Style {
						return core.Style{
							Width:     core.Pt(200),
							Height:    core.Pt(400),
							Transform: core.Transform{TranslateX: drawerOffset.Get()},
						}
					},
				}
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	// 1. Bottom sheet follows the finger forward and backward, keeping right edge; cancel restores without dismissing.
	g := app.StartBack(core.BackEdgeRight, 0.1)
	if ty := app.Find("id:sheet").Style.Transform.TranslateY; ty != 30 {
		t.Fatalf("sheet TranslateY at 0.1 = %v, want 30", ty)
	}
	g.Progress(0.6)
	if ty := app.Find("id:sheet").Style.Transform.TranslateY; ty != 180 {
		t.Fatalf("sheet TranslateY at 0.6 = %v, want 180", ty)
	}
	g.Progress(0.25)
	if ty := app.Find("id:sheet").Style.Transform.TranslateY; ty != 75 {
		t.Fatalf("sheet TranslateY at 0.25 = %v, want 75", ty)
	}
	g.Cancel()
	if !app.Exists("id:sheet") {
		t.Fatal("sheet closed on cancel")
	}
	if ty := app.Find("id:sheet").Style.Transform.TranslateY; ty != 0 {
		t.Fatalf("sheet TranslateY after cancel = %v, want 0", ty)
	}
	if sheetDismissed != 0 {
		t.Fatalf("sheetDismissed after cancel = %d, want 0", sheetDismissed)
	}
	for i, p := range phases {
		if p.Edge != core.BackEdgeRight {
			t.Fatalf("phase[%d].Edge = %v, want right", i, p.Edge)
		}
	}

	// 2. Completing the gesture delivers BackGestureFinish followed by exactly one dismiss.
	phases = nil
	g = app.StartBack(core.BackEdgeLeft, 0)
	g.Progress(0.8)
	g.Finish()
	if app.Exists("id:sheet") {
		t.Fatal("sheet still open after finish")
	}
	if sheetDismissed != 1 {
		t.Fatalf("sheetDismissed after finish = %d, want 1", sheetDismissed)
	}
	wantPhases := []core.BackProgress{
		{Edge: core.BackEdgeLeft, Progress: 0, Phase: core.BackGestureStart},
		{Edge: core.BackEdgeLeft, Progress: 0.8, Phase: core.BackGestureMove},
		{Edge: core.BackEdgeLeft, Progress: 1, Phase: core.BackGestureFinish},
	}
	if !slices.Equal(phases, wantPhases) {
		t.Fatalf("finish phases = %+v, want %+v", phases, wantPhases)
	}

	// 3. Edge drawer uses the starting edge to determine horizontal direction.
	app.Post(func() { drawerOpen.Set(true) })
	app.Settle()

	g = app.StartBack(core.BackEdgeLeft, 0.5)
	if tx := app.Find("id:drawer").Style.Transform.TranslateX; tx != 100 {
		t.Fatalf("drawer TranslateX from left at 0.5 = %v, want 100", tx)
	}
	g.Cancel()

	g = app.StartBack(core.BackEdgeRight, 0.5)
	if tx := app.Find("id:drawer").Style.Transform.TranslateX; tx != -100 {
		t.Fatalf("drawer TranslateX from right at 0.5 = %v, want -100", tx)
	}
	g.Finish()
	if app.Exists("id:drawer") || drawerDismissed != 1 {
		t.Fatalf("drawer after finish: exists=%v dismissed=%d, want false/1", app.Exists("id:drawer"), drawerDismissed)
	}
}

func TestPredictiveBackModalOwnershipAndStackFallback(t *testing.T) {
	var sheetOpen, modalOpen, showDetail *core.Signal[bool]
	var sheetUpdates []core.BackProgress
	var modalClosed, sheetBacks int

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sheetOpen = core.NewSignal(cx, true)
		modalOpen = core.NewSignal(cx, false)
		showDetail = core.NewSignal(cx, true)

		cx.OnBackPressWith(func() bool {
			sheetBacks++
			sheetOpen.Set(false)
			return true
		}, core.BackOptions{
			Takes:      sheetOpen.Get,
			OnProgress: func(p core.BackProgress) { sheetUpdates = append(sheetUpdates, p) },
		})

		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.Stack{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Screen{TestID: "home", Children: []core.Node{core.Text{Content: "Home"}}},
				core.Show{When: showDetail.Get, Then: func(*core.Scope) core.Node {
					return core.Screen{
						TestID:      "detail",
						OnBackPress: func() { showDetail.Set(false) },
						Children:    []core.Node{core.Text{Content: "Detail"}},
					}
				}},
			}},
			core.Show{When: modalOpen.Get, Then: func(*core.Scope) core.Node {
				return core.Modal{
					TestID:         "dialog",
					OnRequestClose: func(string) { modalClosed++; modalOpen.Set(false) },
					Children:       []core.Node{core.Text{Content: "Dialog"}},
				}
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	// 1. While the custom progress handler owns the gesture, the stack does NOT animate a second preview.
	g := app.StartBack(core.BackEdgeLeft, 0.2)
	if bp := app.BackPreview(); bp.Moving != 0 || bp.Uncovered != 0 || bp.Scrim != 0 {
		t.Fatalf("BackPreview while custom handler active = %+v, want zero", bp)
	}
	g.Progress(0.5)
	g.Cancel()
	if len(sheetUpdates) != 3 || !app.Exists("text:Detail") {
		t.Fatalf("sheetUpdates=%+v detailExists=%v, want 3 updates and detail kept", sheetUpdates, app.Exists("text:Detail"))
	}

	// 2. A modal taking back prevents updates from reaching the page's sheet handler behind it.
	sheetUpdates = nil
	app.Post(func() { modalOpen.Set(true) })
	app.Settle()

	g = app.StartBack(core.BackEdgeRight, 0.3)
	if bp := app.BackPreview(); bp.Moving != 0 {
		t.Fatalf("BackPreview under modal = %+v, want zero", bp)
	}
	g.Progress(0.7)
	g.Finish()
	if len(sheetUpdates) != 0 {
		t.Fatalf("sheet behind modal received updates: %+v", sheetUpdates)
	}
	if modalClosed != 1 || sheetBacks != 0 || !app.Exists("text:Detail") {
		t.Fatalf("after modal back: modalClosed=%d sheetBacks=%d detailExists=%v", modalClosed, sheetBacks, app.Exists("text:Detail"))
	}

	// 3. Plain back button dismisses the sheet in one step without calling OnProgress.
	app.Back()
	if len(sheetUpdates) != 0 || sheetBacks != 1 {
		t.Fatalf("after plain Back(): sheetUpdates=%+v sheetBacks=%d, want empty / 1", sheetUpdates, sheetBacks)
	}

	// 4. Once no custom progress handler is active, the stack's built-in page preview works as before.
	g = app.StartBack(core.BackEdgeLeft, 0.2)
	if bp := app.BackPreview(); bp.Moving == 0 {
		t.Fatalf("BackPreview for stack screen = %+v, want non-zero Moving", bp)
	}
	g.Progress(0.5)
	g.Finish()
	if app.Exists("text:Detail") {
		t.Fatal("detail screen still shown after stack back preview finished")
	}
	if !app.Exists("text:Home") {
		t.Fatal("home screen not shown after detail popped")
	}
}
