//go:build darwin && !ios && nsgotest

package macos

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// An anchored overlay taller than the room below its trigger shows past
// the window's bottom in a panel of its own, its rows there take presses,
// and the panel goes when the overlay does, as a press on the row closes
// it.
func TestOverlayShowsPastItsWindow(t *testing.T) {
	onMain(func() { overlayShowsPastItsWindow(t) })
}

func overlayShowsPastItsWindow(t *testing.T) {
	loadAppKit()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(200, 400, 300, 200), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	defer func() {
		ffi.Send(window, sel("close"))
		ffi.Send(window, selRelease)
	}()

	var pressed atomic.Int32
	var open *core.Signal[bool]
	ev := NewView(func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(120), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.View{TestID: "row", Role: core.RoleButton, Label: "Row", OnPress: func(core.PressEvent) { pressed.Add(1); open.Set(false) },
							Style: core.Style{Position: core.Absolute, Top: core.Pt(100), Width: core.Pt(120), Height: core.Pt(30)}},
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	ffi.SendID(window, sel("setContentView:"), objc.ID(ev.Handle()))
	ffi.Send(window, sel("orderFrontRegardless"))

	// pump turns the main run loop, handing out the events posted to the
	// app, until cond holds.
	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	if !pump(func() bool { return find("menu") != nil && overlayPanelOf(find("menu")) != nil }) {
		menu := find("menu")
		if menu == nil {
			t.Fatal("the menu did not mount")
		}
		t.Fatalf("the menu shows in its window (props %+v, area %v sent %v)", menu.props, ev.s.overlayArea, ev.s.overlayAreaSent)
	}
	menu, row := find("menu"), find("row")
	p := overlayPanelOf(menu)
	panelID := ffi.GetID(p.panel, sel("retain"))
	defer ffi.Send(panelID, selRelease)
	if got := menu.nativeFrame().Origin; got != (driver.Point{X: 20, Y: 180}) {
		t.Errorf("the menu is at %v, want below its trigger", got)
	}
	// The panel reaches past the window's bottom, AppKit's y going up.
	panel := ffi.GetRect(p.panel, selFrame)
	frame := ffi.GetRect(window, selFrame)
	if panel.Origin.Y >= frame.Origin.Y {
		t.Errorf("the panel %v does not reach below the window %v", panel, frame)
	}
	if ffi.GetID(p.panel, sel("parentWindow")) != window {
		t.Error("the panel is no child window of the window")
	}

	// A press on the row, past the window's bottom, goes to it.
	ts := &testSurface{s: ev.s, fixed: true}
	ev.s.testPointer = &apple.CGPoint{}
	at := driver.Point{X: 80, Y: 295}
	if got := ts.hit(at); got != row.native {
		t.Errorf("a press at %v hits %v, want the row %v", at, got, row.native)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ts.Press(at, 0, driver.Modifiers{})
	}()
	if !pump(func() bool {
		select {
		case <-done:
			return pressed.Load() == 1
		default:
			return false
		}
	}) {
		t.Errorf("the row was pressed %d times, want once", pressed.Load())
	}

	// The press closed the menu.
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("the panel stayed after its overlay went")
	}
	if p.panel != 0 {
		t.Error("closed overlayPanel kept its panel reference")
	}
	if ffi.GetBool(panelID, sel("isVisible")) {
		t.Error("the panel still shows")
	}
}

// Closing an overlay panel whose focused input made the panel key synchronously
// posts NSWindowDidBecomeKeyNotification for the owner window, which re-enters
// syncOverlayPanels; close must not double-release the NSPanel.
func TestOverlayPanelCloseFocusedInput(t *testing.T) {
	onMain(func() { overlayPanelCloseFocusedInput(t) })
}

