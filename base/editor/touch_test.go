package editor

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTouchLongPressSweepForwardAndBackward(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var ref Ref
	text := "alpha beta gamma delta\nsecond line of code\nthird line of code\n"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  text,
			ReadOnly:      true,
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(300), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS}), nsgotest.Size(400, 300))
	app.WaitFor("id:editor-text", 3*time.Second)

	edView := app.Find("id:editor-text")
	// Long press on "beta" on line 0 and hold, then sweep forward onto line 1 ("line"),
	// then sweep backward past "beta" onto "alpha".
	e := ref.e
	betaX := core.Points(e.xOf(pos{0, 8}))
	line0Y := core.Points(e.rowTop(0) + e.rowHeight(0)/2)
	line1X := core.Points(e.xOf(pos{1, 9}))
	line1Y := core.Points(e.rowTop(1) + e.rowHeight(1)/2)
	alphaX := core.Points(e.xOf(pos{0, 2}))

	box, _ := e.box.Bounds()
	downPage := core.Point{X: box.Origin.X + betaX, Y: box.Origin.Y + line0Y}

	// Simulate long-press without lifting, then sweep forward and backward.
	app.Post(func() {
		e.touchDown()
		e.longPressAt(core.Point{X: betaX, Y: line0Y}, downPage)
	})
	app.Settle()

	if got := ref.SelectedText(); got != "beta" {
		t.Fatalf("after long press selected %q, want %q", got, "beta")
	}
	if !e.touch.hasSweep {
		t.Fatalf("expected long press to arm sweep")
	}

	// Move past sweepSlop onto line 1 ("line") -> forward sweep should keep "beta" start.
	fwdPage := core.Point{X: box.Origin.X + line1X, Y: box.Origin.Y + line1Y}
	if !e.sweepArmed(fwdPage) {
		t.Fatalf("expected sweepArmed=true after moving to %v from %v", fwdPage, downPage)
	}
	app.Post(func() {
		e.beginSweep()
		e.sweepTo(fwdPage)
	})
	app.Settle()

	wantFwd := "beta gamma delta\nsecond line"
	if got := ref.SelectedText(); got != wantFwd {
		t.Fatalf("forward sweep selected %q, want %q", got, wantFwd)
	}

	// Continue sweeping backward past "beta" to "alpha" -> anchor flips to end of "beta".
	bwdPage := core.Point{X: box.Origin.X + alphaX, Y: box.Origin.Y + line0Y}
	app.Post(func() {
		e.sweepTo(bwdPage)
		e.endSweep()
	})
	app.Settle()

	wantBwd := "alpha beta"
	if got := ref.SelectedText(); got != wantBwd {
		t.Fatalf("backward sweep selected %q, want %q", got, wantBwd)
	}
	_ = edView
}

