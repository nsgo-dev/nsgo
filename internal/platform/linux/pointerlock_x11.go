//go:build linux && !android

package linux

import (
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	xGenericEvent      = 35
	xiRawButtonPress   = 15
	xiRawButtonRelease = 16
	xiRawMotion        = 17
	xiAllMasterDevices = 1
)

var xPointer = struct {
	cb uintptr
}{}

var (
	bindXPointerOnce sync.Once
	bindXPointerVal  bool
)

func bindXPointer() bool {
	bindXPointerOnce.Do(func() {
		bindXPointerVal = func() bool {
			lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err != nil {
				return false
			}
			xi, err := purego.Dlopen("libXi.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err != nil {
				purego.Dlclose(lib)
				return false
			}
			for name, fn := range map[string]*uintptr{
				"XDefaultRootWindow":    &ffi.Sym.XDefaultRootWindow,
				"XQueryExtension":       &ffi.Sym.XQueryExtension,
				"XQueryPointer":         &ffi.Sym.XQueryPointer,
				"XQueryTree":            &ffi.Sym.XQueryTree,
				"XTranslateCoordinates": &ffi.Sym.XTranslateCoordinates,
				"XCreateWindow":         &ffi.Sym.XCreateWindow,
				"XMapWindow":            &ffi.Sym.XMapWindow,
				"XDestroyWindow":        &ffi.Sym.XDestroyWindow,
				"XCreateBitmapFromData": &ffi.Sym.XCreateBitmapFromData,
				"XCreatePixmapCursor":   &ffi.Sym.XCreatePixmapCursor,
				"XFreePixmap":           &ffi.Sym.XFreePixmap,
				"XFreeCursor":           &ffi.Sym.XFreeCursor,
				"XGrabPointer":          &ffi.Sym.XGrabPointer,
				"XUngrabPointer":        &ffi.Sym.XUngrabPointer,
				"XWarpPointer":          &ffi.Sym.XWarpPointer,
				"XGetEventData":         &ffi.Sym.XGetEventData,
				"XFreeEventData":        &ffi.Sym.XFreeEventData,
				"XFree":                 &ffi.Sym.XFree,
			} {
				bindSym(fn, lib, name)
			}
			bindSym(&ffi.Sym.XIGetSelectedEvents, xi, "XIGetSelectedEvents")
			bindSym(&ffi.Sym.XISelectEvents, xi, "XISelectEvents")
			xPointer.cb = ffi.XPointerEvent(xPointerEvent)
			return true
		}()
	})
	return bindXPointerVal
}

type xPointerColor struct {
	pixel            uintptr
	red, green, blue uint16
	flags, pad       uint8
}

type xiEventMask struct {
	device, len int32
	mask        *byte
}

type xGenericCookie struct {
	typ              int32
	serial           uintptr
	sendEvent        int32
	display          uintptr
	extension, event int32
	cookie           uint32
	data             uintptr
}

type xiRawEvent struct {
	typ                           int32
	serial                        uintptr
	sendEvent                     int32
	display                       uintptr
	extension, event              int32
	time                          uintptr
	device, source, detail, flags int32
	maskLen                       int32
	mask                          *byte
	values, rawValues             *float64
}

type xPointerServer struct {
	gdk, display, root uintptr
	opcode             int32
	hasBaseMask        bool
	baseMask           []byte
	lockRaw            bool
	watchRaw           bool
}

var xPointerServers = map[uintptr]*xPointerServer{}

