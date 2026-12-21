//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	linuxPortalBusName       = "org.freedesktop.portal.Desktop"
	linuxPortalObjectPath    = "/org/freedesktop/portal/desktop"
	linuxScreenCastIface     = "org.freedesktop.portal.ScreenCast"
	linuxPortalRequestIface  = "org.freedesktop.portal.Request"
	linuxPortalSessionIface  = "org.freedesktop.portal.Session"
	linuxDBusPropertiesIface = "org.freedesktop.DBus.Properties"

	linuxBusSession       = 2
	linuxPortalTimeoutMs  = 5000
	linuxPortalProbeMs    = 2000
	linuxSourceMonitor    = uint32(1)
	linuxSourceWindow     = uint32(2)
	linuxCursorHidden     = uint32(1)
	linuxCursorEmbedded   = uint32(2)
	linuxPortalResponseOK = uint32(0)
	linuxPortalCancelled  = uint32(1)

	gstStateNull    = int32(1)
	gstStatePlaying = int32(4)
	gstMsgEOS       = uint32(1 << 0)
	gstMsgError     = uint32(1 << 1)
)

type linuxVideoPlane struct {
	metaFlags                                uint32
	metaInfo, buffer                         uintptr
	flags, format, id, width, height, planes uint32
	offset                                   [4]uintptr
	stride                                   [4]int32
}

var linuxTokenSeq atomic.Uint64

var linuxLibs struct {
	once          sync.Once
	loaded        bool
	portalVersion uint32
	cursorModes   uint32
	hasVideoScale bool

	signalCB uintptr
}

func linuxDlopenFirst(names ...string) (uintptr, error) {
	var lastErr error
	for _, name := range names {
		h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		lastErr = err
	}
	return 0, lastErr
}

// linuxBindSymbols stores each symbol's address in lib in the field of
// ffi.Sym its declaration calls through.
func linuxBindSymbols(lib uintptr, syms map[string]*uintptr) bool {
	for name, addr := range syms {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return false
		}
		*addr = sym
	}
	return true
}

