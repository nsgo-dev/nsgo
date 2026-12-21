//go:build ios && nsgotest

package ios

import (
	"cmp"
	"slices"
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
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
			primary = ffi.GetBool(b, sel("showsMenuAsPrimaryAction"))
			fixed = ffi.GetInt(b, sel("preferredMenuElementOrder")) == menuElementOrderFixed
			subviews := ffi.GetID(ffi.GetID(b, sel("superview")), sel("subviews"))
			n := ffi.GetUint(subviews, sel("count"))
			front = n > 0 && ffi.GetIDOfUint(subviews, sel("objectAtIndex:"), n-1) == b
			var walk func(menu objc.ID)
			walk = func(menu objc.ID) {
				apple.ForEach(ffi.GetID(menu, sel("children")), func(el objc.ID) {
					if ffi.GetBoolOfClass(el, sel("isKindOfClass:"), apple.Class("UIMenu")) &&
						ffi.GetUint(el, sel("options"))&menuOptionsDisplayInline != 0 {
						if len(titles) > 0 {
							titles = append(titles, "-")
						}
						walk(el)
						return
					}
					titles = append(titles, apple.GoString(ffi.GetID(el, sel("title"))))
				})
			}
			walk(ffi.GetID(b, sel("menu")))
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
			if ffi.GetBool(view, sel("isHidden")) || ffi.GetFloat(view, sel("alpha")) <= 0 {
				return
			}
			menu = menu || strings.Contains(apple.GoString(ffi.GetID(objc.ID(ffi.ClassOf(view)), sel("description"))), "ContextMenu")
			if menu && ffi.GetBoolOfClass(view, sel("isKindOfClass:"), apple.Class("UILabel")) {
				if text := apple.GoString(ffi.GetID(view, sel("text"))); text != "" {
					at := ffi.GetRectOfRectID(view, sel("convertRect:toView:"), ffi.GetRect(view, selBounds), objc.ID(0))
					found = append(found, label{text, float64(at.Origin.Y)})
				}
			}
			apple.ForEach(ffi.GetID(view, sel("subviews")), func(child objc.ID) { visit(child, menu) })
		}
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		apple.ForEach(ffi.GetID(app, sel("windows")), func(window objc.ID) { visit(window, false) })
	})
	slices.SortStableFunc(found, func(a, b label) int { return cmp.Compare(a.y, b.y) })
	out := make([]string, len(found))
	for i, l := range found {
		out[i] = l.text
	}
	return out
}
