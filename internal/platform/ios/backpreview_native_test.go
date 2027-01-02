//go:build ios && !tvos && nsgotest

package ios_test

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func waitBackPreviewIdle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := ios.BackPreviewStateForTest()
		if !st.Active && !st.Settling {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	st := ios.BackPreviewStateForTest()
	t.Fatalf("back preview stayed busy: active=%v settling=%v progress=%v", st.Active, st.Settling, st.Progress)
}

func edgePoint(t *testing.T, app *nsgotest.App, testID string, x, fracY driver.Points) driver.Point {
	t.Helper()
	node := app.Find("id:" + testID)
	b := node.Bounds()
	p, ok := ios.WindowPointForTest(node.ID, driver.Point{X: x, Y: b.Size.Height * fracY})
	if !ok {
		t.Fatalf("%s has no window coordinates", testID)
	}
	return p
}

// Interactive edge swipe moves BackOptions.Preview layers smoothly, cancels
// cleanly back to rest when released below halfway, and commits via Previewed
// when swiped past halfway.
func TestBackPreviewSwipeMovesCancelsAndCommits(t *testing.T) {
	var (
		mu        sync.Mutex
		previewed int
		backs     int
		open      *core.Signal[bool]
		belowRef  = new(core.Ref)
		scrimRef  = new(core.Ref)
		pageRef   = new(core.Ref)
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		cx.OnBackPressWith(func() bool {
			mu.Lock()
			backs++
			mu.Unlock()
			open.Set(false)
			return true
		}, core.BackOptions{
			Preview: func() (moving, uncovered, scrim *core.Ref) {
				if !open.GetUntracked() {
					return nil, nil, nil
				}
				return pageRef, belowRef, scrimRef
			},
			Previewed: func() {
				mu.Lock()
				previewed++
				mu.Unlock()
				open.Set(false)
			},
			Takes: open.Get,
		})
		return core.View{
			TestID: "root",
			Style:  core.Style{FlexGrow: 1, Background: core.RGB(0x111111)},
			Children: []core.Node{
				core.View{
					TestID: "below",
					Ref:    belowRef,
					StyleFunc: func() core.Style {
						tx := core.Points(0)
						if open.Get() {
							tx = -90
						}
						return core.Style{
							Position:   core.Absolute,
							Top:        core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(0),
							Left:       core.Pt(0),
							Background: core.RGB(0x224466),
							Transform:  core.Transform{TranslateX: tx},
						}
					},
				},
				core.Show{When: open.Get, Then: func(_ *core.Scope) core.Node {
					return core.View{
						TestID: "scrim",
						Ref:    scrimRef,
						Style: core.Style{
							Position:   core.Absolute,
							Top:        core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(0),
							Left:       core.Pt(0),
							Background: core.RGB(0x000000),
							Opacity:    core.Alpha(0.4),
						},
					}
				}},
				core.Show{When: open.Get, Then: func(_ *core.Scope) core.Node {
					return core.View{
						TestID: "page",
						Ref:    pageRef,
						Style: core.Style{
							Position:   core.Absolute,
							Top:        core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(0),
							Left:       core.Pt(0),
							Background: core.RGB(0xeeeeee),
						},
					}
				}},
			},
		}
	})
	app.Settle()

	bp := ios.BackPreviewStateForTest()
	if !bp.HasRecognizer || !bp.Enabled || bp.Edges != 2 {
		t.Fatalf("initial back preview state = %+v, want HasRecognizer=true Enabled=true Edges=2 (UIRectEdgeLeft)", bp)
	}

	rootNode := app.Find("id:root")
	width := rootNode.Bounds().Size.Width
	pageID := app.Find("id:page").ID
	belowID := app.Find("id:below").ID
	scrimID := app.Find("id:scrim").ID

	// 1. Short edge drag (~28% width) held steady and released -> moves layers live, then cancels cleanly.
	var midPage, midBelow, midScrim ios.LayerVisualForTest
	var midState ios.BackPreviewProbeForTest
	start := edgePoint(t, app, "root", 2, 0.5)
	shortEnd := edgePoint(t, app, "root", width*0.28, 0.5)
	if err := ios.NativeDragHoldSampleForTest(start, shortEnd, func() {
		midState = ios.BackPreviewStateForTest()
		midPage = ios.ReadLayerVisualForTest(pageID)
		midBelow = ios.ReadLayerVisualForTest(belowID)
		midScrim = ios.ReadLayerVisualForTest(scrimID)
	}); err != nil {
		t.Fatalf("short drag: %v", err)
	}
	waitBackPreviewIdle(t)
	app.Settle()

	if !midState.Active || midState.Progress <= 0.1 || midState.Progress >= 0.48 {
		t.Fatalf("mid-drag state = %+v, want active with progress in (0.1, 0.48)", midState)
	}
	if midPage.TranslateX <= 20 {
		t.Errorf("mid-drag moving TranslateX = %.1f, want > 20", midPage.TranslateX)
	}
	if midPage.ShadowOpacity <= 0 {
		t.Errorf("mid-drag moving ShadowOpacity = %.3f, want > 0", midPage.ShadowOpacity)
	}
	if midBelow.TranslateX <= -85 || midBelow.TranslateX >= -5 {
		t.Errorf("mid-drag uncovered TranslateX = %.1f, want partially restored between -85 and -5", midBelow.TranslateX)
	}
	if midScrim.Opacity >= 0.38 || midScrim.Opacity <= 0.05 {
		t.Errorf("mid-drag scrim Opacity = %.3f, want partially faded between 0.05 and 0.38", midScrim.Opacity)
	}

	mu.Lock()
	gotPreviewed, gotBacks := previewed, backs
	mu.Unlock()
	if gotPreviewed != 0 || gotBacks != 0 {
		t.Fatalf("cancelled swipe fired callbacks: previewed=%d backs=%d", gotPreviewed, gotBacks)
	}
	afterCancelPage := ios.ReadLayerVisualForTest(pageID)
	afterCancelBelow := ios.ReadLayerVisualForTest(belowID)
	afterCancelScrim := ios.ReadLayerVisualForTest(scrimID)
	if afterCancelPage.Hidden || math.Abs(afterCancelPage.TranslateX) > 1 || afterCancelPage.ShadowOpacity != 0 {
		t.Errorf("after cancel page = %+v, want visible TranslateX=0 ShadowOpacity=0", afterCancelPage)
	}
	if math.Abs(afterCancelBelow.TranslateX-(-90)) > 1 {
		t.Errorf("after cancel below TranslateX = %.1f, want -90", afterCancelBelow.TranslateX)
	}
	if math.Abs(float64(afterCancelScrim.Opacity)-0.4) > 0.02 {
		t.Errorf("after cancel scrim Opacity = %.3f, want 0.4", afterCancelScrim.Opacity)
	}

	// 2. Full edge swipe (>70% width) -> commits and runs Previewed (not OnBackPress).
	commitEnd := edgePoint(t, app, "root", width*0.75, 0.5)
	if err := ios.NativeSwipeWindowForTest(start, commitEnd); err != nil {
		t.Fatalf("commit swipe: %v", err)
	}
	waitBackPreviewIdle(t)
	app.Settle()

	mu.Lock()
	gotPreviewed, gotBacks = previewed, backs
	mu.Unlock()
	if gotPreviewed != 1 || gotBacks != 0 {
		t.Fatalf("committed swipe: previewed=%d backs=%d, want 1 and 0", gotPreviewed, gotBacks)
	}
	afterCommitBelow := ios.ReadLayerVisualForTest(belowID)
	if math.Abs(afterCommitBelow.TranslateX) > 1 {
		t.Errorf("after commit below TranslateX = %.1f, want 0", afterCommitBelow.TranslateX)
	}
	if bp := ios.BackPreviewStateForTest(); bp.Enabled {
		t.Errorf("back preview recognizer stayed enabled after Takes became false")
	}
}

