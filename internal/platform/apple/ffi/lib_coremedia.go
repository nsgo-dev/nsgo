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
	CMSampleBufferCreateForImageBuffer(allocator uintptr, imageBuffer uintptr, dataReady bool, makeDataReadyCallback uintptr, makeDataReadyRefcon uintptr, formatDescription uintptr, sampleTiming unsafe.Pointer, sampleBufferOut *uintptr) int32
	//c0:fn symCMTimebaseSetRate
	CMTimebaseSetRate(timebase uintptr, rate float64) int32
	//c0:fn symCMTimebaseSetTime
	CMTimebaseSetTime(timebase uintptr, time CMTime) int32
	//c0:fn symCMVideoFormatDescriptionCreateForImageBuffer
	CMVideoFormatDescriptionCreateForImageBuffer(allocator uintptr, imageBuffer uintptr, formatDescriptionOut *uintptr) int32
}

// CoreMedia's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreMediaLeaves interface {
	// CoreMedia getters read stored values, and a timebase is created in C
	// alone.
	//c0:fn symCMSampleBufferGetImageBuffer
	CMSampleBufferGetImageBuffer(sbuf uintptr) uintptr
	//c0:fn symCMSampleBufferGetSampleAttachmentsArray
	CMSampleBufferGetSampleAttachmentsArray(sbuf uintptr, createIfNecessary bool) uintptr
	//c0:fn symCMTimebaseCreateWithSourceClock
	CMTimebaseCreateWithSourceClock(allocator uintptr, sourceClock uintptr, timebaseOut *uintptr) int32
	//c0:fn symCMTimebaseGetTime
	CMTimebaseGetTime(timebase uintptr) CMTime
	//c0:fn symCMSampleBufferGetPresentationTimeStamp
	CMSampleBufferGetPresentationTimeStamp(sbuf uintptr) CMTime
	//c0:fn symCMVideoFormatDescriptionGetDimensions
	CMVideoFormatDescriptionGetDimensions(videoDesc uintptr) int64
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
