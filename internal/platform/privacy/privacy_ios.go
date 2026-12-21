//go:build ios

package privacy

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	mediaPlayerPath = "/System/Library/Frameworks/MediaPlayer.framework/MediaPlayer"
	coreMotionPath  = "/System/Library/Frameworks/CoreMotion.framework/CoreMotion"
	uikitPath       = "/System/Library/Frameworks/UIKit.framework/UIKit"
)

// mediaLibrary is MPMediaLibrary, 0 where the system has none, as tvOS has not.
func mediaLibrary() objc.ID {
	if !loaded(mediaPlayerPath) {
		return 0
	}
	if lib := class("MPMediaLibrary"); responds(lib, "authorizationStatus") {
		return lib
	}
	return 0
}

// platformStatus answers the media library, motion, and what only Macs keep, which iOS has not.
func platformStatus(name string) int {
	switch name {
	case driver.PermissionMediaLibrary:
		lib := mediaLibrary()
		if lib == 0 {
			return driver.PermissionUnavailable
		}
		return fromTCC(ffi.GetInt(lib, sel("authorizationStatus")))
	case driver.PermissionMotion:
		if !loaded(coreMotionPath) {
			return driver.PermissionUnavailable
		}
		cm := class("CMMotionManager")
		if cm == 0 {
			return driver.PermissionUnavailable
		}
		if !responds(cm, "authorizationStatus") {
			return driver.PermissionGranted
		}
		return fromTCC(ffi.GetInt(cm, sel("authorizationStatus")))
	}
	return driver.PermissionUnavailable
}

// platformAsks says Request answers name with platformRequest: what only Macs keep and what sensors handle.
func platformAsks(name string) bool {
	switch name {
	case driver.PermissionMicrophone, driver.PermissionCamera, driver.PermissionContacts,
		driver.PermissionCalendars, driver.PermissionReminders, driver.PermissionPhotos,
		driver.PermissionBluetooth, driver.PermissionMediaLibrary, driver.PermissionTracking:
		return false
	}
	return true
}

func platformRequest(name string) int { return Status(name) }

// platformAskOnce asks for the media library.
func platformAskOnce(name string, answer func(int)) {
	block := objcblock.New(func(objc.Block, int) { answer(Status(name)) })
	ffi.SendBlock(mediaLibrary(), sel("requestAuthorization:"), block)
	ffi.BlockRelease(block)
}

// DeclaresUsage reports whether the app's Info.plist declares key, as iOS ends an app that asks for what it declares no reason for.
func DeclaresUsage(key string) bool {
	bundle := ffi.GetID(class("NSBundle"), sel("mainBundle"))
	declared := false
	withString(key, func(k objc.ID) { declared = ffi.GetIDOfID(bundle, sel("objectForInfoDictionaryKey:"), k) != 0 })
	return declared
}

// appIsActive reports whether UIApplication is in UIApplicationStateActive. Must run on the main thread.
func appIsActive() bool {
	app := ffi.GetID(class("UIApplication"), sel("sharedApplication"))
	if app == 0 {
		return true
	}
	const uiApplicationStateActive = 0
	return ffi.GetInt(app, sel("applicationState")) == uiApplicationStateActive
}

func onMainQueue(fn func()) {
	queue := ffi.GetID(class("NSOperationQueue"), sel("mainQueue"))
	block := objcblock.New(func(objc.Block) { fn() })
	ffi.SendBlock(queue, sel("addOperationWithBlock:"), block)
	ffi.BlockRelease(block)
}

// whenAppActive invokes fn on the main queue once the app is active (UIApplicationStateActive).
// iOS 15 and later ignore ATTrackingManager requests made while the app is not active.
func whenAppActive(fn func()) {
	var wait func()
	wait = func() {
		if appIsActive() {
			fn()
			return
		}
		noteName := global(uikitPath, "UIApplicationDidBecomeActiveNotification")
		if noteName == 0 {
			fn()
			return
		}
		center := ffi.GetID(class("NSNotificationCenter"), sel("defaultCenter"))
		queue := ffi.GetID(class("NSOperationQueue"), sel("mainQueue"))
		var token objc.ID
		var once sync.Once
		block := objcblock.New(func(_ objc.Block, _ objc.ID) {
			once.Do(func() {
				if token != 0 {
					ffi.SendID(center, sel("removeObserver:"), token)
					ffi.Send(token, sel("release"))
					token = 0
				}
				// Defer one turn onto the main queue so UIApplication.applicationState
				// has finished transitioning to active before ATT checks it.
				onMainQueue(wait)
			})
		})
		token = ffi.GetID(ffi.GetIDOfIDIDIDBlock(center, sel("addObserverForName:object:queue:usingBlock:"), noteName, objc.ID(0), queue, block), sel("retain"))
		ffi.BlockRelease(block)
	}
	onMainQueue(wait)
}
