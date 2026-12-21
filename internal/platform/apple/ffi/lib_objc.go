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
	//c0:fn symObjcInitWeak
	ObjcInitWeak(location *objc.ID, obj objc.ID) objc.ID
	//c0:fn symObjcLoadWeakRetained
	ObjcLoadWeakRetained(location *objc.ID) objc.ID
	//c0:fn symObjcDestroyWeak
	ObjcDestroyWeak(location *objc.ID)
}

var (
	symClassGetMethodImplementation uintptr
	symObjcAutoreleasePoolPop       uintptr
	symObjcAutoreleasePoolPush      uintptr
	symObjectSetClass               uintptr
	symObjcInitWeak                 uintptr
	symObjcLoadWeakRetained         uintptr
	symObjcDestroyWeak              uintptr
)

func init() {
	objCLib.bind(&symClassGetMethodImplementation, "class_getMethodImplementation")
	objCLib.bind(&symObjcAutoreleasePoolPop, "objc_autoreleasePoolPop")
	objCLib.bind(&symObjcAutoreleasePoolPush, "objc_autoreleasePoolPush")
	objCLib.bind(&symObjectSetClass, "object_setClass")
	objCLib.bind(&symObjcInitWeak, "objc_initWeak")
	objCLib.bind(&symObjcLoadWeakRetained, "objc_loadWeakRetained")
	objCLib.bind(&symObjcDestroyWeak, "objc_destroyWeak")
}