func overlayPanelCloseFocusedInput(t *testing.T) {
	loadAppKit()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(200, 400, 300, 200), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	defer func() {
		ffi.Send(window, sel("close"))
		ffi.Send(window, selRelease)
	}()

	var (
		scope    *core.Scope
		open     *core.Signal[bool]
		inputRef core.Ref
	)
	ev := NewView(func(cx *core.Scope) core.Node {
		scope = cx
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.Input{Ref: &inputRef, AutoFocus: true, TestID: "search",
							Style: core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	ffi.SendID(window, sel("setContentView:"), objc.ID(ev.Handle()))
	ffi.SendID(window, sel("makeKeyAndOrderFront:"), objc.ID(0))

	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	if !pump(func() bool { return find("menu") != nil && overlayPanelOf(find("menu")) != nil }) {
		t.Fatal("the overlay panel did not open")
	}
	p := overlayPanelOf(find("menu"))
	// Keep an inner autorelease pool around close without extra retains so a
	// double-release fails on drain.
	inner := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	scope.Post(inputRef.Focus)
	if !pump(func() bool { return p.focused && ffi.GetBool(p.panel, sel("isKeyWindow")) }) {
		// Headless test runners may not activate the app; force the key-panel state directly.
		p.focused = true
		ffi.Send(p.panel, sel("makeKeyWindow"))
	}
	// The graph belongs to the view's engine: a write from this thread would not reach the panel.
	scope.Post(func() { open.Set(false) })
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		ffi.Send(inner, sel("drain"))
		t.Fatal("the panel stayed after its overlay closed")
	}
	ffi.Send(inner, sel("drain"))
	if p.panel != 0 {
		t.Error("closed overlayPanel kept its panel reference")
	}
	// Closing again must be a no-op.
	p.close()
}

// An anchored overlay with a menu backdrop material in an overlay panel uses
// NSVisualEffectMaterialMenu blending behind the panel, clipped by a rounded
// mask, and leaves its translucent tint to the tint view instead of painting
// its own layer behind the material.
func TestOverlayPanelUsesBehindWindowMenuMaterial(t *testing.T) {
	onMain(func() { overlayPanelUsesBehindWindowMenuMaterial(t) })
}

func overlayPanelUsesBehindWindowMenuMaterial(t *testing.T) {
	loadAppKit()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(200, 400, 300, 200), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	defer func() {
		ffi.Send(window, sel("close"))
		ffi.Send(window, selRelease)
	}()

	var (
		scope *core.Scope
		open  *core.Signal[bool]
	)
	ev := NewView(func(cx *core.Scope) core.Node {
		scope = cx
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{
						Width:            core.Pt(160),
						Height:           core.Pt(120),
						CornerRadius:     10,
						BorderWidth:      1,
						BorderColor:      core.RGBA(0x000000, 0.16),
						Background:       core.RGBA(0xffffff, 0.45),
						BackdropFilters:  []core.Filter{core.Blur(24)},
						BackdropMaterial: core.BackdropRegular,
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	ffi.SendID(window, sel("setContentView:"), objc.ID(ev.Handle()))
	ffi.Send(window, sel("orderFrontRegardless"))

	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	if !pump(func() bool { return find("menu") != nil && overlayPanelOf(find("menu")) != nil }) {
		t.Fatal("the overlay panel did not open")
	}
	menu := find("menu")
	if menu.backdrop == 0 || !ffi.GetBoolOfClass(menu.backdrop, sel("isKindOfClass:"), classMaterial) {
		t.Fatalf("overlay backdrop = %v, want NSVisualEffectView", menu.backdrop)
	}
	if got := ffi.GetInt(menu.backdrop, sel("material")); got != 5 {
		t.Errorf("overlay material = %d, want NSVisualEffectMaterialMenu (5)", got)
	}
	if got := ffi.GetInt(menu.backdrop, sel("blendingMode")); got != blendingBehindWindow {
		t.Errorf("overlay blendingMode = %d, want behindWindow (%d)", got, blendingBehindWindow)
	}
	if got := ffi.GetInt(menu.backdrop, sel("state")); got != effectStateActive {
		t.Errorf("overlay state = %d, want active (%d)", got, effectStateActive)
	}
	mask := ffi.GetID(menu.backdrop, sel("maskImage"))
	if mask == 0 || ffi.GetSize(mask, sel("size")).Width != 21 {
		t.Errorf("overlay maskImage = %v, want 21pt rounded mask for radius 10", mask)
	}
	if ffi.GetID(ffi.GetID(menu.native, selLayer), sel("backgroundColor")) != 0 {
		t.Error("overlay native layer painted a translucent background behind its behind-window material")
	}
	if menu.tint == 0 || ffi.GetID(ffi.GetID(menu.tint, selLayer), sel("backgroundColor")) == 0 {
		t.Error("overlay tint view did not paint the background above the material")
	}
	// The graph belongs to the view's engine: a write from this thread would not reach the panel.
	scope.Post(func() { open.Set(false) })
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("the panel stayed after its overlay closed")
	}
}

// Opening an anchored overlay panel without AutoFocus must not spontaneously
// focus the first focusable child or emit EventFocus, while explicit focus,
// key-view navigation, and AutoFocus inputs inside the panel continue to work.
func TestOverlayPanelDoesNotAutoFocus(t *testing.T) {
	onMain(func() { overlayPanelDoesNotAutoFocus(t) })
}

func overlayPanelDoesNotAutoFocus(t *testing.T) {
	loadAppKit()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(200, 400, 300, 200), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	defer func() {
		ffi.Send(window, sel("close"))
		ffi.Send(window, selRelease)
	}()

	var (
		scope             *core.Scope
		openPlain         *core.Signal[bool]
		openAutoFocus     *core.Signal[bool]
		rowRef, row2Ref   core.Ref
		plainInputRef     core.Ref
		autoRowFocused    atomic.Int32
		autoInputFocused  atomic.Int32
		rowFocused        atomic.Int32
		row2Focused       atomic.Int32
		plainInputFocused atomic.Int32
	)
	ev := NewView(func(cx *core.Scope) core.Node {
		scope = cx
		openPlain = core.NewSignal(cx, false)
		openAutoFocus = core.NewSignal(cx, false)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, TestID: "trigger", Role: core.RoleButton,
				OnPress: func(core.PressEvent) { openPlain.Set(true) },
				Style:   core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150), Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: openPlain.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "plain-menu",
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.View{Ref: &rowRef, TestID: "row", Role: core.RoleButton, Label: "First",
							OnPress: func(core.PressEvent) {},
							OnFocus: func() { rowFocused.Add(1) },
							Style:   core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
						core.View{Ref: &row2Ref, TestID: "row2", Role: core.RoleButton, Label: "Second",
							OnPress: func(core.PressEvent) {},
							OnFocus: func() { row2Focused.Add(1) },
							Style:   core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
						core.Input{Ref: &plainInputRef, TestID: "plain-input",
							OnFocus: func() { plainInputFocused.Add(1) },
							Style:   core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
					}}
			}},
			core.Show{When: openAutoFocus.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "auto-menu",
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.View{TestID: "auto-row", Role: core.RoleButton, Label: "Action",
							OnPress: func(core.PressEvent) {},
							OnFocus: func() { autoRowFocused.Add(1) },
							Style:   core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
						core.Input{AutoFocus: true, TestID: "auto-input",
							OnFocus: func() { autoInputFocused.Add(1) },
							Style:   core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	ffi.SendID(window, sel("setContentView:"), objc.ID(ev.Handle()))
	ffi.SendID(window, sel("makeKeyAndOrderFront:"), objc.ID(0))

	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	drain := func(d time.Duration) {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(d); time.Now().Before(deadline); {
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}

	if !pump(func() bool {
		if !ev.s.overlayAreaSent {
			return false
		}
		tr := find("trigger")
		if tr == nil {
			return false
		}
		f := tr.nativeFrame()
		return f.Size.Width > 0 && f.Size.Height > 0
	}) {
		t.Fatal("overlay area or trigger frame was not ready")
	}

	// Open the plain overlay by clicking the trigger through NSWindow directly
	// so the test does not depend on WindowServer translating posted mouse
	// events (which shifts coordinates on headless runners without a window
	// session, #2771). The overlay opens on mouseUp when clicking() is false.
	trigger := find("trigger")
	tb := ffi.GetRect(trigger.native, selBounds)
	winPt := ffi.GetPointOfPointID(trigger.native, sel("convertPoint:toView:"), apple.CGPoint{X: tb.Origin.X + tb.Size.Width/2, Y: tb.Origin.Y + tb.Size.Height/2}, objc.ID(0))
	if got := ev.s.hitTestAt(winPt, false); got != trigger.native {
		t.Fatalf("trigger hitTest at %v = %#x, want trigger %#x", winPt, got, trigger.native)
	}
	winNum := ffi.GetInt(window, sel("windowNumber"))
	nsEvent := objc.ID(apple.Class("NSEvent"))
	makeMouse := func(kind uint) objc.ID {
		e := ffi.GetIDOfUintPointUintFloatIntIDIntIntFloat32(nsEvent, sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), kind, winPt, uint(0), uptime(), winNum, objc.ID(0), 1, 1, float32(1))
		rememberTestInput(e)
		return e
	}
	if down := ev.s.filter(makeMouse(evLeftDown)); down != 0 {
		ffi.SendID(window, sel("sendEvent:"), down)
	}
	if up := ev.s.filter(makeMouse(evLeftUp)); up != 0 {
		ffi.SendID(window, sel("sendEvent:"), up)
	}
	if !pump(func() bool {
		return find("plain-menu") != nil && overlayPanelOf(find("plain-menu")) != nil
	}) {
		menu := find("plain-menu")
		t.Fatalf("plain overlay panel did not open on trigger press (menu=%v, panel=%v, overlayAreaSent=%v)",
			menu != nil, menu != nil && overlayPanelOf(menu) != nil, ev.s.overlayAreaSent)
	}
	drain(50 * time.Millisecond)

	p := overlayPanelOf(find("plain-menu"))
	if got := ffi.GetID(p.panel, sel("firstResponder")); got != p.panel {
		t.Errorf("plain overlay panel firstResponder = %#x, want panel %#x (no spontaneous focus)", got, p.panel)
	}
	if p.focused {
		t.Error("plain overlay panel marked focused without any focus request")
	}
	if rowFocused.Load() != 0 || row2Focused.Load() != 0 || plainInputFocused.Load() != 0 {
		t.Errorf("spontaneous EventFocus on open: row=%d row2=%d input=%d, want all 0",
			rowFocused.Load(), row2Focused.Load(), plainInputFocused.Load())
	}

	// Re-ordering the panel while unfocused must also not auto-focus a child.
	ffi.SendID(p.panel, sel("orderFront:"), objc.ID(0))
	drain(30 * time.Millisecond)
	if got := ffi.GetID(p.panel, sel("firstResponder")); got != p.panel {
		t.Errorf("after orderFront: panel firstResponder = %#x, want panel %#x", got, p.panel)
	}
	if rowFocused.Load() != 0 || row2Focused.Load() != 0 || plainInputFocused.Load() != 0 {
		t.Errorf("spontaneous EventFocus after re-order: row=%d row2=%d input=%d, want all 0",
			rowFocused.Load(), row2Focused.Load(), plainInputFocused.Load())
	}

	// Intentional programmatic focus and key-view navigation inside the panel must still work.
	scope.Post(rowRef.Focus)
	if !pump(func() bool { return rowFocused.Load() == 1 }) {
		t.Fatalf("explicit Ref.Focus on row in overlay panel did not emit EventFocus (firstResponder=%#x)", ffi.GetID(p.panel, sel("firstResponder")))
	}
	if got, want := ffi.GetID(p.panel, sel("firstResponder")), find("row").native; got != want {
		t.Errorf("after Ref.Focus(row), panel firstResponder = %#x, want row %#x", got, want)
	}
	if !p.focused {
		t.Error("after Ref.Focus(row), panel.focused = false, want true")
	}

	ffi.Send(p.panel, sel("recalculateKeyViewLoop"))
	ffi.SendID(p.panel, sel("selectNextKeyView:"), find("row").native)
	if !pump(func() bool { return row2Focused.Load() == 1 }) {
		t.Errorf("selectNextKeyView: in overlay panel did not focus row2 (firstResponder=%#x)", ffi.GetID(p.panel, sel("firstResponder")))
	}

	scope.Post(plainInputRef.Focus)
	if !pump(func() bool { return plainInputFocused.Load() == 1 }) {
		t.Errorf("explicit Ref.Focus on input in overlay panel did not emit EventFocus (firstResponder=%#x)", ffi.GetID(p.panel, sel("firstResponder")))
	}

	scope.Post(func() { openPlain.Set(false) })
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("plain overlay panel did not close")
	}

	// Opening an overlay with an AutoFocus input must focus that input and not the pressable sibling before it.
	scope.Post(func() { openAutoFocus.Set(true) })
	if !pump(func() bool {
		return find("auto-menu") != nil && overlayPanelOf(find("auto-menu")) != nil && autoInputFocused.Load() == 1
	}) {
		t.Fatalf("AutoFocus input in overlay panel did not receive EventFocus (autoInput=%d, autoRow=%d)",
			autoInputFocused.Load(), autoRowFocused.Load())
	}
	drain(50 * time.Millisecond)
	if autoRowFocused.Load() != 0 {
		t.Errorf("pressable sibling before AutoFocus input received EventFocus %d times, want 0", autoRowFocused.Load())
	}
	ap := overlayPanelOf(find("auto-menu"))
	if !ap.focused {
		t.Error("AutoFocus overlay panel.focused = false, want true")
	}

	scope.Post(func() { openAutoFocus.Set(false) })
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("AutoFocus overlay panel did not close")
	}
}

// An overlay anchored near the top of a window right below the menu bar whose
// shadow margin extends into the menu bar and whose origin is fractional must
// not be clamped by AppKit or drift out of alignment with its owner window,
// so pressing a compact button inside it succeeds.
func TestOverlayPanelTopNearMenuBarPress(t *testing.T) {
	onMain(func() { overlayPanelTopNearMenuBarPress(t) })
}

func overlayPanelTopNearMenuBarPress(t *testing.T) {
	loadAppKit()
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
	defer ffi.Send(pool, sel("drain"))
	screens := screenFrames("visibleFrame")
	if len(screens) == 0 {
		t.Skip("no native display")
	}
	visible := screens[0]
	const winW, winH = 320.0, 220.0
	winY := visible.Origin.Y + visible.Size.Height - winH
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(visible.Origin.X+100, winY, winW, winH), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	defer func() {
		ffi.Send(window, sel("close"))
		ffi.Send(window, selRelease)
	}()

	var pressed atomic.Int32
	var open *core.Signal[bool]
	ev := NewView(func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(winW), Height: core.Pt(winH)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(40.5), Top: core.Pt(10.5),
				Width: core.Pt(80), Height: core.Pt(24)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{
						Width:        core.Pt(160),
						Height:       core.Pt(260),
						Background:   core.RGB(0xeeeeee),
						ShadowRadius: 40,
						ShadowOffset: core.Point{Y: 16},
						ShadowColor:  core.RGBA(0x000000, 0.16),
					},
					Children: []core.Node{
						core.View{TestID: "row", Role: core.RoleButton, Label: "Row", OnPress: func(core.PressEvent) { pressed.Add(1); open.Set(false) },
							Style: core.Style{Position: core.Absolute, Left: core.Pt(8), Top: core.Pt(10), Width: core.Pt(140), Height: core.Pt(24)}},
					}}
			}},
		}}
	}, Options{Width: winW, Height: winH})
	defer ev.Close()
	ffi.SendID(window, sel("setContentView:"), objc.ID(ev.Handle()))
	ffi.Send(window, sel("orderFrontRegardless"))

	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := ffi.GetIDOfUintIDIDBool(app, sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), uint(^uint64(0)), until, mode, true); e != 0 {
				ffi.SendID(app, sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	if !pump(func() bool { return find("menu") != nil && overlayPanelOf(find("menu")) != nil }) {
		t.Fatal("the overlay panel did not open")
	}
	menu, row := find("menu"), find("row")
	p := overlayPanelOf(menu)
	panel := ffi.GetRect(p.panel, selFrame)
	if top, visTop := panel.Origin.Y+panel.Size.Height, visible.Origin.Y+visible.Size.Height; top <= visTop {
		t.Errorf("overlay panel top %g was clamped to visibleFrame top %g (panel=%v)", top, visTop, panel)
	}
	ts := &testSurface{s: ev.s, fixed: true}
	ev.s.testPointer = &apple.CGPoint{}
	mf := menu.nativeFrame()
	rf := row.nativeFrame()
	at := driver.Point{
		X: mf.Origin.X + rf.Origin.X + rf.Size.Width/2,
		Y: mf.Origin.Y + rf.Origin.Y + rf.Size.Height/2,
	}
	if got := ts.hit(at); got != row.native {
		t.Errorf("a press at %v hits %v, want the row %v (panel=%v)", at, got, row.native, ffi.GetRect(p.panel, selFrame))
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ts.Press(at, 0, driver.Modifiers{})
	}()
	if !pump(func() bool {
		select {
		case <-done:
			return pressed.Load() == 1
		default:
			return false
		}
	}) {
		t.Errorf("the row was pressed %d times, want once", pressed.Load())
	}
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("the panel stayed after its overlay closed")
	}
}
