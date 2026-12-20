//go:build ios

package ios

import (
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A custom editor's field (core.Input.AccessibilityDocument) holds only what the keyboard needs, so VoiceOver reads the editor's document instead: the field's value is the document's text, its selection the document's, and its frame the editor's. Ranged reads, a range's text and bounds, go to a hidden text view mirroring the document (accessibilityTextInputResponder), never to the field's own UITextInput, which the keyboard uses; its rects come from the texts that show each range, as the document's runs say.

var (
	classDocumentMirror objc.Class
	// mirrors maps a mirror to the field's view it stands for.
	mirrors = map[objc.ID]*view{}
)

// editorDocument is the document v's field reports, or nil for none or a masked field.
func (v *view) editorDocument() *driver.AccessibilityDocument {
	if v == nil || v.input == nil || v.input.fs.Config.Masked {
		return nil
	}
	return v.viewProps().Document
}

// documentAccess are the field's answers for a document, added to editorAccess.
func documentAccess() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("accessibilityAttributedValue"), Fn: func(self objc.ID, cmd objc.SEL) objc.ID {
			if d := views[self].editorDocument(); d != nil {
				return objc.ID(apple.Class("NSAttributedString")).Send(selAlloc).Send(sel("initWithString:"), apple.NSString(d.Text)).Send(sel("autorelease"))
			}
			return apple.SendSuper[objc.ID](self, cmd)
		}},
		{Cmd: sel("accessibilityFrame"), Fn: func(self objc.ID, cmd objc.SEL) apple.CGRect {
			if v := views[self]; v.editorDocument() != nil && v.up != nil && v.up.native != 0 {
				up := v.up.native
				if r, ok := screenRect(up, objc.Send[apple.CGRect](up, selBounds)); ok {
					return r
				}
			}
			return apple.SendSuper[apple.CGRect](self, cmd)
		}},
		{Cmd: sel("accessibilityTextInputResponder"), Fn: func(self objc.ID, cmd objc.SEL) objc.ID {
			v := views[self]
			d := v.editorDocument()
			if d == nil {
				return apple.SendSuper[objc.ID](self, cmd)
			}
			return v.documentMirror(d)
		}},
		// UIKit's accessibility reads the selection here, from the view's own, which the keyboard's editing needs: this private method answers the document's instead.
		{Cmd: sel("_accessibilitySelectedTextRange"), Fn: func(self objc.ID, cmd objc.SEL) apple.NSRange {
			if d := views[self].editorDocument(); d != nil {
				a, b := documentSelection(d)
				return apple.NSRange{Location: uint(a), Length: uint(b - a)}
			}
			super := objc.ID(self.Send(sel("class"))).Send(sel("superclass"))
			if objc.Send[bool](super, sel("instancesRespondToSelector:"), cmd) {
				return apple.SendSuper[apple.NSRange](self, cmd)
			}
			return ownSelection(self)
		}},
	}
}

// documentSelection is d's selection, ordered and within its text.
func documentSelection(d *driver.AccessibilityDocument) (int, int) {
	n := driver.UTF16Len(d.Text)
	a, b := min(max(d.Selection.Start, 0), n), min(max(d.Selection.End, 0), n)
	return min(a, b), max(a, b)
}

// ownSelection is a text input's selection, in UTF-16 units.
func ownSelection(input objc.ID) apple.NSRange {
	r := input.Send(sel("selectedTextRange"))
	if r == 0 {
		return apple.NSRange{}
	}
	start := input.Send(sel("beginningOfDocument"))
	a := objc.Send[int](input, sel("offsetFromPosition:toPosition:"), start, r.Send(sel("start")))
	b := objc.Send[int](input, sel("offsetFromPosition:toPosition:"), start, r.Send(sel("end")))
	return apple.NSRange{Location: uint(max(a, 0)), Length: uint(max(b-a, 0))}
}

// screenRect is r, in native's coordinates, on the screen.
func screenRect(native objc.ID, r apple.CGRect) (apple.CGRect, bool) {
	w := native.Send(sel("window"))
	if w == 0 {
		return apple.CGRect{}, false
	}
	space := w.Send(sel("screen")).Send(sel("coordinateSpace"))
	return objc.Send[apple.CGRect](native, sel("convertRect:toCoordinateSpace:"), r, space), true
}

