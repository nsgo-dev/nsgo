//go:build darwin

// Package apple holds what the AppKit and UIKit backends share, called
// through c0 bindings (apple/ffi) without cgo: CoreFoundation strings, CoreGraphics colors
// and canvases, layer styles and transitions, the CoreText text engine,
// which prepares and lays text out on the engine goroutine for the main
// thread to draw, and image views, which load and decode off it.
package apple

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// CGPoint, CGSize and CGRect match CoreGraphics' layouts on 64-bit Apple
// platforms.
type (
	CGPoint = ffi.CGPoint
	CGSize  = ffi.CGSize
	CGRect  = ffi.CGRect
)

// Rect returns a CGRect.
func Rect(x, y, w, h float64) CGRect {
	return CGRect{Origin: CGPoint{X: x, Y: y}, Size: CGSize{Width: w, Height: h}}
}

// NSRange is Foundation's range of UTF-16 units.
type NSRange = ffi.NSRange

type cfRange = ffi.CFRange

var (
	zeroByte               byte
	keyCallBacks, valueCBs uintptr
	arrayCallBacks         uintptr
	contentsFormatRGBA8    uintptr
)

var (
	libsMu     sync.RWMutex
	loadedLibs = map[string]uintptr{}
	cfLib      uintptr
	cgLib      uintptr
)

func loadOptional(path string) (uintptr, error) {
	libsMu.RLock()
	lib, ok := loadedLibs[path]
	libsMu.RUnlock()
	if ok {
		return lib, nil
	}
	lib, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, err
	}
	libsMu.Lock()
	loadedLibs[path] = lib
	libsMu.Unlock()
	return lib, nil
}

func load(path string) uintptr {
	lib, err := loadOptional(path)
	if err != nil {
		panic(err)
	}
	return lib
}

func symbol(lib uintptr, name string) uintptr {
	addr, err := purego.Dlsym(lib, name)
	if err != nil {
		panic(err)
	}
	return addr
}

// constant reads a global CFStringRef constant of lib.
func constant(lib uintptr, name string) uintptr {
	addr := symbol(lib, name)
	return **(**uintptr)(unsafe.Pointer(&addr))
}

// optionalConstant reads a global constant of lib, or 0 when lib does not
// export it.
func optionalConstant(lib uintptr, name string) uintptr {
	addr, err := purego.Dlsym(lib, name)
	if err != nil || addr == 0 {
		return 0
	}
	return **(**uintptr)(unsafe.Pointer(&addr))
}

func init() {
	cf := load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
	cfLib = cf
	cgLib = cg
	ffi.LoadCoreFoundation()
	keyCallBacks = symbol(cf, "kCFTypeDictionaryKeyCallBacks")
	valueCBs = symbol(cf, "kCFTypeDictionaryValueCallBacks")
	arrayCallBacks = symbol(cf, "kCFTypeArrayCallBacks")
	loadText(cf, cg)
	loadWord(cf)
	loadSystem(cf)
	loadImage(cf, cg)
	ffi.LoadCoreGraphics()
	loadBorders(cg)
	qc := load("/System/Library/Frameworks/QuartzCore.framework/QuartzCore")
	if addr, err := purego.Dlsym(qc, "kCAContentsFormatRGBA8Uint"); err == nil && addr != 0 {
		contentsFormatRGBA8 = **(**uintptr)(unsafe.Pointer(&addr))
	}
	loadTimeZone()
}

// Retain keeps a CoreFoundation object alive past the caller's ownership.
func Retain(ref uintptr) uintptr {
	if ref == 0 {
		return 0
	}
	return ffi.Retain(ref)
}

// Release calls CFRelease on a CoreFoundation object.
func Release(ref uintptr) {
	if ref != 0 {
		ffi.Release(ref)
	}
}

// dictionary returns a new CFDictionary of CF keys and values. The
// caller releases it.
func dictionary(keys, values []uintptr) uintptr {
	if len(keys) == 0 {
		return ffi.CFDictionaryCreate(0, nil, nil, 0, keyCallBacks, valueCBs)
	}
	return ffi.CFDictionaryCreate(0, &keys[0], &values[0], len(keys), keyCallBacks, valueCBs)
}

