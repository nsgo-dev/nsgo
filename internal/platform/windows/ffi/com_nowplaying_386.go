//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func SMTCAddButton(self uintptr, buttons uintptr, buttons2 unsafe.Pointer) uintptr {
	return comCall(self, 32, buttons, uintptr(buttons2))
}

func SMTCAddSeek(self uintptr, seek uintptr, seek2 unsafe.Pointer) uintptr {
	return comCall(self, 13, seek, uintptr(seek2))
}

func SMTCCoverFromStream(self uintptr, random uintptr, thumb unsafe.Pointer) uintptr {
	return comCall(self, 8, random, uintptr(thumb))
}

func SMTCDisplayClear(self uintptr) {
	comCall(self, 16)
}

func SMTCDisplayGetMusic(self uintptr, music unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(music))
}

func SMTCDisplaySetThumbnail(self uintptr, thumb uintptr) {
	comCall(self, 11, thumb)
}

func SMTCDisplaySetType(self uintptr, a0 uintptr) {
	comCall(self, 7, a0)
}

func SMTCDisplayUpdate(self uintptr) {
	comCall(self, 17)
}

func SMTCGetDisplayUpdater(self uintptr, display unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(display))
}

func SMTCGetForWindow(self uintptr, hwnd uintptr, iidSMTC unsafe.Pointer, controls unsafe.Pointer) uintptr {
	return comCall(self, 6, hwnd, uintptr(iidSMTC), uintptr(controls))
}

func SMTCProperty(self uintptr, button unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(button))
}

func SMTCRemoveButton(self uintptr, value uint64) {
	comCall(self, 33, uintptr(uint32(value)), uintptr(value>>32))
}

func SMTCRemoveSeek(self uintptr, value uint64) {
	comCall(self, 14, uintptr(uint32(value)), uintptr(value>>32))
}

func SMTCSetEnabled(self uintptr, a0 uintptr) {
	comCall(self, 11, a0)
}

func SMTCSetRate(self uintptr, a0 float64) {
	comCall(self, 11, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func SMTCSetStatus(self uintptr, status uintptr) {
	comCall(self, 7, status)
}

func SMTCTimelineEnd(self uintptr, end uint64) {
	comCall(self, 9, uintptr(uint32(end)), uintptr(end>>32))
}

func SMTCTimelineMaxSeek(self uintptr, maximum uint64) {
	comCall(self, 13, uintptr(uint32(maximum)), uintptr(maximum>>32))
}

func SMTCTimelineMinSeek(self uintptr, minimum uint64) {
	comCall(self, 11, uintptr(uint32(minimum)), uintptr(minimum>>32))
}

func SMTCTimelinePosition(self uintptr, position uint64) {
	comCall(self, 15, uintptr(uint32(position)), uintptr(position>>32))
}

func SMTCUpdateTimeline(self uintptr, timeline uintptr) {
	comCall(self, 12, timeline)
}
