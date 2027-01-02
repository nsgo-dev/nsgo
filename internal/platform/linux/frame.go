//go:build linux && !android

package linux

import (
	"math"
	"sync"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// x11FrameState keeps a position requested while a window is hidden until its map, or until it no longer fills the screen: a window manager may choose its own position when it first manages it. Later maps keep the user's position unless the app asks for another one.
type x11FrameState struct {
	pending          *driver.Point
	placed           *driver.Point
	placedFrom       driver.Point
	centerOverParent bool
	mapped           bool
	refresh          bool
	// resize keeps the visual corner through GTK's next native resize.
	resize *frameResize
}

type frameResize struct {
	position driver.Point
	size     driver.Size
}

var x11Frames = struct {
	translate func(display, from, to uintptr, x, y int32, intoX, intoY *int32, child *uintptr) int32
	property  func(display, window, property uintptr, offset, length int, delete int32, requested uintptr, actual *uintptr, format *int32, count, after *uint, data *uintptr) int32
	free      func(uintptr) int32
	mapped    uintptr
}{}

var (
	bindX11FramesOnce sync.Once
	bindX11FramesVal  bool
)

func bindX11Frames() bool {
	bindX11FramesOnce.Do(func() {
		bindX11FramesVal = func() bool {
			if bindX11Panels(); !x11PanelsReady {
				return false
			}
			lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return false
			}
			purego.RegisterLibFunc(&x11Frames.translate, lib, "XTranslateCoordinates")
			purego.RegisterLibFunc(&x11Frames.property, lib, "XGetWindowProperty")
			purego.RegisterLibFunc(&x11Frames.free, lib, "XFree")
			x11Frames.mapped = newCallback(frameMappedCallback)
			return true
		}()
	})
	return bindX11FramesVal
}

var frameWatch sync.Once

func watchX11Frames() {
	frameWatch.Do(func() {
		gSignalConnect(gdkDisplayGetDefault(), "xevent", newCallback(frameChangedCallback), 0)
	})
}

// canPlace reports whether the app can position this surface's own window. X11 manages a regular window and positions an unmanaged panel directly; an embedded view, the app's hidden surface and a tray have no window to move.
func (w *window) canPlace() bool {
	return w.win != 0 && !w.embedded && !(w.primary && w.opts.Hidden) &&
		w.kind != driver.SurfaceTrayIcon && drawsOnX11() && bindX11Frames()
}

// framePosition reads the window's visual top left in the same logical screen points as Env.Displays. XTranslateCoordinates accounts for reparenting by a window manager. Server decorations extend beyond the client, while GTK's invisible CSD shadows are inside it and do not belong to the visible frame.
func (w *window) framePosition() (driver.Point, bool) {
	if w.floatingLayer && (w.visible || w.panelFramed) {
		return driver.Point{X: driver.Points(w.floatGeometry.X + w.floatX), Y: driver.Points(w.floatGeometry.Y + w.floatY)}, true
	}
	if !w.canPlace() {
		return driver.Point{}, false
	}
	surface := gtkNativeGetSurface(w.win)
	if surface == 0 {
		return driver.Point{}, false
	}
	watchX11Frames()
	display := gdkX11PanelXDisplay(gdkDisplayGetDefault())
	xid := gdkX11SurfaceGetXID(surface)
	var x, y int32
	var child uintptr
	if x11Frames.translate(display, xid, x11LevelRoot(display), 0, 0, &x, &y, &child) == 0 {
		return driver.Point{}, false
	}
	gtk := x11FrameExtents(display, xid, "_GTK_FRAME_EXTENTS")
	wm := x11FrameExtents(display, xid, "_NET_FRAME_EXTENTS")
	scale := driver.Points(max(gtkWidgetGetScaleFactor(w.win), 1))
	return driver.Point{X: driver.Points(int64(x)+int64(gtk[0])-int64(wm[0])) / scale,
		Y: driver.Points(int64(y)+int64(gtk[2])-int64(wm[2])) / scale}, true
}

