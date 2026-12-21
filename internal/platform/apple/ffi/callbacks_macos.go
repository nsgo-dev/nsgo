//go:build darwin && !ios

package ffi

// A callback's target is a named function of this package, as c0 calls
// it directly; it forwards to a hook the backend sets once, before it
// hands the callback's address to the system, so the backend keeps the
// implementation, a closure included.

// RootHitTest implements a macOS surface's hitTest:, set by
// internal/platform/macos before it registers the class.
var RootHitTest func(self, cmd uintptr, p CGPoint) uintptr

//c0:callback conv=c target=rootHitTest
type rootHitTestCB func(self, cmd uintptr, p CGPoint) uintptr

func rootHitTest(self, cmd uintptr, p CGPoint) uintptr { return RootHitTest(self, cmd, p) }

// RootHitTestIMP returns the hitTest: implementation calling RootHitTest.
func RootHitTestIMP() uintptr { return rootHitTestCBAddr() }
