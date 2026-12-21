//go:build linux && !android

package linux

import (
	"bytes"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/codescan"
	"github.com/nsgo-dev/nsgo/internal/platform/picked"
)

// Scanning a code on Linux: the XDG Desktop Portal's Camera interface (org.freedesktop.portal.Camera) checks whether a camera is present (IsCameraPresent), asks the user for access (AccessCamera), and returns a PipeWire file descriptor (OpenPipeWireRemote). GStreamer's pipewiresrc pulls BGRA frames from that stream into a modal GTK 4 window while codescan decodes QR codes and barcodes off the main thread. TakePhoto shows the same camera with a button that takes the frame shown as the photo.

const (
	cameraPortalIface = "org.freedesktop.portal.Camera"
	dbusPropsIface    = "org.freedesktop.DBus.Properties"

	gstMessageEOS      = 1 << 0
	gdkKeyEscape       = 0xff1b
	gtkAlignEnd        = 2
	scanDecodeInterval = 200 * time.Millisecond
	scanPullTimeoutNS  = 100_000_000 // 100 ms
)

var scanAPI struct {
	once sync.Once
	ok   bool

	// c0 callback addresses
	cbPortalResponse uintptr
	cbCancelClicked  uintptr
	cbShutterClicked uintptr
	cbCloseRequest   uintptr
	cbKeyPressed     uintptr
}

var (
	scanProbeOnce sync.Once
	scanProbeOK   bool

	// Test hooks for capability and pipeline checks, and for the portal's access to the camera.
	scanCameraAvailable = cameraAvailable
	scanGSTAvailable    = scanGSTReady
	scanAccessCamera    func(*window, *codeScanner)
)

// bindScanCamera loads the GDBus, GStreamer, and GTK symbols used by the code scanner.
func bindScanCamera() bool {
	scanAPI.once.Do(func() {
		bindGlobalHotKeys()
		if !loadSound() {
			return
		}
		bind := func(fn *uintptr, lib uintptr, name string) bool {
			sym, err := purego.Dlsym(lib, name)
			if err != nil {
				return false
			}
			*fn = sym
			return true
		}
		for _, item := range []struct {
			fn   *uintptr
			lib  uintptr
			name string
		}{
			{&ffi.Sym.GDbusConnectionCallWithUnixFdListSync, gioLib, "g_dbus_connection_call_with_unix_fd_list_sync"},
			{&ffi.Sym.GUnixFdListGet, gioLib, "g_unix_fd_list_get"},
			{&ffi.Sym.GVariantGetHandle, glibLib, "g_variant_get_handle"},
			{&ffi.Sym.GVariantGetBoolean, glibLib, "g_variant_get_boolean"},
			{&ffi.Sym.GtkButtonNewWithLabel, gtkLib, "gtk_button_new_with_label"},
			{&ffi.Sym.GtkWindowSetModal, gtkLib, "gtk_window_set_modal"},
			{&ffi.Sym.GtkWindowSetTransientFor, gtkLib, "gtk_window_set_transient_for"},
			{&ffi.Sym.GtkWidgetSetHalign, gtkLib, "gtk_widget_set_halign"},
			{&ffi.Sym.GtkWidgetSetMarginTop, gtkLib, "gtk_widget_set_margin_top"},
			{&ffi.Sym.GtkWidgetSetMarginBottom, gtkLib, "gtk_widget_set_margin_bottom"},
			{&ffi.Sym.GtkWidgetSetMarginEnd, gtkLib, "gtk_widget_set_margin_end"},
			{&ffi.Sym.GtkWidgetSetMarginStart, gtkLib, "gtk_widget_set_margin_start"},
		} {
			if !bind(item.fn, item.lib, item.name) {
				return
			}
		}
		scanAPI.ok = true
	})
	return scanAPI.ok
}

var scanCBOnce sync.Once

func bindScanCallbacks() {
	scanCBOnce.Do(func() {
		scanAPI.cbPortalResponse = ffi.ScanPortalResponse(scanPortalResponse)
		scanAPI.cbCancelClicked = ffi.ScanCancelClicked(scanCancelClicked)
		scanAPI.cbShutterClicked = ffi.ScanShutterClicked(scanShutterClicked)
		scanAPI.cbCloseRequest = ffi.ScanCloseRequest(scanCloseRequest)
		scanAPI.cbKeyPressed = ffi.ScanKeyPressed(scanKeyPressed)
	})
}

