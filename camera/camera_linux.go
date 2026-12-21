//go:build linux && !android && !nsgoandroidhost && !nsgotui

package camera

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	linuxPortalDest   = "org.freedesktop.portal.Desktop"
	linuxPortalPath   = "/org/freedesktop/portal/desktop"
	linuxCameraIface  = "org.freedesktop.portal.Camera"
	linuxRequestIface = "org.freedesktop.portal.Request"
	linuxDBusProps    = "org.freedesktop.DBus.Properties"
	linuxPortalDevID  = DeviceID("portal:default")

	gstStateChangeFailure = 0
	gstStateNull          = 1
	gstStatePlaying       = 4
	gstMessageEOS         = 1 << 0
	gstMessageError       = 1 << 1

	linuxPullTimeoutNS = 100_000_000 // 100ms

	// V4L2 ioctl VIDIOC_QUERYCAP (_IOR('V', 0, struct v4l2_capability[104])).
	vidiocQueryCap          = 0x80685600
	v4l2CapVideoCapture     = 0x00000001
	v4l2CapVideoCaptureMP   = 0x00001000
	v4l2CapDeviceCaps       = 0x80000000
	v4l2CapabilityStructLen = 104
)

var linuxCam struct {
	once   sync.Once
	gstOK  bool
	dbusOK bool
}

