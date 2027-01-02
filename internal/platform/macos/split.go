//go:build darwin && !ios

package macos

import (
	"math"
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// base.SplitView on macOS: an NSSplitViewController (driver.SplitViewComponent)
// whose items are the columns — a sidebar item (sidebarWithViewController:,
// which AppKit renders as a floating Liquid Glass sidebar on macOS 26+), an
// optional content list item (contentListWithViewController:), and the detail
// item. Each column adopts its core box view into a flipped container whose
// bounds origin mirrors box.frame.Origin so core's layout coordinates and
// hit-testing (hitView) match the pane exactly.
//
// In expanded mode, SidebarWidth and ContentWidth map to the items' minimum,
// maximum, and initial/preferred thickness, Visibility and OnVisibilityChange
// follow item collapse with AppKit's collapse animation, and a full-window
// split exposes the system's NSToolbarToggleSidebarItem when the window does
// not hide its title bar.
//
// In compact mode ("compact" prop below CompactWidth), the split hides its
// NSSplitViewController and fills the view with the first column Visibility
// shows, keeping all column boxes mounted with their state intact.

type splitView struct {
	s  *surface
	cx *driver.NativeContext
	// holder is the component's root NSView filling the core.Native box.
	holder      objc.ID
	controller  objc.ID
	compactHost objc.ID
	// hosts are the three column NSViewControllers (sidebar, content, detail).
	hosts [3]objc.ID
	// items are the current NSSplitViewItems (items[1] == 0 for two columns).
	items [3]objc.ID
	// containers are the flipped NsgoSplitContainer views holding each column's
	// adopted box view.
	containers [3]objc.ID
	// boxes are the NodeIDs of the columns' boxes.
	boxes [3]driver.NodeID

	triple, builtTriple, hasItems bool
	requested, revision           int
	applied                       [2]int
	appliedOK                     bool
	compact                       bool
	collapsed                     bool
	widths, appliedWidths         [2][]float64
	positioned                    [2]bool
	shown                         int
	applyingVisibility            bool
	animGen                       int
	labels                        [2]string
	reported                      map[string][]float64
	lastFrames                    [3][]float64
	dirty, appeared, closed       bool
}

var (
	classSplitController objc.Class
	classSplitColumn     objc.Class
	classSplitColumnView objc.Class
	classSplitContainer  objc.Class
	classSplitHolder     objc.Class
	// macSplitsOf maps a split's controller, column VC, container, or holder to its splitView.
	macSplitsOf = map[objc.ID]*splitView{}
)

func registerSplit() {
	if classSplitController != 0 {
		return
	}
	classSplitColumnView = register("NsgoSplitColumnView", apple.Class("NSView"), nil, []objc.MethodDef{
		{Cmd: sel("isFlipped"), Fn: apple.AnswerYes},
	})
	classSplitContainer = register("NsgoSplitContainer", apple.Class("NSView"), nil, []objc.MethodDef{
		{Cmd: sel("isFlipped"), Fn: apple.AnswerYes},
		{Cmd: sel("clipsToBounds"), Fn: apple.AnswerYes},
		{Cmd: sel("hitTest:"), Fn: splitContainerHitTest},
	})
	classSplitColumn = register("NsgoSplitColumn", apple.Class("NSViewController"), nil, []objc.MethodDef{
		{Cmd: sel("loadView"), Fn: func(self objc.ID, _ objc.SEL) {
			v := objc.ID(classSplitColumnView).Send(selAlloc).Send(sel("initWithFrame:"), apple.Rect(0, 0, 200, 200))
			v.Send(selSetWantsLayer, true)
			self.Send(sel("setView:"), v)
			v.Send(selRelease)
		}},
		{Cmd: sel("viewDidLayout"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				sp.fitColumnHost(self)
				sp.report()
			}
		}},
	})
	classSplitController = register("NsgoSplitController", apple.Class("NSSplitViewController"), nil, []objc.MethodDef{
		{Cmd: sel("viewDidLayout"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				sp.onControllerLayout()
			}
		}},
		{Cmd: sel("splitViewDidResizeSubviews:"), Fn: func(self objc.ID, cmd objc.SEL, notif objc.ID) {
			apple.Super(self, cmd, notif)
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				sp.onSplitResized()
			}
		}},
		{Cmd: sel("toggleSidebar:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				sp.toggleSidebar()
			}
		}},
	})
	classSplitHolder = register("NsgoSplitHolder", apple.Class("NSView"), nil, []objc.MethodDef{
		{Cmd: sel("isFlipped"), Fn: apple.AnswerYes},
		{Cmd: sel("layout"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				sp.onHolderLayout()
			}
		}},
		{Cmd: sel("viewDidMoveToWindow"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if sp := macSplitsOf[self]; sp != nil && !sp.closed {
				if self.Send(selWindow) != 0 {
					sp.appeared = true
				}
				sp.s.searchDirty = true
				sp.settle()
				sp.s.syncWindowSearch()
			}
		}},
	})
}

