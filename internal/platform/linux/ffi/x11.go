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
	XChangeProperty(display uintptr, w uintptr, property uintptr, typ uintptr, format int32, mode int32, data *byte, nelements int32) int32
	//c0:fn Sym.XChangeProperty
	XChangePropertyLongs(display uintptr, w uintptr, property uintptr, typ uintptr, format int32, mode int32, data *int, nelements int32) int32
	//c0:fn Sym.XChangeWindowAttributes
	XChangeWindowAttributes(display uintptr, w uintptr, valuemask uintptr, attributes unsafe.Pointer) int32
	//c0:fn Sym.XCloseDisplay
	XCloseDisplay(display uintptr) int32
	//c0:fn Sym.XCreateBitmapFromData
	XCreateBitmapFromData(display uintptr, d uintptr, data *byte, width uint32, height uint32) uintptr
	//c0:fn Sym.XCreatePixmapCursor
	XCreatePixmapCursor(display uintptr, source uintptr, mask uintptr, foregroundColor unsafe.Pointer, backgroundColor unsafe.Pointer, x uint32, y uint32) uintptr
	//c0:fn Sym.XCreateSimpleWindow
	XCreateSimpleWindow(display uintptr, parent uintptr, x int32, y int32, width uint32, height uint32, borderWidth uint32, border uintptr, background uintptr) uintptr
	//c0:fn Sym.XCreateWindow
	XCreateWindow(display uintptr, parent uintptr, x int32, y int32, width uint32, height uint32, borderWidth uint32, depth int32, class uint32, visual uintptr, valuemask uintptr, attributes unsafe.Pointer) uintptr
	//c0:fn Sym.XDeleteProperty
	XDeleteProperty(display uintptr, w uintptr, property uintptr) int32
	//c0:fn Sym.XDestroyImage
	XDestroyImage(ximage uintptr) int32
	//c0:fn Sym.XDestroyWindow
	XDestroyWindow(display uintptr, w uintptr) int32
	//c0:fn Sym.XESetWireToEventCookie
	XESetWireToEventCookie(display uintptr, extension int32, proc uintptr) uintptr
	//c0:fn Sym.XFlush
	XFlush(display uintptr) int32
	//c0:fn Sym.XFreeCursor
	XFreeCursor(display uintptr, cursor uintptr) int32
	//c0:fn Sym.XFreeEventData
	XFreeEventData(dpy uintptr, cookie unsafe.Pointer)
	//c0:fn Sym.XFreePixmap
	XFreePixmap(display uintptr, pixmap uintptr) int32
	//c0:fn Sym.XGetClassHint
	XGetClassHint(display uintptr, w uintptr, classHintsReturn unsafe.Pointer) int32
	//c0:fn Sym.XGetClassHint
	XGetClassHintPair(display uintptr, w uintptr, classHintsReturn *[2]uintptr) int32
	//c0:fn Sym.XGetEventData
	XGetEventData(dpy uintptr, cookie unsafe.Pointer) int32
	//c0:fn Sym.XGetGeometry
	XGetGeometry(display uintptr, d uintptr, rootReturn *uintptr, xReturn *int32, yReturn *int32, widthReturn *uint32, heightReturn *uint32, borderWidthReturn *uint32, depthReturn *uint32) int32
	//c0:fn Sym.XGetImage
	XGetImage(display uintptr, d uintptr, x int32, y int32, width uint32, height uint32, planeMask uintptr, format int32) uintptr
	//c0:fn Sym.XGetInputFocus
	XGetInputFocus(display uintptr, focusReturn *uintptr, revertToReturn *int32) int32
	//c0:fn Sym.XGetPixel
	XGetPixel(ximage uintptr, x int32, y int32) uintptr
	//c0:fn Sym.XGetSelectionOwner
	XGetSelectionOwner(display uintptr, selection uintptr) uintptr
	//c0:fn Sym.XGetWMNormalHints
	XGetWMNormalHints(display uintptr, w uintptr, hintsReturn unsafe.Pointer, suppliedReturn *int) int32
	//c0:fn Sym.XGetWindowAttributes
	XGetWindowAttributes(display uintptr, w uintptr, windowAttributesReturn unsafe.Pointer) int32
	//c0:fn Sym.XGetWindowProperty
	XGetWindowProperty(display uintptr, w uintptr, property uintptr, longOffset int, longLength int, deleteArg int32, reqType uintptr, actualTypeReturn *uintptr, actualFormatReturn *int32, nitemsReturn *uint, bytesAfterReturn *uint, propReturn *uintptr) int32
	//c0:fn Sym.XGetWindowProperty
	XGetWindowPropertyBytes(display uintptr, w uintptr, property uintptr, longOffset int, longLength int, deleteArg int32, reqType uintptr, actualTypeReturn *uintptr, actualFormatReturn *int32, nitemsReturn *uint, bytesAfterReturn *uint, propReturn **byte) int32
	//c0:fn Sym.XGrabKey
	XGrabKey(display uintptr, keycode int32, modifiers uint32, grabWindow uintptr, ownerEvents int32, pointerMode int32, keyboardMode int32) int32
	//c0:fn Sym.XGrabPointer
	XGrabPointer(display uintptr, grabWindow uintptr, ownerEvents int32, eventMask uint32, pointerMode int32, keyboardMode int32, confineTo uintptr, cursor uintptr, time uintptr) int32
	//c0:fn Sym.XGrabServer
	XGrabServer(display uintptr) int32
	//c0:fn Sym.XIFreeDeviceInfo
	XIFreeDeviceInfo(info unsafe.Pointer)
	//c0:fn Sym.XIGetSelectedEvents
	XIGetSelectedEvents(dpy uintptr, win uintptr, numMasksReturn *int32) uintptr
	//c0:fn Sym.XIQueryDevice
	XIQueryDevice(dpy uintptr, deviceid int32, ndevicesReturn *int32) unsafe.Pointer
	//c0:fn Sym.XISelectEvents
	XISelectEvents(dpy uintptr, win uintptr, masks unsafe.Pointer, numMasks int32) int32
	//c0:fn Sym.XInternAtom
	XInternAtom(display uintptr, atomName *byte, onlyIfExists int32) uintptr
	//c0:fn Sym.XKeysymToKeycode
	XKeysymToKeycode(display uintptr, keysym uintptr) uint8
	//c0:fn Sym.XMapWindow
	XMapWindow(display uintptr, w uintptr) int32
	//c0:fn Sym.XMoveResizeWindow
	XMoveResizeWindow(display uintptr, w uintptr, x int32, y int32, width uint32, height uint32) int32
	//c0:fn Sym.XMoveWindow
	XMoveWindow(display uintptr, w uintptr, x int32, y int32) int32
	//c0:fn Sym.XNextEvent
	XNextEvent(display uintptr, eventReturn unsafe.Pointer) int32
	//c0:fn Sym.XNextRequest
	XNextRequest(display uintptr) uintptr
	//c0:fn Sym.XOpenDisplay
	XOpenDisplay(displayName *byte) uintptr
	//c0:fn Sym.XPending
	XPending(display uintptr) int32
	//c0:fn Sym.XQueryExtension
	XQueryExtension(display uintptr, name *byte, majorOpcodeReturn *int32, firstEventReturn *int32, firstErrorReturn *int32) int32
	//c0:fn Sym.XQueryPointer
	XQueryPointer(display uintptr, w uintptr, rootReturn *uintptr, childReturn *uintptr, rootXReturn *int32, rootYReturn *int32, winXReturn *int32, winYReturn *int32, maskReturn *uint32) int32
	//c0:fn Sym.XQueryTree
	XQueryTree(display uintptr, w uintptr, rootReturn *uintptr, parentReturn *uintptr, childrenReturn *uintptr, nchildrenReturn *uint32) int32
	//c0:fn Sym.XRaiseWindow
	XRaiseWindow(display uintptr, w uintptr) int32
	//c0:fn Sym.XResizeWindow
	XResizeWindow(display uintptr, w uintptr, width uint32, height uint32) int32
	//c0:fn Sym.XScreenSaverQueryExtension
	XScreenSaverQueryExtension(display uintptr, eventBase *int32, errorBase *int32) int32
	//c0:fn Sym.XScreenSaverQueryInfo
	XScreenSaverQueryInfo(display uintptr, drawable uintptr, info unsafe.Pointer) int32
	//c0:fn Sym.XSelectInput
	XSelectInput(display uintptr, w uintptr, eventMask int) int32
	//c0:fn Sym.XSendEvent
	XSendEvent(display uintptr, w uintptr, propagate int32, eventMask int, eventSend unsafe.Pointer) int32
	//c0:fn Sym.XSetInputFocus
	XSetInputFocus(display uintptr, focus uintptr, revertTo int32, time uintptr) int32
	//c0:fn Sym.XSetSelectionOwner
	XSetSelectionOwner(display uintptr, selection uintptr, owner uintptr, time uintptr) int32
	//c0:fn Sym.XSetWMNormalHints
	XSetWMNormalHints(display uintptr, w uintptr, hints unsafe.Pointer)
	//c0:fn Sym.XStringToKeysym
	XStringToKeysym(stringArg *byte) uintptr
	//c0:fn Sym.XSync
	XSync(display uintptr, discard int32) int32
	//c0:fn Sym.XTestFakeButtonEvent
	XTestFakeButtonEvent(display uintptr, button uint32, press int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeKeyEvent
	XTestFakeKeyEvent(display uintptr, keycode uint32, press int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeMotionEvent
	XTestFakeMotionEvent(display uintptr, screen int32, x int32, y int32, delay uintptr) int32
	//c0:fn Sym.XTestFakeRelativeMotionEvent
	XTestFakeRelativeMotionEvent(display uintptr, x int32, y int32, delay uintptr) int32
	//c0:fn Sym.XTestQueryExtension
	XTestQueryExtension(display uintptr, eventBase *int32, errorBase *int32, major *int32, minor *int32) int32
	//c0:fn Sym.XTranslateCoordinates
	XTranslateCoordinates(display uintptr, srcW uintptr, destW uintptr, srcX int32, srcY int32, destXReturn *int32, destYReturn *int32, childReturn *uintptr) int32
	//c0:fn Sym.XUngrabKey
	XUngrabKey(display uintptr, keycode int32, modifiers uint32, grabWindow uintptr) int32
	//c0:fn Sym.XUngrabPointer
	XUngrabPointer(display uintptr, time uintptr) int32
	//c0:fn Sym.XUngrabServer
	XUngrabServer(display uintptr) int32
	//c0:fn Sym.XWarpPointer
	XWarpPointer(display uintptr, srcW uintptr, destW uintptr, srcX int32, srcY int32, srcWidth uint32, srcHeight uint32, destX int32, destY int32) int32
	//c0:fn Sym.PreviousWireToEvent
	PreviousWireToEvent(display uintptr, re unsafe.Pointer, event uintptr) int32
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
