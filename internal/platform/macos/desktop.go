//go:build darwin && !ios

package macos

import (
	"math"
	"strings"
	"unicode"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/menutext"
)

// The window's chrome, as NSH's macOS chrome.rs does it. The default title bar blends with the app: once the core says what color the top of the content shows (WindowSetBackground), the window's background takes it and the title bar turns transparent over it, the content staying below the bar, and the bar's title and traffic lights take the light or dark appearance that color reads in. Without such a color, or with TitleBarSystem, a transparent window or a material, the bar is AppKit's opaque one over its window color. A hidden title bar gives the window a full-size content view under a transparent, untitled title bar, with the traffic lights centered in the app's bar, where NSGo puts them: 16 points in from the left edge, or where the app's WindowControls put them, as MyGo's TrafficLightPosition does. Env.TitleBar reports the bar's height and the traffic lights' width, nothing in full screen. A left press on a window drag handle moves the window with AppKit's own drag, and a double click does what the user chose in System Settings. The application menu is an NSMenu bar: role items send AppKit's standard actions down the responder chain, the others report their ID with EventMenu.

// chrome is a surface's window state.
type chrome struct {
	titleBar    driver.TitleBarStyle
	titleHeight driver.Points
	// background is the opaque color along the top of the content, which the default title bar blends with, or 0 when the core knows none (WindowSetBackground).
	background driver.Color
	controls   driver.WindowControls
	// placed is set while the traffic lights are where layoutTrafficLights
	// put them rather than where AppKit does.
	placed bool
	// constraints are the app's limits on the window.
	constraints driver.WindowConstraints
	// level and workspaces are where the app put the window (setLevel, setWorkspaces), which applySpaces reads with constraints.
	level      driver.WindowLevel
	workspaces driver.WindowWorkspaces

	appName     string
	menu        objc.ID // the app's menu bar
	menuEntries []driver.MenuEntry
	menuOrder   uint64
	language    string // what the menus say (driver.ItemDirection)
	menuTarget  objc.ID
	// roleFallback are the roles of the editing items with an ID, which menuRoleChosen carries out or reports.
	roleFallback map[uint32]driver.MenuRole
	// notInText are the IDs of the items whose shortcuts a field or a
	// web view with the keyboard focus keeps (MenuEntry.NotInText).
	notInText map[uint32]bool
	// editingKeys are the actions of the notInText items whose key equivalent is an editing role's, such as ⌘Z for undo:, which the focused field gets only through the menu (see validateMenu).
	editingKeys map[uint32]objc.SEL
	popup       objc.ID // the context menu shown last
	tracking    bool    // whether a context menu tracks
	nextPopups  []func()
}

// The title bar's height and the traffic lights' width when AppKit
// cannot tell, and where the traffic lights start in the app's bar.
const titleBarHeight, trafficLightsWidth = 28, 78
const trafficLightsLeft = 16

const (
	maskFullScreen = 1 << 14
	maskFullSize   = 1 << 15
	zoomButton     = 2
	titleHidden    = 1
	titleVisible   = 0

	fullScreenPrimary = 1 << 7

	// fullScreenNone is the collection behavior of a window that never
	// goes full screen.
	fullScreenNone = 1 << 9
)

var (
	selStyleMask           = sel("styleMask")
	selStandardButton      = sel("standardWindowButton:")
	selSetFrameOrigin      = sel("setFrameOrigin:")
	selContentRectForFrame = sel("contentRectForFrameRect:styleMask:")
)

// rawHit makes the surface root's hitTest: return the deepest view that
// takes the pointer, by its pointer events, rather than the pressable
// ancestor a press goes to: for the window drag's decision, drops,
// selections and the scroll views under the mouse.
var rawHit bool

var selMenuChosen = sel("nsgoMenuChosen:")
var selMenuRoleChosen = sel("nsgoMenuRoleChosen:")
var selDockMenuChosen = sel("nsgoDockMenuChosen:")

// The action of the full screen role's item, in place of AppKit's
// toggleFullScreen:, whose validation titles the item in the language of
// the app's bundle.
var selMenuFullScreen = sel("nsgoMenuFullScreen:")

// fullScreenTitled is the tag of a full screen item the app did not label,
// which says what choosing it does.
const fullScreenTitled = -1

// chromeItem applies an item of the window's own: its title, a window
// command or the menu bar.
func (s *surface) chromeItem(it *driver.MountItem) {
	switch it.Kind {
	case driver.ItemTitle:
		ffi.SendID(s.window, sel("setTitle:"), apple.NSString(it.Value))
		s.layoutTrafficLights()
	case driver.ItemWindow:
		s.command(it.Window())
	case driver.ItemMenu:
		s.setMenu(it.Menu())
	case driver.ItemDockMenu:
		s.setDockMenu(it.Menu())
	case driver.ItemRecentFile:
		recentFile(it.Value, it.On)
	}
}

// recentFile notes path among the app's recent documents, which the Dock menu and File › Open Recent list for the types the app declares, or forgets them all when clearRecent.
func recentFile(path string, clearRecent bool) {
	doc := ffi.GetID(objc.ID(apple.Class("NSDocumentController")), sel("sharedDocumentController"))
	if clearRecent {
		ffi.SendID(doc, sel("clearRecentDocuments:"), objc.ID(0))
		return
	}
	url := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSURL")), selAlloc), sel("initFileURLWithPath:"), apple.NSString(path))
	if url != 0 {
		ffi.SendID(doc, sel("noteNewRecentDocumentURL:"), url)
		ffi.Send(url, selRelease)
	}
}

func (s *surface) command(c *driver.WindowCommand) {
	w := s.window
	switch c.Action {
	case driver.WindowSetTitleBar:
		s.titleBar, s.titleHeight = c.TitleBar, c.Height
		s.applyTitleBar()
		// A title bar's change keeps the content's size, not the frame's.
		if s.openFrame.Move {
			s.setWindowFrame(s.openFrame)
		}
	case driver.WindowSetBackground:
		if s.background != c.Color {
			s.background = c.Color
			s.applyTitleBarLook()
		}
	case driver.WindowMinimize:
		ffi.SendID(w, sel("miniaturize:"), objc.ID(0))
	case driver.WindowToggleMaximize:
		ffi.SendID(w, sel("zoom:"), objc.ID(0))
	case driver.WindowSetMaximized:
		s.setMaximized(c.On)
	case driver.WindowToggleFullScreen:
		ffi.SendID(w, sel("toggleFullScreen:"), objc.ID(0))
	case driver.WindowSetFullScreen:
		s.setFullScreen(c.On, c.DisplayID)
	case driver.WindowClose:
		s.panelMotion.Stop()
		ffi.SendID(w, sel("performClose:"), objc.ID(0))
	case driver.WindowSetFrame:
		s.setWindowFrame(c.Frame)
	case driver.WindowSetLevel:
		s.setLevel(c.Level)
	case driver.WindowSetWorkspaces:
		s.setWorkspaces(c.Workspaces)
	case driver.WindowOrderFront:
		if s.kind == driver.SurfacePanel {
			s.blurTray = c.BlurTray
			s.showPanel(s.anchor, s.anchorBounds, s.placement, s.align)
		} else {
			s.orderFront()
		}
	case driver.WindowShow:
		if s.kind == driver.SurfacePanel {
			s.blurTray = c.BlurTray
			s.showPanel(c.Anchor, c.AnchorBounds, c.Placement, c.Align)
		} else {
			s.show(c.Anchor)
		}
	case driver.WindowHide:
		if s.showFirst {
			// A request queued for the first show goes with it.
			s.fullScreenTransition.next = nil
		}
		s.showFirst = false
		if s.kind == driver.SurfacePanel {
			s.hidePanel(false)
		} else {
			s.childShown = false
			s.attachChildWindow(false)
			ffi.SendID(w, sel("orderOut:"), objc.ID(0))
			s.syncChildWindows()
		}
	case driver.WindowSetControls:
		hidden := s.controls.Hidden
		s.controls = c.Controls
		// Moving them, as a transition does each frame, needs no new
		// style mask.
		if c.Controls.Hidden == hidden {
			s.layoutTrafficLights()
			s.refresh()
			break
		}
		s.applyTitleBar()
	case driver.WindowSetMaterial:
		s.setMaterial(c.Material)
		s.refresh()
	case driver.WindowSetConstraints:
		s.setConstraints(c.Constraints)
	case driver.WindowSetPointerEvents:
		s.setPointerEvents(c.PointerEvents)
	case driver.WindowSetTransparent:
		s.setTransparent(c.On)
	case driver.WindowSetShadow:
		if s.kind == driver.SurfaceWindow {
			ffi.SendBool(w, selSetHasShadow, c.On)
		}
	case driver.WindowSetSkipTaskbar:
		if s.kind == driver.SurfaceWindow {
			s.setSkipTaskbar(c.On)
		}
	case driver.WindowSetExcludedFromCapture:
		s.setExcludedFromCapture(c.On)
	case driver.WindowFitSize:
		if s.kind == driver.SurfacePanel {
			s.fitPanel(c.Frame)
		}
	case driver.WindowSetAnchor:
		if s.kind != driver.SurfacePanel {
			break
		}
		s.anchor, s.anchorBounds, s.placement, s.align = 0, c.AnchorBounds, c.Placement, c.Align
		if c.Placement != driver.WindowPlaceDefault {
			s.panelFramed = false
		}
		s.panelMotion.Stop()
		// Moving a panel that shows leaves the key window as it is.
		if c.Placement != driver.WindowPlaceDefault && ffi.GetBool(s.window, sel("isVisible")) {
			frame := ffi.GetRect(s.window, sel("frame"))
			frame.Origin = placePanel(c.AnchorBounds, frame.Size, c.Placement, c.Align)
			s.applyPanelFrame(frame)
		}
	}
}