// splitContainerHitTest runs NSGo's hit-testing (hitView) on the column's
// adopted box view so PointerEvents, HitSlop, Overflow, ClipPath, pressable
// resolution, hover, and scroll/input/web views work identically inside
// NSSplitViewController panes while NSSplitDividerViews remain native.
func splitContainerHitTest(self objc.ID, cmd objc.SEL, p apple.CGPoint) objc.ID {
	if !apple.IsMainThread() {
		return apple.SendSuper[objc.ID](self, cmd, p)
	}
	if objc.Send[bool](self, selIsHidden) {
		return 0
	}
	sp := macSplitsOf[self]
	if sp == nil || sp.closed {
		return 0
	}
	up := objc.ID(apple.Msg(self, selSuperview))
	pt := p
	if up != 0 {
		pt = objc.Send[apple.CGPoint](self, selConvertPoint, p, up)
	}
	if !rectContains(objc.Send[apple.CGRect](self, selBounds), pt) {
		return 0
	}
	if box := sp.boxForContainer(self); box != nil {
		return hitView(box, box.native, pt, rawHit)
	}
	return 0
}

func newSplitView(s *surface, cx *driver.NativeContext) driver.NativeComponent {
	registerSplit()
	sp := &splitView{s: s, cx: cx, shown: -1}
	if s.splits == nil {
		s.splits = map[*splitView]bool{}
	}
	s.splits[sp] = true

	sp.holder = objc.ID(classSplitHolder).Send(selNew)
	sp.holder.Send(selSetWantsLayer, true)
	sp.holder.Send(selSetAutoresizingMask, uint(widthHeightSizable))
	macSplitsOf[sp.holder] = sp

	sp.compactHost = objc.ID(classSplitColumnView).Send(selNew)
	sp.compactHost.Send(selSetWantsLayer, true)
	sp.compactHost.Send(selSetAutoresizingMask, uint(widthHeightSizable))
	sp.compactHost.Send(selSetHidden, true)
	sp.holder.Send(selAddSubview, sp.compactHost)

	for i := range sp.hosts {
		vc := objc.ID(classSplitColumn).Send(selNew)
		root := vc.Send(sel("view"))
		ct := objc.ID(classSplitContainer).Send(selAlloc).Send(sel("initWithFrame:"), objc.Send[apple.CGRect](root, selBounds))
		ct.Send(selSetWantsLayer, true)
		ct.Send(selSetAutoresizingMask, uint(widthHeightSizable))
		root.Send(selAddSubview, ct)
		sp.hosts[i] = vc
		sp.containers[i] = ct
		macSplitsOf[vc] = sp
		macSplitsOf[ct] = sp
	}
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
		sp.requested = max(slices.Index(splitNames, splitAsString(value)), 0)
	case "showSidebarLabel":
		sp.labels[0] = splitAsString(value)
	case "hideSidebarLabel":
		sp.labels[1] = splitAsString(value)
	case "revision":
		sp.revision = splitAsInt(value)
	case "compact":
		b, _ := value.(bool)
		sp.compact = b
	case "sidebarWidth", "contentWidth":
		w, _ := value.([]float64)
		idx := 0
		if name == "contentWidth" {
			idx = 1
		}
		sp.widths[idx] = w
	case "sidebar", "content", "detail":
		id, _ := value.(driver.NodeID)
		sp.adopt(slices.Index(splitColumnNames, name), id)
		if name == "content" {
			sp.triple = id != 0
		}
	}
	sp.dirty = true
	if !sp.s.inBatch {
		sp.sync()
	}
}

func splitAsString(v any) string { s, _ := v.(string); return s }

func splitAsInt(v any) int {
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
	sp.animGen++
	delete(sp.s.splits, sp)
	for i := range sp.boxes {
		sp.adopt(i, 0)
	}
	sp.releaseController()
	for i := range sp.containers {
		if ct := sp.containers[i]; ct != 0 {
			delete(macSplitsOf, ct)
			ct.Send(selRemoveFromSuperview)
			ct.Send(selRelease)
			sp.containers[i] = 0
		}
		if vc := sp.hosts[i]; vc != 0 {
			delete(macSplitsOf, vc)
			vc.Send(selRelease)
			sp.hosts[i] = 0
		}
	}
	if sp.compactHost != 0 {
		sp.compactHost.Send(selRemoveFromSuperview)
		sp.compactHost.Send(selRelease)
		sp.compactHost = 0
	}
	if sp.holder != 0 {
		delete(macSplitsOf, sp.holder)
		sp.holder.Send(selRelease)
		sp.holder = 0
	}
	sp.s.searchDirty = true
	sp.s.syncWindowSearch()
}

