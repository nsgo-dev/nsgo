//go:build ios

package ios

import (
	"maps"
	"math"
	"slices"
	"strings"
	"structs"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Screens, sheets and the status bar, after NSH's navigation.rs. The
// stack stays the core's: a screen with a system header gets a
// UINavigationBar of its own over its top, attached to the status bar
// above it, holding a back item for the screen below, so UIKit draws the
// back button and its title. The bar's back button and a swipe from the
// leading edge report EventBack with the screen's ID, and the screens
// slide as UIKit's push and pop do, the bar with its screen. Sheets are
// presented view controllers holding the modal's view; they report their
// size, and their swipes as close requests.

// navBar is a screen's system header.
type navBar struct {
	bar, item, back objc.ID // UINavigationBar and its items
	config          driver.ScreenConfig
	edge            objc.ID // the swipe back's UIScreenEdgePanGestureRecognizer
	slide           *slide  // the swipe back's, while it lasts
	itemsSet        bool
	// backShown and backTitle are the back item the bar has, its screen's
	// own or a split's way back to a column (setSplitItems).
	backShown bool
	backTitle string
	// left is the item of the header's Left view, button the split's
	// sidebar button the bar has beside it, and leftSet that the bar has
	// them.
	left, button    objc.ID
	leftSet         bool
	styled          bool
	styledCollapsed bool
	// refit: the bar's items or title view may have changed its height, so
	// layoutBar measures it again even at the same width.
	refit bool
	// collapsed: the large title went into the bar as the content
	// scrolled under it.
	collapsed bool
	// fit is the bar's height as UIKit sizes it, reported the one last told to the engine; titleWidth is the room between the bar's ends last reported for TitleView, barWidth the width the bar last laid out at, and titleWrap the NsgoTitleView currently attached to item.
	fit, reported, titleWidth driver.Points
	barWidth                  float64
	titleWrap                 objc.ID
	// reportedInsets is the last EventScreenInsets sent for this screen.
	reportedInsets driver.Edges
	insetsSet      bool
	// system is the UIKit bar button of the header's RightSystemItem,
	// systemKind, made once per kind: a new one at every change would
	// flash.
	system     objc.ID
	systemKind driver.HeaderSystemItem
	// symbols are the UIKit bar buttons of RightSymbols, shownSymbols, made
	// again only as they change.
	symbols      objc.ID
	shownSymbols string
	// search is the screen's UISearchController when ScreenConfig.Search is set.
	searchController objc.ID
	searchBar        objc.ID
	searchHeight     driver.Points
	searchCollapsed  bool
	searchEditing    bool
	searchSyncing    bool
	searchScopes     []string
}

// sheet is a modal presented as a UIKit sheet.
type sheet struct {
	controller objc.ID
	gone       bool // the user swiped it away
	size       driver.Size
	insets     driver.Edges
}

// affineTransform is CGAffineTransform.
type affineTransform struct {
	_                structs.HostLayout
	A, B, C, D, X, Y float64
}

var identity = affineTransform{A: 1, D: 1}

// titleWrapState connects an NsgoTitleView wrapper to its header view and screen.
type titleWrapState struct {
	view   *view
	screen *view
	fills  bool
	size   driver.Size
}

var (
	classNavDelegate, classSearchDelegate, classSheet, classTitleView objc.Class
	navDelegate, searchDelegate                                       objc.ID // one delegate for every bar / search bar
	defaultBarAppearance                                              objc.ID // shared default UINavigationBarAppearance
	bars                                                              = map[objc.ID]*view{}
	searchBars                                                        = map[objc.ID]*view{}
	sheets                                                            = map[objc.ID]*view{}
	titleWraps                                                        = map[objc.ID]*titleWrapState{}
	selEdgeSwipe                                                      = sel("nsgoEdgeSwipe:")
	selKeepRate                                                       = sel("nsgoKeepRate:")
	selHeaderItem                                                     = sel("nsgoHeaderItem:")
)

// UIInterfaceOrientationMask of each core orientation.
var orientationMasks = map[driver.Orientation]uint{
	driver.OrientationPortrait: 1 << 1, driver.OrientationPortraitUpsideDown: 1 << 2,
	driver.OrientationLandscapeLeft: 1 << 4, driver.OrientationLandscapeRight: 1 << 3,
}

func registerNav() {
	classNavDelegate = register("NsgoNavDelegate", apple.Class("NSObject"),
		[]*objc.Protocol{ffi.GetProtocol("UINavigationBarDelegate")}, []objc.MethodDef{
			// The bar's background reaches up under the status bar where
			// the screen does.
			{Cmd: sel("positionForBar:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID) int {
				const top, topAttached = 2, 3
				if v := bars[bar]; v != nil && v.surface.barTop(v) > 0 {
					return topAttached
				}
				return top
			}},
			{Cmd: sel("navigationBar:shouldPopItem:"), Fn: func(_ objc.ID, _ objc.SEL, bar, _ objc.ID) bool {
				if v := bars[bar]; v != nil && v.surface.splitGoBack(v) {
					// A split's column goes back to the column before.
					return false
				}
				if v := bars[bar]; v != nil {
					v.surface.engine.Dispatch(driver.Event{Kind: driver.EventBack, ID: v.id})
				}
				// The core pops the screen, and the bar goes with it.
				return false
			}},
		})
	navDelegate = ffi.GetID(objc.ID(classNavDelegate), selNew)
	classSearchDelegate = register("NsgoSearchDelegate", apple.Class("NSObject"),
		[]*objc.Protocol{ffi.GetProtocol("UISearchBarDelegate")}, []objc.MethodDef{
			{Cmd: sel("searchBar:textDidChange:"), Fn: func(_ objc.ID, _ objc.SEL, bar, text objc.ID) {
				v := searchBars[bar]
				if v == nil || v.bar == nil || v.bar.searchSyncing {
					return
				}
				v.surface.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    v.id,
					Index: driver.ScreenSearchChange,
					Text:  apple.GoString(text),
				})
			}},
			{Cmd: sel("searchBarSearchButtonClicked:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID) {
				v := searchBars[bar]
				if v == nil || v.bar == nil {
					return
				}
				q := apple.GoString(ffi.GetID(bar, sel("text")))
				ffi.Send(bar, sel("resignFirstResponder"))
				v.surface.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    v.id,
					Index: driver.ScreenSearchSubmit,
					Text:  q,
				})
			}},
			{Cmd: sel("searchBarCancelButtonClicked:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID) {
				v := searchBars[bar]
				if v == nil || v.bar == nil {
					return
				}
				b := v.bar
				b.searchSyncing = true
				ffi.SendID(bar, sel("setText:"), apple.NSString(""))
				b.searchSyncing = false
				b.searchEditing = false
				ffi.SendBoolBool(bar, sel("setShowsCancelButton:animated:"), false, true)
				ffi.Send(bar, sel("resignFirstResponder"))
				v.surface.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    v.id,
					Index: driver.ScreenSearchCancel,
				})
			}},
			{Cmd: sel("searchBar:selectedScopeButtonIndexDidChange:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID, idx int) {
				v := searchBars[bar]
				if v == nil || v.bar == nil || v.bar.searchSyncing {
					return
				}
				v.surface.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    v.id,
					Index: driver.ScreenSearchScope,
					Count: uint32(idx),
				})
			}},
			{Cmd: sel("searchBarTextDidBeginEditing:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID) {
				v := searchBars[bar]
				if v == nil || v.bar == nil {
					return
				}
				b := v.bar
				b.searchEditing = true
				ffi.SendBoolBool(bar, sel("setShowsCancelButton:animated:"), true, true)
				if b.searchCollapsed {
					b.searchCollapsed = false
					v.surface.layoutBar(v)
				}
			}},
			{Cmd: sel("searchBarTextDidEndEditing:"), Fn: func(_ objc.ID, _ objc.SEL, bar objc.ID) {
				v := searchBars[bar]
				if v == nil || v.bar == nil {
					return
				}
				v.bar.searchEditing = false
				if apple.GoString(ffi.GetID(bar, sel("text"))) == "" {
					ffi.SendBoolBool(bar, sel("setShowsCancelButton:animated:"), false, true)
				}
			}},
		})
	searchDelegate = ffi.GetID(objc.ID(classSearchDelegate), selNew)
	classTitleView = register("NsgoTitleView", apple.Class("UIView"), nil, []objc.MethodDef{
		{Cmd: sel("intrinsicContentSize"), Fn: func(self objc.ID, _ objc.SEL) apple.CGSize {
			tw := titleWraps[self]
			if tw == nil || tw.view == nil {
				return apple.CGSize{}
			}
			var barWidth float64
			if tw.screen != nil && tw.screen.bar != nil {
				barWidth = tw.screen.bar.barWidth
			}
			w, h := titleWrapIntrinsicSize(tw.view.frame.Size, barWidth, tw.fills)
			return apple.CGSize{Width: w, Height: h}
		}},
		{Cmd: sel("sizeThatFits:"), Fn: func(self objc.ID, _ objc.SEL, size apple.CGSize) apple.CGSize {
			tw := titleWraps[self]
			if tw == nil || tw.view == nil {
				return apple.CGSize{}
			}
			var barWidth float64
			if tw.screen != nil && tw.screen.bar != nil {
				barWidth = tw.screen.bar.barWidth
			}
			w, h := titleWrapFitSize(tw.view.frame.Size, size.Width, barWidth, tw.fills)
			return apple.CGSize{Width: w, Height: h}
		}},
		{Cmd: sel("layoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			tw := titleWraps[self]
			if tw == nil || tw.view == nil || tw.screen == nil || tw.screen.bar == nil {
				return
			}
			bw := ffi.GetRect(self, selBounds).Size.Width
			if w, ok := reportedTitleWidth(bw, tw.view.frame.Size.Width, tw.screen.surface.env.PixelRatio, tw.fills); ok {
				tw.screen.surface.reportTitleWidth(tw.screen, w)
			}
		}},
	})
	classSheet = register("NsgoSheetController", apple.Class("UIViewController"),
		[]*objc.Protocol{ffi.GetProtocol("UIAdaptivePresentationControllerDelegate")}, append(keyCommandMethods(), []objc.MethodDef{
			{Cmd: sel("viewDidLayoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
				apple.Super(self, cmd)
				if v := sheets[self]; v != nil {
					v.surface.sheetLaidOut(v)
				}
			}},
			{Cmd: sel("supportedInterfaceOrientations"), Fn: func(self objc.ID, cmd objc.SEL) uint {
				if v := sheets[self]; v != nil {
					if m := v.surface.orientations(); m != 0 {
						return m
					}
				}
				return apple.SuperGetUint(self, cmd)
			}},
			{Cmd: sel("preferredScreenEdgesDeferringSystemGestures"), Fn: func(self objc.ID, _ objc.SEL) uint {
				if v := sheets[self]; v != nil {
					return uint(v.surface.gestureEdges)
				}
				return 0
			}},
			{Cmd: sel("preferredStatusBarStyle"), Fn: func(self objc.ID, _ objc.SEL) int {
				if v := sheets[self]; v != nil {
					return v.surface.statusBar
				}
				return 0
			}},
			{Cmd: sel("prefersStatusBarHidden"), Fn: func(self objc.ID, _ objc.SEL) bool {
				v := sheets[self]
				return v != nil && v.surface.hideBar
			}},
			{Cmd: sel("prefersHomeIndicatorAutoHidden"), Fn: func(self objc.ID, _ objc.SEL) bool {
				v := sheets[self]
				return v != nil && v.surface.hideHome
			}},
			{Cmd: sel("preferredStatusBarUpdateAnimation"), Fn: func(self objc.ID, _ objc.SEL) int {
				if v := sheets[self]; v != nil {
					return v.surface.barAnimation()
				}
				return 0
			}},
			{Cmd: sel("presentationControllerDidDismiss:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if v := sheets[self]; v != nil && v.sheet != nil {
					v.sheet.gone = true
					v.modalDismissed = true
					s := v.surface
					s.engine.Dispatch(driver.Event{Kind: driver.EventRequestClose, ID: v.id, Text: "swipe", Finished: true})
					s.engine.Dispatch(driver.Event{Kind: driver.EventModalDismissed, ID: v.id})
					s.updateOrientations()
				}
			}},
			{Cmd: sel("presentationControllerDidAttemptToDismiss:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if v := sheets[self]; v != nil {
					v.surface.engine.Dispatch(driver.Event{Kind: driver.EventRequestClose, ID: v.id, Text: "swipe"})
				}
			}},
		}...))
}

