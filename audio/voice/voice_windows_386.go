//go:build windows && 386 && !nsgotui && !nsgoandroidhost

package voice

import (
	"unsafe"
)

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
