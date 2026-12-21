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
	ACGetService(self uintptr, iidAudioClock unsafe.Pointer, capture unsafe.Pointer) uintptr
	//c0:slot 3
	ACInitialize(self uintptr, shareMode uint32, flags uint32, bufferDuration int64, periodicity int64, format unsafe.Pointer, session unsafe.Pointer) uintptr
	//c0:slot 3
	MMCollGetCount(self uintptr, count *uint32) uintptr
	//c0:slot 4
	MMCollItem(self uintptr, i uintptr, dev unsafe.Pointer) uintptr
	//c0:slot 3
	MMDeviceActivate(self uintptr, iidAudioClient unsafe.Pointer, clsctxAll uintptr, a2 uintptr, client unsafe.Pointer) uintptr
	//c0:slot 5
	MMDeviceGetID(self uintptr, idPtr **uint16) uintptr
	//c0:slot 6
	MMDeviceGetState(self uintptr, state *uint32) uintptr
	//c0:slot 4
	MMDeviceOpenPropertyStore(self uintptr, a0 uintptr, store unsafe.Pointer) uintptr
	//c0:slot 3
	MMEnumEnumAudioEndpoints(self uintptr, mmFlowRender uintptr, mmDeviceStateActive uintptr, coll unsafe.Pointer) uintptr
	//c0:slot 4
	MMEnumGetDefaultAudioEndpoint(self uintptr, mmFlowRender uintptr, mmRoleConsole uintptr, dev unsafe.Pointer) uintptr
	//c0:slot 5
	MMEnumGetDevice(self uintptr, idWide *uint16, dev unsafe.Pointer) uintptr
	//c0:slot 6
	MMEnumRegisterEndpointNotificationCallback(self uintptr, notifier uintptr) uintptr
	//c0:slot 7
	MMEnumUnregisterEndpointNotificationCallback(self uintptr, notifier uintptr)
	//c0:slot 5
	MMPropStoreGetValue(self uintptr, pkeyWASAPIFriendlyName unsafe.Pointer, pv unsafe.Pointer) uintptr
}

// Leaves: WASAPI's client, render client and clock hand out buffers and read positions; the device's notifications come on threads of its own.
//
//c0:com noreenter
type audiooutputRender interface {
	//c0:slot 4
	ACGetBufferSize(self uintptr, bufferFrames *uint32) uintptr
	//c0:slot 6
	ACGetCurrentPadding(self uintptr, padding *uint32) uintptr
	//c0:slot 5
	ACGetStreamLatency(self uintptr, streamLat *int64) uintptr
	//c0:slot 12
	ACReset(self uintptr) uintptr
	//c0:slot 13
	ACSetEventHandle(self uintptr, bufferEvent uintptr) uintptr
	//c0:slot 10
	ACStart(self uintptr) uintptr
	//c0:slot 11
	ACStop(self uintptr)
	//c0:slot 3
	ArcGetBuffer(self uintptr, available uintptr, dataPtr unsafe.Pointer) uintptr
	//c0:slot 4
	ArcReleaseBuffer(self uintptr, available uintptr, a1 uintptr) uintptr
	//c0:slot 3
	ClkGetFrequency(self uintptr, freq *uint64) uintptr
	//c0:slot 4
	ClkGetPosition(self uintptr, devPos *uint64, qpcPos *uint64) uintptr
}
