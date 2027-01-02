//go:build ios && !tvos && nsgotest

package ios

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestTabBarRetitlesUIKitItemsInPlace(t *testing.T) {
	onMainSync(func() {
		bar := &tabBar{bar: objc.ID(apple.Class("UITabBar")).Send(selNew), selected: 1}
		defer bar.bar.Send(selRelease)
		items := func(title string) []any {
			return []any{
				map[string]any{"title": "Home", "icon": "house"},
				map[string]any{"title": title, "icon": "magnifyingglass"},
			}
		}
		bar.SetProp("items", items("Search"))
		before := slices.Clone(bar.items)
		if len(before) != 2 {
			t.Fatalf("UIKit items = %d, want 2", len(before))
		}
		if label := apple.GoString(before[0].Send(sel("accessibilityLabel"))); label != "Home" {
			t.Errorf("initial UIKit tab 0 accessibility label = %q, want Home", label)
		}
		if label := apple.GoString(before[1].Send(sel("accessibilityLabel"))); label != "Search" {
			t.Errorf("initial UIKit tab 1 accessibility label = %q, want Search", label)
		}
		bar.SetProp("label", "Rubriques")
		for _, want := range []string{"Rechercher", "", "搜索"} {
			bar.SetProp("items", items(want))
			if !slices.Equal(before, bar.items) {
				t.Fatalf("UIKit item identities changed with title %q", want)
			}
			if selected := bar.bar.Send(sel("selectedItem")); selected != before[1] {
				t.Errorf("UIKit selection changed after retitling to %q", want)
			}
			if name := apple.GoString(bar.bar.Send(sel("accessibilityLabel"))); name != "Rubriques" {
				t.Errorf("UIKit tab bar accessibility label = %q, want Rubriques", name)
			}
			if label := apple.GoString(before[0].Send(sel("accessibilityLabel"))); label != "Home" {
				t.Errorf("unchanged UIKit tab 0 accessibility label = %q, want Home", label)
			}
			if title := apple.GoString(before[1].Send(sel("title"))); title != want {
				t.Errorf("UIKit tab title = %q, want %q", title, want)
			}
			if label := apple.GoString(before[1].Send(sel("accessibilityLabel"))); label != want {
				t.Errorf("UIKit tab accessibility label = %q, want %q", label, want)
			}
		}
	})
}

func TestTabBarVerticalEdgeSwitchesContainerAndSelection(t *testing.T) {
	onMainSync(func() {
		var sizes []driver.Size
		var changed []int
		comp := newTabBar(driver.NewNativeContext(
			func(name string, data any) {
				if name == "change" {
					if i, ok := data.(float64); ok {
						changed = append(changed, int(i))
					}
				}
			},
			func(s driver.Size) { sizes = append(sizes, s) },
		))
		bar := comp.(*tabBar)
		defer bar.Close()
		bar.SetProp("items", []any{
			map[string]any{"title": "Home", "icon": "house"},
			map[string]any{"title": "Search", "icon": "magnifyingglass"},
		})
		bar.SetProp("edge", "trailing")
		if bar.rail == 0 || len(bar.buttons) != 2 {
			t.Fatalf("vertical rail not built: rail=%v buttons=%d", bar.rail, len(bar.buttons))
		}
		if last := sizes[len(sizes)-1]; last.Width < verticalTabBarWidth || last.Height != 0 {
			t.Fatalf("vertical measured size = %+v, want width >= %v and height 0", last, verticalTabBarWidth)
		}
		if !bar.selectIndex(1) || len(changed) != 1 || changed[0] != 1 {
			t.Fatalf("selectIndex(1) emitted %v, want [1]", changed)
		}
		bar.SetProp("edge", "bottom")
		if last := sizes[len(sizes)-1]; last.Height <= 0 || last.Width != 0 {
			t.Fatalf("bottom measured size = %+v, want height > 0 and width 0", last)
		}
	})
}

