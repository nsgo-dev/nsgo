//go:build ios && !tvos && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// ViewAccessibilityForTest reads a view's native label and reports whether the
// view is an accessibility element that none of its ancestors flatten or hide.
func ViewAccessibilityForTest(testID string) (label string, exposed, ok bool) {
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.viewProps().TestID != testID {
				continue
			}
			ok = true
			label = apple.GoString(ffi.GetID(v.native, sel("accessibilityLabel")))
			if !ffi.GetBool(v.native, sel("isAccessibilityElement")) {
				return
			}
			for p := v.native; p != 0; p = ffi.GetID(p, selSuperview) {
				if ffi.GetBool(p, sel("accessibilityElementsHidden")) ||
					(p != v.native && ffi.GetBool(p, sel("isAccessibilityElement"))) {
					return
				}
			}
			exposed = true
			return
		}
	})
	return
}

// DocumentAccessForTest reads a custom editor's field, as VoiceOver does, by its input's testID: its value, its selection, the boxes of the document's units from to to through the field's text input responder, and the frame of the view with textID, all in the field's coordinates.
func DocumentAccessForTest(testID, textID string, from, to int) (value string, selection [2]int, rects [][4]float64, text [4]float64, ok bool) {
	onMainSync(func() {
		var field, shown objc.ID
		for _, v := range runner.views {
			if v == nil {
				continue
			}
			switch v.viewProps().TestID {
			case testID:
				if v.input != nil {
					field = v.input.field
				}
			case textID:
				shown = v.native
			}
		}
		if field == 0 || shown == 0 {
			return
		}
		ok = true
		value = apple.GoString(ffi.GetID(field, sel("accessibilityValue")))
		r := ffi.GetRange(field, sel("_accessibilitySelectedTextRange"))
		selection = [2]int{int(r.Location), int(r.Location + r.Length)}
		m := ffi.GetID(field, sel("accessibilityTextInputResponder"))
		start := ffi.GetID(m, sel("beginningOfDocument"))
		a := ffi.GetIDOfIDInt(m, sel("positionFromPosition:offset:"), start, from)
		b := ffi.GetIDOfIDInt(m, sel("positionFromPosition:offset:"), start, to)
		list := ffi.GetIDOfID(m, sel("selectionRectsForRange:"), ffi.GetIDOfIDID(m, sel("textRangeFromPosition:toPosition:"), a, b))
		for i := range ffi.GetInt(list, sel("count")) {
			c := ffi.GetRect(ffi.GetIDOfInt(list, sel("objectAtIndex:"), i), sel("rect"))
			c = ffi.GetRectOfRectID(field, sel("convertRect:fromView:"), c, ffi.GetID(m, sel("textInputView")))
			rects = append(rects, [4]float64{c.Origin.X, c.Origin.Y, c.Size.Width, c.Size.Height})
		}
		f := ffi.GetRectOfRectID(field, sel("convertRect:fromView:"), ffi.GetRect(shown, selBounds), shown)
		text = [4]float64{f.Origin.X, f.Origin.Y, f.Size.Width, f.Size.Height}
	})
	return
}