func xPointerDisplay() *xPointerServer {
	bindX11Panels()
	gdk := ffi.GdkDisplayGetDefault()
	if !x11PanelsReady || gdk == 0 || ffi.GTypeCheckInstanceIsA(gdk, ffi.GdkX11DisplayGetType()) == 0 || !bindXPointer() {
		return nil
	}
	if server, ok := xPointerServers[gdk]; ok {
		return server
	}
	xPointerServers[gdk] = nil
	display := ffi.GdkX11DisplayGetXdisplay(gdk)
	if display == 0 {
		return nil
	}
	var opcode, firstEvent, firstError int32
	// GTK has already negotiated XInput2 on its display.
	if ffi.XQueryExtension(display, cstr("XInputExtension"), &opcode, &firstEvent, &firstError) == 0 {
		return nil
	}
	server := &xPointerServer{gdk: gdk, display: display, root: ffi.XDefaultRootWindow(display), opcode: opcode}
	xPointerServers[gdk] = server
	return server
}

type xLockedPointer struct {
	server      *xPointerServer
	x, y        int32
	box, cursor uintptr
	handler     uint64
	grabbed     bool
}

func (w *window) lockXPointer() pointerCapture {
	s := xPointerDisplay()
	top := gtkNativeGetSurface(gtkWidgetGetNative(w.surface))
	if s == nil || top == 0 {
		return nil
	}
	xid := ffi.GdkX11SurfaceGetXid(top)
	if xid == 0 {
		return nil
	}
	p := &xLockedPointer{server: s}
	var root, child uintptr
	var x, y int32
	var mask uint32
	if ffi.XQueryPointer(s.display, s.root, &root, &child, &p.x, &p.y, &x, &y, &mask) == 0 ||
		ffi.XTranslateCoordinates(s.display, s.root, xid, p.x, p.y, &x, &y, &child) == 0 {
		return nil
	}
	// An invisible child gives XGrabPointer a one-pixel confine window.
	const inputOnly = 2
	p.box = xCreateWindow(s.display, xid, x, y, 1, 1, 0, 0, inputOnly, 0, 0, nil)
	if p.box == 0 {
		return nil
	}
	ffi.XMapWindow(s.display, p.box)
	var blank byte
	pixmap := ffi.XCreateBitmapFromData(s.display, xid, &blank, 1, 1)
	var color xPointerColor
	if pixmap != 0 {
		p.cursor = xCreatePixmapCursor(s.display, pixmap, pixmap, &color, &color, 0, 0)
		ffi.XFreePixmap(s.display, pixmap)
	}
	if p.cursor == 0 {
		p.close()
		return nil
	}
	const buttonEvents = 1<<2 | 1<<3
	const async = 1
	if ffi.XGrabPointer(s.display, xid, 0, buttonEvents, async, async, p.box, p.cursor, 0) != 0 {
		p.close()
		return nil
	}
	p.grabbed = true
	s.lockRaw = true
	if !s.syncRawMask() {
		s.lockRaw = false
		p.close()
		return nil
	}
	p.handler = gSignalConnect(s.gdk, "xevent", xPointer.cb, w.handle)
	if p.handler == 0 {
		s.lockRaw = false
		s.syncRawMask()
		p.close()
		return nil
	}
	ffi.XFlush(s.display)
	return p
}

func (s *xPointerServer) syncRawMask() bool {
	bindX11HotKeys()
	if ffi.Sym.GdkX11DisplayErrorTrapPush != 0 {
		ffi.GdkX11DisplayErrorTrapPush(s.gdk)
		defer ffi.GdkX11DisplayErrorTrapPop(s.gdk)
	}
	if !s.lockRaw && !s.watchRaw {
		if !s.hasBaseMask {
			return true
		}
		ok := s.setRawMask(s.baseMask)
		s.baseMask = nil
		s.hasBaseMask = false
		return ok
	}
	if !s.hasBaseMask {
		s.baseMask = s.rawMask()
		s.hasBaseMask = true
	}
	maskBytes := make([]byte, max(len(s.baseMask), xiRawMotion/8+1))
	copy(maskBytes, s.baseMask)
	if s.lockRaw || s.watchRaw {
		maskBytes[xiRawMotion/8] |= 1 << (xiRawMotion % 8)
	}
	if s.watchRaw {
		maskBytes[xiRawButtonPress/8] |= 1 << (xiRawButtonPress % 8)
		maskBytes[xiRawButtonRelease/8] |= 1 << (xiRawButtonRelease % 8)
	}
	return s.setRawMask(maskBytes)
}