// waitForKeyWindow returns the test host's window, which it shows once UIKit connects its scene.
func waitForKeyWindow(t *testing.T) (window objc.ID) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		onMainSync(func() {
			window = objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication")).Send(sel("keyWindow"))
		})
		if window != 0 {
			return window
		}
		if time.Now().After(deadline) {
			t.Fatal("no key window")
		}
	}
}

func TestTabBarSizeFollowsAttachmentAndPlacement(t *testing.T) {
	window := waitForKeyWindow(t)
	onMainSync(func() {
		var sizes []driver.Size
		cx := driver.NewNativeContext(func(string, any) {}, func(s driver.Size) {
			sizes = append(sizes, s)
		})
		bar := newTabBar(cx).(*tabBar)
		defer bar.Close()

		detachedFit := objc.Send[apple.CGSize](bar.bar, sel("sizeThatFits:"), apple.CGSize{Width: defaultTabBarWidth}).Height
		if detachedFit <= 0 {
			detachedFit = defaultTabBarHeight
		}
		if len(sizes) != 1 || math.Abs(float64(sizes[0].Height)-detachedFit) > 0.01 {
			t.Fatalf("initial detached sizes = %v, want single base height %v without keyWindow safe area", sizes, detachedFit)
		}
		if sizes[0].Width != 0 {
			t.Fatalf("initial width = %v, want 0", sizes[0].Width)
		}

		// Calling layoutSubviews while detached does not emit duplicate sizes.
		bar.bar.Send(sel("layoutSubviews"))
		if len(sizes) != 1 {
			t.Fatalf("detached layoutSubviews reported extra sizes: %v", sizes)
		}

		winBounds := objc.Send[apple.CGRect](window, selBounds)
		winInsets := objc.Send[edgeInsets](window, sel("safeAreaInsets"))
		if winBounds.Size.Width <= 0 || winBounds.Size.Height <= 0 {
			return
		}

		container := objc.ID(apple.Class("UIView")).Send(selNew)
		defer func() {
			bar.bar.Send(selRemoveFromSuperview)
			container.Send(selRemoveFromSuperview)
			container.Send(selRelease)
		}()

		w := winBounds.Size.Width
		container.Send(selSetFrame, apple.Rect(0, 60, w, detachedFit))
		bar.bar.Send(selSetFrame, apple.Rect(0, 0, w, detachedFit))
		container.Send(selAddSubview, bar.bar)
		window.Send(selAddSubview, container)
		window.Send(sel("layoutIfNeeded"))

		// Repeated layout at the same top placement must not emit redundant sizes.
		countAfterTop := len(sizes)
		bar.bar.Send(sel("layoutSubviews"))
		if len(sizes) != countAfterTop {
			t.Fatalf("unchanged top layoutSubviews emitted extra sizes: %v", sizes)
		}
		fitNow := func() float64 {
			return objc.Send[apple.CGSize](bar.bar, sel("sizeThatFits:"), apple.CGSize{Width: w}).Height
		}
		topFit := fitNow()
		if got := sizes[len(sizes)-1].Height; math.Abs(float64(got)-topFit) > 0.51 {
			t.Fatalf("top placement height = %v, want UIKit's %v (sizes=%v)", got, topFit, sizes)
		}

		if winInsets.Bottom <= 0 {
			return
		}

		// Move ancestor container to the bottom of the window so the bar overlaps the bottom safe area.
		container.Send(selSetFrame, apple.Rect(0, winBounds.Size.Height-detachedFit, w, detachedFit))
		window.Send(sel("layoutIfNeeded"))
		// A classic bar's sizeThatFits: adds the bottom safe area it overlaps; iOS 26's floating bar keeps one height at every placement (83 points on an iPhone, detached too), its glass platter sitting above the home indicator either way. The reported height follows whichever UIKit answers.
		bottomFit := fitNow()
		if bottomFit > topFit+0.51 && math.Abs(bottomFit-(topFit+winInsets.Bottom)) > 0.51 {
			t.Fatalf("UIKit's bottom fit = %v, want the top fit %v plus the %v bottom safe area", bottomFit, topFit, winInsets.Bottom)
		}
		bottomHeight := sizes[len(sizes)-1].Height
		if math.Abs(float64(bottomHeight)-bottomFit) > 0.51 {
			t.Fatalf("bottom placement height = %v, want UIKit's %v (sizes=%v)", bottomHeight, bottomFit, sizes)
		}

		// Resize bar to its reported bottom height: steady state must not re-emit.
		countAfterBottom := len(sizes)
		container.Send(selSetFrame, apple.Rect(0, winBounds.Size.Height-float64(bottomHeight), w, float64(bottomHeight)))
		bar.bar.Send(selSetFrame, apple.Rect(0, 0, w, float64(bottomHeight)))
		window.Send(sel("layoutIfNeeded"))
		if len(sizes) != countAfterBottom {
			t.Fatalf("steady bottom layout emitted extra sizes: %v", sizes)
		}

		// Move ancestor back to Top: 60: height must shrink back to base height.
		container.Send(selSetFrame, apple.Rect(0, 60, w, float64(bottomHeight)))
		window.Send(sel("layoutIfNeeded"))
		restored := sizes[len(sizes)-1].Height
		if math.Abs(float64(restored)-topFit) > 0.51 {
			t.Fatalf("restored top placement height = %v, want %v (sizes=%v)", restored, topFit, sizes)
		}
	})
}

