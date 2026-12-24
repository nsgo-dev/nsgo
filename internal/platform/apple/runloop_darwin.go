//go:build darwin && !ios

package apple

import "github.com/ebitengine/purego/objc"

// RunMainLoop services the main dispatch queue without starting AppKit. The caller must be on the process's original thread.
func RunMainLoop() { PrepareMainLoop()() }

// PrepareMainLoop does everything RunMainLoop does before it services the main dispatch queue: it loads Foundation, looks up the classes and selectors and registers a port that keeps the default mode alive. The returned park then services the queue until the process ends, and allocates nothing when called right after PrepareMainLoop, so a caller can start other goroutines between the two, such as a headless test host starting the tests, without the setup allocating alongside them. Call both on the process's original thread.
func PrepareMainLoop() (park func()) {
	foundation := load("/System/Library/Frameworks/Foundation.framework/Foundation")
	loop := objc.ID(Class("NSRunLoop")).Send(sel("mainRunLoop"))
	// Keep the default mode alive even when the dispatch queue is empty.
	WithPool(func() {
		port := objc.ID(Class("NSMachPort")).Send(sel("port"))
		loop.Send(sel("addPort:forMode:"), port, objc.ID(constant(foundation, "NSDefaultRunLoopMode")))
	})
	// objc.ID.Send builds each call's arguments with reflection and allocates. A registered syscall takes purego's call frame from a sync.Pool, which the setup's own calls just cached on this P, so a park that follows directly allocates nothing.
	var send func(uintptr, uintptr)
	registerSyscall(&send, load("/usr/lib/libobjc.A.dylib"), "objc_msgSend")
	run := sel("run")
	return func() { send(uintptr(loop), uintptr(run)) }
}
