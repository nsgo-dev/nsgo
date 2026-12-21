//go:build windows

package microphone

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

const (
	mmDeviceStateActive = 0x00000001
	stgmRead            = 0
	vtLPWSTR            = 31
	sOK                 = 0
	eNoInterface        = 0x80004002
)

var (
	iidIUnknown            = parseCOMGUID("00000000-0000-0000-C000-000000000046")
	iidIMMNotificationCli  = parseCOMGUID("7991EEC9-7E89-4D85-8390-6C703CEC60C0")
	pkeyDeviceFriendlyName = comPropertyKey{fmtid: parseCOMGUID("A45C254E-DF1C-4EFD-8020-67D146A850E0"), pid: 14}
)

type comPropertyKey struct {
	fmtid comGUID
	pid   uint32
}

// comPropVariant matches Windows PROPVARIANT for VT_LPWSTR: vt is at offset 0
// and the pwszVal pointer is at offset 8 on both 32-bit and 64-bit Windows.
type comPropVariant struct {
	vt  uint16
	r1  uint16
	r2  uint16
	r3  uint16
	val unsafe.Pointer
	pad uintptr
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	const maxLen = 1 << 16
	slice := unsafe.Slice(p, maxLen)
	for i, c := range slice {
		if c == 0 {
			return syscall.UTF16ToString(slice[:i])
		}
	}
	return ""
}

func readWASAPIDeviceID(dev *wasapiObj) string {
	if dev == nil {
		return ""
	}
	var idPtr *uint16
	if hr := dev.call(5 /*GetId*/, uintptr(unsafe.Pointer(&idPtr))); failedHR(hr) || idPtr == nil {
		return ""
	}
	defer ffi.CoTaskMemFree(unsafe.Pointer(idPtr))
	return utf16PtrToString(idPtr)
}

func readWASAPIDeviceName(dev *wasapiObj) string {
	if dev == nil {
		return ""
	}
	var store *wasapiObj
	if hr := dev.call(4 /*OpenPropertyStore*/, stgmRead, uintptr(unsafe.Pointer(&store))); failedHR(hr) || store == nil {
		return ""
	}
	defer store.release()
	var pv comPropVariant
	if hr := store.call(5 /*GetValue*/, uintptr(unsafe.Pointer(&pkeyDeviceFriendlyName)), uintptr(unsafe.Pointer(&pv))); failedHR(hr) {
		return ""
	}
	defer ffi.PropVariantClear(unsafe.Pointer(&pv))
	if pv.vt != vtLPWSTR || pv.val == nil {
		return ""
	}
	return utf16PtrToString((*uint16)(pv.val))
}

// systemDevices lists active Windows capture endpoints through WASAPI IMMDeviceEnumerator.
func systemDevices() []Device {
	if ffi.ModOle32.Load() != nil {
		return nil
	}
	result := make(chan []Device, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hr := ffi.CoInitializeEx(0, coinitMultithreaded)
		comInit := !failedHR(hr)
		if !comInit && uint32(hr) != rpcEChangedMode {
			result <- nil
			return
		}
		if comInit {
			defer ffi.CoUninitialize()
		}

		var enumerator *wasapiObj
		hr = ffi.CoCreateInstance(unsafe.Pointer(&clsidMMDeviceEnumerator), 0, clsctxAll, unsafe.Pointer(&iidIMMDeviceEnumerator), unsafe.Pointer(&enumerator))
		if failedHR(hr) || enumerator == nil {
			result <- nil
			return
		}
		defer enumerator.release()

		var defaultID string
		var defDev *wasapiObj
		if hr := enumerator.call(4 /*GetDefaultAudioEndpoint*/, eCapture, eConsole, uintptr(unsafe.Pointer(&defDev))); !failedHR(hr) && defDev != nil {
			defaultID = readWASAPIDeviceID(defDev)
			defDev.release()
		}

		var coll *wasapiObj
		if hr := enumerator.call(3 /*EnumAudioEndpoints*/, eCapture, mmDeviceStateActive, uintptr(unsafe.Pointer(&coll))); failedHR(hr) || coll == nil {
			result <- nil
			return
		}
		defer coll.release()

		var count uint32
		if hr := coll.call(3 /*GetCount*/, uintptr(unsafe.Pointer(&count))); failedHR(hr) || count == 0 {
			result <- nil
			return
		}

		devices := make([]Device, 0, count)
		for i := range count {
			var dev *wasapiObj
			if hr := coll.call(4 /*Item*/, uintptr(i), uintptr(unsafe.Pointer(&dev))); failedHR(hr) || dev == nil {
				continue
			}
			id := readWASAPIDeviceID(dev)
			name := readWASAPIDeviceName(dev)
			dev.release()
			if id == "" {
				continue
			}
			if name == "" {
				name = id
			}
			devices = append(devices, Device{ID: id, Name: name, Default: id == defaultID})
		}
		result <- devices
	}()
	return <-result
}

