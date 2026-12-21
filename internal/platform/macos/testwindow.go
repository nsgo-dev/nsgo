//go:build darwin && !ios

package macos

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var (
	classTestWindow       objc.Class
	selConstrainFrameRect = sel("constrainFrameRect:toScreen:")
)

// unconstrainedFrameForward returns the proposed frame from constrainFrameRect:toScreen:
// through NSInvocation so the Objective-C runtime handles CGRect's different return ABIs
// on Apple silicon and Intel.
func unconstrainedFrameForward(self objc.ID, cmd objc.SEL, call objc.ID) {
	if ffi.GetSel(call, sel("selector")) != selConstrainFrameRect {
		apple.SuperID(self, cmd, call)
		return
	}
	var frame apple.CGRect
	ffi.SendPtrInt(call, sel("getArgument:atIndex:"), unsafe.Pointer(&frame), 2)
	ffi.SendPtr(call, sel("setReturnValue:"), unsafe.Pointer(&frame))
}

// installUnconstrainedFrame routes constrainFrameRect:toScreen: on class through
// forwardInvocation: so panels and test windows can take exact screen frames
// without AppKit clamping them below the menu bar.
func installUnconstrainedFrame(class, super objc.Class) {
	lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW)
	if err != nil {
		panic(err)
	}
	forward := "_objc_msgForward"
	if runtime.GOARCH == "amd64" {
		forward = "_objc_msgForward_stret"
	}
	imp, err := purego.Dlsym(lib, forward)
	if err != nil {
		panic(err)
	}
	var instanceMethod func(objc.Class, objc.SEL) uintptr
	var methodEncoding func(uintptr) string
	purego.RegisterLibFunc(&instanceMethod, lib, "class_getInstanceMethod")
	purego.RegisterLibFunc(&methodEncoding, lib, "method_getTypeEncoding")
	encoding := methodEncoding(instanceMethod(super, selConstrainFrameRect))
	if !class.AddMethod(selConstrainFrameRect, objc.IMP(imp), encoding) {
		panic("macos: cannot configure unconstrained window frame")
	}
}

// unconstrainedTestWindow returns a subclass of NsgoWindow whose frame is not
// constrained by AppKit. Normal application windows still use AppKit's constraint.
func unconstrainedTestWindow() objc.Class {
	if classTestWindow != 0 {
		return classTestWindow
	}
	// NsgoWindow's inherited callbacks must continue computing their super
	// calls from NsgoWindow, so register this subclass directly with purego.
	class, err := objc.RegisterClass("NsgoTestWindow", classWindow, nil, nil, []objc.MethodDef{{
		Cmd: sel("forwardInvocation:"),
		Fn:  unconstrainedFrameForward,
	}})
	if err != nil {
		panic(err)
	}
	installUnconstrainedFrame(class, classWindow)
	classTestWindow = class
	return class
}