// navMethods are the views' methods for a screen's swipe back and safe area.
func navMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: selEdgeSwipe, Fn: edgeSwiped},
		// A slide's display link only keeps the screen's rate up.
		{Cmd: selKeepRate, Fn: func(objc.ID, objc.SEL, objc.ID) {}},
		{Cmd: selHeaderItem, Fn: headerItemPressed},
		{Cmd: sel("safeAreaInsetsDidChange"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if v := views[self]; v != nil {
				if v.bar != nil {
					v.surface.reportScreenInsets(v)
				}
				if self == v.surface.native {
					v.surface.layoutChanged()
				}
			}
		}},
	}
}

// headerHeights measures a navigation bar on this device, as NSH does: its height, and with a large title the 52-point row large titles add. An Apple TV's bar is measured at the screen's width, and as tvOS draws no large titles, a large title's header is as tall as the bar.
func headerHeights() [2]driver.Points {
	width := 390.0
	if onTV() {
		width = ffi.GetRect(ffi.GetID(objc.ID(apple.Class("UIScreen")), sel("mainScreen")), selBounds).Size.Width
	}
	bar := ffi.GetID(objc.ID(apple.Class("UINavigationBar")), selNew)
	h := ffi.GetSizeOfSize(bar, sel("sizeThatFits:"), apple.CGSize{Width: width}).Height
	ffi.Send(bar, selRelease)
	if h <= 0 {
		h = 44
	}
	if onTV() {
		return [2]driver.Points{driver.Points(h), driver.Points(h)}
	}
	return [2]driver.Points{driver.Points(h), driver.Points(h + 52)}
}

// newNavBar allocates and configures a fresh UINavigationBar and its items.
func (s *surface) newNavBar() *navBar {
	b := &navBar{}
	b.bar = ffi.GetID(objc.ID(apple.Class("UINavigationBar")), selNew)
	ffi.SendID(b.bar, selSetDeleg, navDelegate)
	s.directTree(b.bar)
	const flexibleWidth = 2
	ffi.SendUintptr(b.bar, sel("setAutoresizingMask:"), flexibleWidth)
	if ffi.GetBoolOfUintptr(b.bar, sel("respondsToSelector:"), uintptr(sel("setPreferredBehavioralStyle:"))) {
		const pad = 2
		ffi.SendUintptr(b.bar, sel("setPreferredBehavioralStyle:"), pad)
	}
	// Outside a navigation controller the bar has no margins of its own.
	sendEdgeInsets(b.bar, sel("setLayoutMargins:"), edgeInsets{Left: 16, Right: 16})
	b.item = ffi.GetID(objc.ID(apple.Class("UINavigationItem")), selNew)
	b.back = ffi.GetID(objc.ID(apple.Class("UINavigationItem")), selNew)
	return b
}

// warmNavBar creates one clean spare UINavigationBar and runs an initial hidden
// layout pass inside the surface's window so UIKit instantiates the bar's
// internal content subviews and backdrop off the push frame.
func (s *surface) warmNavBar() {
	if s.closed || s.spareBar != nil || s.native == 0 || s.uiWindow() == 0 || onTV() {
		return
	}
	b := s.newNavBar()
	ffi.SendID(b.item, sel("setTitle:"), apple.NSString(" "))
	ffi.SendID(b.back, sel("setTitle:"), apple.NSString(" "))
	ffi.SendBool(b.item, sel("setLeftItemsSupplementBackButton:"), true)
	s.showLargeTitle(b)
	array := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	ffi.SendID(array, sel("addObject:"), b.back)
	ffi.SendID(array, sel("addObject:"), b.item)
	ffi.SendIDBool(b.bar, sel("setItems:animated:"), array, false)
	ffi.Send(array, selRelease)
	s.styleBar(b, &driver.ScreenConfig{})
	w := ffi.GetRect(s.native, selBounds).Size.Width
	if w <= 0 {
		w = 390
	}
	h := float64(s.headers[0])
	if h <= 0 {
		h = 44
	}
	ffi.SendRect(b.bar, selSetFrame, apple.Rect(0, 0, w, h))
	ffi.SendBool(b.bar, selSetHidden, true)
	ffi.SendID(s.native, selAddSubview, b.bar)
	ffi.Send(b.bar, sel("layoutIfNeeded"))
	ffi.Send(b.bar, selRemoveFromSuperview)
	ffi.SendBool(b.bar, selSetHidden, false)
	s.spareBar = b
}

const warmNavBarDelay = 50 * time.Millisecond

// scheduleWarmNavBar prepares one spare UINavigationBar after a short delay so
// warming runs after the current frame commits (off both the launch frame and
// the push frame). If a slide transition is active when the timer fires,
// warming is skipped and endSlide reschedules it once idle.
func (s *surface) scheduleWarmNavBar() {
	if s.spareBar != nil || s.warmBarTimer != nil || s.closed || onTV() {
		return
	}
	gen := s.warmBarGen
	s.warmBarTimer = time.AfterFunc(warmNavBarDelay, func() {
		apple.OnMain(func() {
			if s.closed || gen != s.warmBarGen {
				return
			}
			s.warmBarTimer = nil
			if len(s.slides) > 0 {
				return
			}
			s.warmNavBar()
		})
	})
}

// releaseSpareBar cancels any pending pre-warm and releases any pre-warmed
// spare navigation bar held by s.
func (s *surface) releaseSpareBar() {
	s.warmBarGen++
	if s.warmBarTimer != nil {
		s.warmBarTimer.Stop()
		s.warmBarTimer = nil
	}
	if b := s.spareBar; b != nil {
		s.spareBar = nil
		ffi.Send(b.bar, selRelease)
		ffi.Send(b.item, selRelease)
		ffi.Send(b.back, selRelease)
	}
}