// In RTL layouts, the leading edge flips to the right edge: swiping from the
// right edge leftward previews and commits, while swiping from the left edge
// does nothing.
func TestBackPreviewRTLEdgeDirection(t *testing.T) {
	var (
		mu        sync.Mutex
		previewed int
		open      *core.Signal[bool]
		belowRef  = new(core.Ref)
		pageRef   = new(core.Ref)
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetLocale("ar")
		open = core.NewSignal(cx, true)
		cx.OnBackPressWith(func() bool {
			open.Set(false)
			return true
		}, core.BackOptions{
			Preview: func() (moving, uncovered, scrim *core.Ref) {
				if !open.GetUntracked() {
					return nil, nil, nil
				}
				return pageRef, belowRef, nil
			},
			Previewed: func() {
				mu.Lock()
				previewed++
				mu.Unlock()
				open.Set(false)
			},
			Takes: open.Get,
		})
		return core.View{
			TestID: "rtl-root",
			Style:  core.Style{FlexGrow: 1, Background: core.RGB(0x111111)},
			Children: []core.Node{
				core.View{
					TestID: "rtl-below",
					Ref:    belowRef,
					Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0x224466)},
				},
				core.Show{When: open.Get, Then: func(_ *core.Scope) core.Node {
					return core.View{
						TestID: "rtl-page",
						Ref:    pageRef,
						Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0xeeeeee)},
					}
				}},
			},
		}
	})
	app.Settle()

	bp := ios.BackPreviewStateForTest()
	if !bp.HasRecognizer || !bp.Enabled || bp.Edges != 8 {
		t.Fatalf("RTL back preview state = %+v, want Enabled=true Edges=8 (UIRectEdgeRight)", bp)
	}

	width := app.Find("id:rtl-root").Bounds().Size.Width
	// Left-edge swipe must NOT trigger in RTL.
	leftStart := edgePoint(t, app, "rtl-root", 2, 0.5)
	leftEnd := edgePoint(t, app, "rtl-root", width*0.75, 0.5)
	if err := ios.NativeSwipeWindowForTest(leftStart, leftEnd); err != nil {
		t.Fatalf("left swipe in RTL: %v", err)
	}
	waitBackPreviewIdle(t)
	app.Settle()
	mu.Lock()
	afterLeft := previewed
	mu.Unlock()
	if afterLeft != 0 {
		t.Fatalf("left-edge swipe committed in RTL: previewed=%d", afterLeft)
	}

	// Right-edge swipe leftward commits in RTL.
	rightStart := edgePoint(t, app, "rtl-root", width-2, 0.5)
	rightEnd := edgePoint(t, app, "rtl-root", width*0.20, 0.5)
	if err := ios.NativeSwipeWindowForTest(rightStart, rightEnd); err != nil {
		t.Fatalf("right swipe in RTL: %v", err)
	}
	waitBackPreviewIdle(t)
	app.Settle()
	mu.Lock()
	afterRight := previewed
	mu.Unlock()
	if afterRight != 1 {
		t.Fatalf("right-edge swipe in RTL: previewed=%d, want 1", afterRight)
	}
}