// setMaximized zooms the window to its screen's visible frame, or back to the frame it had, unless it already is so: zoom: as ToggleMaximize sends it, which windowShouldZoom:toFrame: declines under NoMaximize and which a window not shown yet takes without showing.
func (s *surface) setMaximized(on bool) {
	if s.window == 0 || s.kind != driver.SurfaceWindow || s.embedded || ffi.GetBool(s.window, sel("isZoomed")) == on {
		return
	}
	ffi.SendID(s.window, sel("zoom:"), objc.ID(0))
}

// setConstraints limits the window, a panel being the app's to size.
// miniaturize: does nothing without Miniaturizable, and zoom: nothing
// once windowShouldZoom:toFrame: declines, so the app's commands, the
// title bar's double click and the menus all follow.
func (s *surface) setConstraints(c driver.WindowConstraints) {
	w := s.window
	if w == 0 || s.kind != driver.SurfaceWindow {
		return
	}
	s.constraints = c
	ffi.SendSize(w, sel("setContentMinSize:"), apple.CGSize{Width: float64(c.MinWidth), Height: float64(c.MinHeight)})
	limit := func(p driver.Points) float64 {
		if p > 0 {
			return float64(p)
		}
		return math.MaxFloat32
	}
	ffi.SendSize(w, sel("setContentMaxSize:"), apple.CGSize{Width: limit(c.MaxWidth), Height: limit(c.MaxHeight)})
	s.applySpaces()
	mask := ffi.GetUint(w, selStyleMask)
	style := mask | styleResizable | styleMiniaturizable
	if c.NoResize {
		style &^= styleResizable
	}
	if c.NoMinimize {
		style &^= styleMiniaturizable
	}
	if style != mask {
		ffi.SendUint(w, sel("setStyleMask:"), style)
		s.applyTitleBar()
	}
	if zoom := ffi.GetIDOfInt(w, selStandardButton, zoomButton); zoom != 0 {
		ffi.SendBool(zoom, sel("setEnabled:"), !c.NoMaximize)
	}
	if mask&maskFullScreen != 0 {
		return
	}
	size := ffi.GetRect(s.native, selBounds).Size
	shown := driver.Size{Width: driver.Points(size.Width), Height: driver.Points(size.Height)}
	if fit := c.Clamp(shown); fit != shown {
		ffi.SendSize(w, sel("setContentSize:"), apple.CGSize{Width: float64(fit.Width), Height: float64(fit.Height)})
	}
}

func (s *surface) applyTitleBar() {
	if s.kind == driver.SurfacePanel {
		return // Panels manage their own titlebar for rounding the frame.
	}
	w := s.window
	hidden := s.titleBar == driver.TitleBarHidden
	mask := ffi.GetUint(w, sel("styleMask"))
	if hidden {
		mask |= maskFullSize
	} else {
		mask &^= maskFullSize
	}
	ffi.SendUint(w, sel("setStyleMask:"), mask)
	s.applyTitleBarLook()
	visibility := titleVisible
	if hidden {
		visibility = titleHidden
	}
	ffi.SendInt(w, sel("setTitleVisibility:"), visibility)
	for i := range 3 {
		if b := ffi.GetIDOfInt(w, selStandardButton, i); b != 0 {
			ffi.SendBool(b, sel("setHidden:"), hidden && s.controls.Hidden)
		}
	}
	s.layoutTrafficLights()
	s.refresh()
	// AppKit can restore the old content size after setStyleMask:. The block holds the window until it has run, so it never depends on a release being queued after it, and leaves a surface that closed or changed windows meanwhile alone.
	ffi.Send(w, sel("retain"))
	apple.OnMain(func() {
		defer ffi.Send(w, selRelease)
		if s.closed || s.window != w {
			return
		}
		content := ffi.GetID(w, sel("contentView"))
		size := ffi.GetRectOfRect(w, sel("contentRectForFrameRect:"), ffi.GetRect(w, sel("frame"))).Size
		if ffi.GetRect(content, sel("frame")).Size != size {
			ffi.SendSize(content, selSetFrameSize, size)
		}
		s.applyTitleBarLook()
		s.layoutTrafficLights()
		s.refresh()
	})
}

// blendsTitleBar reports whether the default title bar shows the color along the top of the content: the core knows one, and the window draws an opaque background, being neither transparent nor behind a material.
func (s *surface) blendsTitleBar() bool {
	return s.kind == driver.SurfaceWindow && !s.embedded && s.titleBar == driver.TitleBarDefault && s.background&0xff == 0xff && !s.transparent && s.effect == 0
}

// applyTitleBarLook makes the title bar transparent while it is hidden or blends with the content, over the window's background (applyBackground), and has a blending bar's title and traffic lights read in the appearance of the color under them; otherwise they follow the window's.
func (s *surface) applyTitleBarLook() {
	w := s.window
	if w == 0 || s.embedded || s.kind != driver.SurfaceWindow {
		return // no window of the app's own
	}
	blends := s.blendsTitleBar()
	ffi.SendBool(w, sel("setTitlebarAppearsTransparent:"), s.titleBar == driver.TitleBarHidden || blends)
	s.applyBackground()
	// The close button's superview is the title bar's view, whose appearance its title and buttons draw in.
	close := ffi.GetIDOfInt(w, selStandardButton, 0)
	if close == 0 {
		return
	}
	bar := ffi.GetID(close, selSuperview)
	if bar == 0 {
		return
	}
	look := driver.AppearanceSystem
	if blends {
		look = driver.AppearanceLight
		if s.background.Dark() {
			look = driver.AppearanceDark
		}
	}
	ffi.SendID(bar, sel("setAppearance:"), nsAppearance(look))
}

