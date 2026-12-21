//go:build darwin

package privacy

import (
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The frameworks that keep the permissions phones and Macs share, loaded as one is first asked about.
const (
	avFoundationPath            = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
	contactsPath                = "/System/Library/Frameworks/Contacts.framework/Contacts"
	eventKitPath                = "/System/Library/Frameworks/EventKit.framework/EventKit"
	photosPath                  = "/System/Library/Frameworks/Photos.framework/Photos"
	coreBluetoothPath           = "/System/Library/Frameworks/CoreBluetooth.framework/CoreBluetooth"
	coreLocationPath            = "/System/Library/Frameworks/CoreLocation.framework/CoreLocation"
	appTrackingTransparencyPath = "/System/Library/Frameworks/AppTrackingTransparency.framework/AppTrackingTransparency"
)

// The statuses of TCC as AVFoundation, Contacts, EventKit, Photos and CoreBluetooth number them; MediaPlayer swaps denied and restricted, which tell the same.
const (
	tccNotDetermined = 0
	tccAuthorized    = 3
	tccLimited       = 4

	attNotDetermined = 0
	attRestricted    = 1
	attDenied        = 2
	attAuthorized    = 3

	cnEntityTypeContacts = 0

	ekEntityTypeEvent    = 0
	ekEntityTypeReminder = 1

	phAccessLevelReadWrite = 2
)

// pollInterval is how often a request the system answers with no callback looks at the status again, and pollLimit how long it waits for the user.
const (
	pollInterval = 250 * time.Millisecond
	pollLimit    = 10 * time.Minute
)

var (
	frameworks sync.Map // path → whether it loaded
	// contactStore, eventStore and centralManager are kept: a request dies with its store, and CoreBluetooth asks while its manager lives.
	requestMu        sync.Mutex
	contactStore     objc.ID
	eventStore       objc.ID
	centralManager   objc.ID
	trackingRequests trackingRequester
)

// trackingRequester serializes App Tracking Transparency requests because iOS
// drops concurrent calls to ATTrackingManager and ignores requests made before
// the app is active.
type trackingRequester struct {
	mu      sync.Mutex
	pending bool
	waiters []func(int)
}

func (r *trackingRequester) request(
	answer func(int),
	whenActive func(func()),
	currentStatus func() int,
	prompt func(func(int)),
) {
	r.mu.Lock()
	r.waiters = append(r.waiters, answer)
	if r.pending {
		r.mu.Unlock()
		return
	}
	r.pending = true
	r.mu.Unlock()

	finish := func(status int) {
		r.mu.Lock()
		waiters := r.waiters
		r.waiters = nil
		r.pending = false
		r.mu.Unlock()
		for _, w := range waiters {
			w(status)
		}
	}

	whenActive(func() {
		if st := currentStatus(); st != driver.PermissionNotAsked {
			finish(st)
			return
		}
		prompt(finish)
	})
}

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

func class(name string) objc.ID { return objc.ID(ffi.GetClass(name)) }

// loaded loads the framework at path once, reporting whether it has one.
func loaded(path string) bool {
	if v, ok := frameworks.Load(path); ok {
		return v.(bool)
	}
	_, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	frameworks.Store(path, err == nil)
	return err == nil
}

// global reads the object the framework at path exports as name, 0 when it has none.
func global(path, name string) objc.ID {
	lib, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0
	}
	addr, err := purego.Dlsym(lib, name)
	if err != nil || addr == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&addr))
}

// withString passes fn an NSString of s, released once fn returns, so callers on goroutines without an autorelease pool leak nothing.
func withString(s string, fn func(objc.ID)) {
	b := append([]byte(s), 0)
	ns := ffi.GetIDOfPtr(ffi.GetID(class("NSString"), sel("alloc")), sel("initWithUTF8String:"), unsafe.Pointer(&b[0]))
	defer ffi.Send(ns, sel("release"))
	fn(ns)
}

func responds(o objc.ID, name string) bool {
	return o != 0 && ffi.GetBoolOfSel(o, sel("respondsToSelector:"), sel(name))
}

// fromTCC is the status of TCC's raw value v: EventKit's 4, write only, is not the access asked for, and MediaPlayer's 1 and 2 are both refusals.
func fromTCC(v int) int {
	switch v {
	case tccNotDetermined:
		return driver.PermissionNotAsked
	case tccAuthorized:
		return driver.PermissionGranted
	case 1, 2, 4:
		return driver.PermissionDenied
	}
	return driver.PermissionUnknown
}

// fromTCCLimited is fromTCC where raw 4 is limited access (PHAuthorizationStatusLimited, CNAuthorizationStatusLimited).
func fromTCCLimited(v int) int {
	if v == tccLimited {
		return driver.PermissionLimited
	}
	return fromTCC(v)
}

