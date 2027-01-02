//go:build darwin && !ios

package macos

import (
	"math"
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

type splitTestEvent struct {
	name string
	data any
}

func newTestSplitHarness(t *testing.T, winW, winH, splitW, splitH float64) (*surface, objc.ID, *splitView, *[]splitTestEvent, func()) {
	t.Helper()
	loadAppKit()
	window := objc.ID(classWindow).Send(selAlloc).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		apple.Rect(0, 0, winW, winH),
		uint(styleTitled|styleClosable|styleMiniaturizable|styleResizable),
		uint(2),
		false,
	)
	window.Send(sel("setReleasedWhenClosed:"), false)
	s := newSurface(Options{Width: driver.Points(winW), Height: driver.Points(winH)}, false)
	s.window, s.id = window, 1
	s.env.ReduceMotion = true
	window.Send(sel("setContentView:"), s.native)
	s.native.Send(selSetFrame, apple.Rect(0, 0, winW, winH))

	// Create root view + 3 column box views + native host view.
	s.views = make([]*view, 16)
	makeBox := func(id driver.NodeID) *view {
		v := s.create(driver.KindView, id)
		s.views[id] = v
		return v
	}
	root := makeBox(1)
	root.place(driver.Bounds{Size: driver.Size{Width: driver.Points(splitW), Height: driver.Points(splitH)}})
	s.native.Send(selAddSubview, root.native)

	for _, id := range []driver.NodeID{2, 3, 4} {
		b := makeBox(id)
		b.up = root
		b.place(driver.Bounds{Size: driver.Size{Width: driver.Points(splitW), Height: driver.Points(splitH)}})
		root.native.Send(selAddSubview, b.native)
	}
	host := makeBox(5)
	host.kind = driver.KindNative
	host.up = root
	host.place(driver.Bounds{Size: driver.Size{Width: driver.Points(splitW), Height: driver.Points(splitH)}})
	root.native.Send(selAddSubview, host.native)

	events := new([]splitTestEvent)
	cx := driver.NewNativeContext(func(name string, data any) {
		*events = append(*events, splitTestEvent{name: name, data: data})
		if name == "layout" {
			if m, ok := data.(map[string][]float64); ok {
				for at, colName := range splitColumnNames {
					if r := m[colName]; len(r) == 4 {
						id := driver.NodeID(2 + at)
						if v := s.viewOf(id); v != nil {
							v.place(driver.Bounds{
								Origin: driver.Point{X: driver.Points(r[0]), Y: driver.Points(r[1])},
								Size:   driver.Size{Width: driver.Points(r[2]), Height: driver.Points(r[3])},
							})
						}
					}
				}
			}
		}
	}, func(driver.Size) {})

	sp := newSplitView(s, cx).(*splitView)
	host.component = sp
	host.componentView = sp.holder
	sp.holder.Send(selSetFrame, apple.Rect(0, 0, splitW, splitH))
	host.native.Send(selAddSubview, sp.holder)

	cleanup := func() {
		sp.Close()
		s.clearWindowSearch()
		for _, v := range s.views {
			if v != nil && !v.deleted {
				s.delete(v, false)
			}
		}
		delete(surfaces, s)
		delete(views, s.native)
		s.native.Send(selRelease)
		window.Send(sel("close"))
		window.Send(selRelease)
	}
	return s, window, sp, events, cleanup
}

func toolbarItemIDs(window objc.ID) []string {
	tb := window.Send(sel("toolbar"))
	if tb == 0 {
		return nil
	}
	items := tb.Send(sel("items"))
	n := objc.Send[uint](items, sel("count"))
	out := make([]string, 0, n)
	for i := range n {
		item := items.Send(sel("objectAtIndex:"), i)
		out = append(out, apple.GoString(item.Send(sel("itemIdentifier"))))
	}
	return out
}