// layoutTrafficLights puts the traffic lights in the app's bar: the
// close button's top left corner at the app's TrafficLights, by default
// 16 points in from the window's left edge as NSGo places them and
// centered in the bar, then moved by its Offset. Without a bar height or
// a place of the app's they stay where AppKit lays them out. AppKit puts
// them back whenever it lays the title bar out, so this runs after each
// of the window's layout passes (NsgoWindow), and changes only what moved.
func (s *surface) layoutTrafficLights() {
	w := s.window
	at := s.controls.TrafficLights
	// An embedding host's toolbar lays the title bar out itself.
	if w == 0 || s.titleBar != driver.TitleBarHidden || s.titleHeight <= 0 && at == (driver.Point{}) && s.controls.Offset == (driver.Point{}) ||
		ffi.GetID(w, sel("toolbar")) != 0 {
		s.restoreTrafficLights()
		return
	}
	if ffi.GetUint(w, selStyleMask)&maskFullScreen != 0 {
		return
	}
	close := ffi.GetIDOfInt(w, selStandardButton, 0)
	if close == 0 {
		return
	}
	bar := ffi.GetID(close, selSuperview)
	container := ffi.GetID(bar, selSuperview)
	if container == 0 {
		return
	}
	button := ffi.GetRect(close, sel("frame"))
	height := float64(s.barHeight())
	frame := ffi.GetRect(container, sel("frame"))
	if y := ffi.GetRect(w, sel("frame")).Size.Height - height; frame.Size.Height != height || frame.Origin.Y != y {
		frame.Size.Height, frame.Origin.Y = height, y
		ffi.SendRect(container, selSetFrame, frame)
	}
	left, top := float64(at.X), float64(at.Y)
	if left <= 0 {
		left = trafficLightsLeft
	}
	if top <= 0 {
		top = max((height-button.Size.Height)/2, 0)
	}
	left += float64(s.controls.Offset.X)
	top += float64(s.controls.Offset.Y)
	if !ffi.GetBool(bar, sel("isFlipped")) {
		top = ffi.GetRect(bar, selBounds).Size.Height - top - button.Size.Height
	}
	mini := ffi.GetIDOfInt(w, selStandardButton, 1)
	gap := ffi.GetRect(mini, sel("frame")).Origin.X - button.Origin.X
	for i := range 3 {
		b := ffi.GetIDOfInt(w, selStandardButton, i)
		origin := apple.CGPoint{X: left + float64(i)*gap, Y: top}
		if b != 0 && ffi.GetRect(b, sel("frame")).Origin != origin {
			ffi.SendPoint(b, selSetFrameOrigin, origin)
		}
	}
	s.placed = true
}

// restoreTrafficLights gives the traffic lights back to AppKit after
// layoutTrafficLights placed them. A layout pass of the window leaves
// them where they are; hiding and showing them again makes AppKit lay
// the title bar out, as Electron's window_buttons_proxy.mm notes.
func (s *surface) restoreTrafficLights() {
	if !s.placed || s.window == 0 {
		return
	}
	s.placed = false
	for i := range 3 {
		if b := ffi.GetIDOfInt(s.window, selStandardButton, i); b != 0 {
			hidden := ffi.GetBool(b, sel("isHidden"))
			ffi.SendBool(b, sel("setHidden:"), !hidden)
			ffi.SendBool(b, sel("setHidden:"), hidden)
		}
	}
}

// barHeight is the hidden title bar's height: the app's, or the one
// AppKit gives the window's own title bar.
func (s *surface) barHeight() driver.Points {
	if s.titleHeight > 0 {
		return s.titleHeight
	}
	w := s.window
	mask := ffi.GetUint(w, selStyleMask)
	frame := ffi.GetRect(w, sel("frame"))
	content := ffi.GetRectOfRectUint(objc.ID(apple.Class("NSWindow")), selContentRectForFrame, frame, mask&^maskFullSize)
	if h := frame.Size.Height - content.Size.Height; h > 0 {
		return driver.Points(h)
	}
	return titleBarHeight
}

// titleBarArea is what a hidden title bar covers: its height on top and
// the traffic lights on the left, unless the app hid them.
func (s *surface) titleBarArea() driver.Edges {
	w := s.window
	if w == 0 || s.titleBar != driver.TitleBarHidden || s.transparent {
		return driver.Edges{}
	}
	if ffi.GetUint(w, selStyleMask)&maskFullScreen != 0 {
		return driver.Edges{}
	}
	height := s.barHeight()
	if ffi.GetID(w, sel("toolbar")) != 0 {
		// The toolbar an embedding host put there, as AppKit laid it out.
		frame := ffi.GetRect(w, sel("frame"))
		layout := ffi.GetRect(w, sel("contentLayoutRect"))
		if h := frame.Size.Height - (layout.Origin.Y + layout.Size.Height); h > 0 {
			height = driver.Points(h)
		}
	}
	if s.controls.Hidden {
		return driver.Edges{Top: height}
	}
	left := driver.Points(trafficLightsWidth)
	if zoom := ffi.GetIDOfInt(w, selStandardButton, zoomButton); zoom != 0 {
		f := ffi.GetRect(zoom, sel("frame"))
		if r := f.Origin.X + f.Size.Width + 8; r > 8 {
			left = driver.Points(r)
		}
	}
	return driver.Edges{Top: height, Left: left}
}

// takePress moves the window from a drag handle, or starts or extends a
// selection, at a left press the view has been given; it reports whether
// it took the press from the view. AppKit has already activated the
// window, so the press reaches the views it hit.
func (s *surface) takePress(event objc.ID) bool {
	return s.dragWindow(event) || s.selectPress(event)
}

// dragWindow moves the window, or zooms it on a double click, when a
// left mouse down lands on a window drag handle; it reports whether it
// took the press. The nearest view from the one hit up that sets
// WindowDrag decides; an input, a scroll view or a view with press or
// gesture handlers nearer than it keeps the press.
func (s *surface) dragWindow(event objc.ID) bool {
	loc := eventLocation(event)
	up := ffi.GetID(s.native, selSuperview)
	if up == 0 {
		return false
	}
	hit := s.hitTestAt(loc, true)
	if !dragsWindow(hit, up) {
		return false
	}
	// A transparent window has no title bar whose double-click zooms or minimizes it, as a desktop pet's must not: it drags as for one click.
	if ffi.GetInt(event, sel("clickCount")) == 2 && !s.transparent {
		defaults := ffi.GetID(objc.ID(apple.Class("NSUserDefaults")), sel("standardUserDefaults"))
		switch apple.GoString(ffi.GetIDOfID(defaults, sel("stringForKey:"), apple.NSString("AppleActionOnDoubleClick"))) {
		case "Minimize":
			ffi.SendID(s.window, sel("miniaturize:"), objc.ID(0))
		case "None":
		default:
			ffi.SendID(s.window, sel("zoom:"), objc.ID(0))
		}
		return true
	}
	ffi.SendID(s.window, sel("performWindowDragWithEvent:"), event)
	return true
}

func dragsWindow(hit, stop objc.ID) bool {
	for n := hit; n != 0 && n != stop; n = ffi.GetID(n, selSuperview) {
		v := views[n]
		if v == nil {
			continue
		}
		if v.native != n {
			return false // an input's field
		}
		switch v.windowDrag {
		case driver.WindowDragOn:
			return true
		case driver.WindowDragOff:
			return false
		}
		if v.takesPointer() {
			return false
		}
	}
	return false
}

// takesPointer reports whether presses on v are the app's.
func (v *view) takesPointer() bool {
	return v.kind == driver.KindInput || v.kind == driver.KindScroll || v.kind == driver.KindWeb || v.pressable() ||
		v.events.Has(driver.EventPan) || v.events.Has(driver.EventPinch) || v.events.Has(driver.EventRotation) ||
		v.events.Has(driver.EventContextMenu) || v.dragsFiles()
}

// setMenu makes entries the menu bar, or restores the default one.
func (s *surface) setMenu(entries []driver.MenuEntry) {
	menuSequence++
	s.menuOrder = menuSequence
	mainMenuSurface = s
	nsApp := ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
	s.menuEntries = entries
	if entries == nil {
		if s.menu != 0 {
			defer ffi.Send(s.menu, selRelease)
			s.menu = 0
		}
		showDefaultMenu()
		s.registerMenus(0)
		return
	}
	s.ensureMenuTarget()
	clear(s.notInText)
	clear(s.roleFallback)
	clear(s.editingKeys)
	bar := ffi.GetID(objc.ID(apple.Class("NSMenu")), selNew)
	for _, e := range entries {
		if e.Separator {
			continue
		}
		items := e.Items
		if len(items) == 0 && !e.Role.HoldsMenu() {
			// A top-level action gets a menu of its own.
			items = []driver.MenuEntry{e}
		}
		holder := s.holder(e.Role, menutext.Label(s.language, &e, s.name()), e.Disabled, e.Icon, items)
		ffi.SendID(bar, sel("addItem:"), holder)
		ffi.Send(holder, selRelease)
	}
	if s.menu != 0 && ffi.GetID(nsApp, sel("mainMenu")) == s.menu {
		// setMainMenu: redraws the whole bar, which flickers as an app
		// sets its menu again, such as for an item it checks, so the bar
		// shown takes the new one's items in place.
		syncMenu(s.menu, bar)
		ffi.Send(bar, selRelease)
		s.directMenu(s.menu)
		s.registerMenus(s.menu)
		return
	}
	s.directMenu(bar)
	ffi.SendID(nsApp, sel("setMainMenu:"), bar)
	s.registerMenus(bar)
	if s.menu != 0 {
		ffi.Send(s.menu, selRelease)
	}
	s.menu = bar
}

