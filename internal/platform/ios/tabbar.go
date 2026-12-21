//go:build ios

package ios

import (
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/mobile/locales"
)

// directionalEdgeInsets is NSDirectionalEdgeInsets.
type directionalEdgeInsets struct {
	_                              structs.HostLayout
	Top, Leading, Bottom, Trailing float64
}

const (
	uiImageOrientationUp               = 0
	uiImageRenderingModeAlwaysTemplate = 2
)

// tabBar is core.TabBar's component, which the backend registers itself
// as NSH's system_tab_bar.rs: a UITabBar on the bottom edge, or a vertical
// UIKit bar on the leading or trailing edge, their icons SF Symbols or SVG
// template images, reporting the user's choice as "change".
type tabBar struct {
	cx        *driver.NativeContext
	container objc.ID
	bar       objc.ID
	rail      objc.ID
	backdrop  objc.ID
	separator objc.ID
	stack     objc.ID
	buttons   []objc.ID
	items     []objc.ID
	specs     []tabBarItemSpec
	scale     float64
	label     string
	tint      driver.Color
	edge      tabBarEdge
	metrics   tabBarSizing
	badges    driver.TabBadges
	// marks are the rail buttons' badge labels, one per button.
	marks []objc.ID
	// selected is the selected tab's index, kept for props in any order.
	selected int
	// labelsHidden hides visible tab titles while keeping accessibility labels.
	labelsHidden bool
}

var (
	tabBars          = map[objc.ID]*tabBar{}
	tabBarContainers = map[objc.ID]*tabBar{}
	tabBarButtons    = map[objc.ID]*tabBar{}
	tabBarDelegate   objc.ID
	classTabBarHost  objc.Class
	tabBarClass      objc.Class
)

func registerTabBar() {
	recheck := func(self objc.ID) {
		if t := tabBars[self]; t != nil {
			t.placeItemImages()
			t.measure()
		}
	}
	tabBarClass = register("NsgoTabBar", apple.Class("UITabBar"), nil, []objc.MethodDef{
		{Cmd: sel("didMoveToWindow"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			recheck(self)
		}},
		{Cmd: sel("safeAreaInsetsDidChange"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			recheck(self)
		}},
		{Cmd: sel("layoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			recheck(self)
		}},
		{Cmd: sel("traitCollectionDidChange:"), Fn: func(self objc.ID, cmd objc.SEL, previous objc.ID) {
			apple.SuperID(self, cmd, previous)
			recheck(self)
		}},
	})
	class := register("NsgoTabBarDelegate", apple.Class("NSObject"),
		[]*objc.Protocol{ffi.GetProtocol("UITabBarDelegate")}, []objc.MethodDef{
			{Cmd: sel("tabBar:didSelectItem:"), Fn: func(_ objc.ID, _ objc.SEL, bar, item objc.ID) {
				t := tabBars[bar]
				if t == nil {
					return
				}
				for i, it := range t.items {
					if it == item && t.cx != nil {
						t.selected = i
						t.cx.Emit("change", float64(i))
					}
				}
			}},
			{Cmd: sel("nsgoTabBarButtonTapped:"), Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
				t := tabBarButtons[sender]
				if t == nil {
					return
				}
				for i, b := range t.buttons {
					if b == sender {
						t.selected = i
						t.showSelected()
						t.cx.Emit("change", float64(i))
						return
					}
				}
			}},
		})
	tabBarDelegate = ffi.GetID(objc.ID(class), selNew)
	classTabBarHost = register("NsgoTabBarContainer", apple.Class("UIView"), nil, []objc.MethodDef{
		{Cmd: sel("layoutSubviews"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if t := tabBarContainers[self]; t != nil {
				t.layoutSubviews()
			}
		}},
		{Cmd: sel("safeAreaInsetsDidChange"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if t := tabBarContainers[self]; t != nil {
				t.measure()
				t.layoutSubviews()
			}
		}},
	})
}

