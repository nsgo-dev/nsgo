//go:build windows

package ffi

import (
	"unsafe"
)

func ACGetBufferSize(self uintptr, bufferFrames *uint32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(bufferFrames)))
}

func ACGetCurrentPadding(self uintptr, padding *uint32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(padding)))
}

func ACGetService(self uintptr, iidAudioClock unsafe.Pointer, capture unsafe.Pointer) uintptr {
	return comCall(self, 14, uintptr(iidAudioClock), uintptr(capture))
}

func ACGetStreamLatency(self uintptr, streamLat *int64) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(streamLat)))
}

func ACInitialize(self uintptr, shareMode uint32, flags uint32, bufferDuration int64, periodicity int64, format unsafe.Pointer, session unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(shareMode), uintptr(flags), uintptr(uint32(bufferDuration)), uintptr(uint64(bufferDuration)>>32), uintptr(uint32(periodicity)), uintptr(uint64(periodicity)>>32), uintptr(format), uintptr(session))
}

func ACReset(self uintptr) uintptr {
	return comCall(self, 12)
}

func ACSetEventHandle(self uintptr, bufferEvent uintptr) uintptr {
	return comCall(self, 13, bufferEvent)
}

func ACStart(self uintptr) uintptr {
	return comCall(self, 10)
}

func ACStop(self uintptr) {
	comCall(self, 11)
}

func ArcGetBuffer(self uintptr, available uintptr, dataPtr unsafe.Pointer) uintptr {
	return comCall(self, 3, available, uintptr(dataPtr))
}

func ArcReleaseBuffer(self uintptr, available uintptr, a1 uintptr) uintptr {
	return comCall(self, 4, available, a1)
}

func ClkGetFrequency(self uintptr, freq *uint64) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(freq)))
}

func ClkGetPosition(self uintptr, devPos *uint64, qpcPos *uint64) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(devPos)), uintptr(unsafe.Pointer(qpcPos)))
}

func MMCollGetCount(self uintptr, count *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(count)))
}

func MMCollItem(self uintptr, i uintptr, dev unsafe.Pointer) uintptr {
	return comCall(self, 4, i, uintptr(dev))
}

func MMDeviceActivate(self uintptr, iidAudioClient unsafe.Pointer, clsctxAll uintptr, a2 uintptr, client unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(iidAudioClient), clsctxAll, a2, uintptr(client))
}

func MMDeviceGetID(self uintptr, idPtr **uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(idPtr)))
}

func MMDeviceGetState(self uintptr, state *uint32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(state)))
}

func MMDeviceOpenPropertyStore(self uintptr, a0 uintptr, store unsafe.Pointer) uintptr {
	return comCall(self, 4, a0, uintptr(store))
}

func MMEnumEnumAudioEndpoints(self uintptr, mmFlowRender uintptr, mmDeviceStateActive uintptr, coll unsafe.Pointer) uintptr {
	return comCall(self, 3, mmFlowRender, mmDeviceStateActive, uintptr(coll))
}

func MMEnumGetDefaultAudioEndpoint(self uintptr, mmFlowRender uintptr, mmRoleConsole uintptr, dev unsafe.Pointer) uintptr {
	return comCall(self, 4, mmFlowRender, mmRoleConsole, uintptr(dev))
}

func MMEnumGetDevice(self uintptr, idWide *uint16, dev unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(idWide)), uintptr(dev))
}

func MMEnumRegisterEndpointNotificationCallback(self uintptr, notifier uintptr) uintptr {
	return comCall(self, 6, notifier)
}

func MMEnumUnregisterEndpointNotificationCallback(self uintptr, notifier uintptr) {
	comCall(self, 7, notifier)
}

func MMPropStoreGetValue(self uintptr, pkeyWASAPIFriendlyName unsafe.Pointer, pv unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(pkeyWASAPIFriendlyName), uintptr(pv))
}
