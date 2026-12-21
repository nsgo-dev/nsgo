//go:build darwin

package ffi

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// The Objective-C runtime's functions the backends call, and the
// Foundation strings every Apple package passes. purego's objc package
// reaches the same functions through reflection; NSGo keeps its types
// (objc.ID, objc.SEL, objc.Class, objc.Block) and calls these.

var (
	selRegisterNameFn, objcGetClassFn, objcGetProtocolFn, classGetSuperclassFn uintptr
	objcAllocateClassPairFn, objcRegisterClassPairFn, classAddMethodFn         uintptr
	classAddProtocolFn, classGetInstanceMethodFn, methodGetTypeEncodingFn      uintptr
	selGetNameFn, classGetNameFn, impImplementationWithBlockFn                 uintptr
	blockCopyFn, blockReleaseFn                                                uintptr

	selAutorelease, selUTF8String objc.SEL
)

func loadRuntime(lib uintptr) {
	selRegisterNameFn = symbol(lib, "sel_registerName")
	objcGetClassFn = symbol(lib, "objc_getClass")
	objcGetProtocolFn = symbol(lib, "objc_getProtocol")
	classGetSuperclassFn = symbol(lib, "class_getSuperclass")
	objcAllocateClassPairFn = symbol(lib, "objc_allocateClassPair")
	objcRegisterClassPairFn = symbol(lib, "objc_registerClassPair")
	classAddMethodFn = symbol(lib, "class_addMethod")
	classAddProtocolFn = symbol(lib, "class_addProtocol")
	classGetInstanceMethodFn = symbol(lib, "class_getInstanceMethod")
	methodGetTypeEncodingFn = symbol(lib, "method_getTypeEncoding")
	selGetNameFn = symbol(lib, "sel_getName")
	classGetNameFn = symbol(lib, "class_getName")
	impImplementationWithBlockFn = symbol(lib, "imp_implementationWithBlock")
	blockCopyFn = symbol(lib, "_Block_copy")
	blockReleaseFn = symbol(lib, "_Block_release")
	selAutorelease = RegisterName("autorelease")
	selUTF8String = RegisterName("UTF8String")
}

// The runtime's lookups and class building run no method: leaves.
// class_getInstanceMethod may realize a class, which runs no +initialize
// or other method either. objc_getClass may call a class handler, which
// NSGo never installs.
//
//c0:c noreenter
type runtimeLeaves interface {
	//c0:fn selRegisterNameFn
	selRegisterName(name *byte) uintptr
	//c0:fn objcGetClassFn
	objcGetClass(name *byte) uintptr
	//c0:fn objcGetProtocolFn
	objcGetProtocol(name *byte) uintptr
	//c0:fn classGetSuperclassFn
	classGetSuperclass(class uintptr) uintptr
	//c0:fn objcAllocateClassPairFn
	objcAllocateClassPair(super uintptr, name *byte, extra uintptr) uintptr
	//c0:fn objcRegisterClassPairFn
	objcRegisterClassPair(class uintptr)
	//c0:fn classAddMethodFn
	classAddMethod(class, sel, imp uintptr, types *byte) bool
	//c0:fn classAddProtocolFn
	classAddProtocol(class, protocol uintptr) bool
	//c0:fn classGetInstanceMethodFn
	classGetInstanceMethod(class, sel uintptr) uintptr
	//c0:fn methodGetTypeEncodingFn
	methodGetTypeEncoding(method uintptr) unsafe.Pointer
	//c0:fn selGetNameFn
	selGetName(sel uintptr) unsafe.Pointer
	//c0:fn classGetNameFn
	classGetName(class uintptr) unsafe.Pointer
	// imp_implementationWithBlock copies the block, whose copy helper,
	// if any, is native.
	//c0:fn impImplementationWithBlockFn
	impImplementationWithBlock(block unsafe.Pointer) uintptr
	// _Block_copy copies a block NSGo made, whose descriptor has no copy
	// helper.
	//c0:fn blockCopyFn
	blockCopy(block unsafe.Pointer) uintptr
}

// _Block_release may dispose of a block, which runs its dispose helper:
// NSGo's blocks dispose in Go (blocks.go).
//
//c0:c
type runtimeCalls interface {
	//c0:fn blockReleaseFn
	blockRelease(block uintptr)
}

// cString returns s as a NUL-terminated C string in Go memory.
func cString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

// goString copies the NUL-terminated C string at p.
func goString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
}

// RegisterName returns the selector named name. It takes the runtime's
// lock; callers that send the same selector often keep it.
func RegisterName(name string) objc.SEL { return objc.SEL(selRegisterName(cString(name))) }

// GetClass returns the class named name, or 0 while none is loaded.
func GetClass(name string) objc.Class { return objc.Class(objcGetClass(cString(name))) }

// GetProtocol returns the protocol named name, or nil when the runtime
// has none.
func GetProtocol(name string) *objc.Protocol {
	p := objcGetProtocol(cString(name))
	return *(**objc.Protocol)(unsafe.Pointer(&p))
}

// SuperClass is class_getSuperclass.
func SuperClass(class objc.Class) objc.Class { return objc.Class(classGetSuperclass(uintptr(class))) }

// AllocateClassPair is objc_allocateClassPair, RegisterClassPair
// objc_registerClassPair.
func AllocateClassPair(super objc.Class, name string) objc.Class {
	return objc.Class(objcAllocateClassPair(uintptr(super), cString(name), 0))
}
func RegisterClassPair(class objc.Class) { objcRegisterClassPair(uintptr(class)) }

// AddMethod is class_addMethod.
func AddMethod(class objc.Class, sel objc.SEL, imp uintptr, types string) bool {
	return classAddMethod(uintptr(class), uintptr(sel), imp, cString(types))
}

// AddProtocol is class_addProtocol.
func AddProtocol(class objc.Class, p *objc.Protocol) bool {
	return classAddProtocol(uintptr(class), uintptr(unsafe.Pointer(p)))
}

// InstanceMethodTypes returns the type encoding of class's instance
// method sel, and false when class has none.
func InstanceMethodTypes(class objc.Class, sel objc.SEL) (string, bool) {
	m := classGetInstanceMethod(uintptr(class), uintptr(sel))
	if m == 0 {
		return "", false
	}
	return goString(methodGetTypeEncoding(m)), true
}

// SelName returns sel's name, ClassName class's.
func SelName(sel objc.SEL) string       { return goString(selGetName(uintptr(sel))) }
func ClassName(class objc.Class) string { return goString(classGetName(uintptr(class))) }

// BlockCopy is _Block_copy, BlockRelease _Block_release.
func BlockCopy(b objc.Block) objc.Block {
	return objc.Block(blockCopy(*(*unsafe.Pointer)(unsafe.Pointer(&b))))
}
func BlockRelease(b objc.Block) { blockRelease(uintptr(b)) }

// NSString returns an autoreleased NSString holding s.
func NSString(s string) objc.ID {
	var ref uintptr
	if len(s) == 0 {
		var zero byte
		ref = String(&zero, 0)
	} else {
		ref = String(unsafe.StringData(s), len(s))
	}
	return GetID(objc.ID(ref), selAutorelease)
}

// GoString returns the Go string of an NSString, "" for nil.
func GoString(ns objc.ID) string {
	if ns == 0 {
		return ""
	}
	return goString(GetPtr(ns, selUTF8String))
}