func newTabBar(cx *driver.NativeContext) driver.NativeComponent {
	if tabBarDelegate == 0 {
		registerTabBar()
	}
	t := &tabBar{
		cx:        cx,
		container: ffi.GetID(objc.ID(classTabBarHost), selNew),
		bar:       ffi.GetID(objc.ID(tabBarClass), selNew),
	}
	ffi.SendID(t.bar, selSetDeleg, tabBarDelegate)
	ffi.SendID(t.container, selAddSubview, t.bar)
	tabBars[t.bar] = t
	tabBarContainers[t.container] = t
	t.measure()
	return t
}

func (t *tabBar) rtl() bool {
	const rightToLeft = 1
	host := t.container
	if host == 0 {
		host = t.bar
	}
	if host == 0 || !ffi.GetBoolOfSel(host, sel("respondsToSelector:"), sel("effectiveUserInterfaceLayoutDirection")) {
		return false
	}
	return ffi.GetInt(host, sel("effectiveUserInterfaceLayoutDirection")) == rightToLeft
}

func (t *tabBar) safeInsets() edgeInsets {
	host := t.container
	if host == 0 {
		host = t.bar
	}
	if host != 0 && ffi.GetID(host, sel("window")) != 0 {
		return getEdgeInsets(host, sel("safeAreaInsets"))
	}
	app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
	if window := ffi.GetID(app, sel("keyWindow")); window != 0 {
		return getEdgeInsets(window, sel("safeAreaInsets"))
	}
	return edgeInsets{}
}

// measure reports the vertical bar's width on a leading or trailing edge, or asks UIKit for the bottom bar's natural height at its current placement, width, safe area and traits, reporting only changed heights. Before attachment it reports the bar's own fitted height without guessing the key window's bottom safe area; once attached and laid out, UIKit's sizeThatFits: is the authority: a classic bar's adds the bottom safe area it overlaps, while iOS 26's floating bar answers one height at every placement (83 points on an iPhone, detached too), so there it changes only with width and traits.
func (t *tabBar) measure() {
	if t.cx == nil {
		return
	}
	if t.edge != tabBarEdgeBottom || t.bar == 0 {
		// A later bottom edge reports its height afresh.
		t.metrics = tabBarSizing{}
		in := t.safeInsets()
		t.cx.SetSize(tabBarNaturalSize(t.edge, 0, t.rtl(), in.Left, in.Right, 0))
		return
	}
	attached := ffi.GetID(t.bar, sel("window")) != 0
	bounds := ffi.GetRect(t.bar, selBounds)
	width, ok := t.metrics.measureWidth(attached, bounds.Size.Width, bounds.Size.Height)
	if !ok && t.metrics.hasReported {
		return
	}
	if !ok {
		// Just back from a vertical edge, the bar has no bottom frame yet; report its detached height so layout gives it one.
		width = defaultTabBarWidth
	}
	fit := ffi.GetSizeOfSize(t.bar, sel("sizeThatFits:"), apple.CGSize{Width: width})
	if h, changed := t.metrics.update(fit.Height); changed {
		t.cx.SetSize(driver.Size{Height: h})
	}
}

func (t *tabBar) View() any {
	if t.container != 0 {
		return t.container
	}
	return t.bar
}

func (t *tabBar) layoutSubviews() {
	if t.container == 0 {
		return
	}
	bounds := ffi.GetRect(t.container, selBounds)
	vertical := t.edge == tabBarEdgeLeading || t.edge == tabBarEdgeTrailing
	if t.bar != 0 {
		ffi.SendBool(t.bar, selSetHidden, vertical)
		if !vertical {
			ffi.SendRect(t.bar, selSetFrame, bounds)
		}
	}
	if !vertical {
		if t.rail != 0 {
			ffi.SendBool(t.rail, selSetHidden, true)
		}
		return
	}
	t.ensureRail()
	ffi.SendBool(t.rail, selSetHidden, false)
	ffi.SendRect(t.rail, selSetFrame, bounds)
	ffi.SendRect(t.backdrop, selSetFrame, bounds)
	sepX := verticalBarSeparatorX(t.edge, t.rtl(), bounds.Size.Width)
	ffi.SendRect(t.separator, selSetFrame, apple.Rect(sepX, 0, 1, bounds.Size.Height))
	in := getEdgeInsets(t.container, sel("safeAreaInsets"))
	left := in.Left + 4
	right := in.Right + 4
	top := in.Top + 8
	bottom := in.Bottom + 8
	w := max(bounds.Size.Width-left-right, 0)
	h := max(bounds.Size.Height-top-bottom, 0)
	ffi.SendRect(t.stack, selSetFrame, apple.Rect(left, top, w, h))
	ffi.Send(t.stack, sel("layoutIfNeeded"))
	t.placeMarks()
}

