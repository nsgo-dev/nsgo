//go:build windows

package ffi

import (
	"unsafe"
)

func ACGetBufferSize(self uintptr, pNumBufferFrames *uint32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(pNumBufferFrames)))
}

func ACGetCurrentPadding(self uintptr, pNumPaddingFrames *uint32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(pNumPaddingFrames)))
}

func ACGetService(self uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	return comCall(self, 14, uintptr(riid), uintptr(ppv))
}

func ACGetStreamLatency(self uintptr, phnsLatency *int64) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(phnsLatency)))
}

func ACInitialize(self uintptr, shareMode uint32, streamFlags uint32, hnsBufferDuration int64, hnsPeriodicity int64, pFormat unsafe.Pointer, audioSessionGuid unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(shareMode), uintptr(streamFlags), uintptr(uint32(hnsBufferDuration)), uintptr(uint64(hnsBufferDuration)>>32), uintptr(uint32(hnsPeriodicity)), uintptr(uint64(hnsPeriodicity)>>32), uintptr(pFormat), uintptr(audioSessionGuid))
}

func ACReset(self uintptr) uintptr {
	return comCall(self, 12)
}

func ACSetEventHandle(self uintptr, eventHandle uintptr) uintptr {
	return comCall(self, 13, eventHandle)
}

func ACStart(self uintptr) uintptr {
	return comCall(self, 10)
}

func ACStop(self uintptr) {
	comCall(self, 11)
}

func ArcGetBuffer(self uintptr, numFramesRequested uintptr, ppData unsafe.Pointer) uintptr {
	return comCall(self, 3, numFramesRequested, uintptr(ppData))
}

func ArcReleaseBuffer(self uintptr, numFramesWritten uintptr, dwFlags uintptr) uintptr {
	return comCall(self, 4, numFramesWritten, dwFlags)
}

func ClkGetFrequency(self uintptr, pu64Frequency *uint64) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pu64Frequency)))
}

func ClkGetPosition(self uintptr, pu64Position *uint64, pu64QPCPosition *uint64) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(pu64Position)), uintptr(unsafe.Pointer(pu64QPCPosition)))
}

func MMCollGetCount(self uintptr, pcDevices *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(pcDevices)))
}

func MMCollItem(self uintptr, nDevice uintptr, ppDevice unsafe.Pointer) uintptr {
	return comCall(self, 4, nDevice, uintptr(ppDevice))
}

func MMDeviceActivate(self uintptr, iid unsafe.Pointer, dwClsCtx uintptr, pActivationParams uintptr, ppInterface unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(iid), dwClsCtx, pActivationParams, uintptr(ppInterface))
}

func MMDeviceGetID(self uintptr, ppstrId **uint16) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(ppstrId)))
}

func MMDeviceGetState(self uintptr, pdwState *uint32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(pdwState)))
}

func MMDeviceOpenPropertyStore(self uintptr, stgmAccess uintptr, ppProperties unsafe.Pointer) uintptr {
	return comCall(self, 4, stgmAccess, uintptr(ppProperties))
}

func MMEnumEnumAudioEndpoints(self uintptr, dataFlow uintptr, dwStateMask uintptr, ppDevices unsafe.Pointer) uintptr {
	return comCall(self, 3, dataFlow, dwStateMask, uintptr(ppDevices))
}

func MMEnumGetDefaultAudioEndpoint(self uintptr, dataFlow uintptr, role uintptr, ppEndpoint unsafe.Pointer) uintptr {
	return comCall(self, 4, dataFlow, role, uintptr(ppEndpoint))
}

func MMEnumGetDevice(self uintptr, pwstrId *uint16, ppDevice unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(unsafe.Pointer(pwstrId)), uintptr(ppDevice))
}

func MMEnumRegisterEndpointNotificationCallback(self uintptr, pClient uintptr) uintptr {
	return comCall(self, 6, pClient)
}

func MMEnumUnregisterEndpointNotificationCallback(self uintptr, pClient uintptr) {
	comCall(self, 7, pClient)
}

func MMPropStoreGetValue(self uintptr, key unsafe.Pointer, pv unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(key), uintptr(pv))
}
