//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// BenchmarkRootHitTest sends hitTest: to a surface's root, as AppKit does
// on every press: Objective-C calls the method back into Go, which picks
// the view. The root has no superview, so the pick converts no point.
func BenchmarkRootHitTest(b *testing.B) {
	onMain(func() {
		loadAppKit()
		s := &surface{}
		native := ffi.GetIDOfRect(ffi.GetID(objc.ID(classSurface), selAlloc), sel("initWithFrame:"), apple.Rect(0, 0, 400, 400))
		s.native = native
		views[native] = &view{surface: s}
		n := ffi.GetID(objc.ID(classView), selNew)
		ffi.SendBool(n, selSetWantsLayer, true)
		f := driver.Bounds{Size: driver.Size{Width: 400, Height: 400}}
		root := &view{kind: driver.KindView, native: n, content: n, surface: s, frame: f, framed: true,
			style: &driver.ViewStyle{Opacity: 1}, events: 1 << driver.EventPress}
		views[n] = root
		ffi.SendRect(n, selSetFrame, apple.Rect(0, 0, 400, 400))
		ffi.SendID(native, selAddSubview, n)
		defer func() {
			delete(views, n)
			delete(views, native)
			ffi.Send(n, selRelease)
			ffi.Send(native, selRelease)
		}()
		selHit := sel("hitTest:")
		if got := ffi.GetIDOfPoint(native, selHit, apple.CGPoint{X: 20, Y: 20}); got != n {
			b.Fatalf("hitTest: = %v, want the root view %v", got, n)
		}
		b.ReportAllocs()
		for b.Loop() {
			ffi.SendPoint(native, selHit, apple.CGPoint{X: 20, Y: 20})
		}
	})
}
