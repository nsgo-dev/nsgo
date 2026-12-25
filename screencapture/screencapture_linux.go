//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"strconv"
	"structs"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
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

type linuxVideoCropMeta struct {
	_         structs.HostLayout
	metaFlags uint32
	metaInfo  uintptr
	x, y      uint32
	width     uint32
	height    uint32
}

type linuxVideoPlane struct {
	_                                        structs.HostLayout
	metaFlags                                uint32
	metaInfo, buffer                         uintptr
	flags, format, id, width, height, planes uint32
	offset                                   [4]uintptr
	stride                                   [4]int32
}

var linuxTokenSeq atomic.Uint64

var linuxLibs struct {
	once            sync.Once
	loaded          bool
	sourceTypes     uint32
	hasVideoRate    bool
	cropMetaAPIType uintptr
	portalVersion   uint32
	cursorModes     uint32
	hasVideoScale   bool

	// GLib
	gFree                   func(uintptr)
	gErrorFree              func(uintptr)
	gMainContextNew         func() uintptr
	gMainContextUnref       func(uintptr)
	gMainContextPushDefault func(uintptr)
	gMainContextPopDefault  func(uintptr)
	gMainContextIteration   func(uintptr, int32) int32
	gMainContextWakeup      func(uintptr)
	gVariantTypeNew         func(*byte) uintptr
	gVariantTypeFree        func(uintptr)
	gVariantNewString       func(*byte) uintptr
	gVariantNewUint32       func(uint32) uintptr
	gVariantNewBoolean      func(int32) uintptr
	gVariantNewObjectPath   func(*byte) uintptr
	gVariantNewVariant      func(uintptr) uintptr
	gVariantNewDictEntry    func(uintptr, uintptr) uintptr
	gVariantNewArray        func(uintptr, *uintptr, uintptr) uintptr
	gVariantNewTuple        func(*uintptr, uintptr) uintptr
	gVariantTakeRef         func(uintptr) uintptr
	gVariantUnref           func(uintptr)
	gVariantNChildren       func(uintptr) uintptr
	gVariantGetChildValue   func(uintptr, uintptr) uintptr
	gVariantLookupValue     func(uintptr, *byte, uintptr) uintptr
	gVariantGetString       func(uintptr, *uintptr) uintptr
	gVariantGetUint32       func(uintptr) uint32
	gVariantGetHandle       func(uintptr) int32
	gVariantGetVariant      func(uintptr) uintptr
	gVariantGetTypeString   func(uintptr) uintptr

	// GObject
	gObjectUnref  func(uintptr)
	gObjectSetInt func(uintptr, *byte, int32, uintptr)
	gObjectSetU32 func(uintptr, *byte, uint32, uintptr)
	gObjectSetStr func(uintptr, *byte, *byte, uintptr)

	// GIO / GDBus
	gBusGetSync             func(int32, uintptr, *uintptr) uintptr
	gDBusGetUniqueName      func(uintptr) uintptr
	gDBusCallSync           func(uintptr, *byte, *byte, *byte, *byte, uintptr, uintptr, uint32, int32, uintptr, *uintptr) uintptr
	gDBusCallWithFDListSync func(uintptr, *byte, *byte, *byte, *byte, uintptr, uintptr, uint32, int32, uintptr, *uintptr, uintptr, *uintptr) uintptr
	gDBusSignalSubscribe    func(uintptr, *byte, *byte, *byte, *byte, *byte, uint32, uintptr, uintptr, uintptr) uint32
	gDBusSignalUnsubscribe  func(uintptr, uint32)
	gUnixFDListGet          func(uintptr, int32, *uintptr) int32

	// GStreamer
	gstInitCheck               func(uintptr, uintptr, uintptr) int32
	gstFactoryFind             func(*byte) uintptr
	gstFactoryMake             func(*byte, *byte) uintptr
	gstPipelineNew             func(*byte) uintptr
	gstBinAdd                  func(uintptr, uintptr) int32
	gstElementLink             func(uintptr, uintptr) int32
	gstElementSetState         func(uintptr, int32) int32
	gstElementGetBus           func(uintptr) uintptr
	gstBusPopFiltered          func(uintptr, uint32) uintptr
	gstObjectUnref             func(uintptr)
	gstMiniObjectUnref         func(uintptr)
	gstCapsFromString          func(*byte) uintptr
	gstSampleGetCaps           func(uintptr) uintptr
	gstSampleGetBuffer         func(uintptr) uintptr
	gstCapsGetStructure        func(uintptr, uint32) uintptr
	gstStructureGetInt         func(uintptr, *byte, *int32) int32
	gstBufferGetMeta           func(uintptr, uintptr) uintptr
	gstVideoCropMetaAPIGetType func() uintptr
	gstBufferExtractDup        func(uintptr, uintptr, uintptr, *uintptr, *uintptr)
	gstAppSinkSetCaps          func(uintptr, uintptr)
	gstAppSinkPullSample       func(uintptr, uint64) uintptr
	gstAppSinkIsEOS            func(uintptr) int32
	gstBufferGetVideoMet       func(uintptr) uintptr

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

func linuxBindSymbols(lib uintptr, syms map[string]any) bool {
	for name, fn := range syms {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return false
		}
		purego.RegisterFunc(fn, sym)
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

		if !linuxBindSymbols(glib, map[string]any{
			"g_free":                             &linuxLibs.gFree,
			"g_error_free":                       &linuxLibs.gErrorFree,
			"g_main_context_new":                 &linuxLibs.gMainContextNew,
			"g_main_context_unref":               &linuxLibs.gMainContextUnref,
			"g_main_context_push_thread_default": &linuxLibs.gMainContextPushDefault,
			"g_main_context_pop_thread_default":  &linuxLibs.gMainContextPopDefault,
			"g_main_context_iteration":           &linuxLibs.gMainContextIteration,
			"g_main_context_wakeup":              &linuxLibs.gMainContextWakeup,
			"g_variant_type_new":                 &linuxLibs.gVariantTypeNew,
			"g_variant_type_free":                &linuxLibs.gVariantTypeFree,
			"g_variant_new_string":               &linuxLibs.gVariantNewString,
			"g_variant_new_uint32":               &linuxLibs.gVariantNewUint32,
			"g_variant_new_boolean":              &linuxLibs.gVariantNewBoolean,
			"g_variant_new_object_path":          &linuxLibs.gVariantNewObjectPath,
			"g_variant_new_variant":              &linuxLibs.gVariantNewVariant,
			"g_variant_new_dict_entry":           &linuxLibs.gVariantNewDictEntry,
			"g_variant_new_array":                &linuxLibs.gVariantNewArray,
			"g_variant_new_tuple":                &linuxLibs.gVariantNewTuple,
			"g_variant_take_ref":                 &linuxLibs.gVariantTakeRef,
			"g_variant_unref":                    &linuxLibs.gVariantUnref,
			"g_variant_n_children":               &linuxLibs.gVariantNChildren,
			"g_variant_get_child_value":          &linuxLibs.gVariantGetChildValue,
			"g_variant_lookup_value":             &linuxLibs.gVariantLookupValue,
			"g_variant_get_string":               &linuxLibs.gVariantGetString,
			"g_variant_get_uint32":               &linuxLibs.gVariantGetUint32,
			"g_variant_get_handle":               &linuxLibs.gVariantGetHandle,
			"g_variant_get_variant":              &linuxLibs.gVariantGetVariant,
			"g_variant_get_type_string":          &linuxLibs.gVariantGetTypeString,
		}) {
			return
		}

		if !linuxBindSymbols(gobj, map[string]any{
			"g_object_unref": &linuxLibs.gObjectUnref,
			"g_object_set":   &linuxLibs.gObjectSetInt,
		}) {
			return
		}
		purego.RegisterLibFunc(&linuxLibs.gObjectSetU32, gobj, "g_object_set")
		purego.RegisterLibFunc(&linuxLibs.gObjectSetStr, gobj, "g_object_set")

		if !linuxBindSymbols(gio, map[string]any{
			"g_bus_get_sync":                                &linuxLibs.gBusGetSync,
			"g_dbus_connection_get_unique_name":             &linuxLibs.gDBusGetUniqueName,
			"g_dbus_connection_call_sync":                   &linuxLibs.gDBusCallSync,
			"g_dbus_connection_call_with_unix_fd_list_sync": &linuxLibs.gDBusCallWithFDListSync,
			"g_dbus_connection_signal_subscribe":            &linuxLibs.gDBusSignalSubscribe,
			"g_dbus_connection_signal_unsubscribe":          &linuxLibs.gDBusSignalUnsubscribe,
			"g_unix_fd_list_get":                            &linuxLibs.gUnixFDListGet,
		}) {
			return
		}

		if !linuxBindSymbols(gst, map[string]any{
			"gst_init_check":           &linuxLibs.gstInitCheck,
			"gst_element_factory_find": &linuxLibs.gstFactoryFind,
			"gst_element_factory_make": &linuxLibs.gstFactoryMake,
			"gst_pipeline_new":         &linuxLibs.gstPipelineNew,
			"gst_bin_add":              &linuxLibs.gstBinAdd,
			"gst_element_link":         &linuxLibs.gstElementLink,
			"gst_element_set_state":    &linuxLibs.gstElementSetState,
			"gst_element_get_bus":      &linuxLibs.gstElementGetBus,
			"gst_bus_pop_filtered":     &linuxLibs.gstBusPopFiltered,
			"gst_object_unref":         &linuxLibs.gstObjectUnref,
			"gst_mini_object_unref":    &linuxLibs.gstMiniObjectUnref,
			"gst_caps_from_string":     &linuxLibs.gstCapsFromString,
			"gst_sample_get_caps":      &linuxLibs.gstSampleGetCaps,
			"gst_sample_get_buffer":    &linuxLibs.gstSampleGetBuffer,
			"gst_caps_get_structure":   &linuxLibs.gstCapsGetStructure,
			"gst_structure_get_int":    &linuxLibs.gstStructureGetInt,
			"gst_buffer_get_meta":      &linuxLibs.gstBufferGetMeta,
			"gst_buffer_extract_dup":   &linuxLibs.gstBufferExtractDup,
		}) {
			return
		}

		if !linuxBindSymbols(gstapp, map[string]any{
			"gst_app_sink_set_caps":        &linuxLibs.gstAppSinkSetCaps,
			"gst_app_sink_try_pull_sample": &linuxLibs.gstAppSinkPullSample,
			"gst_app_sink_is_eos":          &linuxLibs.gstAppSinkIsEOS,
		}) {
			return
		}

		if gstvid, err := linuxDlopenFirst("libgstvideo-1.0.so.0", "libgstvideo-1.0.so"); err == nil {
			if sym, err := purego.Dlsym(gstvid, "gst_video_crop_meta_api_get_type"); err == nil {
				purego.RegisterFunc(&linuxLibs.gstVideoCropMetaAPIGetType, sym)
			}
			if sym, err := purego.Dlsym(gstvid, "gst_buffer_get_video_meta"); err == nil {
				purego.RegisterFunc(&linuxLibs.gstBufferGetVideoMet, sym)
			}
		}

		if linuxLibs.gstInitCheck(0, 0, 0) == 0 {
			return
		}
		for _, factory := range []string{"pipewiresrc", "videoconvert", "appsink"} {
			if !linuxHasGSTFactory(factory) {
				return
			}
		}
		if linuxLibs.gstVideoCropMetaAPIGetType != nil {
			linuxLibs.cropMetaAPIType = linuxLibs.gstVideoCropMetaAPIGetType()
		}
		linuxLibs.hasVideoRate = linuxHasGSTFactory("videorate")
		linuxLibs.hasVideoScale = linuxHasGSTFactory("videoscale")

		// Probe org.freedesktop.portal.ScreenCast on the session bus.
		var gerr uintptr
		bus := linuxLibs.gBusGetSync(linuxBusSession, 0, &gerr)
		if gerr != 0 {
			linuxLibs.gErrorFree(gerr)
		}
		if bus == 0 {
			return
		}
		defer linuxLibs.gObjectUnref(bus)

		ver, ok := linuxQueryPortalUint32(bus, "version")
		if !ok || ver < 1 {
			return
		}
		linuxLibs.sourceTypes, _ = linuxQueryPortalUint32(bus, "AvailableSourceTypes")
		linuxLibs.portalVersion = ver
		if modes, ok := linuxQueryPortalUint32(bus, "AvailableCursorModes"); ok {
			linuxLibs.cursorModes = modes
		}
		linuxLibs.signalCB = purego.NewCallback(linuxOnPortalSignal)
		linuxLibs.loaded = true
	})
	return linuxLibs.loaded
}