func cstr(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func goCString(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func loadLinuxCamera() bool {
	linuxCam.once.Do(func() {
		var gstLib, gstAppLib uintptr
		var err error
		for _, name := range []string{"libgstreamer-1.0.so.0", "libgstreamer-1.0.so"} {
			gstLib, err = purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err == nil {
				break
			}
		}
		if gstLib == 0 {
			return
		}
		for _, name := range []string{"libgstapp-1.0.so.0", "libgstapp-1.0.so"} {
			gstAppLib, err = purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err == nil {
				break
			}
		}
		if gstAppLib == 0 {
			return
		}
		glibLib, _ := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		gobjLib, _ := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		gioLib, _ := purego.Dlopen("libgio-2.0.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)

		bind := func(addr *uintptr, lib uintptr, symName string) bool {
			if lib == 0 {
				return false
			}
			sym, err := purego.Dlsym(lib, symName)
			if err != nil {
				return false
			}
			*addr = sym
			return true
		}

		for _, item := range []struct {
			addr *uintptr
			lib  uintptr
			name string
		}{
			{&ffi.Sym.GstInitCheck, gstLib, "gst_init_check"},
			{&ffi.Sym.GstElementFactoryFind, gstLib, "gst_element_factory_find"},
			{&ffi.Sym.GstObjectUnref, gstLib, "gst_object_unref"},
			{&ffi.Sym.GstMiniObjectUnref, gstLib, "gst_mini_object_unref"},
			{&ffi.Sym.GstParseLaunch, gstLib, "gst_parse_launch"},
			{&ffi.Sym.GstBinGetByName, gstLib, "gst_bin_get_by_name"},
			{&ffi.Sym.GstElementSetState, gstLib, "gst_element_set_state"},
			{&ffi.Sym.GstElementGetBus, gstLib, "gst_element_get_bus"},
			{&ffi.Sym.GstBusPopFiltered, gstLib, "gst_bus_pop_filtered"},
			{&ffi.Sym.GstSampleGetCaps, gstLib, "gst_sample_get_caps"},
			{&ffi.Sym.GstSampleGetBuffer, gstLib, "gst_sample_get_buffer"},
			{&ffi.Sym.GstCapsGetStructure, gstLib, "gst_caps_get_structure"},
			{&ffi.Sym.GstStructureGetInt, gstLib, "gst_structure_get_int"},
			{&ffi.Sym.GstStructureGetString, gstLib, "gst_structure_get_string"},
			{&ffi.Sym.GstBufferGetSize, gstLib, "gst_buffer_get_size"},
			{&ffi.Sym.GstBufferExtract, gstLib, "gst_buffer_extract"},
			{&ffi.Sym.GstAppSinkTryPullSample, gstAppLib, "gst_app_sink_try_pull_sample"},
			{&ffi.Sym.GstAppSinkIsEos, gstAppLib, "gst_app_sink_is_eos"},
		} {
			if !bind(item.addr, item.lib, item.name) {
				return
			}
		}
		if glibLib != 0 {
			bind(&ffi.Sym.GErrorFree, glibLib, "g_error_free")
		}
		if ffi.GstInitCheck(0, 0, nil) == 0 {
			return
		}
		linuxCam.gstOK = true

		// Optional XDG Portal (GDBus) symbols.
		if glibLib != 0 && gobjLib != 0 && gioLib != 0 {
			dbusAll := true
			for _, item := range []struct {
				addr *uintptr
				lib  uintptr
				name string
			}{
				{&ffi.Sym.GObjectUnref, gobjLib, "g_object_unref"},
				{&ffi.Sym.GVariantNewString, glibLib, "g_variant_new_string"},
				{&ffi.Sym.GVariantNewTuple, glibLib, "g_variant_new_tuple"},
				{&ffi.Sym.GVariantNewParsed, glibLib, "g_variant_new_parsed"},
				{&ffi.Sym.GVariantTakeRef, glibLib, "g_variant_take_ref"},
				{&ffi.Sym.GVariantUnref, glibLib, "g_variant_unref"},
				{&ffi.Sym.GVariantNChildren, glibLib, "g_variant_n_children"},
				{&ffi.Sym.GVariantGetChildValue, glibLib, "g_variant_get_child_value"},
				{&ffi.Sym.GVariantGetVariant, glibLib, "g_variant_get_variant"},
				{&ffi.Sym.GVariantGetBoolean, glibLib, "g_variant_get_boolean"},
				{&ffi.Sym.GVariantGetHandle, glibLib, "g_variant_get_handle"},
				{&ffi.Sym.GVariantGetUint32, glibLib, "g_variant_get_uint32"},
				{&ffi.Sym.GMainContextNew, glibLib, "g_main_context_new"},
				{&ffi.Sym.GMainContextUnref, glibLib, "g_main_context_unref"},
				{&ffi.Sym.GMainContextPushThreadDefault, glibLib, "g_main_context_push_thread_default"},
				{&ffi.Sym.GMainContextPopThreadDefault, glibLib, "g_main_context_pop_thread_default"},
				{&ffi.Sym.GMainContextIteration, glibLib, "g_main_context_iteration"},
				{&ffi.Sym.GMainContextWakeup, glibLib, "g_main_context_wakeup"},
				{&ffi.Sym.GBusGetSync, gioLib, "g_bus_get_sync"},
				{&ffi.Sym.GDbusConnectionCallSync, gioLib, "g_dbus_connection_call_sync"},
				{&ffi.Sym.GDbusConnectionCallWithUnixFdListSync, gioLib, "g_dbus_connection_call_with_unix_fd_list_sync"},
				{&ffi.Sym.GDbusConnectionGetUniqueName, gioLib, "g_dbus_connection_get_unique_name"},
				{&ffi.Sym.GDbusConnectionSignalSubscribe, gioLib, "g_dbus_connection_signal_subscribe"},
				{&ffi.Sym.GDbusConnectionSignalUnsubscribe, gioLib, "g_dbus_connection_signal_unsubscribe"},
				{&ffi.Sym.GUnixFdListGet, gioLib, "g_unix_fd_list_get"},
			} {
				if !bind(item.addr, item.lib, item.name) {
					dbusAll = false
					break
				}
			}
			linuxCam.dbusOK = dbusAll
		}
	})
	return linuxCam.gstOK
}

func gstHasFeature(name string) bool {
	if !loadLinuxCamera() {
		return false
	}
	f := ffi.GstElementFactoryFind(cstr(name))
	if f == 0 {
		return false
	}
	ffi.GstObjectUnref(f)
	return true
}

func platformSupported() bool {
	if !loadLinuxCamera() {
		return false
	}
	return gstHasFeature("appsink") && gstHasFeature("videoconvert") &&
		(gstHasFeature("pipewiresrc") || gstHasFeature("v4l2src"))
}

func linuxSandboxed() bool {
	if _, err := os.Stat("/.flatpak-info"); err == nil {
		return true
	}
	return os.Getenv("SNAP") != ""
}

func linuxSessionBus() uintptr {
	if !linuxCam.dbusOK {
		return 0
	}
	const gBusTypeSession = 2
	var gerr uintptr
	bus := ffi.GBusGetSync(gBusTypeSession, 0, &gerr)
	if gerr != 0 && ffi.Sym.GErrorFree != 0 {
		ffi.GErrorFree(gerr)
	}
	return bus
}

func portalCameraPresent(bus uintptr) bool {
	if bus == 0 || !linuxCam.dbusOK {
		return false
	}
	args := [2]uintptr{
		ffi.GVariantTakeRef(ffi.GVariantNewString(cstr(linuxCameraIface))),
		ffi.GVariantTakeRef(ffi.GVariantNewString(cstr("IsCameraPresent"))),
	}
	defer ffi.GVariantUnref(args[0])
	defer ffi.GVariantUnref(args[1])
	params := ffi.GVariantNewTuple(&args[0], 2)
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(bus, cstr(linuxPortalDest), cstr(linuxPortalPath),
		cstr(linuxDBusProps), cstr("Get"), params, 0, 0, 250, 0, &gerr)
	if gerr != 0 {
		if ffi.Sym.GErrorFree != 0 {
			ffi.GErrorFree(gerr)
		}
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

// discoverV4L2Devices enumerates Linux video capture devices from /sys/class/video4linux.
func discoverV4L2Devices() []Device {
	entries, err := os.ReadDir("/sys/class/video4linux")
	if err != nil {
		return nil
	}
	type numbered struct {
		num  int
		name string
	}
	var nodes []numbered
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "video") {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(name, "video"))
		if err != nil {
			continue
		}
		nodes = append(nodes, numbered{num: n, name: name})
	}
	slices.SortFunc(nodes, func(a, b numbered) int { return a.num - b.num })

	var out []Device
	for _, node := range nodes {
		devPath := filepath.Join("/dev", node.name)
		card, isCapture := queryV4L2Capture(devPath)
		if !isCapture {
			continue
		}
		if card == "" {
			if raw, err := os.ReadFile(filepath.Join("/sys/class/video4linux", node.name, "name")); err == nil {
				card = strings.TrimSpace(string(raw))
			}
		}
		if card == "" {
			card = devPath
		}
		out = append(out, Device{
			ID:      DeviceID(devPath),
			Name:    card,
			Facing:  inferFacingFromName(card),
			Default: len(out) == 0,
		})
	}
	return out
}

func queryV4L2Capture(devPath string) (string, bool) {
	fd, err := syscall.Open(devPath, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", false
	}
	defer syscall.Close(fd)

	var capBuf [v4l2CapabilityStructLen]byte
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), vidiocQueryCap, uintptr(unsafe.Pointer(&capBuf[0])))
	if errno != 0 {
		return "", false
	}
	// struct v4l2_capability: driver[16], card[32], bus_info[32], version(4), capabilities(4), device_caps(4), reserved[3](12).
	caps := *(*uint32)(unsafe.Pointer(&capBuf[84]))
	devCaps := *(*uint32)(unsafe.Pointer(&capBuf[88]))
	effective := caps
	if caps&v4l2CapDeviceCaps != 0 {
		effective = devCaps
	}
	if effective&(v4l2CapVideoCapture|v4l2CapVideoCaptureMP) == 0 {
		return "", false
	}
	card := capBuf[16:48]
	if idx := bytes.IndexByte(card, 0); idx >= 0 {
		card = card[:idx]
	}
	return strings.TrimSpace(string(card)), true
}

func platformDevices(done func([]Device, error)) {
	if !platformSupported() {
		done(nil, ErrUnsupported)
		return
	}
	go func() {
		var devs []Device
		if !linuxSandboxed() && gstHasFeature("v4l2src") {
			devs = discoverV4L2Devices()
		}
		if len(devs) == 0 && gstHasFeature("pipewiresrc") {
			bus := linuxSessionBus()
			if bus != 0 {
				if portalCameraPresent(bus) {
					devs = []Device{{
						ID:      linuxPortalDevID,
						Name:    "Camera",
						Facing:  FacingUnknown,
						Default: true,
					}}
				}
				ffi.GObjectUnref(bus)
			}
		}
		done(devs, nil)
	}()
}

var (
	portalTokenSeq atomic.Uint64
	portalWaitSeq  atomic.Uintptr
	portalWaitMu   sync.Mutex
	portalWaiters  = map[uintptr]*portalWait{}
	portalCBOnce   sync.Once
	portalRespCB   uintptr
)

type portalWait struct {
	ctx  uintptr
	done atomic.Bool
	code uint32
}

func registerPortalCallback() uintptr {
	portalCBOnce.Do(func() {
		portalRespCB = ffi.CameraPortalResponse(func(_, _, _, _, _, params, data uintptr) {
			portalWaitMu.Lock()
			w := portalWaiters[data]
			portalWaitMu.Unlock()
			if w == nil {
				return
			}
			var code uint32 = 2
			if params != 0 && ffi.GVariantNChildren(params) >= 1 {
				child := ffi.GVariantGetChildValue(params, 0)
				code = ffi.GVariantGetUint32(child)
				ffi.GVariantUnref(child)
			}
			w.code = code
			w.done.Store(true)
			if w.ctx != 0 {
				ffi.GMainContextWakeup(w.ctx)
			}
		})
	})
	return portalRespCB
}

func openPortalPipeWireFD(stopped *atomic.Bool) (int32, error) {
	if !linuxCam.dbusOK {
		return -1, errors.New("camera: XDG camera portal is unavailable")
	}
	bus := linuxSessionBus()
	if bus == 0 {
		return -1, errors.New("camera: D-Bus session bus is unavailable")
	}
	defer ffi.GObjectUnref(bus)

	// Fast path: OpenPipeWireRemote works immediately if permission was already granted.
	if fd, err := callOpenPipeWireRemote(bus); fd >= 0 {
		return fd, nil
	} else if errors.Is(err, ErrDenied) {
		// Fall through to AccessCamera to prompt or confirm denial.
	}

	uniqueAddr := ffi.GDbusConnectionGetUniqueName(bus)
	unique := goCString(*(**byte)(unsafe.Pointer(&uniqueAddr)))
	if unique == "" {
		return -1, errors.New("camera: D-Bus unique name unavailable")
	}
	sanitized := strings.ReplaceAll(strings.TrimPrefix(unique, ":"), ".", "_")
	token := fmt.Sprintf("nsgo_cam_%d", portalTokenSeq.Add(1))
	reqPath := "/org/freedesktop/portal/desktop/request/" + sanitized + "/" + token

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ctx := ffi.GMainContextNew()
	defer ffi.GMainContextUnref(ctx)
	ffi.GMainContextPushThreadDefault(ctx)
	defer ffi.GMainContextPopThreadDefault(ctx)

	cb := registerPortalCallback()
	wait := &portalWait{ctx: ctx}
	key := portalWaitSeq.Add(1)
	portalWaitMu.Lock()
	portalWaiters[key] = wait
	portalWaitMu.Unlock()
	defer func() {
		portalWaitMu.Lock()
		delete(portalWaiters, key)
		portalWaitMu.Unlock()
	}()

	sub := ffi.GDbusConnectionSignalSubscribe(bus, cstr(linuxPortalDest), cstr(linuxRequestIface),
		cstr("Response"), cstr(reqPath), nil, 0, cb, key, 0)
	if sub == 0 {
		return -1, errors.New("camera: failed to subscribe to portal response")
	}
	defer ffi.GDbusConnectionSignalUnsubscribe(bus, sub)

	opts := ffi.GVariantNewParsed(cstr(fmt.Sprintf("{'handle_token': <'%s'>}", token)))
	if opts == 0 {
		return -1, errors.New("camera: failed to construct portal options")
	}
	args := [1]uintptr{ffi.GVariantTakeRef(opts)}
	defer ffi.GVariantUnref(args[0])
	params := ffi.GVariantNewTuple(&args[0], 1)
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(bus, cstr(linuxPortalDest), cstr(linuxPortalPath),
		cstr(linuxCameraIface), cstr("AccessCamera"), params, 0, 0, 10_000, 0, &gerr)
	if gerr != 0 {
		if ffi.Sym.GErrorFree != 0 {
			ffi.GErrorFree(gerr)
		}
		return -1, errors.New("camera: AccessCamera portal call failed")
	}
	if reply != 0 {
		ffi.GVariantUnref(reply)
	}

	deadline := time.Now().Add(2 * time.Minute)
	for !wait.done.Load() && !stopped.Load() && time.Now().Before(deadline) {
		ffi.GMainContextIteration(ctx, 0)
		if !wait.done.Load() {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if stopped.Load() {
		return -1, nil
	}
	if !wait.done.Load() {
		return -1, errors.New("camera: timed out waiting for portal authorization")
	}
	switch wait.code {
	case 0:
		return callOpenPipeWireRemote(bus)
	case 1:
		return -1, ErrDenied
	default:
		return -1, errors.New("camera: portal camera authorization failed")
	}
}

func callOpenPipeWireRemote(bus uintptr) (int32, error) {
	opts := ffi.GVariantNewParsed(cstr("@a{sv} {}"))
	if opts == 0 {
		return -1, errors.New("camera: failed to build portal options")
	}
	args := [1]uintptr{ffi.GVariantTakeRef(opts)}
	defer ffi.GVariantUnref(args[0])
	params := ffi.GVariantNewTuple(&args[0], 1)
	var outFDList, gerr uintptr
	reply := ffi.GDbusConnectionCallWithUnixFdListSync(bus, cstr(linuxPortalDest), cstr(linuxPortalPath),
		cstr(linuxCameraIface), cstr("OpenPipeWireRemote"), params, 0, 0, 5_000, 0, &outFDList, 0, &gerr)
	if gerr != 0 {
		if ffi.Sym.GErrorFree != 0 {
			ffi.GErrorFree(gerr)
		}
		if outFDList != 0 {
			ffi.GObjectUnref(outFDList)
		}
		return -1, ErrDenied
	}
	if reply == 0 {
		if outFDList != 0 {
			ffi.GObjectUnref(outFDList)
		}
		return -1, errors.New("camera: OpenPipeWireRemote returned no reply")
	}
	defer ffi.GVariantUnref(reply)
	if outFDList == 0 {
		return -1, errors.New("camera: OpenPipeWireRemote returned no file descriptor")
	}
	defer ffi.GObjectUnref(outFDList)
	if ffi.GVariantNChildren(reply) < 1 {
		return -1, errors.New("camera: empty OpenPipeWireRemote reply")
	}
	child := ffi.GVariantGetChildValue(reply, 0)
	defer ffi.GVariantUnref(child)
	idx := ffi.GVariantGetHandle(child)
	var fdErr uintptr
	fd := ffi.GUnixFdListGet(outFDList, idx, &fdErr)
	if fdErr != 0 {
		if ffi.Sym.GErrorFree != 0 {
			ffi.GErrorFree(fdErr)
		}
		return -1, errors.New("camera: failed to extract PipeWire file descriptor")
	}
	return fd, nil
}

func linuxGSTFormatName(f PixelFormat) (string, PixelFormat) {
	switch f {
	case FormatBGRA:
		return "BGRA", FormatBGRA
	case FormatRGBA:
		return "RGBA", FormatRGBA
	case FormatI420:
		return "I420", FormatI420
	default: // FormatAny, FormatNV12
		return "NV12", FormatNV12
	}
}

func buildLinuxPipelineDesc(source string, o Options) (string, PixelFormat) {
	gstFmt, outFmt := linuxGSTFormatName(o.Format)
	var caps strings.Builder
	caps.WriteString("video/x-raw,format=")
	caps.WriteString(gstFmt)
	var chain strings.Builder
	chain.WriteString(source)
	chain.WriteString(" ! videoconvert")
	if o.Width > 0 && o.Height > 0 && gstHasFeature("videoscale") {
		chain.WriteString(" ! videoscale")
		fmt.Fprintf(&caps, ",width=%d,height=%d", o.Width, o.Height)
	}
	if o.FPS > 0 && gstHasFeature("videorate") {
		chain.WriteString(" ! videorate")
		fmt.Fprintf(&caps, ",framerate=%d/1", o.FPS)
	}
	fmt.Fprintf(&chain, " ! %s ! appsink name=sink drop=true max-buffers=1 sync=false", caps.String())
	return chain.String(), outFmt
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !platformSupported() {
		done(ErrUnsupported)
		return func() {}
	}
	var stopped atomic.Bool
	var finishOnce sync.Once
	finish := func(err error) {
		finishOnce.Do(func() {
			if done != nil {
				done(err)
			}
		})
	}
	go func() {
		err := runLinuxCameraStream(o, &stopped, frame)
		if stopped.Load() {
			finish(nil)
			return
		}
		finish(err)
	}()
	return func() {
		stopped.Store(true)
	}
}

func runLinuxCameraStream(o Options, stopped *atomic.Bool, onFrame func(Frame)) error {
	var source string
	var pipewireFD int32 = -1
	defer func() {
		if pipewireFD >= 0 {
			_ = syscall.Close(int(pipewireFD))
		}
	}()

	usePortal := o.Device == linuxPortalDevID || linuxSandboxed()
	var selected Device
	if !usePortal && gstHasFeature("v4l2src") {
		devs := discoverV4L2Devices()
		if chosen, ok := selectDevice(devs, o.Device, o.Facing); ok {
			selected = chosen
			source = fmt.Sprintf("v4l2src device=%s", chosen.ID)
		} else if o.Device != "" {
			return fmt.Errorf("%w: device %q", ErrNotFound, o.Device)
		} else {
			usePortal = true
		}
	} else {
		usePortal = true
	}

	if usePortal {
		if !gstHasFeature("pipewiresrc") {
			return fmt.Errorf("%w: no camera backend available", ErrNotFound)
		}
		fd, err := openPortalPipeWireFD(stopped)
		if err != nil {
			return err
		}
		if stopped.Load() {
			if fd >= 0 {
				_ = syscall.Close(int(fd))
			}
			return nil
		}
		if fd < 0 {
			return fmt.Errorf("%w: failed to open portal camera", ErrNotFound)
		}
		pipewireFD = fd
		source = fmt.Sprintf("pipewiresrc fd=%d", fd)
	}

	desc, outFmt := buildLinuxPipelineDesc(source, o)
	var gerr uintptr
	pipeline := ffi.GstParseLaunch(cstr(desc), &gerr)
	if gerr != 0 {
		if ffi.Sym.GErrorFree != 0 {
			ffi.GErrorFree(gerr)
		}
		if pipeline != 0 {
			ffi.GstObjectUnref(pipeline)
		}
		return errors.New("camera: failed to start GStreamer pipeline")
	}
	if pipeline == 0 {
		return errors.New("camera: failed to create GStreamer pipeline")
	}
	sink := ffi.GstBinGetByName(pipeline, cstr("sink"))
	if sink == 0 {
		ffi.GstObjectUnref(pipeline)
		return errors.New("camera: GStreamer appsink missing")
	}
	bus := ffi.GstElementGetBus(pipeline)

	defer func() {
		ffi.GstElementSetState(pipeline, gstStateNull)
		if bus != 0 {
			ffi.GstObjectUnref(bus)
		}
		ffi.GstObjectUnref(sink)
		ffi.GstObjectUnref(pipeline)
	}()

	if ffi.GstElementSetState(pipeline, gstStatePlaying) == gstStateChangeFailure {
		return errors.New("camera: GStreamer pipeline failed to start")
	}
	startTime := time.Now()
	mirrored := selected.Facing == FacingFront

	for !stopped.Load() {
		if bus != 0 {
			if msg := ffi.GstBusPopFiltered(bus, gstMessageError|gstMessageEOS); msg != 0 {
				ffi.GstMiniObjectUnref(msg)
				return ErrInterrupted
			}
		}
		sample := ffi.GstAppSinkTryPullSample(sink, linuxPullTimeoutNS)
		if sample == 0 {
			if ffi.GstAppSinkIsEos(sink) != 0 {
				return ErrInterrupted
			}
			continue
		}
		f, ok := extractLinuxGSTSample(sample, outFmt, time.Since(startTime), mirrored)
		ffi.GstMiniObjectUnref(sample)
		if !ok {
			continue
		}
		if o.Format != FormatAny && f.Format != o.Format {
			f = convertFrame(f, o.Format)
		}
		if onFrame != nil && !stopped.Load() {
			onFrame(f)
		}
	}
	return nil
}

func extractLinuxGSTSample(sample uintptr, fallbackFmt PixelFormat, ts time.Duration, mirrored bool) (Frame, bool) {
	caps := ffi.GstSampleGetCaps(sample)
	if caps == 0 {
		return Frame{}, false
	}
	st := ffi.GstCapsGetStructure(caps, 0)
	if st == 0 {
		return Frame{}, false
	}
	var w, h int32
	if ffi.GstStructureGetInt(st, cstr("width"), &w) == 0 || ffi.GstStructureGetInt(st, cstr("height"), &h) == 0 || w <= 0 || h <= 0 {
		return Frame{}, false
	}
	format := fallbackFmt
	if fmtName := goCString(ffi.GstStructureGetString(st, cstr("format"))); fmtName != "" {
		switch fmtName {
		case "BGRA":
			format = FormatBGRA
		case "RGBA":
			format = FormatRGBA
		case "NV12":
			format = FormatNV12
		case "I420":
			format = FormatI420
		}
	}
	buf := ffi.GstSampleGetBuffer(sample)
	if buf == 0 {
		return Frame{}, false
	}
	size := int(ffi.GstBufferGetSize(buf))
	width, height := int(w), int(h)
	var need int
	var planes []Plane
	var stride int
	switch format {
	case FormatBGRA, FormatRGBA:
		stride = width * 4
		need = stride * height
		planes = packedPlanes(stride, height)
	case FormatNV12:
		planes, need = nv12Planes(width, height)
		stride = planes[0].Stride
	case FormatI420:
		planes, need = i420Planes(width, height)
		stride = planes[0].Stride
	default:
		return Frame{}, false
	}
	if size < need {
		return Frame{}, false
	}
	data := make([]byte, need)
	if int(ffi.GstBufferExtract(buf, 0, unsafe.Pointer(&data[0]), uintptr(need))) < need {
		return Frame{}, false
	}
	return Frame{
		Data:      data,
		Format:    format,
		Width:     width,
		Height:    height,
		Stride:    stride,
		Planes:    planes,
		Timestamp: ts,
		Mirrored:  mirrored,
	}, true
}
