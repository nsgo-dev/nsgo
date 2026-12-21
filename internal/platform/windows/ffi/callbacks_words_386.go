//go:build windows

package ffi

import (
	"math"
	"syscall"
	"unsafe"
)

func MonoTransformSetOutputBounds(fn func(unsafe.Pointer, int64, int64) uintptr) uintptr {
	monoTransformSetOutputBoundsFn = fn
	return syscall.NewCallback(monoTransformSetOutputBoundsWords)
}

func monoTransformSetOutputBoundsWords(t unsafe.Pointer, lowerLo uintptr, lowerHi uintptr, upperLo uintptr, upperHi uintptr) uintptr {
	return monoTransformSetOutputBoundsFn(t, int64(uint64(lowerHi)<<32|uint64(lowerLo)), int64(uint64(upperHi)<<32|uint64(upperLo)))
}

func WasapiNotifyPropertyValueChanged(fn func(unsafe.Pointer, *uint16, unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyPropertyValueChangedFn = fn
	return syscall.NewCallback(wasapiNotifyPropertyValueChangedWords)
}

func wasapiNotifyPropertyValueChangedWords(n unsafe.Pointer, id *uint16, k0 uintptr, k1 uintptr, k2 uintptr, k3 uintptr, k4 uintptr) uintptr {
	return wasapiNotifyPropertyValueChangedFn(n, id, unsafe.Pointer(&[5]uintptr{k0, k1, k2, k3, k4}))
}

func DropDragEnter(fn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDragEnterFn = fn
	return syscall.NewCallback(dropDragEnterWords)
}

func dropDragEnterWords(t unsafe.Pointer, data unsafe.Pointer, keys uint32, x int32, y int32, effect *uint32) uintptr {
	return dropDragEnterFn(t, data, keys, Point{X: x, Y: y}, effect)
}

func DropDragOver(fn func(unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDragOverFn = fn
	return syscall.NewCallback(dropDragOverWords)
}

func dropDragOverWords(t unsafe.Pointer, keys uint32, x int32, y int32, effect *uint32) uintptr {
	return dropDragOverFn(t, keys, Point{X: x, Y: y}, effect)
}

func DropDrop(fn func(unsafe.Pointer, unsafe.Pointer, uint32, Point, *uint32) uintptr) uintptr {
	dropDropFn = fn
	return syscall.NewCallback(dropDropWords)
}

func dropDropWords(t unsafe.Pointer, data unsafe.Pointer, keys uint32, x int32, y int32, effect *uint32) uintptr {
	return dropDropFn(t, data, keys, Point{X: x, Y: y}, effect)
}

func TextRendererDrawGlyphRun(fn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	textRendererDrawGlyphRunFn = fn
	return syscall.NewCallback(textRendererDrawGlyphRunWords)
}

func textRendererDrawGlyphRunWords(r unsafe.Pointer, ctx unsafe.Pointer, x uintptr, y uintptr, mode uint32, run unsafe.Pointer, desc unsafe.Pointer, effect unsafe.Pointer) uintptr {
	return textRendererDrawGlyphRunFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), mode, run, desc, effect)
}

func TextRendererDrawLine(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr) uintptr {
	textRendererDrawLineFn = fn
	return syscall.NewCallback(textRendererDrawLineWords)
}

func textRendererDrawLineWords(r unsafe.Pointer, ctx uintptr, x uintptr, y uintptr, line uintptr, effect uintptr) uintptr {
	return textRendererDrawLineFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), line, effect)
}

func TextRendererDrawInlineObject(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr) uintptr {
	textRendererDrawInlineObjectFn = fn
	return syscall.NewCallback(textRendererDrawInlineObjectWords)
}

func textRendererDrawInlineObjectWords(r unsafe.Pointer, ctx uintptr, x uintptr, y uintptr, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr {
	return textRendererDrawInlineObjectFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), inline, sideways, rtl, effect)
}