// configureScreen applies screen v's header.
func (s *surface) configureScreen(v *view, c *driver.ScreenConfig) {
	b := v.bar
	if b == nil {
		if s.spareBar != nil {
			b = s.spareBar
			s.spareBar = nil
		} else {
			b = s.newNavBar()
		}
		ffi.SendID(v.native, selAddSubview, b.bar)
		bars[b.bar] = v
		v.bar = b
		s.scheduleWarmNavBar()
		// Core already lays out a new screen using s.headers[0]/[1]; only
		// dispatch EventScreenHeader if UIKit's measured bar height differs.
		if c.LargeTitle {
			b.reported = s.headers[1]
		} else {
			b.reported = s.headers[0]
		}
	}
	old := b.config
	b.config = *c
	ffi.SendBool(b.bar, selSetHidden, c.HeaderHidden)
	ffi.SendID(b.item, sel("setTitle:"), apple.NSString(c.Title))
	ffi.SendBool(b.item, sel("setHidesBackButton:"), c.BackHidden)
	ffi.SendBool(b.item, sel("setLeftItemsSupplementBackButton:"), true)
	if !c.LargeTitle {
		b.collapsed = false
	}
	s.showLargeTitle(b)
	b.left = s.barItem(c.Left)
	b.leftSet = false
	if c.RightSymbols != "" {
		ffi.SendID(b.item, sel("setRightBarButtonItems:"), s.symbolItems(v, c))
	} else {
		ffi.SendID(b.item, sel("setRightBarButtonItem:"), s.rightItem(v, c))
	}
	b.barWidth = ffi.GetRect(v.native, selBounds).Size.Width
	wrap := s.titleWrap(v, c.TitleView, c.TitleFills)
	if b.titleWrap != wrap {
		if oldTw := titleWraps[b.titleWrap]; oldTw != nil && oldTw.screen == v {
			oldTw.screen = nil
		}
		b.titleWrap = wrap
		b.titleWidth = 0
		ffi.SendID(b.item, sel("setTitleView:"), wrap)
	}
	if !b.itemsSet || old.CanGoBack != c.CanGoBack || (c.CanGoBack && old.BackTitle != c.BackTitle) {
		b.itemsSet = false
	}
	s.setSplitItems(v)
	// The items and title view set above may have made views UIKit gives
	// no direction to, as an embedded surface sets no appearance proxy.
	s.directTree(b.bar)
	if !b.styled || b.styledCollapsed != b.collapsed || barStyleChanged(old, *c) {
		s.styleBar(b, c)
	}
	s.configureSearch(v, c)
	b.refit = true
	s.layoutBar(v)
	ffi.SendID(v.native, sel("bringSubviewToFront:"), b.bar)
	if b.searchBar != 0 {
		ffi.SendID(v.native, sel("bringSubviewToFront:"), b.searchBar)
	}
	s.setSwipeBack(v)
}

// setSplitItems sets screen v's back item and leading items: its own, or
// in a split's column the way back to the column before and the sidebar
// button (split.go).
func (s *surface) setSplitItems(v *view) {
	b := v.bar
	c := &b.config
	back, title := c.CanGoBack, c.BackTitle
	if !back {
		if t, ok := s.splitBack(v); ok {
			back, title = true, t
		}
	}
	// UIKit draws a shown bar's back button from the item under the top one as it was set, and does not follow a later change of that item's title: the items are set again when the label changes, as when the screen below is renamed in another language.
	if !b.itemsSet || b.backShown != back || (back && b.backTitle != title) {
		b.itemsSet, b.backShown, b.backTitle = true, back, title
		ffi.SendID(b.back, sel("setTitle:"), apple.NSString(title))
		items := []objc.ID{b.item}
		if back {
			items = []objc.ID{b.back, b.item}
		}
		array := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
		for _, it := range items {
			ffi.SendID(array, sel("addObject:"), it)
		}
		ffi.SendIDBool(b.bar, sel("setItems:animated:"), array, false)
		ffi.Send(array, selRelease)
	}
	button := s.splitButton(v)
	if b.leftSet && b.button == button {
		return
	}
	b.leftSet, b.button = true, button
	array := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	for _, it := range []objc.ID{button, b.left} {
		if it != 0 {
			ffi.SendID(array, sel("addObject:"), it)
		}
	}
	ffi.SendID(b.item, sel("setLeftBarButtonItems:"), array)
	ffi.Send(array, selRelease)
}

// configureSearch attaches, updates, or tears down screen v's UISearchController
// and its UISearchBar beneath the screen's navigation bar.
func (s *surface) configureSearch(v *view, c *driver.ScreenConfig) {
	b := v.bar
	if onTV() || c.Search == nil {
		s.clearSearch(v)
		return
	}
	sc := c.Search
	if b.searchController == 0 {
		ctrl := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UISearchController")), selAlloc), sel("initWithSearchResultsController:"), objc.ID(0))
		ffi.SendBool(ctrl, sel("setObscuresBackgroundDuringPresentation:"), false)
		ffi.SendBool(ctrl, sel("setHidesNavigationBarDuringPresentation:"), false)
		bar := ffi.GetID(ctrl, sel("searchBar"))
		ffi.SendID(bar, sel("setDelegate:"), searchDelegate)
		const minimalStyle = 2
		ffi.SendInt(bar, sel("setSearchBarStyle:"), minimalStyle)
		if ffi.GetBoolOfUintptr(b.item, sel("respondsToSelector:"), uintptr(sel("setSearchController:"))) {
			ffi.SendID(b.item, sel("setSearchController:"), ctrl)
		}
		if ffi.GetID(bar, selSuperview) == 0 {
			ffi.SendID(v.native, selAddSubview, bar)
		}
		s.directTree(bar)
		searchBars[bar] = v
		b.searchController = ctrl
		b.searchBar = bar
	}
	if ffi.GetBoolOfUintptr(b.item, sel("respondsToSelector:"), uintptr(sel("setHidesSearchBarWhenScrolling:"))) {
		ffi.SendBool(b.item, sel("setHidesSearchBarWhenScrolling:"), sc.HideWhenScrolling)
	}
	if !sc.HideWhenScrolling {
		b.searchCollapsed = false
	}
	bar := b.searchBar
	ffi.SendID(bar, sel("setPlaceholder:"), apple.NSString(sc.Placeholder))
	ffi.SendID(bar, sel("setAccessibilityIdentifier:"), apple.NSString(sc.TestID))
	tint := objc.ID(0)
	if c.TintColor != 0 {
		tint = uiColor(c.TintColor)
	}
	ffi.SendID(bar, sel("setTintColor:"), tint)
	if apple.GoString(ffi.GetID(bar, sel("text"))) != sc.Text {
		b.searchSyncing = true
		ffi.SendID(bar, sel("setText:"), apple.NSString(sc.Text))
		b.searchSyncing = false
	}
	if !slices.Equal(b.searchScopes, sc.Scopes) {
		b.searchScopes = slices.Clone(sc.Scopes)
		if len(sc.Scopes) == 0 {
			ffi.SendBool(bar, sel("setShowsScopeBar:"), false)
			ffi.SendID(bar, sel("setScopeButtonTitles:"), objc.ID(0))
		} else {
			arr := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
			for _, title := range sc.Scopes {
				ffi.SendID(arr, sel("addObject:"), apple.NSString(title))
			}
			ffi.SendID(bar, sel("setScopeButtonTitles:"), arr)
			ffi.SendBool(bar, sel("setShowsScopeBar:"), true)
			ffi.Send(arr, selRelease)
		}
	}
	if idx := clampSearchScope(sc.SelectedScope, sc.Scopes); idx >= 0 {
		if ffi.GetInt(bar, sel("selectedScopeButtonIndex")) != idx {
			b.searchSyncing = true
			ffi.SendInt(bar, sel("setSelectedScopeButtonIndex:"), idx)
			b.searchSyncing = false
		}
	}
	ffi.SendBool(bar, selSetHidden, c.HeaderHidden || b.searchCollapsed)
}

// clearSearch detaches and releases screen v's UISearchController, if any.
func (s *surface) clearSearch(v *view) {
	b := v.bar
	if b == nil || b.searchController == 0 {
		return
	}
	if ffi.GetBoolOfUintptr(b.item, sel("respondsToSelector:"), uintptr(sel("setSearchController:"))) {
		ffi.SendID(b.item, sel("setSearchController:"), objc.ID(0))
	}
	if b.searchBar != 0 {
		delete(searchBars, b.searchBar)
		ffi.SendID(b.searchBar, sel("setDelegate:"), objc.ID(0))
		ffi.Send(b.searchBar, selRemoveFromSuperview)
		b.searchBar = 0
	}
	ffi.Send(b.searchController, selRelease)
	b.searchController = 0
	b.searchHeight = 0
	b.searchCollapsed = false
	b.searchEditing = false
	b.searchScopes = nil
}

func fontEqual(a, b driver.Font) bool {
	return a.Family == b.Family &&
		a.Language == b.Language &&
		a.Size == b.Size &&
		a.Weight == b.Weight &&
		a.Italic == b.Italic &&
		a.Variant == b.Variant &&
		maps.Equal(a.Axes, b.Axes) &&
		maps.Equal(a.Features, b.Features)
}

func fontIsZero(f driver.Font) bool {
	return f.Family == "" &&
		f.Language == "" &&
		f.Size == 0 &&
		f.Weight == 0 &&
		!f.Italic &&
		f.Variant == 0 &&
		len(f.Axes) == 0 &&
		len(f.Features) == 0
}

func barStyleChanged(a, b driver.ScreenConfig) bool {
	return a.TintColor != b.TintColor ||
		a.HeaderTransparent != b.HeaderTransparent ||
		a.LargeTitle != b.LargeTitle ||
		a.Background != b.Background ||
		a.TitleColor != b.TitleColor ||
		!fontEqual(a.TitleFont, b.TitleFont) ||
		!fontEqual(a.LargeTitleFont, b.LargeTitleFont)
}