// restoreMainMenu puts the newest surviving surface's menu back on AppKit's menu bar as s, its current owner, closes, or the default menu when none remains. The surface sets its menu again rather than showing its old bar: the bars shown since took that bar's Services menu, which AppKit fills, and registered their own Window and Help menus.
func (s *surface) restoreMainMenu() {
	var next *surface
	for candidate, alive := range surfaces {
		if !alive || candidate == nil || candidate.closed || candidate.embedded || candidate.menuOrder == 0 {
			continue
		}
		if next == nil || candidate.menuOrder > next.menuOrder {
			next = candidate
		}
	}
	if next != nil {
		next.setMenu(next.menuEntries)
		return
	}
	showDefaultMenu()
	s.registerMenus(0)
	mainMenuSurface = nil
}

// dockMenu is the menu applicationDockMenu: hands AppKit, the one a surface set last (core.Scope.SetDockMenu), and that surface, whose engine hears its items.
var dockMenu struct {
	menu   objc.ID
	target *surface
}

// setDockMenu makes entries the app's Dock menu, nil none. AppKit asks for it as the Dock shows the menu, so it is built here, ahead of time.
func (s *surface) setDockMenu(entries []driver.MenuEntry) {
	clearDockMenu()
	if entries == nil {
		return
	}
	s.ensureMenuTarget()
	dockMenu.menu, dockMenu.target = s.dockSubmenu("", entries), s
	s.directMenu(dockMenu.menu)
}

// clearDockMenu leaves the app with the system's Dock items alone.
func clearDockMenu() {
	if dockMenu.menu != 0 {
		ffi.Send(dockMenu.menu, selRelease)
	}
	dockMenu.menu, dockMenu.target = 0, nil
}

// dockSubmenu returns a new menu of Dock items: as submenu builds the application menu's, but its actions report EventDockMenu, and roles and shortcuts, which a Dock menu has none of, are left out.
func (s *surface) dockSubmenu(title string, items []driver.MenuEntry) objc.ID {
	m := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSMenu")), selAlloc), sel("initWithTitle:"), apple.NSString(title))
	lastSeparator := true
	for _, e := range items {
		if e.Separator {
			if !lastSeparator {
				sep := ffi.GetID(objc.ID(apple.Class("NSMenuItem")), sel("separatorItem"))
				ffi.SendID(sep, selSetIdentifier, ownItem())
				ffi.SendID(m, sel("addItem:"), sep)
				lastSeparator = true
			}
			continue
		}
		action := objc.SEL(0)
		switch {
		case e.Disabled:
			action = selMenuDisabled
		case e.ID != 0 && len(e.Items) == 0:
			action = selDockMenuChosen
		}
		it := ffi.GetIDOfIDSelID(ffi.GetID(objc.ID(apple.Class("NSMenuItem")), selAlloc), sel("initWithTitle:action:keyEquivalent:"), apple.NSString(e.Label), action, apple.NSString(""))
		ffi.SendID(it, selSetIdentifier, ownItem())
		if action == selDockMenuChosen {
			ffi.SendID(it, selSetTarget, s.menuTarget)
			ffi.SendInt(it, sel("setTag:"), int(e.ID))
		}
		if e.Checkable {
			state := 0
			if e.Checked {
				state = 1
			}
			ffi.SendInt(it, sel("setState:"), state)
		}
		applyMenuIcon(it, e.Icon)
		if e.Subtitle != "" && len(e.Items) == 0 && ffi.GetBoolOfSel(it, sel("respondsToSelector:"), sel("setSubtitle:")) {
			ffi.SendID(it, sel("setSubtitle:"), apple.NSString(e.Subtitle))
		}
		if len(e.Items) > 0 {
			sub := s.dockSubmenu(e.Label, e.Items)
			ffi.SendID(it, sel("setSubmenu:"), sub)
			ffi.Send(sub, selRelease)
		}
		ffi.SendID(m, sel("addItem:"), it)
		ffi.Send(it, selRelease)
		lastSeparator = false
	}
	if n := ffi.GetInt(m, sel("numberOfItems")); n > 0 && lastSeparator {
		ffi.SendInt(m, sel("removeItemAtIndex:"), n-1)
	}
	return m
}

// syncMenu makes the app's items of menu m what next is, keeping those
// still of the same kind and taking the others from next. The items
// AppKit adds itself, such as the Edit menu's Start Dictation, stay.
func syncMenu(m, next objc.ID) {
	if t := ffi.GetID(next, sel("title")); apple.GoString(ffi.GetID(m, sel("title"))) != apple.GoString(t) {
		ffi.SendID(m, sel("setTitle:"), t)
	}
	var old []objc.ID
	for i := range ffi.GetInt(m, sel("numberOfItems")) {
		if it := ffi.GetIDOfInt(m, selItemAtIndex, i); isOwnItem(it) {
			old = append(old, it)
		}
	}
	n := ffi.GetInt(next, sel("numberOfItems"))
	items := make([]objc.ID, n)
	for i := range items {
		items[i] = ffi.GetID(ffi.GetIDOfInt(next, selItemAtIndex, 0), sel("retain"))
		ffi.SendInt(next, sel("removeItemAtIndex:"), 0)
	}
	at := 0 // where the next item goes: after the one before it
	for i, it := range items {
		if i < len(old) {
			if sameMenuKind(old[i], it) {
				syncMenuItem(old[i], it)
				ffi.Send(it, selRelease)
				at = ffi.GetIntOfID(m, sel("indexOfItem:"), old[i]) + 1
				continue
			}
			ffi.SendID(m, sel("removeItem:"), old[i])
		}
		ffi.SendIDInt(m, sel("insertItem:atIndex:"), it, at)
		ffi.Send(it, selRelease)
		at++
	}
	for _, it := range old[min(n, len(old)):] {
		ffi.SendID(m, sel("removeItem:"), it)
	}
}

var selSetIdentifier = sel("setIdentifier:")

// ownItemID is the identifier of the menu items NSGo makes.
const ownItemID = "dev.nsgo.menu"

func ownItem() objc.ID { return apple.NSString(ownItemID) }

func isOwnItem(it objc.ID) bool { return apple.GoString(ffi.GetID(it, sel("identifier"))) == ownItemID }

var selItemAtIndex = sel("itemAtIndex:")

// sameMenuKind reports whether a and b are both separators, both hold
// submenus or both are actions.
func sameMenuKind(a, b objc.ID) bool {
	sep := sel("isSeparatorItem")
	sub := ffi.GetID(a, sel("submenu")) != 0
	return ffi.GetBool(a, sep) == ffi.GetBool(b, sep) && sub == (ffi.GetID(b, sel("submenu")) != 0) &&
		// A holder's tag is the role that registers its menu with AppKit, which fills it, so a menu of another role is a new one.
		(!sub || ffi.GetInt(a, sel("tag")) == ffi.GetInt(b, sel("tag")))
}