func (sp *splitView) releaseController() {
	if sp.controller != 0 {
		for i := range sp.items {
			if item := sp.items[i]; item != 0 {
				sp.controller.Send(sel("removeSplitViewItem:"), item)
				item.Send(selRelease)
				sp.items[i] = 0
			}
		}
		if v := sp.controller.Send(sel("view")); v != 0 {
			v.Send(selRemoveFromSuperview)
		}
		delete(macSplitsOf, sp.controller)
		sp.controller.Send(selRelease)
		sp.controller = 0
	}
	sp.hasItems = false
}

// adopt makes box id column at's, reparenting its native view into the column's
// container and returning any prior box back to its logical parent.
func (sp *splitView) adopt(at int, id driver.NodeID) {
	if at < 0 || at >= len(sp.boxes) || sp.boxes[at] == id {
		return
	}
	if old := sp.s.viewOf(sp.boxes[at]); old != nil && old.split == sp {
		old.split = nil
		old.native.Send(selRemoveFromSuperview)
		if up := old.up; up != nil && !up.deleted && sp.s.viewOf(up.id) == up {
			apple.Msg(up.childHost(), selAddSubview, uintptr(old.native))
		}
	}
	sp.boxes[at] = id
	if v := sp.s.viewOf(id); v != nil {
		v.split = sp
		sp.place(at)
	}
}

// forgetBox detaches a box that is being deleted before Close runs.
func (sp *splitView) forgetBox(v *view) {
	for at, id := range sp.boxes {
		if id == v.id {
			sp.boxes[at] = 0
		}
	}
	v.split = nil
}

// place puts column at's box in its container and aligns container bounds.
func (sp *splitView) place(at int) {
	v := sp.s.viewOf(sp.boxes[at])
	if v == nil || v.split != sp {
		return
	}
	ct := sp.containers[at]
	if ct == 0 {
		return
	}
	if objc.ID(apple.Msg(v.native, selSuperview)) != ct {
		ct.Send(selAddSubview, v.native)
	}
	sp.follow(v)
}

// placeBox keeps an adopted column box in its split container on ItemInsert.
func (sp *splitView) placeBox(v *view) {
	for at, id := range sp.boxes {
		if id == v.id {
			sp.place(at)
		}
	}
}

// boxForContainer returns the adopted view inside container ct.
func (sp *splitView) boxForContainer(ct objc.ID) *view {
	for at, c := range sp.containers {
		if c == ct {
			return sp.s.viewOf(sp.boxes[at])
		}
	}
	return nil
}

// follow shifts box v's container bounds origin to match v.frame.Origin so the
// box appears at (0, 0) in its pane while keeping core's coordinates intact.
func (sp *splitView) follow(v *view) {
	ct := objc.ID(apple.Msg(v.native, selSuperview))
	if ct == 0 || macSplitsOf[ct] != sp {
		return
	}
	frameSize := objc.Send[apple.CGRect](ct, sel("frame")).Size
	want := apple.Rect(float64(v.frame.Origin.X), float64(v.frame.Origin.Y), frameSize.Width, frameSize.Height)
	if objc.Send[apple.CGRect](ct, selBounds) != want {
		ct.Send(selSetBounds, want)
	}
}

func (sp *splitView) fitContainer(at int, size apple.CGSize) {
	ct := sp.containers[at]
	if ct == 0 {
		return
	}
	ct.Send(selSetFrame, apple.Rect(0, 0, size.Width, size.Height))
	var orig apple.CGPoint
	if box := sp.s.viewOf(sp.boxes[at]); box != nil {
		orig = apple.CGPoint{X: float64(box.frame.Origin.X), Y: float64(box.frame.Origin.Y)}
	}
	ct.Send(selSetBounds, apple.Rect(orig.X, orig.Y, size.Width, size.Height))
}

func (sp *splitView) fitColumnHost(vc objc.ID) {
	if sp.collapsed {
		return
	}
	for at, h := range sp.hosts {
		if h == vc {
			v := h.Send(sel("view"))
			size := objc.Send[apple.CGRect](v, selBounds).Size
			sp.fitContainer(at, size)
			return
		}
	}
}

