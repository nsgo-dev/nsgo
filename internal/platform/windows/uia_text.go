//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func (in *textInput) uiaDocument() driver.AccessibilityDocument {
	if in.masked() {
		return driver.AccessibilityDocument{}
	}
	if in.v != nil && in.v.viewProps().Document != nil {
		return *in.v.viewProps().Document
	}
	return driver.AccessibilityDocument{Text: in.model.text, Selection: in.selectionUnits()}
}

func (in *textInput) uiaSelectionMoved() {
	if in.w == nil || in.v == nil || in.v.viewProps().Document != nil || in.masked() || in.w.uia == nil {
		return
	}
	if e := in.w.uia[uiaKey(in.v.id, 0)]; e != nil && uiaListening() {
		if sel := in.selectionUnits(); sel != in.uiaSelection {
			in.uiaSelection = sel
			ffi.UiaRaiseAutomationEvent(unsafe.Pointer(&e.simple), eventTextSelectionChanged)
		}
	}
}

func (w *window) uiaDocumentChanged(v *view, old *driver.AccessibilityDocument) {
	d := v.viewProps().Document
	e := w.uia[uiaKey(v.id, 0)]
	if d == nil || e == nil || v.field == nil || v.field.masked() || !uiaListening() {
		return
	}
	if old == nil || d.Text != old.Text {
		e.raiseString(propValueValue, "", d.Text)
		ffi.UiaRaiseAutomationEvent(unsafe.Pointer(&e.simple), eventTextChanged)
	}
	if old == nil || d.Selection != old.Selection {
		ffi.UiaRaiseAutomationEvent(unsafe.Pointer(&e.simple), eventTextSelectionChanged)
	}
}

const uiaBadArgument = 0x80070057

var uiaTextRangeFromChild [16]uintptr
var uiaTextRangeScrollIntoView [21]uintptr

func init() {
	pointSlot := ffi.UIATextRangeFromPoint(func(unsafe.Pointer, ffi.UiaPoint, *unsafe.Pointer) uintptr { return eNotImpl })
	attrSlot := ffi.UIATextFindAttribute(func(unsafe.Pointer, int32, unsafe.Pointer, int32, *unsafe.Pointer) uintptr { return eNotImpl })
	uiaTextRangeFromChild = [16]uintptr{
		ffi.UIAQueryInterface(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
			return uiaQueryInterface((*uiaIface)(a0), (*guid)(a1), a2)
		}), ffi.UIAAddRef(func(a0 unsafe.Pointer) uintptr { return uiaAddRef((*uiaIface)(a0)) }), ffi.UIARelease(func(a0 unsafe.Pointer) uintptr { return uiaRelease((*uiaIface)(a0)) }),
		ffi.UIATextSelection(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaTextSelection((*uiaIface)(a0), a1) }), ffi.UIATextVisible(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaTextVisible((*uiaIface)(a0), a1) }),
		ffi.UIATextRangeFromChild(func(_ unsafe.Pointer, child uintptr, _ unsafe.Pointer) uintptr { return uiaBadArgument }),
		pointSlot, ffi.UIATextDocument(func(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr {
			return uiaTextDocument((*uiaIface)(a0), (**uiaTextRange)(a1))
		}),
		ffi.UIATextSupportedTextSelection(func(_ unsafe.Pointer, out *int32) uintptr { *out = 1; return sOK }),
	}
	unsupported := ffi.Unsupported(func(_ unsafe.Pointer) uintptr { return eNotImpl })
	uiaTextRangeScrollIntoView = [21]uintptr{
		ffi.UIATextQuery(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
			return uiaTextQuery((*uiaTextRange)(a0), (*guid)(a1), a2)
		}), ffi.UIATextAddRef(func(a0 unsafe.Pointer) uintptr { return uiaTextAddRef((*uiaTextRange)(a0)) }), ffi.UIATextRelease(func(a0 unsafe.Pointer) uintptr { return uiaTextRelease((*uiaTextRange)(a0)) }),
		ffi.UIATextClone(func(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr {
			return uiaTextClone((*uiaTextRange)(a0), (**uiaTextRange)(a1))
		}), ffi.UIATextCompare(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *int32) uintptr {
			return uiaTextCompare((*uiaTextRange)(a0), (*uiaTextRange)(a1), a2)
		}), ffi.UIATextCompareEndpoints(func(a0 unsafe.Pointer, a1 uintptr, a2 unsafe.Pointer, a3 uintptr, a4 *int32) uintptr {
			return uiaTextCompareEndpoints((*uiaTextRange)(a0), a1, (*uiaTextRange)(a2), a3, a4)
		}),
		ffi.UIATextExpand(func(a0 unsafe.Pointer, a1 uintptr) uintptr { return uiaTextExpand((*uiaTextRange)(a0), a1) }), attrSlot, ffi.UIATextFind(func(a0 unsafe.Pointer, a1 *uint16, a2 int32, a3 int32, a4 unsafe.Pointer) uintptr {
			return uiaTextFind((*uiaTextRange)(a0), a1, a2, a3, (**uiaTextRange)(a4))
		}), ffi.UIATextAttribute(func(a0 unsafe.Pointer, a1 uintptr, a2 unsafe.Pointer) uintptr {
			return uiaTextAttribute((*uiaTextRange)(a0), a1, (*variant)(a2))
		}),
		ffi.UIATextBounds(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaTextBounds((*uiaTextRange)(a0), a1) }), ffi.UIATextEnclosing(func(a0 unsafe.Pointer, a1 *unsafe.Pointer) uintptr { return uiaTextEnclosing((*uiaTextRange)(a0), a1) }), ffi.UIATextRead(func(a0 unsafe.Pointer, a1 int32, a2 *uintptr) uintptr {
			return uiaTextRead((*uiaTextRange)(a0), a1, a2)
		}),
		ffi.UIATextMove(func(a0 unsafe.Pointer, a1 uintptr, a2 int32, a3 *int32) uintptr {
			return uiaTextMove((*uiaTextRange)(a0), a1, a2, a3)
		}), ffi.UIATextMoveEndpoint(func(a0 unsafe.Pointer, a1 uintptr, a2 uintptr, a3 int32, a4 *int32) uintptr {
			return uiaTextMoveEndpoint((*uiaTextRange)(a0), a1, a2, a3, a4)
		}), ffi.UIATextSetEndpoint(func(a0 unsafe.Pointer, a1 uintptr, a2 unsafe.Pointer, a3 uintptr) uintptr {
			return uiaTextSetEndpoint((*uiaTextRange)(a0), a1, (*uiaTextRange)(a2), a3)
		}),
		ffi.UIATextSelect(func(a0 unsafe.Pointer) uintptr { return uiaTextSelect((*uiaTextRange)(a0)) }), unsupported, unsupported,
		ffi.UIATextRangeScrollIntoView(func(_ unsafe.Pointer, align uintptr) uintptr { return eNotImpl }),
		ffi.UIATextRangeGetChildren(func(_ unsafe.Pointer, out *uintptr) uintptr { *out = 0; return sOK }),
	}
}