// syncMenuItem gives item it what next has, setting only what changed.
func syncMenuItem(it, next objc.ID) {
	if ffi.GetBool(next, sel("isSeparatorItem")) {
		return
	}
	for _, p := range [][2]string{{"title", "setTitle:"}, {"keyEquivalent", "setKeyEquivalent:"}} {
		if v := ffi.GetID(next, sel(p[0])); apple.GoString(ffi.GetID(it, sel(p[0]))) != apple.GoString(v) {
			ffi.SendID(it, sel(p[1]), v)
		}
	}
	if v := ffi.GetUint(next, sel("keyEquivalentModifierMask")); ffi.GetUint(it, sel("keyEquivalentModifierMask")) != v {
		ffi.SendUint(it, sel("setKeyEquivalentModifierMask:"), v)
	}
	if v := ffi.GetSel(next, sel("action")); ffi.GetSel(it, sel("action")) != v {
		ffi.SendSel(it, sel("setAction:"), v)
	}
	if v := ffi.GetID(next, sel("target")); ffi.GetID(it, sel("target")) != v {
		ffi.SendID(it, selSetTarget, v)
	}
	for _, p := range [][2]string{{"tag", "setTag:"}, {"state", "setState:"}} {
		if v := ffi.GetInt(next, sel(p[0])); ffi.GetInt(it, sel(p[0])) != v {
			ffi.SendInt(it, sel(p[1]), v)
		}
	}
	if v := ffi.GetID(next, sel("image")); ffi.GetID(it, sel("image")) != v {
		ffi.SendID(it, sel("setImage:"), v)
	}
	if ffi.GetBoolOfSel(it, sel("respondsToSelector:"), sel("setPreferredImageVisibility:")) {
		if v := ffi.GetInt(next, sel("preferredImageVisibility")); ffi.GetInt(it, sel("preferredImageVisibility")) != v {
			ffi.SendInt(it, sel("setPreferredImageVisibility:"), v)
		}
	}
	if ffi.GetBoolOfSel(it, sel("respondsToSelector:"), sel("setSubtitle:")) {
		if v := ffi.GetID(next, sel("subtitle")); apple.GoString(ffi.GetID(it, sel("subtitle"))) != apple.GoString(v) {
			ffi.SendID(it, sel("setSubtitle:"), v)
		}
	}
	if sub := ffi.GetID(next, sel("submenu")); sub != 0 {
		syncMenu(ffi.GetID(it, sel("submenu")), sub)
	}
}

// relabelMenus says the menu bar again in the surface's language.
func (s *surface) relabelMenus() {
	if s.language != defaultLanguage {
		rebuildDefaultMenu(s.language)
	}
	if defaultMenu != 0 {
		s.directMenu(defaultMenu)
	}
	if s.menu != 0 {
		s.setMenu(s.menuEntries)
	}
}

// The action of disabled items: nothing answers it, so AppKit disables
// them as it validates the menu.
var selMenuDisabled = sel("nsgoMenuItemDisabled:")

// holder returns a new item holding a submenu of items.
func (s *surface) holder(role driver.MenuRole, label string, disabled bool, icon driver.MenuIcon, items []driver.MenuEntry) objc.ID {
	var action objc.SEL
	if disabled {
		action = selMenuDisabled
	}
	it := ffi.GetIDOfIDSelID(ffi.GetID(objc.ID(apple.Class("NSMenuItem")), selAlloc), sel("initWithTitle:action:keyEquivalent:"), apple.NSString(label), action, apple.NSString(""))
	ffi.SendID(it, selSetIdentifier, ownItem())
	if role.HoldsMenu() {
		// The tag marks the role, which registerMenus finds in the bar shown; a holder's tag is otherwise unused.
		ffi.SendInt(it, sel("setTag:"), -int(role))
	}
	applyMenuIcon(it, icon)
	sub := s.submenu(label, items)
	ffi.SendID(it, sel("setSubmenu:"), sub)
	ffi.Send(sub, selRelease)
	return it
}

// registeredHelp is the Help menu registerMenus last gave AppKit.
var registeredHelp objc.ID

// registerMenus tells AppKit which of bar's submenus are the Services, Window and Help menus, the first each role marks. It runs on the bar shown, as syncMenu keeps that bar's submenus, which AppKit fills, rather than the new bar's, and AppKit takes a Window menu only from the main menu. AppKit keeps the first Services menu it is given, ignoring any other and nil, so a later Services holder takes that menu over with its own items, and it ignores nil for the Window menu too, which then stays a menu no bar shows; a Help menu given before and no longer marked is taken back, leaving AppKit to find one by its title.
func (s *surface) registerMenus(bar objc.ID) {
	holders := map[driver.MenuRole]objc.ID{}
	var walk func(m objc.ID)
	walk = func(m objc.ID) {
		for i := range ffi.GetInt(m, sel("numberOfItems")) {
			it := ffi.GetIDOfInt(m, selItemAtIndex, i)
			sub := ffi.GetID(it, sel("submenu"))
			if sub == 0 || !isOwnItem(it) {
				continue
			}
			if tag := ffi.GetInt(it, sel("tag")); tag < 0 {
				if r := driver.MenuRole(-tag); r.HoldsMenu() && holders[r] == 0 {
					holders[r] = it
				}
			}
			walk(sub)
		}
	}
	if bar != 0 {
		walk(bar)
	}
	nsApp := ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
	if it := holders[driver.MenuServices]; it != 0 {
		if cur := ffi.GetID(nsApp, sel("servicesMenu")); cur == 0 {
			ffi.SendID(nsApp, sel("setServicesMenu:"), ffi.GetID(it, sel("submenu")))
		} else if sub := ffi.GetID(it, sel("submenu")); cur != sub {
			if super := ffi.GetID(cur, sel("supermenu")); super != 0 {
				// A menu is in one menu at a time: the bar it leaves is being replaced or no longer shown.
				if i := ffi.GetIntOfID(super, sel("indexOfItemWithSubmenu:"), cur); i >= 0 {
					ffi.SendID(ffi.GetIDOfInt(super, selItemAtIndex, i), sel("setSubmenu:"), objc.ID(0))
				}
			}
			syncMenu(cur, sub)
			ffi.SendID(it, sel("setSubmenu:"), cur)
			s.directMenu(cur)
		}
	}
	if it := holders[driver.MenuWindowMenu]; it != 0 {
		if sub := ffi.GetID(it, sel("submenu")); ffi.GetID(nsApp, sel("windowsMenu")) != sub {
			ffi.SendID(nsApp, sel("setWindowsMenu:"), sub)
		}
	}
	help := objc.ID(0)
	if it := holders[driver.MenuHelpMenu]; it != 0 {
		help = ffi.GetID(it, sel("submenu"))
	}
	if cur := ffi.GetID(nsApp, sel("helpMenu")); cur != help && (help != 0 || cur == registeredHelp) {
		ffi.SendID(nsApp, sel("setHelpMenu:"), help)
	}
	registeredHelp = help
}

// submenu returns a new menu of items.
func (s *surface) submenu(title string, items []driver.MenuEntry) objc.ID {
	m := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSMenu")), selAlloc), sel("initWithTitle:"), apple.NSString(title))
	lastSeparator := true
	for _, e := range items {
		switch {
		case e.Separator:
			if !lastSeparator {
				sep := ffi.GetID(objc.ID(apple.Class("NSMenuItem")), sel("separatorItem"))
				ffi.SendID(sep, selSetIdentifier, ownItem())
				ffi.SendID(m, sel("addItem:"), sep)
				lastSeparator = true
			}
			continue
		case len(e.Items) > 0 || e.Role.HoldsMenu():
			holder := s.holder(e.Role, menutext.Label(s.language, &e, s.name()), e.Disabled, e.Icon, e.Items)
			ffi.SendID(m, sel("addItem:"), holder)
			ffi.Send(holder, selRelease)
		default:
			it := s.item(e)
			ffi.SendID(m, sel("addItem:"), it)
			ffi.Send(it, selRelease)
		}
		lastSeparator = false
	}
	if n := ffi.GetInt(m, sel("numberOfItems")); n > 0 && lastSeparator {
		ffi.SendInt(m, sel("removeItemAtIndex:"), n-1)
	}
	return m
}

// The standard actions of the menu roles, sent down the responder chain.
var roleActions = map[driver.MenuRole]string{
	driver.MenuAbout: "orderFrontStandardAboutPanel:", driver.MenuHide: "hide:",
	driver.MenuHideOthers: "hideOtherApplications:", driver.MenuShowAll: "unhideAllApplications:",
	driver.MenuQuit: "terminate:", driver.MenuUndo: "undo:", driver.MenuRedo: "redo:", driver.MenuCut: "cut:",
	driver.MenuCopy: "copy:", driver.MenuPaste: "paste:", driver.MenuSelectAll: "selectAll:",
	driver.MenuPasteAndMatchStyle: "pasteAsPlainText:", driver.MenuDelete: "delete:",
	driver.MenuStartSpeaking: "startSpeaking:", driver.MenuStopSpeaking: "stopSpeaking:",
	driver.MenuBringAllToFront: "arrangeInFront:", driver.MenuMinimize: "performMiniaturize:",
	driver.MenuZoom: "performZoom:", driver.MenuClose: "performClose:",
}