// styleBar sets the bar's appearance from the header's colors, UIKit's
// own where they are unset, as NSH's header_appearance. A large title has
// no background until it collapses, as under a navigation controller.
func (s *surface) styleBar(b *navBar, c *driver.ScreenConfig) {
	b.styled = true
	b.styledCollapsed = b.collapsed
	tint := objc.ID(0)
	if c.TintColor != 0 {
		tint = uiColor(c.TintColor)
	}
	ffi.SendID(b.bar, sel("setTintColor:"), tint)
	if onTV() {
		// tvOS refuses UINavigationBarAppearance but takes the title's attributes on the bar. Without them the title is in the system appearance's color, which need not show on the app's own background; without a TitleColor it goes back to that default.
		attrs := headerTitleAttributes(c.TitleColor, c.TitleFont, false)
		ffi.SendID(b.bar, sel("setTitleTextAttributes:"), attrs)
		return
	}
	if !c.HeaderTransparent && !(c.LargeTitle && !b.collapsed) && c.Background == 0 && c.TitleColor == 0 && fontIsZero(c.TitleFont) && fontIsZero(c.LargeTitleFont) && c.TintColor == 0 {
		if defaultBarAppearance == 0 {
			const systemChromeMaterial = 10
			defaultBarAppearance = ffi.GetID(objc.ID(apple.Class("UINavigationBarAppearance")), selNew)
			ffi.Send(defaultBarAppearance, sel("configureWithDefaultBackground"))
			ffi.SendID(defaultBarAppearance, sel("setBackgroundEffect:"), ffi.GetIDOfInt(objc.ID(apple.Class("UIBlurEffect")), sel("effectWithStyle:"), systemChromeMaterial))
		}
		ffi.SendID(b.bar, sel("setStandardAppearance:"), defaultBarAppearance)
		ffi.SendID(b.bar, sel("setScrollEdgeAppearance:"), defaultBarAppearance)
		ffi.SendID(b.bar, sel("setCompactAppearance:"), defaultBarAppearance)
		return
	}
	a := ffi.GetID(objc.ID(apple.Class("UINavigationBarAppearance")), selNew)
	switch {
	case c.HeaderTransparent, c.LargeTitle && !b.collapsed:
		ffi.Send(a, sel("configureWithTransparentBackground"))
	case c.Background != 0:
		ffi.Send(a, sel("configureWithOpaqueBackground"))
		ffi.SendID(a, sel("setBackgroundColor:"), uiColor(c.Background))
	default:
		// From iOS 26 the default background has no blur of its own.
		const systemChromeMaterial = 10
		ffi.Send(a, sel("configureWithDefaultBackground"))
		ffi.SendID(a, sel("setBackgroundEffect:"), ffi.GetIDOfInt(objc.ID(apple.Class("UIBlurEffect")), sel("effectWithStyle:"), systemChromeMaterial))
	}
	if attrs := headerTitleAttributes(c.TitleColor, c.TitleFont, false); attrs != 0 {
		ffi.SendID(a, sel("setTitleTextAttributes:"), attrs)
	}
	if attrs := headerTitleAttributes(c.TitleColor, c.LargeTitleFont, true); attrs != 0 {
		ffi.SendID(a, sel("setLargeTitleTextAttributes:"), attrs)
	}
	if c.TintColor != 0 {
		// The back button's title takes the tint only through the
		// appearance's button styles.
		key := apple.Global(uikitPath, "NSForegroundColorAttributeName")
		attrs := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), tint, key)
		for _, part := range []string{"buttonAppearance", "backButtonAppearance"} {
			ffi.SendID(ffi.GetID(ffi.GetID(a, sel(part)), sel("normal")), sel("setTitleTextAttributes:"), attrs)
		}
	}
	ffi.SendID(b.bar, sel("setStandardAppearance:"), a)
	ffi.SendID(b.bar, sel("setScrollEdgeAppearance:"), a)
	ffi.SendID(b.bar, sel("setCompactAppearance:"), a)
	ffi.Send(a, selRelease)
}

// showLargeTitle sets whether bar b shows its large title.
func (s *surface) showLargeTitle(b *navBar) {
	const always, never = 1, 2
	large := b.config.LargeTitle && !b.collapsed
	mode := never
	if large {
		mode = always
	}
	ffi.SendInt(b.item, sel("setLargeTitleDisplayMode:"), mode)
	ffi.SendBool(b.bar, sel("setPrefersLargeTitles:"), large)
}

// layoutBar places screen v's bar at the bottom of its header area: the
// part above it is the status bar, which the bar's background reaches
// under. It tells the engine the bar's height as UIKit sizes it, with
// its items and title view.
func (s *surface) layoutBar(v *view) {
	b := v.bar
	w := ffi.GetRect(v.native, selBounds).Size.Width
	widthChanged := w != b.barWidth
	if widthChanged {
		b.barWidth = w
		if tw := titleWraps[b.titleWrap]; tw != nil {
			if tw.fills {
				ffi.Send(b.titleWrap, sel("invalidateIntrinsicContentSize"))
			} else {
				b.titleWidth = 0
			}
		}
	}
	if !b.config.LargeTitle && (b.fit == 0 || widthChanged || b.refit) {
		b.refit = false
		if fit := ffi.GetSizeOfSize(b.bar, sel("sizeThatFits:"), apple.CGSize{Width: w}); fit.Height > 0 {
			b.fit = driver.Points(fit.Height)
		}
	}
	top := s.barTop(v)
	navH := s.barHeight(v)
	ffi.SendRect(b.bar, selSetFrame, apple.Rect(0, float64(top), w, float64(navH)))
	if b.searchBar != 0 {
		if fit := ffi.GetSizeOfSize(b.searchBar, sel("sizeThatFits:"), apple.CGSize{Width: w}); fit.Height > 0 {
			b.searchHeight = driver.Points(fit.Height)
		} else if b.searchHeight == 0 {
			b.searchHeight = defaultSearchBarHeight
		}
		hidden := b.config.HeaderHidden || b.searchCollapsed
		ffi.SendBool(b.searchBar, selSetHidden, hidden)
		h := float64(b.searchHeight)
		if b.searchCollapsed {
			h = 0
		}
		ffi.SendRect(b.searchBar, selSetFrame, apple.Rect(0, float64(top+navH), w, h))
	}
	if bar := s.expandedBar(v); !b.config.HeaderHidden && bar != b.reported {
		b.reported = bar
		s.engine.Dispatch(driver.Event{Kind: driver.EventScreenHeader, ID: v.id, Value: float32(bar)})
	}
	s.reportScreenInsets(v)
}

// reportScreenInsets reports EventScreenInsets for screen v from UIKit's safeAreaInsets and the measured header bar when they change.
func (s *surface) reportScreenInsets(v *view) {
	b := v.bar
	if b == nil || v.viewStyle().Hidden || ffi.GetID(v.native, sel("window")) == 0 {
		return
	}
	bounds := ffi.GetRect(v.native, selBounds)
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		return
	}
	in := getEdgeInsets(v.native, sel("safeAreaInsets"))
	got := driver.Edges{
		Top:    driver.Points(in.Top),
		Right:  driver.Points(in.Right),
		Bottom: driver.Points(in.Bottom),
		Left:   driver.Points(in.Left),
	}
	if !b.config.HeaderHidden {
		if b.config.HeaderTransparent {
			got.Top += s.expandedBar(v)
		} else {
			got.Top = 0
		}
	}
	if b.insetsSet && got == b.reportedInsets {
		return
	}
	b.insetsSet = true
	b.reportedInsets = got
	s.engine.Dispatch(driver.Event{Kind: driver.EventScreenInsets, ID: v.id, Insets: got})
}

// reportTitleWidth tells the engine the width UIKit left for screen v's TitleView between its bar's leading and trailing items.
func (s *surface) reportTitleWidth(v *view, width driver.Points) {
	b := v.bar
	if b == nil || b.config.HeaderHidden || width <= 0 || width == b.titleWidth {
		return
	}
	b.titleWidth = width
	s.engine.Dispatch(driver.Event{
		Kind:  driver.EventScreenHeader,
		ID:    v.id,
		Value: float32(s.expandedBar(v)),
		Size:  driver.Size{Width: width},
	})
}

// expandedBar is screen v's bar's height with its large title and search bar shown.
func (s *surface) expandedBar(v *view) driver.Points {
	var h driver.Points
	switch {
	case v.bar.config.LargeTitle:
		h = s.headers[1]
	case v.bar.fit > 0:
		h = v.bar.fit
	default:
		h = s.headers[0]
	}
	if v.bar.searchBar != 0 {
		h += searchExpandedHeight(true, v.bar.config.HeaderHidden, v.bar.searchHeight)
	}
	return h
}

// barHeight is screen v's navigation bar's own height now (excluding the
// search bar placed beneath it), barTop how much of the status bar is above it.
func (s *surface) barHeight(v *view) driver.Points {
	if v.bar.collapsed {
		return s.headers[0]
	}
	switch {
	case v.bar.config.LargeTitle:
		return s.headers[1]
	case v.bar.fit > 0:
		return v.bar.fit
	}
	return s.headers[0]
}

func (s *surface) barTop(v *view) driver.Points {
	return max(v.bar.config.HeaderHeight-s.expandedBar(v), 0)
}

