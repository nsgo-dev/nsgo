//go:build darwin && !ios && !nsgotui && !nsgoandroidhost

package voice

import (
	"bytes"
	"fmt"
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

type macHALProp struct {
	selector, scope, element uint32
}

const (
	macAudioSysObj             uint32 = 1
	macPropDevices             uint32 = 0x64657623 // 'dev#'
	macPropDefaultInputDevice  uint32 = 0x64496e20 // 'dIn '
	macPropDefaultOutputDevice uint32 = 0x644f7574 // 'dOut'
	macPropScopeGlobal         uint32 = 0x676c6f62 // 'glob'
	macPropScopeInput          uint32 = 0x696e7074 // 'inpt'
	macPropScopeOutput         uint32 = 0x6f757470 // 'outp'
	macPropStreams             uint32 = 0x73746d23 // 'stm#'
	macPropDeviceUID           uint32 = 0x75696420 // 'uid '
	macPropDeviceIsAlive       uint32 = 0x6c69766e // 'livn'
	macCFStringEncodingUTF8    uint32 = 0x08000100
)

var (
	macAllDevicesProp   = macHALProp{macPropDevices, macPropScopeGlobal, 0}
	macDefaultInProp    = macHALProp{macPropDefaultInputDevice, macPropScopeGlobal, 0}
	macDefaultOutProp   = macHALProp{macPropDefaultOutputDevice, macPropScopeGlobal, 0}
	macDeviceIsAliveKey = macHALProp{macPropDeviceIsAlive, macPropScopeGlobal, 0}
)

var macHAL struct {
	once sync.Once
	ok   bool
}

func loadMacHAL() bool {
	macHAL.once.Do(func() {
		if !ffi.LoadCoreAudio() || !ffi.LoadCoreFoundation() {
			return
		}
		ffi.VoiceRouteChanged = func(_, _ uint32, _ unsafe.Pointer, id uintptr) int32 {
			if s := appleVoiceStreams.lookup(id); s != nil {
				go s.notifyRouteChange(driver.AudioRouteNewDevice)
			}
			return 0
		}
		ffi.VoiceDeviceAlive = func(_, _ uint32, _ unsafe.Pointer, id uintptr) int32 {
			if s := appleVoiceStreams.lookup(id); s != nil {
				go func() {
					s.notifyRouteChange(driver.AudioRouteDeviceUnavailable)
					s.interrupt(ErrInterrupted)
				}()
			}
			return 0
		}
		macHAL.ok = true
	})
	return macHAL.ok
}

func isAppleVoiceUnsupported() bool { return false }

func checkAppleUsageDescription() error {
	if executable, ok := privacy.ResponsibleExecutable(); ok && !privacy.DeclaresUsage("NSMicrophoneUsageDescription") {
		return fmt.Errorf("%w: %s", ErrNoUsageDescription, executable)
	}
	return nil
}

func macHALDeviceUID(id uint32) string {
	var text uintptr
	size := uint32(unsafe.Sizeof(text))
	if ffi.AudioObjectGetPropertyData(id, unsafe.Pointer(&macHALProp{macPropDeviceUID, macPropScopeGlobal, 0}), 0, nil, &size, unsafe.Pointer(&text)) != 0 || text == 0 {
		return ""
	}
	defer ffi.Release(text)
	buf := make([]byte, ffi.CFStringGetMaximumSizeForEncoding(ffi.CFStringGetLength(text), macCFStringEncodingUTF8)+1)
	if !ffi.CFStringGetCString(text, &buf[0], len(buf), macCFStringEncodingUTF8) {
		return ""
	}
	if before, _, ok := bytes.Cut(buf, []byte{0}); ok {
		return string(before)
	}
	return string(buf)
}

func macFindDevice(uid string, scope uint32) (uint32, bool) {
	if !loadMacHAL() {
		return 0, false
	}
	var size uint32
	if ffi.AudioObjectGetPropertyDataSize(macAudioSysObj, unsafe.Pointer(&macAllDevicesProp), 0, nil, &size) != 0 || size == 0 {
		return 0, false
	}
	ids := make([]uint32, size/4)
	if ffi.AudioObjectGetPropertyData(macAudioSysObj, unsafe.Pointer(&macAllDevicesProp), 0, nil, &size, unsafe.Pointer(&ids[0])) != 0 {
		return 0, false
	}
	for _, id := range ids[:size/4] {
		var streams uint32
		if ffi.AudioObjectGetPropertyDataSize(id, unsafe.Pointer(&macHALProp{macPropStreams, scope, 0}), 0, nil, &streams) != 0 || streams == 0 {
			continue
		}
		if macHALDeviceUID(id) == uid {
			return id, true
		}
	}
	return 0, false
}

func selectAppleDevices(unit uintptr, inputUID, outputUID string) error {
	if outputUID != "" {
		devID, ok := macFindDevice(outputUID, macPropScopeOutput)
		if !ok {
			return fmt.Errorf("%w: output %q", ErrNoDevice, outputUID)
		}
		if st := ffi.AudioUnitSetProperty(unit, auPropCurrentDevice, auScopeGlobal, 0, unsafe.Pointer(&devID), 4); st != 0 {
			return fmt.Errorf("%w: select output device OSStatus %d", ErrNoDevice, st)
		}
	}
	if inputUID != "" {
		devID, ok := macFindDevice(inputUID, macPropScopeInput)
		if !ok {
			return fmt.Errorf("%w: input %q", ErrNoDevice, inputUID)
		}
		// VoiceProcessingIO selects its input device via element 1 on macOS 10.15+.
		if st := ffi.AudioUnitSetProperty(unit, auPropCurrentDevice, auScopeGlobal, 1, unsafe.Pointer(&devID), 4); st != 0 {
			return fmt.Errorf("%w: select input device OSStatus %d", ErrNoDevice, st)
		}
	}
	return nil
}

func watchAppleRoute(s *appleVoiceSession) func() {
	if !loadMacHAL() {
		return nil
	}
	var cleanups []func()
	add := func(obj uint32, prop *macHALProp, cb uintptr) {
		if ffi.AudioObjectAddPropertyListener(obj, unsafe.Pointer(prop), cb, s.id) == 0 {
			cleanups = append(cleanups, func() { ffi.AudioObjectRemovePropertyListener(obj, unsafe.Pointer(prop), cb, s.id) })
		}
	}
	if s.cfg.OutputDevice != "" {
		if devID, ok := macFindDevice(s.cfg.OutputDevice, macPropScopeOutput); ok {
			add(devID, &macDeviceIsAliveKey, ffi.VoiceDeviceAliveCallback())
		}
	} else {
		add(macAudioSysObj, &macDefaultOutProp, ffi.VoiceRouteChangedCallback())
	}
	if s.cfg.InputDevice != "" {
		if devID, ok := macFindDevice(s.cfg.InputDevice, macPropScopeInput); ok {
			add(devID, &macDeviceIsAliveKey, ffi.VoiceDeviceAliveCallback())
		}
	} else {
		add(macAudioSysObj, &macDefaultInProp, ffi.VoiceRouteChangedCallback())
	}
	return func() {
		for _, fn := range cleanups {
			fn()
		}
	}
}

func holdAppleSession(time.Duration, OutputRoute) (func(), error) {
	return func() {}, nil
}

func setAppleOutputRoute(OutputRoute) error {
	return ErrRouteUnsupported
}
