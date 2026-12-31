package nsgotest

import (
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// sizeSystemControl has a system button, segmented control or progress bar ask for about the size UIKit gives it, as its component does on a device, so a headless test sees one whose style leaves its size open.
func (a *App) sizeSystemControl(v *View) {
	var size driver.Size
	const letter = 9
	switch v.Component {
	case driver.ButtonComponent:
		title, _ := v.NativeProps["title"].(string)
		size = driver.Size{Width: driver.Points(24 + letter*utf8.RuneCountInString(title)), Height: 34}
		if flush, _ := v.NativeProps["flushEnd"].(bool); flush {
			size.Width -= 12
		}
		if v.NativeProps["icon"] != nil || v.NativeProps["symbol"] != nil {
			size.Width += 22
		}
	case driver.SegmentedComponent:
		items, _ := v.NativeProps["items"].([]driver.SegmentItem)
		size.Height = 32
		for _, s := range items {
			size.Width += driver.Points(24 + letter*utf8.RuneCountInString(s.Title))
		}
	case driver.ProgressComponent:
		size.Height = 4
	default:
		return
	}
	if size != v.systemSize {
		v.systemSize = size
		a.post(driver.Event{Kind: driver.EventNativeSize, ID: v.ID, Size: size})
	}
}