// followLargeTitle collapses the large title of the screen around scroll
// view sv into its bar once the content scrolled half the title's row
// under the header, and brings it back nearer the top, as UIKit's
// navigation controller does.
func (s *surface) followLargeTitle(sv *view, offset driver.Points) {
	if sv.sc == nil || sv.sc.config.HeaderInset <= 0 {
		return
	}
	var screen *view
	for n := ffi.GetID(sv.native, selSuperview); n != 0; n = ffi.GetID(n, selSuperview) {
		if v := views[n]; v != nil && v.bar != nil {
			screen = v
			break
		}
	}
	// An Apple TV has no large titles or header search bars to collapse.
	if screen == nil || onTV() {
		return
	}
	b := screen.bar
	hasLarge := b.config.LargeTitle
	hasHideSearch := b.searchBar != 0 && b.config.Search != nil && b.config.Search.HideWhenScrolling
	if !hasLarge && !hasHideSearch {
		return
	}
	scrolled := offset + sv.sc.config.Behavior.ContentInset.Top
	collapsed := b.collapsed
	if hasLarge {
		collapsed = scrolled > (s.headers[1]-s.headers[0])/2
	}
	searchCollapsed := b.searchCollapsed
	if hasHideSearch {
		text := apple.GoString(ffi.GetID(b.searchBar, sel("text")))
		searchCollapsed = searchBarCollapsed(true, b.searchEditing, text, scrolled, b.searchHeight)
	}
	if collapsed == b.collapsed && searchCollapsed == b.searchCollapsed {
		return
	}
	b.collapsed = collapsed
	b.searchCollapsed = searchCollapsed
	animations := objcblock.New(func(objc.Block) {
		if hasLarge {
			s.showLargeTitle(b)
			s.styleBar(b, &b.config)
		}
		s.layoutBar(screen)
		ffi.Send(b.bar, sel("layoutIfNeeded"))
	})
	ffi.SendFloatBlock(objc.ID(apple.Class("UIView")), sel("animateWithDuration:animations:"), 0.25, animations)
	ffi.BlockRelease(animations)
}

// rightItem returns the bar button at the end of screen v's header:
// UIKit's own for c's RightSystemItem, else c's Right view.
func (s *surface) rightItem(v *view, c *driver.ScreenConfig) objc.ID {
	b := v.bar
	code, ok := systemItems[c.RightSystemItem]
	if !ok || c.Right == 0 {
		if b.system != 0 {
			ffi.Send(b.system, selRelease)
			b.system, b.systemKind = 0, 0
		}
		return s.barItem(c.Right)
	}
	if b.systemKind != c.RightSystemItem {
		if b.system != 0 {
			ffi.Send(b.system, selRelease)
		}
		// The screen's view is the target, which UIKit holds weakly; it
		// outlives the button.
		b.system = ffi.GetIDOfIntIDSel(ffi.GetID(objc.ID(apple.Class("UIBarButtonItem")), selAlloc), sel("initWithBarButtonSystemItem:target:action:"), code, v.native, selHeaderItem)
		b.systemKind = c.RightSystemItem
	}
	return b.system
}

// symbolItems returns UIKit's bar buttons of c's RightSymbols, the last in
// the header first as UIKit takes them, each on glass of its own: a zero-width
// space keeps the system from joining them.
func (s *surface) symbolItems(v *view, c *driver.ScreenConfig) objc.ID {
	b := v.bar
	if b.symbols != 0 && b.shownSymbols == c.RightSymbols {
		return b.symbols
	}
	if b.symbols != 0 {
		ffi.Send(b.symbols, selRelease)
	}
	class := objc.ID(apple.Class("UIBarButtonItem"))
	array := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	lines := strings.Split(c.RightSymbols, "\n")
	for i, line := range slices.Backward(lines) {
		name, label, _ := strings.Cut(line, "\t")
		image := ffi.GetIDOfID(objc.ID(apple.Class("UIImage")), sel("systemImageNamed:"), apple.NSString(name))
		const plain = 0
		item := ffi.GetIDOfIDIntIDSel(ffi.GetID(class, selAlloc), sel("initWithImage:style:target:action:"), image, plain, v.native, selHeaderItem)
		ffi.SendInt(item, sel("setTag:"), i)
		ffi.SendID(item, sel("setAccessibilityLabel:"), apple.NSString(label))
		ffi.SendID(array, sel("addObject:"), item)
		ffi.Send(item, selRelease)
		if i > 0 {
			ffi.SendID(array, sel("addObject:"), ffi.GetIDOfFloat(class, sel("fixedSpaceItemOfWidth:"), 0.0))
		}
	}
	b.symbols, b.shownSymbols = array, c.RightSymbols
	return array
}

// systemItems are UIKit's UIBarButtonSystemItem of each header item.
var systemItems = map[driver.HeaderSystemItem]int{
	driver.HeaderItemDone: 0, driver.HeaderItemCancel: 1, driver.HeaderItemEdit: 2, driver.HeaderItemSave: 3,
	driver.HeaderItemAdd: 4, driver.HeaderItemCompose: 7, driver.HeaderItemShare: 9, driver.HeaderItemSearch: 12,
	driver.HeaderItemTrash: 16, driver.HeaderItemClose: 24,
}

// headerItemPressed presses the view of the header's Right that takes
// presses that the system bar button stands for, by its tag.
func headerItemPressed(self objc.ID, _ objc.SEL, sender objc.ID) {
	v := views[self]
	if v == nil || v.bar == nil {
		return
	}
	s, id := v.surface, v.bar.config.Right
	if int(id) >= len(s.views) || s.views[id] == nil {
		return
	}
	skip := ffi.GetInt(sender, sel("tag"))
	if p := pressableAt(s.views[id].native, &skip); p != nil {
		p.report(driver.Event{Kind: driver.EventPress, Index: -1})
	}
}

// pressableAt returns the view under native, depth first, that takes presses
// after *skip others.
func pressableAt(native objc.ID, skip *int) *view {
	subs := ffi.GetID(native, sel("subviews"))
	for i, n := 0, ffi.GetInt(subs, sel("count")); i < n; i++ {
		sub := ffi.GetIDOfInt(subs, sel("objectAtIndex:"), i)
		if v := views[sub]; v != nil && v.native == sub && v.events.Has(driver.EventPress) {
			if *skip == 0 {
				return v
			}
			*skip--
			continue
		}
		if v := pressableAt(sub, skip); v != nil {
			return v
		}
	}
	return nil
}

// barItem returns a bar button item showing header view id, or nil.
func (s *surface) barItem(id driver.NodeID) objc.ID {
	wrap := s.headerWrap(id)
	if wrap == 0 {
		return 0
	}
	item := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UIBarButtonItem")), selAlloc), sel("initWithCustomView:"), wrap)
	ffi.Send(item, sel("autorelease"))
	return item
}

// headerWrap returns the view the bar holds for header view id: a plain
// view at its size, which UIKit may move while the core keeps the header
// view at its origin.
func (s *surface) headerWrap(id driver.NodeID) objc.ID {
	if int(id) >= len(s.views) || s.views[id] == nil {
		return 0
	}
	v := s.views[id]
	if v.headerWrap == 0 {
		v.headerWrap = ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
		ffi.SendID(v.headerWrap, selAddSubview, v.native)
	}
	s.sizeHeaderWrap(v)
	return v.headerWrap
}