// ensureRail lazily builds the vertical bar hierarchy (Liquid Glass or system
// chrome backdrop, hairline inner separator, and vertical UIStackView of tabs).
func (t *tabBar) ensureRail() {
	if t.rail != 0 || t.container == 0 {
		return
	}
	t.rail = ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
	ffi.SendUint(t.rail, selSetAccessibilityTraits, uint(traits["TabBar"]))
	ffi.SendID(t.rail, sel("setAccessibilityLabel:"), nsOrNil(t.label))

	var effect objc.ID
	if hasGlass() {
		effect = ffi.GetIDOfInt(objc.ID(apple.Class("UIGlassEffect")), sel("effectWithStyle:"), 0)
	} else {
		const systemChromeMaterial = 10
		effect = ffi.GetIDOfInt(objc.ID(apple.Class("UIBlurEffect")), sel("effectWithStyle:"), systemChromeMaterial)
	}
	t.backdrop = ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UIVisualEffectView")), selAlloc), sel("initWithEffect:"), effect)
	ffi.SendID(t.rail, selAddSubview, t.backdrop)

	t.separator = ffi.GetID(objc.ID(apple.Class("UIView")), selNew)
	uiColorClass := objc.ID(apple.Class("UIColor"))
	var sepColor objc.ID
	if ffi.GetBoolOfSel(uiColorClass, sel("respondsToSelector:"), sel("separatorColor")) {
		sepColor = ffi.GetID(uiColorClass, sel("separatorColor"))
	} else {
		sepColor = ffi.GetID(uiColorClass, sel("grayColor"))
	}
	ffi.SendID(t.separator, sel("setBackgroundColor:"), sepColor)
	ffi.SendID(t.rail, selAddSubview, t.separator)

	t.stack = ffi.GetID(objc.ID(apple.Class("UIStackView")), selNew)
	const (
		axisVertical            = 1
		alignmentFill           = 0
		distributionFillEqually = 1
	)
	ffi.SendInt(t.stack, sel("setAxis:"), axisVertical)
	ffi.SendInt(t.stack, sel("setAlignment:"), alignmentFill)
	ffi.SendInt(t.stack, sel("setDistribution:"), distributionFillEqually)
	ffi.SendFloat(t.stack, sel("setSpacing:"), float64(4))
	ffi.SendID(t.rail, selAddSubview, t.stack)

	ffi.SendID(t.container, selAddSubview, t.rail)
	t.rebuildRailButtons()
	t.showSelected()
}

func (t *tabBar) clearRailButtons() {
	for _, b := range t.buttons {
		delete(tabBarButtons, b)
		if t.stack != 0 {
			ffi.SendID(t.stack, sel("removeArrangedSubview:"), b)
		}
		ffi.Send(b, selRemoveFromSuperview)
		ffi.Send(b, selRelease)
	}
	for _, m := range t.marks {
		ffi.Send(m, selRelease)
	}
	t.buttons, t.marks = t.buttons[:0], t.marks[:0]
}