func toolbarItemLabel(window objc.ID, id string) string {
	tb := window.Send(sel("toolbar"))
	if tb == 0 {
		return ""
	}
	items := tb.Send(sel("items"))
	n := objc.Send[uint](items, sel("count"))
	for i := range n {
		item := items.Send(sel("objectAtIndex:"), i)
		if apple.GoString(item.Send(sel("itemIdentifier"))) == id {
			return apple.GoString(item.Send(sel("label")))
		}
	}
	return ""
}

func TestSplitViewIsAnNSSplitViewController(t *testing.T) {
	onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		s, window, sp, events, cleanup := newTestSplitHarness(t, 1000, 600, 1000, 600)
		defer cleanup()

		// Add a pressable button inside each column box to verify hit-testing through NsgoSplitContainer.
		buttons := [3]*view{}
		for i := range 3 {
			btn := s.create(driver.KindView, driver.NodeID(10+i))
			s.views[btn.id] = btn
			btn.up = s.views[2+i]
			btn.events = 1 << driver.EventPress
			btn.place(driver.Bounds{
				Origin: driver.Point{X: 16, Y: 20},
				Size:   driver.Size{Width: 100, Height: 36},
			})
			s.views[2+i].native.Send(selAddSubview, btn.native)
			buttons[i] = btn
		}

		s.inBatch = true
		sp.SetProp("sidebar", driver.NodeID(2))
		sp.SetProp("content", driver.NodeID(3))
		sp.SetProp("detail", driver.NodeID(4))
		sp.SetProp("visibility", "all")
		sp.SetProp("compact", false)
		sp.SetProp("showSidebarLabel", "Show Sidebar")
		sp.SetProp("hideSidebarLabel", "Hide Sidebar")
		sp.SetProp("sidebarWidth", []float64{180, 240, 320})
		sp.SetProp("contentWidth", []float64{220, 300, 420})
		s.inBatch = false
		s.settleSplits()
		s.native.Send(sel("layoutSubtreeIfNeeded"))

		if sp.controller == 0 || !sp.hasItems || !sp.triple {
			t.Fatalf("NSSplitViewController not configured: controller=%v hasItems=%v triple=%v", sp.controller, sp.hasItems, sp.triple)
		}
		if n := objc.Send[uint](sp.controller.Send(sel("splitViewItems")), sel("count")); n != 3 {
			t.Fatalf("splitViewItems count = %d, want 3", n)
		}
		if b := objc.Send[int](sp.items[0], sel("behavior")); b != splitItemBehaviorSidebar {
			t.Errorf("sidebar item behavior = %d, want %d (sidebarWithViewController:)", b, splitItemBehaviorSidebar)
		}
		glassClass := apple.Class("NSGlassEffectView")
		if glassClass != 0 {
			foundGlass := false
			for p := sp.hosts[0].Send(sel("view")).Send(selSuperview); p != 0 && p != sp.holder; p = p.Send(selSuperview) {
				if objc.Send[bool](p, sel("isKindOfClass:"), glassClass) {
					foundGlass = true
					break
				}
			}
			if !foundGlass {
				t.Error("sidebar item is not wrapped in NSGlassEffectView on macOS 26+")
			}
		}
		if gotMin := objc.Send[float64](sp.items[0], sel("minimumThickness")); gotMin != 180 {
			t.Errorf("sidebar minimumThickness = %v, want 180", gotMin)
		}
		if gotMax := objc.Send[float64](sp.items[0], sel("maximumThickness")); gotMax != 320 {
			t.Errorf("sidebar maximumThickness = %v, want 320", gotMax)
		}
		if gotMin := objc.Send[float64](sp.items[1], sel("minimumThickness")); gotMin != 220 {
			t.Errorf("content minimumThickness = %v, want 220", gotMin)
		}
		if gotMax := objc.Send[float64](sp.items[1], sel("maximumThickness")); gotMax != 420 {
			t.Errorf("content maximumThickness = %v, want 420", gotMax)
		}
		sW := objc.Send[apple.CGRect](sp.hosts[0].Send(sel("view")), selBounds).Size.Width
		cW := objc.Send[apple.CGRect](sp.hosts[1].Send(sel("view")), selBounds).Size.Width
		// On macOS 26, AppKit's floating Liquid Glass sidebar insets the host
		// view inside the 240pt sidebar column (by 8pt), while earlier/newer
		// releases may report the full 240pt.
		sidebarOK := math.Abs(sW-240) <= 2 || (glassClass != 0 && sW >= 224 && sW <= 242)
		if !sidebarOK || math.Abs(cW-300) > 2 {
			t.Errorf("initial widths = (sidebar=%v, content=%v), want (~240 or glass-inset, ~300)", sW, cW)
		}
		if got := float64(s.views[2].frame.Size.Width); math.Abs(got-sW) > 2 {
			t.Errorf("initial sidebar box width = %v, want host width %v", got, sW)
		}
		if !slices.Contains(toolbarItemIDs(window), toolbarToggleSidebarItemID) {
			t.Errorf("toolbar items = %v, want %s", toolbarItemIDs(window), toolbarToggleSidebarItemID)
		}
		if lbl := toolbarItemLabel(window, toolbarToggleSidebarItemID); lbl != "Hide Sidebar" {
			t.Errorf("toolbar toggle label = %q, want Hide Sidebar", lbl)
		}
		toggleMenuItem := objc.ID(apple.Class("NSMenuItem")).Send(selAlloc).Send(sel("initWithTitle:action:keyEquivalent:"),
			apple.NSString("Toggle Sidebar"), sel("toggleSidebar:"), apple.NSString(""))
		defer toggleMenuItem.Send(selRelease)
		if !objc.Send[bool](window, sel("validateMenuItem:"), toggleMenuItem) {
			t.Error("window validateMenuItem: disabled toggleSidebar:")
		}

		// Verify hit-testing reaches pressable buttons in every adopted column box.
		// NSView.hitTest: takes a point in the receiver's superview coordinates.
		up := objc.ID(apple.Msg(s.native, selSuperview))
		for i, btn := range buttons {
			box := s.views[2+i]
			pt := apple.CGPoint{X: float64(box.frame.Origin.X) + 40, Y: float64(box.frame.Origin.Y) + 32}
			if up != 0 {
				pt = objc.Send[apple.CGPoint](s.native, sel("convertPoint:toView:"), pt, up)
			}
			got := apple.MsgPointID(s.native, selHitTest, pt)
			if got != btn.native {
				t.Errorf("column %d hitTest(%v) = %v, want button %v (box frame=%v)", i, pt, got, btn.native, box.frame)
			}
		}

		// Divider drag updates sidebar width by +50pt (preserving any Liquid
		// Glass inset) and clamps to maximumThickness (320).
		sv := sp.controller.Send(sel("splitView"))
		sv.Send(sel("setPosition:ofDividerAtIndex:"), 290.0, 0)
		sv.Send(sel("layoutSubtreeIfNeeded"))
		wantAfterDrag := sW + 50
		if got := float64(s.views[2].frame.Size.Width); math.Abs(got-wantAfterDrag) > 2 {
			t.Errorf("sidebar box width after divider drag = %v, want ~%v (initial %v + 50)", got, wantAfterDrag, sW)
		}
		sv.Send(sel("setPosition:ofDividerAtIndex:"), 450.0, 0)
		sv.Send(sel("layoutSubtreeIfNeeded"))
		if got := float64(s.views[2].frame.Size.Width); got > 322 {
			t.Errorf("sidebar box width exceeded max 320: %v", got)
		}

		// App-driven visibility changes collapse items without reporting "visibility".
		*events = nil
		sp.SetProp("visibility", "doubleColumn")
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if !objc.Send[bool](sp.items[0], sel("isCollapsed")) || objc.Send[bool](sp.items[1], sel("isCollapsed")) {
			t.Error("doubleColumn did not collapse sidebar alone")
		}
		if lbl := toolbarItemLabel(window, toolbarToggleSidebarItemID); lbl != "Show Sidebar" {
			t.Errorf("collapsed toolbar toggle label = %q, want Show Sidebar", lbl)
		}
		if !slices.Equal(s.coveredSplitColumns(), []driver.NodeID{2}) {
			t.Errorf("coveredSplitColumns in doubleColumn = %v, want [2]", s.coveredSplitColumns())
		}

		sp.SetProp("visibility", "detailOnly")
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if !objc.Send[bool](sp.items[0], sel("isCollapsed")) || !objc.Send[bool](sp.items[1], sel("isCollapsed")) {
			t.Error("detailOnly did not collapse sidebar and content")
		}
		if !slices.Equal(s.coveredSplitColumns(), []driver.NodeID{2, 3}) {
			t.Errorf("coveredSplitColumns in detailOnly = %v, want [2 3]", s.coveredSplitColumns())
		}
		for _, ev := range *events {
			if ev.name == "visibility" {
				t.Errorf("app-driven visibility emitted unexpected event: %+v", ev)
			}
		}

		// User toggleSidebar: from detailOnly expands back to all and emits "visibility".
		*events = nil
		window.Send(sel("toggleSidebar:"), objc.ID(0))
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if objc.Send[bool](sp.items[0], sel("isCollapsed")) || objc.Send[bool](sp.items[1], sel("isCollapsed")) {
			t.Error("toggleSidebar: from detailOnly did not expand both sidebar and content")
		}
		visEvents := []string{}
		for _, ev := range *events {
			if ev.name == "visibility" {
				visEvents = append(visEvents, ev.data.(string))
			}
		}
		if !slices.Equal(visEvents, []string{"all"}) {
			t.Errorf("visibility events after toggle expand = %v, want [all]", visEvents)
		}

		// Controlled rejection: app keeps "detailOnly" and bumps revision -> split collapses again.
		sp.SetProp("revision", 1)
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if !objc.Send[bool](sp.items[0], sel("isCollapsed")) || !objc.Send[bool](sp.items[1], sel("isCollapsed")) {
			t.Error("revision bump did not restore controlled visibility detailOnly")
		}

		// Expand to all, then simulate AppKit collapsing item 0 directly.
		sp.SetProp("visibility", "all")
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		*events = nil
		sp.items[0].Send(sel("setCollapsed:"), true)
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		visEvents = nil
		for _, ev := range *events {
			if ev.name == "visibility" {
				visEvents = append(visEvents, ev.data.(string))
			}
		}
		if !slices.Equal(visEvents, []string{"doubleColumn"}) {
			t.Errorf("direct item collapse emitted %v, want [doubleColumn]", visEvents)
		}
	})
}