// scanGSTReady reports whether GStreamer and the PipeWire video elements needed for scanning are installed.
func scanGSTReady() bool {
	return bindScanCamera() && gstFeature("pipewiresrc") && gstFeature("videoconvert") && gstFeature("appsink")
}

// cameraAvailable reports whether GStreamer has PipeWire camera support and org.freedesktop.portal.Camera reports IsCameraPresent == true.
func cameraAvailable() bool {
	scanProbeOnce.Do(func() {
		if !scanGSTAvailable() {
			return
		}
		bus := portalBus("")
		if bus == 0 {
			return
		}
		scanProbeOK = portalCameraPresent(bus)
	})
	return scanProbeOK
}

// portalCameraPresent reads org.freedesktop.portal.Camera's IsCameraPresent property with a bounded 250 ms timeout so headless systems without a portal fail fast.
func portalCameraPresent(bus uintptr) bool {
	args := [2]uintptr{
		ffi.GVariantTakeRef(ffi.GVariantNewString(cstr(cameraPortalIface))),
		ffi.GVariantTakeRef(ffi.GVariantNewString(cstr("IsCameraPresent"))),
	}
	defer ffi.GVariantUnref(args[0])
	defer ffi.GVariantUnref(args[1])
	params := ffi.GVariantNewTuple(&args[0], 2)
	var err uintptr
	reply := ffi.GDbusConnectionCallSync(bus, cstr(globalShortcutName), cstr(globalShortcutPath),
		cstr(dbusPropsIface), cstr("Get"), params, 0, 0, 250, 0, &err)
	if err != 0 {
		ffi.GErrorFree(err)
		return false
	}
	if reply == 0 {
		return false
	}
	defer ffi.GVariantUnref(reply)
	if ffi.GVariantNChildren(reply) < 1 {
		return false
	}
	outer := ffi.GVariantGetChildValue(reply, 0)
	defer ffi.GVariantUnref(outer)
	inner := ffi.GVariantGetVariant(outer)
	if inner == 0 {
		return false
	}
	defer ffi.GVariantUnref(inner)
	return ffi.GVariantGetBoolean(inner) != 0
}

// scanPipelineDescription builds the GStreamer pipeline pulling BGRA frames from PipeWire fd.
func scanPipelineDescription(fd int32) string {
	return fmt.Sprintf("pipewiresrc fd=%d ! videoconvert ! video/x-raw,format=BGRA ! appsink name=sink drop=true max-buffers=1 sync=false", fd)
}

// scanPortalResponseMessage translates an XDG Desktop Portal Response code into an error message.
func scanPortalResponseMessage(code uint32) string {
	switch code {
	case 0:
		return ""
	case 1:
		return "camera access denied"
	default:
		return "camera access failed"
	}
}

// codeScanner holds the state of an active Linux camera: a scan, or with photo a TakePhoto.
type codeScanner struct {
	w        *window
	id       uint32
	req      driver.ScanRequest
	photo    *driver.PickRequest
	done     atomic.Bool
	reading  atomic.Bool
	lastScan atomic.Int64

	// The frame shown last, which the shutter takes as the photo; written by pullFrames.
	frameMu      sync.Mutex
	frame        []byte
	frameW       int
	frameH       int
	shutterShown atomic.Bool

	// Portal request subscription, owned by GTK main thread.
	bus        uintptr
	requestSub uint32

	// GTK dialog widgets, owned by GTK main thread.
	dialog  uintptr
	picture uintptr
	shutter uintptr
}

// scanCode starts a Linux camera scan via the desktop portal and GStreamer.
func (w *window) scanCode(r driver.ScanRequest, id uint32) {
	fail := func(why string) {
		w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Text: why})
	}
	if !codescan.HasReader(r) {
		fail("the camera reads none of the codes asked for")
		return
	}
	if !scanGSTAvailable() {
		fail("GStreamer pipewiresrc is unavailable")
		return
	}
	w.openCamera(&codeScanner{w: w, id: id, req: r})
}

