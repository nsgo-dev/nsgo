//go:build ios && !tvos && !nsgowatch && !nsgotui && !nsgoandroidhost

package voice

import (
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/audiosession"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

var iosVoiceNames struct {
	once sync.Once
	m    map[string]objc.ID
}

func iosAVName(name string) objc.ID {
	iosVoiceNames.once.Do(func() {
		iosVoiceNames.m = map[string]objc.ID{}
		lib, err := purego.Dlopen("/System/Library/Frameworks/AVFAudio.framework/AVFAudio", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		for _, n := range []string{
			"AVAudioSessionInterruptionNotification",
			"AVAudioSessionInterruptionTypeKey",
			"AVAudioSessionRouteChangeNotification",
			"AVAudioSessionRouteChangeReasonKey",
			"AVAudioSessionMediaServicesWereLostNotification",
		} {
			if sym, err := purego.Dlsym(lib, n); err == nil {
				iosVoiceNames.m[n] = **(**objc.ID)(unsafe.Pointer(&sym))
			}
		}
	})
	return iosVoiceNames.m[name]
}

var (
	iosTVOnce sync.Once
	iosIsTV   bool
)

func isAppleVoiceUnsupported() bool {
	iosTVOnce.Do(func() {
		cls := ffi.GetClass("UIDevice")
		if cls == 0 {
			return
		}
		dev := ffi.GetID(objc.ID(cls), ffi.RegisterName("currentDevice"))
		if dev == 0 {
			return
		}
		const uiUserInterfaceIdiomTV = 2
		iosIsTV = ffi.GetInt(dev, ffi.RegisterName("userInterfaceIdiom")) == uiUserInterfaceIdiomTV
	})
	return iosIsTV
}

func checkAppleUsageDescription() error {
	if !privacy.DeclaresUsage("NSMicrophoneUsageDescription") {
		return ErrNoUsageDescription
	}
	return nil
}

func selectAppleDevices(_ uintptr, inputUID, outputUID string) error {
	if inputUID != "" || outputUID != "" {
		return ErrNoDevice
	}
	return nil
}

func toSessionRoute(r OutputRoute) audiosession.OutputRoute {
	switch r {
	case RouteSpeaker:
		return audiosession.RouteSpeaker
	case RouteEarpiece:
		return audiosession.RouteEarpiece
	case RouteBluetooth:
		return audiosession.RouteBluetooth
	default:
		return audiosession.RouteDefault
	}
}

func holdAppleSession(frameDur time.Duration, route OutputRoute) (func(), error) {
	rel, err := audiosession.HoldOutput(audiosession.VoiceChat, frameDur)
	if err != nil {
		return nil, err
	}
	if route != RouteDefault {
		_ = audiosession.SetOutputRoute(toSessionRoute(route))
	}
	return rel, nil
}

func setAppleOutputRoute(route OutputRoute) error {
	if isAppleVoiceUnsupported() {
		return ErrRouteUnsupported
	}
	return audiosession.SetOutputRoute(toSessionRoute(route))
}

func observeIOSNotification(center objc.ID, name objc.ID, fn func(objc.ID)) func() {
	if center == 0 || name == 0 {
		return func() {}
	}
	blk := objcblock.New(func(_ objc.Block, note objc.ID) {
		fn(note)
	})
	obs := ffi.GetIDOfIDIDIDBlock(center, ffi.RegisterName("addObserverForName:object:queue:usingBlock:"), name, objc.ID(0), objc.ID(0), blk)
	ffi.BlockRelease(blk)
	if obs == 0 {
		return func() {}
	}
	ffi.Send(obs, ffi.RegisterName("retain"))
	return func() {
		ffi.SendID(center, ffi.RegisterName("removeObserver:"), obs)
		ffi.Send(obs, ffi.RegisterName("release"))
	}
}

func watchAppleRoute(s *appleVoiceSession) func() {
	cls := ffi.GetClass("NSNotificationCenter")
	if cls == 0 {
		return nil
	}
	center := ffi.GetID(objc.ID(cls), ffi.RegisterName("defaultCenter"))
	if center == 0 {
		return nil
	}
	stopInt := observeIOSNotification(center, iosAVName("AVAudioSessionInterruptionNotification"), func(note objc.ID) {
		info := ffi.GetID(note, ffi.RegisterName("userInfo"))
		if info == 0 {
			return
		}
		val := ffi.GetIDOfID(info, ffi.RegisterName("objectForKey:"), iosAVName("AVAudioSessionInterruptionTypeKey"))
		// AVAudioSessionInterruptionTypeBegan == 1
		if val != 0 && ffi.GetUint(val, ffi.RegisterName("unsignedIntegerValue")) == 1 {
			go s.interrupt(ErrInterrupted)
		}
	})
	stopRoute := observeIOSNotification(center, iosAVName("AVAudioSessionRouteChangeNotification"), func(note objc.ID) {
		info := ffi.GetID(note, ffi.RegisterName("userInfo"))
		if info == 0 {
			return
		}
		val := ffi.GetIDOfID(info, ffi.RegisterName("objectForKey:"), iosAVName("AVAudioSessionRouteChangeReasonKey"))
		if val == 0 {
			return
		}
		reason := ffi.GetUint(val, ffi.RegisterName("unsignedIntegerValue"))
		switch reason {
		case 2: // OldDeviceUnavailable
			go s.notifyRouteChange(driver.AudioRouteDeviceUnavailable)
		case 1, 3, 4, 6, 7, 8: // NewDeviceAvailable, CategoryChange, Override, WakeFromSleep, NoSuitableRoute, RouteConfigurationChange
			go s.notifyRouteChange(driver.AudioRouteNewDevice)
		}
	})
	stopLost := observeIOSNotification(center, iosAVName("AVAudioSessionMediaServicesWereLostNotification"), func(objc.ID) {
		go s.interrupt(ErrInterrupted)
	})
	return func() {
		stopInt()
		stopRoute()
		stopLost()
	}
}