// titleWrap returns the NsgoTitleView the navigation item holds for screen's TitleView id. Auto Layout sizes it from intrinsicContentSize: expanded across the room between the bar's ends when fills is set, or at its content's size otherwise.
func (s *surface) titleWrap(screen *view, id driver.NodeID, fills bool) objc.ID {
	if int(id) >= len(s.views) || s.views[id] == nil {
		return 0
	}
	v := s.views[id]
	var tw *titleWrapState
	if v.headerWrap == 0 {
		w := ffi.GetID(objc.ID(classTitleView), selNew)
		ffi.SendBool(w, sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
		ffi.SendID(w, selAddSubview, v.native)
		v.headerWrap = w
		tw = &titleWrapState{view: v, screen: screen, fills: fills, size: v.frame.Size}
		titleWraps[w] = tw
		s.applyTitleWrapPriorities(w, fills)
		ffi.Send(w, sel("invalidateIntrinsicContentSize"))
	} else {
		tw = titleWraps[v.headerWrap]
		if tw == nil {
			tw = &titleWrapState{view: v, screen: screen, fills: fills, size: v.frame.Size}
			titleWraps[v.headerWrap] = tw
		}
		changed := tw.fills != fills
		tw.screen = screen
		tw.fills = fills
		if changed {
			if screen.bar != nil {
				screen.bar.titleWidth = 0
			}
			s.applyTitleWrapPriorities(v.headerWrap, fills)
			ffi.Send(v.headerWrap, sel("invalidateIntrinsicContentSize"))
			if up := ffi.GetID(v.headerWrap, selSuperview); up != 0 {
				ffi.Send(up, selSetNeedsLayout)
			}
		}
		s.sizeHeaderWrap(v)
	}
	return v.headerWrap
}

func (s *surface) applyTitleWrapPriorities(w objc.ID, fills bool) {
	const horizontal, vertical = 0, 1
	hug, comp := titleWrapPriorities(fills)
	ffi.SendFloat32Int(w, sel("setContentHuggingPriority:forAxis:"), hug, horizontal)
	ffi.SendFloat32Int(w, sel("setContentCompressionResistancePriority:forAxis:"), comp, horizontal)
	ffi.SendFloat32Int(w, sel("setContentHuggingPriority:forAxis:"), float32(750), vertical)
	ffi.SendFloat32Int(w, sel("setContentCompressionResistancePriority:forAxis:"), float32(750), vertical)
}

func (s *surface) sizeHeaderWrap(v *view) {
	w := v.headerWrap
	size := v.frame.Size
	if tw := titleWraps[w]; tw != nil {
		if !titleWrapNeedsRelayout(tw.size, size, tw.fills) {
			return
		}
		tw.size = size
		ffi.Send(w, sel("invalidateIntrinsicContentSize"))
		if up := ffi.GetID(w, selSuperview); up != 0 {
			ffi.Send(up, selSetNeedsLayout)
		}
		return
	}
	f := ffi.GetRect(w, sel("frame"))
	ffi.SendRect(w, selSetFrame, apple.Rect(f.Origin.X, f.Origin.Y, float64(size.Width), float64(size.Height)))
	ffi.Send(w, sel("invalidateIntrinsicContentSize"))
	if up := ffi.GetID(w, selSuperview); up != 0 {
		ffi.Send(up, selSetNeedsLayout)
	}
}

// setSwipeBack adds or removes screen v's swipe back.
func (s *surface) setSwipeBack(v *view) {
	c := &v.bar.config
	want := c.CanGoBack && !c.NoPopOnSwipe && !c.NoPopOnBack
	b := v.bar
	switch {
	case want && b.edge == 0:
		b.edge = ffi.GetIDOfIDSel(ffi.GetID(objc.ID(apple.Class("UIScreenEdgePanGestureRecognizer")), selAlloc), sel("initWithTarget:action:"), v.native, selEdgeSwipe)
		ffi.SendID(v.native, sel("addGestureRecognizer:"), b.edge)
		ffi.Send(b.edge, selRelease)
	case !want && b.edge != 0:
		ffi.SendID(v.native, sel("removeGestureRecognizer:"), b.edge)
		b.edge = 0
	}
	if b.edge != 0 {
		const left, right = 2, 8
		edge := left
		if s.rtl {
			edge = right
		}
		ffi.SendInt(b.edge, sel("setEdges:"), edge)
	}
}

// screenBelow returns the screen under v in its stack.
func (s *surface) screenBelow(v *view) *view {
	up := ffi.GetID(v.native, selSuperview)
	if up == 0 {
		return nil
	}
	var below *view
	for _, sub := range apple.Subviews(up) {
		if sub == v.native {
			return below
		}
		if o := views[sub]; o != nil && o.bar != nil {
			below = o
		}
	}
	return nil
}

// A stack's screens slide as UINavigationController's do: a pushed
// screen comes in from the trailing edge over the one it covers, which
// moves 30% of the way the other way and dims; a pop is the reverse. The
// core only shows and hides screens, laying out none it hides, so the
// first item of a batch that changes a stack's screens notes the screen
// it shows, and once the batch is applied a new top screen slides in over
// that screen or that screen slides off it: one the batch hid shows until
// its slide ends, and one it deleted keeps its native views, as it last
// drew, until then. A snapshot of it cost a push 5–13 ms of the main
// thread in the simulator, waiting on the render server. A swipe back is
// a slide of the screens themselves, which the core lays out for it.

const (
	// slideSeconds is how long a push or a pop takes, on the keyboard's
	// curve, as UIKit's.
	slideSeconds = 0.35
	// parallax is how far, of the width, the screen below moves; dimmed
	// how dark it gets.
	parallax = 0.3
	dimmed   = 0.1
	// slideKey names a slide's animations.
	slideKey = "nsgoSlide"
)

// slide is a stack's top screen moving over the one below it. A nil
// screen is gone, the native of the screen the stack showed, which the
// batch deleted.
type slide struct {
	stack, top, below *view
	gone, dim         objc.ID // dim is a black view between them
	// swipe follows the finger; popped says it let the top screen go.
	swipe, popped bool
	ended         bool
	request       uint32
	// fade crossfades the top screen in or out instead of moving it
	// (ScreenFade).
	fade bool
	// link holds the screen at its full rate while the slide lasts.
	link objc.ID
}

// stackChange is a stack whose screens a batch changes: the screen it
// showed, whether that screen may slide (it is in place and no swipe
// moves it), its native kept once the batch deletes it (gone), and the
// screens under it.
type stackChange struct {
	stack, was *view
	slides     bool
	gone       objc.ID
	under      []*view
}

// stackOf returns the stack screen v is in, or nil.
func (s *surface) stackOf(v *view) *view { return views[ffi.GetID(v.native, selSuperview)] }

// touchStack notes that the batch changes the screens of stack, and the
// screen it shows before the batch hides or deletes it.
func (s *surface) touchStack(stack *view) {
	if stack == nil || slices.ContainsFunc(s.changes, func(c stackChange) bool { return c.stack == stack }) {
		return
	}
	c := stackChange{stack: stack, was: s.tops[stack]}
	sl := s.slides[stack]
	if was := c.was; was != nil && (sl == nil || !sl.swipe) && s.views[was.id] == was && ffi.GetID(was.native, selSuperview) == stack.children() {
		c.slides = true
		for _, sub := range apple.Subviews(stack.children()) {
			if sub == was.native {
				break
			}
			if o := views[sub]; o != nil && o.bar != nil {
				c.under = append(c.under, o)
			}
		}
	}
	s.changes = append(s.changes, c)
}

// topScreen returns the last screen of stack the core shows.
func (s *surface) topScreen(stack *view) *view {
	subs := apple.Subviews(stack.children())
	for _, sub := range slices.Backward(subs) {
		if v := views[sub]; v != nil && v.bar != nil && !v.viewStyle().Hidden {
			return v
		}
	}
	return nil
}

// slideStacks slides the screens of each stack whose top screen the batch
// changed.
func (s *surface) slideStacks() {
	for _, c := range s.changes {
		if s.views[c.stack.id] != c.stack {
			dropGone(c.gone)
			continue
		}
		now := s.topScreen(c.stack)
		if now == c.was {
			dropGone(c.gone)
			continue
		}
		if sl := s.slides[c.stack]; sl != nil {
			s.endSlide(sl)
		}
		s.tops[c.stack] = now
		if now == nil {
			delete(s.tops, c.stack)
			dropGone(c.gone)
			continue
		}
		if !s.slideScreens(c, now) {
			dropGone(c.gone)
		}
	}
	clear(s.changes)
	s.changes = s.changes[:0]
}

// coverScreens notes the stacks whose top screen items hide, before any
// is applied: the core lays a hidden screen out at no size, and the
// screen slides under the one pushed over it as it last drew.
func (s *surface) coverScreens(items []driver.MountItem) {
	for i := range items {
		it := &items[i]
		if it.Kind != driver.ItemViewStyle || !it.ViewStyle.Hidden || int(it.ID) >= len(s.views) {
			continue
		}
		if v := s.views[it.ID]; v != nil && v.bar != nil && !v.viewStyle().Hidden {
			s.touchStack(s.stackOf(v))
		}
	}
}

// covered reports whether v is a screen a stack showed before the batch
// hid it, or inside one, whose layout at no size it keeps until the core
// shows the screen again and lays it out.
func (s *surface) covered(v *view) bool {
	for _, c := range s.changes {
		if c.slides && c.gone == 0 && (v == c.was || ffi.GetBoolOfID(v.native, sel("isDescendantOfView:"), c.was.native)) {
			return true
		}
	}
	return false
}

// keepScreen keeps v's native in place when v is a screen a stack showed
// before the batch deleted it, for its slide off; it reports whether it
// kept it.
func (s *surface) keepScreen(v *view) bool {
	for i := range s.changes {
		if c := &s.changes[i]; c.was == v && c.slides && c.gone == 0 {
			c.gone = ffi.GetID(v.native, sel("retain"))
			ffi.SendBool(c.gone, sel("setUserInteractionEnabled:"), false)
			return true
		}
	}
	return false
}

// inGone reports whether native is inside a screen keepScreen kept,
// which keeps its subviews until it goes.
func (s *surface) inGone(native objc.ID) bool {
	for _, c := range s.changes {
		if c.gone != 0 && ffi.GetBoolOfID(native, sel("isDescendantOfView:"), c.gone) {
			return true
		}
	}
	return false
}

// dropGone takes a kept screen away.
func dropGone(gone objc.ID) {
	if gone != 0 {
		ffi.Send(gone, selRemoveFromSuperview)
		ffi.Send(gone, selRelease)
	}
}

// slideScreens slides stack c from the screen it showed to now: a pop
// when now was under it, else a push. It reports whether a slide shows
// the screen c kept.
func (s *surface) slideScreens(c stackChange, now *view) bool {
	if !c.slides {
		return false
	}
	if s.navigating(c.stack) {
		// The page's shader draws the change.
		return false
	}
	// The screen it showed is still there, hidden, or gone.
	var was *view
	if c.gone == 0 {
		if s.views[c.was.id] != c.was || ffi.GetID(c.was.native, selSuperview) != c.stack.children() {
			return false
		}
		was = c.was
	}
	sl := &slide{stack: c.stack, top: now, below: was, gone: c.gone}
	from, to := 1.0, 0.0
	pop := slices.Contains(c.under, now)
	// A push takes the pushed screen's animation, a pop the popped one's.
	anim := screenAnimation(now)
	if pop {
		sl.top, sl.below = was, now
		from, to = 0, 1
		anim = screenAnimation(c.was)
	}
	if anim == driver.ScreenNone || s.motionReduced() {
		return false
	}
	sl.fade = anim == driver.ScreenFade || anim == driver.ScreenShared
	if s.slideWidth(sl) == 0 {
		return false
	}
	if was != nil {
		ffi.SendBool(was.native, selSetHidden, false)
	}
	if top, below := s.slideViews(sl); pop {
		ffi.SendID(c.stack.children(), selAddSubview, top)
	} else {
		ffi.SendIDID(c.stack.children(), selInsertBelow, below, now.native)
	}
	s.startSlide(sl)
	s.animateSlide(sl, from, to, slideSeconds)
	return true
}

// screenAnimation is how screen v enters and leaves.
func screenAnimation(v *view) driver.ScreenAnimation {
	if v == nil || v.bar == nil {
		return driver.ScreenDefault
	}
	return v.bar.config.Animation
}

// slideViews returns the views of the screens of sl still there, the top
// one first.
func (s *surface) slideViews(sl *slide) (top, below objc.ID) {
	native := func(v *view) objc.ID {
		switch {
		case v == nil:
			return sl.gone
		case s.views[v.id] == v:
			return v.native
		}
		return 0
	}
	return native(sl.top), native(sl.below)
}

// slideWidth is how far the top screen of sl moves going off, negative
// right to left.
func (s *surface) slideWidth(sl *slide) float64 {
	w := ffi.GetRect(sl.stack.native, selBounds).Size.Width
	if s.rtl {
		return -w
	}
	return w
}

// inSlide reports whether v is currently participating in an active navigation
// slide transition (so UIKit has unhidden it even if style.Hidden is true).
func (s *surface) inSlide(v *view) bool {
	for _, sl := range s.slides {
		if sl.top == v || sl.below == v {
			return true
		}
	}
	return false
}

// startSlide puts the dimming view under the top screen of sl.
func (s *surface) startSlide(sl *slide) {
	s.slides[sl.stack] = sl
	s.revisit()
	sl.link = s.fullRateLink(sl.stack.native, selKeepRate)
	sl.dim = ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
	ffi.SendID(sl.dim, sel("setBackgroundColor:"), ffi.GetID(objc.ID(apple.Class("UIColor")), sel("blackColor")))
	ffi.SendBool(sl.dim, sel("setUserInteractionEnabled:"), false)
	ffi.SendFloat(sl.dim, sel("setAlpha:"), 0.0)
	ffi.SendRect(sl.dim, selSetFrame, ffi.GetRect(sl.stack.native, selBounds))
	top, _ := s.slideViews(sl)
	ffi.SendIDID(sl.stack.children(), selInsertBelow, sl.dim, top)
}

// placeSlide puts the top screen of sl a fraction p of the way off, as a
// finger moves it.
func (s *surface) placeSlide(sl *slide, p float64) {
	w := s.slideWidth(sl)
	top, below := s.slideViews(sl)
	if top == 0 || below == 0 {
		return
	}
	sendAffineTransform(top, sel("setTransform:"), affineTransform{A: 1, D: 1, X: p * w})
	sendAffineTransform(below, sel("setTransform:"), affineTransform{A: 1, D: 1, X: -(1 - p) * w * parallax})
	ffi.SendFloat(sl.dim, sel("setAlpha:"), (1-p)*dimmed)
}

// animateSlide moves the top screen of sl from a fraction from of the
// way off to to, then ends the slide. Core Animation moves the screens
// over where the batches put them, so they keep changing as they slide.
func (s *surface) animateSlide(sl *slide, from, to, seconds float64) {
	ffi.SendBool(sl.stack.native, sel("setUserInteractionEnabled:"), false)
	w := s.slideWidth(sl)
	top, below := s.slideViews(sl)
	tx := objc.ID(apple.Class("CATransaction"))
	ffi.Send(tx, sel("begin"))
	done := objcblock.New(func(objc.Block) { s.endSlide(sl) })
	ffi.SendBlock(tx, sel("setCompletionBlock:"), done)
	rate := s.screenRate()
	if sl.fade {
		// Off is transparent: the top screen fades in over the one below,
		// or out of it.
		slideLayer(top, "opacity", 1-from, 1-to, seconds, false, rate)
	} else {
		ffi.SendFloat(sl.dim, sel("setAlpha:"), (1-to)*dimmed)
		slideLayer(top, "transform.translation.x", from*w, to*w, seconds, true, rate)
		slideLayer(below, "transform.translation.x", -(1-from)*w*parallax, -(1-to)*w*parallax, seconds, true, rate)
		slideLayer(sl.dim, "opacity", (1-from)*dimmed, (1-to)*dimmed, seconds, false, rate)
	}
	ffi.Send(tx, sel("commit"))
	ffi.BlockRelease(done)
}

// slideLayer animates key of view's layer from from to to, over its
// value when additive, at up to rate, the screen's highest refresh rate,
// and holds the end until the slide ends.
func slideLayer(view objc.ID, key string, from, to, seconds float64, additive bool, rate int) {
	if view == 0 {
		return
	}
	number := objc.ID(apple.Class("NSNumber"))
	c := driver.KeyboardCurve
	anim := ffi.GetIDOfID(objc.ID(apple.Class("CABasicAnimation")), sel("animationWithKeyPath:"), apple.NSString(key))
	ffi.SendID(anim, sel("setFromValue:"), ffi.GetIDOfFloat(number, sel("numberWithDouble:"), from))
	ffi.SendID(anim, sel("setToValue:"), ffi.GetIDOfFloat(number, sel("numberWithDouble:"), to))
	ffi.SendBool(anim, sel("setAdditive:"), additive)
	ffi.SendFloat(anim, sel("setDuration:"), seconds)
	ffi.SendID(anim, sel("setTimingFunction:"), ffi.GetIDOfFloat32Float32Float32Float32(objc.ID(apple.Class("CAMediaTimingFunction")), sel("functionWithControlPoints::::"), c.X1, c.Y1, c.X2, c.Y2))
	ffi.SendID(anim, sel("setFillMode:"), apple.NSString("forwards"))
	ffi.SendBool(anim, sel("setRemovedOnCompletion:"), false)
	apple.SetAnimationFrameRate(anim, rate)
	ffi.SendIDID(ffi.GetID(view, selLayer), sel("addAnimation:forKey:"), anim, apple.NSString(slideKey))
}

// endSlide puts the screens of sl back in place; a swipe tells the core
// where it let go.
func (s *surface) endSlide(sl *slide) {
	if sl.ended {
		return
	}
	sl.ended = true
	stopLink(sl.link)
	if s.slides[sl.stack] == sl {
		delete(s.slides, sl.stack)
	}
	ffi.Send(sl.dim, selRemoveFromSuperview)
	ffi.Send(sl.dim, selRelease)
	ffi.SendBool(sl.stack.native, sel("setUserInteractionEnabled:"), true)
	top, below := s.slideViews(sl)
	for _, n := range []objc.ID{top, below} {
		if n != 0 {
			ffi.SendID(ffi.GetID(n, selLayer), sel("removeAnimationForKey:"), apple.NSString(slideKey))
		}
	}
	dropGone(sl.gone)
	if sl.request != 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: sl.request, Finished: true})
	}
	if !sl.swipe {
		// The screen it covered hides as the core has it.
		for _, v := range []*view{sl.top, sl.below} {
			if v != nil && s.views[v.id] == v {
				ffi.SendBool(v.native, selSetHidden, v.viewStyle().Hidden)
			}
		}
		s.revisit()
		s.scheduleWarmNavBar()
		return
	}
	for _, v := range []*view{sl.top, sl.below} {
		if s.views[v.id] == v {
			sendAffineTransform(v.native, sel("setTransform:"), identity)
			// Until the core hides it too.
			ffi.SendBool(v.native, selSetHidden, (v == sl.top) == sl.popped)
		}
	}
	if sl.popped {
		s.tops[sl.stack] = sl.below
		s.engine.Dispatch(driver.Event{Kind: driver.EventBack, ID: sl.top.id})
	} else {
		s.revisit()
		s.engine.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
	}
	s.scheduleWarmNavBar()
}