// fromTrackingStatus maps ATTrackingManagerAuthorizationStatus to driver.Permission*.
func fromTrackingStatus(v uint) int {
	switch v {
	case attNotDetermined:
		return driver.PermissionNotAsked
	case attRestricted, attDenied:
		return driver.PermissionDenied
	case attAuthorized:
		return driver.PermissionGranted
	}
	return driver.PermissionUnknown
}

func granted(ok bool) int {
	if ok {
		return driver.PermissionGranted
	}
	return driver.PermissionDenied
}

// Status is whether the app has the permission name (a driver.Permission* key), as a driver.Permission* status, without asking the user.
func Status(name string) int {
	switch name {
	case driver.PermissionMicrophone, driver.PermissionCamera:
		device, media := captureDevice(name)
		if device == 0 || media == 0 {
			return driver.PermissionUnavailable
		}
		return fromTCC(ffi.GetIntOfID(device, sel("authorizationStatusForMediaType:"), media))
	case driver.PermissionContacts:
		store := contactStoreClass()
		if store == 0 {
			return driver.PermissionUnavailable
		}
		return fromTCCLimited(ffi.GetIntOfInt(store, sel("authorizationStatusForEntityType:"), cnEntityTypeContacts))
	case driver.PermissionCalendars, driver.PermissionReminders:
		store := eventStoreClass()
		if store == 0 {
			return driver.PermissionUnavailable
		}
		return fromTCC(ffi.GetIntOfInt(store, sel("authorizationStatusForEntityType:"), entityType(name)))
	case driver.PermissionPhotos:
		lib := photoLibraryClass()
		if lib == 0 {
			return driver.PermissionUnavailable
		}
		if responds(lib, "authorizationStatusForAccessLevel:") {
			return fromTCCLimited(ffi.GetIntOfInt(lib, sel("authorizationStatusForAccessLevel:"), phAccessLevelReadWrite))
		}
		if responds(lib, "authorizationStatus") {
			return fromTCCLimited(ffi.GetInt(lib, sel("authorizationStatus")))
		}
		return driver.PermissionUnavailable
	case driver.PermissionBluetooth:
		if !loaded(coreBluetoothPath) {
			return driver.PermissionUnavailable
		}
		cb := class("CBManager")
		if !responds(cb, "authorization") {
			return driver.PermissionUnknown
		}
		return fromTCC(ffi.GetInt(cb, sel("authorization")))
	case driver.PermissionTracking:
		mgr := trackingManager()
		if mgr == 0 {
			return driver.PermissionUnavailable
		}
		return fromTrackingStatus(ffi.GetUint(mgr, sel("trackingAuthorizationStatus")))
	case driver.PermissionLocation, driver.PermissionBackgroundLocation:
		return locationStatus(name == driver.PermissionBackgroundLocation)
	}
	return platformStatus(name)
}

// Request asks the user for the permission name with the system's prompt, where it has one and has not asked yet, and calls answer with its status then, on any goroutine. When the Info.plist the system reads lacks the permission's usage description, it logs the key and answers driver.PermissionUnavailable without asking, as the system would end the app as it asks.
func Request(name string, answer func(status int)) {
	if platformAsks(name) {
		answer(platformRequest(name))
		return
	}
	if name == driver.PermissionTracking {
		requestTracking(answer)
		return
	}
	st := Status(name)
	if st != driver.PermissionNotAsked {
		answer(st)
		return
	}
	if key := usageKey(name); key != "" && !DeclaresUsage(key) {
		logging.Errorf("nsgo: requesting %s needs %s in the app's Info.plist (nsgo.yaml's apple.info)", name, key)
		answer(driver.PermissionUnavailable)
		return
	}
	switch name {
	case driver.PermissionMicrophone, driver.PermissionCamera:
		device, media := captureDevice(name)
		block := objcblock.New(func(objc.Block, bool) { answer(Status(name)) })
		ffi.SendIDBlock(device, sel("requestAccessForMediaType:completionHandler:"), media, block)
		ffi.BlockRelease(block)
	case driver.PermissionContacts:
		requestMu.Lock()
		if contactStore == 0 {
			contactStore = ffi.GetID(ffi.GetID(contactStoreClass(), sel("alloc")), sel("init"))
		}
		store := contactStore
		requestMu.Unlock()
		block := objcblock.New(func(objc.Block, bool, objc.ID) { answer(Status(name)) })
		ffi.SendIntBlock(store, sel("requestAccessForEntityType:completionHandler:"), cnEntityTypeContacts, block)
		ffi.BlockRelease(block)
	case driver.PermissionCalendars, driver.PermissionReminders:
		requestMu.Lock()
		if eventStore == 0 {
			eventStore = ffi.GetID(ffi.GetID(eventStoreClass(), sel("alloc")), sel("init"))
		}
		store := eventStore
		requestMu.Unlock()
		block := objcblock.New(func(objc.Block, bool, objc.ID) { answer(Status(name)) })
		switch {
		case fullAccess() && name == driver.PermissionCalendars:
			ffi.SendBlock(store, sel("requestFullAccessToEventsWithCompletion:"), block)
		case fullAccess():
			ffi.SendBlock(store, sel("requestFullAccessToRemindersWithCompletion:"), block)
		default:
			ffi.SendIntBlock(store, sel("requestAccessToEntityType:completion:"), entityType(name), block)
		}
		ffi.BlockRelease(block)
	case driver.PermissionPhotos:
		lib := photoLibraryClass()
		block := objcblock.New(func(_ objc.Block, status int) { answer(fromTCCLimited(status)) })
		if responds(lib, "requestAuthorizationForAccessLevel:handler:") {
			ffi.SendIntBlock(lib, sel("requestAuthorizationForAccessLevel:handler:"), phAccessLevelReadWrite, block)
		} else {
			ffi.SendBlock(lib, sel("requestAuthorization:"), block)
		}
		ffi.BlockRelease(block)
	case driver.PermissionBluetooth:
		requestMu.Lock()
		if centralManager == 0 {
			centralManager = newCentralManager()
		}
		requestMu.Unlock()
		// CoreBluetooth calls nothing back: wait for the status to change.
		go func() {
			for start := time.Now(); time.Since(start) < pollLimit; {
				time.Sleep(pollInterval)
				if st := Status(name); st != driver.PermissionNotAsked {
					answer(st)
					return
				}
			}
			answer(Status(name))
		}()
	default:
		platformAskOnce(name, answer)
	}
}

