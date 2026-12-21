//go:build ios && (nsgotest || nsgoautomation)

package watchos

import (
	"errors"
	"os"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Native touch injection for the watchOS simulator. Under SwiftUI on the
// watchOS simulator, the app runs inside a UIApplication with a hosting
// UIWindow that accepts IOHID digitizer events via -[UIApplication
// _enqueueHIDEvent:]. Posting real digitizer events reaches SwiftUI's own
// ScrollView, TextField and DragGesture handlers as a finger does. On physical
// watches or whenever the private simulator symbols or key window are
// unavailable, watchHIDReady returns false and testSurface falls back cleanly.

var (
	watchHIDMu     sync.Mutex
	watchHIDLoaded bool
	watchHIDBroken atomic.Bool
)

func loadWatchHID() error {
	watchHIDMu.Lock()
	defer watchHIDMu.Unlock()
	if watchHIDLoaded {
		return nil
	}
	if !ffi.LoadIOKit() || !ffi.LoadBackBoardServices() || !ffi.LoadSystem() {
		return errors.New("watchos: IOKit or BackBoardServices did not load")
	}
	watchHIDLoaded = true
	return nil
}

func watchResponds(obj objc.ID, selName string) bool {
	if obj == 0 {
		return false
	}
	return ffi.GetBoolOfSel(obj, ffi.RegisterName("respondsToSelector:"), ffi.RegisterName(selName))
}

func watchWindowContext(w objc.ID) uint32 {
	if !watchResponds(w, "_contextId") {
		return 0
	}
	if watchResponds(w, "isHidden") && ffi.GetBool(w, ffi.RegisterName("isHidden")) {
		return 0
	}
	return uint32(ffi.GetUint(w, ffi.RegisterName("_contextId")))
}

// watchHostWindowTarget returns the shared UIApplication and the active
// hosting UIWindow's CoreAnimation context ID, or (0, 0) when unavailable.
// Must be called on the main thread.
func watchHostWindowTarget() (app objc.ID, contextID uint32) {
	cls := apple.Class("UIApplication")
	if cls == 0 {
		return 0, 0
	}
	app = ffi.GetID(objc.ID(cls), ffi.RegisterName("sharedApplication"))
	if !watchResponds(app, "_enqueueHIDEvent:") {
		return 0, 0
	}
	if watchResponds(app, "connectedScenes") {
		scenes := ffi.GetID(app, ffi.RegisterName("connectedScenes"))
		apple.ForEach(scenes, func(scene objc.ID) {
			if contextID != 0 {
				return
			}
			if watchResponds(scene, "keyWindow") {
				if ctx := watchWindowContext(ffi.GetID(scene, ffi.RegisterName("keyWindow"))); ctx != 0 {
					contextID = ctx
					return
				}
			}
			if watchResponds(scene, "windows") {
				apple.ForEach(ffi.GetID(scene, ffi.RegisterName("windows")), func(w objc.ID) {
					if contextID == 0 {
						contextID = watchWindowContext(w)
					}
				})
			}
		})
	}
	if contextID == 0 && watchResponds(app, "keyWindow") {
		contextID = watchWindowContext(ffi.GetID(app, ffi.RegisterName("keyWindow")))
	}
	if contextID == 0 && watchResponds(app, "windows") {
		apple.ForEach(ffi.GetID(app, ffi.RegisterName("windows")), func(w objc.ID) {
			if contextID == 0 {
				contextID = watchWindowContext(w)
			}
		})
	}
	if contextID == 0 {
		return 0, 0
	}
	return app, contextID
}

// watchHIDReady reports whether native simulator HID touches can be posted to
// SwiftUI's hosting window.
func watchHIDReady() bool {
	return watchShouldUseNativeHID(
		watchIsSimulatorEnv(os.Getenv),
		watchHIDBroken.Load(),
		loadWatchHID,
		func() bool {
			var ok bool
			onMainSync(func() {
				_, ctx := watchHostWindowTarget()
				ok = ctx != 0
			})
			return ok
		},
	)
}

// postWatchHIDTouchOnMain enqueues one IOHID digitizer touch event at p in ph
// into the hosting UIWindow on the main thread. Returns false if the window or
// HID allocator was unavailable.
func postWatchHIDTouchOnMain(p driver.Point, ph watchHIDPhase) bool {
	app, ctxID := watchHostWindowTarget()
	if app == 0 || ctxID == 0 || !ffi.HasIOHIDEventCreateDigitizerEvent() || !ffi.HasIOHIDEventCreateDigitizerFingerEvent() {
		return false
	}
	touching, mask := watchTouchPhaseHID(ph)
	now := ffi.MachAbsoluteTime()
	hand := ffi.IOHIDEventCreateDigitizerEvent(0, now, watchHIDTransducerHand, 0, 0, mask, 0, 0, 0, 0, 0, 0, touching, touching, 0)
	if hand == 0 {
		return false
	}
	ffi.IOHIDEventSetIntegerValue(hand, watchHIDFieldIntegrated, 1)
	finger := ffi.IOHIDEventCreateDigitizerFingerEvent(0, now, 1, 2, mask, float64(p.X), float64(p.Y), 0, float64(touching), 0, touching, touching, 0)
	if finger == 0 {
		apple.Release(hand)
		return false
	}
	ffi.IOHIDEventSetFloatValue(finger, watchHIDFieldMajorRadius, 5)
	ffi.IOHIDEventSetFloatValue(finger, watchHIDFieldMinorRadius, 5)
	ffi.IOHIDEventSetIntegerValue(finger, watchHIDFieldIntegrated, 1)
	ffi.IOHIDEventAppendEvent(hand, finger, 0)
	apple.Release(finger)

	ffi.IOHIDEventSetSenderID(hand, watchHIDTestSenderID)
	ffi.BKSHIDEventSetDigitizerInfo(hand, ctxID, 0, 0, 0, 0, 0)
	ffi.SendUintptr(app, ffi.RegisterName("_enqueueHIDEvent:"), hand)
	apple.Release(hand)
	return true
}