// edgeSwiped follows a swipe back: the screen follows the finger over the
// one below, then either goes, reporting EventBack, or comes back.
func edgeSwiped(self objc.ID, _ objc.SEL, r objc.ID) {
	v := views[self]
	if v == nil || v.bar == nil {
		return
	}
	s, b := v.surface, v.bar
	state := ffi.GetInt(r, selState)
	if state == stateBegan {
		b.slide = nil
		stack, below := s.stackOf(v), s.screenBelow(v)
		if stack == nil || below == nil || s.slides[stack] != nil {
			return
		}
		// The core lays the screen below out for the swipe to uncover.
		s.engine.Dispatch(driver.Event{Kind: driver.EventBackStarted})
		ffi.SendBool(below.native, selSetHidden, false)
		b.slide = &slide{stack: stack, top: v, below: below, swipe: true}
		s.startSlide(b.slide)
	}
	sl := b.slide
	if sl == nil || sl.ended {
		return
	}
	up := ffi.GetID(self, selSuperview)
	w := ffi.GetRect(self, selBounds).Size.Width
	sign := 1.0
	if s.rtl {
		sign = -1
	}
	p := min(max(ffi.GetPointOfID(r, sel("translationInView:"), up).X*sign/max(w, 1), 0), 1)
	switch state {
	case stateBegan, stateChanged:
		s.placeSlide(sl, p)
	case stateEnded, stateCancelled, stateFailed:
		velocity := ffi.GetPointOfID(r, sel("velocityInView:"), up).X * sign
		sl.popped = state == stateEnded && (p > 1.0/3 || velocity > 500)
		to := 0.0
		if sl.popped {
			to = 1
		}
		// From where the finger left it, on what is left of a slide's time.
		top, below := s.slideViews(sl)
		for _, n := range []objc.ID{top, below} {
			if n != 0 {
				sendAffineTransform(n, sel("setTransform:"), identity)
			}
		}
		s.animateSlide(sl, p, to, slideSeconds*max(math.Abs(to-p), 0.2))
	}
}