// x11FrameExtents reads EWMH's four CARDINAL extents: left, right, top, bottom. Xlib expands each 32-bit property item into a native unsigned long.
func x11FrameExtents(display, xid uintptr, name string) [4]uint32 {
	var actual, data uintptr
	var format int32
	var count, after uint
	atom := x11InternAtom(display, cstr(name), 0)
	status := x11Frames.property(display, xid, atom, 0, 4, 0, x11AtomCardinal, &actual, &format, &count, &after, &data)
	if data != 0 {
		defer x11Frames.free(data)
	}
	if status != 0 || actual != x11AtomCardinal || format != 32 || count != 4 || data == 0 {
		return [4]uint32{}
	}
	values := (*[4]uintptr)(cPointer(data))
	return [4]uint32{uint32(values[0]), uint32(values[1]), uint32(values[2]), uint32(values[3])}
}

// moveFrame places a window without activating it. A mapped managed window uses EWMH's explicit NorthWestGravity, so x and y describe its outer corner regardless of the client's gravity. With no EWMH window manager, or for an unmanaged panel, XMoveWindow directly positions the native window.
func (w *window) moveFrame(position driver.Point) {
	display, xid, ok := w.x11Window()
	if !ok {
		return
	}
	if before, hasBefore := w.framePosition(); hasBefore && before != position {
		pos := position
		w.frameState.placed = &pos
		w.frameState.placedFrom = before
	} else {
		w.frameState.placed = nil
	}
	gtk := x11FrameExtents(display, xid, "_GTK_FRAME_EXTENTS")
	scale := float64(max(gtkWidgetGetScaleFactor(w.win), 1))
	x := int32(math.Round(float64(position.X)*scale)) - int32(gtk[0])
	y := int32(math.Round(float64(position.Y)*scale)) - int32(gtk[2])
	if screen := desktopScreen(); !w.unmanaged && screen != 0 &&
		gdkX11ScreenSupportsNetWMHint(screen, cstr("_NET_MOVERESIZE_WINDOW")) != 0 {
		const northWestGravity = 1
		const positionFlags = 1<<8 | 1<<9
		ev := x11ClientMessage{typ: x11ClientMessageType, sendEvent: 1, display: display, window: xid,
			messageType: x11InternAtom(display, cstr("_NET_MOVERESIZE_WINDOW"), 0), format: 32,
			data: [5]int{northWestGravity | positionFlags | netWMSourceApplication<<12, int(x), int(y)}}
		x11SendEvent(display, x11LevelRoot(display), 0, x11SubstructureRedirectMask|x11SubstructureNotifyMask, &ev)
	} else {
		x11MoveWindow(display, xid, x, y)
	}
	x11Flush(display)
}

// openingFrame returns f when it carries a saved position and size to open a window at, clamped to c. A frame without both sides leaves the window at its configured size and default placement, matching core's openWindow.
func openingFrame(f driver.WindowFrame, c driver.WindowConstraints) driver.WindowFrame {
	if !f.Move || f.Width <= 0 || f.Height <= 0 {
		return driver.WindowFrame{}
	}
	size := c.Normalized().Clamp(driver.Size{Width: f.Width, Height: f.Height})
	f.Width, f.Height = size.Width, size.Height
	return f
}

// reachableFrame returns the frame f to open a window at: on X11 kept where a connected monitor shows enough of it to drag it back, as on macOS and Windows, since a monitor may have gone since the app or the dev tool saved f.
func (w *window) reachableFrame(f driver.WindowFrame) driver.WindowFrame {
	if !f.Move || !w.canPlace() {
		return f
	}
	connected := displays()
	areas := make([]driver.Bounds, len(connected))
	for i, d := range connected {
		areas[i] = d.VisibleFrame
	}
	return f.OnScreen(areas)
}