func (t *tabBar) rebuildRailButtons() {
	if t.stack == 0 {
		return
	}
	t.clearRailButtons()
	const touchUpInside = 1 << 6
	for range t.specs {
		btn := ffi.GetID(objc.ID(apple.Class("UIButton")), selNew)
		ffi.SendIDSelUint(btn, sel("addTarget:action:forControlEvents:"), tabBarDelegate, sel("nsgoTabBarButtonTapped:"), uint(touchUpInside))
		t.buttons = append(t.buttons, btn)
		tabBarButtons[btn] = t
		ffi.SendID(t.stack, sel("addArrangedSubview:"), btn)
		mark := ffi.GetID(objc.ID(apple.Class("UILabel")), selNew)
		ffi.SendBool(mark, sel("setUserInteractionEnabled:"), false)
		ffi.SendID(mark, selSetFont, ffi.GetIDOfFloatFloat(objc.ID(apple.Class("UIFont")), sel("systemFontOfSize:weight:"), 11.0, 0.23))
		ffi.SendID(mark, selSetTextColor, ffi.GetID(objc.ID(apple.Class("UIColor")), sel("whiteColor")))
		ffi.SendID(mark, sel("setBackgroundColor:"), ffi.GetID(objc.ID(apple.Class("UIColor")), sel("systemRedColor")))
		ffi.SendInt(mark, selSetTextAlignment, 1)
		ffi.SendBool(mark, sel("setClipsToBounds:"), true)
		ffi.SendBool(mark, selSetHidden, true)
		ffi.SendID(btn, selAddSubview, mark)
		t.marks = append(t.marks, mark)
	}
	t.styleRailButtons()
	t.showBadges()
}

func (t *tabBar) railForeground(selected bool) objc.ID {
	uiColorClass := objc.ID(apple.Class("UIColor"))
	if selected {
		if t.tint != 0 {
			return uiColor(t.tint)
		}
		if ffi.GetBoolOfSel(uiColorClass, sel("respondsToSelector:"), sel("tintColor")) {
			return ffi.GetID(uiColorClass, sel("tintColor"))
		}
		return ffi.GetID(uiColorClass, sel("systemBlueColor"))
	}
	if ffi.GetBoolOfSel(uiColorClass, sel("respondsToSelector:"), sel("secondaryLabelColor")) {
		return ffi.GetID(uiColorClass, sel("secondaryLabelColor"))
	}
	return ffi.GetID(uiColorClass, sel("grayColor"))
}

func (t *tabBar) styleRailButtons() {
	cfgClass := apple.Class("UIButtonConfiguration")
	for i, btn := range t.buttons {
		selected := i == t.selected
		title := ""
		if i < len(t.specs) {
			title = t.specs[i].title
		}
		shownTitle := title
		if t.labelsHidden {
			shownTitle = ""
		}
		// The rail shows the image its UITabBarItem resolved, an SF Symbol or the SVG's template image.
		var image objc.ID
		if i < len(t.items) {
			image = ffi.GetID(t.items[i], sel("image"))
		}
		fg := t.railForeground(selected)
		if cfgClass != 0 && ffi.GetBoolOfSel(btn, sel("respondsToSelector:"), sel("setConfiguration:")) {
			cfg := ffi.GetID(objc.ID(cfgClass), sel("plainButtonConfiguration"))
			ffi.SendID(cfg, sel("setTitle:"), nsOrNil(shownTitle))
			ffi.SendID(cfg, sel("setImage:"), image)
			const (
				directionalEdgeTop = 1
				titleAlignCenter   = 2
			)
			ffi.SendUint(cfg, sel("setImagePlacement:"), uint(directionalEdgeTop))
			ffi.SendFloat(cfg, sel("setImagePadding:"), float64(4))
			ffi.SendInt(cfg, sel("setTitleAlignment:"), titleAlignCenter)
			sendDirectionalEdgeInsets(cfg, sel("setContentInsets:"), directionalEdgeInsets{Top: 6, Leading: 4, Bottom: 6, Trailing: 4})
			ffi.SendID(cfg, sel("setBaseForegroundColor:"), fg)
			ffi.SendID(btn, sel("setConfiguration:"), cfg)
		} else {
			ffi.SendIDUint(btn, sel("setTitle:forState:"), nsOrNil(shownTitle), uint(0))
			ffi.SendIDUint(btn, sel("setImage:forState:"), image, uint(0))
			ffi.SendIDUint(btn, sel("setTitleColor:forState:"), fg, uint(0))
			ffi.SendID(btn, sel("setTintColor:"), fg)
		}
		ffi.SendBool(btn, sel("setSelected:"), selected)
		ffi.SendID(btn, sel("setAccessibilityLabel:"), nsOrNil(title))
		testID := ""
		if i < len(t.specs) {
			testID = t.specs[i].testID
		}
		ffi.SendID(btn, selSetAccessibilityIdentifier, nsOrNil(testID))
		ax := traits["Button"]
		if selected {
			ax |= traits["Selected"]
		}
		ffi.SendUint(btn, selSetAccessibilityTraits, uint(ax))
	}
}

