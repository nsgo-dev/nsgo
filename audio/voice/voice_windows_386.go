//go:build windows && 386 && !nsgotui && !nsgoandroidhost

package voice

import (
	"syscall"
	"unsafe"
)

// winNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// On 386 stdcall, the 20-byte PROPERTYKEY parameter is passed by value as five 32-bit words.
func winNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_, _, _, _, _, _, _ uintptr) uintptr { return 0 })
}

// winCallACInitialize invokes IAudioClient::Initialize on 386 stdcall, splitting
// each 64-bit REFERENCE_TIME argument into low and high 32-bit words.
//
//go:uintptrescapes
func winCallACInitialize(client *winCOMObj, shareMode, flags uintptr, bufHns, periodHns int64, wfx *winWaveFormatEx) uintptr {
	b := uint64(bufHns)
	p := uint64(periodHns)
	return client.call(
		winACInitialize,
		shareMode,
		flags,
		uintptr(b),
		uintptr(b>>32),
		uintptr(p),
		uintptr(p>>32),
		uintptr(unsafe.Pointer(wfx)),
		0,
	)
}