type micDeviceNotifier struct {
	vtbl *[8]uintptr
	refs atomic.Int32
}

var (
	micNotifierVtblOnce sync.Once
	micNotifierVtbl     [8]uintptr
	micNotifierPinned   *micDeviceNotifier
)

func initMicNotifierVtbl() {
	micNotifierVtblOnce.Do(func() {
		micNotifierVtbl = [8]uintptr{
			// 0: QueryInterface
			ffi.MicrophoneNotifyQueryInterface(func(n, iid unsafe.Pointer, out *unsafe.Pointer) uintptr {
				riid := (*comGUID)(iid)
				if out == nil {
					return eNoInterface
				}
				if riid != nil && (*riid == iidIUnknown || *riid == iidIMMNotificationCli) {
					(*micDeviceNotifier)(n).refs.Add(1)
					*out = n
					return sOK
				}
				*out = nil
				return eNoInterface
			}),
			// 1: AddRef
			ffi.MicrophoneNotifyAddRef(func(n unsafe.Pointer) uintptr {
				return uintptr((*micDeviceNotifier)(n).refs.Add(1))
			}),
			// 2: Release
			ffi.MicrophoneNotifyRelease(func(n unsafe.Pointer) uintptr {
				return uintptr((*micDeviceNotifier)(n).refs.Add(-1))
			}),
			// 3: OnDeviceStateChanged
			ffi.MicrophoneNotifyDeviceStateChanged(func(unsafe.Pointer, *uint16, uint32) uintptr {
				if !reachable() {
					devicesChanged()
				}
				return sOK
			}),
			// 4: OnDeviceAdded
			ffi.MicrophoneNotifyDeviceAdded(func(unsafe.Pointer, *uint16) uintptr {
				if !reachable() {
					devicesChanged()
				}
				return sOK
			}),
			// 5: OnDeviceRemoved
			ffi.MicrophoneNotifyDeviceRemoved(func(unsafe.Pointer, *uint16) uintptr {
				if !reachable() {
					devicesChanged()
				}
				return sOK
			}),
			// 6: OnDefaultDeviceChanged
			ffi.MicrophoneNotifyDefaultDeviceChanged(func(_ unsafe.Pointer, flow, role uint32, _ *uint16) uintptr {
				if flow == eCapture && role == eConsole && !reachable() {
					devicesChanged()
				}
				return sOK
			}),
			// 7: OnPropertyValueChanged
			ffi.IgnoredPropertyValueChanged(),
		}
	})
}

// watchSystemDevices registers a process-lifetime IMMNotificationClient on WASAPI
// so WatchDevices hears capture endpoint connect/disconnect and default changes.
func watchSystemDevices() {
	if ffi.ModOle32.Load() != nil {
		return
	}
	initMicNotifierVtbl()
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hr := ffi.CoInitializeEx(0, coinitMultithreaded)
		comInit := !failedHR(hr)
		if !comInit && uint32(hr) != rpcEChangedMode {
			return
		}
		if comInit {
			defer ffi.CoUninitialize()
		}

		var enumerator *wasapiObj
		hr = ffi.CoCreateInstance(unsafe.Pointer(&clsidMMDeviceEnumerator), 0, clsctxAll, unsafe.Pointer(&iidIMMDeviceEnumerator), unsafe.Pointer(&enumerator))
		if failedHR(hr) || enumerator == nil {
			return
		}
		defer enumerator.release()

		n := &micDeviceNotifier{vtbl: &micNotifierVtbl}
		n.refs.Store(1)
		micNotifierPinned = n
		if hr := enumerator.call(6 /*RegisterEndpointNotificationCallback*/, uintptr(unsafe.Pointer(n))); failedHR(hr) {
			return
		}
		// Keep the COM apartment and enumerator alive for the life of the process.
		select {}
	}()
}
