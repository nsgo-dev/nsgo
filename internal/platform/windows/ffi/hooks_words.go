//go:build windows

package ffi

import "unsafe"

// The targets of callbacks_words.go.

var monoTransformSetOutputBoundsFn func(unsafe.Pointer, int64, int64) uintptr

func monoTransformSetOutputBounds(t uintptr, lower int64, upper int64) uintptr {
	return monoTransformSetOutputBoundsFn(ptr(t), lower, upper)
}

var wasapiNotifyPropertyValueChangedFn func(unsafe.Pointer, *uint16, unsafe.Pointer) uintptr

func wasapiNotifyPropertyValueChanged(n uintptr, id uintptr, key uintptr) uintptr {
	return wasapiNotifyPropertyValueChangedFn(ptr(n), (*uint16)(ptr(id)), ptr(key))
}

var dropDragEnterFn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr

func dropDragEnter(t uintptr, data uintptr, keys uint32, pt Point, effect uintptr) uintptr {
	return dropDragEnterFn(ptr(t), ptr(data), keys, pt, (*uint32)(ptr(effect)))
}

var dropDragOverFn func(unsafe.Pointer, uint32, Point, *uint32) uintptr

func dropDragOver(t uintptr, keys uint32, pt Point, effect uintptr) uintptr {
	return dropDragOverFn(ptr(t), keys, pt, (*uint32)(ptr(effect)))
}

var dropDropFn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr

func dropDrop(t uintptr, data uintptr, keys uint32, pt Point, effect uintptr) uintptr {
	return dropDropFn(ptr(t), ptr(data), keys, pt, (*uint32)(ptr(effect)))
}

var textRendererDrawGlyphRunFn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr

func textRendererDrawGlyphRun(r uintptr, ctx uintptr, x float32, y float32, mode uint32, run uintptr, desc uintptr, effect uintptr) uintptr {
	return textRendererDrawGlyphRunFn(ptr(r), ptr(ctx), x, y, mode, ptr(run), ptr(desc), ptr(effect))
}

var textRendererDrawLineFn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr

func textRendererDrawLine(r uintptr, ctx uintptr, x float32, y float32, line uintptr, effect uintptr) uintptr {
	return textRendererDrawLineFn(ptr(r), ctx, x, y, line, effect)
}

var textRendererDrawInlineObjectFn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr

func textRendererDrawInlineObject(r uintptr, ctx uintptr, x float32, y float32, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr {
	return textRendererDrawInlineObjectFn(ptr(r), ctx, x, y, inline, sideways, rtl, effect)
}

var outlinerDrawGlyphRunFn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr

func outlinerDrawGlyphRun(r uintptr, ctx uintptr, x float32, y float32, mode uint32, run uintptr, desc uintptr, effect uintptr) uintptr {
	return outlinerDrawGlyphRunFn(ptr(r), ptr(ctx), x, y, mode, ptr(run), ptr(desc), ptr(effect))
}

var outlinerDrawLineFn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr

func outlinerDrawLine(r uintptr, ctx uintptr, x float32, y float32, line uintptr, effect uintptr) uintptr {
	return outlinerDrawLineFn(ptr(r), ctx, x, y, line, effect)
}

var outlinerDrawInlineObjectFn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr

func outlinerDrawInlineObject(r uintptr, ctx uintptr, x float32, y float32, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr {
	return outlinerDrawInlineObjectFn(ptr(r), ctx, x, y, inline, sideways, rtl, effect)
}

var uiaElementProviderFromPointFn func(unsafe.Pointer, float64, float64, *unsafe.Pointer) uintptr

func uiaElementProviderFromPoint(i uintptr, x float64, y float64, out uintptr) uintptr {
	return uiaElementProviderFromPointFn(ptr(i), x, y, (*unsafe.Pointer)(ptr(out)))
}

var uiaSetRangeValueFn func(unsafe.Pointer, float64) uintptr

func uiaSetRangeValue(i uintptr, value float64) uintptr {
	return uiaSetRangeValueFn(ptr(i), value)
}

var uiaTextRangeFromPointFn func(unsafe.Pointer, UiaPoint, *unsafe.Pointer) uintptr

func uiaTextRangeFromPoint(t uintptr, pt UiaPoint, out uintptr) uintptr {
	return uiaTextRangeFromPointFn(ptr(t), pt, (*unsafe.Pointer)(ptr(out)))
}

var uiaTextFindAttributeFn func(unsafe.Pointer, int32, unsafe.Pointer, int32, *unsafe.Pointer) uintptr

func uiaTextFindAttribute(t uintptr, id int32, val uintptr, backward int32, out uintptr) uintptr {
	return uiaTextFindAttributeFn(ptr(t), id, ptr(val), backward, (*unsafe.Pointer)(ptr(out)))
}
