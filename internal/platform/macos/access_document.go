//go:build darwin && !ios

package macos

import (
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func (v *view) editorDocument() *driver.AccessibilityDocument {
	if v.input == nil || v.input.masked {
		return nil
	}
	return v.viewProps().Document
}

func axDocumentRange(start, end int) objc.ID {
	return ffi.GetIDOfRange(objc.ID(apple.Class("NSValue")), sel("valueWithRange:"), apple.NSRange{Location: uint(start), Length: uint(end - start)})
}

func documentAttribute(d *driver.AccessibilityDocument, name string) (objc.ID, bool) {
	t := apple.NSString(d.Text)
	length := int(ffi.GetID(t, sel("length")))
	start := min(max(d.Selection.Start, 0), length)
	end := min(max(d.Selection.End, start), length)
	switch name {
	case "AXRole":
		// A document has lines, as NSTextView's has: VoiceOver calls it a text area and reads it line by line.
		return apple.NSString("AXTextArea"), true
	case "AXRoleDescription":
		return axRoleDescription()(apple.NSString("AXTextArea"), 0), true
	case "AXValue":
		return t, true
	case "AXNumberOfCharacters":
		return nsNumber(float64(length)), true
	case "AXVisibleCharacterRange":
		return axDocumentRange(0, length), true
	case "AXSelectedTextRange":
		return axDocumentRange(start, end), true
	case "AXSelectedTextRanges":
		return nsArray([]objc.ID{axDocumentRange(start, end)}), true
	case "AXSelectedText":
		return ffi.GetIDOfRange(t, sel("substringWithRange:"), apple.NSRange{Location: uint(start), Length: uint(end - start)}), true
	case "AXInsertionPointLineNumber":
		return nsNumber(float64(strings.Count(d.Text[:driver.UTF16Offset(d.Text, start)], "\n"))), true
	}
	return 0, false
}

func (v *view) editorParameter(name string, arg objc.ID) objc.ID {
	d := v.editorDocument()
	switch name {
	case "AXLineForIndex":
		index := int(ffi.GetID(arg, sel("integerValue")))
		if index < 0 || index > driver.UTF16Len(d.Text) {
			return 0
		}
		return nsNumber(float64(strings.Count(d.Text[:driver.UTF16Offset(d.Text, index)], "\n")))
	case "AXRangeForLine":
		index := int(ffi.GetID(arg, sel("integerValue")))
		start := 0
		for line := range strings.SplitSeq(d.Text, "\n") {
			end := start + driver.UTF16Len(line)
			if index == 0 {
				return axDocumentRange(start, end)
			}
			index--
			start = end + 1
		}
	case "AXStringForRange", "AXAttributedStringForRange", "AXBoundsForRange":
		if arg == 0 {
			return 0
		}
		r := ffi.GetRange(arg, sel("rangeValue"))
		text := apple.NSString(d.Text)
		size := uint(ffi.GetID(text, sel("length")))
		if r.Location > size || r.Length > size-r.Location {
			return 0
		}
		if name == "AXStringForRange" {
			return ffi.GetIDOfRange(text, sel("substringWithRange:"), r)
		}
		if name == "AXAttributedStringForRange" {
			s := ffi.GetIDOfRange(text, sel("substringWithRange:"), r)
			return ffi.GetID(ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:"), s), sel("autorelease"))
		}
		if v.up == nil || v.up.native == 0 {
			return 0
		}
		parent := v.up.native
		rect, ok := v.documentRect(d, driver.TextRange{Start: int(r.Location), End: int(r.Location + r.Length)})
		if !ok {
			rect = ffi.GetRectOfRectID(parent, sel("convertRect:toView:"), ffi.GetRect(parent, sel("bounds")), objc.ID(0))
		}
		screen := ffi.GetRectOfRect(ffi.GetID(parent, selWindow), sel("convertRectToScreen:"), rect)
		return ffi.GetIDOfRect(objc.ID(apple.Class("NSValue")), sel("valueWithRect:"), screen)
	}
	return 0
}

// documentRect is the union of where the document's range r shows, in the window's coordinates; false when no run of the document shows it.
func (v *view) documentRect(d *driver.AccessibilityDocument, r driver.TextRange) (apple.CGRect, bool) {
	var out apple.CGRect
	found := false
	for _, p := range d.Pieces(r) {
		if v.surface == nil || int(p.View) >= len(v.surface.views) {
			continue
		}
		t := v.surface.views[p.View]
		if t == nil || t.native == 0 {
			continue
		}
		var boxes []apple.CGRect
		if t.layout != nil {
			for _, b := range driver.PieceRects(t.layout, t.box, p) {
				boxes = append(boxes, apple.BoundsRect(b))
			}
		} else {
			boxes = append(boxes, ffi.GetRect(t.native, sel("bounds")))
		}
		for _, b := range boxes {
			w := ffi.GetRectOfRectID(t.native, sel("convertRect:toView:"), b, objc.ID(0))
			if !found {
				out, found = w, true
				continue
			}
			out = unionRect(out, w)
		}
	}
	return out, found
}

func unionRect(a, b apple.CGRect) apple.CGRect {
	x0, y0 := min(a.Origin.X, b.Origin.X), min(a.Origin.Y, b.Origin.Y)
	x1, y1 := max(a.Origin.X+a.Size.Width, b.Origin.X+b.Size.Width), max(a.Origin.Y+a.Size.Height, b.Origin.Y+b.Size.Height)
	return apple.Rect(x0, y0, x1-x0, y1-y0)
}