func (sp *splitView) fitAllContainers() {
	if sp.collapsed {
		size := objc.Send[apple.CGRect](sp.holder, selBounds).Size
		sp.compactHost.Send(selSetFrame, apple.Rect(0, 0, size.Width, size.Height))
		active := splitCompactColumn(sp.requested, sp.triple)
		sp.fitContainer(active, size)
		return
	}
	for _, at := range splitColumnsShown(sp.triple) {
		v := sp.hosts[at].Send(sel("view"))
		size := objc.Send[apple.CGRect](v, selBounds).Size
		sp.fitContainer(at, size)
	}
}

func (sp *splitView) sync() {
	sp.dirty = false
	if sp.closed || sp.boxes[0] == 0 || sp.boxes[2] == 0 {
		return
	}
	sp.ensureController()
	sp.settle()
}

func (sp *splitView) ensureController() {
	if sp.hasItems && sp.builtTriple == sp.triple {
		return
	}
	sp.releaseController()

	// Seed each column host's initial frame width with its resolved ideal
	// thickness so AppKit's very first layout starts at the requested widths.
	holderSize := objc.Send[apple.CGRect](sp.holder, selBounds).Size
	h := max(holderSize.Height, 200)
	_, sIdeal, _ := splitColumnThickness(sp.widths[0], splitDefaultSidebarMin, splitDefaultSidebarIdeal)
	_, cIdeal, _ := splitColumnThickness(sp.widths[1], splitDefaultContentMin, splitDefaultContentIdeal)
	dW := max(holderSize.Width-sIdeal, 200)
	if sp.triple {
		dW = max(holderSize.Width-sIdeal-cIdeal, 200)
	}
	sp.hosts[0].Send(sel("view")).Send(selSetFrame, apple.Rect(0, 0, sIdeal, h))
	if sp.triple {
		sp.hosts[1].Send(sel("view")).Send(selSetFrame, apple.Rect(0, 0, cIdeal, h))
	}
	sp.hosts[2].Send(sel("view")).Send(selSetFrame, apple.Rect(0, 0, dW, h))

	c := objc.ID(classSplitController).Send(selNew)
	macSplitsOf[c] = sp
	sp.controller = c
	sv := c.Send(sel("splitView"))
	sv.Send(sel("setVertical:"), true)
	sv.Send(sel("setDividerStyle:"), splitDividerStyleThin)

	itemClass := objc.ID(apple.Class("NSSplitViewItem"))
	sidebarItem := itemClass.Send(sel("sidebarWithViewController:"), sp.hosts[0]).Send(sel("retain"))
	sidebarItem.Send(sel("setCanCollapse:"), true)
	sidebarItem.Send(sel("setAllowsFullHeightLayout:"), false)
	sp.items[0] = sidebarItem
	c.Send(sel("addSplitViewItem:"), sidebarItem)

	if sp.triple {
		var contentItem objc.ID
		if objc.Send[bool](itemClass, sel("respondsToSelector:"), sel("contentListWithViewController:")) {
			contentItem = itemClass.Send(sel("contentListWithViewController:"), sp.hosts[1]).Send(sel("retain"))
		} else {
			contentItem = itemClass.Send(sel("splitViewItemWithViewController:"), sp.hosts[1]).Send(sel("retain"))
		}
		contentItem.Send(sel("setCanCollapse:"), true)
		contentItem.Send(sel("setAllowsFullHeightLayout:"), false)
		sp.items[1] = contentItem
		c.Send(sel("addSplitViewItem:"), contentItem)
	}

	detailItem := itemClass.Send(sel("splitViewItemWithViewController:"), sp.hosts[2]).Send(sel("retain"))
	detailItem.Send(sel("setCanCollapse:"), false)
	detailItem.Send(sel("setAllowsFullHeightLayout:"), false)
	sp.items[2] = detailItem
	c.Send(sel("addSplitViewItem:"), detailItem)

	cView := c.Send(sel("view"))
	cView.Send(selSetAutoresizingMask, uint(widthHeightSizable))
	cView.Send(selSetFrame, objc.Send[apple.CGRect](sp.holder, selBounds))
	sp.holder.Send(selAddSubviewPositioned, cView, viewBelow, sp.compactHost)

	sp.hasItems = true
	sp.builtTriple = sp.triple
	sp.appliedOK = false
	sp.appliedWidths = [2][]float64{}
	sp.positioned = [2]bool{}
	sp.shown = -1

	// Re-attach containers to their host VCs (in case we were in compact mode).
	if !sp.collapsed {
		sp.attachContainersToHosts()
	}
	for _, at := range splitColumnsShown(sp.triple) {
		sp.place(at)
	}
	sp.s.directTree(sp.holder)
}