// cfArray returns a new CFArray of CF values. The caller releases it.
func cfArray(values []uintptr) uintptr {
	if len(values) == 0 {
		return ffi.CFArrayCreate(0, nil, 0, arrayCallBacks)
	}
	return ffi.CFArrayCreate(0, &values[0], len(values), arrayCallBacks)
}

// float64Number and int32Number return new CFNumbers. The caller
// releases them.
func float64Number(v float64) uintptr { return ffi.CFNumberCreate(0, 6, unsafe.Pointer(&v)) }
func int32Number(v int32) uintptr     { return ffi.CFNumberCreate(0, 3, unsafe.Pointer(&v)) }

// CFString returns a new CFString (an NSString) holding s. The caller
// releases it.
func CFString(s string) uintptr {
	if len(s) == 0 {
		return ffi.String(&zeroByte, 0)
	}
	return ffi.String(unsafe.StringData(s), len(s))
}

// NSString returns an autoreleased NSString holding s.
func NSString(s string) objc.ID { return ffi.NSString(s) }

// GoString returns the Go string of an NSString.
func GoString(ns objc.ID) string { return ffi.GoString(ns) }

// CGColor returns a new CGColor of c. The caller releases it.
func CGColor(c driver.Color) uintptr {
	r, g, b, a := c.Components()
	return ffi.ColorSRGB(r, g, b, a)
}

// Modifiers returns the modifier keys among the flags AppKit and UIKit
// share.
func Modifiers(flags uint) driver.Modifiers {
	const shift, control, option, command = 1 << 17, 1 << 18, 1 << 19, 1 << 20
	return driver.Modifiers{Control: flags&control != 0, Alt: flags&option != 0, Shift: flags&shift != 0,
		Platform: flags&command != 0}
}

// BoundsRect returns a Core Graphics rectangle for the driver's box.
func BoundsRect(bounds driver.Bounds) CGRect {
	return Rect(float64(bounds.Origin.X), float64(bounds.Origin.Y), float64(bounds.Size.Width), float64(bounds.Size.Height))
}

// SelectionGeometry measures a selection area's selection in area, converting each text's range and caret rectangles from its native view, so zooms and transforms around the texts count; text returns a text's native view, layout and box in that view.
func SelectionGeometry(area objc.ID, ranges []driver.SelectedRange, focus driver.SelectedCaret, text func(driver.NodeID) (objc.ID, *Layout, driver.Bounds)) driver.SelectionGeometry {
	convert := func(native objc.ID, box, rect driver.Bounds) driver.Bounds {
		rect.Origin.X += box.Origin.X
		rect.Origin.Y += box.Origin.Y
		r := ffi.GetRectOfRectID(area, Sel("convertRect:fromView:"), BoundsRect(rect), native)
		return driver.Bounds{Origin: driver.Point{X: driver.Points(r.Origin.X), Y: driver.Points(r.Origin.Y)}, Size: driver.Size{Width: driver.Points(r.Size.Width), Height: driver.Points(r.Size.Height)}}
	}
	var geometry driver.SelectionGeometry
	var boxes []driver.Bounds
	measured := false
	for _, r := range ranges {
		native, layout, box := text(r.ID)
		boxes = layout.RangeRects(r.Start, r.End, boxes[:0])
		for _, rect := range boxes {
			if rect.Size.Width <= 0 && rect.Size.Height <= 0 {
				continue
			}
			b := convert(native, box, rect)
			if !measured {
				geometry.Range, measured = b, true
				continue
			}
			a := geometry.Range
			x, y := min(a.Origin.X, b.Origin.X), min(a.Origin.Y, b.Origin.Y)
			geometry.Range = driver.Bounds{Origin: driver.Point{X: x, Y: y}, Size: driver.Size{
				Width: max(a.Origin.X+a.Size.Width, b.Origin.X+b.Size.Width) - x, Height: max(a.Origin.Y+a.Size.Height, b.Origin.Y+b.Size.Height) - y,
			}}
		}
	}
	if focus.ID != 0 {
		native, layout, box := text(focus.ID)
		if rect, ok := layout.CaretRect(focus.Caret); ok {
			geometry.Focus = convert(native, box, rect)
		}
	}
	return geometry
}

// OptionalNSString returns a string, or nil for an empty accessibility attribute.
func OptionalNSString(s string) objc.ID {
	if s == "" {
		return 0
	}
	return NSString(s)
}