// isSheet reports whether modal v is presented as a UIKit sheet.
func (v *view) isSheet() bool { return v.modal.Presentation != driver.ModalFullScreen }

// presentSheet presents modal v as a sheet over the top view controller.
func (s *surface) presentSheet(v *view) {
	c := v.modal
	ctrl := ffi.GetID(objc.ID(classSheet), selNew)
	container := ffi.GetID(ctrl, sel("view"))
	ffi.SendID(container, sel("setBackgroundColor:"), ffi.GetID(objc.ID(apple.Class("UIColor")), sel("systemBackgroundColor")))
	ffi.SendID(container, selAddSubview, v.native)
	const pageSheet, formSheet = 1, 2
	style := pageSheet
	if c.Presentation == driver.ModalFormSheet {
		style = formSheet
	}
	ffi.SendInt(ctrl, sel("setModalPresentationStyle:"), style)
	if c.Animation == driver.ModalFade {
		const crossDissolve = 2
		ffi.SendInt(ctrl, sel("setModalTransitionStyle:"), crossDissolve)
	}
	ffi.SendBool(ctrl, sel("setModalInPresentation:"), c.NoCloseOnSwipe)
	ffi.SendBool(ctrl, sel("setModalPresentationCapturesStatusBarAppearance:"), true)
	ffi.SendID(ffi.GetID(ctrl, sel("presentationController")), selSetDeleg, ctrl)
	sh := &sheet{controller: ctrl}
	v.sheet = sh
	sheets[ctrl] = v
	id := v.id
	top := s.topController()
	if top == 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventModalShown, ID: id})
		return
	}
	done := objcblock.New(func(objc.Block) {
		if int(id) < len(s.views) && s.views[id] == v && v.sheet == sh && !sh.gone && !v.modalDismissed {
			s.engine.Dispatch(driver.Event{Kind: driver.EventModalShown, ID: id})
		}
	})
	ffi.SendIDBoolBlock(top, sel("presentViewController:animated:completion:"), ctrl, c.Animation != driver.ModalNone, done)
	ffi.BlockRelease(done)
}

// dismissSheet takes modal v's sheet away, unless the user did.
func (s *surface) dismissSheet(v *view) {
	sh := v.sheet
	if sh == nil {
		return
	}
	v.sheet = nil
	delete(sheets, sh.controller)
	if !sh.gone {
		sh.gone = true
		v.modalDismissed = true
		id := v.id
		// Through the presenter, which dismisses what this sheet presents
		// too.
		from := ffi.GetID(sh.controller, sel("presentingViewController"))
		if from == 0 {
			s.engine.Dispatch(driver.Event{Kind: driver.EventModalDismissed, ID: id})
		} else {
			done := objcblock.New(func(objc.Block) {
				s.engine.Dispatch(driver.Event{Kind: driver.EventModalDismissed, ID: id})
			})
			ffi.SendBoolBlock(from, sel("dismissViewControllerAnimated:completion:"), v.modal.Animation != driver.ModalNone, done)
			ffi.BlockRelease(done)
		}
	}
	ffi.Send(sh.controller, selRelease)
}

// sheetLaidOut reports the size UIKit gave sheet v and what of it the
// system covers.
func (s *surface) sheetLaidOut(v *view) {
	sh := v.sheet
	container := ffi.GetID(sh.controller, sel("view"))
	size := ffi.GetRect(container, selBounds).Size
	in := getEdgeInsets(container, sel("safeAreaInsets"))
	got := driver.Size{Width: driver.Points(size.Width), Height: driver.Points(size.Height)}
	insets := driver.Edges{Top: driver.Points(in.Top), Right: driver.Points(in.Right), Bottom: driver.Points(in.Bottom), Left: driver.Points(in.Left)}
	if got == sh.size && insets == sh.insets {
		return
	}
	sh.size, sh.insets = got, insets
	s.engine.Dispatch(driver.Event{Kind: driver.EventModalSize, ID: v.id, Size: got, Insets: insets})
}

// orientations is the mask the controllers report to UIKit. Presented
// modals retain precedence over the app's latest scope request.
func (s *surface) orientations() uint {
	if modal := s.modalOrientations(); modal != 0 {
		return modal
	}
	return interfaceOrientationMask(s.requestedOrientation)
}

func (s *surface) modalOrientations() uint {
	for _, v := range slices.Backward(s.oriented) {
		if s.views[v.id] != v || (v.sheet == nil && !v.presented) || (v.sheet != nil && v.sheet.gone) {
			continue
		}
		return interfaceOrientationMask(v.modal.Orientations)
	}
	return 0
}

func interfaceOrientationMask(orientations driver.Orientation) uint {
	var mask uint
	for o, bit := range orientationMasks {
		if orientations&o != 0 {
			mask |= bit
		}
	}
	return mask
}

// updateOrientations has UIKit ask the orientations again.
func (s *surface) updateOrientations() {
	live := s.oriented[:0]
	for _, v := range s.oriented {
		if s.views[v.id] == v {
			live = append(live, v)
		}
	}
	s.oriented = live
	for _, c := range []objc.ID{s.viewController(), s.topController()} {
		if ffi.GetBoolOfSel(c, sel("respondsToSelector:"), sel("setNeedsUpdateOfSupportedInterfaceOrientations")) {
			ffi.Send(c, sel("setNeedsUpdateOfSupportedInterfaceOrientations"))
		}
	}
	if s.requestedOrientation != 0 || s.previousOrientation != 0 {
		apple.OnMain(s.updateSceneOrientation)
	}
}

// setStatusBar applies the status bar the core merged.
func (s *surface) setStatusBar(c *driver.StatusBarConfig) {
	const lightContent, darkContent = 1, 3
	s.statusBar = 0
	switch c.Style {
	case driver.StatusBarDark:
		s.statusBar = darkContent
	case driver.StatusBarLight:
		s.statusBar = lightContent
	}
	homeChanged := s.hideHome != c.Immersive
	s.hideBar, s.hideHome, s.barAnimated = c.Hidden || c.Immersive, c.Immersive, c.Animated
	update := func() {
		// An embedding host's controller asks the view (NSGoView's
		// preferredStatusBarStyle) if it forwards it.
		invalidate := func(controller objc.ID) {
			ffi.Send(controller, sel("setNeedsStatusBarAppearanceUpdate"))
			home := sel("setNeedsUpdateOfHomeIndicatorAutoHidden")
			if homeChanged && ffi.GetBoolOfSel(controller, sel("respondsToSelector:"), home) {
				ffi.Send(controller, home)
			}
		}
		invalidate(s.viewController())
		for c, v := range sheets {
			if v.surface == s {
				invalidate(c)
			}
		}
	}
	if !c.Animated {
		update()
		return
	}
	block := objcblock.New(func(objc.Block) { update() })
	ffi.SendFloatBlock(objc.ID(apple.Class("UIView")), sel("animateWithDuration:animations:"), 0.25, block)
	ffi.BlockRelease(block)
}

// barAnimation is the UIStatusBarAnimation of the last change.
func (s *surface) barAnimation() int {
	if s.barAnimated {
		const fade = 1
		return fade
	}
	return 0
}

// headerTitleAttributes preserves UIKit's own font unless the app overrides it.
func headerTitleAttributes(color driver.Color, font driver.Font, large bool) objc.ID {
	if color == 0 && font.IsZero() {
		return 0
	}
	attrs := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), selNew)
	ffi.Send(attrs, sel("autorelease"))
	if color != 0 {
		ffi.SendIDID(attrs, sel("setObject:forKey:"), uiColor(color), apple.Global(uikitPath, "NSForegroundColorAttributeName"))
	}
	if !font.IsZero() {
		style, size, weight := "UIFontTextStyleHeadline", float64(17), driver.FontWeightSemibold
		if large {
			style, size, weight = "UIFontTextStyleLargeTitle", 34, driver.FontWeightBold
		}
		preferred := ffi.GetIDOfID(objc.ID(apple.Class("UIFont")), sel("preferredFontForTextStyle:"), apple.Global(uikitPath, style))
		scale := ffi.GetFloat(preferred, sel("pointSize")) / size
		if font.Size <= 0 {
			font.Size = driver.Points(size)
		}
		font.Size *= driver.Points(scale)
		if font.Weight == 0 {
			font.Weight = weight
		}
		if ref := apple.Font(font); ref != 0 {
			ffi.SendIDID(attrs, sel("setObject:forKey:"), objc.ID(ref), apple.Global(uikitPath, "NSFontAttributeName"))
			apple.Release(ref)
		}
	}
	return attrs
}

func sendAffineTransform(id objc.ID, sel objc.SEL, a0 affineTransform) {
	ffi.SendDoubles6(id, sel, *(*ffi.Doubles6)(unsafe.Pointer(&a0)))
}
