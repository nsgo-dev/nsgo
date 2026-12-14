//go:build windows && !386 && !nsgotui && !nsgoandroidhost

package voice

import (
	"syscall"
	"unsafe"
)

// winNotifyPropertyChangedSlot returns IMMNotificationClient::OnPropertyValueChanged.
// PROPERTYKEY is 20 bytes, passed by pointer as a single register argument on amd64 and arm64.
func winNotifyPropertyChangedSlot() uintptr {
	return syscall.NewCallback(func(_, _, _ uintptr) uintptr { return 0 })
}

// winCallACInitialize invokes IAudioClient::Initialize on 64-bit Windows where
// each 64-bit REFERENCE_TIME fits in a single argument register.
//
//go:uintptrescapes
func winCallACInitialize(client *winCOMObj, shareMode, flags uintptr, bufHns, periodHns int64, wfx *winWaveFormatEx) uintptr {
	return client.call(
		winACInitialize,
		shareMode,
		flags,
		uintptr(bufHns),
		uintptr(periodHns),
		uintptr(unsafe.Pointer(wfx)),
		0,
	)
}
