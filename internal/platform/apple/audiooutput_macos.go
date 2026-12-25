//go:build darwin && !ios

package apple

import (
	"bytes"
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/audiosession"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type pcmHardwareProperty struct {
	selector, scope, element uint32
}

const (
	macAudioSystemObject              = 1
	macPropDevices             uint32 = 0x64657623 // 'dev#'
	macPropDefaultOutputDevice uint32 = 0x644f7574 // 'dOut'
	macPropScopeGlobal         uint32 = 0x676c6f62 // 'glob'
	macPropScopeOutput         uint32 = 0x6f757470 // 'outp'
	macPropStreams             uint32 = 0x73746d23 // 'stm#'
	macPropDeviceUID           uint32 = 0x75696420 // 'uid '
	macPropObjectName          uint32 = 0x6c6e616d // 'lnam'
	macPropDeviceIsAlive       uint32 = 0x6c69766e // 'livn'
	macCFStringEncodingUTF8    uint32 = 0x08000100
)

var (
	pcmDefaultDevice = pcmHardwareProperty{macPropDefaultOutputDevice, macPropScopeGlobal, 0}
	pcmAllDevices    = pcmHardwareProperty{macPropDevices, macPropScopeGlobal, 0}
	pcmDeviceAlive   = pcmHardwareProperty{macPropDeviceIsAlive, macPropScopeGlobal, 0}
)

var pcmDevice struct {
	add, remove  func(uint32, *pcmHardwareProperty, uintptr, uintptr) int32
	size         func(uint32, *pcmHardwareProperty, uint32, unsafe.Pointer, *uint32) int32
	get          func(uint32, *pcmHardwareProperty, uint32, unsafe.Pointer, *uint32, unsafe.Pointer) int32
	stringLength func(uintptr) int
	stringMax    func(int, uint32) int
	copyString   func(uintptr, *byte, int, uint32) bool
	release      func(uintptr)
	changed      uintptr
}

var loadPCMDeviceOnce sync.Once

func loadPCMDevice() {
	loadPCMDeviceOnce.Do(func() {
		lib := load("/System/Library/Frameworks/CoreAudio.framework/CoreAudio")
		cf := load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
		purego.RegisterLibFunc(&pcmDevice.add, lib, "AudioObjectAddPropertyListener")
		purego.RegisterLibFunc(&pcmDevice.remove, lib, "AudioObjectRemovePropertyListener")
		purego.RegisterLibFunc(&pcmDevice.size, lib, "AudioObjectGetPropertyDataSize")
		purego.RegisterLibFunc(&pcmDevice.get, lib, "AudioObjectGetPropertyData")
		purego.RegisterLibFunc(&pcmDevice.stringLength, cf, "CFStringGetLength")
		purego.RegisterLibFunc(&pcmDevice.stringMax, cf, "CFStringGetMaximumSizeForEncoding")
		purego.RegisterLibFunc(&pcmDevice.copyString, cf, "CFStringGetCString")
		purego.RegisterLibFunc(&pcmDevice.release, cf, "CFRelease")
		pcmDevice.changed = purego.NewCallback(func(_, _ uint32, _ *pcmHardwareProperty, id uintptr) int32 {
			if o := pcmStreams.lookup(id); o != nil {
				go o.interrupt(errPCMRoute)
			}
			return 0
		})
	})
}

func macDeviceString(id, selector uint32) string {
	var text uintptr
	size := uint32(unsafe.Sizeof(text))
	if pcmDevice.get(id, &pcmHardwareProperty{selector, macPropScopeGlobal, 0}, 0, nil, &size, unsafe.Pointer(&text)) != 0 || text == 0 {
		return ""
	}
	defer pcmDevice.release(text)
	buf := make([]byte, pcmDevice.stringMax(pcmDevice.stringLength(text), macCFStringEncodingUTF8)+1)
	if !pcmDevice.copyString(text, &buf[0], len(buf), macCFStringEncodingUTF8) {
		return ""
	}
	if before, _, ok := bytes.Cut(buf, []byte{0}); ok {
		return string(before)
	}
	return string(buf)
}