func TestTouchHandleDragInvertsWithoutPushingAnchor(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var ref Ref
	text := "line zero here\nline one here\nline two here\nline three here\nline four here\n"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  text,
			ReadOnly:      true,
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(300), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS}), nsgotest.Size(400, 300))
	app.WaitFor("id:editor-text", 3*time.Second)

	e := ref.e
	// Start with lines 2..3 selected: "line two here\nline three here"
	app.Post(func() {
		sel := selection{anchor: pos{2, 0}, head: pos{3, 15}, goal: -1}
		e.st.setSels([]selection{sel})
		e.touchSel = &sel
		e.selRev.Update(inc)
		e.sinkRef.Focus()
	})
	app.Settle()

	box, _ := e.box.Bounds()
	endY := box.Origin.Y + core.Points(e.rowTop(3)+e.rowHeight(3)/2)
	endX := box.Origin.X + core.Points(e.xOf(pos{3, 15}))
	line1Y := box.Origin.Y + core.Points(e.rowTop(1)+e.rowHeight(1)/2)
	line0Y := box.Origin.Y + core.Points(e.rowTop(0)+e.rowHeight(0)/2)
	line0X := box.Origin.X + core.Points(e.xOf(pos{0, 0}))

	// Grab the END handle (start=false) and drag UPWARD past line 2 across multiple move frames
	// (line 1 -> line 0). The original start (pos{2, 0}) MUST stay pinned as the new end!
	app.Post(func() {
		e.beginHandleDrag(false, core.Point{X: endX, Y: endY})
		e.handleDragTo(core.Point{X: line0X, Y: line1Y})
		e.handleDragTo(core.Point{X: line0X, Y: line0Y})
		e.endHandleDrag()
	})
	app.Settle()

	sel := e.st.primary()
	if sel.start() != (pos{0, 0}) || sel.end() != (pos{2, 0}) {
		t.Fatalf("dragging end handle above start pushed anchor: got start=%+v end=%+v, want start={0,0} end={2,0} (text=%q)",
			sel.start(), sel.end(), ref.SelectedText())
	}

	// Now grab the START handle (start=true, currently at {0,0}) and drag DOWNWARD past {2,0}
	// across multiple frames (line 3 -> line 4). The original end (pos{2, 0}) MUST stay pinned!
	startY := box.Origin.Y + core.Points(e.rowTop(0)+e.rowHeight(0)/2)
	line3Y := box.Origin.Y + core.Points(e.rowTop(3)+e.rowHeight(3)/2)
	line4Y := box.Origin.Y + core.Points(e.rowTop(4)+e.rowHeight(4)/2)
	line4EndX := box.Origin.X + core.Points(e.xOf(pos{4, 14}))
	app.Post(func() {
		e.beginHandleDrag(true, core.Point{X: line0X, Y: startY})
		e.handleDragTo(core.Point{X: line4EndX, Y: line3Y})
		e.handleDragTo(core.Point{X: line4EndX, Y: line4Y})
		e.endHandleDrag()
	})
	app.Settle()

	sel = e.st.primary()
	if sel.start() != (pos{2, 0}) || sel.end() != (pos{4, 14}) {
		t.Fatalf("dragging start handle below end pushed anchor: got start=%+v end=%+v, want start={2,0} end={4,14} (text=%q)",
			sel.start(), sel.end(), ref.SelectedText())
	}

	// Dragging a handle right onto the pinned anchor must NOT collapse selection to empty.
	app.Post(func() {
		e.beginHandleDrag(false, core.Point{X: line4EndX, Y: line4Y})
		e.handleDragTo(core.Point{X: box.Origin.X + core.Points(e.xOf(pos{2, 0})), Y: box.Origin.Y + core.Points(e.rowTop(2)+e.rowHeight(2)/2)})
		e.endHandleDrag()
	})
	app.Settle()
	if e.st.primary().empty() {
		t.Fatalf("dragging handle onto fixed anchor unexpectedly collapsed selection to empty")
	}
}

func TestTouchEditMenuActionsCopyAndSelectAll(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var ref Ref
	text := "alpha beta gamma\nsecond line\n"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  text,
			ReadOnly:      true,
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(400), Height: core.Pt(200), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS}), nsgotest.Size(400, 200))
	app.WaitFor("id:editor-text", 3*time.Second)

	e := ref.e
	betaX := core.Points(e.xOf(pos{0, 8}))
	line0Y := core.Points(e.rowTop(0) + e.rowHeight(0)/2)
	app.Post(func() {
		e.longPress(core.Point{X: betaX, Y: line0Y})
	})
	app.Settle()

	actions := e.editMenuActions()
	if actions&core.EditCopy == 0 {
		t.Fatalf("expected EditCopy in read-only selection menu actions, got %v", actions)
	}
	if actions&core.EditSelectAll == 0 {
		t.Fatalf("expected EditSelectAll in partial selection menu actions, got %v", actions)
	}
	if actions&(core.EditCut|core.EditPaste) != 0 {
		t.Fatalf("did not expect Cut/Paste in read-only editor menu actions, got %v", actions)
	}

	app.Post(func() { e.editAction(core.EditCopy) })
	app.Settle()
	if app.Clipboard != "beta" {
		t.Fatalf("EditCopy clipboard = %q, want %q", app.Clipboard, "beta")
	}

	app.Post(func() { e.editAction(core.EditSelectAll) })
	app.Settle()
	if got := ref.SelectedText(); got != text {
		t.Fatalf("EditSelectAll selected %q, want %q", got, text)
	}
	if e.editMenuActions()&core.EditSelectAll != 0 {
		t.Fatalf("did not expect EditSelectAll when entire document is already selected")
	}
}