func (s *xPointerServer) rawMask() []byte {
	var count int32
	masks := ffi.XIGetSelectedEvents(s.display, s.root, &count)
	if masks == 0 {
		return nil
	}
	defer ffi.XFree(masks)
	for _, m := range unsafe.Slice((*xiEventMask)(cPointer(masks)), count) {
		if m.device == xiAllMasterDevices {
			return slices.Clone(unsafe.Slice(m.mask, m.len))
		}
	}
	return nil
}

func (s *xPointerServer) setRawMask(mask []byte) bool {
	m := xiEventMask{device: xiAllMasterDevices, len: int32(len(mask)), mask: unsafe.SliceData(mask)}
	return xISelectEvents(s.display, s.root, &m, 1) == 0
}

func (p *xLockedPointer) close() {
	s := p.server
	if p.handler != 0 {
		gSignalHandlerDisconnect(s.gdk, p.handler)
		s.lockRaw = false
		s.syncRawMask()
	}
	if p.grabbed {
		ffi.XUngrabPointer(s.display, 0)
		ffi.XWarpPointer(s.display, 0, s.root, 0, 0, 0, 0, p.x, p.y)
	}
	if p.cursor != 0 {
		ffi.XFreeCursor(s.display, p.cursor)
	}
	ffi.XDestroyWindow(s.display, p.box)
	ffi.XFlush(s.display)
}

func xPointerEvent(_ uintptr, event, data uintptr) int32 {
	w := windowOf(data)
	p, ok := lockedPointer.capture.(*xLockedPointer)
	if w == nil || lockedPointer.owner != w || !ok || event == 0 {
		return 0
	}
	cookie := (*xGenericCookie)(cPointer(event))
	if cookie.typ != xGenericEvent || cookie.extension != p.server.opcode || cookie.event != xiRawMotion {
		return 0
	}
	if cookie.data == 0 {
		if xGetEventData(p.server.display, cookie) == 0 {
			return 0
		}
		defer xFreeEventData(p.server.display, cookie)
	}
	raw := (*xiRawEvent)(cPointer(cookie.data))
	if raw.maskLen > 0 && raw.mask != nil && raw.rawValues != nil {
		var dx, dy float64
		switch *raw.mask & 3 {
		case 1:
			dx = *raw.rawValues
		case 2:
			dy = *raw.rawValues
		case 3:
			values := unsafe.Slice(raw.rawValues, 2)
			dx, dy = values[0], values[1]
		}
		w.pointerMotion(dx, dy)
	}
	return 1
}

func xCreatePixmapCursor(display uintptr, src uintptr, mask uintptr, fg *xPointerColor, bg *xPointerColor, x uint32, y uint32) uintptr {
	return ffi.XCreatePixmapCursor(display, src, mask, unsafe.Pointer(fg), unsafe.Pointer(bg), x, y)
}

func xISelectEvents(display uintptr, window uintptr, masks *xiEventMask, count int32) int32 {
	return ffi.XISelectEvents(display, window, unsafe.Pointer(masks), count)
}

func xGetEventData(display uintptr, event *xGenericCookie) int32 {
	return ffi.XGetEventData(display, unsafe.Pointer(event))
}

func xFreeEventData(display uintptr, event *xGenericCookie) {
	ffi.XFreeEventData(display, unsafe.Pointer(event))
}

func xCreateWindow(display uintptr, parent uintptr, x int32, y int32, width uint32, height uint32, border uint32, depth int32, class uint32, visual uintptr, mask uintptr, attrs *x11WindowAttributes) uintptr {
	return ffi.XCreateWindow(display, parent, x, y, width, height, border, depth, class, visual, mask, unsafe.Pointer(attrs))
}