// item returns a new menu item of e.
func (s *surface) item(e driver.MenuEntry) objc.ID {
	title := menutext.Label(s.language, &e, s.name())
	fullScreen := e.Role == driver.MenuToggleFullScreen
	titled := fullScreen && (e.Label == "" || e.Label == e.Role.Label())
	if titled {
		title = locales.In(s.language).EnterFullScreen() // validateMenu retitles it as the window changes
	}
	shortcut := e.Shortcut
	if shortcut == "" && e.Role != driver.MenuRoleNone {
		shortcut = driver.NormalizeKey(e.Role.Shortcut(true))
	}
	key, mods := keyEquivalent(shortcut)
	var action objc.SEL
	switch {
	case e.Disabled:
		action = selMenuDisabled
	case fullScreen:
		action = selMenuFullScreen
	case e.Role != driver.MenuRoleNone:
		if e.ID != 0 && (e.Role.EditsText() || e.Role == driver.MenuPasteAndMatchStyle) {
			action = selMenuRoleChosen
		} else if e.ID != 0 {
			action = selMenuChosen
		} else {
			action = sel(roleActions[e.Role])
		}
	case e.ID != 0:
		action = selMenuChosen
	}
	it := ffi.GetIDOfIDSelID(ffi.GetID(objc.ID(apple.Class("NSMenuItem")), selAlloc), sel("initWithTitle:action:keyEquivalent:"), apple.NSString(title), action, apple.NSString(key))
	ffi.SendID(it, selSetIdentifier, ownItem())
	if key != "" {
		ffi.SendUint(it, sel("setKeyEquivalentModifierMask:"), mods)
	}
	if action == selMenuFullScreen {
		ffi.SendID(it, selSetTarget, s.menuTarget)
		if titled {
			ffi.SendInt(it, sel("setTag:"), fullScreenTitled)
		}
	}
	if action == selMenuRoleChosen {
		if s.roleFallback == nil {
			s.roleFallback = map[uint32]driver.MenuRole{}
		}
		s.roleFallback[uint32(e.ID)] = e.Role
		ffi.SendID(it, selSetTarget, s.menuTarget)
		ffi.SendInt(it, sel("setTag:"), int(e.ID))
	}
	if action == selMenuChosen {
		ffi.SendID(it, selSetTarget, s.menuTarget)
		ffi.SendInt(it, sel("setTag:"), int(e.ID))
		if e.NotInText && key != "" {
			if s.notInText == nil {
				s.notInText = map[uint32]bool{}
			}
			s.notInText[e.ID] = true
			if action := editingKey(key, mods); action != 0 {
				if s.editingKeys == nil {
					s.editingKeys = map[uint32]objc.SEL{}
				}
				s.editingKeys[e.ID] = action
			}
		}
	}
	if e.Checkable {
		state := 0
		if e.Checked {
			state = 1
		}
		ffi.SendInt(it, sel("setState:"), state)
	}
	applyMenuIcon(it, e.Icon)
	if e.Subtitle != "" && ffi.GetBoolOfSel(it, sel("respondsToSelector:"), sel("setSubtitle:")) {
		ffi.SendID(it, sel("setSubtitle:"), apple.NSString(e.Subtitle))
	}
	return it
}

// editingKey returns the action of the editing role whose key equivalent is key with mods, such as undo: for ⌘Z, or 0. A field editor takes these keys only through the menu: it has no binding of its own for them.
func editingKey(key string, mods uint) objc.SEL {
	for _, r := range []driver.MenuRole{driver.MenuUndo, driver.MenuRedo, driver.MenuCut, driver.MenuCopy,
		driver.MenuPaste, driver.MenuSelectAll, driver.MenuPasteAndMatchStyle} {
		if k, m := keyEquivalent(driver.NormalizeKey(r.Shortcut(true))); k == key && m == mods {
			return sel(roleActions[r])
		}
	}
	return 0
}

// name is the app's name, for the app menu's items: in the menus'
// language as the bundle says it, else the app's title, else the name
// the system gives it in the languages it launched in.
func (s *surface) name() string {
	if name := apple.BundleName(s.language); name != "" {
		return name
	}
	if s.appName == "" {
		s.appName = apple.GoString(ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSRunningApplication")), sel("currentApplication")), sel("localizedName")))
	}
	return s.appName
}

// AppKit's function key characters of the keys core.NormalizeKey names.
var keyEquivalents = map[string]rune{
	"enter": '\r', "escape": 0x1b, "tab": '\t', "space": ' ', "backspace": 0x08, "delete": 0xF728,
	"up": 0xF700, "down": 0xF701, "left": 0xF702, "right": 0xF703, "insert": 0xF727,
	"home": 0xF729, "end": 0xF72B, "pageup": 0xF72C, "pagedown": 0xF72D, "printscreen": 0xF738,
	"plus": '=', "minus": '-',
}

// keyEquivalent returns a normalized shortcut's key equivalent and its
// modifier mask; mod is Command.
func keyEquivalent(shortcut string) (string, uint) {
	if shortcut == "" {
		return "", 0
	}
	modifiers, name := driver.SplitKeyStroke(shortcut)
	const shift, control, option, command = 1 << 17, 1 << 18, 1 << 19, 1 << 20
	var mods uint
	for _, m := range modifiers {
		switch m {
		case "mod", "meta":
			mods |= command
		case "ctrl":
			mods |= control
		case "alt":
			mods |= option
		case "shift":
			mods |= shift
		}
	}
	key := name
	if r, ok := keyEquivalents[name]; ok {
		key = string(r)
	} else if len(name) > 1 && name[0] == 'f' {
		n := 0
		for _, c := range name[1:] {
			if c < '0' || c > '9' {
				n = -1
				break
			}
			n = n*10 + int(c-'0')
		}
		if n >= 1 && n <= 35 {
			key = string(rune(0xF704 + n - 1))
		}
	}
	return key, mods
}

// menuTargets are the surfaces of the menu items' targets.
var menuTargets = map[objc.ID]*surface{}

// ensureMenuTarget makes the target of the surface's menu items.
func (s *surface) ensureMenuTarget() {
	if s.menuTarget == 0 {
		s.menuTarget = ffi.GetID(objc.ID(classMenuTarget), selNew)
		menuTargets[s.menuTarget] = s
	}
}

// validateMenu disables an item whose shortcut a field with the keyboard focus keeps while a key press looks for it, so AppKit hands the key to the field; clicked, the item is enabled. An item whose key is an editing role's, such as ⌘Z, stays enabled, and menuChosen sends the field the role's action, since a field editor has no binding of its own for those keys and takes them only from the menu.
func validateMenu(self objc.ID, _ objc.SEL, item objc.ID) bool {
	s := menuTargets[self]
	if s != nil && ffi.GetSel(item, sel("action")) == selMenuFullScreen {
		return s.validateFullScreen(item)
	}
	id := uint32(ffi.GetInt(item, sel("tag")))
	if s != nil {
		if role, ok := s.roleFallback[id]; ok {
			return s.validateRoleMenuItem(item, role)
		}
	}
	if s == nil || !s.notInText[id] || s.editingKeys[id] != 0 {
		return true
	}
	return s.keyField() == 0
}

// validateRoleMenuItem asks the responder AppKit would use for an editing role whether it can carry out the action, in the same window that choosing the item uses. No editor leaves the item to the app's OnSelect fallback.
func (s *surface) validateRoleMenuItem(item objc.ID, role driver.MenuRole) bool {
	action := sel(roleActions[role])
	if action == 0 {
		return true
	}
	w := s.roleWindow()
	var target objc.ID
	if ws := windowSurface(w); ws != nil {
		if !ws.edits(action) {
			return true
		}
		target = w
	} else {
		target = ffi.GetIDOfSelIDID(nsApp(), sel("targetForAction:to:from:"), action, objc.ID(0), objc.ID(0))
	}
	if target == 0 {
		return true
	}
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("firstResponder")) && windowEditing(target) {
		first := ffi.GetID(target, sel("firstResponder"))
		switch role {
		case driver.MenuUndo, driver.MenuRedo:
			if ffi.GetBoolOfSel(first, sel("respondsToSelector:"), sel("undoManager")) {
				manager := ffi.GetID(first, sel("undoManager"))
				if manager == 0 {
					break
				}
				if role == driver.MenuUndo {
					return ffi.GetBool(manager, sel("canUndo"))
				}
				return ffi.GetBool(manager, sel("canRedo"))
			}
		case driver.MenuCut, driver.MenuCopy, driver.MenuDelete:
			if ffi.GetBoolOfSel(first, sel("respondsToSelector:"), selSelectedRange) {
				selected := ffi.GetRange(first, selSelectedRange)
				return selected.Length != 0
			}
		}
	}
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("firstResponder")) {
		if first := ffi.GetID(target, sel("firstResponder")); first != 0 {
			target = first
		}
	}
	oldAction := ffi.GetSel(item, sel("action"))
	ffi.SendSel(item, sel("setAction:"), action)
	defer ffi.SendSel(item, sel("setAction:"), oldAction)
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("validateUserInterfaceItem:")) {
		return ffi.GetBoolOfID(target, sel("validateUserInterfaceItem:"), item)
	}
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("validateMenuItem:")) {
		return ffi.GetBoolOfID(target, sel("validateMenuItem:"), item)
	}
	return true
}