// regularPosition reports whether the window's position is its own rather than one the screen it fills gives it, or is about to.
func (w *window) regularPosition() bool {
	request := w.chrome.fullScreenRequest
	return gtkWindowIsFullscreen(w.win) == 0 && gtkWindowIsMaximized(w.win) == 0 && (request == nil || !request.on)
}

func (w *window) watchFrameMap() {
	if !w.frameState.mapped {
		w.frameState.mapped = true
		gSignalConnect(w.win, "map", x11Frames.mapped, w.handle)
	}
}

func (w *window) setFramePosition(position driver.Point) {
	if !w.canPlace() {
		return
	}
	// An explicit frame position supersedes automatic centering over a parent.
	w.frameState.centerOverParent = false
	w.watchFrameMap()
	if gtkWidgetGetMapped(w.win) == 0 {
		w.frameState.pending = &position
	}
	w.moveFrame(position)
}

// armCenterOverParent defers centering a newly opened owned child window over
// its parent until both windows have mapped and been laid out on X11.
func (w *window) armCenterOverParent() {
	if w.parentWindow == nil || !w.canPlace() {
		return
	}
	w.frameState.centerOverParent = true
	w.watchFrameMap()
}

// outerSize returns the window's visual outer size in logical points, including
// any server-side window-manager frame extents on X11.
func (w *window) outerSize() driver.Size {
	width, height := gtkWidgetGetWidth(w.win), gtkWidgetGetHeight(w.win)
	if width <= 0 || height <= 0 {
		var defW, defH int32
		gtkWindowGetDefaultSize(w.win, &defW, &defH)
		if width <= 0 {
			width = defW
		}
		if height <= 0 {
			height = defH
		}
	}
	if width <= 0 {
		width = int32(w.lastWidth)
	}
	if height <= 0 {
		height = int32(w.lastHeight)
	}
	size := driver.Size{Width: driver.Points(max(width, 0)), Height: driver.Points(max(height, 0))}
	if display, xid, ok := w.x11Window(); ok {
		wm := x11FrameExtents(display, xid, "_NET_FRAME_EXTENTS")
		scale := driver.Points(max(gtkWidgetGetScaleFactor(w.win), 1))
		size.Width += driver.Points(int64(wm[0])+int64(wm[1])) / scale
		size.Height += driver.Points(int64(wm[2])+int64(wm[3])) / scale
	}
	return size
}

// outerBounds returns the window's visual outer rectangle in logical points.
func (w *window) outerBounds() (driver.Bounds, bool) {
	if w == nil || w.win == 0 || w.closing.Load() {
		return driver.Bounds{}, false
	}
	var origin driver.Point
	if w.regularPosition() && w.frameState.placed != nil {
		origin = *w.frameState.placed
	} else {
		var ok bool
		origin, ok = w.framePosition()
		if !ok {
			return driver.Bounds{}, false
		}
	}
	size := w.outerSize()
	if size.Width <= 0 || size.Height <= 0 {
		return driver.Bounds{}, false
	}
	return driver.Bounds{Origin: origin, Size: size}, true
}

// readyForChildCenter reports whether w has mapped, been laid out and settled
// its own opening position so owned children can center over it.
func (w *window) readyForChildCenter() bool {
	if w == nil || w.win == 0 || w.closing.Load() || gtkWidgetGetMapped(w.win) == 0 {
		return false
	}
	if surface := gtkNativeGetSurface(w.win); !w.unmanaged && (surface == 0 || gdkSurfaceGetWidth(surface) <= 1 || gdkSurfaceGetHeight(surface) <= 1) {
		return false
	}
	if w.regularPosition() && (w.frameState.pending != nil || w.frameState.centerOverParent) {
		return false
	}
	return true
}