// takePhoto shows the scanner's camera with a shutter for TakePhoto, which answers id with the frame shown as a JPEG.
func (w *window) takePhoto(r driver.PickRequest, id uint32) {
	if !scanGSTAvailable() {
		w.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Text: driver.NoCamera})
		return
	}
	w.openCamera(&codeScanner{w: w, id: id, photo: &r})
}

// openCamera asks the portal for the camera and shows sc's preview once granted, ending a camera already showing.
func (w *window) openCamera(sc *codeScanner) {
	bindScanCallbacks()
	if w.scanner != nil {
		w.finishScanner(w.scanner, nil, "")
	}
	w.scanner = sc
	if scanAccessCamera != nil {
		scanAccessCamera(w, sc)
	} else {
		w.accessCamera(sc)
	}
}

// accessCamera asks the desktop portal for access to the camera for sc, whose Response (scanPortalResponse) opens its stream.
func (w *window) accessCamera(sc *codeScanner) {
	appID := w.appID
	portalQueue().enqueue(func() {
		bus := portalBus(appID)
		if bus == 0 {
			w.post(func() { w.finishScanner(sc, nil, "the desktop camera portal is unavailable") })
			return
		}
		w.post(func() {
			if sc.done.Load() || w.scanner != sc {
				return
			}
			sc.bus = bus
			token := portalToken("nsgo_cam")
			path := portalRequestPath(bus, token)
			if path == "" {
				w.finishScanner(sc, nil, "the desktop camera portal is unavailable")
				return
			}
			sc.requestSub = ffi.GDbusConnectionSignalSubscribe(bus, cstr(globalShortcutName), cstr(globalRequestIface),
				cstr("Response"), cstr(path), nil, 0, scanAPI.cbPortalResponse, w.handle, 0)
			if sc.requestSub == 0 {
				w.finishScanner(sc, nil, "the desktop camera portal is unavailable")
				return
			}
			portalQueue().enqueue(func() {
				reply := portalCall(bus, globalShortcutPath, cameraPortalIface, "AccessCamera", portalOptions(token))
				if reply == 0 {
					w.post(func() { w.finishScanner(sc, nil, "the desktop camera portal is unavailable") })
					return
				}
				ffi.GVariantUnref(reply)
			})
		})
	})
}

// scanPortalResponse handles org.freedesktop.portal.Request.Response for AccessCamera.
func scanPortalResponse(conn, sender, path, iface, signal, params, data uintptr) {
	w := windowOf(data)
	if w == nil || w.scanner == nil || w.scanner.done.Load() {
		return
	}
	sc := w.scanner
	if sc.requestSub != 0 {
		ffi.GDbusConnectionSignalUnsubscribe(sc.bus, sc.requestSub)
		sc.requestSub = 0
	}
	if ffi.GVariantNChildren(params) < 1 {
		w.finishScanner(sc, nil, "camera access failed")
		return
	}
	if msg := scanPortalResponseMessage(portalTupleUint32(params, 0)); msg != "" {
		w.finishScanner(sc, nil, msg)
		return
	}
	bus := sc.bus
	portalQueue().enqueue(func() {
		fd := openPipeWireRemote(bus)
		if fd < 0 {
			w.post(func() { w.finishScanner(sc, nil, "failed to open camera stream") })
			return
		}
		if !w.post(func() {
			if sc.done.Load() || w.scanner != sc {
				syscall.Close(int(fd))
				return
			}
			sc.startPipelineAndDialog(fd)
		}) {
			syscall.Close(int(fd))
		}
	})
}