func linuxHasGSTFactory(name string) bool {
	f := linuxLibs.gstFactoryFind(linuxCStr(name))
	if f == 0 {
		return false
	}
	linuxLibs.gstObjectUnref(f)
	return true
}

func linuxQueryPortalUint32(bus uintptr, prop string) (uint32, bool) {
	args := [2]uintptr{
		linuxLibs.gVariantTakeRef(linuxLibs.gVariantNewString(linuxCStr(linuxScreenCastIface))),
		linuxLibs.gVariantTakeRef(linuxLibs.gVariantNewString(linuxCStr(prop))),
	}
	defer func() {
		linuxLibs.gVariantUnref(args[0])
		linuxLibs.gVariantUnref(args[1])
	}()
	params := linuxLibs.gVariantNewTuple(&args[0], 2)
	var gerr uintptr
	reply := linuxLibs.gDBusCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxDBusPropertiesIface),
		linuxCStr("Get"),
		params, 0, 0, linuxPortalProbeMs, 0, &gerr,
	)
	if gerr != 0 {
		linuxLibs.gErrorFree(gerr)
		return 0, false
	}
	if reply == 0 {
		return 0, false
	}
	defer linuxLibs.gVariantUnref(reply)
	return linuxUnwrapUint32(reply)
}

func linuxUnwrapUint32(tuple uintptr) (uint32, bool) {
	if tuple == 0 || linuxLibs.gVariantNChildren(tuple) < 1 {
		return 0, false
	}
	v := linuxLibs.gVariantGetChildValue(tuple, 0)
	defer func() {
		if v != 0 {
			linuxLibs.gVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(linuxLibs.gVariantGetTypeString(v)) == "v" {
		inner := linuxLibs.gVariantGetVariant(v)
		linuxLibs.gVariantUnref(v)
		v = inner
	}
	if v == 0 || linuxGoStr(linuxLibs.gVariantGetTypeString(v)) != "u" {
		return 0, false
	}
	return linuxLibs.gVariantGetUint32(v), true
}

func linuxBuildDict(entries map[string]uintptr) uintptr {
	entryType := linuxLibs.gVariantTypeNew(linuxCStr("{sv}"))
	defer linuxLibs.gVariantTypeFree(entryType)
	if len(entries) == 0 {
		return linuxLibs.gVariantNewArray(entryType, nil, 0)
	}
	children := make([]uintptr, 0, len(entries))
	for k, val := range entries {
		keyV := linuxLibs.gVariantNewString(linuxCStr(k))
		boxed := linuxLibs.gVariantNewVariant(val)
		entry := linuxLibs.gVariantNewDictEntry(keyV, boxed)
		children = append(children, entry)
	}
	return linuxLibs.gVariantNewArray(entryType, &children[0], uintptr(len(children)))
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
		if path != reqPath || got || params == 0 || linuxLibs.gVariantNChildren(params) < 2 {
			return
		}
		codeV := linuxLibs.gVariantGetChildValue(params, 0)
		respCode = linuxLibs.gVariantGetUint32(codeV)
		linuxLibs.gVariantUnref(codeV)
		results = linuxLibs.gVariantGetChildValue(params, 1)
		got = true
	})
	defer unregisterLinuxWaiter(waiterID)

	sub := linuxLibs.gDBusSignalSubscribe(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalRequestIface),
		linuxCStr("Response"),
		linuxCStr(expectedPath),
		nil, 0, linuxLibs.signalCB, waiterID, 0,
	)
	defer func() {
		if sub != 0 {
			linuxLibs.gDBusSignalUnsubscribe(bus, sub)
		}
	}()

	actualPath, err := call(token)
	if err != nil {
		return 0, 0, err
	}
	if actualPath != "" && actualPath != expectedPath {
		if sub != 0 {
			linuxLibs.gDBusSignalUnsubscribe(bus, sub)
		}
		reqPath = actualPath
		sub = linuxLibs.gDBusSignalSubscribe(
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
			linuxLibs.gMainContextWakeup(mainCtx)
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
		linuxLibs.gMainContextIteration(mainCtx, 1)
	}

	return respCode, results, nil
}

