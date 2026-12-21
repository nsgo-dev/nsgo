//go:build darwin

package apple

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const (
	localAuthenticationPath = "/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication"

	// LAPolicy values, from LocalAuthentication's LAPublicDefines.h.
	laPolicyDeviceOwnerAuthenticationWithBiometrics = 1
	laPolicyDeviceOwnerAuthentication               = 2
)

var (
	loadLocalAuthenticationOnce sync.Once
	loadLocalAuthenticationVal  bool
)

func loadLocalAuthentication() bool {
	loadLocalAuthenticationOnce.Do(func() {
		loadLocalAuthenticationVal = func() bool {
			if _, err := purego.Dlopen(localAuthenticationPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return false
			}
			return Class("LAContext") != 0
		}()
	})
	return loadLocalAuthenticationVal
}

// biometricPolicy returns the LAPolicy for an authentication request:
// LAPolicyDeviceOwnerAuthentication when device credential fallback is allowed,
// otherwise LAPolicyDeviceOwnerAuthenticationWithBiometrics.
func biometricPolicy(allowDeviceCredential bool) int {
	if allowDeviceCredential {
		return laPolicyDeviceOwnerAuthentication
	}
	return laPolicyDeviceOwnerAuthenticationWithBiometrics
}

// HandleBiometric carries out a biometric or user-verification request on the
// main thread and dispatches its answer to the engine.
func HandleBiometric(it *driver.MountItem, dispatch func(driver.Event)) {
	id := it.Count
	if !loadLocalAuthentication() {
		dispatch(driver.NoBiometric(it))
		return
	}
	ctx := ffi.GetID(objc.ID(Class("LAContext")), sel("new"))
	if ctx == 0 {
		dispatch(driver.NoBiometric(it))
		return
	}
	if it.Kind == driver.ItemBiometricAvailability {
		defer ffi.Send(ctx, selRelease)
		if it.On {
			avail := 0
			if ffi.GetBoolOfIntID(ctx, sel("canEvaluatePolicy:error:"), laPolicyDeviceOwnerAuthentication, objc.ID(0)) {
				avail = 1
			}
			dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: avail})
			return
		}
		if !ffi.GetBoolOfIntID(ctx, sel("canEvaluatePolicy:error:"), laPolicyDeviceOwnerAuthenticationWithBiometrics, objc.ID(0)) {
			dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: driver.BiometricNone})
			return
		}
		kind := driver.BiometricNone
		switch ffi.GetInt(ctx, sel("biometryType")) {
		case 1: // LABiometryTypeTouchID
			kind = driver.BiometricFingerprint
		case 2: // LABiometryTypeFaceID
			kind = driver.BiometricFace
		}
		dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: kind})
		return
	}

	policy := biometricPolicy(it.On)
	// biometryType is set only once canEvaluatePolicy has run. Read the NSError
	// so an existing biometry lockout answers BiometricLockedOut rather than
	// BiometricUnavailable.
	var nsErr objc.ID
	if !ffi.GetBoolOfIntPtr(ctx, sel("canEvaluatePolicy:error:"), policy, unsafe.Pointer(&nsErr)) {
		result := driver.BiometricUnavailable
		if nsErr != 0 {
			result = biometricResult(ffi.GetInt(nsErr, sel("code")))
		}
		ffi.Send(ctx, selRelease)
		dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: result})
		return
	}
	needsFaceID := ffi.GetInt(ctx, sel("biometryType")) == 2 &&
		(!it.On || ffi.GetBoolOfIntID(ctx, sel("canEvaluatePolicy:error:"), laPolicyDeviceOwnerAuthenticationWithBiometrics, objc.ID(0)))
	if needsFaceID && !privacy.DeclaresUsage("NSFaceIDUsageDescription") {
		logging.Errorf("nsgo: biometric authentication needs NSFaceIDUsageDescription in the app's Info.plist (nsgo.yaml's apple.info)")
		ffi.Send(ctx, selRelease)
		dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: driver.BiometricFailure})
		return
	}
	reason := NSString(it.Value)
	block := objcblock.New(func(_ objc.Block, success bool, err objc.ID) {
		// Read the error here, as it is gone by the time the main thread runs.
		result := driver.BiometricFailure
		if success {
			result = driver.BiometricSuccess
		} else if err != 0 {
			result = biometricResult(ffi.GetInt(err, sel("code")))
		}
		OnMain(func() {
			ffi.Send(ctx, selRelease)
			dispatch(driver.Event{Kind: driver.EventBiometric, Count: id, Index: result})
		})
	})
	ffi.SendIntIDBlock(ctx, sel("evaluatePolicy:localizedReason:reply:"), policy, reason, block)
	ffi.BlockRelease(block)
}

// LAError codes, from LocalAuthentication's LAPublicDefines.h.
const (
	laErrorUserCancel           = -2
	laErrorUserFallback         = -3
	laErrorSystemCancel         = -4
	laErrorPasscodeNotSet       = -5
	laErrorBiometryNotAvailable = -6
	laErrorBiometryNotEnrolled  = -7
	laErrorBiometryLockout      = -8
	laErrorAppCancel            = -9
	laErrorNotInteractive       = -1004
)

// biometricResult answers a failed evaluation by its LAError code: a cancel by
// the user, the system or the app, or a press of the fallback button, is a
// cancel; a biometry lockout is locked out; missing hardware, enrolment or
// passcode and a context that cannot show a prompt are unavailable; anything
// else, such as a biometric that does not match, is a failure.
func biometricResult(code int) int {
	switch code {
	case laErrorUserCancel, laErrorUserFallback, laErrorSystemCancel, laErrorAppCancel:
		return driver.BiometricCancelled
	case laErrorBiometryLockout:
		return driver.BiometricLockedOut
	case laErrorPasscodeNotSet, laErrorBiometryNotAvailable, laErrorBiometryNotEnrolled, laErrorNotInteractive:
		return driver.BiometricUnavailable
	}
	return driver.BiometricFailure
}
