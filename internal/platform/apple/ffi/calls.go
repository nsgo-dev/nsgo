//go:build darwin

package ffi

import (
	"unsafe"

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

// messages are sends to receivers the caller picks: they reenter.
//
//c0:c
type messages interface {
	//c0:fn msgSend
	send0(id, sel uintptr) uintptr
	//c0:fn msgSend
	send1(id, sel, a0 uintptr) uintptr
	//c0:fn msgSend
	send2(id, sel, a0, a1 uintptr) uintptr
	//c0:fn msgSend
	send3(id, sel, a0, a1, a2 uintptr) uintptr
	//c0:fn msgSend
	send4(id, sel, a0, a1, a2, a3 uintptr) uintptr
	//c0:fn msgSend
	send10(id, sel, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr

	//c0:fn msgSend
	sendFloat64(id, sel uintptr) float64
	//c0:fn msgSend
	sendSetFloat64(id, sel uintptr, v float64)
	//c0:fn msgSend
	sendSetFloat32(id, sel uintptr, v float32)
	//c0:fn msgSend
	sendSetSize(id, sel uintptr, v CGSize)
	//c0:fn msgSend
	sendSetRect(id, sel uintptr, r CGRect)
	//c0:fn msgSend
	sendSetPoint(id, sel uintptr, p CGPoint)
	//c0:fn msgSend
	sendPointID(id, sel uintptr, p CGPoint) uintptr
	//c0:fn msgSend
	sendSetTransform(id, sel uintptr, m Transform3D)
	//c0:fn transformIMP
	callTransformIMP(id, sel uintptr, m Transform3D)

	// CFRelease may free an object of an NSGo class, whose dealloc runs
	// in Go.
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

// Send sends sel to id with up to ten arguments and a result that are
// objects, selectors, pointers, integers or booleans.
func Send(id, sel uintptr, args ...uintptr) uintptr {
	switch len(args) {
	case 0:
		return send0(id, sel)
	case 1:
		return send1(id, sel, args[0])
	case 2:
		return send2(id, sel, args[0], args[1])
	case 3:
		return send3(id, sel, args[0], args[1], args[2])
	case 4:
		return send4(id, sel, args[0], args[1], args[2], args[3])
	}
	var a [10]uintptr
	if len(args) > len(a) {
		panic("ffi: too many arguments to Send")
	}
	copy(a[:], args)
	return send10(id, sel, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9])
}

// SendFloat64 sends a message that takes nothing and returns a double.
func SendFloat64(id, sel uintptr) float64 { return sendFloat64(id, sel) }

// SendSetFloat64 sends a message that takes a double.
func SendSetFloat64(id, sel uintptr, v float64) { sendSetFloat64(id, sel, v) }

// SendSetFloat32 sends a message that takes a float.
func SendSetFloat32(id, sel uintptr, v float32) { sendSetFloat32(id, sel, v) }

// SendSetSize sends a message that takes a CGSize.
func SendSetSize(id, sel uintptr, v CGSize) { sendSetSize(id, sel, v) }

// SendSetRect sends a message that takes a CGRect.
func SendSetRect(id, sel uintptr, r CGRect) { sendSetRect(id, sel, r) }

// SendSetPoint sends a message that takes a CGPoint.
func SendSetPoint(id, sel uintptr, p CGPoint) { sendSetPoint(id, sel, p) }

// SendPointID sends a message that takes a CGPoint and returns an object.
func SendPointID(id, sel uintptr, p CGPoint) uintptr { return sendPointID(id, sel, p) }

// SendSetTransform sends a message that takes a CATransform3D.
func SendSetTransform(id, sel uintptr, m Transform3D) { sendSetTransform(id, sel, m) }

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
func ClassOf(id uintptr) uintptr { return classOf(id) }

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

// Call calls fn, a C function found at run time, with up to four
// arguments and a result that are pointers or integers, through c0's
// trampolines: it reenters, as nothing is known of fn.
func Call(fn uintptr, args ...uintptr) uintptr {
	switch len(args) {
	case 0:
		return c0rt.ReenterGP0(fn)
	case 1:
		return c0rt.ReenterGP1(fn, args[0])
	case 2:
		return c0rt.ReenterGP2(fn, args[0], args[1])
	case 3:
		return c0rt.ReenterGP3(fn, args[0], args[1], args[2])
	case 4:
		return c0rt.ReenterGP4(fn, args[0], args[1], args[2], args[3])
	}
	panic("ffi: too many arguments to Call")
}
