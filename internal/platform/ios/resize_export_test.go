//go:build ios && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// WindowGeometryForTest reads the actual UIKit content bounds and safe area.
func WindowGeometryForTest() (size core.Size, safe core.Edges) {
	onMainSync(func() {
		b := ffi.GetRect(runner.native, selBounds)
		in := getEdgeInsets(runner.native, sel("safeAreaInsets"))
		size = core.Size{Width: core.Points(b.Size.Width), Height: core.Points(b.Size.Height)}
		safe = core.Edges{Top: core.Points(in.Top), Right: core.Points(in.Right), Bottom: core.Points(in.Bottom), Left: core.Points(in.Left)}
	})
	return
}

// NotifyKeyboardFrameForTest delivers one controlled keyboard notification, converting its surface-local rectangle to UIKit's screen coordinates. An empty frame hides it. This does not show or move the system keyboard.
func NotifyKeyboardFrameForTest(frame core.Bounds) {
	onMainSync(func() {
		space := ffi.GetID(ffi.GetID(runner.window, sel("screen")), sel("coordinateSpace"))
		local := apple.CGRect{Origin: apple.CGPoint{X: float64(frame.Origin.X), Y: float64(frame.Origin.Y)}, Size: apple.CGSize{Width: float64(frame.Size.Width), Height: float64(frame.Size.Height)}}
		screen := ffi.GetRectOfRectID(runner.native, sel("convertRect:toCoordinateSpace:"), local, space)
		value := ffi.GetIDOfRect(objc.ID(apple.Class("NSValue")), sel("valueWithCGRect:"), screen)
		info := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), value, apple.Global(uikitPath, "UIKeyboardFrameEndUserInfoKey"))
		note := ffi.GetIDOfIDIDID(objc.ID(apple.Class("NSNotification")), sel("notificationWithName:object:userInfo:"), apple.Global(uikitPath, "UIKeyboardWillChangeFrameNotification"), objc.ID(0), info)
		runner.keyboardMoved(note, frame.Size.Width <= 0 || frame.Size.Height <= 0)
	})
}
