//go:build darwin

// Package ffi holds the Apple backends' c0 declarations (ekesti.dev/c0)
// and the typed functions that call them: Objective-C messages, C
// functions of the system's frameworks and the callbacks they call back,
// without reflection and without allocating, as the per-frame paths of
// internal/platform/apple, macos and ios need. purego still loads the
// libraries and finds the symbols: the Objective-C runtime's in the
// package's init, so a package importing this one may call it from its
// own init, and each framework's when a backend first calls its
// Load function (libraries.go), which Has functions then ask after an
// optional symbol.
//
// The conventions every platform's ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

import (
	"runtime"
	"structs"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets darwin/amd64,darwin/arm64,ios/amd64,ios/arm64

// CGPoint, CGSize and CGRect match CoreGraphics' layouts on 64-bit Apple
// platforms.
type CGPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type CGSize struct {
	_             structs.HostLayout
	Width, Height float64
}

type CGRect struct {
	_      structs.HostLayout
	Origin CGPoint
	Size   CGSize
}

// NSRange is Foundation's range of UTF-16 units.
type NSRange struct {
	_                structs.HostLayout
	Location, Length uint
}

// ObjCSuper is objc_super: the receiver of a send to a superclass and the
// class whose superclass's method it runs.
type ObjCSuper struct {
	_        structs.HostLayout
	Receiver objc.ID
	Class    objc.Class
}

// word passes a bool as a register does.
func word(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// Transform3D is Core Animation's CATransform3D.
type Transform3D struct {
	_                                                                              structs.HostLayout
	M11, M12, M13, M14, M21, M22, M23, M24, M31, M32, M33, M34, M41, M42, M43, M44 float64
}

// The symbols the declarations call, found in init.
var (
	msgSend uintptr
	// msgSendStret is objc_msgSend_stret, through which x86-64 returns
	// structs of over 16 bytes; arm64 has none.
	msgSendStret uintptr
	// msgSendBig is what a message returning a struct of over 16 bytes
	// calls: objc_msgSend_stret on x86-64, objc_msgSend on arm64, where
	// such a struct returns through x8 as any C function's does.
	// msgSendSuper2 and msgSendSuper2Big are the same for a send to a
	// superclass.
	msgSendBig, msgSendSuper2, msgSendSuper2Big uintptr
	objectGetClass                              uintptr

	cfRelease, cfRetain, cfStringCreateWithBytes uintptr
	cgColorCreateSRGB                            uintptr
	caCurrentMediaTime                           uintptr
	libcMalloc, libcFree                         uintptr
)

func init() {
	objcLib := open("/usr/lib/libobjc.A.dylib")
	msgSend = symbol(objcLib, "objc_msgSend")
	msgSendBig = msgSend
	msgSendSuper2 = symbol(objcLib, "objc_msgSendSuper2")
	msgSendSuper2Big = msgSendSuper2
	if runtime.GOARCH == "amd64" {
		msgSendStret = symbol(objcLib, "objc_msgSend_stret")
		msgSendBig = msgSendStret
		msgSendSuper2Big = symbol(objcLib, "objc_msgSendSuper2_stret")
	}
	objectGetClass = symbol(objcLib, "object_getClass")
	loadRuntime(objcLib)
	cf := open("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	cfRelease = symbol(cf, "CFRelease")
	cfRetain = symbol(cf, "CFRetain")
	cfStringCreateWithBytes = symbol(cf, "CFStringCreateWithBytes")
	cgColorCreateSRGB = symbol(open("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics"), "CGColorCreateSRGB")
	caCurrentMediaTime = symbol(open("/System/Library/Frameworks/QuartzCore.framework/QuartzCore"), "CACurrentMediaTime")
	libc := open("/usr/lib/libSystem.B.dylib")
	libcMalloc = symbol(libc, "malloc")
	loadBlocks(libc)
	libcFree = symbol(libc, "free")
}

func open(path string) uintptr {
	lib, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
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
