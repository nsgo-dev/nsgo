//go:build ios && nsgotest

package ios

import (
	"cmp"
	"slices"
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// MenuButtonForTest describes the menu button over the view testID names: its menu's titles in order, "-" between sections, whether a tap opens the menu, whether the menu keeps its order wherever it opens, and whether the button is frontmost over the view's content; ok is false when the view has no menu button.
func MenuButtonForTest(testID string) (titles []string, primary, fixed, front, ok bool) {
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.menuButton == 0 || v.viewProps().TestID != testID {
				continue
			}
			b := v.menuButton
			ok = true
			primary = objc.Send[bool](b, sel("showsMenuAsPrimaryAction"))
			fixed = objc.Send[int](b, sel("preferredMenuElementOrder")) == menuElementOrderFixed
			subviews := b.Send(sel("superview")).Send(sel("subviews"))
			n := objc.Send[uint](subviews, sel("count"))
			front = n > 0 && subviews.Send(sel("objectAtIndex:"), n-1) == b
			var walk func(menu objc.ID)
			walk = func(menu objc.ID) {
				apple.ForEach(menu.Send(sel("children")), func(el objc.ID) {
					if objc.Send[bool](el, sel("isKindOfClass:"), apple.Class("UIMenu")) &&
						objc.Send[uint](el, sel("options"))&menuOptionsDisplayInline != 0 {
						if len(titles) > 0 {
							titles = append(titles, "-")
						}
						walk(el)
						return
					}
					titles = append(titles, apple.GoString(el.Send(sel("title"))))
				})
			}
			walk(b.Send(sel("menu")))
			return
		}
	})
	return
}

// ShownMenuLabelsForTest returns the labels of the context menu UIKit shows, top to bottom on the screen.
func ShownMenuLabelsForTest() []string {
	type label struct {
		text string
		y    float64
	}
	var found []label
	onMainSync(func() {
		var visit func(objc.ID, bool)
		visit = func(view objc.ID, menu bool) {
			if objc.Send[bool](view, sel("isHidden")) || objc.Send[float64](view, sel("alpha")) <= 0 {
				return
			}
			menu = menu || strings.Contains(apple.GoString(objc.ID(view.Class()).Send(sel("description"))), "ContextMenu")
			if menu && objc.Send[bool](view, sel("isKindOfClass:"), apple.Class("UILabel")) {
				if text := apple.GoString(view.Send(sel("text"))); text != "" {
					at := objc.Send[apple.CGRect](view, sel("convertRect:toView:"), objc.Send[apple.CGRect](view, selBounds), objc.ID(0))
					found = append(found, label{text, float64(at.Origin.Y)})
				}
			}
			apple.ForEach(view.Send(sel("subviews")), func(child objc.ID) { visit(child, menu) })
		}
		app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
		apple.ForEach(app.Send(sel("windows")), func(window objc.ID) { visit(window, false) })
	})
	slices.SortStableFunc(found, func(a, b label) int { return cmp.Compare(a.y, b.y) })
	out := make([]string, len(found))
	for i, l := range found {
		out[i] = l.text
	}
	return out
}