func linuxClosePortalRequest(bus uintptr, path string) {
	if bus == 0 || path == "" {
		return
	}
	params := linuxLibs.gVariantNewTuple(nil, 0)
	var gerr uintptr
	reply := linuxLibs.gDBusCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(path),
		linuxCStr(linuxPortalRequestIface),
		linuxCStr("Close"),
		params, 0, 0, 1000, 0, &gerr,
	)
	if gerr != 0 {
		linuxLibs.gErrorFree(gerr)
	}
	if reply != 0 {
		linuxLibs.gVariantUnref(reply)
	}
}

func linuxClosePortalSession(bus uintptr, sessionPath string) {
	if bus == 0 || sessionPath == "" {
		return
	}
	params := linuxLibs.gVariantNewTuple(nil, 0)
	var gerr uintptr
	reply := linuxLibs.gDBusCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(sessionPath),
		linuxCStr(linuxPortalSessionIface),
		linuxCStr("Close"),
		params, 0, 0, 1000, 0, &gerr,
	)
	if gerr != 0 {
		linuxLibs.gErrorFree(gerr)
	}
	if reply != 0 {
		linuxLibs.gVariantUnref(reply)
	}
}

func linuxPortalCallStringReply(bus uintptr, method string, args ...uintptr) (string, error) {
	for i, arg := range args {
		args[i] = linuxLibs.gVariantTakeRef(arg)
	}
	defer func() {
		for _, arg := range args {
			if arg != 0 {
				linuxLibs.gVariantUnref(arg)
			}
		}
	}()
	var params uintptr
	if len(args) > 0 {
		params = linuxLibs.gVariantNewTuple(&args[0], uintptr(len(args)))
	} else {
		params = linuxLibs.gVariantNewTuple(nil, 0)
	}
	var gerr uintptr
	reply := linuxLibs.gDBusCallSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxScreenCastIface),
		linuxCStr(method),
		params, 0, 0, linuxPortalTimeoutMs, 0, &gerr,
	)
	if gerr != 0 {
		linuxLibs.gErrorFree(gerr)
		return "", fmt.Errorf("screencapture: ScreenCast.%s failed", method)
	}
	if reply == 0 {
		return "", fmt.Errorf("screencapture: ScreenCast.%s returned no reply", method)
	}
	defer linuxLibs.gVariantUnref(reply)
	if linuxLibs.gVariantNChildren(reply) < 1 {
		return "", nil
	}
	child := linuxLibs.gVariantGetChildValue(reply, 0)
	defer linuxLibs.gVariantUnref(child)
	return linuxGoStr(linuxLibs.gVariantGetString(child, nil)), nil
}

