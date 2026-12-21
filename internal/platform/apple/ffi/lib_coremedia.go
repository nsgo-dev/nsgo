//go:build darwin

package ffi

import (
	"unsafe"
)

// CoreMedia's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreMediaCalls interface {
	//c0:fn symCMClockGetHostTimeClock
	CMClockGetHostTimeClock() uintptr
	//c0:fn symCMSampleBufferCreateForImageBuffer
	CMSampleBufferCreateForImageBuffer(a0 uintptr, a1 uintptr, a2 bool, a3 uintptr, a4 uintptr, a5 uintptr, a6 unsafe.Pointer, a7 *uintptr) int32
	//c0:fn symCMTimebaseSetRate
	CMTimebaseSetRate(a0 uintptr, a1 float64) int32
	//c0:fn symCMTimebaseSetTime
	CMTimebaseSetTime(a0 uintptr, a1 CMTime) int32
	//c0:fn symCMVideoFormatDescriptionCreateForImageBuffer
	CMVideoFormatDescriptionCreateForImageBuffer(a0 uintptr, a1 uintptr, a2 *uintptr) int32
}

// CoreMedia's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreMediaLeaves interface {
	// CoreMedia getters read stored values, and a timebase is created in C
	// alone.
	//c0:fn symCMSampleBufferGetImageBuffer
	CMSampleBufferGetImageBuffer(a0 uintptr) uintptr
	//c0:fn symCMSampleBufferGetSampleAttachmentsArray
	CMSampleBufferGetSampleAttachmentsArray(a0 uintptr, a1 bool) uintptr
	//c0:fn symCMTimebaseCreateWithSourceClock
	CMTimebaseCreateWithSourceClock(a0 uintptr, a1 uintptr, a2 *uintptr) int32
	//c0:fn symCMTimebaseGetTime
	CMTimebaseGetTime(a0 uintptr) CMTime
	//c0:fn symCMSampleBufferGetPresentationTimeStamp
	CMSampleBufferGetPresentationTimeStamp(a0 uintptr) CMTime
	//c0:fn symCMVideoFormatDescriptionGetDimensions
	CMVideoFormatDescriptionGetDimensions(a0 uintptr) int64
}

var (
	symCMClockGetHostTimeClock                      uintptr
	symCMSampleBufferCreateForImageBuffer           uintptr
	symCMSampleBufferGetImageBuffer                 uintptr
	symCMSampleBufferGetSampleAttachmentsArray      uintptr
	symCMTimebaseCreateWithSourceClock              uintptr
	symCMTimebaseGetTime                            uintptr
	symCMTimebaseSetRate                            uintptr
	symCMTimebaseSetTime                            uintptr
	symCMVideoFormatDescriptionCreateForImageBuffer uintptr
	symCMSampleBufferGetPresentationTimeStamp       uintptr
	symCMVideoFormatDescriptionGetDimensions        uintptr
)

func init() {
	coreMediaLib.bind(&symCMClockGetHostTimeClock, "CMClockGetHostTimeClock")
	coreMediaLib.bind(&symCMSampleBufferCreateForImageBuffer, "CMSampleBufferCreateForImageBuffer")
	coreMediaLib.bind(&symCMSampleBufferGetImageBuffer, "CMSampleBufferGetImageBuffer")
	coreMediaLib.bind(&symCMSampleBufferGetSampleAttachmentsArray, "CMSampleBufferGetSampleAttachmentsArray")
	coreMediaLib.bind(&symCMTimebaseCreateWithSourceClock, "CMTimebaseCreateWithSourceClock")
	coreMediaLib.bind(&symCMTimebaseGetTime, "CMTimebaseGetTime")
	coreMediaLib.bind(&symCMTimebaseSetRate, "CMTimebaseSetRate")
	coreMediaLib.bind(&symCMTimebaseSetTime, "CMTimebaseSetTime")
	coreMediaLib.bind(&symCMVideoFormatDescriptionCreateForImageBuffer, "CMVideoFormatDescriptionCreateForImageBuffer")
	coreMediaLib.bind(&symCMSampleBufferGetPresentationTimeStamp, "CMSampleBufferGetPresentationTimeStamp")
	coreMediaLib.bind(&symCMVideoFormatDescriptionGetDimensions, "CMVideoFormatDescriptionGetDimensions")
}