// Each range is a separate COM object. A client can hold it across keystrokes, masking or removal, so it resolves its provider and clamps its endpoints on each read.
type uiaTextRange struct {
	vtbl *[21]uintptr
	el   *uiaElement
	span driver.TextRange
}

// Guarded by uiaElementsMu, like uiaElements.
var uiaTextRanges = map[*uiaTextRange]uintptr{}

func newTextRange(e *uiaElement, span driver.TextRange) *uiaTextRange {
	r := &uiaTextRange{vtbl: &uiaTextRangeScrollIntoView, el: e, span: span}
	uiaTextAddRef(r)
	return r
}

func uiaTextAddRef(r *uiaTextRange) uintptr {
	uiaElementsMu.Lock()
	defer uiaElementsMu.Unlock()
	uiaTextRanges[r]++
	return uiaTextRanges[r]
}

func uiaTextRelease(r *uiaTextRange) uintptr {
	uiaElementsMu.Lock()
	defer uiaElementsMu.Unlock()
	n := uiaTextRanges[r] - 1
	if n == 0 {
		delete(uiaTextRanges, r)
	} else {
		uiaTextRanges[r] = n
	}
	return n
}

func uiaTextQuery(r *uiaTextRange, iid *guid, out *unsafe.Pointer) uintptr {
	if out == nil || iid == nil {
		return ePointer
	}
	*out = nil
	if *iid != iidUnknown && *iid != iidTextRangeProvider {
		return eNoInterface
	}
	*out = unsafe.Pointer(r)
	uiaTextAddRef(r)
	return sOK
}

func (e *uiaElement) textField() *textInput {
	v, ok := e.alive()
	if !ok || v == nil || v.field == nil || v.field.masked() {
		return nil
	}
	return v.field
}

func uiaTextSelection(i *uiaIface, out *uintptr) uintptr {
	in := i.el.textField()
	if in == nil {
		return uiaElementGone
	}
	return uiaTextArray(newTextRange(i.el, in.uiaDocument().Selection), out)
}