func linuxCStr(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func linuxCPtr(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func linuxGoStr(p uintptr) string {
	if p == 0 {
		return ""
	}
	ptr := (*byte)(linuxCPtr(p))
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

func loadLinuxCapture() bool {
	linuxLibs.once.Do(func() {
		glib, err := linuxDlopenFirst("libglib-2.0.so.0", "libglib-2.0.so")
		if err != nil {
			return
		}
		gobj, err := linuxDlopenFirst("libgobject-2.0.so.0", "libgobject-2.0.so")
		if err != nil {
			return
		}
		gio, err := linuxDlopenFirst("libgio-2.0.so.0", "libgio-2.0.so")
		if err != nil {
			return
		}
		gst, err := linuxDlopenFirst("libgstreamer-1.0.so.0", "libgstreamer-1.0.so")
		if err != nil {
			return
		}
		gstapp, err := linuxDlopenFirst("libgstapp-1.0.so.0", "libgstapp-1.0.so")
		if err != nil {
			return
		}

		if !linuxBindSymbols(glib, map[string]*uintptr{
			"g_free":                             &ffi.Sym.GFree,
			"g_error_free":                       &ffi.Sym.GErrorFree,
			"g_main_context_new":                 &ffi.Sym.GMainContextNew,
			"g_main_context_unref":               &ffi.Sym.GMainContextUnref,
			"g_main_context_push_thread_default": &ffi.Sym.GMainContextPushThreadDefault,
			"g_main_context_pop_thread_default":  &ffi.Sym.GMainContextPopThreadDefault,
			"g_main_context_iteration":           &ffi.Sym.GMainContextIteration,
			"g_main_context_wakeup":              &ffi.Sym.GMainContextWakeup,
			"g_variant_type_new":                 &ffi.Sym.GVariantTypeNew,
			"g_variant_type_free":                &ffi.Sym.GVariantTypeFree,
			"g_variant_new_string":               &ffi.Sym.GVariantNewString,
			"g_variant_new_uint32":               &ffi.Sym.GVariantNewUint32,
			"g_variant_new_boolean":              &ffi.Sym.GVariantNewBoolean,
			"g_variant_new_object_path":          &ffi.Sym.GVariantNewObjectPath,
			"g_variant_new_variant":              &ffi.Sym.GVariantNewVariant,
			"g_variant_new_dict_entry":           &ffi.Sym.GVariantNewDictEntry,
			"g_variant_new_array":                &ffi.Sym.GVariantNewArray,
			"g_variant_new_tuple":                &ffi.Sym.GVariantNewTuple,
			"g_variant_take_ref":                 &ffi.Sym.GVariantTakeRef,
			"g_variant_unref":                    &ffi.Sym.GVariantUnref,
			"g_variant_n_children":               &ffi.Sym.GVariantNChildren,
			"g_variant_get_child_value":          &ffi.Sym.GVariantGetChildValue,
			"g_variant_lookup_value":             &ffi.Sym.GVariantLookupValue,
			"g_variant_get_string":               &ffi.Sym.GVariantGetString,
			"g_variant_get_uint32":               &ffi.Sym.GVariantGetUint32,
			"g_variant_get_handle":               &ffi.Sym.GVariantGetHandle,
			"g_variant_get_variant":              &ffi.Sym.GVariantGetVariant,
			"g_variant_get_type_string":          &ffi.Sym.GVariantGetTypeString,
		}) {
			return
		}

		if !linuxBindSymbols(gobj, map[string]*uintptr{
			"g_object_unref": &ffi.Sym.GObjectUnref,
			"g_object_set":   &ffi.Sym.GObjectSet,
		}) {
			return
		}

		if !linuxBindSymbols(gio, map[string]*uintptr{
			"g_bus_get_sync":                                &ffi.Sym.GBusGetSync,
			"g_dbus_connection_get_unique_name":             &ffi.Sym.GDbusConnectionGetUniqueName,
			"g_dbus_connection_call_sync":                   &ffi.Sym.GDbusConnectionCallSync,
			"g_dbus_connection_call_with_unix_fd_list_sync": &ffi.Sym.GDbusConnectionCallWithUnixFdListSync,
			"g_dbus_connection_signal_subscribe":            &ffi.Sym.GDbusConnectionSignalSubscribe,
			"g_dbus_connection_signal_unsubscribe":          &ffi.Sym.GDbusConnectionSignalUnsubscribe,
			"g_unix_fd_list_get":                            &ffi.Sym.GUnixFdListGet,
		}) {
			return
		}

		if !linuxBindSymbols(gst, map[string]*uintptr{
			"gst_init_check":           &ffi.Sym.GstInitCheck,
			"gst_element_factory_find": &ffi.Sym.GstElementFactoryFind,
			"gst_element_factory_make": &ffi.Sym.GstElementFactoryMake,
			"gst_pipeline_new":         &ffi.Sym.GstPipelineNew,
			"gst_bin_add":              &ffi.Sym.GstBinAdd,
			"gst_element_link":         &ffi.Sym.GstElementLink,
			"gst_element_set_state":    &ffi.Sym.GstElementSetState,
			"gst_element_get_bus":      &ffi.Sym.GstElementGetBus,
			"gst_bus_pop_filtered":     &ffi.Sym.GstBusPopFiltered,
			"gst_object_unref":         &ffi.Sym.GstObjectUnref,
			"gst_mini_object_unref":    &ffi.Sym.GstMiniObjectUnref,
			"gst_caps_from_string":     &ffi.Sym.GstCapsFromString,
			"gst_sample_get_caps":      &ffi.Sym.GstSampleGetCaps,
			"gst_sample_get_buffer":    &ffi.Sym.GstSampleGetBuffer,
			"gst_caps_get_structure":   &ffi.Sym.GstCapsGetStructure,
			"gst_structure_get_int":    &ffi.Sym.GstStructureGetInt,
			"gst_buffer_extract_dup":   &ffi.Sym.GstBufferExtractDup,
		}) {
			return
		}

		if !linuxBindSymbols(gstapp, map[string]*uintptr{
			"gst_app_sink_set_caps":        &ffi.Sym.GstAppSinkSetCaps,
			"gst_app_sink_try_pull_sample": &ffi.Sym.GstAppSinkTryPullSample,
			"gst_app_sink_is_eos":          &ffi.Sym.GstAppSinkIsEos,
		}) {
			return
		}

		if gstvid, err := linuxDlopenFirst("libgstvideo-1.0.so.0", "libgstvideo-1.0.so"); err == nil {
			linuxBindSymbols(gstvid, map[string]*uintptr{
				"gst_buffer_get_video_meta": &ffi.Sym.GstBufferGetVideoMeta,
			})
		}

		if ffi.GstInitCheck(0, 0, nil) == 0 {
			return
		}
		for _, factory := range []string{"pipewiresrc", "videoconvert", "appsink"} {
			if !linuxHasGSTFactory(factory) {
				return
			}
		}
		linuxLibs.hasVideoScale = linuxHasGSTFactory("videoscale")

		// Probe org.freedesktop.portal.ScreenCast on the session bus.
		var gerr uintptr
		bus := ffi.GBusGetSync(linuxBusSession, 0, &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
		if bus == 0 {
			return
		}
		defer ffi.GObjectUnref(bus)

		ver, ok := linuxQueryPortalUint32(bus, "version")
		if !ok || ver < 1 {
			return
		}
		linuxLibs.portalVersion = ver
		if modes, ok := linuxQueryPortalUint32(bus, "AvailableCursorModes"); ok {
			linuxLibs.cursorModes = modes
		}
		linuxLibs.signalCB = ffi.ScreenCapturePortalSignal(linuxOnPortalSignal)
		linuxLibs.loaded = true
	})
	return linuxLibs.loaded
}

func linuxHasGSTFactory(name string) bool {
	f := ffi.GstElementFactoryFind(linuxCStr(name))
	if f == 0 {
		return false
	}
	ffi.GstObjectUnref(f)
	return true
}

func linuxQueryPortalUint32(bus uintptr, prop string) (uint32, bool) {
	args := [2]uintptr{
		ffi.GVariantTakeRef(ffi.GVariantNewString(linuxCStr(linuxScreenCastIface))),
		ffi.GVariantTakeRef(ffi.GVariantNewString(linuxCStr(prop))),
	}
	defer func() {
		ffi.GVariantUnref(args[0])
		ffi.GVariantUnref(args[1])
	}()
	params := ffi.GVariantNewTuple(&args[0], 2)
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxDBusPropertiesIface),
		linuxCStr("Get"),
		params, 0, 0, linuxPortalProbeMs, 0, &gerr,
	)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
		return 0, false
	}
	if reply == 0 {
		return 0, false
	}
	defer ffi.GVariantUnref(reply)
	return linuxUnwrapUint32(reply)
}

func linuxUnwrapUint32(tuple uintptr) (uint32, bool) {
	if tuple == 0 || ffi.GVariantNChildren(tuple) < 1 {
		return 0, false
	}
	v := ffi.GVariantGetChildValue(tuple, 0)
	defer func() {
		if v != 0 {
			ffi.GVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(ffi.GVariantGetTypeString(v)) == "v" {
		inner := ffi.GVariantGetVariant(v)
		ffi.GVariantUnref(v)
		v = inner
	}
	if v == 0 || linuxGoStr(ffi.GVariantGetTypeString(v)) != "u" {
		return 0, false
	}
	return ffi.GVariantGetUint32(v), true
}

func linuxBuildDict(entries map[string]uintptr) uintptr {
	entryType := ffi.GVariantTypeNew(linuxCStr("{sv}"))
	defer ffi.GVariantTypeFree(entryType)
	if len(entries) == 0 {
		return ffi.GVariantNewArray(entryType, nil, 0)
	}
	children := make([]uintptr, 0, len(entries))
	for k, val := range entries {
		keyV := ffi.GVariantNewString(linuxCStr(k))
		boxed := ffi.GVariantNewVariant(val)
		entry := ffi.GVariantNewDictEntry(keyV, boxed)
		children = append(children, entry)
	}
	return ffi.GVariantNewArray(entryType, &children[0], uintptr(len(children)))
}

type linuxPortalResponse struct {
	code   uint32
	params uintptr // owned ref, caller must unref
}

type linuxPortalWaiter struct {
	onSignal func(path, iface, signal string, params uintptr)
}

var (
	linuxWaitersMu   sync.Mutex
	linuxWaitersNext uintptr
	linuxWaiters     = map[uintptr]*linuxPortalWaiter{}
)

func registerLinuxWaiter(fn func(path, iface, signal string, params uintptr)) uintptr {
	linuxWaitersMu.Lock()
	defer linuxWaitersMu.Unlock()
	linuxWaitersNext++
	id := linuxWaitersNext
	linuxWaiters[id] = &linuxPortalWaiter{onSignal: fn}
	return id
}

func unregisterLinuxWaiter(id uintptr) {
	linuxWaitersMu.Lock()
	delete(linuxWaiters, id)
	linuxWaitersMu.Unlock()
}

func linuxOnPortalSignal(_, _, path, iface, signal, params, data uintptr) {
	linuxWaitersMu.Lock()
	w := linuxWaiters[data]
	linuxWaitersMu.Unlock()
	if w != nil && w.onSignal != nil {
		w.onSignal(linuxGoStr(path), linuxGoStr(iface), linuxGoStr(signal), params)
	}
}

func linuxNextToken(prefix string) string {
	return fmt.Sprintf("nsgo_%s_%d", prefix, linuxTokenSeq.Add(1))
}

func linuxWaitPortalRequest(
	bus, mainCtx uintptr,
	sender, token string,
	call func(token string) (string, error),
	stopCh <-chan struct{},
) (uint32, uintptr, error) {
	expectedPath := portalRequestPath(sender, token)
	if expectedPath == "" {
		return 0, 0, errors.New("screencapture: invalid D-Bus sender name")
	}

	var (
		got      bool
		respCode uint32
		results  uintptr
		reqPath  = expectedPath
	)

	waiterID := registerLinuxWaiter(func(path, _, _ string, params uintptr) {
		if path != reqPath || got || params == 0 || ffi.GVariantNChildren(params) < 2 {
			return
		}
		codeV := ffi.GVariantGetChildValue(params, 0)
		respCode = ffi.GVariantGetUint32(codeV)
		ffi.GVariantUnref(codeV)
		results = ffi.GVariantGetChildValue(params, 1)
		got = true
	})
	defer unregisterLinuxWaiter(waiterID)

	sub := ffi.GDbusConnectionSignalSubscribe(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalRequestIface),
		linuxCStr("Response"),
		linuxCStr(expectedPath),
		nil, 0, linuxLibs.signalCB, waiterID, 0,
	)
	defer func() {
		if sub != 0 {
			ffi.GDbusConnectionSignalUnsubscribe(bus, sub)
		}
	}()

	actualPath, err := call(token)
	if err != nil {
		return 0, 0, err
	}
	if actualPath != "" && actualPath != expectedPath {
		if sub != 0 {
			ffi.GDbusConnectionSignalUnsubscribe(bus, sub)
		}
		reqPath = actualPath
		sub = ffi.GDbusConnectionSignalSubscribe(
			bus,
			linuxCStr(linuxPortalBusName),
			linuxCStr(linuxPortalRequestIface),
			linuxCStr("Response"),
			linuxCStr(actualPath),
			nil, 0, linuxLibs.signalCB, waiterID, 0,
		)
	}

	stopDone := make(chan struct{})
	wakeupDone := make(chan struct{})
	go func() {
		defer close(wakeupDone)
		select {
		case <-stopCh:
			ffi.GMainContextWakeup(mainCtx)
		case <-stopDone:
		}
	}()
	defer func() {
		close(stopDone)
		<-wakeupDone
	}()

	for !got {
		select {
		case <-stopCh:
			linuxClosePortalRequest(bus, reqPath)
			return 0, 0, nil
		default:
		}
		ffi.GMainContextIteration(mainCtx, 1)
	}

	return respCode, results, nil
}

func linuxClosePortalRequest(bus uintptr, path string) {
	if bus == 0 || path == "" {
		return
	}
	params := ffi.GVariantNewTuple(nil, 0)
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(path),
		linuxCStr(linuxPortalRequestIface),
		linuxCStr("Close"),
		params, 0, 0, 1000, 0, &gerr,
	)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
	}
	if reply != 0 {
		ffi.GVariantUnref(reply)
	}
}

