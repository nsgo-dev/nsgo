//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// ObjC's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type objCCalls interface {
	//c0:fn symClassGetMethodImplementation
	ClassGetMethodImplementation(a0 objc.Class, a1 objc.SEL) uintptr
	//c0:fn symObjcAutoreleasePoolPop
	ObjcAutoreleasePoolPop(a0 uintptr)
	//c0:fn symObjcAutoreleasePoolPush
	ObjcAutoreleasePoolPush() uintptr
	//c0:fn symObjectSetClass
	ObjectSetClass(obj objc.ID, class objc.Class) objc.Class
}

// HasClassGetMethodImplementation reports whether class_getMethodImplementation exists, once LoadObjC has run.
func HasClassGetMethodImplementation() bool { return symClassGetMethodImplementation != 0 }

// HasObjcAutoreleasePoolPush reports whether objc_autoreleasePoolPush exists, once LoadObjC has run.
func HasObjcAutoreleasePoolPush() bool { return symObjcAutoreleasePoolPush != 0 }

// HasObjectSetClass reports whether object_setClass exists, once LoadObjC has run.
func HasObjectSetClass() bool { return symObjectSetClass != 0 }

var (
	symClassGetMethodImplementation uintptr
	symObjcAutoreleasePoolPop       uintptr
	symObjcAutoreleasePoolPush      uintptr
	symObjectSetClass               uintptr
)

func init() {
	objCLib.bind(&symClassGetMethodImplementation, "class_getMethodImplementation")
	objCLib.bind(&symObjcAutoreleasePoolPop, "objc_autoreleasePoolPop")
	objCLib.bind(&symObjcAutoreleasePoolPush, "objc_autoreleasePoolPush")
	objCLib.bind(&symObjectSetClass, "object_setClass")
}