func OutlinerDrawGlyphRun(fn func(unsafe.Pointer, unsafe.Pointer, float32, float32, uint32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	outlinerDrawGlyphRunFn = fn
	return syscall.NewCallback(outlinerDrawGlyphRunWords)
}

func outlinerDrawGlyphRunWords(r unsafe.Pointer, ctx unsafe.Pointer, x uintptr, y uintptr, mode uint32, run unsafe.Pointer, desc unsafe.Pointer, effect unsafe.Pointer) uintptr {
	return outlinerDrawGlyphRunFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), mode, run, desc, effect)
}

func OutlinerDrawLine(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr) uintptr {
	outlinerDrawLineFn = fn
	return syscall.NewCallback(outlinerDrawLineWords)
}

func outlinerDrawLineWords(r unsafe.Pointer, ctx uintptr, x uintptr, y uintptr, line uintptr, effect uintptr) uintptr {
	return outlinerDrawLineFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), line, effect)
}

func OutlinerDrawInlineObject(fn func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr) uintptr {
	outlinerDrawInlineObjectFn = fn
	return syscall.NewCallback(outlinerDrawInlineObjectWords)
}

func outlinerDrawInlineObjectWords(r unsafe.Pointer, ctx uintptr, x uintptr, y uintptr, inline uintptr, sideways int32, rtl int32, effect uintptr) uintptr {
	return outlinerDrawInlineObjectFn(r, ctx, math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y)), inline, sideways, rtl, effect)
}

func UIAElementProviderFromPoint(fn func(unsafe.Pointer, float64, float64, *unsafe.Pointer) uintptr) uintptr {
	uiaElementProviderFromPointFn = fn
	return syscall.NewCallback(uiaElementProviderFromPointWords)
}

func uiaElementProviderFromPointWords(i unsafe.Pointer, xLo uintptr, xHi uintptr, yLo uintptr, yHi uintptr, out *unsafe.Pointer) uintptr {
	return uiaElementProviderFromPointFn(i, math.Float64frombits(uint64(xHi)<<32|uint64(xLo)), math.Float64frombits(uint64(yHi)<<32|uint64(yLo)), out)
}

func UIASetRangeValue(fn func(unsafe.Pointer, float64) uintptr) uintptr {
	uiaSetRangeValueFn = fn
	return syscall.NewCallback(uiaSetRangeValueWords)
}

func uiaSetRangeValueWords(i unsafe.Pointer, lo uintptr, hi uintptr) uintptr {
	return uiaSetRangeValueFn(i, math.Float64frombits(uint64(hi)<<32|uint64(lo)))
}

func UIATextRangeFromPoint(fn func(unsafe.Pointer, UiaPoint, *unsafe.Pointer) uintptr) uintptr {
	uiaTextRangeFromPointFn = fn
	return syscall.NewCallback(uiaTextRangeFromPointWords)
}

func uiaTextRangeFromPointWords(t unsafe.Pointer, xLo, xHi, yLo, yHi uintptr, out *unsafe.Pointer) uintptr {
	return uiaTextRangeFromPointFn(t, UiaPoint{X: math.Float64frombits(uint64(xHi)<<32 | uint64(xLo)), Y: math.Float64frombits(uint64(yHi)<<32 | uint64(yLo))}, out)
}

func UIATextFindAttribute(fn func(unsafe.Pointer, int32, unsafe.Pointer, int32, *unsafe.Pointer) uintptr) uintptr {
	uiaTextFindAttributeFn = fn
	return syscall.NewCallback(uiaTextFindAttributeWords)
}

func uiaTextFindAttributeWords(t unsafe.Pointer, id int32, v0, v1, v2, v3 uintptr, backward int32, out *unsafe.Pointer) uintptr {
	return uiaTextFindAttributeFn(t, id, unsafe.Pointer(&[4]uintptr{v0, v1, v2, v3}), backward, out)
}

func IgnoredPropertyValueChanged() uintptr {
	return syscall.NewCallback(ignoredPropertyValueChangedWords)
}

func ignoredPropertyValueChangedWords(n, id, k0, k1, k2, k3, k4 uintptr) uintptr { return 0 }
