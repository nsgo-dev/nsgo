//go:build ios && nsgotest

package ios_test

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func boundsCenter(b core.Bounds) core.Point {
	return core.Point{X: b.Origin.X + b.Size.Width/2, Y: b.Origin.Y + b.Size.Height/2}
}

func distPoints(a, b core.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}

func TestSelectionAreaTransformedAndZoomedTextNative(t *testing.T) {
	if ios.OnTVForTest() {
		t.Skip("iOS touch selection")
	}
	const wait = 10 * time.Second
	line := func(id, s string) core.Node {
		return core.Text{
			TestID:  id,
			Content: s,
			Style:   core.Style{FontSize: 16, LineHeight: 20, AlignSelf: core.AlignStart, FlexShrink: core.NoShrink},
		}
	}
	at := func(x, y, w, h core.Points, tr core.Transform) core.Style {
		return core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(y), Width: core.Pt(w), Height: core.Pt(h), Transform: tr}
	}
	mark := func(id string, x, y core.Points) core.Node {
		return core.View{TestID: id, PointerEvents: core.PointerEventsNone, Style: at(x, y, 4, 4, core.Transform{})}
	}
	makeLines := func() []core.Node {
		return []core.Node{
			core.View{
				Style: core.Style{Width: core.Pt(160), Height: core.Pt(60), FlexShrink: core.NoShrink},
				Children: []core.Node{
					line("line1", "alpha beta gamma"),
					line("line2", "delta epsilon zeta"),
					mark("alpha-mark", 16, 8),
				},
			},
		}
	}

	var scroll core.Ref
	cases := []struct {
		name   string
		area   func(core.View) core.Node
		ready  func()
		offTap core.Point
	}{
		{
			name: "scaled inside",
			area: func(v core.View) core.Node {
				v.Style = at(0, 80, 380, 500, core.Transform{})
				v.Children = []core.Node{
					core.View{Style: at(110, 120, 160, 60, core.Transform{Scale: 2}), Children: makeLines()},
				}
				return v
			},
			offTap: core.Point{X: 20, Y: 520},
		},
		{
			name: "turned 30 inside",
			area: func(v core.View) core.Node {
				v.Style = at(0, 80, 380, 500, core.Transform{})
				v.Children = []core.Node{
					core.View{Style: at(110, 160, 160, 60, core.Transform{Rotate: 30}), Children: makeLines()},
				}
				return v
			},
			offTap: core.Point{X: 20, Y: 520},
		},
		{
			name: "turned 90 inside",
			area: func(v core.View) core.Node {
				v.Style = at(0, 80, 380, 500, core.Transform{})
				v.Children = []core.Node{
					core.View{Style: at(110, 160, 160, 60, core.Transform{Rotate: 90}), Children: makeLines()},
				}
				return v
			},
			offTap: core.Point{X: 20, Y: 520},
		},
		{
			name: "zoomed inside",
			area: func(v core.View) core.Node {
				v.Style = at(0, 80, 380, 500, core.Transform{})
				v.Children = []core.Node{
					core.Scroll{
						Ref: &scroll, MinZoomScale: 1, MaxZoomScale: 3,
						Style:    at(10, 20, 360, 260, core.Transform{}),
						Children: makeLines(),
					},
				}
				return v
			},
			ready:  func() { scroll.ZoomTo(2, nil, false); scroll.ScrollTo(core.Point{}, false) },
			offTap: core.Point{X: 20, Y: 520},
		},
		{
			name: "scaled in a scrolled view",
			area: func(v core.View) core.Node {
				v.Style = at(0, 80, 380, 500, core.Transform{})
				v.Children = []core.Node{
					core.Scroll{
						Ref:   &scroll,
						Style: core.Style{FlexGrow: 1},
						Children: []core.Node{
							core.View{Style: core.Style{Height: core.Pt(300), FlexShrink: core.NoShrink}},
							core.View{Style: core.Style{Margin: core.Edges{Left: 90}, Width: core.Pt(160), Height: core.Pt(60), FlexShrink: core.NoShrink, Transform: core.Transform{Scale: 1.5}}, Children: makeLines()},
							core.View{Style: core.Style{Height: core.Pt(600), FlexShrink: core.NoShrink}},
						},
					},
				}
				return v
			},
			ready:  func() { scroll.ScrollTo(core.Point{Y: 200}, false) },
			offTap: core.Point{X: 20, Y: 520},
		},
		{
			name: "scaled around",
			area: func(v core.View) core.Node {
				v.Style = core.Style{FlexGrow: 1}
				v.Children = makeLines()
				return core.View{Style: at(110, 200, 160, 60, core.Transform{Scale: 2}), Children: []core.Node{v}}
			},
			offTap: core.Point{X: 20, Y: 520},
		},
	}

	var mu sync.Mutex
	var selected string
	getSelected := func() string {
		mu.Lock()
		defer mu.Unlock()
		return selected
	}
	setSelected := func(s string) {
		mu.Lock()
		selected = s
		mu.Unlock()
	}

	var caseIdx *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		caseIdx = core.NewSignal(cx, 0)
		return core.View{
			TestID:  "root",
			Style:   core.Style{FlexGrow: 1},
			OnPress: func(core.PressEvent) {},
			Children: []core.Node{
				core.Dynamic(func(*core.Scope) core.Node {
					tc := cases[caseIdx.Get()]
					return tc.area(core.View{
						TestID:     "area",
						Selectable: true,
						OnTextSelection: func(s core.TextSelection) {
							setSelected(s.Text)
						},
					})
				}),
			},
		}
	})

	for idx, tc := range cases {
		t.Logf("=== case %d: %s ===", idx, tc.name)
		setSelected("")
		app.Post(func() { caseIdx.Set(idx) })
		app.Settle()
		if tc.ready != nil {
			app.Post(tc.ready)
			app.Settle()
		}

		line1 := app.Find("id:line1")
		line2 := app.Find("id:line2")

		drawnWord := func(id core.NodeID, content, word string) (box core.Bounds, startMid, endMid core.Point) {
			t.Helper()
			pos := strings.Index(content, word)
			if pos < 0 {
				t.Fatalf("[%s] word %q not in %q", tc.name, word, content)
			}
			var ok bool
			box, startMid, endMid, ok = ios.NativeTextWordBoundsInSurfaceForTest(id, pos, pos+len(word))
			if !ok {
				t.Fatalf("[%s] no drawn bounds for %q", tc.name, word)
			}
			return box, startMid, endMid
		}

		clearSelection := func() {
			t.Helper()
			if getSelected() == "" {
				return
			}
			app.PressAt("id:root", tc.offTap)
			app.WaitUntil(wait, func() bool { return getSelected() == "" })
		}

		// 1. Long press on drawn words selects the exact word under the finger.
		for _, w := range []struct {
			id      core.NodeID
			content string
			word    string
		}{
			{line1.ID, "alpha beta gamma", "alpha"},
			{line1.ID, "alpha beta gamma", "gamma"},
			{line2.ID, "delta epsilon zeta", "epsilon"},
			{line1.ID, "alpha beta gamma", "beta"},
		} {
			clearSelection()
			box, _, _ := drawnWord(w.id, w.content, w.word)
			app.LongPressAt("id:root", boundsCenter(box))
			app.WaitUntil(wait, func() bool { return getSelected() != "" })
			if got := getSelected(); got != w.word {
				t.Fatalf("[%s] long press on drawn %q at %v selected %q", tc.name, w.word, boundsCenter(box), got)
			}
		}

		// 2. Handles and edit menu stand at the drawn "beta" text.
		betaBox, betaStart, betaEnd := drawnWord(line1.ID, "alpha beta gamma", "beta")
		var startHandle, endHandle core.Bounds
		app.WaitUntil(wait, func() bool {
			var ok0, ok1 bool
			startHandle, ok0 = ios.NativeSelectionHandleBoundsForTest(false)
			endHandle, ok1 = ios.NativeSelectionHandleBoundsForTest(true)
			return ok0 && ok1
		})
		if d := distPoints(boundsCenter(startHandle), betaStart); d > 6 {
			t.Fatalf("[%s] start handle center %v too far from drawn start caret %v (dist=%.1f)", tc.name, boundsCenter(startHandle), betaStart, d)
		}
		if d := distPoints(boundsCenter(endHandle), betaEnd); d > 6 {
			t.Fatalf("[%s] end handle center %v too far from drawn end caret %v (dist=%.1f)", tc.name, boundsCenter(endHandle), betaEnd, d)
		}
		menuRect, ok := ios.NativeSelectionMenuRectForTest()
		if !ok {
			t.Fatalf("[%s] missing selection menu rect", tc.name)
		}
		if d := distPoints(boundsCenter(menuRect), boundsCenter(betaBox)); d > 6 {
			t.Fatalf("[%s] edit menu rect %v center %v too far from drawn beta %v (dist=%.1f)", tc.name, menuRect, boundsCenter(menuRect), betaBox, d)
		}

		// 3. Dragging the end handle across drawn "gamma" extends selection and moves the loupe over the drawn text.
		// Extend the drag slightly past gammaEnd along the line axis to account for UIPanGestureRecognizer's touch slop.
		gammaBox, _, gammaEnd := drawnWord(line1.ID, "alpha beta gamma", "gamma")
		dragStart := boundsCenter(endHandle)
		dx, dy := float64(gammaEnd.X-dragStart.X), float64(gammaEnd.Y-dragStart.Y)
		dist := math.Hypot(dx, dy)
		const panSlopPad = 24
		dragDelta := core.Point{
			X: core.Points(dx + dx/dist*panSlopPad),
			Y: core.Points(dy + dy/dist*panSlopPad),
		}
		var stopLoupe func() ios.NativeLoupeTrace
		if ios.NativeLoupeAvailableForTest() {
			stopLoupe = ios.RecordNativeLoupeForTest()
		}
		app.DragAt("id:root", dragStart, dragDelta)
		if stopLoupe != nil {
			app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
			trace := stopLoupe()
			if trace.Began == 0 || trace.Moved == 0 || trace.Ended == 0 {
				t.Fatalf("[%s] handle drag did not drive loupe: %+v", tc.name, trace)
			}
			if d := distPoints(boundsCenter(trace.LastCaret), gammaEnd); d > 10 {
				t.Fatalf("[%s] loupe caret %v too far from drawn gamma end %v (dist=%.1f)", tc.name, trace.LastCaret, gammaEnd, d)
			}
		}
		app.Settle()
		if got := getSelected(); got != "beta gamma" {
			t.Fatalf("[%s] handle drag to drawn gamma selected %q, want %q", tc.name, got, "beta gamma")
		}

		// 4. Tap on the drawn selection keeps it; tap off clears it.
		app.PressAt("id:root", boundsCenter(gammaBox))
		app.Settle()
		if got := getSelected(); got != "beta gamma" {
			t.Fatalf("[%s] tap on drawn selection cleared or changed it to %q", tc.name, got)
		}
		clearSelection()

		// 5. Long-press sweep from drawn "alpha" to drawn "epsilon" selects across both lines.
		sweepFrom, ok := ios.NativeTextPointInSurfaceForTest(line1.ID, core.Point{X: 18, Y: 10})
		if !ok {
			t.Fatalf("[%s] no drawn point for alpha-mark", tc.name)
		}
		epsBox, _, _ := drawnWord(line2.ID, "delta epsilon zeta", "epsilon")
		sweepTo := boundsCenter(epsBox)
		var stopSweepLoupe func() ios.NativeLoupeTrace
		if ios.NativeLoupeAvailableForTest() {
			stopSweepLoupe = ios.RecordNativeLoupeForTest()
		}
		app.LongPressDrag("id:alpha-mark", core.Point{X: sweepTo.X - sweepFrom.X, Y: sweepTo.Y - sweepFrom.Y})
		var sweepTrace ios.NativeLoupeTrace
		if stopSweepLoupe != nil {
			app.WaitUntil(wait, func() bool { return !ios.NativeLoupeActiveForTest() })
			sweepTrace = stopSweepLoupe()
			if sweepTrace.Began == 0 || sweepTrace.Moved == 0 || sweepTrace.Ended == 0 {
				t.Errorf("[%s] long-press sweep did not drive loupe: %+v", tc.name, sweepTrace)
			}
		}
		app.Settle()
		t.Logf("[%s] sweep from=%v to=%v selected=%q loupe=%+v", tc.name, sweepFrom, sweepTo, getSelected(), sweepTrace)
		if got, want := getSelected(), "alpha beta gamma\ndelta epsilon"; got != want {
			t.Errorf("[%s] long-press sweep selected %q, want %q", tc.name, got, want)
		}
		clearSelection()
	}
}
