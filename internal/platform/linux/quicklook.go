//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// The external previewer service owns the preview window. Calls run off GTK's thread,
// with only the latest request pending while the service starts or loads a file.
var previews struct {
	sync.Mutex
	previewTracker
	subscribed map[string]bool
}

var (
	previewBool   func(uintptr) int32
	previewUint16 func(uintptr) uint16
	previewInt32  func(uintptr) int32
)

var (
	previewWorkOnce sync.Once
	previewWorkVal  chan struct{}
)

func previewWork() chan struct{} {
	previewWorkOnce.Do(func() {
		previewWorkVal = func() chan struct{} {
			ch := make(chan struct{}, 1)
			go func() {
				for range ch {
					applyPreview()
				}
			}()
			return ch
		}()
	})
	return previewWorkVal
}

func currentDesktopEnv() string {
	if v := os.Getenv("XDG_CURRENT_DESKTOP"); v != "" {
		return v
	}
	if v := os.Getenv("XDG_SESSION_DESKTOP"); v != "" {
		return v
	}
	return os.Getenv("DESKTOP_SESSION")
}

func listBusNames(bus uintptr, method string) []string {
	reply := dbusCall(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", method)
	if reply == 0 {
		return nil
	}
	defer gVariantUnref(reply)
	names := gVariantGetChildValue(reply, 0)
	defer gVariantUnref(names)
	n := gVariantNChildren(names)
	out := make([]string, 0, n)
	for i := range n {
		name := gVariantGetChildValue(names, i)
		out = append(out, goString(gVariantGetString(name, 0)))
		gVariantUnref(name)
	}
	return out
}

func previewNameOwner(bus uintptr, name string) string {
	reply := dbusCall(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "GetNameOwner",
		gVariantNewString(cstr(name)))
	if reply == 0 {
		return ""
	}
	defer gVariantUnref(reply)
	return variantString(reply, 0)
}

var (
	previewAvailableOnce sync.Once
	previewAvailableVal  bool
)

func previewAvailable() bool {
	previewAvailableOnce.Do(func() {
		previewAvailableVal = func() bool {
			bindPreviews()
			bus := sessionBus()
			if bus == 0 {
				return false
			}
			desktop := currentDesktopEnv()
			// Listing names never starts a previewer just to read Env.
			running := listBusNames(bus, "ListNames")
			if len(selectPreviewServices(running, nil, desktop)) > 0 {
				return true
			}
			activatable := listBusNames(bus, "ListActivatableNames")
			return len(selectPreviewServices(running, activatable, desktop)) > 0
		}()
	})
	return previewAvailableVal
}

func subscribePreviewService(bus uintptr, svc previewService) {
	if bus == 0 || svc.name == "" {
		return
	}
	previews.Lock()
	if previews.subscribed == nil {
		previews.subscribed = make(map[string]bool)
	}
	if previews.subscribed[svc.name] {
		previews.Unlock()
		return
	}
	previews.subscribed[svc.name] = true
	previews.Unlock()

	bindPreviews()
	gDBusConnectionSignalSubscribe(bus, cstr("org.freedesktop.DBus"), cstr("org.freedesktop.DBus"), cstr("NameOwnerChanged"),
		cstr("/org/freedesktop/DBus"), cstr(svc.name), 0, cbPreviewOwner, 0, 0)
	gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr("org.freedesktop.DBus.Properties"), cstr("PropertiesChanged"),
		cstr(svc.path), nil, 0, cbPreviewProperties, 0, 0)

	switch svc.kind {
	case previewBackendSushi:
		gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr(previewV2), cstr("SelectionEvent"),
			cstr(svc.path), nil, 0, cbPreviewSelection, 0, 0)
	case previewBackendDolphin:
		gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr(dolphinPreviewName), cstr("SelectionEvent"),
			cstr(svc.path), nil, 0, cbPreviewSelection, 0, 0)
		gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr(dolphinPreviewName), cstr("visibilityChanged"),
			cstr(svc.path), nil, 0, cbPreviewProperties, 0, 0)
	case previewBackendKiview:
		gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr(kiviewPreviewName), cstr("keyPressesForwarded"),
			cstr(svc.path), nil, 0, cbPreviewSelection, 0, 0)
		gDBusConnectionSignalSubscribe(bus, cstr(svc.name), cstr(kiviewPreviewName), cstr("visibilityChanged"),
			cstr(svc.path), nil, 0, cbPreviewProperties, 0, 0)
	}
}

