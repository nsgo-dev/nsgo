//go:build darwin && !ios

package macos

import (
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func (v *view) editorDocument() *driver.AccessibilityDocument {
	if v.input == nil || v.input.masked {
		return nil
	}
	return v.viewProps().Document
}

func axDocumentRange(start, end int) objc.ID {
	return objc.ID(apple.Class("NSValue")).Send(sel("valueWithRange:"), apple.NSRange{Location: uint(start), Length: uint(end - start)})
}

func documentAttribute(d *driver.AccessibilityDocument, name string) (objc.ID, bool) {
	t := apple.NSString(d.Text)
	length := int(t.Send(sel("length")))
	start := min(max(d.Selection.Start, 0), length)
	end := min(max(d.Selection.End, start), length)
	switch name {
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
		return t.Send(sel("substringWithRange:"), apple.NSRange{Location: uint(start), Length: uint(end - start)}), true
	case "AXInsertionPointLineNumber":
		return nsNumber(float64(strings.Count(d.Text[:driver.UTF16Offset(d.Text, start)], "\n"))), true
	}
	return 0, false
}

func (v *view) editorParameter(name string, arg objc.ID) objc.ID {
	d := v.editorDocument()
	switch name {
	case "AXLineForIndex":
		index := int(arg.Send(sel("integerValue")))
		if index < 0 || index > driver.UTF16Len(d.Text) {
			return 0
		}
		return nsNumber(float64(strings.Count(d.Text[:driver.UTF16Offset(d.Text, index)], "\n")))
	case "AXRangeForLine":
		index := int(arg.Send(sel("integerValue")))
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
		r := objc.Send[apple.NSRange](arg, sel("rangeValue"))
		text := apple.NSString(d.Text)
		size := uint(text.Send(sel("length")))
		if r.Location > size || r.Length > size-r.Location {
			return 0
		}
		if name == "AXStringForRange" {
			return text.Send(sel("substringWithRange:"), r)
		}
		if name == "AXAttributedStringForRange" {
			s := text.Send(sel("substringWithRange:"), r)
			return objc.ID(apple.Class("NSAttributedString")).Send(selAlloc).Send(sel("initWithString:"), s).Send(sel("autorelease"))
		}
		if v.up == nil || v.up.native == 0 {
			return 0
		}
		parent := v.up.native
		box := objc.Send[apple.CGRect](parent, sel("bounds"))
		if int(r.Location) == d.Selection.Start && int(r.Location+r.Length) == d.Selection.End && d.SelectionBounds.Size.Height > 0 {
			box = apple.BoundsRect(d.SelectionBounds)
		}
		rect := objc.Send[apple.CGRect](parent, sel("convertRect:toView:"), box, objc.ID(0))
		screen := objc.Send[apple.CGRect](parent.Send(selWindow), sel("convertRectToScreen:"), rect)
		return objc.ID(apple.Class("NSValue")).Send(sel("valueWithRect:"), screen)
	}
	return 0
}
