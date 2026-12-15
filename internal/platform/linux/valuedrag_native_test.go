//go:build linux && !android

package linux

import (
	"bytes"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestValueDragPreparesContentAndInstallsTarget verifies the GTK4 drag-source
// content provider MIME framing, action flags, cancellation path, and
// GtkDropTargetAsync lifecycle alongside file drops.
func TestValueDragPreparesContentAndInstallsTarget(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var mu sync.Mutex
	var ended []core.DragOperation
	title := "nsgo-valuedrag-unit"
	app := func(cx *core.Scope) core.Node {
		cx.SetTitle(title + "|ready")
		return core.View{
			Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(200), Gap: 8, Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.View{
					Style: core.Style{Width: driver.Pt(100), Height: driver.Pt(60), Background: driver.RGB(0x3366cc)},
					Desktop: core.DesktopViewProps{
						DragValue:      func() core.DragValue { return core.DragValue{Type: "term.tab", Data: []byte("tab-42")} },
						DragValueMove:  true,
						OnDragValueEnd: func(op core.DragOperation) { mu.Lock(); ended = append(ended, op); mu.Unlock() },
					},
				},
				core.View{
					Style: core.Style{Width: driver.Pt(100), Height: driver.Pt(60), Background: driver.RGB(0x228844)},
					Desktop: core.DesktopViewProps{
						DropValueTypes: []string{"term.tab"},
						OnValueDrop:    func(core.ValueDropEvent) {},
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 320, Height: 200})
	waitForTitle(t, w, title+"|ready")

	var src *view
	w.onLoop(t, func() {
		if w.valueDrop.target == 0 || w.valueDrop.views != 1 {
			t.Errorf("valueDrop target=%#x views=%d, want installed with 1 view", w.valueDrop.target, w.valueDrop.views)
		}
		for _, v := range w.views {
			if v != nil && v.dragsValue() {
				src = v
				break
			}
		}
		if src == nil {
			t.Error("source view not found")
			return
		}
		b, _ := w.surfaceBounds(src)
		center := driver.Point{X: b.Origin.X + b.Size.Width/2, Y: b.Origin.Y + b.Size.Height/2}

		var gtkDragSourceGetActions func(uintptr) uint32
		var gdkContentProviderRefFormats func(uintptr) uintptr
		var gdkContentFormatsUnref func(uintptr)
		purego.RegisterLibFunc(&gtkDragSourceGetActions, gtkLib, "gtk_drag_source_get_actions")
		purego.RegisterLibFunc(&gdkContentProviderRefFormats, gtkLib, "gdk_content_provider_ref_formats")
		purego.RegisterLibFunc(&gdkContentFormatsUnref, gtkLib, "gdk_content_formats_unref")

		source := gtkDragSourceNew()
		defer gObjectUnref(source)

		w.pointerDown(center, 1, 0, 0, 1)
		if w.dragOut.from != src {
			t.Error("press on DragValue view did not arm dragOut.from")
		}
		content := w.prepareFileDrag(source, center)
		if content == 0 {
			t.Error("prepareFileDrag returned 0 for DragValue view")
			return
		}
		defer gObjectUnref(content)

		if got := gtkDragSourceGetActions(source); got != gdkActionCopy|gdkActionMove {
			t.Errorf("actions = %b, want copy|move", got)
		}
		formats := gdkContentProviderRefFormats(content)
		if formats == 0 {
			t.Error("content provider returned nil formats")
		} else {
			defer gdkContentFormatsUnref(formats)
			wantMIME := driver.EncodeDragValueMIME("term.tab")
			if gdkContentFormatsContainMimeType(formats, cstr(wantMIME)) == 0 {
				t.Errorf("content provider formats missing %q", wantMIME)
			}
		}

		// Simulate cancel and verify OnDragValueEnd receives DragCancelled.
		w.dragOut.cancelled = true
		w.endFileDrag(0)
		if w.dragOut.dragging != nil || w.dragOut.kind != dragOutNone {
			t.Error("endFileDrag left stale drag state")
		}
	})

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		got := slices.Clone(ended)
		mu.Unlock()
		if len(got) == 1 {
			if got[0] != core.DragCancelled {
				t.Fatalf("ended = %v, want [cancelled]", got)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for OnDragValueEnd, got %v", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestCrossWindowValueDragNativeX11 runs a real two-window GTK4 drag-and-drop
// session under X11 (e.g. xvfb-run -a): an XTest held-button drag started in
// window 1 crosses into window 2, delivering OnValueDragEnter,
// OnValueDragMove, OnValueDrop (with payload type + bytes) and
// OnValueDragLeave on window 2, and OnDragValueEnd on window 1, plus a second
// drag released on an incompatible target confirming cancellation.
func TestCrossWindowValueDragNativeX11(t *testing.T) {
	if testing.Short() {
		t.Skip("opens two native windows")
	}
	libX, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		t.Skip("requires libX11 for native cross-window positioning")
	}
	defer purego.Dlclose(libX)
	xtst, err := purego.Dlopen("libXtst.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		t.Skip("requires XTest for native cross-window pointer drags")
	}
	defer purego.Dlclose(xtst)

	var xMoveWindow func(uintptr, uintptr, int32, int32) int32
	var xRaiseWindow func(uintptr, uintptr) int32
	var xSync func(uintptr, int32) int32
	var xtestMotion func(uintptr, int32, int32, int32, uintptr) int32
	var xtestButton func(uintptr, uint32, int32, uintptr) int32
	purego.RegisterLibFunc(&xMoveWindow, libX, "XMoveWindow")
	purego.RegisterLibFunc(&xRaiseWindow, libX, "XRaiseWindow")
	purego.RegisterLibFunc(&xSync, libX, "XSync")
	purego.RegisterLibFunc(&xtestMotion, xtst, "XTestFakeMotionEvent")
	purego.RegisterLibFunc(&xtestButton, xtst, "XTestFakeButtonEvent")

	var mu sync.Mutex
	var events []string
	var dropped []core.ValueDropEvent
	var ended []core.DragOperation

	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-valuedrag-win1", Width: 240, Height: 200}, func(cx *core.Scope) core.Node {
			cx.SetTitle("nsgo-valuedrag-win1|ready")
			return core.View{
				Style: core.Style{Width: driver.Pt(240), Height: driver.Pt(200), Padding: core.All(10), Background: driver.RGB(0xffffff)},
				Children: []core.Node{
					core.View{
						TestID: "drag-source",
						Style:  core.Style{Width: driver.Pt(160), Height: driver.Pt(80), Background: driver.RGB(0x3366cc)},
						Desktop: core.DesktopViewProps{
							DragValue:     func() core.DragValue { return core.DragValue{Type: "term.tab", Data: []byte("tab-99")} },
							DragValueMove: true,
							OnDragValueEnd: func(op core.DragOperation) {
								mu.Lock()
								ended = append(ended, op)
								mu.Unlock()
							},
						},
					},
				},
			}
		})
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-valuedrag-win2", Width: 240, Height: 200}, func(cx *core.Scope) core.Node {
			cx.SetTitle("nsgo-valuedrag-win2|ready")
			return core.View{
				Style: core.Style{Width: driver.Pt(240), Height: driver.Pt(200), Padding: core.All(10), Gap: 10, Background: driver.RGB(0xf0f0f0)},
				Children: []core.Node{
					core.View{
						TestID: "accept-target",
						Style:  core.Style{Width: driver.Pt(220), Height: driver.Pt(80), Background: driver.RGB(0x228844)},
						Desktop: core.DesktopViewProps{
							DropValueTypes: []string{"term.tab"},
							OnValueDragEnter: func(e core.ValueDropEvent) {
								mu.Lock()
								events = append(events, "enter:"+e.Type)
								mu.Unlock()
							},
							OnValueDragMove: func(e core.ValueDropEvent) {
								mu.Lock()
								events = append(events, "move:"+e.Type)
								mu.Unlock()
							},
							OnValueDragLeave: func(e core.ValueDropEvent) {
								mu.Lock()
								events = append(events, "leave:"+e.Type)
								mu.Unlock()
							},
							OnValueDrop: func(e core.ValueDropEvent) {
								mu.Lock()
								events = append(events, "drop:"+e.Type)
								dropped = append(dropped, e)
								mu.Unlock()
							},
						},
					},
					core.View{
						TestID: "reject-target",
						Style:  core.Style{Width: driver.Pt(220), Height: driver.Pt(80), Background: driver.RGB(0x884422)},
						Desktop: core.DesktopViewProps{
							DropValueTypes: []string{"term.pane"},
							OnValueDrop: func(e core.ValueDropEvent) {
								mu.Lock()
								events = append(events, "wrong-drop:"+e.Type)
								mu.Unlock()
							},
						},
					},
				},
			}
		})
	})

	own := startTestWindow(t, app, Options{Title: "nsgo-valuedrag-own", Width: 240, Height: 200, Hidden: true})
	defer own.onLoop(t, own.close)

	// Locate both top-level windows opened by the app.
	var w1, win2 *window
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		own.onLoop(t, func() {
			windowHandles.Range(func(_, value any) bool {
				candidate := value.(*window)
				if candidate != nil && candidate.opener == own && !candidate.closing.Load() {
					if titlePtr := gtkWindowGetTitle(candidate.win); titlePtr != 0 {
						switch goString(titlePtr) {
						case "nsgo-valuedrag-win1|ready":
							w1 = candidate
						case "nsgo-valuedrag-win2|ready":
							win2 = candidate
						}
					}
				}
				return true
			})
		})
		if w1 != nil && win2 != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if w1 == nil || win2 == nil {
		t.Fatalf("windows did not open: w1=%v win2=%v", w1 != nil, win2 != nil)
	}

	// Wait until both windows are mapped before querying their X11 surfaces.
	mapDeadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(mapDeadline) {
		mapped := false
		own.onLoop(t, func() {
			mapped = gtkWidgetGetMapped(w1.win) != 0 && gtkWidgetGetMapped(win2.win) != 0
		})
		if mapped {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	var display uintptr
	var xid1, xid2 uintptr
	var scale float64
	w1.onLoop(t, func() {
		display, xid1, _ = w1.x11Window()
		_, xid2, _ = win2.x11Window()
		if display == 0 || xid1 == 0 || xid2 == 0 {
			return
		}
		gtkWindowSetDecorated(w1.win, 0)
		gtkWindowSetDecorated(win2.win, 0)
		w1.setFrame(driver.WindowFrame{Move: true, X: 40, Y: 80})
		win2.setFrame(driver.WindowFrame{Move: true, X: 340, Y: 80})
		scale = float64(max(gtkWidgetGetScaleFactor(w1.win), 1))
	})
	if display == 0 || xid1 == 0 || xid2 == 0 {
		t.Skip("cross-window XTest drag requires an X11 display")
	}

	// Wait until both windows report non-overlapping X11 positions and mapped surfaces.
	var p1, p2 driver.Point
	var srcCenter, acceptCenter, rejectCenter driver.Point
	posDeadline := time.Now().Add(5 * time.Second)
	for {
		ready := false
		w1.onLoop(t, func() {
			if gtkWidgetGetMapped(w1.win) == 0 || gtkWidgetGetMapped(win2.win) == 0 {
				return
			}
			var ok1, ok2 bool
			p1, ok1 = w1.framePosition()
			p2, ok2 = win2.framePosition()
			if !ok1 || !ok2 {
				return
			}
			if p2.X-p1.X < 250 {
				// Without a window manager (bare Xvfb), move windows directly via XMoveWindow.
				xMoveWindow(display, xid1, int32(40*scale), int32(80*scale))
				xMoveWindow(display, xid2, int32(340*scale), int32(80*scale))
				xRaiseWindow(display, xid1)
				xRaiseWindow(display, xid2)
				xSync(display, 0)
				return
			}
			xRaiseWindow(display, xid1)
			xRaiseWindow(display, xid2)
			xSync(display, 0)
			var srcV, accV, rejV *view
			for _, v := range w1.views {
				if v != nil && v.props.TestID == "drag-source" {
					srcV = v
				}
			}
			for _, v := range win2.views {
				if v != nil {
					switch v.props.TestID {
					case "accept-target":
						accV = v
					case "reject-target":
						rejV = v
					}
				}
			}
			if srcV == nil || accV == nil || rejV == nil {
				return
			}
			sb1, okA := w1.surfaceBounds(srcV)
			sb2, okB := win2.surfaceBounds(accV)
			sb3, okC := win2.surfaceBounds(rejV)
			if !okA || !okB || !okC || sb1.Size.Width <= 0 || sb2.Size.Width <= 0 || sb3.Size.Width <= 0 {
				return
			}
			srcCenter = driver.Point{X: p1.X + sb1.Origin.X + sb1.Size.Width/2, Y: p1.Y + sb1.Origin.Y + sb1.Size.Height/2}
			acceptCenter = driver.Point{X: p2.X + sb2.Origin.X + sb2.Size.Width/2, Y: p2.Y + sb2.Origin.Y + sb2.Size.Height/2}
			rejectCenter = driver.Point{X: p2.X + sb3.Origin.X + sb3.Size.Width/2, Y: p2.Y + sb3.Origin.Y + sb3.Size.Height/2}
			ready = true
		})
		if ready {
			break
		}
		if time.Now().After(posDeadline) {
			t.Fatalf("windows did not position side-by-side: p1=%v p2=%v", p1, p2)
		}
		time.Sleep(25 * time.Millisecond)
	}

	movePointer := func(p driver.Point) {
		w1.onLoop(t, func() {
			xtestMotion(display, -1, int32(float64(p.X)*scale), int32(float64(p.Y)*scale), 0)
			x11Flush(display)
		})
		time.Sleep(25 * time.Millisecond)
	}
	pressButton := func(down bool) {
		v := int32(0)
		if down {
			v = 1
		}
		w1.onLoop(t, func() {
			xtestButton(display, 1, v, 0)
			x11Flush(display)
		})
		time.Sleep(30 * time.Millisecond)
	}
	dragSteps := func(from, to driver.Point, steps int) {
		for i := 1; i <= steps; i++ {
			frac := driver.Points(i) / driver.Points(steps)
			movePointer(driver.Point{
				X: from.X + (to.X-from.X)*frac,
				Y: from.Y + (to.Y-from.Y)*frac,
			})
		}
	}

	// Let GTK process ConfigureNotify after XMoveWindow before starting XTest input.
	time.Sleep(100 * time.Millisecond)

	beginDrag := func() driver.Point {
		t.Helper()
		// Retry press+threshold drag if bare Xvfb had not finished routing pointer events yet.
		for range 3 {
			movePointer(srcCenter)
			pressButton(true)
			armed := false
			armDL := time.Now().Add(time.Second)
			for time.Now().Before(armDL) {
				w1.onLoop(t, func() { armed = w1.dragOut.from != nil || w1.dragOut.dragging != nil })
				if armed {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !armed {
				pressButton(false)
				time.Sleep(50 * time.Millisecond)
				continue
			}
			startDrag := driver.Point{X: srcCenter.X + 24, Y: srcCenter.Y}
			dragSteps(srcCenter, startDrag, 4)
			dragging := false
			dragDL := time.Now().Add(time.Second)
			for time.Now().Before(dragDL) {
				w1.onLoop(t, func() { dragging = w1.dragOut.dragging != nil })
				if dragging {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if dragging {
				return startDrag
			}
			pressButton(false)
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("GtkDragSource did not start a drag from drag-source")
		return srcCenter
	}

	waitEvent := func(want string) {
		t.Helper()
		dl := time.Now().Add(2 * time.Second)
		for time.Now().Before(dl) {
			mu.Lock()
			ok := slices.Contains(events, want)
			mu.Unlock()
			if ok {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	// Drag 1: window 1 drag-source -> window 2 accept-target (move inside, then drop).
	dragStart1 := beginDrag()
	dragSteps(dragStart1, driver.Point{X: acceptCenter.X - 20, Y: acceptCenter.Y}, 12)
	dragSteps(driver.Point{X: acceptCenter.X - 20, Y: acceptCenter.Y}, driver.Point{X: acceptCenter.X + 20, Y: acceptCenter.Y}, 4)
	waitEvent("move:term.tab")
	pressButton(false)

	waitEnd := func(wantCount int) {
		t.Helper()
		dl := time.Now().Add(5 * time.Second)
		for time.Now().Before(dl) {
			mu.Lock()
			n := len(ended)
			mu.Unlock()
			if n >= wantCount {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		mu.Lock()
		t.Fatalf("timed out waiting for %d OnDragValueEnd calls; got ended=%v events=%v", wantCount, ended, events)
		mu.Unlock()
	}
	waitEnd(1)

	mu.Lock()
	gotEvents1 := slices.Clone(events)
	gotDropped1 := slices.Clone(dropped)
	gotEnded1 := slices.Clone(ended)
	events = nil
	dropped = nil
	mu.Unlock()

	if !slices.Contains(gotEvents1, "enter:term.tab") || !slices.Contains(gotEvents1, "move:term.tab") ||
		!slices.Contains(gotEvents1, "drop:term.tab") || !slices.Contains(gotEvents1, "leave:term.tab") {
		t.Fatalf("drag 1 target events = %v, want enter, move, drop, leave", gotEvents1)
	}
	if len(gotDropped1) != 1 || gotDropped1[0].Type != "term.tab" || !bytes.Equal(gotDropped1[0].Data, []byte("tab-99")) {
		t.Fatalf("drag 1 dropped = %+v", gotDropped1)
	}
	if p := gotDropped1[0].Position; p.X <= 0 || p.X >= 220 || p.Y <= 0 || p.Y >= 80 {
		t.Fatalf("drag 1 local Position = %v, want inside (0..220, 0..80)", p)
	}
	if p := gotDropped1[0].PagePosition; p.X <= 10 || p.X >= 230 || p.Y <= 10 || p.Y >= 90 {
		t.Fatalf("drag 1 PagePosition = %v, want inside (10..230, 10..90)", p)
	}
	if len(gotEnded1) != 1 || gotEnded1[0] != core.DragMoved {
		t.Fatalf("drag 1 ended = %v, want [moved]", gotEnded1)
	}

	// Drag 2: window 1 drag-source -> hover window 2 accept-target -> move to reject-target -> release (cancelled).
	dragStart2 := beginDrag()
	dragSteps(dragStart2, acceptCenter, 12)
	waitEvent("enter:term.tab")
	dragSteps(acceptCenter, rejectCenter, 6)
	waitEvent("leave:term.tab")
	pressButton(false)
	waitEnd(2)

	mu.Lock()
	gotEvents2 := slices.Clone(events)
	gotDropped2 := slices.Clone(dropped)
	gotEnded2 := slices.Clone(ended)
	mu.Unlock()

	if !slices.Contains(gotEvents2, "enter:term.tab") || !slices.Contains(gotEvents2, "leave:term.tab") {
		t.Fatalf("drag 2 events = %v, want enter and leave on accept-target", gotEvents2)
	}
	if slices.Contains(gotEvents2, "drop:term.tab") || slices.Contains(gotEvents2, "wrong-drop:term.tab") || len(gotDropped2) != 0 {
		t.Fatalf("drag 2 unexpectedly dropped: events=%v dropped=%+v", gotEvents2, gotDropped2)
	}
	if len(gotEnded2) != 2 || gotEnded2[1] != core.DragCancelled {
		t.Fatalf("drag 2 ended = %v, want [moved cancelled]", gotEnded2)
	}
}
