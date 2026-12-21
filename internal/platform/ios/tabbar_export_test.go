//go:build ios && nsgotest

package ios

import (
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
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
			badge = apple.GoString(ffi.GetID(it, sel("badgeValue")))
			value = apple.GoString(ffi.GetID(it, sel("accessibilityValue")))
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
			title = apple.GoString(ffi.GetID(it, sel("title")))
			label = apple.GoString(ffi.GetID(it, sel("accessibilityLabel")))
			selected = bar.bar != 0 && ffi.GetID(bar.bar, sel("selectedItem")) == it
			return
		}
	})
	return
}