// Around a short selection the handles overlap, the end's on top: a finger takes the one whose middle is nearer.
func TestTouchHandlesOfAShortSelection(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("sets the touch selection headless, as a long press makes it")
	}
	for _, start := range []bool{false, true} {
		var ref Ref
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return Editor{Ref: &ref, DefaultValue: "one hi two\n", NoLineNumbers: true,
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(300), FontSize: 16}}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS}), nsgotest.Size(400, 300))
		app.WaitFor("id:editor-text", 3*time.Second)
		e := ref.e
		app.Post(func() {
			sel := selection{anchor: pos{0, 4}, head: pos{0, 6}, goal: -1}
			e.st.setSels([]selection{sel})
			e.touchSel = &sel
			e.selRev.Update(inc)
			e.sinkRef.Focus()
		})
		app.Settle()
		top, under := app.Find("id:selection-handle-end").Frame, app.Find("id:selection-handle-start").Frame
		// On the caret, where the editor's field, a point wide, lies under the handles.
		at := core.Point{X: top.Size.Width / 2, Y: top.Size.Height / 2}
		want, from, to := "hi two", pos{0, 6}, pos{0, 10}
		if start {
			at.X += under.Origin.X - top.Origin.X
			at.Y += under.Origin.Y - top.Origin.Y
			want, from, to = "one hi", pos{0, 4}, pos{0, 0}
		}
		finger := app.Touch("id:selection-handle-end", at)
		finger.Move(core.Point{X: at.X + core.Points(e.xOf(to)-e.xOf(from)), Y: at.Y})
		finger.Lift()
		if got := ref.SelectedText(); got != want {
			t.Errorf("the finger on the start's middle %v selected %q, want %q", start, got, want)
		}
	}
}

func TestTouchIOSCaretPickupDragClaimsScrollAndShowsLoupe(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var b strings.Builder
	for range 30 {
		b.WriteString("alpha beta gamma delta\n")
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  b.String(),
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(320), Height: core.Pt(160), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), nsgotest.Size(320, 160))
	app.WaitFor("id:editor-text", 3*time.Second)

	e := ref.e
	startAt := core.Point{X: core.Points(e.xOf(pos{1, 3})), Y: core.Points(e.rowTop(1) + e.rowHeight(1)/2)}
	app.PressAt("id:editor-text", startAt)
	if sel := e.st.primary(); !sel.empty() || sel.head != (pos{1, 3}) {
		t.Fatalf("selection after tap = %+v, want caret {1, 3}", sel)
	}
	// iOS does not render the Android insertion handle.
	if app.Exists("id:caret-handle") {
		t.Fatal("Android insertion handle showed on iOS")
	}

	// Pick up the caret directly and drag down to line 3 col 9: scroll view must not steal the drag.
	targetAt := core.Point{X: core.Points(e.xOf(pos{3, 9})), Y: core.Points(e.rowTop(3) + e.rowHeight(3)/2)}
	f := app.Touch("id:editor-text", startAt)
	if app.TextLoupe != nil {
		t.Fatalf("loupe showed on touch down before dragging caret: %+v", app.TextLoupe)
	}
	f.Move(targetAt)
	if app.TextLoupe == nil {
		t.Fatal("dragging the caret did not show TextLoupe")
	}
	if sel := e.st.primary(); !sel.empty() || sel.head != (pos{3, 9}) {
		t.Fatalf("selection after caret pickup drag = %+v, want collapsed {3, 9}", sel)
	}
	if off := app.Find("id:editor-scroll").Offset.Y; off != 0 {
		t.Fatalf("scroll view stole caret pickup drag: scrollY=%v, want 0", off)
	}
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("loupe stayed open after releasing caret drag: %+v", app.TextLoupe)
	}

	// Dragging starting away from the caret scrolls normally without moving the caret.
	beforeHead := e.st.primary().head
	awayStart := core.Point{X: 250, Y: 130}
	awayMid := core.Point{X: 250, Y: 110}
	awayEnd := core.Point{X: 250, Y: 30}
	f = app.Touch("id:editor-text", awayStart)
	f.Move(awayMid)
	f.Move(awayEnd)
	if app.TextLoupe != nil {
		t.Fatalf("scrolling away from caret unexpectedly showed TextLoupe: %+v", app.TextLoupe)
	}
	f.Lift()
	if off := app.Find("id:editor-scroll").Offset.Y; off <= 0 {
		t.Fatalf("dragging away from caret did not scroll editor: scrollY=%v", off)
	}
	if got := e.st.primary().head; got != beforeHead {
		t.Fatalf("scrolling away from caret moved caret from %+v to %+v", beforeHead, got)
	}
}