func linuxLookupString(dict uintptr, key string) string {
	if dict == 0 {
		return ""
	}
	v := linuxLibs.gVariantLookupValue(dict, linuxCStr(key), 0)
	if v == 0 {
		return ""
	}
	defer func() {
		if v != 0 {
			linuxLibs.gVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(linuxLibs.gVariantGetTypeString(v)) == "v" {
		inner := linuxLibs.gVariantGetVariant(v)
		linuxLibs.gVariantUnref(v)
		v = inner
	}
	if v == 0 {
		return ""
	}
	typ := linuxGoStr(linuxLibs.gVariantGetTypeString(v))
	if typ != "s" && typ != "o" {
		return ""
	}
	return linuxGoStr(linuxLibs.gVariantGetString(v, nil))
}

func linuxExtractFirstStreamNodeID(dict uintptr) (uint32, bool) {
	if dict == 0 {
		return 0, false
	}
	v := linuxLibs.gVariantLookupValue(dict, linuxCStr("streams"), 0)
	if v == 0 {
		return 0, false
	}
	defer func() {
		if v != 0 {
			linuxLibs.gVariantUnref(v)
		}
	}()
	for v != 0 && linuxGoStr(linuxLibs.gVariantGetTypeString(v)) == "v" {
		inner := linuxLibs.gVariantGetVariant(v)
		linuxLibs.gVariantUnref(v)
		v = inner
	}
	if v == 0 || linuxLibs.gVariantNChildren(v) < 1 {
		return 0, false
	}
	entry := linuxLibs.gVariantGetChildValue(v, 0)
	defer linuxLibs.gVariantUnref(entry)
	if linuxLibs.gVariantNChildren(entry) < 1 {
		return 0, false
	}
	nodeV := linuxLibs.gVariantGetChildValue(entry, 0)
	defer linuxLibs.gVariantUnref(nodeV)
	return linuxLibs.gVariantGetUint32(nodeV), true
}

func linuxOpenPipeWireFD(bus uintptr, sessionPath string) (int32, error) {
	args := [2]uintptr{
		linuxLibs.gVariantTakeRef(linuxLibs.gVariantNewObjectPath(linuxCStr(sessionPath))),
		linuxLibs.gVariantTakeRef(linuxBuildDict(nil)),
	}
	defer func() {
		linuxLibs.gVariantUnref(args[0])
		linuxLibs.gVariantUnref(args[1])
	}()
	params := linuxLibs.gVariantNewTuple(&args[0], 2)
	var outFDList, gerr uintptr
	reply := linuxLibs.gDBusCallWithFDListSync(
		bus,
		linuxCStr(linuxPortalBusName),
		linuxCStr(linuxPortalObjectPath),
		linuxCStr(linuxScreenCastIface),
		linuxCStr("OpenPipeWireRemote"),
		params, 0, 0, linuxPortalTimeoutMs,
		0, &outFDList, 0, &gerr,
	)
	if gerr != 0 {
		linuxLibs.gErrorFree(gerr)
		return -1, errors.New("screencapture: OpenPipeWireRemote failed")
	}
	if reply == 0 || outFDList == 0 {
		if reply != 0 {
			linuxLibs.gVariantUnref(reply)
		}
		if outFDList != 0 {
			linuxLibs.gObjectUnref(outFDList)
		}
		return -1, errors.New("screencapture: OpenPipeWireRemote returned no file descriptor")
	}
	defer linuxLibs.gVariantUnref(reply)
	defer linuxLibs.gObjectUnref(outFDList)

	if linuxLibs.gVariantNChildren(reply) < 1 {
		return -1, errors.New("screencapture: OpenPipeWireRemote reply empty")
	}
	handleV := linuxLibs.gVariantGetChildValue(reply, 0)
	idx := linuxLibs.gVariantGetHandle(handleV)
	linuxLibs.gVariantUnref(handleV)

	var fdErr uintptr
	fd := linuxLibs.gUnixFDListGet(outFDList, idx, &fdErr)
	if fdErr != 0 {
		linuxLibs.gErrorFree(fdErr)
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

func platformAudioSupported() bool { return loadLinuxAudioCapture() }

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

func platformPickFrames(cx *core.Scope, o PickOptions, frame func(Frame), audio func(AudioFrame), done func(error)) (stop func()) {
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

		mainCtx := linuxLibs.gMainContextNew()
		if mainCtx == 0 {
			done(errors.New("screencapture: failed to create GLib main context"))
			return
		}
		linuxLibs.gMainContextPushDefault(mainCtx)
		defer func() {
			linuxLibs.gMainContextPopDefault(mainCtx)
			linuxLibs.gMainContextUnref(mainCtx)
		}()

		var gerr uintptr
		bus := linuxLibs.gBusGetSync(linuxBusSession, 0, &gerr)
		if gerr != 0 {
			linuxLibs.gErrorFree(gerr)
		}
		if bus == 0 {
			done(ErrUnsupported)
			return
		}
		defer linuxLibs.gObjectUnref(bus)

		sender := linuxGoStr(linuxLibs.gDBusGetUniqueName(bus))
		if sender == "" {
			done(errors.New("screencapture: missing D-Bus unique name"))
			return
		}

		// 1. CreateSession
		sessToken := linuxNextToken("sess")
		createToken := linuxNextToken("create")
		code, results, err := linuxWaitPortalRequest(bus, mainCtx, sender, createToken, func(tok string) (string, error) {
			opts := linuxBuildDict(map[string]uintptr{
				"handle_token":         linuxLibs.gVariantNewString(linuxCStr(tok)),
				"session_handle_token": linuxLibs.gVariantNewString(linuxCStr(sessToken)),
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
				linuxLibs.gVariantUnref(results)
			}
			done(nil)
			return
		default:
		}
		if code == linuxPortalCancelled {
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(ErrCancelled)
			return
		}
		if code != linuxPortalResponseOK {
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(fmt.Errorf("%w: CreateSession failed with response %d", ErrDenied, code))
			return
		}
		sessionPath := linuxLookupString(results, "session_handle")
		if results != 0 {
			linuxLibs.gVariantUnref(results)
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
		sessSub := linuxLibs.gDBusSignalSubscribe(
			bus,
			linuxCStr(linuxPortalBusName),
			linuxCStr(linuxPortalSessionIface),
			linuxCStr("Closed"),
			linuxCStr(sessionPath),
			nil, 0, linuxLibs.signalCB, sessWaiterID, 0,
		)
		defer func() {
			if sessSub != 0 {
				linuxLibs.gDBusSignalUnsubscribe(bus, sessSub)
			}
		}()

		// 2. SelectSources
		types := linuxPortalSourceTypes(o.Sources)
		if supported := types & linuxLibs.sourceTypes; supported != 0 {
			types = supported
		}
		selectToken := linuxNextToken("select")
		code, results, err = linuxWaitPortalRequest(bus, mainCtx, sender, selectToken, func(tok string) (string, error) {
			dict := map[string]uintptr{
				"handle_token": linuxLibs.gVariantNewString(linuxCStr(tok)),
				"types":        linuxLibs.gVariantNewUint32(types),
				"multiple":     linuxLibs.gVariantNewBoolean(0),
			}
			if linuxLibs.portalVersion >= 2 {
				if mode, ok := linuxPortalCursorMode(o.Cursor, linuxLibs.cursorModes); ok {
					dict["cursor_mode"] = linuxLibs.gVariantNewUint32(mode)
				}
			}
			if linuxLibs.portalVersion >= 4 {
				if o.Persist != PersistNone {
					dict["persist_mode"] = linuxLibs.gVariantNewUint32(uint32(o.Persist))
				}
				if o.RestoreToken != "" {
					dict["restore_token"] = linuxLibs.gVariantNewString(linuxCStr(o.RestoreToken))
				}
			}
			return linuxPortalCallStringReply(bus, "SelectSources",
				linuxLibs.gVariantNewObjectPath(linuxCStr(sessionPath)),
				linuxBuildDict(dict),
			)
		}, stopCh)
		if results != 0 {
			linuxLibs.gVariantUnref(results)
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
				"handle_token": linuxLibs.gVariantNewString(linuxCStr(tok)),
			})
			return linuxPortalCallStringReply(bus, "Start",
				linuxLibs.gVariantNewObjectPath(linuxCStr(sessionPath)),
				linuxLibs.gVariantNewString(linuxCStr(parentWindow)),
				opts,
			)
		}, stopCh)
		if err != nil {
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(err)
			return
		}
		select {
		case <-stopCh:
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(nil)
			return
		default:
		}
		if code == linuxPortalCancelled {
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(ErrCancelled)
			return
		}
		if code != linuxPortalResponseOK {
			if results != 0 {
				linuxLibs.gVariantUnref(results)
			}
			done(fmt.Errorf("%w: Start failed with response %d", ErrDenied, code))
			return
		}
		if linuxLibs.portalVersion >= 4 && o.OnRestoreToken != nil {
			restoreToken := linuxLookupString(results, "restore_token")
			if restoreToken != "" || o.RestoreToken != "" {
				deliver(cx, func() { o.OnRestoreToken(restoreToken) })
			}
		}
		nodeID, ok := linuxExtractFirstStreamNodeID(results)
		if results != 0 {
			linuxLibs.gVariantUnref(results)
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

		// 5. Run GStreamer PipeWire pipeline and optional system audio capture.
		var audioDone <-chan struct{}
		if o.Audio && audio != nil {
			audioDone = startLinuxSystemAudio(o.ExcludeSelf, audio, stopCh, sessionClosedCh)
		}
		runErr := runLinuxPipeWireStream(pwFD, nodeID, o, mainCtx, frame, stopCh, sessionClosedCh)
		if audioDone != nil {
			stop()
			<-audioDone
		}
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
	pipeline := linuxLibs.gstPipelineNew(linuxCStr("nsgo-screencapture"))
	if pipeline == 0 {
		return errors.New("screencapture: failed to create GStreamer pipeline")
	}
	defer func() {
		linuxLibs.gstElementSetState(pipeline, gstStateNull)
		linuxLibs.gstObjectUnref(pipeline)
	}()

	src := linuxLibs.gstFactoryMake(linuxCStr("pipewiresrc"), linuxCStr("src"))
	conv := linuxLibs.gstFactoryMake(linuxCStr("videoconvert"), linuxCStr("conv"))
	sink := linuxLibs.gstFactoryMake(linuxCStr("appsink"), linuxCStr("sink"))
	if src == 0 || conv == 0 || sink == 0 {
		if src != 0 {
			linuxLibs.gstObjectUnref(src)
		}
		if conv != 0 {
			linuxLibs.gstObjectUnref(conv)
		}
		if sink != 0 {
			linuxLibs.gstObjectUnref(sink)
		}
		return errors.New("screencapture: missing required GStreamer elements")
	}

	linuxLibs.gObjectSetInt(src, linuxCStr("fd"), pwFD, 0)
	linuxLibs.gObjectSetStr(src, linuxCStr("path"), linuxCStr(strconv.FormatUint(uint64(nodeID), 10)), 0)
	linuxLibs.gObjectSetInt(src, linuxCStr("do-timestamp"), 1, 0)

	linuxLibs.gObjectSetInt(sink, linuxCStr("emit-signals"), 0, 0)
	linuxLibs.gObjectSetInt(sink, linuxCStr("drop"), 1, 0)
	linuxLibs.gObjectSetU32(sink, linuxCStr("max-buffers"), 2, 0)
	linuxLibs.gObjectSetInt(sink, linuxCStr("sync"), 0, 0)

	var rateElem, scaleElem uintptr
	if linuxLibs.hasVideoRate && o.FPS > 0 {
		rateElem = linuxLibs.gstFactoryMake(linuxCStr("videorate"), linuxCStr("rate"))
		if rateElem != 0 {
			linuxLibs.gObjectSetInt(rateElem, linuxCStr("max-rate"), int32(o.FPS), 0)
		}
	}
	bounded := o.MaxWidth > 0 || o.MaxHeight > 0
	if linuxLibs.hasVideoScale && ((o.Width > 0 && o.Height > 0) || bounded) {
		scaleElem = linuxLibs.gstFactoryMake(linuxCStr("videoscale"), linuxCStr("scale"))
		if scaleElem != 0 && bounded {
			linuxLibs.gObjectSetInt(scaleElem, linuxCStr("add-borders"), 0, 0)
		}
	}
	elements := []uintptr{src, rateElem, conv, scaleElem, sink}
	for _, elem := range elements {
		if elem != 0 {
			linuxLibs.gstBinAdd(pipeline, elem)
		}
	}
	caps := linuxLibs.gstCapsFromString(linuxCStr(linuxVideoSinkCaps(o, scaleElem != 0, rateElem != 0)))
	if caps == 0 {
		return errors.New("screencapture: invalid GStreamer video caps")
	}
	linuxLibs.gstAppSinkSetCaps(sink, caps)
	linuxLibs.gstMiniObjectUnref(caps)
	var prev uintptr
	for _, elem := range elements {
		if elem == 0 {
			continue
		}
		if prev != 0 && linuxLibs.gstElementLink(prev, elem) == 0 {
			return errors.New("screencapture: failed to link PipeWire GStreamer pipeline")
		}
		prev = elem
	}

	bus := linuxLibs.gstElementGetBus(pipeline)
	if bus != 0 {
		defer linuxLibs.gstObjectUnref(bus)
	}

	const gstStateChangeFailure = int32(0)
	if linuxLibs.gstElementSetState(pipeline, gstStatePlaying) == gstStateChangeFailure {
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
		for linuxLibs.gMainContextIteration(mainCtx, 0) != 0 {
		}
		select {
		case <-stopCh:
			return nil
		case <-sessionClosedCh:
			return ErrInterrupted
		default:
		}

		if bus != 0 {
			if msg := linuxLibs.gstBusPopFiltered(bus, gstMsgEOS|gstMsgError); msg != 0 {
				linuxLibs.gstMiniObjectUnref(msg)
				return ErrInterrupted
			}
		}

		sample := linuxLibs.gstAppSinkPullSample(sink, pullTimeoutNs)
		if sample == 0 {
			if linuxLibs.gstAppSinkIsEOS(sink) != 0 {
				return ErrInterrupted
			}
			continue
		}

		now := time.Now()
		if !lastEmitTime.IsZero() && now.Sub(lastEmitTime) < minStep {
			linuxLibs.gstMiniObjectUnref(sample)
			continue
		}

		f, ok := extractLinuxSampleFrame(sample, o, scaleElem != 0, &startTime, now)
		linuxLibs.gstMiniObjectUnref(sample)
		if !ok {
			continue
		}
		lastEmitTime = now
		onFrame(f)
	}
}

func linuxVideoSinkCaps(o PickOptions, useGSTScale, useGSTRate bool) string {
	caps := "video/x-raw,format=BGRA"
	if useGSTScale && o.Width > 0 && o.Height > 0 {
		caps += fmt.Sprintf(",width=%d,height=%d", o.Width, o.Height)
	} else if useGSTScale && (o.MaxWidth > 0 || o.MaxHeight > 0) {
		if o.MaxWidth > 0 {
			caps += fmt.Sprintf(",width=[1,%d]", o.MaxWidth)
		}
		if o.MaxHeight > 0 {
			caps += fmt.Sprintf(",height=[1,%d]", o.MaxHeight)
		}
		caps += ",pixel-aspect-ratio=1/1"
	}
	if useGSTRate && o.FPS > 0 {
		caps += fmt.Sprintf(",framerate=[0/1,%d/1]", o.FPS)
	}
	return caps
}

func linuxCropRect(x, y, w, h uint32, frameW, frameH int) image.Rectangle {
	if w == 0 || h == 0 {
		return image.Rectangle{}
	}
	return image.Rect(int(x), int(y), int(x)+int(w), int(y)+int(h)).Intersect(image.Rect(0, 0, frameW, frameH))
}

func linuxFallbackSize(srcW, srcH int, o PickOptions, gstScaled bool) (int, int) {
	if gstScaled {
		return 0, 0
	}
	if o.Width > 0 && o.Height > 0 {
		return o.Width, o.Height
	}
	w, h := srcW, srcH
	if o.MaxWidth > 0 && w > o.MaxWidth {
		w = o.MaxWidth
		h = max(1, srcH*w/srcW)
	}
	if o.MaxHeight > 0 && h > o.MaxHeight {
		h = o.MaxHeight
		w = max(1, srcW*h/srcH)
	}
	if w == srcW && h == srcH {
		return 0, 0
	}
	return w, h
}

func extractLinuxSampleFrame(sample uintptr, o PickOptions, gstScaled bool, startTime *time.Time, now time.Time) (Frame, bool) {
	caps := linuxLibs.gstSampleGetCaps(sample)
	buf := linuxLibs.gstSampleGetBuffer(sample)
	if caps == 0 || buf == 0 {
		return Frame{}, false
	}
	st := linuxLibs.gstCapsGetStructure(caps, 0)
	if st == 0 {
		return Frame{}, false
	}
	var w, h int32
	if linuxLibs.gstStructureGetInt(st, linuxCStr("width"), &w) == 0 ||
		linuxLibs.gstStructureGetInt(st, linuxCStr("height"), &h) == 0 ||
		w <= 0 || h <= 0 {
		return Frame{}, false
	}

	offset := uintptr(0)
	stride := uintptr(w) * 4
	if linuxLibs.gstBufferGetVideoMet != nil {
		if meta := linuxLibs.gstBufferGetVideoMet(buf); meta != 0 {
			plane := (*linuxVideoPlane)(linuxCPtr(meta))
			if int64(plane.stride[0]) >= int64(w)*4 {
				offset = plane.offset[0]
				stride = uintptr(plane.stride[0])
			}
		}
	}
	size := stride*uintptr(h-1) + uintptr(w)*4
	var ptr, copied uintptr
	linuxLibs.gstBufferExtractDup(buf, offset, size, &ptr, &copied)
	if ptr == 0 {
		return Frame{}, false
	}
	defer linuxLibs.gFree(ptr)
	if copied < size {
		return Frame{}, false
	}

	raw := unsafe.Slice((*byte)(linuxCPtr(ptr)), int(copied))
	var crop image.Rectangle
	srcW, srcH := int(w), int(h)
	if linuxLibs.cropMetaAPIType != 0 {
		if meta := linuxLibs.gstBufferGetMeta(buf, linuxLibs.cropMetaAPIType); meta != 0 {
			m := (*linuxVideoCropMeta)(linuxCPtr(meta))
			crop = linuxCropRect(m.x, m.y, m.width, m.height, srcW, srcH)
			if !crop.Empty() {
				srcW, srcH = crop.Dx(), crop.Dy()
			}
		}
	}
	dstW, dstH := linuxFallbackSize(srcW, srcH, o, gstScaled && crop.Empty())
	pixels, outStride, fw, fh := copyAndScaleBGRA(raw, int(stride), int(w), int(h), crop, dstW, dstH)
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
