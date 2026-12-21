//go:build windows && !386 && !nsgotui && !nsgoandroidhost

package voice

import (
	"unsafe"
)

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