// UIKit lays the titles out in both of its layers, the selected tab's and the others', whatever sizes the layout gives the bar before its real one: the unselected titles of a bar it once laid out without a size stay at no width.
func TestTabBarKeepsTitlesThroughEmptyBounds(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sizes []apple.CGSize
	}{
		{"mounted", []apple.CGSize{{}, {Width: 402}, {Width: 402, Height: 83}}},
		{"collapsed and back", []apple.CGSize{{Width: 402, Height: 83}, {}, {Width: 402, Height: 83}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bar *tabBar
			window := waitForKeyWindow(t)
			onMainSync(func() {
				bar = newTabBar(driver.NewNativeContext(func(string, any) {}, func(driver.Size) {})).(*tabBar)
				bar.SetProp("items", []any{
					map[string]any{"title": "Chat", "icon": "bubble.left"},
					map[string]any{"title": "Settings", "icon": "gear"},
				})
				bar.SetProp("selectedIndex", 0.0)
				window.Send(selAddSubview, bar.container)
			})
			defer onMainSync(func() {
				bar.container.Send(selRemoveFromSuperview)
				bar.Close()
			})
			for _, size := range tc.sizes {
				onMainSync(func() {
					bar.container.Send(selSetFrame, apple.CGRect{Size: size})
					window.Send(sel("layoutIfNeeded"))
					if b := objc.Send[apple.CGRect](bar.bar, selBounds).Size; b.Width <= 0 || b.Height <= 0 {
						t.Errorf("a container of %v gives the bar %v, want a size it can lay its titles out in", size, b)
					}
				})
			}
			for _, title := range []string{"Chat", "Settings"} {
				widths, need := TabTitleWidthsForTest(title)
				// The layers round a title's width a point apart.
				if len(widths) == 0 || need <= 0 || slices.Min(widths) < need-2 {
					t.Errorf("%q is laid out at widths %v, want about %v in each", title, widths, need)
				}
			}
		})
	}
}