var bindPreviewsOnce sync.Once

func bindPreviews() {
	bindPreviewsOnce.Do(func() {
		bindNotifications()
		purego.RegisterLibFunc(&previewBool, glibLib, "g_variant_get_boolean")
		purego.RegisterLibFunc(&previewUint16, glibLib, "g_variant_get_uint16")
		purego.RegisterLibFunc(&previewInt32, glibLib, "g_variant_get_int32")
	})
}

func wakePreview() {
	select {
	case previewWork() <- struct{}{}:
	default:
	}
}

func (w *window) canQuickLook() bool {
	return w.ownWindow() && previewAvailable()
}

func (w *window) quickLook(r *driver.QuickLookRequest) {
	if r == nil || len(r.Paths) == 0 || !w.canQuickLook() {
		return
	}
	bindPreviews()
	paths, index := slices.Clone(r.Paths), min(max(r.Index, 0), len(r.Paths)-1)
	w.previewRequests++
	request := w.previewRequests
	// Previewers tell our panel's keys and Close apart from another app's by its parent, which Wayland gives once exported.
	w.withPortalParent(func(parent string) {
		if w.previewRequests != request {
			return
		}
		appKey := fmt.Sprintf("nsgo:%d:%d", os.Getpid(), w.handle)
		previews.Lock()
		previews.request(w.handle, parent, appKey, paths, index)
		previews.Unlock()
		wakePreview()
	})
}

func (w *window) closeQuickLook() {
	w.previewRequests++ // A preview still waiting for its parent never opens.
	previews.Lock()
	done := previews.closeOwner(w.handle)
	previews.Unlock()
	if done == nil {
		return
	}
	wakePreview()
	// Flush the external panel's close before the last GTK loop and process end; the IPC worker needs no callbacks from this thread.
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		// Keep the queued close: a slow ShowFile may still return after this window is gone while other app windows remain.
	}
}

func applyPreview() {
	bus := sessionBus()
	for {
		previews.Lock()
		step := previews.nextWork()
		previews.Unlock()

		switch step.action {
		case previewWorkNone:
			return
		case previewWorkClose:
			if bus != 0 {
				p := step.closeProtocol
				gVariantUnrefNonZero(dbusCall(bus, p.service.name, p.service.path, p.iface, p.closeMethod))
			}
			previews.Lock()
			previews.finishCloseIfMatch(step.closeDone)
			previews.Unlock()
		case previewWorkShow:
			if bus == 0 {
				previews.Lock()
				previews.abortShow()
				previews.Unlock()
				continue
			}
			proto, svcOwner, err := resolvePreviewProtocol(bus, step)
			if err != nil {
				logging.Errorf("nsgo: file preview: %v", err)
				previews.Lock()
				previews.abortShow()
				previews.Unlock()
				continue
			}
			previews.Lock()
			snap, ok := previews.prepareShow(step.session, step.revision, proto, svcOwner)
			previews.Unlock()
			if !ok {
				continue
			}
			call, ok := buildPreviewShowCall(proto, step.paths, step.index, step.parent, step.appKey)
			if !ok {
				logging.Errorf("nsgo: file preview: unsupported call signature %q", proto.signature)
				previews.Lock()
				previews.abortShow()
				previews.Unlock()
				continue
			}
			err = invokePreviewShow(bus, call)
			if err != nil {
				logging.Errorf("nsgo: file preview: %v", err)
			}
			previews.Lock()
			previews.finishShow(step.session, proto, svcOwner, step.parent, step.appKey, snap, err)
			previews.Unlock()
		}
	}
}