// panelMenuKeyEvent holds the keyDown event currently being validated and
// dispatched by performPanelMenuKeyEquivalent, so validateMenu's keyField and
// roleWindow see it even when panel sendEvent: is invoked outside NSApp's run
// loop. Only the main thread accesses it.
var panelMenuKeyEvent objc.ID

// keyField returns the window a key press looking for a menu item's key equivalent went to when a field or a web view in it has the keyboard focus, and 0 otherwise. The menu bar is the app's whichever surface set it, so the window is the key's own, any of the app's or AppKit's: the event's, else the key window, the main window, and the menu's own window while no window has the keyboard.
func (s *surface) keyField() objc.ID {
	const keyDown = 10 // NSEventTypeKeyDown
	app := nsApp()
	e := panelMenuKeyEvent
	if e == 0 {
		e = ffi.GetID(app, sel("currentEvent"))
	}
	if e == 0 || ffi.GetUint(e, sel("type")) != keyDown {
		return 0
	}
	w := ffi.GetID(e, selWindow)
	if w == 0 {
		w = ffi.GetID(app, sel("keyWindow"))
	}
	if w == 0 {
		w = ffi.GetID(app, sel("mainWindow"))
	}
	if w == 0 && !s.embedded {
		w = s.window
	}
	if w == 0 || !windowEditing(w) {
		return 0
	}
	return w
}

// validateFullScreen enables a full screen item while a window has the
// keyboard focus, and titles it by what choosing it does there.
func (s *surface) validateFullScreen(item objc.ID) bool {
	w := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication")), sel("keyWindow"))
	if w == 0 {
		return false
	}
	if ffi.GetInt(item, sel("tag")) == fullScreenTitled {
		msgs, title := locales.In(s.language), ""
		if ffi.GetUint(w, selStyleMask)&maskFullScreen != 0 {
			title = msgs.ExitFullScreen()
		} else {
			title = msgs.EnterFullScreen()
		}
		ffi.SendID(item, sel("setTitle:"), apple.NSString(title))
	}
	return true
}