func TestTouchLongPressBlankSpaceDragsCaretWithLoupe(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	for _, tc := range []struct {
		name string
		os   core.OS
	}{
		{"iOS", core.OSIOS},
		{"Android", core.OSAndroid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref Ref
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return Editor{
					Ref:           &ref,
					DefaultValue:  "alpha beta\n\nsecond line here\n",
					NoLineNumbers: true,
					Style:         core.Style{Width: core.Pt(360), Height: core.Pt(180), FontSize: 16},
				}
			}, nsgotest.Environment(core.Environment{OS: tc.os, Idiom: core.IdiomPhone}), nsgotest.Size(360, 180))
			app.WaitFor("id:editor-text", 3*time.Second)

			e := ref.e
			blankAt := core.Point{X: 280, Y: core.Points(e.rowTop(0) + e.rowHeight(0)/2)}
			alphaAt := core.Point{X: core.Points(e.xOf(pos{0, 2})), Y: core.Points(e.rowTop(0) + e.rowHeight(0)/2)}
			secondAt := core.Point{X: core.Points(e.xOf(pos{2, 8})), Y: core.Points(e.rowTop(2) + e.rowHeight(2)/2)}

			f := app.Touch("id:editor-text", blankAt)
			f.Hold(600 * time.Millisecond)
			if !e.st.primary().empty() {
				t.Fatalf("long press on blank space selected %q, want collapsed caret", ref.SelectedText())
			}
			if app.TextLoupe == nil {
				t.Fatal("long press on blank space did not show TextLoupe")
			}

			// Dragging leftward moves the collapsed caret onto "alpha" without selecting a range.
			f.Move(alphaAt)
			if sel := e.st.primary(); !sel.empty() || sel.head != (pos{0, 2}) {
				t.Fatalf("after blank-space caret drag left: got %+v, want collapsed {0, 2}", sel)
			}
			if app.TextLoupe == nil {
				t.Fatal("loupe disappeared while dragging caret from blank-space long press")
			}

			// Dragging down onto line 2 moves the collapsed caret there too.
			f.Move(secondAt)
			if sel := e.st.primary(); !sel.empty() || sel.head != (pos{2, 8}) {
				t.Fatalf("after blank-space caret drag down: got %+v, want collapsed {2, 8}", sel)
			}

			f.Lift()
			if app.TextLoupe != nil {
				t.Fatalf("loupe stayed open after releasing blank-space caret drag: %+v", app.TextLoupe)
			}
			if app.Exists("id:selection-handle-start") {
				t.Fatal("selection handles showed after collapsed caret drag")
			}
		})
	}
}

