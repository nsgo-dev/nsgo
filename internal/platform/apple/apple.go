//go:build darwin

// Package apple holds what the AppKit and UIKit backends share, called
// through purego without cgo: CoreFoundation strings, CoreGraphics colors
// and canvases, layer styles and transitions, the CoreText text engine,
// which prepares and lays text out on the engine goroutine for the main
// thread to draw, and image views, which load and decode off it.
package apple

import (
	"structs"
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
type NSRange struct {
	_                structs.HostLayout
	Location, Length uint
}

type cfRange struct {
	_                structs.HostLayout
	Location, Length int
}

var (
	zeroByte               byte
	selAutorelease         = sel("autorelease")
	selUTF8String          = sel("UTF8String")
	cfDictionaryCreate     func(alloc uintptr, keys, values *uintptr, n int, keyCB, valueCB uintptr) uintptr
	cfNumberCreate         func(alloc uintptr, kind int, value unsafe.Pointer) uintptr
	keyCallBacks, valueCBs uintptr
	cfArrayCreate          func(alloc uintptr, values *uintptr, n int, cb uintptr) uintptr
	cfDataCreate           func(alloc uintptr, bytes *byte, n int) uintptr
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

// registerSyscall sets fn, a pointer to a func variable of one of the
// types below, to call lib's function name, as purego.RegisterLibFunc
// would through reflection. Only functions whose
// arguments and result are pointers and integers can go this way;
// RegisterLibFunc builds every call's arguments with reflection and
// allocates, at twice the cost of the call or more, and canvases make
// thousands of these calls a frame.
func registerSyscall(fn any, lib uintptr, name string) {
	registerSyscallAt(fn, symbol(lib, name))
}

// registerOptionalSyscall is registerSyscall when lib may not export name,
// leaving fn nil if it does not.
func registerOptionalSyscall(fn any, lib uintptr, name string) {
	sym, err := purego.Dlsym(lib, name)
	if err == nil && sym != 0 {
		registerSyscallAt(fn, sym)
	}
}

// registerSyscallAt binds fn to sym through ffi.Call, which neither
// reflects nor allocates, and reenters, as any of these functions may
// call back into Go (CFRelease freeing an object of an NSGo class, for
// one).
func registerSyscallAt(fn any, sym uintptr) {
	switch fn := fn.(type) {
	case *func(uintptr):
		*fn = func(a uintptr) { ffi.Call(sym, a) }
	case *func(uintptr) uintptr:
		*fn = func(a uintptr) uintptr { return ffi.Call(sym, a) }
	case *func(uintptr) bool:
		*fn = func(a uintptr) bool { return byte(ffi.Call(sym, a)) != 0 }
	case *func(uintptr) int:
		*fn = func(a uintptr) int { return int(ffi.Call(sym, a)) }
	case *func(uintptr, int) uintptr:
		*fn = func(a uintptr, i int) uintptr { return ffi.Call(sym, a, uintptr(i)) }
	case *func(uintptr, uintptr, uintptr) uintptr:
		*fn = func(a, b, c uintptr) uintptr { return ffi.Call(sym, a, b, c) }
	case *func(uintptr, uintptr) uintptr:
		*fn = func(a, b uintptr) uintptr { return ffi.Call(sym, a, b) }
	case *func(uintptr, uintptr):
		*fn = func(a, b uintptr) { ffi.Call(sym, a, b) }
	case *func(uintptr, int32):
		*fn = func(a uintptr, v int32) { ffi.Call(sym, a, uintptr(uint32(v))) }
	default:
		panic("apple: registerSyscall of an unknown function type")
	}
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
	purego.RegisterLibFunc(&cfDictionaryCreate, cf, "CFDictionaryCreate")
	purego.RegisterLibFunc(&cfNumberCreate, cf, "CFNumberCreate")
	keyCallBacks = symbol(cf, "kCFTypeDictionaryKeyCallBacks")
	valueCBs = symbol(cf, "kCFTypeDictionaryValueCallBacks")
	purego.RegisterLibFunc(&cfArrayCreate, cf, "CFArrayCreate")
	purego.RegisterLibFunc(&cfDataCreate, cf, "CFDataCreate")
	arrayCallBacks = symbol(cf, "kCFTypeArrayCallBacks")
	loadText(cf, cg)
	loadWord(cf)
	loadSystem(cf)
	loadImage(cf, cg)
	loadSharedCG(cg)
	loadBorders(cg)
	loadSelectionLayer(cg)
	loadTextBackgroundLayer(cg)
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
		return cfDictionaryCreate(0, nil, nil, 0, keyCallBacks, valueCBs)
	}
	return cfDictionaryCreate(0, &keys[0], &values[0], len(keys), keyCallBacks, valueCBs)
}

// cfArray returns a new CFArray of CF values. The caller releases it.
func cfArray(values []uintptr) uintptr {
	if len(values) == 0 {
		return cfArrayCreate(0, nil, 0, arrayCallBacks)
	}
	return cfArrayCreate(0, &values[0], len(values), arrayCallBacks)
}

// float64Number and int32Number return new CFNumbers. The caller
// releases them.
func float64Number(v float64) uintptr { return cfNumberCreate(0, 6, unsafe.Pointer(&v)) }
func int32Number(v int32) uintptr     { return cfNumberCreate(0, 3, unsafe.Pointer(&v)) }

// CFString returns a new CFString (an NSString) holding s. The caller
// releases it.
func CFString(s string) uintptr {
	if len(s) == 0 {
		return ffi.String(&zeroByte, 0)
	}
	return ffi.String(unsafe.StringData(s), len(s))
}

// NSString returns an autoreleased NSString holding s.
func NSString(s string) objc.ID {
	ref := CFString(s)
	return objc.ID(Msg(objc.ID(ref), selAutorelease))
}

// GoString returns the Go string of an NSString.
func GoString(ns objc.ID) string {
	if ns == 0 {
		return ""
	}
	raw := Msg(ns, selUTF8String)
	if raw == 0 {
		return ""
	}
	p := *(**byte)(unsafe.Pointer(&raw))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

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
		r := objc.Send[CGRect](area, Sel("convertRect:fromView:"), BoundsRect(rect), native)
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
