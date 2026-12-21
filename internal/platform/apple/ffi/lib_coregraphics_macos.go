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
	CGAssociateMouseAndMouseCursorPosition(connected uint32) int32
	//c0:fn symCGDisplayCopyAllDisplayModes
	CGDisplayCopyAllDisplayModes(display uint32, options uintptr) uintptr
	//c0:fn symCGDisplayCopyDisplayMode
	CGDisplayCopyDisplayMode(display uint32) uintptr
	//c0:fn symCGDisplayHideCursor
	CGDisplayHideCursor(display uint32) int32
	//c0:fn symCGDisplayModeGetPixelHeight
	CGDisplayModeGetPixelHeight(mode uintptr) uintptr
	//c0:fn symCGDisplayModeGetPixelWidth
	CGDisplayModeGetPixelWidth(mode uintptr) uintptr
	//c0:fn symCGDisplayModeGetRefreshRate
	CGDisplayModeGetRefreshRate(mode uintptr) float64
	//c0:fn symCGDisplayShowCursor
	CGDisplayShowCursor(display uint32) int32
	//c0:fn symCGEventCreate
	CGEventCreate(source uintptr) uintptr
	//c0:fn symCGEventCreateMouseEvent
	CGEventCreateMouseEvent(source uintptr, mouseType uint32, mouseCursorPosition CGPoint, mouseButton uint32) uintptr
	//c0:fn symCGEventCreateScrollWheelEvent2
	CGEventCreateScrollWheelEvent2(source uintptr, units uint32, wheelCount uint32, wheel1 int32, wheel2 int32, wheel3 int32) uintptr
	//c0:fn symCGEventGetLocation
	CGEventGetLocation(event uintptr) CGPoint
	//c0:fn symCGEventSetFlags
	CGEventSetFlags(event uintptr, flags uint64)
	//c0:fn symCGEventSetIntegerValueField
	CGEventSetIntegerValueField(event uintptr, field uint32, value int64)
	//c0:fn symCGEventSetLocation
	CGEventSetLocation(event uintptr, location CGPoint)
	//c0:fn symCGEventSourceButtonState
	CGEventSourceButtonState(stateID int32, button uint32) bool
	//c0:fn symCGEventSourceSecondsSinceLastEventType
	CGEventSourceSecondsSinceLastEventType(stateID int32, eventType uint32) float64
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
	CGWarpMouseCursorPosition(newCursorPosition CGPoint) int32
	//c0:fn symCGWindowLevelForKey
	CGWindowLevelForKey(key int32) int32
	//c0:fn symCGWindowListCopyWindowInfo
	CGWindowListCopyWindowInfo(option uint32, relativeToWindow uint32) objc.ID
	//c0:fn symCGWindowListCreateImage
	optCGWindowListCreateImage(screenBounds CGRect, listOption uint32, windowID uint32, imageOption uint32) uintptr
	//c0:fn symCGWindowListCreateImageFromArray
	optCGWindowListCreateImageFromArray(screenBounds CGRect, windowArray uintptr, imageOption uint32) uintptr
	//c0:fn symCGDisplayBounds
	CGDisplayBounds(display uint32) CGRect
	//c0:fn symCGDisplayIsBuiltin
	CGDisplayIsBuiltin(display uint32) bool
	//c0:fn symCGDisplayModeGetWidth
	CGDisplayModeGetWidth(mode uintptr) uintptr
}

// HasCGWindowListCreateImage reports whether CGWindowListCreateImage exists, once LoadCoreGraphics has run.
func HasCGWindowListCreateImage() bool { return symCGWindowListCreateImage != 0 }

// CGWindowListCreateImage calls the function of that name, which only some systems have, as macOS 15 obsoletes it: ask HasCGWindowListCreateImage first.
func CGWindowListCreateImage(bounds CGRect, option uint32, window uint32, imageOption uint32) uintptr {
	need(symCGWindowListCreateImage, "CGWindowListCreateImage")
	return optCGWindowListCreateImage(bounds, option, window, imageOption)
}

// HasCGWindowListCreateImageFromArray reports whether CGWindowListCreateImageFromArray exists, once LoadCoreGraphics has run.
func HasCGWindowListCreateImageFromArray() bool { return symCGWindowListCreateImageFromArray != 0 }

// CGWindowListCreateImageFromArray calls the function of that name, which only some systems have, as macOS 15 obsoletes it: ask HasCGWindowListCreateImageFromArray first.
func CGWindowListCreateImageFromArray(bounds CGRect, windows uintptr, imageOption uint32) uintptr {
	need(symCGWindowListCreateImageFromArray, "CGWindowListCreateImageFromArray")
	return optCGWindowListCreateImageFromArray(bounds, windows, imageOption)
}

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
	symCGDisplayBounds                        uintptr
	symCGDisplayIsBuiltin                     uintptr
	symCGDisplayModeGetWidth                  uintptr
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
	coreGraphicsLib.bind(&symCGDisplayBounds, "CGDisplayBounds")
	coreGraphicsLib.bind(&symCGDisplayIsBuiltin, "CGDisplayIsBuiltin")
	coreGraphicsLib.bind(&symCGDisplayModeGetWidth, "CGDisplayModeGetWidth")
}
