//go:build darwin && !ios

package microphone

import (
	"bytes"
	"errors"
	"fmt"
	"structs"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

// enterSession does nothing on macOS, whose recordings need no session
// and end only when stopped.
func enterSession(func(bool)) (leave func(), err error) { return func() {}, nil }

// checkUsageDescription stands in front of the permission prompt: macOS asks on behalf of the responsible process, which an app started from another app is not, and aborts this one when that process declares no usage description. Where the system cannot name that process, it lets the prompt go ahead.
func checkUsageDescription() error {
	if executable, ok := privacy.ResponsibleExecutable(); ok && !privacy.DeclaresUsage("NSMicrophoneUsageDescription") {
		return fmt.Errorf("%w: %s", ErrNoUsageDescription, executable)
	}
	return nil
}

const (
	kAudioObjectSystemObject                 = 1
	kAudioHardwarePropertyDevices            = 0x64657623 // 'dev#'
	kAudioHardwarePropertyDefaultInputDevice = 0x64496E20 // 'dIn '
	kAudioObjectPropertyScopeGlobal          = 0x676C6F62 // 'glob'
	kAudioDevicePropertyScopeInput           = 0x696E7074 // 'inpt'
	kAudioDevicePropertyStreams              = 0x73746D23 // 'stm#'
	kAudioDevicePropertyDeviceUID            = 0x75696420 // 'uid '
	kAudioObjectPropertyName                 = 0x6C6E616D // 'lnam'
	kAudioQueuePropertyCurrentDevice         = 0x61716364 // 'aqcd'
	kCFStringEncodingUTF8                    = 0x08000100
)

// propertyAddress is AudioObjectPropertyAddress.
type propertyAddress struct {
	_        structs.HostLayout
	selector uint32
	scope    uint32
	element  uint32
}

// coreAudio is the HAL, which lists the inputs and tells when they change, and the CoreFoundation strings its UIDs and names are.
var coreAudio struct {
	once sync.Once
	err  error
}

func loadCoreAudio() error {
	coreAudio.once.Do(func() {
		if !ffi.LoadCoreAudio() || !ffi.LoadAudioToolbox() || !ffi.LoadCoreFoundation() {
			coreAudio.err = errors.New("cannot load Core Audio")
		}
	})
	return coreAudio.err
}

// systemDevices lists the HAL's devices that have an input stream.
func systemDevices() []Device {
	if loadCoreAudio() != nil {
		return nil
	}
	all := &propertyAddress{selector: kAudioHardwarePropertyDevices, scope: kAudioObjectPropertyScopeGlobal}
	var size uint32
	if ffi.AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, unsafe.Pointer(all), 0, nil, &size) != 0 || size == 0 {
		return nil
	}
	ids := make([]uint32, size/4)
	if ffi.AudioObjectGetPropertyData(kAudioObjectSystemObject, unsafe.Pointer(all), 0, nil, &size, unsafe.Pointer(&ids[0])) != 0 {
		return nil
	}
	ids = ids[:size/4]
	var defaultID uint32
	size = 4
	ffi.AudioObjectGetPropertyData(kAudioObjectSystemObject, unsafe.Pointer(&propertyAddress{selector: kAudioHardwarePropertyDefaultInputDevice, scope: kAudioObjectPropertyScopeGlobal}), 0, nil, &size, unsafe.Pointer(&defaultID))
	var devices []Device
	for _, id := range ids {
		var streams uint32
		if ffi.AudioObjectGetPropertyDataSize(id, unsafe.Pointer(&propertyAddress{selector: kAudioDevicePropertyStreams, scope: kAudioDevicePropertyScopeInput}), 0, nil, &streams) != 0 || streams == 0 {
			continue
		}
		uid := deviceString(id, kAudioDevicePropertyDeviceUID)
		if uid == "" {
			continue
		}
		devices = append(devices, Device{ID: uid, Name: deviceString(id, kAudioObjectPropertyName), Default: id == defaultID})
	}
	return devices
}

// deviceString reads a device's CFString property, "" when it has none.
func deviceString(id, selector uint32) string {
	var text uintptr
	size := uint32(unsafe.Sizeof(text))
	if ffi.AudioObjectGetPropertyData(id, unsafe.Pointer(&propertyAddress{selector: selector, scope: kAudioObjectPropertyScopeGlobal}), 0, nil, &size, unsafe.Pointer(&text)) != 0 || text == 0 {
		return ""
	}
	defer ffi.Release(text)
	buffer := make([]byte, ffi.CFStringGetMaximumSizeForEncoding(ffi.CFStringGetLength(text), kCFStringEncodingUTF8)+1)
	if !ffi.CFStringGetCString(text, &buffer[0], len(buffer), kCFStringEncodingUTF8) {
		return ""
	}
	return string(buffer[:bytes.IndexByte(buffer, 0)])
}

// useDevice points an input queue that has not started at the device whose UID is uid.
func useDevice(queue uintptr, uid string) error {
	if err := loadCoreAudio(); err != nil {
		return fmt.Errorf("microphone: %w", err)
	}
	text := ffi.CFStringCreateWithCString(0, &append([]byte(uid), 0)[0], kCFStringEncodingUTF8)
	if text == 0 {
		return ErrNoDevice
	}
	defer ffi.Release(text)
	if status := ffi.AudioQueueSetProperty(queue, kAudioQueuePropertyCurrentDevice, unsafe.Pointer(&text), uint32(unsafe.Sizeof(text))); status != 0 {
		return fmt.Errorf("%w: AudioQueueSetProperty: %d", ErrNoDevice, status)
	}
	return nil
}

// watchSystemDevices has the HAL tell devicesChanged when its devices or its default input change, unless nsgotest's fake microphone is connected, for the life of the process.
func watchSystemDevices() {
	if loadCoreAudio() != nil {
		return
	}
	ffi.MicrophoneDevicesChanged = func(_, _ uint32, _ unsafe.Pointer, _ uintptr) int32 {
		// While nsgotest's fake microphone is connected, Devices lists the fake's inputs, so only the fake tells watchers of a change.
		if !reachable() {
			devicesChanged()
		}
		return 0
	}
	for _, selector := range []uint32{kAudioHardwarePropertyDevices, kAudioHardwarePropertyDefaultInputDevice} {
		ffi.AudioObjectAddPropertyListener(kAudioObjectSystemObject, unsafe.Pointer(&propertyAddress{selector: selector, scope: kAudioObjectPropertyScopeGlobal}), ffi.MicrophoneDevicesChangedCallback(), 0)
	}
}