// showSelected selects the selected tab's item; one past them selects none.
func (t *tabBar) showSelected() {
	if t.bar != 0 {
		var item objc.ID
		if t.selected >= 0 && t.selected < len(t.items) {
			item = t.items[t.selected]
		}
		ffi.SendID(t.bar, sel("setSelectedItem:"), item)
	}
	if len(t.buttons) > 0 {
		t.styleRailButtons()
	}
}

// selectIndex selects item index as tapping it would, for tests.
func (t *tabBar) selectIndex(index int) bool {
	if index < 0 || index >= len(t.items) {
		return false
	}
	if t.edge == tabBarEdgeBottom {
		item := t.items[index]
		ffi.SendID(t.bar, sel("setSelectedItem:"), item)
		ffi.SendIDID(ffi.GetID(t.bar, sel("delegate")), sel("tabBar:didSelectItem:"), t.bar, item)
		return true
	}
	t.selected = index
	t.showSelected()
	if t.cx != nil {
		t.cx.Emit("change", float64(index))
	}
	return true
}

func (t *tabBar) SetProp(name string, value any) {
	switch name {
	case "items":
		list, _ := value.([]any)
		t.setItems(list)
		t.showBadges()
	case "label":
		label, _ := value.(string)
		t.label = label
		if t.bar != 0 {
			ffi.SendID(t.bar, sel("setAccessibilityLabel:"), nsOrNil(label))
		}
		if t.rail != 0 {
			ffi.SendID(t.rail, sel("setAccessibilityLabel:"), nsOrNil(label))
		}
	case "edge":
		edge := parseTabBarEdge(value)
		if edge == t.edge {
			return
		}
		t.edge = edge
		if edge == tabBarEdgeLeading || edge == tabBarEdgeTrailing {
			t.ensureRail()
		}
		t.measure()
		if t.container != 0 {
			ffi.Send(t.container, selSetNeedsLayout)
			t.layoutSubviews()
		}
	case "badges":
		t.badges, _ = value.(driver.TabBadges)
		t.showBadges()
	case "selectedIndex":
		i, _ := value.(float64)
		t.selected = int(i)
		t.showSelected()
	case "labelVisibility":
		hidden := value == "hidden"
		if hidden == t.labelsHidden {
			return
		}
		t.labelsHidden = hidden
		t.applyLabelVisibility()
	case "tint":
		// The bar draws its selected item in its tintColor; none restores
		// the inherited one.
		c, _ := value.(float64)
		t.tint = driver.Color(c)
		tint := objc.ID(0)
		if t.tint != 0 {
			tint = uiColor(t.tint)
		}
		if t.bar != 0 {
			ffi.SendID(t.bar, sel("setTintColor:"), tint)
		}
		if len(t.buttons) > 0 {
			t.styleRailButtons()
		}
	}
}

// displayScale returns the bar's display scale, falling back to the main screen
// before attachment so SVG template images rasterize at retina resolution.
func (t *tabBar) displayScale() float64 {
	var scale float64
	if t.bar != 0 {
		if traits := ffi.GetID(t.bar, sel("traitCollection")); traits != 0 {
			scale = ffi.GetFloat(traits, sel("displayScale"))
		}
	}
	if scale <= 0 {
		if screen := ffi.GetID(objc.ID(apple.Class("UIScreen")), sel("mainScreen")); screen != 0 {
			scale = ffi.GetFloat(screen, sel("scale"))
		}
	}
	if scale <= 0 {
		scale = 1
	}
	return scale
}

// svgTabBarImage rasterizes d into a 24-point template UIImage at scale so
// UITabBar tints it for selected and idle states just like an SF Symbol.
func svgTabBarImage(d *driver.Drawing, scale float64) objc.ID {
	cg := apple.RasterizeDrawing(d, tabBarIconPoints, tabBarIconPoints, scale)
	if cg == 0 {
		return 0
	}
	defer apple.Release(cg)
	img := ffi.GetIDOfUintptrFloatInt(objc.ID(apple.Class("UIImage")), sel("imageWithCGImage:scale:orientation:"), cg, scale, uiImageOrientationUp)
	if img == 0 {
		return 0
	}
	return ffi.GetIDOfInt(img, sel("imageWithRenderingMode:"), uiImageRenderingModeAlwaysTemplate)
}