// OutputDevices lists macOS CoreAudio HAL devices that have an output stream.
func OutputDevices() []driver.AudioOutputDevice {
	loadPCMDevice()
	var size uint32
	if pcmDevice.size(macAudioSystemObject, &pcmAllDevices, 0, nil, &size) != 0 || size == 0 {
		return nil
	}
	ids := make([]uint32, size/4)
	if pcmDevice.get(macAudioSystemObject, &pcmAllDevices, 0, nil, &size, unsafe.Pointer(&ids[0])) != 0 {
		return nil
	}
	ids = ids[:size/4]
	var defaultID uint32
	size = 4
	pcmDevice.get(macAudioSystemObject, &pcmDefaultDevice, 0, nil, &size, unsafe.Pointer(&defaultID))
	var devices []driver.AudioOutputDevice
	for _, id := range ids {
		var streams uint32
		if pcmDevice.size(id, &pcmHardwareProperty{macPropStreams, macPropScopeOutput, 0}, 0, nil, &streams) != 0 || streams == 0 {
			continue
		}
		uid := macDeviceString(id, macPropDeviceUID)
		if uid == "" {
			continue
		}
		name := macDeviceString(id, macPropObjectName)
		if name == "" {
			name = uid
		}
		devices = append(devices, driver.AudioOutputDevice{ID: uid, Name: name, Default: id == defaultID})
	}
	return devices
}

func macOutputDeviceID(uid string) (uint32, bool) {
	loadPCMDevice()
	var size uint32
	if pcmDevice.size(macAudioSystemObject, &pcmAllDevices, 0, nil, &size) != 0 || size == 0 {
		return 0, false
	}
	ids := make([]uint32, size/4)
	if pcmDevice.get(macAudioSystemObject, &pcmAllDevices, 0, nil, &size, unsafe.Pointer(&ids[0])) != 0 {
		return 0, false
	}
	for _, id := range ids[:size/4] {
		var streams uint32
		if pcmDevice.size(id, &pcmHardwareProperty{macPropStreams, macPropScopeOutput, 0}, 0, nil, &streams) != 0 || streams == 0 {
			continue
		}
		if macDeviceString(id, macPropDeviceUID) == uid {
			return id, true
		}
	}
	return 0, false
}

func selectOutputDevice(uid string) (uint32, error) {
	if uid == "" {
		return 0, nil
	}
	id, ok := macOutputDeviceID(uid)
	if !ok {
		return 0, driver.ErrAudioNoDevice
	}
	return id, nil
}

// SetOutputRoute returns ErrAudioRouteUnsupported on macOS.
func SetOutputRoute(driver.AudioOutputRoute) error { return driver.ErrAudioRouteUnsupported }

var errPCMRoute = errors.New("nsgo: audio: the output device changed")

func (o *audioOutput) watchRoute() func() {
	loadPCMDevice()
	if o.deviceID != 0 {
		devID := o.deviceID
		if pcmDevice.add(devID, &pcmDeviceAlive, pcmDevice.changed, o.id) != 0 {
			return nil
		}
		return func() { pcmDevice.remove(devID, &pcmDeviceAlive, pcmDevice.changed, o.id) }
	}
	if pcmDevice.add(macAudioSystemObject, &pcmDefaultDevice, pcmDevice.changed, o.id) != 0 {
		return nil
	}
	return func() { pcmDevice.remove(macAudioSystemObject, &pcmDefaultDevice, pcmDevice.changed, o.id) }
}

func (o *audioOutput) holdSession() (func(), error) {
	// The HAL buffer size is a device-wide setting. Use what this device is using.
	return audiosession.Hold(audiosession.Ambient)
}