func linuxClosePortalSession(bus uintptr, sessionPath string) {
	if bus == 0 || sessionPath == "" {
		return
	}
	params := ffi.GVariantNewTuple(nil, 0)
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(sessionPath),
		linuxCStr(linuxPortalSessionIface),
		linuxCStr("Close"),
		params, 0, 0, 1000, 0, &gerr,
	)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
	}
	if reply != 0 {
		ffi.GVariantUnref(reply)
	}
}

func linuxPortalCallStringReply(bus uintptr, method string, args ...uintptr) (string, error) {
	for i, arg := range args {
		args[i] = ffi.GVariantTakeRef(arg)
	}
	defer func() {
		for _, arg := range args {
			if arg != 0 {
				ffi.GVariantUnref(arg)
			}
		}
	}()
	var params uintptr
	if len(args) > 0 {
		params = ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	} else {
		params = ffi.GVariantNewTuple(nil, 0)
	}
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxScreenCastIface),
		linuxCStr(method),
		params, 0, 0, linuxPortalTimeoutMs, 0, &gerr,
	)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
		return "", fmt.Errorf("screencapture: ScreenCast.%s failed", method)
	}
	if reply == 0 {
		return "", fmt.Errorf("screencapture: ScreenCast.%s returned no reply", method)
	}
	defer ffi.GVariantUnref(reply)
	if ffi.GVariantNChildren(reply) < 1 {
		return "", nil
	}
	child := ffi.GVariantGetChildValue(reply, 0)
	defer ffi.GVariantUnref(child)
	return linuxGoStr(ffi.GVariantGetString(child, 0)), nil
}