func resolvePreviewProtocol(bus uintptr, step previewWorkStep) (previewProtocol, string, error) {
	if step.cachedValid {
		if owner := previewNameOwner(bus, step.cachedService.name); owner != "" && owner == step.cachedOwner {
			subscribePreviewService(bus, step.cachedService)
			return step.cachedProtocol, owner, nil
		}
	}
	running := listBusNames(bus, "ListNames")
	activatable := listBusNames(bus, "ListActivatableNames")
	candidates := selectPreviewServices(running, activatable, currentDesktopEnv())
	if len(candidates) == 0 {
		return previewProtocol{}, "", errors.New("no supported file previewer service is available")
	}
	var lastErr error
	for _, svc := range candidates {
		subscribePreviewService(bus, svc)
		reply, err := previewCall(bus, svc, "org.freedesktop.DBus.Introspectable", "Introspect")
		if err != nil {
			lastErr = err
			continue
		}
		proto, ok := previewProtocolForService(svc, variantString(reply, 0))
		gVariantUnref(reply)
		if !ok {
			lastErr = fmt.Errorf("%s has no supported preview method", svc.name)
			continue
		}
		owner := previewNameOwner(bus, svc.name)
		return proto, owner, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no supported file previewer method found")
	}
	return previewProtocol{}, "", lastErr
}

func previewStringArray(items []string) uintptr {
	t := gVariantTypeNew(cstr("s"))
	defer gVariantTypeFree(t)
	if len(items) == 0 {
		return gVariantNewArray(t, nil, 0)
	}
	elems := make([]uintptr, len(items))
	for i, s := range items {
		elems[i] = gVariantNewString(cstr(s))
	}
	return gVariantNewArray(t, &elems[0], uintptr(len(elems)))
}

func invokePreviewShow(bus uintptr, call previewShowCall) error {
	str := func(s string) uintptr { return gVariantNewString(cstr(s)) }
	toggle := int32(0)
	if call.toggle {
		toggle = 1
	}
	var args []uintptr
	switch call.signature {
	case "ssbs":
		args = []uintptr{str(call.uri), str(call.parent), gVariantNewBoolean(toggle), str(call.token)}
	case "ssb":
		args = []uintptr{str(call.uri), str(call.parent), gVariantNewBoolean(toggle)}
	case "sib":
		args = []uintptr{str(call.uri), gVariantNewInt32(int32(call.xid)), gVariantNewBoolean(toggle)}
	case "sub":
		args = []uintptr{str(call.uri), gVariantNewUint32(call.xid), gVariantNewBoolean(toggle)}
	case "assb":
		args = []uintptr{previewStringArray(call.files), str(call.parent), gVariantNewBoolean(toggle)}
	case "ssass":
		args = []uintptr{str(call.appKey), str(call.rootDir), previewStringArray(call.files), str(call.selectedFile)}
	default:
		return fmt.Errorf("unsupported preview signature %q", call.signature)
	}
	reply, err := previewCall(bus, call.service, call.iface, call.method, args...)
	if err != nil {
		gVariantUnrefNonZero(reply)
		return err
	}
	if reply != 0 {
		defer gVariantUnref(reply)
		if call.signature == "ssass" && gVariantNChildren(reply) >= 1 {
			if msg := variantString(reply, 0); msg != "" {
				return errors.New(msg)
			}
		}
	}
	return nil
}

func previewSelectionCallback(conn, sender, path, iface, signal, params, data uintptr) {
	sigName := goString(signal)
	ifaceName := goString(iface)
	switch sigName {
	case "SelectionEvent":
		if gVariantNChildren(params) != 1 {
			return
		}
		v := gVariantGetChildValue(params, 0)
		var direction uint32
		switch goString(gVariantGetTypeString(v)) {
		case "q":
			direction = uint32(previewUint16(v))
		case "u":
			direction = gVariantGetUint32(v)
		default:
			gVariantUnref(v)
			return
		}
		gVariantUnref(v)
		previews.Lock()
		changed := previews.onSelectionEvent(ifaceName, direction)
		previews.Unlock()
		if changed {
			wakePreview()
		}
	case "keyPressesForwarded":
		if gVariantNChildren(params) != 2 {
			return
		}
		keyVal := gVariantGetChildValue(params, 0)
		modVal := gVariantGetChildValue(params, 1)
		if goString(gVariantGetTypeString(keyVal)) != "i" || goString(gVariantGetTypeString(modVal)) != "i" {
			gVariantUnref(keyVal)
			gVariantUnref(modVal)
			return
		}
		key := previewInt32(keyVal)
		modifiers := previewInt32(modVal)
		gVariantUnref(keyVal)
		gVariantUnref(modVal)
		previews.Lock()
		changed := previews.onKeyPressesForwarded(ifaceName, key, modifiers)
		previews.Unlock()
		if changed {
			wakePreview()
		}
	}
}

