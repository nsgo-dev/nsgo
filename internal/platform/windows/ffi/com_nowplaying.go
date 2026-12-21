//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of nowplaying.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type nowplayingMethods interface {
	//c0:slot 32
	SMTCAddButton(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 13
	SMTCAddSeek(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 8
	SMTCCoverFromStream(self uintptr, stream uintptr, streamReference unsafe.Pointer) uintptr
	//c0:slot 16
	SMTCDisplayClear(self uintptr)
	//c0:slot 12
	SMTCDisplayGetMusic(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 11
	SMTCDisplaySetThumbnail(self uintptr, value uintptr)
	//c0:slot 7
	SMTCDisplaySetType(self uintptr, guidType uintptr)
	//c0:slot 17
	SMTCDisplayUpdate(self uintptr)
	//c0:slot 8
	SMTCGetDisplayUpdater(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	SMTCGetForWindow(self uintptr, appWindow uintptr, riid unsafe.Pointer, mediaTransportControl unsafe.Pointer) uintptr
	//c0:slot 6
	SMTCProperty(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 33
	SMTCRemoveButton(self uintptr, token uint64)
	//c0:slot 14
	SMTCRemoveSeek(self uintptr, token uint64)
	//c0:slot 11
	SMTCSetEnabled(self uintptr, value uintptr)
	//c0:slot 11
	SMTCSetRate(self uintptr, value float64)
	//c0:slot 7
	SMTCSetStatus(self uintptr, status uintptr)
	//c0:slot 9
	SMTCTimelineEnd(self uintptr, pIContentInfo uint64)
	//c0:slot 13
	SMTCTimelineMaxSeek(self uintptr, value uint64)
	//c0:slot 11
	SMTCTimelineMinSeek(self uintptr, value uint64)
	//c0:slot 15
	SMTCTimelinePosition(self uintptr, value uint64)
	//c0:slot 12
	SMTCUpdateTimeline(self uintptr, timelineProperties uintptr)
}
