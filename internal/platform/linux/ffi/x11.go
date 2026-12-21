//go:build linux && !android

package ffi

import "unsafe"

// x11Symbols holds the addresses of Xlib and its extensions's functions.
type x11Symbols struct {
	XChangeProperty              uintptr // XChangeProperty
	XChangeWindowAttributes      uintptr // XChangeWindowAttributes
	XCloseDisplay                uintptr // XCloseDisplay
	XCreateBitmapFromData        uintptr // XCreateBitmapFromData
	XCreatePixmapCursor          uintptr // XCreatePixmapCursor
	XCreateSimpleWindow          uintptr // XCreateSimpleWindow
	XCreateWindow                uintptr // XCreateWindow
	XDefaultRootWindow           uintptr // XDefaultRootWindow
	XDeleteProperty              uintptr // XDeleteProperty
	XDestroyImage                uintptr // XDestroyImage
	XDestroyWindow               uintptr // XDestroyWindow
	XESetWireToEventCookie       uintptr // XESetWireToEventCookie
	XFlush                       uintptr // XFlush
	XFree                        uintptr // XFree
	XFreeCursor                  uintptr // XFreeCursor
	XFreeEventData               uintptr // XFreeEventData
	XFreePixmap                  uintptr // XFreePixmap
	XGetClassHint                uintptr // XGetClassHint
	XGetEventData                uintptr // XGetEventData
	XGetGeometry                 uintptr // XGetGeometry
	XGetImage                    uintptr // XGetImage
	XGetInputFocus               uintptr // XGetInputFocus
	XGetPixel                    uintptr // XGetPixel
	XGetSelectionOwner           uintptr // XGetSelectionOwner
	XGetWMNormalHints            uintptr // XGetWMNormalHints
	XGetWindowAttributes         uintptr // XGetWindowAttributes
	XGetWindowProperty           uintptr // XGetWindowProperty
	XGrabKey                     uintptr // XGrabKey
	XGrabPointer                 uintptr // XGrabPointer
	XGrabServer                  uintptr // XGrabServer
	XIFreeDeviceInfo             uintptr // XIFreeDeviceInfo
	XIGetSelectedEvents          uintptr // XIGetSelectedEvents
	XIQueryDevice                uintptr // XIQueryDevice
	XISelectEvents               uintptr // XISelectEvents
	XInternAtom                  uintptr // XInternAtom
	XKeysymToKeycode             uintptr // XKeysymToKeycode
	XMapWindow                   uintptr // XMapWindow
	XMoveResizeWindow            uintptr // XMoveResizeWindow
	XMoveWindow                  uintptr // XMoveWindow
	XNextEvent                   uintptr // XNextEvent
	XNextRequest                 uintptr // XNextRequest
	XOpenDisplay                 uintptr // XOpenDisplay
	XPending                     uintptr // XPending
	XQueryExtension              uintptr // XQueryExtension
	XQueryPointer                uintptr // XQueryPointer
	XQueryTree                   uintptr // XQueryTree
	XRaiseWindow                 uintptr // XRaiseWindow
	XResizeWindow                uintptr // XResizeWindow
	XScreenSaverQueryExtension   uintptr // XScreenSaverQueryExtension
	XScreenSaverQueryInfo        uintptr // XScreenSaverQueryInfo
	XSelectInput                 uintptr // XSelectInput
	XSendEvent                   uintptr // XSendEvent
	XSetInputFocus               uintptr // XSetInputFocus
	XSetSelectionOwner           uintptr // XSetSelectionOwner
	XSetWMNormalHints            uintptr // XSetWMNormalHints
	XStringToKeysym              uintptr // XStringToKeysym
	XSync                        uintptr // XSync
	XTestFakeButtonEvent         uintptr // XTestFakeButtonEvent
	XTestFakeKeyEvent            uintptr // XTestFakeKeyEvent
	XTestFakeMotionEvent         uintptr // XTestFakeMotionEvent
	XTestFakeRelativeMotionEvent uintptr // XTestFakeRelativeMotionEvent
	XTestQueryExtension          uintptr // XTestQueryExtension
	XTranslateCoordinates        uintptr // XTranslateCoordinates
	XUngrabKey                   uintptr // XUngrabKey
	XUngrabPointer               uintptr // XUngrabPointer
	XUngrabServer                uintptr // XUngrabServer
	XWarpPointer                 uintptr // XWarpPointer
	PreviousWireToEvent          uintptr // previous_wire_to_event
}