// placeOwnedChildren retries deferred parent-centering for direct children once
// this window has mapped and settled its own position.
func (w *window) placeOwnedChildren() {
	windowHandles.Range(func(_, value any) bool {
		child := value.(*window)
		if child.parentWindow == w && child.frameState.centerOverParent && !child.closing.Load() {
			child.placePending()
		}
		return true
	})
}

func frameMappedCallback(widget, data uintptr) {
	if w := windowOf(data); w != nil && !w.closing.Load() {
		w.placePending()
	}
}

// placePending moves the window to the position it was asked to open at, or
// centers an owned child window over its parent, once the window can take it.
// Until GTK has laid a newly mapped window out its surface is 1x1, a size
// Mutter would keep with the position. One that fills the screen takes its
// position only as it stops: window managers drop a move of such a window or
// move it off its screen's corner, and would then give back a position of
// their own.
func (w *window) placePending() {
	if (w.frameState.pending == nil && !w.frameState.centerOverParent) || gtkWidgetGetMapped(w.win) == 0 || !w.regularPosition() {
		return
	}
	if surface := gtkNativeGetSurface(w.win); !w.unmanaged && (surface == 0 || gdkSurfaceGetWidth(surface) <= 1 || gdkSurfaceGetHeight(surface) <= 1) {
		return
	}
	if w.frameState.pending != nil {
		position := *w.frameState.pending
		w.frameState.pending = nil
		w.frameState.centerOverParent = false
		w.moveFrame(position)
		w.placeOwnedChildren()
		return
	}
	p := w.parentWindow
	if p == nil || p.win == 0 || p.closing.Load() {
		w.frameState.centerOverParent = false
		return
	}
	if !p.readyForChildCenter() {
		return
	}
	parentBounds, ok := p.outerBounds()
	if !ok {
		return
	}
	childSize := w.outerSize()
	if childSize.Width <= 0 || childSize.Height <= 0 {
		return
	}
	w.frameState.centerOverParent = false
	position := centerOverParentPosition(parentBounds, childSize, displays())
	w.moveFrame(position)
	w.placeOwnedChildren()
}

// x11ConfigureEvent is Xlib's XConfigureEvent, on GTK's thread.
type x11ConfigureEvent struct {
	typ            int32
	serial         uintptr
	sent           int32
	display        uintptr
	event, window  uintptr
	x, y, w, h, bw int32
	above          uintptr
	override       int32
}

// frameChangedCallback refreshes the environment after GDK processes a native move or resize. One queued refresh per window coalesces a configure burst.
func frameChangedCallback(display, event, data uintptr) int32 {
	const configureNotify = 22
	ev := (*x11ConfigureEvent)(cPointer(event))
	if ev.typ != configureNotify {
		return 0
	}
	windowHandles.Range(func(_, value any) bool {
		w := value.(*window)
		if w.closing.Load() || !w.canPlace() || w.frameState.refresh {
			return true
		}
		surface := gtkNativeGetSurface(w.win)
		if surface == 0 || gdkX11SurfaceGetXID(surface) != ev.window {
			return true
		}
		w.frameState.refresh = true
		w.post(func() {
			w.frameState.refresh = false
			if !w.closing.Load() {
				if w.frameState.placed != nil {
					if cur, ok := w.framePosition(); ok && cur != w.frameState.placedFrom {
						w.frameState.placed = nil
					}
				}
				w.updateEnvironment()
				w.windowMoved()
			}
		})
		return true
	})
	return 0
}

// finishFrameResize runs after GTK has allocated the resized window. A native configure event can precede that allocation, so it must not consume this restoration while GTK still holds the old size.
func (w *window) finishFrameResize() {
	w.placePending()
	if pending := w.frameState.resize; pending != nil &&
		gtkWidgetGetWidth(w.win) == int32(pending.size.Width) && gtkWidgetGetHeight(w.win) == int32(pending.size.Height) {
		w.frameState.resize = nil
		w.moveFrame(pending.position)
	}
	if w.readyForChildCenter() {
		w.placeOwnedChildren()
	}
}