// classicTabBar reports whether UIKit draws its classic tab bar: before iOS 26
// or with UIDesignRequiresCompatibility in Info.plist.
var classicTabBar = sync.OnceValue(func() bool {
	if !hasGlass() {
		return true
	}
	bundle := ffi.GetID(objc.ID(apple.Class("NSBundle")), sel("mainBundle"))
	if bundle == 0 {
		return false
	}
	compat := ffi.GetIDOfID(bundle, sel("objectForInfoDictionaryKey:"), apple.NSString("UIDesignRequiresCompatibility"))
	return compat != 0 && ffi.GetBool(compat, sel("boolValue"))
})

// applyTabItemTitle sets item's visible title (nil when hidden so UIKit centers
// the icon) while keeping title on accessibilityLabel for VoiceOver.
func applyTabItemTitle(item objc.ID, title string, hidden bool) {
	shown := title
	if hidden {
		shown = ""
	}
	if apple.GoString(ffi.GetID(item, sel("title"))) != shown {
		ffi.SendID(item, sel("setTitle:"), nsOrNil(shown))
	}
	if apple.GoString(ffi.GetID(item, sel("accessibilityLabel"))) != title {
		ffi.SendID(item, sel("setAccessibilityLabel:"), nsOrNil(title))
	}
}

func (t *tabBar) placeItemImages() {
	compact := false
	if t.bar != 0 {
		if tc := ffi.GetID(t.bar, sel("traitCollection")); tc != 0 {
			const uiUserInterfaceSizeClassCompact = 1
			compact = ffi.GetInt(tc, sel("horizontalSizeClass")) == uiUserInterfaceSizeClassCompact
		}
	}
	drop := tabBarClassicImageDrop(t.labelsHidden, classicTabBar(), compact)
	insets := edgeInsets{Top: drop, Bottom: -drop}
	for _, item := range t.items {
		if getEdgeInsets(item, sel("imageInsets")) != insets {
			sendEdgeInsets(item, sel("setImageInsets:"), insets)
		}
	}
}

func (t *tabBar) applyLabelVisibility() {
	for i, item := range t.items {
		title := ""
		if i < len(t.specs) {
			title = t.specs[i].title
		}
		applyTabItemTitle(item, title, t.labelsHidden)
	}
	t.placeItemImages()
	if t.bar != 0 {
		ffi.Send(t.bar, selSetNeedsLayout)
	}
	if len(t.buttons) > 0 {
		t.styleRailButtons()
	}
}

// setItems updates title changes on the current UIKit items, preserving
// selection and VoiceOver's item identity.
func (t *tabBar) setItems(list []any) {
	specs := parseTabBarItems(list)
	scale := t.displayScale()
	if tabBarIconsEqual(t.specs, specs) && (!tabBarHasDrawings(specs) || t.scale == scale) {
		for i, item := range t.items {
			applyTabItemTitle(item, specs[i].title, t.labelsHidden)
			if apple.GoString(ffi.GetID(item, sel("accessibilityIdentifier"))) != specs[i].testID {
				ffi.SendID(item, selSetAccessibilityIdentifier, nsOrNil(specs[i].testID))
			}
		}
		t.specs = specs
		t.placeItemImages()
		if len(t.buttons) > 0 {
			t.styleRailButtons()
		}
		return
	}
	t.specs = specs
	t.scale = scale
	array := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	t.items = t.items[:0]
	uiImageClass := objc.ID(apple.Class("UIImage"))
	systemImage := func(name string) uintptr {
		return uintptr(ffi.GetIDOfID(uiImageClass, sel("systemImageNamed:"), apple.NSString(name)))
	}
	svgImage := func(d *driver.Drawing) uintptr {
		return uintptr(svgTabBarImage(d, scale))
	}
	for i, spec := range specs {
		image := objc.ID(resolveTabBarImage(spec, systemImage, svgImage))
		item := ffi.GetIDOfIDIDInt(ffi.GetID(objc.ID(apple.Class("UITabBarItem")), selAlloc), sel("initWithTitle:image:tag:"), objc.ID(0), image, i)
		applyTabItemTitle(item, spec.title, t.labelsHidden)
		if spec.testID != "" {
			ffi.SendID(item, selSetAccessibilityIdentifier, nsOrNil(spec.testID))
		}
		t.items = append(t.items, item)
		ffi.SendID(array, sel("addObject:"), item)
		ffi.Send(item, selRelease)
	}
	t.placeItemImages()
	if t.bar != 0 {
		ffi.SendIDBool(t.bar, sel("setItems:animated:"), array, false)
	}
	ffi.Send(array, selRelease)
	if t.rail != 0 {
		t.rebuildRailButtons()
	}
	t.showSelected()
	t.measure()
}