func TestTabBarSVGTemplateImages(t *testing.T) {
	const (
		rectDoc   = `<svg viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="currentColor"/></svg>`
		circleDoc = `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" fill="currentColor"/></svg>`
	)
	draw := func(doc string) *driver.Drawing {
		svg, err := driver.ParseSVG([]byte(doc))
		if err != nil {
			t.Fatal(err)
		}
		d := &driver.Drawing{}
		svg.Draw(d, driver.Size{Width: tabBarIconPoints, Height: tabBarIconPoints}, driver.RGB(0xffffff))
		return d
	}

	onMainSync(func() {
		bar := &tabBar{bar: objc.ID(apple.Class("UITabBar")).Send(selNew), selected: 0}
		defer bar.bar.Send(selRelease)

		items := func(title, doc string) []any {
			return []any{
				map[string]any{"title": title, "drawing": draw(doc)},
				map[string]any{"title": "Fallback", "icon": "android:ic_menu_search", "drawing": draw(doc)},
				map[string]any{"title": "Symbol", "icon": "house", "drawing": draw(doc)},
			}
		}
		bar.SetProp("items", items("Home", rectDoc))
		if len(bar.items) != 3 {
			t.Fatalf("items = %d, want 3", len(bar.items))
		}
		wantScale := bar.displayScale()
		for i := range 2 {
			img := bar.items[i].Send(sel("image"))
			if img == 0 {
				t.Fatalf("tab %d has nil image", i)
			}
			if mode := objc.Send[int](img, sel("renderingMode")); mode != uiImageRenderingModeAlwaysTemplate {
				t.Errorf("tab %d renderingMode = %d, want AlwaysTemplate (%d)", i, mode, uiImageRenderingModeAlwaysTemplate)
			}
			if scale := objc.Send[float64](img, sel("scale")); scale != wantScale {
				t.Errorf("tab %d scale = %v, want %v", i, scale, wantScale)
			}
			if sz := objc.Send[apple.CGSize](img, sel("size")); sz.Width != tabBarIconPoints || sz.Height != tabBarIconPoints {
				t.Errorf("tab %d size = %+v, want %dx%d", i, sz, tabBarIconPoints, tabBarIconPoints)
			}
			if apple.MsgBool(img, sel("isSymbolImage")) {
				t.Errorf("tab %d unexpectedly resolved as an SF Symbol", i)
			}
		}
		symImg := bar.items[2].Send(sel("image"))
		if symImg == 0 || !apple.MsgBool(symImg, sel("isSymbolImage")) {
			t.Errorf("tab 2 did not preserve SF Symbol precedence")
		}

		// Retitling with a freshly drawn identical SVG preserves UIKit item identities.
		before := slices.Clone(bar.items)
		firstImg := before[0].Send(sel("image"))
		bar.SetProp("items", items("Accueil", rectDoc))
		if !slices.Equal(before, bar.items) {
			t.Errorf("UIKit item identities changed when only the title changed")
		}
		if title := apple.GoString(bar.items[0].Send(sel("title"))); title != "Accueil" {
			t.Errorf("retitled tab 0 = %q, want Accueil", title)
		}
		if label := apple.GoString(bar.items[0].Send(sel("accessibilityLabel"))); label != "Accueil" {
			t.Errorf("retitled tab 0 accessibility label = %q, want Accueil", label)
		}

		// Changing the SVG replaces the UIKit items with the new template image.
		bar.SetProp("items", items("Accueil", circleDoc))
		if slices.Equal(before, bar.items) {
			t.Errorf("UIKit items were not rebuilt when the SVG changed")
		}
		if nextImg := bar.items[0].Send(sel("image")); nextImg == 0 || nextImg == firstImg {
			t.Errorf("SVG update did not produce a new template image")
		}
	})
}