// Use the service's signals: Sushi 50 advertises readable properties but answers Get with an error.
// PropertiesChanged and visibilityChanged supply the live state across Sushi, DolphinPreviewer, and Kiview.
func previewPropertiesCallback(conn, sender, path, iface, signal, params, data uintptr) {
	sigName := goString(signal)
	if sigName == "visibilityChanged" {
		if gVariantNChildren(params) != 1 {
			return
		}
		v := gVariantGetChildValue(params, 0)
		if goString(gVariantGetTypeString(v)) != "b" {
			gVariantUnref(v)
			return
		}
		visible := previewBool(v) != 0
		gVariantUnref(v)
		previews.Lock()
		wake := previews.onVisibilityChanged(goString(iface), visible)
		previews.Unlock()
		if wake {
			wakePreview()
		}
		return
	}
	if sigName != "PropertiesChanged" || goString(gVariantGetTypeString(params)) != "(sa{sv}as)" {
		return
	}
	propIface := variantString(params, 0)
	changed := gVariantGetChildValue(params, 1)
	defer gVariantUnref(changed)

	var (
		changedParent      *string
		parentInvalidated  bool
		changedVisible     *bool
		visibleInvalidated bool
		changedAppKey      *string
		appKeyInvalidated  bool
	)
	for i := range gVariantNChildren(changed) {
		entry := gVariantGetChildValue(changed, i)
		name := variantString(entry, 0)
		box := gVariantGetChildValue(entry, 1)
		value := gVariantGetVariant(box)
		typ := goString(gVariantGetTypeString(value))
		switch {
		case name == "ParentHandle" && typ == "s":
			v := goString(gVariantGetString(value, 0))
			changedParent = &v
		case (name == "Visible" || name == "visible") && typ == "b":
			v := previewBool(value) != 0
			changedVisible = &v
		case name == "linkedAppKey" && typ == "s":
			v := goString(gVariantGetString(value, 0))
			changedAppKey = &v
		}
		gVariantUnref(value)
		gVariantUnref(box)
		gVariantUnref(entry)
	}
	invalidated := gVariantGetChildValue(params, 2)
	for i := range gVariantNChildren(invalidated) {
		switch variantString(invalidated, int(i)) {
		case "ParentHandle":
			parentInvalidated = true
		case "Visible", "visible":
			visibleInvalidated = true
		case "linkedAppKey":
			appKeyInvalidated = true
		}
	}
	gVariantUnref(invalidated)

	previews.Lock()
	wake := previews.onPropertiesChanged(propIface, changedParent, parentInvalidated, changedVisible, visibleInvalidated, changedAppKey, appKeyInvalidated)
	previews.Unlock()
	if wake {
		wakePreview()
	}
}

// A replacement service has no known parent or visible panel. Never attribute its keys or Close to a window from the old process.
func previewOwnerCallback(conn, sender, path, iface, signal, params, data uintptr) {
	if goString(gVariantGetTypeString(params)) != "(sss)" {
		return
	}
	busName := variantString(params, 0)
	oldOwner := variantString(params, 1)
	newOwner := variantString(params, 2)
	previews.Lock()
	previews.onNameOwnerChanged(busName, oldOwner, newOwner)
	previews.Unlock()
}

// Preview startup and renderer discovery can take longer than the short property queries dbusTry serves. This timeout runs only on the worker.
func previewCall(bus uintptr, svc previewService, iface, method string, args ...uintptr) (uintptr, error) {
	var params uintptr
	if len(args) == 0 {
		params = gVariantNewTuple(nil, 0)
	} else {
		params = gVariantNewTuple(&args[0], uintptr(len(args)))
	}
	var gerr uintptr
	reply := gDBusConnectionCallSync(bus, cstr(svc.name), cstr(svc.path), cstr(iface), cstr(method),
		params, 0, 0, 30000, 0, &gerr)
	if gerr != 0 {
		defer gErrorFree(gerr)
		return 0, errors.New(goString((*gError)(cPointer(gerr)).message))
	}
	return reply, nil
}