func (sp *splitView) attachContainersToHosts() {
	for _, at := range splitColumnsShown(sp.triple) {
		root := sp.hosts[at].Send(sel("view"))
		ct := sp.containers[at]
		if objc.ID(apple.Msg(ct, selSuperview)) != root {
			root.Send(selAddSubview, ct)
		}
		ct.Send(selSetHidden, false)
	}
}

func (sp *splitView) attachContainersToCompact() {
	for _, at := range splitColumnsShown(sp.triple) {
		ct := sp.containers[at]
		if objc.ID(apple.Msg(ct, selSuperview)) != sp.compactHost {
			sp.compactHost.Send(selAddSubview, ct)
		}
	}
}

func (sp *splitView) applyCompactMode() {
	if sp.compact == sp.collapsed {
		return
	}
	sp.collapsed = sp.compact
	sp.animGen++
	sp.applyingVisibility = false
	cView := sp.controller.Send(sel("view"))
	if sp.collapsed {
		cView.Send(selSetHidden, true)
		sp.compactHost.Send(selSetHidden, false)
		sp.attachContainersToCompact()
	} else {
		sp.compactHost.Send(selSetHidden, true)
		cView.Send(selSetHidden, false)
		sp.attachContainersToHosts()
		// Re-apply visibility and divider positions after returning from compact.
		sp.appliedOK = false
		sp.positioned = [2]bool{}
	}
	sp.s.searchDirty = true
}

func (sp *splitView) applyWidths() {
	if !sp.hasItems {
		return
	}
	defaults := [2][2]float64{
		{splitDefaultSidebarMin, splitDefaultSidebarIdeal},
		{splitDefaultContentMin, splitDefaultContentIdeal},
	}
	for i := range 2 {
		if i == 1 && !sp.triple {
			continue
		}
		item := sp.items[i]
		if item == 0 || slices.Equal(sp.widths[i], sp.appliedWidths[i]) {
			continue
		}
		minT, _, maxT := splitColumnThickness(sp.widths[i], defaults[i][0], defaults[i][1])
		setMin := func() { item.Send(sel("setMinimumThickness:"), minT) }
		setMax := func() {
			item.Send(sel("setMaximumThickness:"), maxT)
			if objc.Send[bool](item, sel("respondsToSelector:"), sel("setAutomaticMaximumThickness:")) {
				item.Send(sel("setAutomaticMaximumThickness:"), maxT)
			}
		}
		if prev := sp.appliedWidths[i]; len(prev) == 3 && prev[2] > 0 && minT > prev[2] {
			setMax()
			setMin()
		} else {
			setMin()
			setMax()
		}
		item.Send(sel("setPreferredThicknessFraction:"), splitItemUnspecified)
		sp.appliedWidths[i] = slices.Clone(sp.widths[i])
		sp.positioned[i] = false
	}
}

func (sp *splitView) applyDividerPositions() {
	if !sp.hasItems || sp.collapsed {
		return
	}
	if sp.positioned[0] && (!sp.triple || sp.positioned[1]) {
		return
	}
	sv := sp.controller.Send(sel("splitView"))
	totalW := objc.Send[apple.CGRect](sv, selBounds).Size.Width
	if totalW <= 0 {
		return
	}
	divT := objc.Send[float64](sv, sel("dividerThickness"))
	_, sIdeal, _ := splitColumnThickness(sp.widths[0], splitDefaultSidebarMin, splitDefaultSidebarIdeal)
	_, cIdeal, _ := splitColumnThickness(sp.widths[1], splitDefaultContentMin, splitDefaultContentIdeal)
	sCol := objc.Send[bool](sp.items[0], sel("isCollapsed"))
	cCol := sp.triple && objc.Send[bool](sp.items[1], sel("isCollapsed"))
	p0, p1, set0, set1 := splitDividerPositions(totalW, divT, sIdeal, cIdeal, sp.triple, sCol, cCol, sp.s.rtl)
	if set0 && !sp.positioned[0] {
		sp.positioned[0] = true
		sv.Send(sel("setPosition:ofDividerAtIndex:"), p0, 0)
	}
	if set1 && sp.triple && !sp.positioned[1] {
		sp.positioned[1] = true
		sv.Send(sel("setPosition:ofDividerAtIndex:"), p1, 1)
	}
}

