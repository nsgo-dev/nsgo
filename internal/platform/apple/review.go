//go:build darwin

package apple

import (
	"runtime"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var (
	storeReviewOnce sync.Once
	storeReviewVal1 objc.ID
	storeReviewVal2 objc.SEL
)

func storeReview() (objc.ID, objc.SEL) {
	storeReviewOnce.Do(func() {
		storeReviewVal1, storeReviewVal2 = func() (objc.ID, objc.SEL) {
			const framework = "/System/Library/Frameworks/StoreKit.framework/StoreKit"
			if _, err := loadOptional(framework); err != nil {
				return 0, 0
			}
			controller := objc.ID(Class("SKStoreReviewController"))
			if runtime.GOOS == "ios" {
				if command := sel("requestReviewInScene:"); ffi.GetBoolOfSel(controller, sel("respondsToSelector:"), command) {
					return controller, command
				}
			}
			if command := sel("requestReview"); ffi.GetBoolOfSel(controller, sel("respondsToSelector:"), command) {
				return controller, command
			}
			return 0, 0
		}()
	})
	return storeReviewVal1, storeReviewVal2
}

// ReviewAvailable reports whether this system has a StoreKit rating prompt.
func ReviewAvailable() bool {
	controller, _ := storeReview()
	return controller != 0
}

// RequestReview asks StoreKit to show a rating prompt on the main thread.
// Pass the calling surface's foreground-active scene on iOS and zero on macOS.
func RequestReview(scene objc.ID) {
	controller, command := storeReview()
	if controller == 0 {
		return
	}
	if command == sel("requestReviewInScene:") {
		if scene != 0 {
			ffi.SendID(controller, command, scene)
		}
		return
	}
	ffi.Send(controller, command)
}