// showBadges updates the existing items. A space lets UIKit draw its native badge without visible text for a dot.
func (t *tabBar) showBadges() {
	messages := locales.In(t.badges.Language)
	for i, item := range t.items {
		var value, spoken string
		if i < len(t.badges.Items) {
			badge := t.badges.Items[i]
			value, spoken = badge.Text, badge.Text
			if value == "" && badge.Dot {
				value, spoken = " ", messages.TabBadgeNew()
			}
		}
		ffi.SendID(item, sel("setBadgeValue:"), nsOrNil(value))
		ffi.SendID(item, selSetAccessibilityValue, nsOrNil(spoken))
	}
	for i, btn := range t.buttons {
		var badge driver.TabBadge
		if i < len(t.badges.Items) {
			badge = t.badges.Items[i]
		}
		spoken := badge.Text
		if spoken == "" && badge.Dot {
			spoken = messages.TabBadgeNew()
		}
		ffi.SendID(btn, selSetAccessibilityValue, nsOrNil(spoken))
		if i < len(t.marks) {
			ffi.SendID(t.marks[i], selSetText, nsOrNil(badge.Text))
			ffi.SendBool(t.marks[i], selSetHidden, badge == (driver.TabBadge{}))
		}
	}
	t.placeMarks()
}

// placeMarks sizes each rail badge to its text, or to a dot, and pins it beside the top of the button's icon, as UITabBar places its badges.
func (t *tabBar) placeMarks() {
	for i, mark := range t.marks {
		if i >= len(t.buttons) || ffi.GetBool(mark, sel("isHidden")) {
			continue
		}
		bounds := ffi.GetRect(t.buttons[i], selBounds)
		w, h := 8.0, 8.0
		if apple.GoString(ffi.GetID(mark, selText)) != "" {
			text := ffi.GetSize(mark, sel("intrinsicContentSize"))
			w, h = max(text.Width+8, 16), 16
		}
		ffi.SendRect(mark, selSetFrame, apple.Rect(bounds.Size.Width/2+6, 2, w, h))
		ffi.SendFloat(ffi.GetID(mark, selLayer), sel("setCornerRadius:"), h/2)
	}
}

func (t *tabBar) Command(string, any) {}

func (t *tabBar) Close() {
	t.clearRailButtons()
	delete(tabBars, t.bar)
	delete(tabBarContainers, t.container)
	if t.bar != 0 {
		ffi.SendID(t.bar, selSetDeleg, objc.ID(0))
		ffi.Send(t.bar, selRelease)
	}
	if t.stack != 0 {
		ffi.Send(t.stack, selRelease)
	}
	if t.separator != 0 {
		ffi.Send(t.separator, selRelease)
	}
	if t.backdrop != 0 {
		ffi.Send(t.backdrop, selRelease)
	}
	if t.rail != 0 {
		ffi.Send(t.rail, selRelease)
	}
	if t.container != 0 {
		ffi.Send(t.container, selRelease)
	}
}

func sendDirectionalEdgeInsets(id objc.ID, sel objc.SEL, a0 directionalEdgeInsets) {
	ffi.SendDoubles4(id, sel, *(*ffi.Doubles4)(unsafe.Pointer(&a0)))
}