func (sp *splitView) applyVisibility() {
	if !sp.hasItems {
		return
	}
	if sp.collapsed {
		active := splitCompactColumn(sp.requested, sp.triple)
		for _, at := range splitColumnsShown(sp.triple) {
			sp.containers[at].Send(selSetHidden, at != active)
		}
		sp.applied = [2]int{sp.requested, sp.revision}
		sp.appliedOK = true
		sp.fitAllContainers()
		return
	}
	request := [2]int{sp.requested, sp.revision}
	if sp.appliedOK && sp.applied == request {
		return
	}
	sp.applied, sp.appliedOK = request, true
	wantSidebar, wantContent := splitCollapseForVisibility(sp.requested, sp.triple)
	sp.shown = sp.requested

	curSidebar := objc.Send[bool](sp.items[0], sel("isCollapsed"))
	curContent := sp.triple && objc.Send[bool](sp.items[1], sel("isCollapsed"))
	if curSidebar == wantSidebar && curContent == wantContent {
		sp.syncContainerVisibility(wantSidebar, wantContent)
		sp.updateToolbarToggleLabel()
		return
	}

	// Unhide any column that is about to expand before starting the transition.
	if !wantSidebar {
		sp.containers[0].Send(selSetHidden, false)
	}
	if sp.triple && !wantContent {
		sp.containers[1].Send(selSetHidden, false)
	}

	animate := sp.appeared && sp.holder.Send(selWindow) != 0 && !sp.s.motionReduced() &&
		(sp.s.test == nil || sp.s.test.offscreen == nil)
	sp.animGen++
	gen := sp.animGen
	sp.applyingVisibility = true

	if !animate {
		sp.items[0].Send(sel("setCollapsed:"), wantSidebar)
		if sp.triple {
			sp.items[1].Send(sel("setCollapsed:"), wantContent)
		}
		sp.applyingVisibility = false
		sp.syncContainerVisibility(wantSidebar, wantContent)
		sp.applyDividerPositions()
		sp.updateToolbarToggleLabel()
		sp.controller.Send(sel("view")).Send(sel("layoutSubtreeIfNeeded"))
		return
	}

	group := objcblock.New(func(_ objc.Block, ctx objc.ID) {
		ctx.Send(sel("setAllowsImplicitAnimation:"), true)
		if curSidebar != wantSidebar {
			sp.items[0].Send(sel("animator")).Send(sel("setCollapsed:"), wantSidebar)
		}
		if sp.triple && curContent != wantContent {
			sp.items[1].Send(sel("animator")).Send(sel("setCollapsed:"), wantContent)
		}
	})
	done := objcblock.New(func(_ objc.Block) {
		if sp.closed || gen != sp.animGen {
			return
		}
		sp.applyingVisibility = false
		if !sp.collapsed && sp.hasItems {
			sCol := objc.Send[bool](sp.items[0], sel("isCollapsed"))
			cCol := sp.triple && objc.Send[bool](sp.items[1], sel("isCollapsed"))
			sp.syncContainerVisibility(sCol, cCol)
			sp.applyDividerPositions()
			sp.fitAllContainers()
			sp.updateToolbarToggleLabel()
			sp.report()
		}
	})
	objc.ID(apple.Class("NSAnimationContext")).Send(sel("runAnimationGroup:completionHandler:"), group, done)
	group.Release()
	done.Release()
}

func (sp *splitView) syncContainerVisibility(sidebarCollapsed, contentCollapsed bool) {
	if sp.collapsed {
		return
	}
	sp.containers[0].Send(selSetHidden, sidebarCollapsed)
	if sp.triple {
		sp.containers[1].Send(selSetHidden, contentCollapsed)
	}
	sp.containers[2].Send(selSetHidden, false)
}

func (sp *splitView) settle() {
	if sp.closed || !sp.hasItems {
		return
	}
	sp.applyCompactMode()
	sp.applyWidths()
	sp.applyVisibility()
	sp.applyDividerPositions()
	sp.fitAllContainers()
	sp.updateToolbarToggleLabel()
	sp.report()
}

func (sp *splitView) onHolderLayout() {
	if sp.closed || !sp.hasItems {
		return
	}
	bounds := objc.Send[apple.CGRect](sp.holder, selBounds)
	sp.compactHost.Send(selSetFrame, bounds)
	if sp.controller != 0 {
		sp.controller.Send(sel("view")).Send(selSetFrame, bounds)
	}
	sp.applyDividerPositions()
	sp.fitAllContainers()
	sp.s.searchDirty = true
	sp.report()
}

func (sp *splitView) onControllerLayout() {
	if sp.closed || sp.collapsed || !sp.hasItems {
		return
	}
	sp.applyDividerPositions()
	sp.fitAllContainers()
	sp.report()
}

