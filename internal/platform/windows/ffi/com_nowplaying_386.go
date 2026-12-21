//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func SMTCAddButton(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 32, handler, uintptr(token))
}

func SMTCAddSeek(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 13, handler, uintptr(token))
}

func SMTCCoverFromStream(self uintptr, stream uintptr, streamReference unsafe.Pointer) uintptr {
	return comCall(self, 8, stream, uintptr(streamReference))
}

func SMTCDisplayClear(self uintptr) {
	comCall(self, 16)
}

func SMTCDisplayGetMusic(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(value))
}

func SMTCDisplaySetThumbnail(self uintptr, value uintptr) {
	comCall(self, 11, value)
}

func SMTCDisplaySetType(self uintptr, guidType uintptr) {
	comCall(self, 7, guidType)
}

func SMTCDisplayUpdate(self uintptr) {
	comCall(self, 17)
}

func SMTCGetDisplayUpdater(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(value))
}

func SMTCGetForWindow(self uintptr, appWindow uintptr, riid unsafe.Pointer, mediaTransportControl unsafe.Pointer) uintptr {
	return comCall(self, 6, appWindow, uintptr(riid), uintptr(mediaTransportControl))
}

func SMTCProperty(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func SMTCRemoveButton(self uintptr, token uint64) {
	comCall(self, 33, uintptr(uint32(token)), uintptr(token>>32))
}

func SMTCRemoveSeek(self uintptr, token uint64) {
	comCall(self, 14, uintptr(uint32(token)), uintptr(token>>32))
}

func SMTCSetEnabled(self uintptr, value uintptr) {
	comCall(self, 11, value)
}

func SMTCSetRate(self uintptr, value float64) {
	comCall(self, 11, uintptr(uint32(math.Float64bits(value))), uintptr(math.Float64bits(value)>>32))
}

func SMTCSetStatus(self uintptr, status uintptr) {
	comCall(self, 7, status)
}

func SMTCTimelineEnd(self uintptr, pIContentInfo uint64) {
	comCall(self, 9, uintptr(uint32(pIContentInfo)), uintptr(pIContentInfo>>32))
}

func SMTCTimelineMaxSeek(self uintptr, value uint64) {
	comCall(self, 13, uintptr(uint32(value)), uintptr(value>>32))
}

func SMTCTimelineMinSeek(self uintptr, value uint64) {
	comCall(self, 11, uintptr(uint32(value)), uintptr(value>>32))
}

func SMTCTimelinePosition(self uintptr, value uint64) {
	comCall(self, 15, uintptr(uint32(value)), uintptr(value>>32))
}

func SMTCUpdateTimeline(self uintptr, timelineProperties uintptr) {
	comCall(self, 12, timelineProperties)
}
