//go:build windows && (amd64 || arm64)

package ffi

import "unsafe"

// Callbacks whose arguments are not one word each on 386: floats, 64-bit
// integers and structs by value. amd64 and arm64 take them typed through
// c0; 386 reassembles them from the words syscall.NewCallback reads
// (callbacks_words_386.go).

// monoTransformSetOutputBoundsCB is IMFTransform::SetOutputBounds.
//
//c0:callback target=monoTransformSetOutputBounds
type monoTransformSetOutputBoundsCB func(t uintptr, lower int64, upper int64) uintptr

// MonoTransformSetOutputBounds makes fn what its callback calls and returns the callback's address.
func MonoTransformSetOutputBounds(fn func(unsafe.Pointer, int64, int64) uintptr) uintptr {
	monoTransformSetOutputBoundsFn = fn
	return monoTransformSetOutputBoundsCBAddr()
}

// wasapiNotifyPropertyValueChangedCB is IMMNotificationClient::OnPropertyValueChanged, whose 20-byte PROPERTYKEY amd64 and arm64 pass by pointer.
//
//c0:callback target=wasapiNotifyPropertyValueChanged
type wasapiNotifyPropertyValueChangedCB func(n uintptr, id uintptr, key uintptr) uintptr

// WasapiNotifyPropertyValueChanged makes fn what its callback calls and returns the callback's address.
func WasapiNotifyPropertyValueChanged(fn func(unsafe.Pointer, *uint16, unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyPropertyValueChangedFn = fn
	return wasapiNotifyPropertyValueChangedCBAddr()
}

// dropDragEnterCB is IDropTarget::DragEnter.
//
//c0:callback target=dropDragEnter
type dropDragEnterCB func(t uintptr, data uintptr, keys uint32, pt Point, effect uintptr) uintptr

// DropDragEnter makes fn what its callback calls and returns the callback's address.
func DropDragEnter(fn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDragEnterFn = fn
	return dropDragEnterCBAddr()
}

// dropDragOverCB is IDropTarget::DragOver.
//
//c0:callback target=dropDragOver
type dropDragOverCB func(t uintptr, keys uint32, pt Point, effect uintptr) uintptr

// DropDragOver makes fn what its callback calls and returns the callback's address.
func DropDragOver(fn func(unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDragOverFn = fn
	return dropDragOverCBAddr()
}

// dropDropCB is IDropTarget::Drop.
//
//c0:callback target=dropDrop
type dropDropCB func(t uintptr, data uintptr, keys uint32, pt Point, effect uintptr) uintptr

// DropDrop makes fn what its callback calls and returns the callback's address.
func DropDrop(fn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDropFn = fn
	return dropDropCBAddr()
}

// textRendererDrawGlyphRunCB is The text renderer's IDWriteTextRenderer's DrawGlyphRun.
//
//c0:callback target=textRendererDrawGlyphRun
type textRendererDrawGlyphRunCB func(r uintptr, ctx uintptr, x float32, y float32, mode uint32, run uintptr, desc uintptr, effect uintptr) uintptr

// TextRendererDrawGlyphRun makes fn what its callback calls and returns the callback's address.
func TextRendererDrawGlyphRun(fn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	textRendererDrawGlyphRunFn = fn
	return textRendererDrawGlyphRunCBAddr()
}

// textRendererDrawLineCB is The text renderer's IDWriteTextRenderer's DrawUnderline and DrawStrikethrough.
//
//c0:callback target=textRendererDrawLine
type textRendererDrawLineCB func(r uintptr, ctx uintptr, x float32, y float32, line uintptr, effect uintptr) uintptr

// TextRendererDrawLine makes fn what its callback calls and returns the callback's address.
func TextRendererDrawLine(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr) uintptr {
	textRendererDrawLineFn = fn
	return textRendererDrawLineCBAddr()
}

// textRendererDrawInlineObjectCB is The text renderer's IDWriteTextRenderer's DrawInlineObject.
//
//c0:callback target=textRendererDrawInlineObject
type textRendererDrawInlineObjectCB func(r uintptr, ctx uintptr, x float32, y float32, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr

// TextRendererDrawInlineObject makes fn what its callback calls and returns the callback's address.
func TextRendererDrawInlineObject(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr) uintptr {
	textRendererDrawInlineObjectFn = fn
	return textRendererDrawInlineObjectCBAddr()
}

// outlinerDrawGlyphRunCB is The outliner's IDWriteTextRenderer's DrawGlyphRun.
//
//c0:callback target=outlinerDrawGlyphRun
type outlinerDrawGlyphRunCB func(r uintptr, ctx uintptr, x float32, y float32, mode uint32, run uintptr, desc uintptr, effect uintptr) uintptr

// OutlinerDrawGlyphRun makes fn what its callback calls and returns the callback's address.
func OutlinerDrawGlyphRun(fn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	outlinerDrawGlyphRunFn = fn
	return outlinerDrawGlyphRunCBAddr()
}

// outlinerDrawLineCB is The outliner's IDWriteTextRenderer's DrawUnderline and DrawStrikethrough.
//
//c0:callback target=outlinerDrawLine
type outlinerDrawLineCB func(r uintptr, ctx uintptr, x float32, y float32, line uintptr, effect uintptr) uintptr

// OutlinerDrawLine makes fn what its callback calls and returns the callback's address.
func OutlinerDrawLine(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr) uintptr {
	outlinerDrawLineFn = fn
	return outlinerDrawLineCBAddr()
}

// outlinerDrawInlineObjectCB is The outliner's IDWriteTextRenderer's DrawInlineObject.
//
//c0:callback target=outlinerDrawInlineObject
type outlinerDrawInlineObjectCB func(r uintptr, ctx uintptr, x float32, y float32, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr

// OutlinerDrawInlineObject makes fn what its callback calls and returns the callback's address.
func OutlinerDrawInlineObject(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr) uintptr {
	outlinerDrawInlineObjectFn = fn
	return outlinerDrawInlineObjectCBAddr()
}

// uiaElementProviderFromPointCB is IRawElementProviderFragmentRoot::ElementProviderFromPoint.
//
//c0:callback target=uiaElementProviderFromPoint
type uiaElementProviderFromPointCB func(i uintptr, x float64, y float64, out uintptr) uintptr

// UIAElementProviderFromPoint makes fn what its callback calls and returns the callback's address.
func UIAElementProviderFromPoint(fn func(unsafe.Pointer, float64, float64, *unsafe.Pointer) uintptr) uintptr {
	uiaElementProviderFromPointFn = fn
	return uiaElementProviderFromPointCBAddr()
}

// uiaSetRangeValueCB is IRangeValueProvider::SetValue.
//
//c0:callback target=uiaSetRangeValue
type uiaSetRangeValueCB func(i uintptr, value float64) uintptr

// UIASetRangeValue makes fn what its callback calls and returns the callback's address.
func UIASetRangeValue(fn func(unsafe.Pointer, float64) uintptr) uintptr {
	uiaSetRangeValueFn = fn
	return uiaSetRangeValueCBAddr()
}

// uiaTextRangeFromPointCB is ITextProvider::RangeFromPoint.
//
//c0:callback target=uiaTextRangeFromPoint
type uiaTextRangeFromPointCB func(t uintptr, pt UiaPoint, out uintptr) uintptr

// UIATextRangeFromPoint makes fn what its callback calls and returns the callback's address.
func UIATextRangeFromPoint(fn func(unsafe.Pointer, UiaPoint, *unsafe.Pointer) uintptr) uintptr {
	uiaTextRangeFromPointFn = fn
	return uiaTextRangeFromPointCBAddr()
}

// uiaTextFindAttributeCB is ITextRangeProvider::FindAttribute, whose
// VARIANT amd64 and arm64 pass by pointer.
//
//c0:callback target=uiaTextFindAttribute
type uiaTextFindAttributeCB func(t uintptr, id int32, val uintptr, backward int32, out uintptr) uintptr

// UIATextFindAttribute makes fn what its callback calls and returns the callback's address.
func UIATextFindAttribute(fn func(unsafe.Pointer, int32, unsafe.Pointer, int32, *unsafe.Pointer) uintptr) uintptr {
	uiaTextFindAttributeFn = fn
	return uiaTextFindAttributeCBAddr()
}

// ignoredPropertyValueChangedCB is IMMNotificationClient::OnPropertyValueChanged for a notifier that ignores it, such as packages voice's and microphone's, whose 20-byte PROPERTYKEY amd64 and arm64 pass by pointer.
//
//c0:callback target=ignoredPropertyValueChanged
type ignoredPropertyValueChangedCB func(n uintptr, id uintptr, key uintptr) uintptr

func ignoredPropertyValueChanged(n uintptr, id uintptr, key uintptr) uintptr { return 0 }

// IgnoredPropertyValueChanged returns the address of an IMMNotificationClient::OnPropertyValueChanged that returns S_OK and does nothing else.
func IgnoredPropertyValueChanged() uintptr { return ignoredPropertyValueChangedCBAddr() }