// menuFullScreen toggles the window with the keyboard focus.
func menuFullScreen(objc.ID, objc.SEL, objc.ID) {
	ffi.SendID(ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication")), sel("keyWindow")), sel("toggleFullScreen:"), objc.ID(0))
}

// menuChosen reports a chosen menu item's ID to its surface, or, for an item whose key is an editing role's chosen by that key while a field or a web view has the keyboard focus, sends the role's action to it in the item's place (validateMenu).
func menuChosen(self objc.ID, _ objc.SEL, item objc.ID) {
	s := menuTargets[self]
	id := ffi.GetInt(item, sel("tag"))
	if id <= 0 || s == nil || s.engine == nil || s.closed {
		return
	}
	if action := s.editingKeys[uint32(id)]; action != 0 {
		if w := s.keyField(); w != 0 {
			ffi.SendSelID(ffi.GetID(w, sel("firstResponder")), sel("tryToPerform:with:"), action, item)
			return
		}
	}
	s.engine.Dispatch(driver.Event{Kind: driver.EventMenu, Count: uint32(id)})
}

// menuRoleChosen carries out an editing role with an ID: AppKit's action goes down the responder chain when an editor takes it, otherwise the item's ID is reported.
func menuRoleChosen(self objc.ID, _ objc.SEL, item objc.ID) {
	s := menuTargets[self]
	if s == nil || s.engine == nil || s.closed {
		return
	}
	id := uint32(ffi.GetInt(item, sel("tag")))
	action := sel(roleActions[s.roleFallback[id]])
	if action == 0 {
		return
	}
	app := nsApp()
	w := s.roleWindow()
	ws := windowSurface(w)
	switch {
	case ws == nil:
		// A window of AppKit's own, such as a panel, edits by its responder.
		target := ffi.GetIDOfSelIDID(app, sel("targetForAction:to:from:"), action, objc.ID(0), objc.ID(0))
		if target != 0 && !ffi.GetBoolOfClass(target, sel("isKindOfClass:"), apple.Class("NSWindow")) {
			ffi.SendSelIDID(app, sel("sendAction:to:from:"), action, target, item)
			return
		}
	case ws.edits(action):
		ffi.SendSelID(ffi.GetID(w, sel("firstResponder")), sel("tryToPerform:with:"), action, item)
		return
	}
	s.engine.Dispatch(driver.Event{Kind: driver.EventMenu, Count: id})
}

// roleWindow is the window whose editor takes a menu role, for both validation and dispatch. While the app is inactive, use the menu's own window.
func (s *surface) roleWindow() objc.ID {
	app := nsApp()
	w := ffi.GetID(app, sel("keyWindow"))
	if w == 0 && panelMenuKeyEvent != 0 {
		w = ffi.GetID(panelMenuKeyEvent, selWindow)
	}
	if w == 0 {
		w = ffi.GetID(app, sel("mainWindow"))
	}
	if w == 0 && !s.embedded {
		w = s.window
	}
	return w
}

// edits reports whether an editor in the surface's window takes an editing role's action: a field or a web view with the keyboard focus, or the surface's text selection for Copy (when something is selected) and Select All. A responder for the action does not settle it, since every window answers undo: and redo: and the surface answers copy: and selectAll: with no selection.
func (s *surface) edits(action objc.SEL) bool {
	if s.editing() {
		return true
	}
	sl := s.selecting
	if sl == nil || ffi.GetID(s.window, sel("firstResponder")) != s.native {
		return false
	}
	return action == sel("selectAll:") || action == sel("copy:") && !sl.model.IsEmpty()
}

// dockMenuChosen reports a chosen Dock menu item's ID to the surface that set the menu.
func dockMenuChosen(self objc.ID, _ objc.SEL, item objc.ID) {
	s := menuTargets[self]
	if id := ffi.GetInt(item, sel("tag")); id > 0 && s != nil && s.engine != nil && !s.closed {
		s.engine.Dispatch(driver.Event{Kind: driver.EventDockMenu, Count: uint32(id)})
	}
}

// panelMenuKeyState captures the inputs that decide whether an unhandled
// keyDown reaching NsgoPanel.sendEvent: should fall back to NSApp.mainMenu.
type panelMenuKeyState struct {
	isPanel    bool
	noActivate bool
	closed     bool
	eventType  uint
	modifiers  uint
	isRepeat   bool
	composing  bool
	appOwnsBar bool
}

// shouldFallbackPanelMenuKey reports whether an unhandled keyDown reaching a
// non-activating key panel's sendEvent: should be matched against NSApp.mainMenu.
// Only non-activating key panels need this fallback while another app owns the
// system menu bar: active apps already route through AppKit's own menu bar, and
// surface.filterEvent already gave OnKeyDown and app key bindings first refusal.
func shouldFallbackPanelMenuKey(st panelMenuKeyState) bool {
	return st.isPanel && !st.noActivate && !st.closed &&
		st.eventType == evKeyDown &&
		st.modifiers&flagCommand != 0 &&
		!st.isRepeat &&
		!st.composing &&
		!st.appOwnsBar
}

// matchMenuItemKey reports whether a menu item with key equivalent itemKey and
// modifier mask itemMask matches a keyDown event with eventKey and eventFlags.
// AppKit implies Shift for uppercase single-letter key equivalents (such as
// defaultMenu's Redo "Z") even when keyEquivalentModifierMask omits flagShift.
func matchMenuItemKey(itemKey string, itemMask uint, eventKey string, eventFlags uint) bool {
	if itemKey == "" || eventKey == "" {
		return false
	}
	const modMask = flagCommand | flagControl | flagOption | flagShift
	wantMods := itemMask & modMask
	if runes := []rune(itemKey); len(runes) == 1 && unicode.IsUpper(runes[0]) {
		wantMods |= flagShift
	}
	return strings.EqualFold(itemKey, eventKey) && wantMods == (eventFlags&modMask)
}

// macAppOwnsMenuBar reports whether this process is both active in AppKit and
// macOS's frontmost application owning the system menu bar. While a
// non-activating key panel takes focus and another app remains active,
// NSRunningApplication (or NSApp) reports inactive and AppKit's menu-bar
// shortcut routing can fail to dispatch mainMenu items such as Quit (Cmd+Q).
func macAppOwnsMenuBar() bool {
	if !ffi.GetBool(nsApp(), sel("isActive")) {
		return false
	}
	cur := ffi.GetID(objc.ID(apple.Class("NSRunningApplication")), sel("currentApplication"))
	return cur != 0 && ffi.GetBool(cur, sel("isActive"))
}

// panelSendEvent forwards unhandled Command key equivalents on a non-activating
// key panel to NSApp.mainMenu while another app owns the menu bar (#3791).
// surface.filterEvent and NSApplication's routeKeyEquivalent run before window
// sendEvent:, so app key bindings (including custom mod+q), OnKeyDown, subview
// key equivalents and menu items AppKit already dispatched are never intercepted
// or run twice.
func panelSendEvent(self objc.ID, cmd objc.SEL, event objc.ID) {
	if !inputAllowed(event) {
		return
	}
	if s := windowSurface(self); s != nil && s.performPanelMenuKeyEquivalent(event) {
		return
	}
	apple.SuperID(self, cmd, event)
}

// performPanelMenuKeyEquivalent dispatches an unhandled Command keyDown on a
// non-activating key panel to the matching enabled item in NSApp.mainMenu while
// another app owns the menu bar, returning whether an item handled it.
func (s *surface) performPanelMenuKeyEquivalent(event objc.ID) bool {
	if s == nil || s.closed || event == 0 || s.window == 0 || s.kind != driver.SurfacePanel || s.noActivate {
		return false
	}
	kind := ffi.GetUint(event, sel("type"))
	if kind != evKeyDown {
		return false
	}
	mods := ffi.GetUint(event, sel("modifierFlags"))
	state := panelMenuKeyState{
		isPanel:    s.kind == driver.SurfacePanel,
		noActivate: s.noActivate,
		closed:     s.closed,
		eventType:  kind,
		modifiers:  mods,
		isRepeat:   ffi.GetBool(event, sel("isARepeat")),
		composing:  s.composing(),
		appOwnsBar: macAppOwnsMenuBar(),
	}
	if !shouldFallbackPanelMenuKey(state) {
		return false
	}
	item := findPanelMenuItem(ffi.GetID(nsApp(), sel("mainMenu")), eventKeyEquivalent(event), mods)
	if item == 0 {
		return false
	}
	return s.dispatchPanelMenuItem(item, event)
}

func eventKeyEquivalent(event objc.ID) string {
	if s := apple.GoString(ffi.GetID(event, sel("charactersIgnoringModifiers"))); s != "" {
		return s
	}
	return apple.GoString(ffi.GetIDOfUint(event, sel("charactersByApplyingModifiers:"), uint(0)))
}

// findPanelMenuItem searches menu and its visible enabled submenus for the first
// item matching key and flags.
func findPanelMenuItem(menu objc.ID, key string, flags uint) objc.ID {
	if menu == 0 || key == "" {
		return 0
	}
	autoEnable := ffi.GetBool(menu, sel("autoenablesItems"))
	for i := range ffi.GetInt(menu, sel("numberOfItems")) {
		it := ffi.GetIDOfInt(menu, selItemAtIndex, i)
		if it == 0 || ffi.GetBool(it, sel("isSeparatorItem")) || ffi.GetBool(it, sel("isHidden")) {
			continue
		}
		if sub := ffi.GetID(it, sel("submenu")); sub != 0 {
			if ffi.GetSel(it, sel("action")) == selMenuDisabled || (!autoEnable && !ffi.GetBool(it, sel("isEnabled"))) {
				continue
			}
			if found := findPanelMenuItem(sub, key, flags); found != 0 {
				return found
			}
			continue
		}
		if matchMenuItemKey(apple.GoString(ffi.GetID(it, sel("keyEquivalent"))), ffi.GetUint(it, sel("keyEquivalentModifierMask")), key, flags) {
			return it
		}
	}
	return 0
}

func (s *surface) dispatchPanelMenuItem(item, event objc.ID) bool {
	action := ffi.GetSel(item, sel("action"))
	if action == 0 || action == selMenuDisabled {
		return false
	}
	if menu := ffi.GetID(item, sel("menu")); menu != 0 && !ffi.GetBool(menu, sel("autoenablesItems")) && !ffi.GetBool(item, sel("isEnabled")) {
		return false
	}
	prev := panelMenuKeyEvent
	panelMenuKeyEvent = event
	defer func() { panelMenuKeyEvent = prev }()
	target := resolveMenuItemTarget(s.window, item, action)
	if target == 0 || !validateMenuItemTarget(target, item) {
		return false
	}
	return ffi.GetBoolOfSelIDID(nsApp(), sel("sendAction:to:from:"), action, target, item)
}

func resolveMenuItemTarget(window, item objc.ID, action objc.SEL) objc.ID {
	app := nsApp()
	if explicit := ffi.GetID(item, sel("target")); explicit != 0 {
		if ffi.GetBoolOfSel(explicit, sel("respondsToSelector:"), action) {
			return explicit
		}
		return 0
	}
	if t := ffi.GetIDOfSelIDID(app, sel("targetForAction:to:from:"), action, objc.ID(0), item); t != 0 {
		return t
	}
	if window != 0 {
		for r := ffi.GetID(window, sel("firstResponder")); r != 0; r = ffi.GetID(r, sel("nextResponder")) {
			if ffi.GetBoolOfSel(r, sel("respondsToSelector:"), action) {
				return r
			}
		}
		if ffi.GetBoolOfSel(window, sel("respondsToSelector:"), action) {
			return window
		}
		if d := ffi.GetID(window, sel("delegate")); d != 0 && ffi.GetBoolOfSel(d, sel("respondsToSelector:"), action) {
			return d
		}
	}
	if ffi.GetBoolOfSel(app, sel("respondsToSelector:"), action) {
		return app
	}
	if d := ffi.GetID(app, sel("delegate")); d != 0 && ffi.GetBoolOfSel(d, sel("respondsToSelector:"), action) {
		return d
	}
	return 0
}

func validateMenuItemTarget(target, item objc.ID) bool {
	if target == 0 || item == 0 {
		return false
	}
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("validateMenuItem:")) {
		return ffi.GetBoolOfID(target, sel("validateMenuItem:"), item)
	}
	if ffi.GetBoolOfSel(target, sel("respondsToSelector:"), sel("validateUserInterfaceItem:")) {
		return ffi.GetBoolOfID(target, sel("validateUserInterfaceItem:"), item)
	}
	return true
}
