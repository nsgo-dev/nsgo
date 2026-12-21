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
	SMTCAddButton(self uintptr, buttons uintptr, buttons2 unsafe.Pointer) uintptr
	//c0:slot 13
	SMTCAddSeek(self uintptr, seek uintptr, seek2 unsafe.Pointer) uintptr
	//c0:slot 8
	SMTCCoverFromStream(self uintptr, random uintptr, thumb unsafe.Pointer) uintptr
	//c0:slot 16
	SMTCDisplayClear(self uintptr)
	//c0:slot 12
	SMTCDisplayGetMusic(self uintptr, music unsafe.Pointer) uintptr
	//c0:slot 11
	SMTCDisplaySetThumbnail(self uintptr, thumb uintptr)
	//c0:slot 7
	SMTCDisplaySetType(self uintptr, a0 uintptr)
	//c0:slot 17
	SMTCDisplayUpdate(self uintptr)
	//c0:slot 8
	SMTCGetDisplayUpdater(self uintptr, display unsafe.Pointer) uintptr
	//c0:slot 6
	SMTCGetForWindow(self uintptr, hwnd uintptr, iidSMTC unsafe.Pointer, controls unsafe.Pointer) uintptr
	//c0:slot 6
	SMTCProperty(self uintptr, button unsafe.Pointer) uintptr
	//c0:slot 33
	SMTCRemoveButton(self uintptr, value uint64)
	//c0:slot 14
	SMTCRemoveSeek(self uintptr, value uint64)
	//c0:slot 11
	SMTCSetEnabled(self uintptr, a0 uintptr)
	//c0:slot 11
	SMTCSetRate(self uintptr, a0 float64)
	//c0:slot 7
	SMTCSetStatus(self uintptr, status uintptr)
	//c0:slot 9
	SMTCTimelineEnd(self uintptr, end uint64)
	//c0:slot 13
	SMTCTimelineMaxSeek(self uintptr, maximum uint64)
	//c0:slot 11
	SMTCTimelineMinSeek(self uintptr, minimum uint64)
	//c0:slot 15
	SMTCTimelinePosition(self uintptr, position uint64)
	//c0:slot 12
	SMTCUpdateTimeline(self uintptr, timeline uintptr)
}
