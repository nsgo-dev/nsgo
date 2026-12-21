//go:build darwin && !ios

package apple

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// RunMainLoop services the main dispatch queue without starting AppKit. The caller must be on the process's original thread.
func RunMainLoop() {
	foundation := load("/System/Library/Frameworks/Foundation.framework/Foundation")
	loop := ffi.GetID(objc.ID(Class("NSRunLoop")), sel("mainRunLoop"))
	// Keep the default mode alive even when the dispatch queue is empty.
	WithPool(func() {
		port := ffi.GetID(objc.ID(Class("NSMachPort")), sel("port"))
		ffi.SendIDID(loop, sel("addPort:forMode:"), port, objc.ID(constant(foundation, "NSDefaultRunLoopMode")))
	})
	ffi.Send(loop, sel("run"))
}
