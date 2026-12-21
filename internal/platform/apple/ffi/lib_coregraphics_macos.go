//go:build darwin && !ios

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// CoreGraphics' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreGraphicsCallsMacos interface {
	//c0:fn symCGAssociateMouseAndMouseCursorPosition
	CGAssociateMouseAndMouseCursorPosition(a0 uint32) int32
	//c0:fn symCGDisplayCopyAllDisplayModes
	CGDisplayCopyAllDisplayModes(a0 uint32, a1 uintptr) uintptr
	//c0:fn symCGDisplayCopyDisplayMode
	CGDisplayCopyDisplayMode(a0 uint32) uintptr
	//c0:fn symCGDisplayHideCursor
	CGDisplayHideCursor(a0 uint32) int32
	//c0:fn symCGDisplayModeGetPixelHeight
	CGDisplayModeGetPixelHeight(a0 uintptr) uintptr
	//c0:fn symCGDisplayModeGetPixelWidth
	CGDisplayModeGetPixelWidth(a0 uintptr) uintptr
	//c0:fn symCGDisplayModeGetRefreshRate
	CGDisplayModeGetRefreshRate(a0 uintptr) float64
	//c0:fn symCGDisplayShowCursor
	CGDisplayShowCursor(a0 uint32) int32
	//c0:fn symCGEventCreate
	CGEventCreate(a0 uintptr) uintptr
	//c0:fn symCGEventCreateMouseEvent
	CGEventCreateMouseEvent(source uintptr, mouseType uint32, pos CGPoint, button uint32) uintptr
	//c0:fn symCGEventCreateScrollWheelEvent2
	CGEventCreateScrollWheelEvent2(source uintptr, units uint32, count uint32, w1 int32, w2 int32, w3 int32) uintptr
	//c0:fn symCGEventGetLocation
	CGEventGetLocation(a0 uintptr) CGPoint
	//c0:fn symCGEventSetFlags
	CGEventSetFlags(event uintptr, flags uint64)
	//c0:fn symCGEventSetIntegerValueField
	CGEventSetIntegerValueField(event uintptr, field uint32, value int64)
	//c0:fn symCGEventSetLocation
	CGEventSetLocation(event uintptr, p CGPoint)
	//c0:fn symCGEventSourceButtonState
	CGEventSourceButtonState(state int32, button uint32) bool
	//c0:fn symCGEventSourceSecondsSinceLastEventType
	CGEventSourceSecondsSinceLastEventType(a0 int32, a1 uint32) float64
	//c0:fn symCGMainDisplayID
	CGMainDisplayID() uint32
	//c0:fn symCGPreflightListenEventAccess
	CGPreflightListenEventAccess() bool
	//c0:fn symCGPreflightScreenCaptureAccess
	CGPreflightScreenCaptureAccess() bool
	//c0:fn symCGRequestListenEventAccess
	CGRequestListenEventAccess() bool
	//c0:fn symCGRequestScreenCaptureAccess
	CGRequestScreenCaptureAccess() bool
	//c0:fn symCGSessionCopyCurrentDictionary
	CGSessionCopyCurrentDictionary() uintptr
	//c0:fn symCGWarpMouseCursorPosition
	CGWarpMouseCursorPosition(a0 CGPoint) int32
	//c0:fn symCGWindowLevelForKey
	CGWindowLevelForKey(key int32) int32
	//c0:fn symCGWindowListCopyWindowInfo
	CGWindowListCopyWindowInfo(option uint32, relativeTo uint32) objc.ID
	//c0:fn symCGWindowListCreateImage
	CGWindowListCreateImage(bounds CGRect, option uint32, window uint32, imageOption uint32) uintptr
	//c0:fn symCGWindowListCreateImageFromArray
	CGWindowListCreateImageFromArray(bounds CGRect, windows uintptr, imageOption uint32) uintptr
}

// HasCGAssociateMouseAndMouseCursorPosition reports whether CGAssociateMouseAndMouseCursorPosition exists, once LoadCoreGraphics has run.
func HasCGAssociateMouseAndMouseCursorPosition() bool {
	return symCGAssociateMouseAndMouseCursorPosition != 0
}

// HasCGDisplayCopyDisplayMode reports whether CGDisplayCopyDisplayMode exists, once LoadCoreGraphics has run.
func HasCGDisplayCopyDisplayMode() bool { return symCGDisplayCopyDisplayMode != 0 }

// HasCGEventGetLocation reports whether CGEventGetLocation exists, once LoadCoreGraphics has run.
func HasCGEventGetLocation() bool { return symCGEventGetLocation != 0 }

// HasCGEventSetLocation reports whether CGEventSetLocation exists, once LoadCoreGraphics has run.
func HasCGEventSetLocation() bool { return symCGEventSetLocation != 0 }

// HasCGEventSourceSecondsSinceLastEventType reports whether CGEventSourceSecondsSinceLastEventType exists, once LoadCoreGraphics has run.
func HasCGEventSourceSecondsSinceLastEventType() bool {
	return symCGEventSourceSecondsSinceLastEventType != 0
}

// HasCGPreflightListenEventAccess reports whether CGPreflightListenEventAccess exists, once LoadCoreGraphics has run.
func HasCGPreflightListenEventAccess() bool { return symCGPreflightListenEventAccess != 0 }

// HasCGPreflightScreenCaptureAccess reports whether CGPreflightScreenCaptureAccess exists, once LoadCoreGraphics has run.
func HasCGPreflightScreenCaptureAccess() bool { return symCGPreflightScreenCaptureAccess != 0 }

// HasCGRequestListenEventAccess reports whether CGRequestListenEventAccess exists, once LoadCoreGraphics has run.
func HasCGRequestListenEventAccess() bool { return symCGRequestListenEventAccess != 0 }

