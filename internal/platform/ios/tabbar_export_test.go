//go:build ios && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TabBadgeForTest reads the tab's identity, badge and assigned accessibility value from UIKit.
func TabBadgeForTest(index int) (item uintptr, badge, value string) {
	onMainSync(func() {
		for _, bar := range tabBars {
			if index >= len(bar.items) {
				continue
			}
			it := bar.items[index]
			item = uintptr(it)
			badge = apple.GoString(it.Send(sel("badgeValue")))
			value = apple.GoString(it.Send(sel("accessibilityValue")))
			return
		}
	})
	return
}

// TabItemForTest reads the tab's identity, title, accessibility label and selection state from UIKit.
func TabItemForTest(index int) (item uintptr, title, label string, selected bool) {
	onMainSync(func() {
		for _, bar := range tabBars {
			if index >= len(bar.items) {
				continue
			}
			it := bar.items[index]
			item = uintptr(it)
			title = apple.GoString(it.Send(sel("title")))
			label = apple.GoString(it.Send(sel("accessibilityLabel")))
			selected = bar.bar != 0 && bar.bar.Send(sel("selectedItem")) == it
			return
		}
	})
	return
}

// TabTitleWidthsForTest returns the laid-out widths of the UILabels showing title in the one live bottom tab bar, one per layer UIKit draws the tab in, with the width the title needs, which is 0 while there is none.
func TabTitleWidthsForTest(title string) (widths []float64, need float64) {
	onMainSync(func() {
		label := objc.ID(apple.Class("UILabel"))
		var walk func(objc.ID)
		walk = func(v objc.ID) {
			if objc.Send[bool](v, selIsKindOf, label) && apple.GoString(v.Send(selText)) == title {
				widths = append(widths, objc.Send[apple.CGRect](v, selBounds).Size.Width)
				need = max(need, objc.Send[apple.CGSize](v, sel("intrinsicContentSize")).Width)
			}
			for _, sub := range subviews(v) {
				walk(sub)
			}
		}
		for bar, t := range tabBars {
			if t.edge == tabBarEdgeBottom {
				walk(bar)
			}
		}
	})
	return
}
