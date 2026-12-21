//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiooutput.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiooutputMethods interface {
	//c0:slot 14
	ACGetService(self uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr
	//c0:slot 3
	ACInitialize(self uintptr, shareMode uint32, streamFlags uint32, hnsBufferDuration int64, hnsPeriodicity int64, pFormat unsafe.Pointer, audioSessionGuid unsafe.Pointer) uintptr
	//c0:slot 3
	MMCollGetCount(self uintptr, pcDevices *uint32) uintptr
	//c0:slot 4
	MMCollItem(self uintptr, nDevice uintptr, ppDevice unsafe.Pointer) uintptr
	//c0:slot 3
	MMDeviceActivate(self uintptr, iid unsafe.Pointer, dwClsCtx uintptr, pActivationParams uintptr, ppInterface unsafe.Pointer) uintptr
	//c0:slot 5
	MMDeviceGetID(self uintptr, ppstrId **uint16) uintptr
	//c0:slot 6
	MMDeviceGetState(self uintptr, pdwState *uint32) uintptr
	//c0:slot 4
	MMDeviceOpenPropertyStore(self uintptr, stgmAccess uintptr, ppProperties unsafe.Pointer) uintptr
	//c0:slot 3
	MMEnumEnumAudioEndpoints(self uintptr, dataFlow uintptr, dwStateMask uintptr, ppDevices unsafe.Pointer) uintptr
	//c0:slot 4
	MMEnumGetDefaultAudioEndpoint(self uintptr, dataFlow uintptr, role uintptr, ppEndpoint unsafe.Pointer) uintptr
	//c0:slot 5
	MMEnumGetDevice(self uintptr, pwstrId *uint16, ppDevice unsafe.Pointer) uintptr
	//c0:slot 6
	MMEnumRegisterEndpointNotificationCallback(self uintptr, pClient uintptr) uintptr
	//c0:slot 7
	MMEnumUnregisterEndpointNotificationCallback(self uintptr, pClient uintptr)
	//c0:slot 5
	MMPropStoreGetValue(self uintptr, key unsafe.Pointer, pv unsafe.Pointer) uintptr
}

// Leaves: WASAPI's client, render client and clock hand out buffers and read positions; the device's notifications come on threads of its own.
//
//c0:com noreenter
type audiooutputRender interface {
	//c0:slot 4
	ACGetBufferSize(self uintptr, pNumBufferFrames *uint32) uintptr
	//c0:slot 6
	ACGetCurrentPadding(self uintptr, pNumPaddingFrames *uint32) uintptr
	//c0:slot 5
	ACGetStreamLatency(self uintptr, phnsLatency *int64) uintptr
	//c0:slot 12
	ACReset(self uintptr) uintptr
	//c0:slot 13
	ACSetEventHandle(self uintptr, eventHandle uintptr) uintptr
	//c0:slot 10
	ACStart(self uintptr) uintptr
	//c0:slot 11
	ACStop(self uintptr)
	//c0:slot 3
	ArcGetBuffer(self uintptr, numFramesRequested uintptr, ppData unsafe.Pointer) uintptr
	//c0:slot 4
	ArcReleaseBuffer(self uintptr, numFramesWritten uintptr, dwFlags uintptr) uintptr
	//c0:slot 3
	ClkGetFrequency(self uintptr, pu64Frequency *uint64) uintptr
	//c0:slot 4
	ClkGetPosition(self uintptr, pu64Position *uint64, pu64QPCPosition *uint64) uintptr
}
