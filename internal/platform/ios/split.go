//go:build ios

package ios

import (
	"math"
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// base.SplitView on iOS, after NSH's split.rs: a UISplitViewController
// (driver.SplitViewComponent) whose columns hold the views of the boxes
// base lays each column out in, which the core keeps where the split last
// reported the column. A box's view leaves its parent for its column's
// controller, and a container there whose bounds start at the box's
// frame keeps the box at the column's corner whatever the core thinks.
//
// Expanded, each column is a controller of this file's (the split wraps
// it in a navigation controller whose bar stays hidden, as the columns'
// pages draw their own headers): the split floats the sidebar in Liquid
// Glass on iPadOS 26, brings it in with a swipe from the edge, and shows
// its displayModeButtonItem, which the top page of the first column shown
// carries in its header. Which columns show is the app's visibility,
// applied as the preferred display mode; what the user or the system
// shows instead is reported ("visibility").
//
// Collapsed (the "compact" prop, as the app's CompactWidth says, applied
// as the split's horizontal size class), the split shows its compact
// column: a navigation controller, its bar hidden too, of a page per
// column up to the first the visibility shows, each holding its column's
// box. A column's first page gets a back button to the column before, and
// the swipe from the edge goes back to it; either reports the column
// ("compactColumn").

// UISplitViewController's enumerations.
const (
	splitStyleDouble, splitStyleTriple = 1, 2

	splitColumnPrimary, splitColumnSupplementary, splitColumnSecondary, splitColumnCompact = 0, 1, 2, 3

	splitModeAutomatic, splitModeSecondaryOnly, splitModeOneBeside, splitModeOneOver = 0, 1, 2, 3
	splitModeTwoBeside, splitModeTwoOver, splitModeTwoDisplace                       = 4, 5, 6

	splitBehaviorTile, splitBehaviorOverlay, splitBehaviorDisplace = 1, 2, 3

	sizeClassCompact, sizeClassRegular = 1, 2
)

// The visibilities, as base.ColumnVisibility orders them, and their names
// in the component's props and events.
const (
	splitAll = iota
	splitDouble
	splitDetailOnly
)

var splitNames = []string{"all", "doubleColumn", "detailOnly"}

var splitColumnNames = []string{"sidebar", "content", "detail"}

// splitDisplayMode is the display mode that shows visibility with triple
// columns, as behavior lays them out: beside the detail where the columns
// tile, over it where they overlay, displacing it where they displace.
func splitDisplayMode(visibility int, triple bool, behavior int) int {
	switch {
	case visibility == splitDetailOnly:
		return splitModeSecondaryOnly
	case visibility == splitAll && triple:
		switch behavior {
		case splitBehaviorOverlay:
			return splitModeTwoOver
		case splitBehaviorDisplace:
			return splitModeTwoDisplace
		}
		return splitModeTwoBeside
	case behavior == splitBehaviorOverlay:
		// Two columns' all and three's double column: one column beside
		// or over the detail.
		return splitModeOneOver
	}
	return splitModeOneBeside
}

// splitVisibilityOf is the visibility display mode mode shows with
// triple columns, -1 for automatic.
func splitVisibilityOf(mode int, triple bool) int {
	switch mode {
	case splitModeSecondaryOnly:
		return splitDetailOnly
	case splitModeOneBeside, splitModeOneOver:
		if triple {
			return splitDouble
		}
		return splitAll
	case splitModeTwoBeside, splitModeTwoOver, splitModeTwoDisplace:
		return splitAll
	}
	return -1
}

// splitCompactColumns is how many columns the collapsed split's stack
// shows for visibility: up to the first it shows.
func splitCompactColumns(visibility int, triple bool) int {
	switch visibility {
	case splitDouble:
		if triple {
			return 2
		}
		return 1
	case splitDetailOnly:
		if triple {
			return 3
		}
		return 2
	}
	return 1
}

// splitView is one base.SplitView's split.
type splitView struct {
	s  *surface
	cx *driver.NativeContext
	// holder is the component's view, which the controller's fills.
	holder, controller, compactNav objc.ID
	// hosts are the expanded columns' controllers and pages the collapsed
	// stack's, by column; containers the view in each that the column's
	// box goes in.
	hosts, pages [3]objc.ID
	containers   map[objc.ID]objc.ID
	// boxes are the views of the columns' boxes, by NodeID.
	boxes [3]driver.NodeID
	// triple: the split has a content column.
	triple bool
	// requested is the visibility the app asks for, revision what the
	// component bumps to show it again, applied the pair last applied.
	requested, revision int
	applied             [2]int
	appliedOK           bool
	// compact is the app's: the split collapses.
	compact, compactSet bool
	// widths are the sidebar's and content's {min, ideal, max}, applied
	// what the controller has.
	widths, appliedWidths [2][]float64
	// collapsed: the boxes are in pages; compactCount pages are in the
	// stack.
	collapsed    bool
	compactCount int
	// shown is what the expanded split showed last, -1 before it shows.
	shown int
	// reported is the last "layout" event's frames.
	reported map[string][]float64
	// button is the screen whose header carries the sidebar button, item
	// that button, and labels what it says to show and to hide the
	// sidebar.
	button *view
	item   objc.ID
	labels [2]string
	// dirty: props changed since the split last took them. appeared: the
	// split has shown, so a change of what it shows is the user's or the
	// system's, not its first.
	dirty, appeared, closed bool
}

var (
	classSplitController, classSplitColumn, classSplitHolder, classSplitNavDelegate objc.Class
	splitNavDelegate                                                                objc.ID
	// splitsOf finds a split by its controller, a host or page, its
	// holder or its compact stack.
	splitsOf = map[objc.ID]*splitView{}
)

func registerSplit() {
	reported := func(self objc.ID) {
		if sp := splitsOf[self]; sp != nil {
			sp.settle()
		}
	}
	classSplitController = register("NsgoSplitController", apple.Class("UISplitViewController"),
		[]*objc.Protocol{ffi.GetProtocol("UISplitViewControllerDelegate")}, []objc.MethodDef{
			{Cmd: sel("viewDidLayoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
				apple.Super(self, cmd)
				reported(self)
			}},
			{Cmd: sel("viewDidAppear:"), Fn: func(self objc.ID, cmd objc.SEL, animated bool) {
				apple.SuperBool(self, cmd, animated)
				if sp := splitsOf[self]; sp != nil {
					sp.appeared = true
				}
			}},
			// The user (the sidebar button, a swipe from the edge, a press
			// beside an overlaid column) or the system changed what shows.
			{Cmd: sel("splitViewController:willChangeToDisplayMode:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, mode int) {
				if sp := splitsOf[self]; sp != nil {
					sp.displayModeChanged(mode)
				}
			}},
			// Expanding shows the app's visibility.
			{Cmd: sel("splitViewController:displayModeForExpandingToProposedDisplayMode:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, proposed int) int {
				if sp := splitsOf[self]; sp != nil && sp.controller != 0 {
					return splitDisplayMode(sp.requested, sp.triple, ffi.GetInt(sp.controller, sel("splitBehavior")))
				}
				return proposed
			}},
			// The sidebar button shows or hides the sidebar.
			{Cmd: sel("nsgoToggleSidebar:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if sp := splitsOf[self]; sp != nil {
					sp.toggleSidebar()
				}
			}},
			{Cmd: sel("splitViewControllerDidCollapse:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { reported(self) }},
			{Cmd: sel("splitViewControllerDidExpand:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) { reported(self) }},
		})
	classSplitColumn = register("NsgoSplitColumn", apple.Class("UIViewController"), nil, []objc.MethodDef{
		// The split wraps an expanded column's controller in a navigation
		// controller, whose bar stays hidden: the pages draw their own.
		{Cmd: sel("viewWillLayoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if nav := ffi.GetID(self, sel("navigationController")); nav != 0 && !ffi.GetBool(nav, sel("isNavigationBarHidden")) {
				ffi.SendBoolBool(nav, sel("setNavigationBarHidden:animated:"), true, false)
			}
		}},
		{Cmd: sel("viewDidLayoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := splitsOf[self]; sp != nil {
				sp.fitContainer(self)
				sp.report()
			}
		}},
		{Cmd: sel("viewSafeAreaInsetsDidChange"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := splitsOf[self]; sp != nil {
				sp.fitContainer(self)
				sp.report()
			}
		}},
	})
	classSplitHolder = register("NsgoSplitHolder", apple.Class("UIView"), nil, []objc.MethodDef{
		{Cmd: sel("layoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := splitsOf[self]; sp != nil && sp.controller != 0 {
				if v := ffi.GetID(sp.controller, sel("viewIfLoaded")); v != 0 {
					ffi.SendRect(v, selSetFrame, ffi.GetRect(self, selBounds))
				}
			}
		}},
		{Cmd: sel("didMoveToWindow"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := splitsOf[self]; sp != nil {
				sp.contain()
			}
		}},
	})
	classSplitNavDelegate = register("NsgoSplitNavDelegate", apple.Class("NSObject"),
		[]*objc.Protocol{ffi.GetProtocol("UINavigationControllerDelegate"), ffi.GetProtocol("UIGestureRecognizerDelegate")}, []objc.MethodDef{
			// The user went back to a column's page (the back button or the
			// swipe).
			{Cmd: sel("navigationController:didShowViewController:animated:"), Fn: func(_ objc.ID, _ objc.SEL, nav, _ objc.ID, _ bool) {
				if sp := splitsOf[nav]; sp != nil {
					sp.compactShown()
				}
			}},
			// The swipe from the edge goes back a column only from its
			// stack's first page: further ones go back in the column's
			// stack, by its own swipe.
			{Cmd: sel("gestureRecognizerShouldBegin:"), Fn: func(_ objc.ID, _ objc.SEL, g objc.ID) bool {
				for nav, sp := range splitsOf {
					if nav == sp.compactNav && ffi.GetID(nav, sel("interactivePopGestureRecognizer")) == g {
						return sp.canGoBackColumn()
					}
				}
				return false
			}},
		})
	splitNavDelegate = ffi.GetID(objc.ID(classSplitNavDelegate), selNew)
}

// newSplitView makes a split for the native view v of surface s.
func newSplitView(s *surface, cx *driver.NativeContext) driver.NativeComponent {
	if classSplitController == 0 {
		registerSplit()
	}
	sp := &splitView{s: s, cx: cx, shown: -1, containers: map[objc.ID]objc.ID{}, compactCount: 1}
	if s.splits == nil {
		s.splits = map[*splitView]bool{}
	}
	s.splits[sp] = true
	sp.holder = ffi.GetID(objc.ID(classSplitHolder), selNew)
	const flexibleSize = 2 | 16
	ffi.SendUint(sp.holder, sel("setAutoresizingMask:"), uint(flexibleSize))
	splitsOf[sp.holder] = sp
	host := func() objc.ID {
		c := ffi.GetID(objc.ID(classSplitColumn), selNew)
		root := ffi.GetID(c, sel("view"))
		container := ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
		ffi.SendID(root, selAddSubview, container)
		ffi.Send(container, selRelease)
		sp.containers[c] = container
		splitsOf[c] = sp
		return c
	}
	for i := range sp.hosts {
		sp.hosts[i], sp.pages[i] = host(), host()
	}
	sp.compactNav = ffi.GetID(objc.ID(apple.Class("UINavigationController")), selNew)
	ffi.SendBool(sp.compactNav, sel("setNavigationBarHidden:"), true)
	ffi.SendID(sp.compactNav, sel("setDelegate:"), splitNavDelegate)
	ffi.SendID(ffi.GetID(sp.compactNav, sel("interactivePopGestureRecognizer")), sel("setDelegate:"), splitNavDelegate)
	splitsOf[sp.compactNav] = sp
	return sp
}

// View implements driver.NativeComponent.
func (sp *splitView) View() any { return sp.holder }

// Command implements driver.NativeComponent.
func (sp *splitView) Command(string, any) {}

// SetProp implements driver.NativeComponent.
func (sp *splitView) SetProp(name string, value any) {
	switch name {
	case "visibility":
		sp.requested = max(slices.Index(splitNames, asString(value)), 0)
	case "showSidebarLabel":
		sp.labels[0] = asString(value)
	case "hideSidebarLabel":
		sp.labels[1] = asString(value)
	case "revision":
		sp.revision = asInt(value)
	case "compact":
		b, _ := value.(bool)
		sp.compact, sp.compactSet = b, true
	case "sidebarWidth", "contentWidth":
		w, _ := value.([]float64)
		sp.widths[min(slices.Index([]string{"sidebarWidth", "contentWidth"}, name), 1)] = w
	case "sidebar", "content", "detail":
		id, _ := value.(driver.NodeID)
		sp.adopt(slices.Index(splitColumnNames, name), id)
		if name == "content" {
			sp.triple = id != 0
		}
	}
	// The split takes the batch's props together, after it.
	sp.dirty = true
	if !sp.s.inBatch {
		sp.sync()
	}
}

func asString(v any) string { s, _ := v.(string); return s }

func asInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

// Close implements driver.NativeComponent.
func (sp *splitView) Close() {
	if sp.closed {
		return
	}
	sp.closed = true
	delete(sp.s.splits, sp)
	for i := range sp.boxes {
		sp.adopt(i, 0)
	}
	sp.setButton(nil)
	if sp.item != 0 {
		ffi.Send(sp.item, selRelease)
		sp.item = 0
	}
	if c := sp.controller; c != 0 {
		removeChildController(c)
		delete(splitsOf, c)
		ffi.Send(c, selRelease)
		sp.controller = 0
	}
	for c := range sp.containers {
		delete(splitsOf, c)
		ffi.Send(c, selRelease)
	}
	clear(sp.containers)
	delete(splitsOf, sp.compactNav)
	ffi.SendID(sp.compactNav, sel("setDelegate:"), objc.ID(0))
	ffi.Send(sp.compactNav, selRelease)
	delete(splitsOf, sp.holder)
	ffi.Send(sp.holder, selRelease)
}

// removeChildController takes c out of its parent and its view out of
// where it shows.
func removeChildController(c objc.ID) {
	ffi.SendID(c, sel("willMoveToParentViewController:"), objc.ID(0))
	if v := ffi.GetID(c, sel("viewIfLoaded")); v != 0 {
		ffi.Send(v, selRemoveFromSuperview)
	}
	ffi.Send(c, sel("removeFromParentViewController"))
}

// adopt makes box id column at's, taking its view into the column's
// controller, and gives the view of the box it held back to its parent.
func (sp *splitView) adopt(at int, id driver.NodeID) {
	if at < 0 || sp.boxes[at] == id {
		return
	}
	if old := sp.s.viewOf(sp.boxes[at]); old != nil && old.split == sp {
		old.split = nil
		ffi.Send(old.native, selRemoveFromSuperview)
		if up := old.up; up != nil && sp.s.views[up.id] == up {
			ffi.SendID(up.children(), selAddSubview, old.native)
		}
	}
	sp.boxes[at] = id
	if v := sp.s.viewOf(id); v != nil {
		v.split = sp
		sp.place(at)
	}
}

// host is the controller column at shows its box in now: the page of
// the collapsed stack, or the expanded column.
func (sp *splitView) host(at int) objc.ID {
	if sp.collapsed {
		return sp.pages[at]
	}
	return sp.hosts[at]
}

// place puts column at's box in the controller that shows it.
func (sp *splitView) place(at int) {
	v := sp.s.viewOf(sp.boxes[at])
	if v == nil || v.split != sp {
		return
	}
	container := sp.containers[sp.host(at)]
	if ffi.GetID(v.native, selSuperview) != container {
		ffi.SendID(container, selAddSubview, v.native)
	}
	sp.follow(v)
}

// placeBox puts box v, which the batch inserts, where its split shows it
// rather than in its parent.
func (sp *splitView) placeBox(v *view) {
	for at, id := range sp.boxes {
		if id == v.id {
			sp.place(at)
		}
	}
}

// follow moves the bounds of box v's container to the box's frame, so the
// box shows at its column's corner.
func (sp *splitView) follow(v *view) {
	container := ffi.GetID(v.native, selSuperview)
	if _, ok := sp.containers[sp.controllerOf(container)]; !ok || container == 0 {
		return
	}
	b := ffi.GetRect(container, selBounds)
	b.Origin = apple.CGPoint{X: float64(v.frame.Origin.X), Y: float64(v.frame.Origin.Y)}
	ffi.SendRect(container, sel("setBounds:"), b)
}

// controllerOf is the host or page whose container is container.
func (sp *splitView) controllerOf(container objc.ID) objc.ID {
	for c, ct := range sp.containers {
		if ct == container {
			return c
		}
	}
	return 0
}

// fitContainer sizes host c's container to its view within its
// horizontal safe area, clear of a floating sidebar beside it.
func (sp *splitView) fitContainer(c objc.ID) {
	container := sp.containers[c]
	if container == 0 {
		return
	}
	view := ffi.GetID(c, sel("view"))
	size := ffi.GetRect(view, selBounds).Size
	in := getEdgeInsets(view, sel("safeAreaInsets"))
	size.Width = max(size.Width-in.Left-in.Right, 0)
	b := ffi.GetRect(container, selBounds)
	ffi.SendRect(container, selSetFrame, apple.Rect(in.Left, 0, size.Width, size.Height))
	ffi.SendRect(container, sel("setBounds:"), apple.CGRect{Origin: b.Origin, Size: size})
}

// sync makes the controller for the columns there are, and applies what
// the app asks for.
func (sp *splitView) sync() {
	sp.dirty = false
	if sp.closed || sp.boxes[0] == 0 || sp.boxes[2] == 0 {
		return
	}
	sp.controllerForColumns()
	sp.applyCompact()
	sp.applyWidths()
	sp.settle()
}

// controllerForColumns makes the controller, again when the number of
// columns changes.
func (sp *splitView) controllerForColumns() {
	style := splitStyleDouble
	if sp.triple {
		style = splitStyleTriple
	}
	if sp.controller != 0 && ffi.GetInt(sp.controller, sel("style")) == style {
		return
	}
	sp.setButton(nil)
	if sp.item != 0 {
		ffi.Send(sp.item, selRelease)
		sp.item = 0
	}
	if old := sp.controller; old != 0 {
		removeChildController(old)
		delete(splitsOf, old)
		ffi.Send(old, selRelease)
	}
	c := ffi.GetIDOfInt(ffi.GetID(objc.ID(classSplitController), selAlloc), sel("initWithStyle:"), style)
	splitsOf[c] = sp
	sp.controller = c
	ffi.SendID(c, sel("setDelegate:"), c)
	ffi.SendBool(c, sel("setPresentsWithGesture:"), true)
	for at, host := range sp.hosts {
		if at == 1 && !sp.triple {
			continue
		}
		ffi.SendIDInt(c, sel("setViewController:forColumn:"), host, splitColumnFor(at))
		// The split wraps a column's controller in a navigation
		// controller: its bar stays hidden, as the pages draw their own.
		if nav := ffi.GetID(host, sel("navigationController")); nav != 0 {
			ffi.SendBool(nav, sel("setNavigationBarHidden:"), true)
		}
	}
	ffi.SendIDInt(c, sel("setViewController:forColumn:"), sp.compactNav, splitColumnCompact)
	view := ffi.GetID(c, sel("view"))
	const flexibleSize = 2 | 16
	ffi.SendUint(view, sel("setAutoresizingMask:"), uint(flexibleSize))
	ffi.SendRect(view, selSetFrame, ffi.GetRect(sp.holder, selBounds))
	ffi.SendID(sp.holder, selAddSubview, view)
	sp.appliedOK, sp.appliedWidths, sp.shown, sp.compactSet, sp.appeared = false, [2][]float64{}, -1, true, false
	sp.collapsed = false
	for at := range sp.boxes {
		sp.place(at)
	}
	sp.contain()
}

// splitColumnFor is the UISplitViewControllerColumn of column at.
func splitColumnFor(at int) int {
	switch at {
	case 0:
		return splitColumnPrimary
	case 1:
		return splitColumnSupplementary
	}
	return splitColumnSecondary
}

// contain makes the controller a child of the controller showing the
// split, for its appearance, traits and turns, once it is in a window.
func (sp *splitView) contain() {
	c := sp.controller
	if c == 0 || ffi.GetID(c, sel("parentViewController")) != 0 || ffi.GetID(sp.holder, sel("window")) == 0 {
		return
	}
	var parent objc.ID
	for r := ffi.GetID(sp.holder, sel("nextResponder")); r != 0; r = ffi.GetID(r, sel("nextResponder")) {
		if ffi.GetBoolOfClass(r, sel("isKindOfClass:"), apple.Class("UIViewController")) {
			parent = r
			break
		}
	}
	if parent == 0 {
		return
	}
	ffi.SendID(parent, sel("addChildViewController:"), c)
	ffi.SendID(c, sel("didMoveToParentViewController:"), parent)
	sp.applyCompact()
}

// applyCompact collapses the split, or keeps it expanded, as the app's
// "compact" says, by the horizontal size class it gives the controller.
func (sp *splitView) applyCompact() {
	c := sp.controller
	if c == 0 || !sp.compactSet {
		return
	}
	class := sizeClassRegular
	if sp.compact {
		class = sizeClassCompact
	}
	if ffi.GetBoolOfSel(c, sel("respondsToSelector:"), sel("traitOverrides")) {
		ffi.SendInt(ffi.GetID(c, sel("traitOverrides")), sel("setHorizontalSizeClass:"), class)
		sp.compactSet = false
		return
	}
	if parent := ffi.GetID(c, sel("parentViewController")); parent != 0 {
		traits := ffi.GetIDOfInt(objc.ID(apple.Class("UITraitCollection")), sel("traitCollectionWithHorizontalSizeClass:"), class)
		ffi.SendIDID(parent, sel("setOverrideTraitCollection:forChildViewController:"), traits, c)
		sp.compactSet = false
	}
}

// automaticDimension is UISplitViewControllerAutomaticDimension.
var automaticDimension = func() float64 {
	return math.Float64frombits(uint64(apple.Global(uikitPath, "UISplitViewControllerAutomaticDimension")))
}

// applyWidths gives the controller the columns' widths that changed
// since it last had them; an unset bound is UIKit's own.
func (sp *splitView) applyWidths() {
	c := sp.controller
	if c == 0 {
		return
	}
	names := [2]string{"Primary", "Supplementary"}
	for i, w := range sp.widths {
		if i == 1 && !sp.triple || slices.Equal(w, sp.appliedWidths[i]) {
			continue
		}
		dim := func(at int) float64 {
			if len(w) == 3 && w[at] > 0 {
				return w[at]
			}
			return automaticDimension()
		}
		setMin := func() { ffi.SendFloat(c, sel("setMinimum"+names[i]+"ColumnWidth:"), dim(0)) }
		setMax := func() { ffi.SendFloat(c, sel("setMaximum"+names[i]+"ColumnWidth:"), dim(2)) }
		// Raising the minimum past the last maximum sets the maximum
		// first, so the bounds never cross.
		if prev := sp.appliedWidths[i]; len(prev) == 3 && len(w) == 3 && prev[2] > 0 && w[0] > prev[2] {
			setMax()
			setMin()
		} else {
			setMin()
			setMax()
		}
		ffi.SendFloat(c, sel("setPreferred"+names[i]+"ColumnWidth:"), dim(1))
		sp.appliedWidths[i] = slices.Clone(w)
	}
}

// settle moves the boxes as the split collapsed or expanded, applies the
// app's visibility and reports where the columns are.
func (sp *splitView) settle() {
	c := sp.controller
	if c == 0 || sp.closed {
		return
	}
	request := [2]int{sp.requested, sp.revision}
	collapsed := ffi.GetBool(c, sel("isCollapsed"))
	if collapsed != sp.collapsed {
		sp.collapsed = collapsed
		if collapsed {
			sp.compactCount = splitCompactColumns(sp.requested, sp.triple)
			sp.applied, sp.appliedOK = request, true
			sp.setPages(false)
		} else {
			// The expanded split shows the app's visibility again.
			sp.appliedOK = false
		}
		for at := range sp.boxes {
			sp.place(at)
		}
	}
	if sp.collapsed {
		if !sp.appliedOK || sp.applied != request {
			sp.applied, sp.appliedOK = request, true
			sp.compactCount = splitCompactColumns(sp.requested, sp.triple)
			sp.setPages(true)
		}
	} else {
		sp.applyVisibility()
	}
	sp.updateButton()
	sp.report()
}

// columnsShown are the columns there are, in order.
func (sp *splitView) columnsShown() []int {
	if sp.triple {
		return []int{0, 1, 2}
	}
	return []int{0, 2}
}

// setPages gives the collapsed stack the pages of its first compactCount
// columns.
func (sp *splitView) setPages(animated bool) {
	cols := sp.columnsShown()
	n := min(sp.compactCount, len(cols))
	pages := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	for _, at := range cols[:n] {
		ffi.SendID(pages, sel("addObject:"), sp.pages[at])
	}
	animated = animated && ffi.GetID(sp.holder, sel("window")) != 0 && !sp.s.motionReduced()
	ffi.SendIDBool(sp.compactNav, sel("setViewControllers:animated:"), pages, animated)
	ffi.Send(pages, selRelease)
}

// applyVisibility shows the app's visibility while expanded, when it
// changed since it was last applied or the component asks to show it
// again: as the preferred display mode, animated in a window, and over
// what the user showed by showing and hiding the columns.
func (sp *splitView) applyVisibility() {
	request := [2]int{sp.requested, sp.revision}
	if sp.appliedOK && sp.applied == request {
		return
	}
	again := sp.appliedOK && sp.applied[0] == sp.requested
	sp.applied, sp.appliedOK = request, true
	c := sp.controller
	visibility, triple := sp.requested, sp.triple
	mode := splitDisplayMode(visibility, triple, ffi.GetInt(c, sel("splitBehavior")))
	sp.shown = visibility
	apply := func() {
		ffi.SendInt(c, sel("setPreferredDisplayMode:"), mode)
		if again && splitVisibilityOf(ffi.GetInt(c, sel("displayMode")), triple) != visibility {
			showSplitColumns(c, visibility, triple)
		}
	}
	if ffi.GetID(c, sel("viewIfLoaded")) == 0 || ffi.GetID(sp.holder, sel("window")) == 0 || sp.s.motionReduced() {
		apply()
		return
	}
	block := objcblock.New(func(objc.Block) { apply() })
	ffi.SendFloatBlock(objc.ID(apple.Class("UIView")), sel("animateWithDuration:animations:"), 0.3, block)
	ffi.BlockRelease(block)
}

// showSplitColumns shows the columns visibility shows and hides the
// others.
func showSplitColumns(c objc.ID, visibility int, triple bool) {
	switch {
	case visibility == splitDetailOnly:
		if triple {
			ffi.SendInt(c, sel("hideColumn:"), splitColumnSupplementary)
		}
		ffi.SendInt(c, sel("hideColumn:"), splitColumnPrimary)
	case visibility == splitDouble && triple:
		ffi.SendInt(c, sel("showColumn:"), splitColumnSupplementary)
		ffi.SendInt(c, sel("hideColumn:"), splitColumnPrimary)
	default:
		ffi.SendInt(c, sel("showColumn:"), splitColumnPrimary)
	}
}

// displayModeChanged reports what the expanded split is about to show,
// unless it is the app's visibility.
func (sp *splitView) displayModeChanged(mode int) {
	// Collapsing changes the mode too, which is no column the user showed.
	if sp.collapsed || ffi.GetBool(sp.controller, sel("isCollapsed")) || sp.compact || !sp.appeared {
		return
	}
	shown := splitVisibilityOf(mode, sp.triple)
	if shown < 0 || shown == sp.shown {
		return
	}
	sp.shown = shown
	sp.updateButtonAfter()
	if shown == sp.requested {
		return
	}
	sp.cx.Emit("visibility", splitNames[shown])
}

// compactShown follows the collapsed stack after the user went back: the
// column on top shows.
func (sp *splitView) compactShown() {
	n := int(ffi.GetUint(ffi.GetID(sp.compactNav, sel("viewControllers")), sel("count")))
	sp.updateButton()
	sp.report()
	if !sp.collapsed || n <= 0 || n >= sp.compactCount {
		return
	}
	sp.compactCount = n
	sp.cx.Emit("compactColumn", sp.columnsShown()[n-1])
}

// canGoBackColumn reports whether the collapsed stack goes back a column:
// it shows more than one, and the top one's stack is at its first page.
func (sp *splitView) canGoBackColumn() bool {
	if !sp.collapsed || sp.compactCount < 2 {
		return false
	}
	top := sp.columnsShown()[sp.compactCount-1]
	screen := sp.topScreen(top)
	return screen == nil || !screen.bar.config.CanGoBack
}

// goBackColumn goes back from column at's first page to the column
// before, as the back button on it asks.
func (sp *splitView) goBackColumn() {
	if sp.canGoBackColumn() {
		ffi.SendBool(sp.compactNav, sel("popViewControllerAnimated:"), !sp.s.motionReduced())
	}
}

// columnOf is the column whose box holds screen v directly (no screen
// between them), -1 for none.
func (sp *splitView) columnOf(v *view) int {
	for p := v.up; p != nil; p = p.up {
		if p.split == sp {
			return slices.Index(sp.boxes[:], p.id)
		}
		if p.bar != nil {
			return -1
		}
	}
	return -1
}

// topScreen is the top page of column at's stack: the top screen of the
// first stack in its box.
func (sp *splitView) topScreen(at int) *view {
	box := sp.s.viewOf(sp.boxes[at])
	if box == nil {
		return nil
	}
	var find func(native objc.ID) *view
	find = func(native objc.ID) *view {
		for _, sub := range apple.Subviews(native) {
			if v := views[sub]; v != nil && v.bar != nil {
				if stack := sp.s.stackOf(v); stack != nil {
					return sp.s.topScreen(stack)
				}
				return v
			}
			if found := find(sub); found != nil {
				return found
			}
		}
		return nil
	}
	return find(box.native)
}

// backTitle is the title of the back button screen v's header shows to
// the column before, in the collapsed split: v is its column's first page
// over another column's.
func (sp *splitView) backTitle(v *view) (string, bool) {
	if !sp.collapsed {
		return "", false
	}
	at := sp.columnOf(v)
	cols := sp.columnsShown()
	i := slices.Index(cols, at)
	if i <= 0 || i >= sp.compactCount {
		return "", false
	}
	if stack := sp.s.stackOf(v); stack != nil {
		for _, sub := range apple.Subviews(stack.children()) {
			if o := views[sub]; o != nil && o.bar != nil {
				if o != v {
					return "", false
				}
				break
			}
		}
	}
	if before := sp.topScreen(cols[i-1]); before != nil {
		return before.bar.config.Title, true
	}
	return "", true
}

// updateButtonAfter puts the sidebar button where the split shows it once
// UIKit has changed its display mode.
func (sp *splitView) updateButtonAfter() {
	apple.OnMain(func() {
		if !sp.closed {
			sp.updateButton()
		}
	})
}

// updateButton gives the sidebar button to the top page of the first
// column the expanded split shows, and the columns' first pages their way
// back while it is collapsed.
func (sp *splitView) updateButton() {
	for _, at := range sp.columnsShown() {
		if screen := sp.topScreen(at); screen != nil {
			sp.s.refreshSplitBack(screen)
		}
	}
	if sp.collapsed || sp.controller == 0 {
		sp.setButton(nil)
		return
	}
	first := splitDetailOnly + 1
	switch splitVisibilityOf(ffi.GetInt(sp.controller, sel("displayMode")), sp.triple) {
	case splitAll:
		first = 0
	case splitDouble:
		first = 1
	}
	cols := sp.columnsShown()
	at := cols[len(cols)-1]
	if first == 0 {
		at = 0
	} else if first == 1 && sp.triple {
		at = 1
	}
	sp.setButton(sp.topScreen(at))
	sp.labelItem()
}

// setButton moves the sidebar button into screen v's header.
func (sp *splitView) setButton(v *view) {
	if sp.button == v {
		return
	}
	old := sp.button
	sp.button = v
	if old != nil && old.bar != nil {
		sp.s.setSplitItems(old)
	}
	if v != nil {
		sp.s.setSplitItems(v)
	}
}

// buttonItem is the sidebar button for screen v's header, 0 for none:
// the split's displayModeButtonItem stays blank outside its own
// navigation bars, so the button is the split's sidebar symbol, which
// shows or hides the sidebar as that one does.
func (sp *splitView) buttonItem(v *view) objc.ID {
	if sp.button != v || sp.controller == 0 {
		return 0
	}
	if sp.item == 0 {
		image := ffi.GetIDOfID(objc.ID(apple.Class("UIImage")), sel("systemImageNamed:"), apple.NSString("sidebar.leading"))
		const plain = 0
		sp.item = ffi.GetIDOfIDIntIDSel(ffi.GetID(objc.ID(apple.Class("UIBarButtonItem")), selAlloc), sel("initWithImage:style:target:action:"), image, plain, sp.controller, sel("nsgoToggleSidebar:"))
	}
	sp.labelItem()
	return sp.item
}

// sidebarShown reports whether the expanded split shows its sidebar.
func (sp *splitView) sidebarShown() bool {
	return sp.controller != 0 && splitVisibilityOf(ffi.GetInt(sp.controller, sel("displayMode")), sp.triple) == splitAll
}

// labelItem says what the sidebar button does now.
func (sp *splitView) labelItem() {
	if sp.item == 0 {
		return
	}
	label := sp.labels[0]
	if sp.sidebarShown() {
		label = sp.labels[1]
	}
	ffi.SendID(sp.item, sel("setAccessibilityLabel:"), apple.NSString(label))
}

// toggleSidebar shows the sidebar, or hides it, as the user's press on
// its button asks.
func (sp *splitView) toggleSidebar() {
	if sp.controller == 0 {
		return
	}
	if sp.sidebarShown() {
		ffi.SendInt(sp.controller, sel("hideColumn:"), splitColumnPrimary)
	} else {
		ffi.SendInt(sp.controller, sel("showColumn:"), splitColumnPrimary)
	}
	sp.updateButtonAfter()
}

// report sends where each column's box shows, in the view, when it
// changed: its controller's view, within its horizontal safe area.
func (sp *splitView) report() {
	c := sp.controller
	if c == 0 || sp.closed {
		return
	}
	root := ffi.GetID(c, sel("viewIfLoaded"))
	if root == 0 {
		return
	}
	whole := ffi.GetRect(root, selBounds)
	frames := map[string][]float64{}
	for _, at := range sp.columnsShown() {
		host := sp.host(at)
		f := whole
		if view := ffi.GetID(host, sel("viewIfLoaded")); view != 0 && ffi.GetID(view, sel("window")) != 0 {
			// A column reaches under the floating sidebar beside it, which
			// its safe area keeps the box clear of; the pages' headers keep
			// clear of the top and bottom themselves.
			b := ffi.GetRect(view, selBounds)
			in := getEdgeInsets(view, sel("safeAreaInsets"))
			b.Origin.X += in.Left
			b.Size.Width -= in.Left + in.Right
			f = ffi.GetRectOfRectID(view, sel("convertRect:toView:"), b, root)
		}
		if f.Size.Width <= 0 || f.Size.Height <= 0 {
			continue
		}
		frames[splitColumnNames[at]] = []float64{f.Origin.X, f.Origin.Y, f.Size.Width, f.Size.Height}
	}
	if len(frames) == 0 || splitFramesEqual(frames, sp.reported) {
		return
	}
	sp.reported = frames
	sp.cx.Emit("layout", frames)
}

func splitFramesEqual(a, b map[string][]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, f := range a {
		if !slices.Equal(f, b[k]) {
			return false
		}
	}
	return true
}

// settleSplits moves each split's sidebar button and ways back to the
// columns' top pages after a batch, which may have pushed or popped them.
func (s *surface) settleSplits() {
	for sp := range s.splits {
		if sp.dirty {
			sp.sync()
		}
		sp.updateButton()
	}
}

// splitOf is the split showing screen v as a column's page, nil for none.
func (s *surface) splitOf(v *view) *splitView {
	for p := v.up; p != nil; p = p.up {
		if p.split != nil {
			return p.split
		}
	}
	return nil
}

// refreshSplitBack sets screen v's header items again if its way back to
// a column or its sidebar button changed.
func (s *surface) refreshSplitBack(v *view) {
	if v.bar == nil {
		return
	}
	s.setSplitItems(v)
}

// splitBack is the way back screen v's header shows to the column before
// in a collapsed split.
func (s *surface) splitBack(v *view) (string, bool) {
	if sp := s.splitOf(v); sp != nil && !v.bar.config.CanGoBack {
		return sp.backTitle(v)
	}
	return "", false
}

// splitButton is the sidebar button screen v's header carries, 0 for
// none.
func (s *surface) splitButton(v *view) objc.ID {
	if sp := s.splitOf(v); sp != nil {
		return sp.buttonItem(v)
	}
	return 0
}

// splitGoBack goes back from screen v to the column before, reporting
// whether it did.
func (s *surface) splitGoBack(v *view) bool {
	sp := s.splitOf(v)
	if sp == nil || v.bar.config.CanGoBack {
		return false
	}
	if _, ok := sp.backTitle(v); !ok {
		return false
	}
	sp.goBackColumn()
	return true
}