// HasCGRequestScreenCaptureAccess reports whether CGRequestScreenCaptureAccess exists, once LoadCoreGraphics has run.
func HasCGRequestScreenCaptureAccess() bool { return symCGRequestScreenCaptureAccess != 0 }

// HasCGWindowLevelForKey reports whether CGWindowLevelForKey exists, once LoadCoreGraphics has run.
func HasCGWindowLevelForKey() bool { return symCGWindowLevelForKey != 0 }

// HasCGWindowListCreateImage reports whether CGWindowListCreateImage exists, once LoadCoreGraphics has run.
func HasCGWindowListCreateImage() bool { return symCGWindowListCreateImage != 0 }

// HasCGWindowListCreateImageFromArray reports whether CGWindowListCreateImageFromArray exists, once LoadCoreGraphics has run.
func HasCGWindowListCreateImageFromArray() bool { return symCGWindowListCreateImageFromArray != 0 }

var (
	symCGAssociateMouseAndMouseCursorPosition uintptr
	symCGDisplayCopyAllDisplayModes           uintptr
	symCGDisplayCopyDisplayMode               uintptr
	symCGDisplayHideCursor                    uintptr
	symCGDisplayModeGetPixelHeight            uintptr
	symCGDisplayModeGetPixelWidth             uintptr
	symCGDisplayModeGetRefreshRate            uintptr
	symCGDisplayShowCursor                    uintptr
	symCGEventCreate                          uintptr
	symCGEventCreateMouseEvent                uintptr
	symCGEventCreateScrollWheelEvent2         uintptr
	symCGEventGetLocation                     uintptr
	symCGEventSetFlags                        uintptr
	symCGEventSetIntegerValueField            uintptr
	symCGEventSetLocation                     uintptr
	symCGEventSourceButtonState               uintptr
	symCGEventSourceSecondsSinceLastEventType uintptr
	symCGMainDisplayID                        uintptr
	symCGPreflightListenEventAccess           uintptr
	symCGPreflightScreenCaptureAccess         uintptr
	symCGRequestListenEventAccess             uintptr
	symCGRequestScreenCaptureAccess           uintptr
	symCGSessionCopyCurrentDictionary         uintptr
	symCGWarpMouseCursorPosition              uintptr
	symCGWindowLevelForKey                    uintptr
	symCGWindowListCopyWindowInfo             uintptr
	symCGWindowListCreateImage                uintptr
	symCGWindowListCreateImageFromArray       uintptr
)

func init() {
	coreGraphicsLib.bind(&symCGAssociateMouseAndMouseCursorPosition, "CGAssociateMouseAndMouseCursorPosition")
	coreGraphicsLib.bind(&symCGDisplayCopyAllDisplayModes, "CGDisplayCopyAllDisplayModes")
	coreGraphicsLib.bind(&symCGDisplayCopyDisplayMode, "CGDisplayCopyDisplayMode")
	coreGraphicsLib.bind(&symCGDisplayHideCursor, "CGDisplayHideCursor")
	coreGraphicsLib.bind(&symCGDisplayModeGetPixelHeight, "CGDisplayModeGetPixelHeight")
	coreGraphicsLib.bind(&symCGDisplayModeGetPixelWidth, "CGDisplayModeGetPixelWidth")
	coreGraphicsLib.bind(&symCGDisplayModeGetRefreshRate, "CGDisplayModeGetRefreshRate")
	coreGraphicsLib.bind(&symCGDisplayShowCursor, "CGDisplayShowCursor")
	coreGraphicsLib.bind(&symCGEventCreate, "CGEventCreate")
	coreGraphicsLib.bind(&symCGEventCreateMouseEvent, "CGEventCreateMouseEvent")
	coreGraphicsLib.bind(&symCGEventCreateScrollWheelEvent2, "CGEventCreateScrollWheelEvent2")
	coreGraphicsLib.bind(&symCGEventGetLocation, "CGEventGetLocation")
	coreGraphicsLib.bind(&symCGEventSetFlags, "CGEventSetFlags")
	coreGraphicsLib.bind(&symCGEventSetIntegerValueField, "CGEventSetIntegerValueField")
	coreGraphicsLib.bind(&symCGEventSetLocation, "CGEventSetLocation")
	coreGraphicsLib.bind(&symCGEventSourceButtonState, "CGEventSourceButtonState")
	coreGraphicsLib.bind(&symCGEventSourceSecondsSinceLastEventType, "CGEventSourceSecondsSinceLastEventType")
	coreGraphicsLib.bind(&symCGMainDisplayID, "CGMainDisplayID")
	coreGraphicsLib.bind(&symCGPreflightListenEventAccess, "CGPreflightListenEventAccess")
	coreGraphicsLib.bind(&symCGPreflightScreenCaptureAccess, "CGPreflightScreenCaptureAccess")
	coreGraphicsLib.bind(&symCGRequestListenEventAccess, "CGRequestListenEventAccess")
	coreGraphicsLib.bind(&symCGRequestScreenCaptureAccess, "CGRequestScreenCaptureAccess")
	coreGraphicsLib.bind(&symCGSessionCopyCurrentDictionary, "CGSessionCopyCurrentDictionary")
	coreGraphicsLib.bind(&symCGWarpMouseCursorPosition, "CGWarpMouseCursorPosition")
	coreGraphicsLib.bind(&symCGWindowLevelForKey, "CGWindowLevelForKey")
	coreGraphicsLib.bind(&symCGWindowListCopyWindowInfo, "CGWindowListCopyWindowInfo")
	coreGraphicsLib.bind(&symCGWindowListCreateImage, "CGWindowListCreateImage")
	coreGraphicsLib.bind(&symCGWindowListCreateImageFromArray, "CGWindowListCreateImageFromArray")
}