// x11Calls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type x11Calls interface {
	//c0:fn Sym.XChangeProperty
	XChangeProperty(display uintptr, window uintptr, property uintptr, typ uintptr, format int32, mode int32, data *byte, n int32) int32
	//c0:fn Sym.XChangeProperty
	XChangePropertyLongs(display uintptr, window uintptr, property uintptr, typ uintptr, format int32, mode int32, data *int, n int32) int32
	//c0:fn Sym.XChangeWindowAttributes
	XChangeWindowAttributes(display uintptr, window uintptr, mask uintptr, attributes unsafe.Pointer) int32
	//c0:fn Sym.XCloseDisplay
	XCloseDisplay(display uintptr) int32
	//c0:fn Sym.XCreateBitmapFromData
	XCreateBitmapFromData(display uintptr, drawable uintptr, bits *byte, width uint32, height uint32) uintptr
	//c0:fn Sym.XCreatePixmapCursor
	XCreatePixmapCursor(display uintptr, src uintptr, mask uintptr, fg unsafe.Pointer, bg unsafe.Pointer, x uint32, y uint32) uintptr
	//c0:fn Sym.XCreateSimpleWindow
	XCreateSimpleWindow(display uintptr, parent uintptr, x int32, y int32, width uint32, height uint32, border uint32, borderPixel uintptr, background uintptr) uintptr
	//c0:fn Sym.XCreateWindow
	XCreateWindow(display uintptr, parent uintptr, x int32, y int32, width uint32, height uint32, border uint32, depth int32, class uint32, visual uintptr, mask uintptr, attrs unsafe.Pointer) uintptr
	//c0:fn Sym.XDeleteProperty
	XDeleteProperty(display uintptr, window uintptr, property uintptr) int32
	//c0:fn Sym.XDestroyImage
	XDestroyImage(a0 uintptr) int32
	//c0:fn Sym.XDestroyWindow
	XDestroyWindow(display uintptr, resource uintptr) int32
	//c0:fn Sym.XESetWireToEventCookie
	XESetWireToEventCookie(a0 uintptr, a1 int32, a2 uintptr) uintptr
	//c0:fn Sym.XFlush
	XFlush(display uintptr) int32
	//c0:fn Sym.XFreeCursor
	XFreeCursor(display uintptr, resource uintptr) int32
	//c0:fn Sym.XFreeEventData
	XFreeEventData(display uintptr, event unsafe.Pointer)
	//c0:fn Sym.XFreePixmap
	XFreePixmap(display uintptr, resource uintptr) int32
	//c0:fn Sym.XGetClassHint
	XGetClassHint(display uintptr, window uintptr, hint unsafe.Pointer) int32
	//c0:fn Sym.XGetClassHint
	XGetClassHintPair(a0 uintptr, a1 uintptr, a2 *[2]uintptr) int32
	//c0:fn Sym.XGetEventData
	XGetEventData(display uintptr, event unsafe.Pointer) int32
	//c0:fn Sym.XGetGeometry
	XGetGeometry(a0 uintptr, a1 uintptr, a2 *uintptr, a3 *int32, a4 *int32, a5 *uint32, a6 *uint32, a7 *uint32, a8 *uint32) int32
	//c0:fn Sym.XGetImage
	XGetImage(a0 uintptr, a1 uintptr, a2 int32, a3 int32, a4 uint32, a5 uint32, a6 uintptr, a7 int32) uintptr
	//c0:fn Sym.XGetInputFocus
	XGetInputFocus(display uintptr, focus *uintptr, revert *int32) int32
	//c0:fn Sym.XGetPixel
	XGetPixel(a0 uintptr, a1 int32, a2 int32) uintptr
	//c0:fn Sym.XGetSelectionOwner
	XGetSelectionOwner(display uintptr, selection uintptr) uintptr
	//c0:fn Sym.XGetWMNormalHints
	XGetWMNormalHints(a0 uintptr, a1 uintptr, a2 unsafe.Pointer, a3 *int) int32
	//c0:fn Sym.XGetWindowAttributes
	XGetWindowAttributes(display uintptr, window uintptr, attributes unsafe.Pointer) int32
	//c0:fn Sym.XGetWindowProperty
	XGetWindowProperty(display uintptr, window uintptr, property uintptr, offset int, length int, delete_ int32, requested uintptr, actual *uintptr, format *int32, count *uint, after *uint, data *uintptr) int32
	//c0:fn Sym.XGetWindowProperty
	XGetWindowPropertyBytes(display uintptr, window uintptr, property uintptr, offset int, length int, del int32, reqType uintptr, actualType *uintptr, actualFormat *int32, n *uint, after *uint, data **byte) int32
	//c0:fn Sym.XGrabKey
	XGrabKey(display uintptr, keycode int32, modifiers uint32, root uintptr, ownerEvents int32, pointerMode int32, keyboardMode int32) int32
	//c0:fn Sym.XGrabPointer
	XGrabPointer(display uintptr, window uintptr, owner int32, mask uint32, pointerMode int32, keyboardMode int32, confine uintptr, cursor uintptr, time uintptr) int32
	//c0:fn Sym.XGrabServer
	XGrabServer(a0 uintptr) int32
	//c0:fn Sym.XIFreeDeviceInfo
	XIFreeDeviceInfo(a0 unsafe.Pointer)
	//c0:fn Sym.XIGetSelectedEvents
	XIGetSelectedEvents(display uintptr, window uintptr, count *int32) uintptr
	//c0:fn Sym.XIQueryDevice
	XIQueryDevice(a0 uintptr, a1 int32, a2 *int32) unsafe.Pointer
	//c0:fn Sym.XISelectEvents
	XISelectEvents(display uintptr, window uintptr, masks unsafe.Pointer, count int32) int32
	//c0:fn Sym.XInternAtom
	XInternAtom(display uintptr, name *byte, onlyIfExists int32) uintptr
	//c0:fn Sym.XKeysymToKeycode
	XKeysymToKeycode(display uintptr, keysym uintptr) uint8
	//c0:fn Sym.XMapWindow
	XMapWindow(display uintptr, resource uintptr) int32
	//c0:fn Sym.XMoveResizeWindow
	XMoveResizeWindow(display uintptr, window uintptr, x int32, y int32, width uint32, height uint32) int32
	//c0:fn Sym.XMoveWindow
	XMoveWindow(display uintptr, window uintptr, x int32, y int32) int32
	//c0:fn Sym.XNextEvent
	XNextEvent(display uintptr, event unsafe.Pointer) int32
	//c0:fn Sym.XNextRequest
	XNextRequest(a0 uintptr) uintptr
	//c0:fn Sym.XOpenDisplay
	XOpenDisplay(name *byte) uintptr
	//c0:fn Sym.XPending
	XPending(display uintptr) int32
	//c0:fn Sym.XQueryExtension
	XQueryExtension(display uintptr, name *byte, opcode *int32, firstEvent *int32, firstError *int32) int32
	//c0:fn Sym.XQueryPointer
	XQueryPointer(display uintptr, window uintptr, root *uintptr, child *uintptr, rootX *int32, rootY *int32, x *int32, y *int32, mask *uint32) int32
	//c0:fn Sym.XQueryTree
	XQueryTree(display uintptr, window uintptr, root *uintptr, parent *uintptr, children *uintptr, nchildren *uint32) int32
	//c0:fn Sym.XRaiseWindow
	XRaiseWindow(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.XResizeWindow
	XResizeWindow(display uintptr, window uintptr, width uint32, height uint32) int32
	//c0:fn Sym.XScreenSaverQueryExtension
	XScreenSaverQueryExtension(display uintptr, eventBase *int32, errorBase *int32) int32
	//c0:fn Sym.XScreenSaverQueryInfo
	XScreenSaverQueryInfo(display uintptr, drawable uintptr, info unsafe.Pointer) int32
	//c0:fn Sym.XSelectInput
	XSelectInput(display uintptr, window uintptr, mask int) int32
	//c0:fn Sym.XSendEvent
	XSendEvent(display uintptr, window uintptr, propagate int32, mask int, event unsafe.Pointer) int32
	//c0:fn Sym.XSetInputFocus
	XSetInputFocus(display uintptr, focus uintptr, revert int32, time uintptr) int32
	//c0:fn Sym.XSetSelectionOwner
	XSetSelectionOwner(display uintptr, selection uintptr, owner uintptr, timestamp uintptr) int32
	//c0:fn Sym.XSetWMNormalHints
	XSetWMNormalHints(a0 uintptr, a1 uintptr, a2 unsafe.Pointer)
	//c0:fn Sym.XStringToKeysym
	XStringToKeysym(name *byte) uintptr
	//c0:fn Sym.XSync
	XSync(display uintptr, discard int32) int32
	//c0:fn Sym.XTestFakeButtonEvent
	XTestFakeButtonEvent(display uintptr, button uint32, press int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeKeyEvent
	XTestFakeKeyEvent(display uintptr, keycode uint32, press int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeMotionEvent
	XTestFakeMotionEvent(display uintptr, screen int32, x int32, y int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeRelativeMotionEvent
	XTestFakeRelativeMotionEvent(a0 uintptr, a1 int32, a2 int32, a3 uintptr) int32
	//c0:fn Sym.XTestQueryExtension
	XTestQueryExtension(display uintptr, eventBase *int32, errorBase *int32, major *int32, minor *int32) int32
	//c0:fn Sym.XTranslateCoordinates
	XTranslateCoordinates(display uintptr, from uintptr, to uintptr, x int32, y int32, intoX *int32, intoY *int32, child *uintptr) int32
	//c0:fn Sym.XUngrabKey
	XUngrabKey(display uintptr, keycode int32, modifiers uint32, root uintptr) int32
	//c0:fn Sym.XUngrabPointer
	XUngrabPointer(display uintptr, time uintptr) int32
	//c0:fn Sym.XUngrabServer
	XUngrabServer(a0 uintptr) int32
	//c0:fn Sym.XWarpPointer
	XWarpPointer(display uintptr, from uintptr, to uintptr, fromX int32, fromY int32, fromWidth uint32, fromHeight uint32, x int32, y int32) int32
	//c0:fn Sym.PreviousWireToEvent
	PreviousWireToEvent(a0 uintptr, a1 unsafe.Pointer, a2 uintptr) int32
}

// xlibLeaves are leaves: These free and read the display's fields without a round trip, which could run an event translator NSGo installs in tests.
//
//c0:c noreenter
type xlibLeaves interface {
	//c0:fn Sym.XDefaultRootWindow
	XDefaultRootWindow(display uintptr) uintptr
	//c0:fn Sym.XFree
	XFree(data uintptr) int32
	//c0:fn Sym.XFree
	XFreeBytes(data *byte) int32
}