func TestSplitViewTwoColumnsAndCompactModeOnMacOS(t *testing.T) {
	onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		s, window, sp, events, cleanup := newTestSplitHarness(t, 900, 600, 900, 600)
		defer cleanup()

		s.inBatch = true
		sp.SetProp("sidebar", driver.NodeID(2))
		sp.SetProp("detail", driver.NodeID(4))
		sp.SetProp("visibility", "doubleColumn")
		sp.SetProp("compact", false)
		s.inBatch = false
		s.settleSplits()
		s.native.Send(sel("layoutSubtreeIfNeeded"))

		if sp.triple || objc.Send[uint](sp.controller.Send(sel("splitViewItems")), sel("count")) != 2 {
			t.Fatalf("two-column split item count mismatch: triple=%v", sp.triple)
		}
		if objc.Send[bool](sp.items[0], sel("isCollapsed")) {
			t.Error("two-column doubleColumn should keep sidebar expanded")
		}

		// Toggle sidebar in 2-column mode emits detailOnly.
		*events = nil
		window.Send(sel("toggleSidebar:"), objc.ID(0))
		if !objc.Send[bool](sp.items[0], sel("isCollapsed")) {
			t.Error("toggleSidebar did not collapse 2-column sidebar")
		}
		if !slices.Contains(*events, splitTestEvent{name: "visibility", data: "detailOnly"}) {
			t.Errorf("2-column toggle events = %+v, want visibility detailOnly", *events)
		}

		// Enter compact mode with detailOnly.
		sp.SetProp("visibility", "detailOnly")
		sp.SetProp("compact", true)
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if !sp.collapsed {
			t.Fatal("compact=true did not enter compact mode")
		}
		if !slices.Equal(s.coveredSplitColumns(), []driver.NodeID{2}) {
			t.Errorf("compact detailOnly covered = %v, want [2]", s.coveredSplitColumns())
		}
		if got := float64(s.views[4].frame.Size.Width); math.Abs(got-900) > 2 {
			t.Errorf("compact detail width = %v, want ~900", got)
		}

		// Back in compact mode steps back to column 0 (sidebar).
		*events = nil
		if !s.backSplitColumn() {
			t.Error("backSplitColumn returned false from detail")
		}
		if !slices.Contains(*events, splitTestEvent{name: "compactColumn", data: 0}) {
			t.Errorf("backSplitColumn events = %+v, want compactColumn 0", *events)
		}

		// Return to expanded mode.
		sp.SetProp("visibility", "all")
		sp.SetProp("compact", false)
		s.native.Send(sel("layoutSubtreeIfNeeded"))
		if sp.collapsed || objc.Send[bool](sp.items[0], sel("isCollapsed")) {
			t.Error("expanding from compact did not restore NSSplitViewController")
		}
	})
}

