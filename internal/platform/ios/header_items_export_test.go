//go:build ios && !tvos && nsgotest

package ios

import (
	"slices"
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// HeaderItemState is a bar button at the end of the shown screen's header: where the bar has its view, and whether it stands out of the shared glass.
type HeaderItemState struct {
	Item  uintptr
	Frame apple.CGRect
	Clear bool
}

// HeaderItems returns the bar buttons at the header's end, from its start, and the capsules the bar draws, both in the window.
func HeaderItems() (items []HeaderItemState, glass []apple.CGRect) {
	onMainSync(func() {
		for _, st := range runner.navs {
			st.bar.Send(sel("layoutIfNeeded"))
			window := func(n objc.ID) apple.CGRect {
				return objc.Send[apple.CGRect](n, sel("convertRect:toView:"), objc.Send[apple.CGRect](n, selBounds), objc.ID(0))
			}
			array := st.bar.Send(sel("topItem")).Send(sel("rightBarButtonItems"))
			for i := range objc.Send[uint](array, sel("count")) {
				it := array.Send(sel("objectAtIndex:"), i)
				items = append(items, HeaderItemState{Item: uintptr(it), Frame: window(it.Send(sel("customView"))), Clear: objc.Send[bool](it, sel("hidesSharedBackground"))})
			}
			slices.Reverse(items)
			var walk func(n objc.ID)
			walk = func(n objc.ID) {
				if strings.HasSuffix(apple.GoString(n.Send(sel("class")).Send(sel("description"))), "GlassInteractionView") {
					glass = append(glass, window(n))
				}
				subs := n.Send(sel("subviews"))
				for i := range objc.Send[uint](subs, sel("count")) {
					walk(subs.Send(sel("objectAtIndex:"), i))
				}
			}
			walk(st.bar)
		}
	})
	return items, glass
}