// newCentralManager makes the CBCentralManager whose creation shows Bluetooth's prompt, with no delegate, as the prompt shows without one.
func newCentralManager() objc.ID {
	options := centralManagerOptions()
	defer ffi.Send(options, sel("release"))
	return ffi.GetIDOfIDIDID(ffi.GetID(class("CBCentralManager"), sel("alloc")), sel("initWithDelegate:queue:options:"), objc.ID(0), objc.ID(0), options)
}

// centralManagerOptions are a new manager's options, for the caller to release: the power alert off, so asking for the permission while the radio is off does not also ask the user to turn it on.
func centralManagerOptions() objc.ID {
	options := ffi.GetID(ffi.GetID(class("NSMutableDictionary"), sel("alloc")), sel("init"))
	if key := global(coreBluetoothPath, "CBCentralManagerOptionShowPowerAlertKey"); key != 0 {
		no := ffi.GetIDOfBool(ffi.GetID(class("NSNumber"), sel("alloc")), sel("initWithBool:"), false)
		ffi.SendIDID(options, sel("setObject:forKey:"), no, key)
		ffi.Send(no, sel("release"))
	}
	return options
}

// usageKey is the Info.plist key that says why the app asks for the permission name.
func usageKey(name string) string {
	switch name {
	case driver.PermissionMicrophone:
		return "NSMicrophoneUsageDescription"
	case driver.PermissionCamera:
		return "NSCameraUsageDescription"
	case driver.PermissionContacts:
		return "NSContactsUsageDescription"
	case driver.PermissionCalendars:
		if fullAccess() {
			return "NSCalendarsFullAccessUsageDescription"
		}
		return "NSCalendarsUsageDescription"
	case driver.PermissionReminders:
		if fullAccess() {
			return "NSRemindersFullAccessUsageDescription"
		}
		return "NSRemindersUsageDescription"
	case driver.PermissionPhotos:
		return "NSPhotoLibraryUsageDescription"
	case driver.PermissionBluetooth:
		return "NSBluetoothAlwaysUsageDescription"
	case driver.PermissionMediaLibrary:
		return "NSAppleMusicUsageDescription"
	case driver.PermissionTracking:
		return "NSUserTrackingUsageDescription"
	}
	if _, ok := driver.AutomationTarget(name); ok {
		return "NSAppleEventsUsageDescription"
	}
	return ""
}

// capture is AVFoundation's media types, read once.
var capture struct {
	once         sync.Once
	audio, video objc.ID
}

// captureDevice is AVCaptureDevice and the media type of the microphone or the camera, 0 where the system has none.
func captureDevice(name string) (device, media objc.ID) {
	capture.once.Do(func() {
		if loaded(avFoundationPath) {
			capture.audio, capture.video = global(avFoundationPath, "AVMediaTypeAudio"), global(avFoundationPath, "AVMediaTypeVideo")
		}
	})
	media = capture.audio
	if name == driver.PermissionCamera {
		media = capture.video
	}
	device = class("AVCaptureDevice")
	if media == 0 || !responds(device, "authorizationStatusForMediaType:") {
		return 0, 0
	}
	return device, media
}