// documentMirror is v's hidden text view holding d's text and selection, made on first use.
func (v *view) documentMirror(d *driver.AccessibilityDocument) objc.ID {
	if classDocumentMirror == 0 {
		classDocumentMirror = register("NsgoDocumentMirror", apple.Class("UITextView"), nil, []objc.MethodDef{
			{Cmd: sel("textInputView"), Fn: func(self objc.ID, cmd objc.SEL) objc.ID {
				if v := mirrors[self]; v != nil && v.input != nil && v.input.field != 0 {
					return v.input.field
				}
				return apple.SendSuper[objc.ID](self, cmd)
			}},
			{Cmd: sel("selectionRectsForRange:"), Fn: func(self objc.ID, _ objc.SEL, r objc.ID) objc.ID {
				array := objc.ID(apple.Class("NSMutableArray")).Send(selNew).Send(sel("autorelease"))
				rects := mirrorRects(self, r)
				for i, rect := range rects {
					sr := objc.ID(classSelectionRect).Send(selNew)
					selectionRects[sr] = selectionRect{rect: rect, start: i == 0, end: i == len(rects)-1}
					array.Send(sel("addObject:"), sr)
					sr.Send(selRelease)
				}
				return array
			}},
			{Cmd: sel("firstRectForRange:"), Fn: func(self objc.ID, _ objc.SEL, r objc.ID) apple.CGRect {
				if rects := mirrorRects(self, r); len(rects) > 0 {
					return rects[0]
				}
				return apple.Rect(math.Inf(1), math.Inf(1), 0, 0) // CGRectNull
			}},
			{Cmd: sel("dealloc"), Fn: func(self objc.ID, cmd objc.SEL) {
				delete(mirrors, self)
				apple.Super(self, cmd)
			}},
		})
	}
	in := v.input
	if in.mirror == 0 {
		in.mirror = objc.ID(classDocumentMirror).Send(selAlloc).Send(sel("initWithFrame:"), apple.CGRect{})
		mirrors[in.mirror] = v
	}
	m := in.mirror
	if in.mirrored != d.Text || objc.Send[int](m.Send(sel("text")), sel("length")) != driver.UTF16Len(d.Text) {
		m.Send(sel("setText:"), apple.NSString(d.Text))
		in.mirrored = d.Text
	}
	a, b := documentSelection(d)
	m.Send(sel("setSelectedRange:"), apple.NSRange{Location: uint(a), Length: uint(b - a)})
	return m
}

// dropMirror releases v's document mirror.
func (in *input) dropMirror() {
	if in.mirror != 0 {
		delete(mirrors, in.mirror)
		in.mirror.Send(selRelease)
		in.mirror, in.mirrored = 0, ""
	}
}

// mirrorRects are the boxes where the mirror's range r shows, in its field's coordinates.
func mirrorRects(mirror, r objc.ID) []apple.CGRect {
	v := mirrors[mirror]
	d := v.editorDocument()
	if d == nil || r == 0 || v.input.field == 0 {
		return nil
	}
	start := mirror.Send(sel("beginningOfDocument"))
	a := objc.Send[int](mirror, sel("offsetFromPosition:toPosition:"), start, r.Send(sel("start")))
	b := objc.Send[int](mirror, sel("offsetFromPosition:toPosition:"), start, r.Send(sel("end")))
	return v.documentRects(d, driver.TextRange{Start: a, End: b}, v.input.field)
}

// documentRects are the boxes where d's range r shows, in to's coordinates: each line of each text that shows it, or the whole of another view.
func (v *view) documentRects(d *driver.AccessibilityDocument, r driver.TextRange, to objc.ID) []apple.CGRect {
	var out []apple.CGRect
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
			boxes = append(boxes, objc.Send[apple.CGRect](t.native, selBounds))
		}
		for _, b := range boxes {
			out = append(out, objc.Send[apple.CGRect](to, sel("convertRect:fromView:"), b, t.native))
		}
	}
	return out
}