func (sp *splitView) onSplitResized() {
	if sp.closed || sp.collapsed || !sp.hasItems {
		return
	}
	sCol := objc.Send[bool](sp.items[0], sel("isCollapsed"))
	cCol := sp.triple && objc.Send[bool](sp.items[1], sel("isCollapsed"))
	if !sp.applyingVisibility && sp.appeared {
		// Keep 3-column visibility valid if AppKit uncollapsed sidebar while content stayed collapsed.
		if sp.triple && !sCol && cCol {
			sp.applyingVisibility = true
			sp.items[1].Send(sel("setCollapsed:"), false)
			sp.applyingVisibility = false
			cCol = false
		}
		shown := splitVisibilityFromCollapse(sCol, cCol, sp.triple)
		if shown != sp.shown {
			sp.shown = shown
			sp.syncContainerVisibility(sCol, cCol)
			sp.updateToolbarToggleLabel()
			if shown != sp.requested {
				sp.cx.Emit("visibility", splitNames[shown])
			}
		}
	}
	sp.fitAllContainers()
	sp.report()
}

// toggleSidebar toggles the sidebar column as AppKit's toggleSidebar: action
// (toolbar button, View menu, or shortcut) asks.
func (sp *splitView) toggleSidebar() {
	if sp.closed || sp.collapsed || !sp.hasItems || sp.items[0] == 0 {
		return
	}
	sCol := objc.Send[bool](sp.items[0], sel("isCollapsed"))
	next, wantSidebar, wantContent := splitToggleVisibility(sCol, sp.triple)
	if !wantSidebar {
		sp.containers[0].Send(selSetHidden, false)
	}
	if sp.triple && !wantContent {
		sp.containers[1].Send(selSetHidden, false)
	}

	animate := sp.appeared && sp.holder.Send(selWindow) != 0 && !sp.s.motionReduced() &&
		(sp.s.test == nil || sp.s.test.offscreen == nil)
	sp.animGen++
	gen := sp.animGen
	sp.applyingVisibility = true
	sp.shown = next

	finish := func() {
		if sp.closed || gen != sp.animGen {
			return
		}
		sp.applyingVisibility = false
		if !sp.collapsed && sp.hasItems {
			curS := objc.Send[bool](sp.items[0], sel("isCollapsed"))
			curC := sp.triple && objc.Send[bool](sp.items[1], sel("isCollapsed"))
			sp.syncContainerVisibility(curS, curC)
			sp.applyDividerPositions()
			sp.fitAllContainers()
			sp.updateToolbarToggleLabel()
			sp.report()
		}
	}

	if !animate {
		sp.items[0].Send(sel("setCollapsed:"), wantSidebar)
		if sp.triple {
			sp.items[1].Send(sel("setCollapsed:"), wantContent)
		}
		finish()
	} else {
		group := objcblock.New(func(_ objc.Block, ctx objc.ID) {
			ctx.Send(sel("setAllowsImplicitAnimation:"), true)
			sp.items[0].Send(sel("animator")).Send(sel("setCollapsed:"), wantSidebar)
			if sp.triple {
				curC := objc.Send[bool](sp.items[1], sel("isCollapsed"))
				if curC != wantContent {
					sp.items[1].Send(sel("animator")).Send(sel("setCollapsed:"), wantContent)
				}
			}
		})
		done := objcblock.New(func(_ objc.Block) { finish() })
		objc.ID(apple.Class("NSAnimationContext")).Send(sel("runAnimationGroup:completionHandler:"), group, done)
		group.Release()
		done.Release()
	}

	if next != sp.requested {
		sp.cx.Emit("visibility", splitNames[next])
	}
}

func (sp *splitView) sidebarShown() bool {
	if sp.closed || sp.collapsed || !sp.hasItems || sp.items[0] == 0 {
		return false
	}
	return !objc.Send[bool](sp.items[0], sel("isCollapsed"))
}

func (sp *splitView) sidebarToggleLabel() string {
	if sp.sidebarShown() {
		return sp.labels[1]
	}
	return sp.labels[0]
}

func (sp *splitView) updateToolbarToggleLabel() {
	if sp.s != nil {
		sp.s.updateToolbarSidebarLabel()
	}
}

// fillsWindow reports whether this split fills the surface's root view, so the
// window's NSToolbar should show the system's sidebar toggle button for it.
func (sp *splitView) fillsWindow() bool {
	if sp.closed || sp.collapsed || !sp.hasItems || sp.holder == 0 || sp.s.native == 0 {
		return false
	}
	if sp.holder.Send(selWindow) == 0 {
		return false
	}
	rootB := objc.Send[apple.CGRect](sp.s.native, selBounds)
	if rootB.Size.Width <= 0 || rootB.Size.Height <= 0 {
		return false
	}
	holderB := objc.Send[apple.CGRect](sp.holder, selBounds)
	inRoot := objc.Send[apple.CGRect](sp.holder, sel("convertRect:toView:"), holderB, sp.s.native)
	const eps = 2.0
	return math.Abs(inRoot.Origin.X) <= eps &&
		math.Abs(inRoot.Origin.Y) <= eps &&
		math.Abs(inRoot.Size.Width-rootB.Size.Width) <= eps &&
		math.Abs(inRoot.Size.Height-rootB.Size.Height) <= eps
}