func uiaTextDocument(i *uiaIface, out **uiaTextRange) uintptr {
	in := i.el.textField()
	if in == nil {
		return uiaElementGone
	}
	*out = newTextRange(i.el, driver.TextRange{End: driver.UTF16Len(in.uiaDocument().Text)})
	return sOK
}

func uiaTextVisible(i *uiaIface, out *uintptr) uintptr {
	var r *uiaTextRange
	if hr := uiaTextDocument(i, &r); hr != sOK {
		return hr
	}
	return uiaTextArray(r, out)
}

func uiaTextArray(r *uiaTextRange, out *uintptr) uintptr {
	arr := ffi.SafeArrayCreateVector(vtUnknown, 0, 1)
	if arr == 0 {
		uiaTextRelease(r)
		return eOutOfMemory
	}
	var data **uiaTextRange
	if hr := ffi.SafeArrayAccessData(arr, unsafe.Pointer(&data)); hr != 0 {
		ffi.SafeArrayDestroy(arr)
		uiaTextRelease(r)
		return hr
	}
	*data = r
	ffi.SafeArrayUnaccessData(arr)
	*out = arr
	return sOK
}

func uiaTextBounds(r *uiaTextRange, out *uintptr) uintptr {
	in := r.el.textField()
	if in == nil {
		return uiaElementGone
	}
	boxes := []uiaRect{r.el.screenBounds()}
	if doc := in.v.viewProps().Document; doc != nil && in.v.parent != nil {
		boxes = r.el.w.documentRects(doc, r.span)
		if len(boxes) == 0 {
			boxes = []uiaRect{r.el.w.element(in.v.parent.id, 0).screenBounds()}
		}
	} else if rects := in.re.rangeRects(r.span.Start, r.span.End); len(rects) > 0 {
		// The field's own text, where RichEdit lays it out.
		at, _ := r.el.w.surfaceBounds(in.v)
		c := in.config.Content.Origin
		boxes = boxes[:0]
		for _, b := range rects {
			b.Origin.X += at.Origin.X + c.X
			b.Origin.Y += at.Origin.Y + c.Y
			boxes = append(boxes, r.el.w.screenRect(b))
		}
	}
	arr := ffi.SafeArrayCreateVector(vtR8, 0, uintptr(4*len(boxes)))
	if arr == 0 {
		return eOutOfMemory
	}
	var data *uiaRect
	if hr := ffi.SafeArrayAccessData(arr, unsafe.Pointer(&data)); hr != 0 {
		ffi.SafeArrayDestroy(arr)
		return hr
	}
	copy(unsafe.Slice(data, len(boxes)), boxes)
	ffi.SafeArrayUnaccessData(arr)
	*out = arr
	return sOK
}

// documentRects are the screen boxes where a custom editor's document shows its range r: each line of each text showing it, or the whole of another view; none when no run shows it.
func (w *window) documentRects(doc *driver.AccessibilityDocument, r driver.TextRange) []uiaRect {
	var out []uiaRect
	for _, p := range doc.Pieces(r) {
		t := w.view(p.View)
		if t == nil || t.deleted {
			continue
		}
		at, _ := w.surfaceBounds(t)
		var boxes []driver.Bounds
		if t.kind == driver.KindText && t.text != nil {
			boxes = driver.PieceRects(t.text, t.content, p)
		} else {
			boxes = []driver.Bounds{{Size: at.Size}}
		}
		for _, b := range boxes {
			b.Origin.X += at.Origin.X
			b.Origin.Y += at.Origin.Y
			out = append(out, w.screenRect(b))
		}
	}
	return out
}

func uiaTextEnclosing(r *uiaTextRange, out *unsafe.Pointer) uintptr {
	if r.el.textField() == nil {
		return uiaElementGone
	}
	r.el.addRef()
	*out = unsafe.Pointer(&r.el.simple)
	return sOK
}

func uiaTextSelect(r *uiaTextRange) uintptr {
	in := r.el.textField()
	if in == nil {
		return uiaElementGone
	}
	if in.v.viewProps().Document != nil {
		return eNotImpl
	}
	in.selectRange(r.span)
	return sOK
}

func uiaTextAttribute(r *uiaTextRange, id uintptr, out *variant) uintptr {
	in := r.el.textField()
	if in == nil {
		return uiaElementGone
	}
	*out = variant{}
	if id == 40015 {
		out.setBool(in.config.Readonly)
	}
	return sOK
}