// An OnBackPress-only handler (without BackOptions.Preview) leaves the edge
// preview recognizer disabled so edge drags reach horizontal scrolls normally.
func TestBackPreviewDisabledForOnBackPressOnly(t *testing.T) {
	var (
		mu      sync.Mutex
		backs   int
		scrollX core.Points
		hRef    = new(core.Ref)
		rootCx  *core.Scope
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rootCx = cx
		cx.OnBackPress(func() bool {
			mu.Lock()
			backs++
			mu.Unlock()
			return true
		})
		var cards []core.Node
		for range 8 {
			cards = append(cards, core.View{Style: core.Style{Width: core.Pt(160), Height: core.Pt(200), Background: core.RGB(0x335577)}})
		}
		return core.View{
			TestID: "plain-root",
			Style:  core.Style{FlexGrow: 1, JustifyContent: core.JustifyCenter},
			Children: []core.Node{
				core.Scroll{
					TestID:     "plain-hscroll",
					Ref:        hRef,
					Horizontal: true,
					OnScroll: func(e core.ScrollEvent) {
						mu.Lock()
						scrollX = e.Offset.X
						mu.Unlock()
					},
					Style:    core.Style{Height: core.Pt(220)},
					Children: []core.Node{core.HStack(core.Style{Gap: 12}, cards...)},
				},
			},
		}
	})
	app.Settle()

	if bp := ios.BackPreviewStateForTest(); bp.Enabled {
		t.Fatalf("recognizer enabled for OnBackPress-only handler: %+v", bp)
	}

	rootCx.Post(func() { hRef.ScrollTo(core.Point{X: 300}, false) })
	time.Sleep(100 * time.Millisecond)
	app.Settle()

	// Swipe right from the very left edge inside the horizontal scroll: must scroll, not fire back.
	width := app.Find("id:plain-hscroll").Bounds().Size.Width
	start := edgePoint(t, app, "plain-hscroll", 4, 0.5)
	end := edgePoint(t, app, "plain-hscroll", width*0.75, 0.5)
	if err := ios.NativeSwipeWindowForTest(start, end); err != nil {
		t.Fatalf("edge swipe on hscroll: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	app.Settle()

	mu.Lock()
	gotBacks, gotX := backs, scrollX
	mu.Unlock()
	if gotBacks != 0 {
		t.Fatalf("OnBackPress-only fired %d times on edge swipe", gotBacks)
	}
	if gotX >= 250 {
		t.Fatalf("horizontal scroll did not scroll from left edge: offsetX=%.1f", gotX)
	}
}

// An active BackOptions.Preview layer on top of a core.Stack takes the edge
// swipe first without popping the stack; once dismissed, the next edge swipe
// pops the stack through UINavigationController as usual.
func TestBackPreviewCoexistsWithCoreStack(t *testing.T) {
	var (
		mu             sync.Mutex
		layerPreviewed int
		layerOpen      *core.Signal[bool]
		belowRef       = new(core.Ref)
		layerRef       = new(core.Ref)
	)
	na := startNav(t, func(cx *core.Scope, route string, p *base.NavPage) {
		if route != "Details" {
			return
		}
		layerOpen = core.NewSignal(cx, true)
		cx.OnBackPressWith(func() bool {
			layerOpen.Set(false)
			return true
		}, core.BackOptions{
			Preview: func() (moving, uncovered, scrim *core.Ref) {
				if !layerOpen.GetUntracked() {
					return nil, nil, nil
				}
				return layerRef, belowRef, nil
			},
			Previewed: func() {
				mu.Lock()
				layerPreviewed++
				mu.Unlock()
				layerOpen.Set(false)
			},
			Takes: layerOpen.Get,
		})
		p.Children = []core.Node{
			core.View{
				TestID: "stack-detail-host",
				Style:  core.Style{FlexGrow: 1},
				Children: []core.Node{
					core.View{
						TestID: "stack-below",
						Ref:    belowRef,
						Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0x223344)},
					},
					core.Show{When: layerOpen.Get, Then: func(_ *core.Scope) core.Node {
						return core.View{
							TestID: "stack-layer",
							Ref:    layerRef,
							Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0xdddddd)},
						}
					}},
				},
			},
		}
	})
	na.do(func() { na.nav.Push("Details") })
	na.rest(t, "Home", "Details")

	width := na.App.Find("id:stack-detail-host").Bounds().Size.Width
	start := edgePoint(t, na.App, "stack-detail-host", 2, 0.5)
	end := edgePoint(t, na.App, "stack-detail-host", width*0.75, 0.5)

	// First edge swipe dismisses the custom layer without popping Details.
	if err := ios.NativeSwipeWindowForTest(start, end); err != nil {
		t.Fatalf("first edge swipe: %v", err)
	}
	waitBackPreviewIdle(t)
	na.Settle()
	mu.Lock()
	gotLayer := layerPreviewed
	mu.Unlock()
	if gotLayer != 1 {
		t.Fatalf("custom layer previewed = %d, want 1", gotLayer)
	}
	na.rest(t, "Home", "Details")

	// Second edge swipe pops Details -> Home natively via UINavigationController.
	if err := ios.NativeSwipeWindowForTest(start, end); err != nil {
		t.Fatalf("second edge swipe: %v", err)
	}
	na.rest(t, "Home")
}