// An icon color that comes, changes and goes updates the UIKit items in place, keeping the selection and badges, and the rail's buttons show the same images.
func TestTabBarIconColorUpdatesInPlace(t *testing.T) {
	svg, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	onMainSync(func() {
		bar := newTabBar(driver.NewNativeContext(func(string, any) {}, func(driver.Size) {})).(*tabBar)
		defer bar.Close()
		items := func(c driver.Color) []any {
			d := &driver.Drawing{}
			svg.Draw(d, driver.Size{Width: tabBarIconPoints, Height: tabBarIconPoints}, driver.RGB(0xffffff))
			list := []any{
				map[string]any{"title": "Symbol", "icon": "house"},
				map[string]any{"title": "SVG", "drawing": d},
				map[string]any{"title": "Plain", "icon": "gear"},
			}
			if c != 0 {
				for _, it := range list[:2] {
					it.(map[string]any)["iconColor"] = float64(c)
				}
			}
			return list
		}
		bar.SetProp("items", items(0))
		bar.SetProp("selectedIndex", 1.0)
		bar.SetProp("badges", driver.TabBadges{Items: []driver.TabBadge{{Text: "3"}, {Dot: true}, {}}, Language: "en"})
		bar.SetProp("edge", "leading")
		before, buttons := slices.Clone(bar.items), slices.Clone(bar.buttons)
		images := func() (all [3]objc.ID) {
			for i, it := range bar.items {
				all[i] = it.Send(sel("image"))
			}
			return all
		}
		last := images()
		mode := func(img objc.ID) int { return objc.Send[int](img, sel("renderingMode")) }
		for _, c := range []driver.Color{driver.RGB(0xff9500), driver.RGB(0x34c759), 0} {
			bar.SetProp("items", items(c))
			if !slices.Equal(before, bar.items) || !slices.Equal(buttons, bar.buttons) {
				t.Fatalf("color %#x rebuilt the bar", c)
			}
			if bar.bar.Send(sel("selectedItem")) != before[1] {
				t.Errorf("color %#x changed the selection", c)
			}
			for i, want := range []string{"3", " ", ""} {
				if got := apple.GoString(before[i].Send(sel("badgeValue"))); got != want {
					t.Errorf("color %#x: tab %d badge = %q, want %q", c, i, got, want)
				}
			}
			now := images()
			for i, img := range now {
				if original := mode(img) == uiImageRenderingModeAlwaysOriginal; original != (c != 0 && i < 2) {
					t.Errorf("color %#x: tab %d keeps its own color: %v", c, i, original)
				}
				if changed := img != last[i]; changed != (i < 2) {
					t.Errorf("color %#x: tab %d has a new image: %v", c, i, changed)
				}
				if before[i].Send(sel("selectedImage")) != img {
					t.Errorf("color %#x: tab %d shows another image while selected", c, i)
				}
				if shown := buttons[i].Send(sel("configuration")).Send(sel("image")); shown != img {
					t.Errorf("color %#x: the rail's tab %d shows another image", c, i)
				}
			}
			last = now
		}
	})
}

// TestTabBarStacksTitlesInNarrowColumn narrows and widens the bar in a window of the regular size class, as a column of an iPad does: titles stand under their icons only while they do not fit beside them.
func TestTabBarStacksTitlesInNarrowColumn(t *testing.T) {
	window := waitForKeyWindow(t)
	onMainSync(func() {
		if !objc.Send[bool](window, sel("respondsToSelector:"), sel("traitOverrides")) {
			t.Skip("views override traits since iOS 17")
		}
		host := objc.ID(apple.Class("UIView")).Send(selNew)
		defer host.Send(selRelease)
		host.Send(sel("traitOverrides")).Send(sel("setHorizontalSizeClass:"), sizeClassRegular)
		window.Send(selAddSubview, host)
		defer host.Send(selRemoveFromSuperview)
		bar := newTabBar(driver.NewNativeContext(func(string, any) {}, func(driver.Size) {})).(*tabBar)
		defer bar.Close()
		items := func(titles ...string) []any {
			list := make([]any, len(titles))
			for i, title := range titles {
				list[i] = map[string]any{"title": title, "icon": "house"}
			}
			return list
		}
		bar.SetProp("items", items("Team", "Activity", "Workspaces", "Hosts"))
		host.Send(selAddSubview, bar.container)
		defer bar.container.Send(selRemoveFromSuperview)
		check := func(step string, width float64, want int) {
			t.Helper()
			host.Send(selSetFrame, apple.Rect(0, 0, width, 83))
			bar.container.Send(selSetFrame, apple.Rect(0, 0, width, 83))
			window.Send(sel("layoutIfNeeded"))
			if got := objc.Send[int](bar.bar.Send(sel("traitCollection")), sel("horizontalSizeClass")); got != want {
				t.Errorf("%s: size class of a bar of %v points = %d, want %d", step, width, got, want)
			}
		}
		check("wide", 834, sizeClassRegular)
		check("narrowed", 240, sizeClassCompact)
		check("widened", 834, sizeClassRegular)
		check("narrowed again", 240, sizeClassCompact)
		bar.SetProp("items", items("Team", "Hosts"))
		check("fewer tabs", 240, sizeClassRegular)
	})
}
