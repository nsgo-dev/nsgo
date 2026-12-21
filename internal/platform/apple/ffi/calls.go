//go:build darwin

package ffi

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	c0rt "ekesti.dev/c0/rt"
)

// Declarations take the interface form, from which c0 generates plain
// functions, one per method: the compiler sees through them, so a pointer
// argument does not escape and a call allocates nothing, where the var
// form's function variables move every pointed-to local to the heap
// (docs/architecture/pure-go-ffi.md, c0 bindings).
//
// One declaration per signature, never per call site: a message whose
// selector the caller passes is objc_msgSend of (id, sel, arguments...),
// so every message of one signature shares a declaration, and the
// exported functions below are what callers use.
//
// A declaration reenters (c0's default) unless it is a leaf: a call that
// cannot call back into Go on the same goroutine, as a callback could
// grow and move the goroutine's stack under a frame c0 kept there. A
// message to an arbitrary receiver is never a leaf, as NSGo's classes
// implement setFrameSize:, layout, setTransform:, dealloc and more in Go
// and AppKit and UIKit send them from inside the setters that frame,
// place and release views and layers. Each leaf says why it is one.

// Messages are in messages.go. These calls reenter: a transform's
// implementation may be an NSGo class's override, and CFRelease may free
// an object of an NSGo class, whose dealloc runs in Go.
//
//c0:c
type reentrant interface {
	//c0:fn transformIMP
	callTransformIMP(id, sel uintptr, m Transform3D)
	//c0:fn cfRelease
	release(ref uintptr)
}

//c0:c noreenter
type leaves interface {
	// CFRetain only counts: no NSGo class overrides retain.
	//c0:fn cfRetain
	retain(ref uintptr) uintptr
	// object_getClass reads the object's isa.
	//c0:fn objectGetClass
	classOf(id uintptr) uintptr
	// CACurrentMediaTime reads the host's clock.
	//c0:fn caCurrentMediaTime
	mediaTime() float64
	// CGColorCreateSRGB and CFStringCreateWithBytes allocate and copy.
	//c0:fn cgColorCreateSRGB
	colorSRGB(r, g, b, a float64) uintptr
	//c0:fn cfStringCreateWithBytes
	stringCreate(alloc uintptr, bytes *byte, n int, encoding uint32, external bool) uintptr
	// malloc and free manage memory alone.
	//c0:fn libcMalloc
	malloc(size uintptr) unsafe.Pointer
	//c0:fn libcFree
	free(p unsafe.Pointer)
}

// CALayer's geometry getters read the layer's stored values, and NSGo's
// layer classes override neither: leaves.
//
//c0:objc msgSend=msgSend msgSendStret=msgSendStret noreenter
type layerGeometry interface {
	//c0:sel bounds
	layerBounds(layer uintptr) CGRect
	//c0:sel anchorPoint
	layerAnchor(layer uintptr) CGPoint
}

// transformIMP is the implementation SetTransformWith calls.
var transformIMP uintptr

// SetTransformWith calls imp, a setTransform: implementation, on layer:
// past an override, as the method's superclass would. Call it on the main
// thread alone, where layers change: the implementation reaches c0's call
// through a package variable.
func SetTransformWith(imp, layer, sel uintptr, m Transform3D) {
	transformIMP = imp
	callTransformIMP(layer, sel, m)
}

// LayerBounds and LayerAnchor read a CALayer's bounds and anchor point.
func LayerBounds(layer uintptr) CGRect  { return layerBounds(layer) }
func LayerAnchor(layer uintptr) CGPoint { return layerAnchor(layer) }

// Retain is CFRetain, Release CFRelease.
func Retain(ref uintptr) uintptr { return retain(ref) }
func Release(ref uintptr)        { release(ref) }

// ClassOf is object_getClass.
func ClassOf(id objc.ID) objc.Class { return objc.Class(classOf(uintptr(id))) }

// MediaTime is CACurrentMediaTime, in seconds.
func MediaTime() float64 { return mediaTime() }

// ColorSRGB is CGColorCreateSRGB. The caller releases the color.
func ColorSRGB(r, g, b, a float64) uintptr { return colorSRGB(r, g, b, a) }

// String returns a new CFString of n UTF-8 bytes at p. The caller releases
// it.
func String(p *byte, n int) uintptr {
	const utf8 = 0x08000100
	return stringCreate(0, p, n, utf8, false)
}

// Call calls fn, a C function found at run time, such as a block's
// invoke or a handler another library installed, with up to ten arguments
// and a result that are integers, through c0's trampolines: it reenters,
// as nothing is known of fn. Unused argument registers are zero, which a
// C function with fewer arguments ignores.
func Call(fn uintptr, args ...uintptr) uintptr {
	var a [10]uintptr
	copy(a[:], args)
	switch {
	case len(args) <= 4:
		return c0rt.ReenterGP4(fn, a[0], a[1], a[2], a[3])
	case len(args) <= 7:
		return c0rt.ReenterGP7(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6])
	case len(args) <= 8:
		return c0rt.ReenterGP8(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7])
	case len(args) <= 10:
		return c0rt.ReenterGP10(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9])
	}
	panic("ffi: too many arguments to Call")
}