// report emits "layout" with each column's frame in holder coordinates when it changed.
func (sp *splitView) report() {
	if sp.closed || !sp.hasItems || sp.holder == 0 {
		return
	}
	whole := objc.Send[apple.CGRect](sp.holder, selBounds)
	if whole.Size.Width <= 0 || whole.Size.Height <= 0 {
		return
	}
	frames := map[string][]float64{}
	if sp.collapsed {
		full := []float64{0, 0, whole.Size.Width, whole.Size.Height}
		for _, at := range splitColumnsShown(sp.triple) {
			frames[splitColumnNames[at]] = full
		}
	} else {
		for _, at := range splitColumnsShown(sp.triple) {
			item := sp.items[at]
			if item != 0 && objc.Send[bool](item, sel("isCollapsed")) {
				// Keep the last non-collapsed frame while collapsed so the column
				// does not reflow to 100% width and jump when expanded again.
				if prev := sp.lastFrames[at]; len(prev) == 4 {
					frames[splitColumnNames[at]] = prev
				}
				continue
			}
			view := sp.hosts[at].Send(sel("view"))
			if view == 0 {
				continue
			}
			b := objc.Send[apple.CGRect](view, selBounds)
			if b.Size.Width <= 0 || b.Size.Height <= 0 {
				continue
			}
			f := objc.Send[apple.CGRect](view, sel("convertRect:toView:"), b, sp.holder)
			if f.Size.Width <= 0 || f.Size.Height <= 0 {
				continue
			}
			rect := []float64{f.Origin.X, f.Origin.Y, f.Size.Width, f.Size.Height}
			sp.lastFrames[at] = rect
			frames[splitColumnNames[at]] = rect
		}
	}
	if len(frames) == 0 || splitFramesEqual(frames, sp.reported) {
		return
	}
	sp.reported = frames
	sp.cx.Emit("layout", frames)
}

// settleSplits syncs all dirty splits on s after a mount batch finishes.
func (s *surface) settleSplits() {
	for sp := range s.splits {
		if sp.dirty {
			sp.sync()
		}
	}
	if s.searchDirty {
		s.searchDirty = false
		s.syncWindowSearch()
	}
}

// activeSplit returns an active non-compact split on s, preferring one that
// fills the window, or nil when none is active.
func (s *surface) activeSplit() *splitView {
	var fallback *splitView
	for sp := range s.splits {
		if sp.closed || sp.collapsed || !sp.hasItems {
			continue
		}
		if sp.fillsWindow() {
			return sp
		}
		if fallback == nil {
			fallback = sp
		}
	}
	return fallback
}

// activeToolbarSplit returns the full-window split that should show AppKit's
// NSToolbarToggleSidebarItem in the window toolbar, or nil.
func (s *surface) activeToolbarSplit() *splitView {
	if s.titleBar == driver.TitleBarHidden {
		return nil
	}
	for sp := range s.splits {
		if sp.fillsWindow() {
			return sp
		}
	}
	return nil
}

// coveredSplitColumns returns the NodeIDs of column boxes hidden by compact
// mode or collapsed NSSplitViewItems, for testhost.SplitSurface.
func (s *surface) coveredSplitColumns() []driver.NodeID {
	var ids []driver.NodeID
	for sp := range s.splits {
		if sp.closed || !sp.hasItems {
			continue
		}
		if sp.collapsed {
			active := splitCompactColumn(sp.requested, sp.triple)
			for _, at := range splitColumnsShown(sp.triple) {
				if at != active && sp.boxes[at] != 0 {
					ids = append(ids, sp.boxes[at])
				}
			}
			continue
		}
		for _, at := range splitColumnsShown(sp.triple) {
			if sp.items[at] != 0 && objc.Send[bool](sp.items[at], sel("isCollapsed")) && sp.boxes[at] != 0 {
				ids = append(ids, sp.boxes[at])
			}
		}
	}
	return ids
}

// backSplitColumn steps back one column in a compact split, reporting whether
// any compact split stepped back (testhost.SplitSurface).
func (s *surface) backSplitColumn() bool {
	for sp := range s.splits {
		if sp.closed || !sp.collapsed || !sp.hasItems {
			continue
		}
		cur := splitCompactColumn(sp.requested, sp.triple)
		if prev, ok := splitCompactPrevColumn(cur, sp.triple); ok {
			sp.cx.Emit("compactColumn", prev)
			return true
		}
	}
	return false
}
