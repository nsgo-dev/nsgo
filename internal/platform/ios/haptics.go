//go:build ios

package ios

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const coreHaptics = "/System/Library/Frameworks/CoreHaptics.framework/CoreHaptics"

var (
	hapticPatternsAvailableOnce sync.Once
	hapticPatternsAvailableVal  bool
)

func hapticPatternsAvailable() bool {
	hapticPatternsAvailableOnce.Do(func() {
		hapticPatternsAvailableVal = func() bool {
			if _, err := purego.Dlopen(coreHaptics, purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
				return false
			}
			hardware := ffi.GetID(objc.ID(apple.Class("CHHapticEngine")), sel("capabilitiesForHardware"))
			return ffi.GetBool(hardware, sel("supportsHaptics"))
		}()
	})
	return hapticPatternsAvailableVal
}

type hapticIDs struct{ transient, continuous, intensity, sharpness objc.ID }

var (
	hapticSymbolsOnce sync.Once
	hapticSymbolsVal  hapticIDs
)

func hapticSymbols() hapticIDs {
	hapticSymbolsOnce.Do(func() {
		hapticSymbolsVal = func() hapticIDs {
			return hapticIDs{
				transient:  apple.Global(coreHaptics, "CHHapticEventTypeHapticTransient"),
				continuous: apple.Global(coreHaptics, "CHHapticEventTypeHapticContinuous"),
				intensity:  apple.Global(coreHaptics, "CHHapticEventParameterIDHapticIntensity"),
				sharpness:  apple.Global(coreHaptics, "CHHapticEventParameterIDHapticSharpness"),
			}
		}()
	})
	return hapticSymbolsVal
}

// Core Haptics is process-wide. Only the surface playing the current
// pattern can stop it when that surface closes or leaves the foreground.
var hapticPlayback struct {
	engine, player objc.ID
	owner          *surface
}

func (s *surface) playHapticPattern(pattern *driver.HapticPattern) {
	if pattern == nil {
		s.stopHapticPattern()
		return
	}
	if !s.env.HapticPatterns || appLifecycle() == driver.LifecycleBackground {
		return
	}
	if hapticPlayback.owner != nil {
		hapticPlayback.owner.stopHapticPattern()
	}
	const noError = objc.ID(0)
	if hapticPlayback.engine == 0 {
		hapticPlayback.engine = ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("CHHapticEngine")), selAlloc), sel("initAndReturnError:"), noError)
		ffi.SendBool(hapticPlayback.engine, sel("setPlaysHapticsOnly:"), true)
		ffi.SendBool(hapticPlayback.engine, sel("setAutoShutdownEnabled:"), true)
	}
	engine := hapticPlayback.engine
	if engine == 0 || !ffi.GetBoolOfID(engine, sel("startAndReturnError:"), noError) {
		return
	}
	symbols := hapticSymbols()
	if symbols.transient == 0 || symbols.continuous == 0 || symbols.intensity == 0 || symbols.sharpness == 0 {
		return
	}
	array := objc.ID(apple.Class("NSMutableArray"))
	events := ffi.GetIDOfUint(array, sel("arrayWithCapacity:"), uint(len(*pattern)))
	paramClass := objc.ID(apple.Class("CHHapticEventParameter"))
	eventClass := objc.ID(apple.Class("CHHapticEvent"))
	for _, event := range *pattern {
		params := ffi.GetIDOfUint(array, sel("arrayWithCapacity:"), uint(2))
		intensity := ffi.GetIDOfIDFloat32(ffi.GetID(paramClass, selAlloc), sel("initWithParameterID:value:"), symbols.intensity, event.Intensity)
		sharpness := ffi.GetIDOfIDFloat32(ffi.GetID(paramClass, selAlloc), sel("initWithParameterID:value:"), symbols.sharpness, event.Sharpness)
		if intensity == 0 || sharpness == 0 {
			ffi.Send(intensity, selRelease)
			ffi.Send(sharpness, selRelease)
			return
		}
		ffi.SendID(params, sel("addObject:"), intensity)
		ffi.SendID(params, sel("addObject:"), sharpness)
		ffi.Send(intensity, selRelease)
		ffi.Send(sharpness, selRelease)
		pulse := ffi.GetID(eventClass, selAlloc)
		if event.Duration > 0 {
			pulse = ffi.GetIDOfIDIDFloatFloat(pulse, sel("initWithEventType:parameters:relativeTime:duration:"), symbols.continuous, params, event.At.Seconds(), event.Duration.Seconds())
		} else {
			pulse = ffi.GetIDOfIDIDFloat(pulse, sel("initWithEventType:parameters:relativeTime:"), symbols.transient, params, event.At.Seconds())
		}
		if pulse == 0 {
			return
		}
		ffi.SendID(events, sel("addObject:"), pulse)
		ffi.Send(pulse, selRelease)
	}
	obj := ffi.GetIDOfIDIDID(ffi.GetID(objc.ID(apple.Class("CHHapticPattern")), selAlloc), sel("initWithEvents:parameters:error:"), events, ffi.GetID(objc.ID(apple.Class("NSArray")), sel("array")), noError)
	if obj == 0 {
		return
	}
	defer ffi.Send(obj, selRelease)
	player := ffi.GetIDOfIDID(engine, sel("createPlayerWithPattern:error:"), obj, noError)
	if player != 0 && ffi.GetBoolOfFloatID(player, sel("startAtTime:error:"), float64(0), noError) {
		hapticPlayback.player, hapticPlayback.owner = ffi.GetID(player, sel("retain")), s
	}
}

func (s *surface) stopHapticPattern() {
	if hapticPlayback.owner == s {
		ffi.SendFloatID(hapticPlayback.player, sel("stopAtTime:error:"), float64(0), objc.ID(0))
		ffi.Send(hapticPlayback.player, selRelease)
		hapticPlayback.player = 0
		hapticPlayback.owner = nil
	}
}

// haptic plays h (driver.ItemHaptic) through UIKit's feedback generators,
// which play nothing on a device without a Taptic Engine or with system
// haptics off; tvOS has none of them.
func haptic(h driver.Haptic) {
	// UIImpactFeedbackStyle's and UINotificationFeedbackType's values.
	impacts := map[driver.Haptic]int{driver.HapticLight: 0, driver.HapticMedium: 1, driver.HapticHeavy: 2,
		driver.HapticSoft: 3, driver.HapticRigid: 4}
	outcomes := map[driver.Haptic]int{driver.HapticSuccess: 0, driver.HapticWarning: 1, driver.HapticError: 2}
	var gen objc.ID
	switch {
	case h == driver.HapticSelection:
		if c := apple.Class("UISelectionFeedbackGenerator"); c != 0 {
			gen = ffi.GetID(objc.ID(c), selNew)
			ffi.Send(gen, sel("selectionChanged"))
		}
	case h >= driver.HapticLight && h <= driver.HapticRigid:
		// initWithStyle: is deprecated from iOS 17.5 for one made for a
		// view, which iOS 15 lacks.
		if c := apple.Class("UIImpactFeedbackGenerator"); c != 0 {
			gen = ffi.GetIDOfInt(ffi.GetID(objc.ID(c), selAlloc), sel("initWithStyle:"), impacts[h])
			ffi.Send(gen, sel("impactOccurred"))
		}
	default:
		if c := apple.Class("UINotificationFeedbackGenerator"); c != 0 {
			gen = ffi.GetID(objc.ID(c), selNew)
			ffi.SendInt(gen, sel("notificationOccurred:"), outcomes[h])
		}
	}
	if gen != 0 {
		ffi.Send(gen, selRelease)
	}
}