func TestSplitViewEmbeddedAndToolbarSearchCoexistence(t *testing.T) {
	onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		// Embedded split (600x360 inside 1000x600 window) does not attach a window toolbar.
		s, window, sp, _, cleanup := newTestSplitHarness(t, 1000, 600, 600, 360)
		defer cleanup()

		s.inBatch = true
		sp.SetProp("sidebar", driver.NodeID(2))
		sp.SetProp("detail", driver.NodeID(4))
		sp.SetProp("visibility", "all")
		s.inBatch = false
		s.settleSplits()
		s.native.Send(sel("layoutSubtreeIfNeeded"))

		if window.Send(sel("toolbar")) != 0 {
			t.Errorf("embedded split unexpectedly attached a window toolbar: %v", toolbarItemIDs(window))
		}

		// Resize split to fill the window + attach an active screen search -> both toolbar items coexist.
		s.views[1].place(driver.Bounds{Size: driver.Size{Width: 1000, Height: 600}})
		s.views[5].place(driver.Bounds{Size: driver.Size{Width: 1000, Height: 600}})
		sp.holder.Send(selSetFrame, apple.Rect(0, 0, 1000, 600))
		s.views[4].screen = &screenState{search: &driver.ScreenSearchConfig{Placeholder: "Filter"}}
		s.searchDirty = true
		s.settleSplits()
		s.native.Send(sel("layoutSubtreeIfNeeded"))

		ids := toolbarItemIDs(window)
		if !slices.Contains(ids, toolbarToggleSidebarItemID) || !slices.Contains(ids, toolbarSearchItemID) {
			t.Errorf("toolbar items = %v, want both %s and %s", ids, toolbarToggleSidebarItemID, toolbarSearchItemID)
		}

		// Clearing screen search keeps the sidebar toggle item.
		s.views[4].screen = nil
		s.searchDirty = true
		s.settleSplits()
		ids = toolbarItemIDs(window)
		if !slices.Contains(ids, toolbarToggleSidebarItemID) || slices.Contains(ids, toolbarSearchItemID) {
			t.Errorf("after clearing search, toolbar items = %v, want only toggle", ids)
		}
	})
}