// contactStoreClass is CNContactStore, 0 where the system has no Contacts framework, as tvOS has not.
func contactStoreClass() objc.ID {
	if !loaded(contactsPath) {
		return 0
	}
	store := class("CNContactStore")
	if !responds(store, "authorizationStatusForEntityType:") {
		return 0
	}
	return store
}

// photoLibraryClass is PHPhotoLibrary, 0 where the system has no Photos framework.
func photoLibraryClass() objc.ID {
	if !loaded(photosPath) {
		return 0
	}
	return class("PHPhotoLibrary")
}

// trackingManager is ATTrackingManager, 0 where the system lacks AppTrackingTransparency (before iOS 14, tvOS 14 or macOS 11).
func trackingManager() objc.ID {
	if !loaded(appTrackingTransparencyPath) {
		return 0
	}
	mgr := class("ATTrackingManager")
	if !responds(mgr, "trackingAuthorizationStatus") {
		return 0
	}
	return mgr
}

// requestTracking handles App Tracking Transparency authorization, checking the
// Info.plist usage description before asking and deferring until the app is
// active on iOS/tvOS.
func requestTracking(answer func(status int)) {
	mgr := trackingManager()
	if mgr == 0 {
		answer(driver.PermissionUnavailable)
		return
	}
	if key := usageKey(driver.PermissionTracking); !DeclaresUsage(key) {
		logging.Errorf("nsgo: requesting %s needs %s in the app's Info.plist (nsgo.yaml's apple.info)", driver.PermissionTracking, key)
		answer(driver.PermissionUnavailable)
		return
	}
	if st := fromTrackingStatus(ffi.GetUint(mgr, sel("trackingAuthorizationStatus"))); st != driver.PermissionNotAsked {
		answer(st)
		return
	}
	if !responds(mgr, "requestTrackingAuthorizationWithCompletionHandler:") {
		answer(driver.PermissionUnavailable)
		return
	}
	trackingRequests.request(
		answer,
		whenAppActive,
		func() int { return Status(driver.PermissionTracking) },
		func(done func(int)) {
			block := objcblock.New(func(_ objc.Block, status uint) { done(fromTrackingStatus(status)) })
			ffi.SendBlock(mgr, sel("requestTrackingAuthorizationWithCompletionHandler:"), block)
			ffi.BlockRelease(block)
		},
	)
}

// locationStatus reads CLLocationManager's authorization status without asking, matching apple/sensors.go.
func locationStatus(background bool) int {
	if !loaded(coreLocationPath) {
		return driver.PermissionUnavailable
	}
	cl := class("CLLocationManager")
	if cl == 0 {
		return driver.PermissionUnavailable
	}
	if responds(cl, "locationServicesEnabled") && !ffi.GetBool(cl, sel("locationServicesEnabled")) {
		return driver.PermissionUnavailable
	}
	if background && !backgroundLocationDeclared() {
		return driver.PermissionUnavailable
	}
	if !responds(cl, "authorizationStatus") {
		return driver.PermissionUnknown
	}
	switch ffi.GetInt(cl, sel("authorizationStatus")) {
	case 0:
		return driver.PermissionNotAsked
	case 1, 2:
		return driver.PermissionDenied
	case 3, 4:
		return driver.PermissionGranted
	}
	return driver.PermissionUnknown
}

func backgroundLocationDeclared() bool {
	info := ffi.GetID(ffi.GetID(class("NSBundle"), sel("mainBundle")), sel("infoDictionary"))
	if info == 0 {
		return false
	}
	declared := false
	withString("UIBackgroundModes", func(key objc.ID) {
		modes := ffi.GetIDOfID(info, sel("objectForKey:"), key)
		if modes == 0 || !ffi.GetBoolOfID(modes, sel("isKindOfClass:"), class("NSArray")) {
			return
		}
		withString("location", func(loc objc.ID) {
			declared = ffi.GetBoolOfID(modes, sel("containsObject:"), loc)
		})
	})
	return declared
}

// eventStoreClass is EKEventStore, 0 where the system has no EventKit, as tvOS has not.
func eventStoreClass() objc.ID {
	if !loaded(eventKitPath) {
		return 0
	}
	return class("EKEventStore")
}

// fullAccess says EventKit asks for full access, as from macOS 14 and iOS 17, with keys of its own.
func fullAccess() bool {
	store := eventStoreClass()
	return store != 0 && ffi.GetBoolOfSel(store, sel("instancesRespondToSelector:"), sel("requestFullAccessToEventsWithCompletion:"))
}

func entityType(name string) int {
	if name == driver.PermissionReminders {
		return ekEntityTypeReminder
	}
	return ekEntityTypeEvent
}