func TestTouchAndroidInsertionHandleShowsDragsTogglesAndHidesOnTyping(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var b strings.Builder
	for range 25 {
		b.WriteString("alpha beta gamma delta\n")
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  b.String(),
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(320), Height: core.Pt(180), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}), nsgotest.Size(320, 180))
	app.Clipboard = "paste-me"
	app.WaitFor("id:editor-text", 3*time.Second)

	e := ref.e
	tapAt := core.Point{X: core.Points(e.xOf(pos{1, 4})), Y: core.Points(e.rowTop(1) + e.rowHeight(1)/2)}
	app.PressAt("id:editor-text", tapAt)
	if sel := e.st.primary(); !sel.empty() || sel.head != (pos{1, 4}) {
		t.Fatalf("selection after tap = %+v, want caret {1, 4}", sel)
	}

	// Android insertion handle mounts directly under the caret line.
	handle := app.Find("id:caret-handle")
	caretBottom := e.rowTop(1) + e.rowHeight(1)
	if float32(handle.Frame.Origin.Y) < caretBottom-1 {
		t.Fatalf("caret handle top %v is not beneath caret bottom %v", handle.Frame.Origin.Y, caretBottom)
	}
	if app.Exists("id:selection-handle-start") {
		t.Fatal("selection handles showed for collapsed caret")
	}

	// Touching the insertion handle immediately shows the magnifier/loupe and claims the drag.
	down := core.Point{X: handle.Frame.Size.Width / 2, Y: handle.Frame.Size.Height / 2}
	f := app.Touch("id:caret-handle", down)
	if app.TextLoupe == nil {
		t.Fatal("touch down on Android insertion handle did not show TextLoupe")
	}
	dx := core.Points(e.xOf(pos{3, 11}) - e.xOf(pos{1, 4}))
	dy := core.Points((e.rowTop(3) + e.rowHeight(3)/2) - (e.rowTop(1) + e.rowHeight(1)/2))
	f.Move(core.Point{X: down.X + dx, Y: down.Y + dy})
	if app.TextLoupe == nil {
		t.Fatal("loupe disappeared while dragging Android insertion handle")
	}
	if sel := e.st.primary(); !sel.empty() || sel.head != (pos{3, 11}) {
		t.Fatalf("selection after dragging insertion handle = %+v, want collapsed {3, 11}", sel)
	}
	if off := app.Find("id:editor-scroll").Offset.Y; off != 0 {
		t.Fatalf("scroll view stole Android insertion handle drag: scrollY=%v", off)
	}
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("loupe stayed open after releasing Android insertion handle: %+v", app.TextLoupe)
	}
	app.Find("id:caret-handle")

	// Tapping the insertion handle without dragging toggles the caret edit menu.
	handle = app.Find("id:caret-handle")
	mid := core.Point{X: handle.Frame.Size.Width / 2, Y: handle.Frame.Size.Height / 2}
	app.Touch("id:caret-handle", mid).Lift()
	if app.EditMenu == nil {
		t.Fatal("tapping Android insertion handle did not open caret edit menu")
	}
	app.Touch("id:caret-handle", mid).Lift()
	if app.EditMenu != nil {
		t.Fatalf("second tap on Android insertion handle did not close edit menu: %+v", app.EditMenu)
	}

	// Typing hides the insertion handle; tapping brings it back.
	app.Post(func() { e.typeText("x") })
	app.Settle()
	if app.Exists("id:caret-handle") {
		t.Fatal("Android insertion handle stayed visible while typing")
	}
	app.PressAt("id:editor-text", tapAt)
	app.Find("id:caret-handle")

	// Long-pressing a word hides the insertion handle and shows start/end selection handles.
	wordAt := core.Point{X: core.Points(e.xOf(pos{1, 8})), Y: core.Points(e.rowTop(1) + e.rowHeight(1)/2)}
	app.LongPressAt("id:editor-text", wordAt)
	if app.Exists("id:caret-handle") {
		t.Fatal("Android insertion handle stayed visible alongside range selection")
	}
	app.Find("id:selection-handle-start")
	app.Find("id:selection-handle-end")

	// Collapsing via tap outside the selection handles then blurring hides the insertion handle.
	app.Advance(600 * time.Millisecond)
	collapseAt := core.Point{X: core.Points(e.xOf(pos{2, 2})), Y: core.Points(e.rowTop(2) + e.rowHeight(2)/2)}
	app.PressAt("id:editor-text", collapseAt)
	app.Find("id:caret-handle")
	app.Post(func() { ref.Blur() })
	app.Settle()
	if app.Exists("id:caret-handle") {
		t.Fatal("Android insertion handle stayed visible after blur")
	}
}

func TestTouchCaretDragScrollsNearViewportEdge(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless unit test")
	}
	var b strings.Builder
	for range 40 {
		b.WriteString("alpha beta gamma delta\n")
	}
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:           &ref,
			DefaultValue:  b.String(),
			NoLineNumbers: true,
			Style:         core.Style{Width: core.Pt(320), Height: core.Pt(140), FontSize: 16},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}), nsgotest.Size(320, 140))
	app.WaitFor("id:editor-text", 3*time.Second)

	e := ref.e
	startAt := core.Point{X: core.Points(e.xOf(pos{1, 4})), Y: core.Points(e.rowTop(1) + e.rowHeight(1)/2)}
	app.PressAt("id:editor-text", startAt)
	f := app.Touch("id:editor-text", startAt)
	f.Move(core.Point{X: startAt.X, Y: 136})
	lineBefore := e.st.primary().head.line
	app.Advance(120 * time.Millisecond)
	app.Settle()
	if off := app.Find("id:editor-scroll").Offset.Y; off <= 0 {
		t.Fatalf("caret drag near bottom edge did not scroll viewport: scrollY=%v", off)
	}
	if lineAfter := e.st.primary().head.line; lineAfter <= lineBefore {
		t.Fatalf("caret line did not advance during edge scroll: before=%d after=%d", lineBefore, lineAfter)
	}
	f.Lift()
	if app.TextLoupe != nil {
		t.Fatalf("loupe stayed open after edge-scroll caret drag: %+v", app.TextLoupe)
	}
}