// openPipeWireRemote calls org.freedesktop.portal.Camera.OpenPipeWireRemote and returns the PipeWire fd, or -1 on error.
func openPipeWireRemote(bus uintptr) int32 {
	opts := portalVariant("a{sv}", "{}")
	if opts == 0 {
		return -1
	}
	args := [1]uintptr{ffi.GVariantTakeRef(opts)}
	defer ffi.GVariantUnref(args[0])
	params := ffi.GVariantNewTuple(&args[0], 1)
	var outFDList, gerr uintptr
	reply := ffi.GDbusConnectionCallWithUnixFdListSync(bus, cstr(globalShortcutName), cstr(globalShortcutPath),
		cstr(cameraPortalIface), cstr("OpenPipeWireRemote"), params, 0, 0, -1, 0, &outFDList, 0, &gerr)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
	}
	if reply == 0 {
		if outFDList != 0 {
			gObjectUnref(outFDList)
		}
		return -1
	}
	defer ffi.GVariantUnref(reply)
	if outFDList == 0 {
		return -1
	}
	defer gObjectUnref(outFDList)
	if ffi.GVariantNChildren(reply) < 1 {
		return -1
	}
	child := ffi.GVariantGetChildValue(reply, 0)
	defer ffi.GVariantUnref(child)
	handleIdx := ffi.GVariantGetHandle(child)
	var fdErr uintptr
	fd := ffi.GUnixFdListGet(outFDList, handleIdx, &fdErr)
	if fdErr != 0 {
		ffi.GErrorFree(fdErr)
		return -1
	}
	return fd
}

// startPipelineAndDialog opens the GTK 4 modal preview dialog and launches the GStreamer PipeWire capture pipeline.
func (sc *codeScanner) startPipelineAndDialog(fd int32) {
	var gerr uintptr
	pipeline := ffi.GstParseLaunch(cstr(scanPipelineDescription(fd)), &gerr)
	if gerr != 0 {
		msg := soundError(gerr)
		if pipeline != 0 {
			gstObjectUnref(pipeline)
		}
		syscall.Close(int(fd))
		sc.w.finishScanner(sc, nil, msg)
		return
	}
	if pipeline == 0 {
		syscall.Close(int(fd))
		sc.w.finishScanner(sc, nil, "failed to start camera pipeline")
		return
	}
	sink := ffi.GstBinGetByName(pipeline, cstr("sink"))
	if sink == 0 {
		gstObjectUnref(pipeline)
		syscall.Close(int(fd))
		sc.w.finishScanner(sc, nil, "failed to start camera pipeline")
		return
	}
	bus := ffi.GstElementGetBus(pipeline)

	// Build modal GTK 4 preview dialog.
	win := ffi.GtkWindowNew()
	if top := sc.w.toplevel(); top != 0 {
		ffi.GtkWindowSetTransientFor(win, top)
		ffi.GtkWindowSetModal(win, 1)
	}
	ffi.GtkWindowSetDefaultSize(win, 520, 420)
	ffi.GtkWindowSetDecorated(win, 1)

	vbox := ffi.GtkBoxNew(1, 0) // GTK_ORIENTATION_VERTICAL = 1
	pic := ffi.GtkPictureNew()
	ffi.GtkPictureSetCanShrink(pic, 1)
	ffi.GtkPictureSetContentFit(pic, gtkContentFitContain)
	ffi.GtkWidgetSetHexpand(pic, 1)
	ffi.GtkWidgetSetVexpand(pic, 1)
	ffi.GtkBoxAppend(vbox, pic)

	bar := ffi.GtkBoxNew(0, 8) // GTK_ORIENTATION_HORIZONTAL = 0
	ffi.GtkWidgetSetHalign(bar, gtkAlignEnd)
	ffi.GtkWidgetSetMarginTop(bar, 12)
	ffi.GtkWidgetSetMarginBottom(bar, 12)
	ffi.GtkWidgetSetMarginStart(bar, 16)
	ffi.GtkWidgetSetMarginEnd(bar, 16)
	msgs := locales.In(sc.w.language)
	cancelBtn := ffi.GtkButtonNewWithLabel(cstr(msgs.Cancel()))
	gSignalConnect(cancelBtn, "clicked", scanAPI.cbCancelClicked, sc.w.handle)
	ffi.GtkBoxAppend(bar, cancelBtn)
	if sc.photo != nil {
		ffi.GtkWindowSetTitle(win, cstr(msgs.TakePhoto()))
		// The shutter waits for the first frame.
		sc.shutter = ffi.GtkButtonNewWithLabel(cstr(msgs.TakePhoto()))
		ffi.GtkWidgetSetSensitive(sc.shutter, 0)
		gSignalConnect(sc.shutter, "clicked", scanAPI.cbShutterClicked, sc.w.handle)
		ffi.GtkBoxAppend(bar, sc.shutter)
	}
	ffi.GtkBoxAppend(vbox, bar)

	ffi.GtkWindowSetChild(win, vbox)
	gSignalConnect(win, "close-request", scanAPI.cbCloseRequest, sc.w.handle)
	keys := ffi.GtkEventControllerKeyNew()
	gSignalConnect(keys, "key-pressed", scanAPI.cbKeyPressed, sc.w.handle)
	ffi.GtkWidgetAddController(win, keys)

	sc.dialog = win
	sc.picture = pic
	ffi.GtkWindowPresent(win)

	gstElementSetState(pipeline, gstStatePlaying)
	go sc.pullFrames(pipeline, sink, bus, fd)
}

