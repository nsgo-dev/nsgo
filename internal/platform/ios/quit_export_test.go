//go:build ios && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// EnterBackgroundForTest simulates the app entering the background through
// both the scene delegate's sceneDidEnterBackground: and UIKit's
// UIApplicationDidEnterBackgroundNotification, as UIKit delivers when the user
// leaves the app.
func EnterBackgroundForTest() {
	onMainSync(func() {
		if runner != nil && runner.window != 0 {
			scene := ffi.GetID(runner.window, sel("windowScene"))
			if scene != 0 {
				delegate := ffi.GetID(scene, sel("delegate"))
				if delegate != 0 && ffi.GetBoolOfSel(delegate, sel("respondsToSelector:"), sel("sceneDidEnterBackground:")) {
					ffi.SendID(delegate, sel("sceneDidEnterBackground:"), scene)
				}
			}
		}
		center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		ffi.SendIDID(center, sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationDidEnterBackgroundNotification"), app)
	})
}

// EnterForegroundForTest simulates the app returning to the foreground and
// becoming active again, re-arming background OnQuit handling.
func EnterForegroundForTest() {
	onMainSync(func() {
		if runner != nil && runner.window != 0 {
			scene := ffi.GetID(runner.window, sel("windowScene"))
			if scene != 0 {
				delegate := ffi.GetID(scene, sel("delegate"))
				if delegate != 0 && ffi.GetBoolOfSel(delegate, sel("respondsToSelector:"), sel("sceneWillEnterForeground:")) {
					ffi.SendID(delegate, sel("sceneWillEnterForeground:"), scene)
				}
			}
		}
		center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		ffi.SendIDID(center, sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationWillEnterForegroundNotification"), app)
		ffi.SendIDID(center, sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationDidBecomeActiveNotification"), app)
	})
}