func linuxLookupString(dict uintptr, key string) string {
	if dict == 0 {
		return ""
	}
	v := ffi.GVariantLookupValue(dict, linuxCStr(key), 0)
	if v == 0 {
		return ""
	}
	defer func() {
		if v != 0 {
			ffi.GVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(ffi.GVariantGetTypeString(v)) == "v" {
		inner := ffi.GVariantGetVariant(v)
		ffi.GVariantUnref(v)
		v = inner
	}
	if v == 0 {
		return ""
	}
	typ := linuxGoStr(ffi.GVariantGetTypeString(v))
	if typ != "s" && typ != "o" {
		return ""
	}
	return linuxGoStr(ffi.GVariantGetString(v, 0))
}

func linuxExtractFirstStreamNodeID(dict uintptr) (uint32, bool) {
	if dict == 0 {
		return 0, false
	}
	v := ffi.GVariantLookupValue(dict, linuxCStr("streams"), 0)
	if v == 0 {
		return 0, false
	}
	defer func() {
		if v != 0 {
			ffi.GVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(ffi.GVariantGetTypeString(v)) == "v" {
		inner := ffi.GVariantGetVariant(v)
		ffi.GVariantUnref(v)
		v = inner
	}
	if v == 0 || ffi.GVariantNChildren(v) < 1 {
		return 0, false
	}
	entry := ffi.GVariantGetChildValue(v, 0)
	defer ffi.GVariantUnref(entry)
	if ffi.GVariantNChildren(entry) < 1 {
		return 0, false
	}
	nodeV := ffi.GVariantGetChildValue(entry, 0)
	defer ffi.GVariantUnref(nodeV)
	return ffi.GVariantGetUint32(nodeV), true
}

func linuxOpenPipeWireFD(bus uintptr, sessionPath string) (int32, error) {
	args := [2]uintptr{
		ffi.GVariantTakeRef(ffi.GVariantNewObjectPath(linuxCStr(sessionPath))),
		ffi.GVariantTakeRef(linuxBuildDict(nil)),
	}
	defer func() {
		ffi.GVariantUnref(args[0])
		ffi.GVariantUnref(args[1])
	}()
	params := ffi.GVariantNewTuple(&args[0], 2)
	var outFDList, gerr uintptr
	reply := ffi.GDbusConnectionCallWithUnixFdListSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxScreenCastIface),
		linuxCStr("OpenPipeWireRemote"),
		params, 0, 0, linuxPortalTimeoutMs,
		0, &outFDList, 0, &gerr,
	)
	if gerr != 0 {
		ffi.GErrorFree(gerr)
		return -1, errors.New("screencapture: OpenPipeWireRemote failed")
	}
	if reply == 0 || outFDList == 0 {
		if reply != 0 {
			ffi.GVariantUnref(reply)
		}
		if outFDList != 0 {
			ffi.GObjectUnref(outFDList)
		}
		return -1, errors.New("screencapture: OpenPipeWireRemote returned no file descriptor")
	}
	defer ffi.GVariantUnref(reply)
	defer ffi.GObjectUnref(outFDList)

	if ffi.GVariantNChildren(reply) < 1 {
		return -1, errors.New("screencapture: OpenPipeWireRemote reply empty")
	}
	handleV := ffi.GVariantGetChildValue(reply, 0)
	idx := ffi.GVariantGetHandle(handleV)
	ffi.GVariantUnref(handleV)

	var fdErr uintptr
	fd := ffi.GUnixFdListGet(outFDList, idx, &fdErr)
	if fdErr != 0 {
		ffi.GErrorFree(fdErr)
		return -1, errors.New("screencapture: failed to extract PipeWire file descriptor")
	}
	if fd < 0 {
		return -1, errors.New("screencapture: invalid PipeWire file descriptor")
	}
	return fd, nil
}

func linuxPortalSourceTypes(kind SourceKind) uint32 {
	switch kind {
	case SourceDisplay:
		return linuxSourceMonitor
	case SourceWindow:
		return linuxSourceWindow
	default:
		return linuxSourceMonitor | linuxSourceWindow
	}
}

func linuxPortalCursorMode(cursor bool, available uint32) (uint32, bool) {
	want := linuxCursorHidden
	if cursor {
		want = linuxCursorEmbedded
	}
	if available == 0 {
		return want, true
	}
	if available&want != 0 {
		return want, true
	}
	return 0, false
}

func platformSupported() bool {
	return loadLinuxCapture()
}

func platformDisplays(done func([]Display, error)) {
	done(nil, ErrUnsupported)
}

func platformWindows(done func([]Window, error)) {
	done(nil, ErrUnsupported)
}

func platformFrames(_ Options, _ func(Frame), done func(error)) (stop func()) {
	done(ErrUnsupported)
	return func() {}
}

func platformRecord(_ string, _ Options, done func(Recording, error)) (stop func()) {
	done(Recording{}, ErrUnsupported)
	return func() {}
}

func platformPickFrames(cx *core.Scope, o PickOptions, frame func(Frame), done func(error)) (stop func()) {
	if !loadLinuxCapture() {
		done(ErrUnsupported)
		return func() {}
	}
	var parentWindow string
	if cx != nil {
		parentWindow = core.Untracked(cx, func() string {
			return cx.Env().PortalParent()
		})
	}

	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop = func() {
		stopOnce.Do(func() { close(stopCh) })
	}

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		mainCtx := ffi.GMainContextNew()
		if mainCtx == 0 {
			done(errors.New("screencapture: failed to create GLib main context"))
			return
		}
		ffi.GMainContextPushThreadDefault(mainCtx)
		defer func() {
			ffi.GMainContextPopThreadDefault(mainCtx)
			ffi.GMainContextUnref(mainCtx)
		}()

		var gerr uintptr
		bus := ffi.GBusGetSync(linuxBusSession, 0, &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
		if bus == 0 {
			done(ErrUnsupported)
			return
		}
		defer ffi.GObjectUnref(bus)

		sender := linuxGoStr(ffi.GDbusConnectionGetUniqueName(bus))
		if sender == "" {
			done(errors.New("screencapture: missing D-Bus unique name"))
			return
		}

		// 1. CreateSession
		sessToken := linuxNextToken("sess")
		createToken := linuxNextToken("create")
		code, results, err := linuxWaitPortalRequest(bus, mainCtx, sender, createToken, func(tok string) (string, error) {
			opts := linuxBuildDict(map[string]uintptr{
				"handle_token":         ffi.GVariantNewString(linuxCStr(tok)),
				"session_handle_token": ffi.GVariantNewString(linuxCStr(sessToken)),
			})
			return linuxPortalCallStringReply(bus, "CreateSession", opts)
		}, stopCh)
		if err != nil {
			done(err)
			return
		}
		select {
		case <-stopCh:
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(nil)
			return
		default:
		}
		if code == linuxPortalCancelled {
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(ErrCancelled)
			return
		}
		if code != linuxPortalResponseOK {
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(fmt.Errorf("%w: CreateSession failed with response %d", ErrDenied, code))
			return
		}
		sessionPath := linuxLookupString(results, "session_handle")
		if results != 0 {
			ffi.GVariantUnref(results)
		}
		if sessionPath == "" {
			sessionPath = portalSessionPath(sender, sessToken)
		}
		defer linuxClosePortalSession(bus, sessionPath)

		// Watch Session::Closed so compositor-initiated stops report ErrInterrupted.
		sessionClosedCh := make(chan struct{})
		var sessCloseOnce sync.Once
		sessWaiterID := registerLinuxWaiter(func(path, _, _ string, _ uintptr) {
			if path == sessionPath {
				sessCloseOnce.Do(func() { close(sessionClosedCh) })
			}
		})
		defer unregisterLinuxWaiter(sessWaiterID)
		sessSub := ffi.GDbusConnectionSignalSubscribe(
			bus,
			linuxCStr(linuxPortalBusName),
			linuxCStr(linuxPortalSessionIface),
			linuxCStr("Closed"),
			linuxCStr(sessionPath),
			nil, 0, linuxLibs.signalCB, sessWaiterID, 0,
		)
		defer func() {
			if sessSub != 0 {
				ffi.GDbusConnectionSignalUnsubscribe(bus, sessSub)
			}
		}()

		// 2. SelectSources
		selectToken := linuxNextToken("select")
		code, results, err = linuxWaitPortalRequest(bus, mainCtx, sender, selectToken, func(tok string) (string, error) {
			dict := map[string]uintptr{
				"handle_token": ffi.GVariantNewString(linuxCStr(tok)),
				"types":        ffi.GVariantNewUint32(linuxPortalSourceTypes(o.Sources)),
				"multiple":     ffi.GVariantNewBoolean(0),
			}
			if linuxLibs.portalVersion >= 2 {
				if mode, ok := linuxPortalCursorMode(o.Cursor, linuxLibs.cursorModes); ok {
					dict["cursor_mode"] = ffi.GVariantNewUint32(mode)
				}
			}
			return linuxPortalCallStringReply(bus, "SelectSources",
				ffi.GVariantNewObjectPath(linuxCStr(sessionPath)),
				linuxBuildDict(dict),
			)
		}, stopCh)
		if results != 0 {
			ffi.GVariantUnref(results)
		}
		if err != nil {
			done(err)
			return
		}
		select {
		case <-stopCh:
			done(nil)
			return
		default:
		}
		if code == linuxPortalCancelled {
			done(ErrCancelled)
			return
		}
		if code != linuxPortalResponseOK {
			done(fmt.Errorf("%w: SelectSources failed with response %d", ErrDenied, code))
			return
		}

		// 3. Start (interactive picker)
		startToken := linuxNextToken("start")
		code, results, err = linuxWaitPortalRequest(bus, mainCtx, sender, startToken, func(tok string) (string, error) {
			opts := linuxBuildDict(map[string]uintptr{
				"handle_token": ffi.GVariantNewString(linuxCStr(tok)),
			})
			return linuxPortalCallStringReply(bus, "Start",
				ffi.GVariantNewObjectPath(linuxCStr(sessionPath)),
				ffi.GVariantNewString(linuxCStr(parentWindow)),
				opts,
			)
		}, stopCh)
		if err != nil {
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(err)
			return
		}
		select {
		case <-stopCh:
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(nil)
			return
		default:
		}
		if code == linuxPortalCancelled {
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(ErrCancelled)
			return
		}
		if code != linuxPortalResponseOK {
			if results != 0 {
				ffi.GVariantUnref(results)
			}
			done(fmt.Errorf("%w: Start failed with response %d", ErrDenied, code))
			return
		}
		nodeID, ok := linuxExtractFirstStreamNodeID(results)
		if results != 0 {
			ffi.GVariantUnref(results)
		}
		if !ok {
			done(ErrCancelled)
			return
		}

		// 4. OpenPipeWireRemote
		pwFD, err := linuxOpenPipeWireFD(bus, sessionPath)
		if err != nil {
			done(err)
			return
		}

		// 5. Run GStreamer PipeWire pipeline and extract BGRA frames.
		runErr := runLinuxPipeWireStream(pwFD, nodeID, o, mainCtx, frame, stopCh, sessionClosedCh)
		_ = syscall.Close(int(pwFD))
		done(runErr)
	}()

	return stop
}

func runLinuxPipeWireStream(
	pwFD int32,
	nodeID uint32,
	o PickOptions,
	mainCtx uintptr,
	onFrame func(Frame),
	stopCh <-chan struct{},
	sessionClosedCh <-chan struct{},
) error {
	pipeline := ffi.GstPipelineNew(linuxCStr("nsgo-screencapture"))
	if pipeline == 0 {
		return errors.New("screencapture: failed to create GStreamer pipeline")
	}
	defer func() {
		ffi.GstElementSetState(pipeline, gstStateNull)
		ffi.GstObjectUnref(pipeline)
	}()

	src := ffi.GstElementFactoryMake(linuxCStr("pipewiresrc"), linuxCStr("src"))
	conv := ffi.GstElementFactoryMake(linuxCStr("videoconvert"), linuxCStr("conv"))
	sink := ffi.GstElementFactoryMake(linuxCStr("appsink"), linuxCStr("sink"))
	if src == 0 || conv == 0 || sink == 0 {
		if src != 0 {
			ffi.GstObjectUnref(src)
		}
		if conv != 0 {
			ffi.GstObjectUnref(conv)
		}
		if sink != 0 {
			ffi.GstObjectUnref(sink)
		}
		return errors.New("screencapture: missing required GStreamer elements")
	}

	ffi.GObjectSetInt(src, linuxCStr("fd"), pwFD, 0)
	ffi.GObjectSetString(src, linuxCStr("path"), linuxCStr(strconv.FormatUint(uint64(nodeID), 10)), 0)
	ffi.GObjectSetInt(src, linuxCStr("do-timestamp"), 1, 0)

	ffi.GObjectSetInt(sink, linuxCStr("emit-signals"), 0, 0)
	ffi.GObjectSetInt(sink, linuxCStr("drop"), 1, 0)
	ffi.GObjectSetInt(sink, linuxCStr("max-buffers"), 2, 0)
	ffi.GObjectSetInt(sink, linuxCStr("sync"), 0, 0)

	var scaleElem uintptr
	useGSTScale := o.Width > 0 && o.Height > 0 && linuxLibs.hasVideoScale
	if useGSTScale {
		scaleElem = ffi.GstElementFactoryMake(linuxCStr("videoscale"), linuxCStr("scale"))
		if scaleElem == 0 {
			useGSTScale = false
		}
	}

	capsStr := "video/x-raw,format=BGRA"
	if useGSTScale {
		capsStr = fmt.Sprintf("video/x-raw,format=BGRA,width=%d,height=%d", o.Width, o.Height)
	}
	caps := ffi.GstCapsFromString(linuxCStr(capsStr))
	if caps != 0 {
		ffi.GstAppSinkSetCaps(sink, caps)
		ffi.GstMiniObjectUnref(caps)
	}

	ffi.GstBinAdd(pipeline, src)
	ffi.GstBinAdd(pipeline, conv)
	if useGSTScale {
		ffi.GstBinAdd(pipeline, scaleElem)
	}
	ffi.GstBinAdd(pipeline, sink)

	linked := ffi.GstElementLink(src, conv) != 0
	if linked {
		if useGSTScale {
			linked = ffi.GstElementLink(conv, scaleElem) != 0 && ffi.GstElementLink(scaleElem, sink) != 0
		} else {
			linked = ffi.GstElementLink(conv, sink) != 0
		}
	}
	if !linked {
		return errors.New("screencapture: failed to link PipeWire GStreamer pipeline")
	}

	bus := ffi.GstElementGetBus(pipeline)
	if bus != 0 {
		defer ffi.GstObjectUnref(bus)
	}

	const gstStateChangeFailure = int32(0)
	if ffi.GstElementSetState(pipeline, gstStatePlaying) == gstStateChangeFailure {
		return errors.New("screencapture: failed to start PipeWire stream")
	}

	fps := o.FPS
	if fps <= 0 {
		fps = defaultFPS
	}
	minStep := time.Second / time.Duration(fps)

	var (
		startTime    time.Time
		lastEmitTime time.Time
	)

	const pullTimeoutNs = uint64(50 * time.Millisecond)

	for {
		// Pump any pending portal Session::Closed D-Bus signals non-blockingly.
		for ffi.GMainContextIteration(mainCtx, 0) != 0 {
		}
		select {
		case <-stopCh:
			return nil
		case <-sessionClosedCh:
			return ErrInterrupted
		default:
		}

		if bus != 0 {
			if msg := ffi.GstBusPopFiltered(bus, gstMsgEOS|gstMsgError); msg != 0 {
				ffi.GstMiniObjectUnref(msg)
				return ErrInterrupted
			}
		}

		sample := ffi.GstAppSinkTryPullSample(sink, pullTimeoutNs)
		if sample == 0 {
			if ffi.GstAppSinkIsEos(sink) != 0 {
				return ErrInterrupted
			}
			continue
		}

		now := time.Now()
		if !lastEmitTime.IsZero() && now.Sub(lastEmitTime) < minStep {
			ffi.GstMiniObjectUnref(sample)
			continue
		}

		f, ok := extractLinuxSampleFrame(sample, o, useGSTScale, &startTime, now)
		ffi.GstMiniObjectUnref(sample)
		if !ok {
			continue
		}
		lastEmitTime = now
		onFrame(f)
	}
}

func extractLinuxSampleFrame(sample uintptr, o PickOptions, gstScaled bool, startTime *time.Time, now time.Time) (Frame, bool) {
	caps := ffi.GstSampleGetCaps(sample)
	buf := ffi.GstSampleGetBuffer(sample)
	if caps == 0 || buf == 0 {
		return Frame{}, false
	}
	st := ffi.GstCapsGetStructure(caps, 0)
	if st == 0 {
		return Frame{}, false
	}
	var w, h int32
	if ffi.GstStructureGetInt(st, linuxCStr("width"), &w) == 0 ||
		ffi.GstStructureGetInt(st, linuxCStr("height"), &h) == 0 ||
		w <= 0 || h <= 0 {
		return Frame{}, false
	}

	offset := uintptr(0)
	stride := uintptr(w) * 4
	if ffi.Sym.GstBufferGetVideoMeta != 0 {
		if meta := ffi.GstBufferGetVideoMeta(buf); meta != 0 {
			plane := (*linuxVideoPlane)(linuxCPtr(meta))
			if int64(plane.stride[0]) >= int64(w)*4 {
				offset = plane.offset[0]
				stride = uintptr(plane.stride[0])
			}
		}
	}
	size := stride*uintptr(h-1) + uintptr(w)*4
	var ptr, copied uintptr
	ffi.GstBufferExtractDup(buf, offset, size, &ptr, &copied)
	if ptr == 0 {
		return Frame{}, false
	}
	defer ffi.GFree(ptr)
	if copied < size {
		return Frame{}, false
	}

	raw := unsafe.Slice((*byte)(linuxCPtr(ptr)), int(copied))
	dstW, dstH := 0, 0
	if !gstScaled && o.Width > 0 && o.Height > 0 {
		dstW, dstH = o.Width, o.Height
	}
	pixels, outStride, fw, fh := copyAndScaleBGRA(raw, int(stride), int(w), int(h), image.Rectangle{}, dstW, dstH)
	if len(pixels) == 0 {
		return Frame{}, false
	}

	var ts time.Duration
	if startTime.IsZero() {
		*startTime = now
	} else {
		ts = now.Sub(*startTime)
	}
	return Frame{
		Pixels:    pixels,
		Stride:    outStride,
		Width:     fw,
		Height:    fh,
		Timestamp: ts,
	}, true
}