// pullFrames pulls BGRA camera frames from GStreamer appsink, updates the preview, and decodes codes.
func (sc *codeScanner) pullFrames(pipeline, sink, bus uintptr, fd int32) {
	defer func() {
		gstElementSetState(pipeline, gstStateNull)
		if bus != 0 {
			gstObjectUnref(bus)
		}
		gstObjectUnref(sink)
		gstObjectUnref(pipeline)
		syscall.Close(int(fd))
	}()

	for !sc.done.Load() {
		if bus != 0 {
			if msg := gstBusPopFiltered(bus, gstMessageError|gstMessageEOS); msg != 0 {
				var gerr uintptr
				if (*gstMessageHeader)(cPointer(msg)).kind == gstMessageError {
					gstMessageParseError(msg, &gerr, 0)
				}
				gstMiniObjectUnref(msg)
				errText := "the camera stream ended"
				if gerr != 0 {
					errText = soundError(gerr)
				}
				sc.w.post(func() { sc.w.finishScanner(sc, nil, errText) })
				return
			}
		}
		sample := gstAppSinkTryPullSample(sink, scanPullTimeoutNS)
		if sample == 0 {
			if gstAppSinkIsEOS(sink) != 0 {
				sc.w.post(func() { sc.w.finishScanner(sc, nil, "the camera stream ended") })
				return
			}
			continue
		}
		pix, width, height := extractSampleBGRA(sample)
		gstMiniObjectUnref(sample)
		if len(pix) == 0 || width <= 0 || height <= 0 {
			continue
		}

		// Update preview on the GTK main thread.
		previewPix := pix
		sc.w.post(func() {
			if sc.done.Load() || sc.picture == 0 {
				return
			}
			bytes := ffi.GBytesNew(unsafe.Pointer(&previewPix[0]), uintptr(len(previewPix)))
			if bytes == 0 {
				return
			}
			const bgraPremultiplied = 0
			tex := ffi.GdkMemoryTextureNew(int32(width), int32(height), bgraPremultiplied, bytes, uintptr(width*4))
			ffi.GBytesUnref(bytes)
			if tex != 0 {
				ffi.GtkPictureSetPaintable(sc.picture, tex)
				gObjectUnref(tex)
			}
		})

		if sc.photo != nil {
			sc.frameMu.Lock()
			sc.frame, sc.frameW, sc.frameH = pix, width, height
			sc.frameMu.Unlock()
			if sc.shutterShown.CompareAndSwap(false, true) {
				sc.w.post(func() {
					if !sc.done.Load() && sc.shutter != 0 {
						ffi.GtkWidgetSetSensitive(sc.shutter, 1)
					}
				})
			}
			continue
		}

		// Decode at most every scanDecodeInterval without stacking decodes.
		now := time.Now().UnixNano()
		if now-sc.lastScan.Load() < int64(scanDecodeInterval) || !sc.reading.CompareAndSwap(false, true) {
			continue
		}
		sc.lastScan.Store(now)
		decodePix := bytes.Clone(pix)
		go func() {
			defer sc.reading.Store(false)
			code := codescan.DecodeBGRA(decodePix, width, height, width*4, sc.req)
			if code == nil || sc.done.Load() {
				return
			}
			sc.w.post(func() { sc.w.finishScanner(sc, code, "") })
		}()
	}
}