// Unmounting the moving view mid-gesture immediately cleans up and restores
// the uncovered layer and scrim so neither is left stuck off-screen or dimmed.
func TestBackPreviewUnmountMidGestureRestoresViews(t *testing.T) {
	var (
		open     *core.Signal[bool]
		belowRef = new(core.Ref)
		scrimRef = new(core.Ref)
		pageRef  = new(core.Ref)
		rootCx   *core.Scope
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rootCx = cx
		open = core.NewSignal(cx, true)
		cx.OnBackPressWith(func() bool {
			open.Set(false)
			return true
		}, core.BackOptions{
			Preview: func() (moving, uncovered, scrim *core.Ref) {
				if !open.GetUntracked() {
					return nil, nil, nil
				}
				return pageRef, belowRef, scrimRef
			},
			Previewed: func() { open.Set(false) },
			Takes:     open.Get,
		})
		return core.View{
			TestID: "unmount-root",
			Style:  core.Style{FlexGrow: 1},
			Children: []core.Node{
				core.View{
					TestID: "unmount-below",
					Ref:    belowRef,
					Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0x224466)},
				},
				core.View{
					TestID: "unmount-scrim",
					Ref:    scrimRef,
					Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0x000000), Opacity: core.Alpha(0.5)},
				},
				core.Show{When: open.Get, Then: func(_ *core.Scope) core.Node {
					return core.View{
						TestID: "unmount-page",
						Ref:    pageRef,
						Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0), Background: core.RGB(0xeeeeee)},
					}
				}},
			},
		}
	})
	app.Settle()

	width := app.Find("id:unmount-root").Bounds().Size.Width
	belowID := app.Find("id:unmount-below").ID
	scrimID := app.Find("id:unmount-scrim").ID
	start := edgePoint(t, app, "unmount-root", 2, 0.5)
	mid := edgePoint(t, app, "unmount-root", width*0.35, 0.5)

	if err := ios.NativeDragHoldSampleForTest(start, mid, func() {
		rootCx.Post(func() { open.Set(false) })
		app.Settle()
	}); err != nil {
		t.Fatalf("drag with unmount: %v", err)
	}
	waitBackPreviewIdle(t)
	app.Settle()

	belowVis := ios.ReadLayerVisualForTest(belowID)
	scrimVis := ios.ReadLayerVisualForTest(scrimID)
	if math.Abs(belowVis.TranslateX) > 1 {
		t.Errorf("below TranslateX after mid-gesture unmount = %.1f, want 0", belowVis.TranslateX)
	}
	if math.Abs(float64(scrimVis.Opacity)-0.5) > 0.02 {
		t.Errorf("scrim Opacity after mid-gesture unmount = %.3f, want 0.5", scrimVis.Opacity)
	}
}