// extractSampleBGRA copies the BGRA bytes and dimensions out of a GstSample of packed rows, as the camera and video frame pipelines negotiate.
func extractSampleBGRA(sample uintptr) ([]byte, int, int) {
	caps := ffi.GstSampleGetCaps(sample)
	if caps == 0 {
		return nil, 0, 0
	}
	st := ffi.GstCapsGetStructure(caps, 0)
	if st == 0 {
		return nil, 0, 0
	}
	var w, h int32
	if ffi.GstStructureGetInt(st, cstr("width"), &w) == 0 || ffi.GstStructureGetInt(st, cstr("height"), &h) == 0 || w <= 0 || h <= 0 {
		return nil, 0, 0
	}
	buf := ffi.GstSampleGetBuffer(sample)
	if buf == 0 {
		return nil, 0, 0
	}
	need := int(w) * int(h) * 4
	size := int(ffi.GstBufferGetSize(buf))
	if size < need {
		return nil, 0, 0
	}
	pix := make([]byte, need)
	if int(ffi.GstBufferExtract(buf, 0, unsafe.Pointer(&pix[0]), uintptr(need))) < need {
		return nil, 0, 0
	}
	return pix, int(w), int(h)
}

func scanCancelClicked(_, data uintptr) {
	if w := windowOf(data); w != nil && w.scanner != nil {
		w.finishScanner(w.scanner, nil, "")
	}
}

func scanShutterClicked(_, data uintptr) {
	if w := windowOf(data); w != nil && w.scanner != nil {
		w.shootPhoto(w.scanner)
	}
}

// shootPhoto ends sc's camera and answers its TakePhoto with the frame shown last, encoded off the main thread.
func (w *window) shootPhoto(sc *codeScanner) {
	if sc.photo == nil {
		return
	}
	sc.frameMu.Lock()
	pix, width, height := sc.frame, sc.frameW, sc.frameH
	sc.frameMu.Unlock()
	if len(pix) == 0 || !w.endScanner(sc) {
		return
	}
	r, id, eng := *sc.photo, sc.id, w.engine
	if eng == nil {
		return
	}
	go func() {
		photo, err := picked.Photo(r, pix, width, height, width*4)
		ev := driver.Event{Kind: driver.EventPick, Count: id}
		if err != nil {
			ev.Text = err.Error()
		} else {
			ev.Data = []driver.PickedFile{photo}
		}
		eng.Dispatch(ev)
	}()
}

func scanCloseRequest(_, data uintptr) int32 {
	if w := windowOf(data); w != nil && w.scanner != nil {
		w.finishScanner(w.scanner, nil, "")
	}
	return 1
}

func scanKeyPressed(_, keyval, _, _, data uintptr) int32 {
	if keyval == gdkKeyEscape {
		if w := windowOf(data); w != nil && w.scanner != nil {
			w.finishScanner(w.scanner, nil, "")
			return 1
		}
	}
	return 0
}

// finishScanner tears down sc once on the GTK main thread and dispatches EventPick: with code for a scan, and with nothing when the user closed the camera.
func (w *window) finishScanner(sc *codeScanner, code *driver.ScannedCode, errText string) {
	if !w.endScanner(sc) {
		return
	}
	ev := driver.Event{Kind: driver.EventPick, Count: sc.id, Text: errText}
	if code != nil {
		ev.Data = code
	}
	if w.engine != nil {
		w.engine.Dispatch(ev)
	}
}

// endScanner tears down sc on the GTK main thread, reporting whether it had not ended already.
func (w *window) endScanner(sc *codeScanner) bool {
	if sc == nil || !sc.done.CompareAndSwap(false, true) {
		return false
	}
	if sc.requestSub != 0 && sc.bus != 0 {
		ffi.GDbusConnectionSignalUnsubscribe(sc.bus, sc.requestSub)
		sc.requestSub = 0
	}
	if sc.dialog != 0 {
		dialog := sc.dialog
		sc.dialog = 0
		sc.picture = 0
		sc.shutter = 0
		gtkWindowDestroy(dialog)
	}
	if w.scanner == sc {
		w.scanner = nil
	}
	return true
}

// closeScanner cancels any active scanner when window w closes.
func (w *window) closeScanner() {
	if w.scanner != nil {
		w.finishScanner(w.scanner, nil, "")
	}
}
