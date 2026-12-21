//go:build linux && !android

package linux

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// Sushi owns the preview window. Calls run off GTK's thread, with only the latest request pending while the service starts or loads a file.
type filePreview struct {
	owner    *window
	parent   string
	paths    []string
	index    int
	protocol previewProtocol
}

var previews struct {
	sync.Mutex
	active              *filePreview
	closingParent       string
	closeDone           chan struct{}
	revision, attempted uint64
	parent              string
	parentKnown         bool
	parentRevision      uint64
	visible             bool
	visibility          uint64
}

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
			// Listing names never starts the previewer just to read Env.
			for _, method := range []string{"ListNames", "ListActivatableNames"} {
				reply := dbusCall(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", method)
				if reply == 0 {
					continue
				}
				names := ffi.GVariantGetChildValue(reply, 0)
				found := false
				for i := uintptr(0); i < ffi.GVariantNChildren(names); i++ {
					name := ffi.GVariantGetChildValue(names, i)
					found = found || goString(ffi.GVariantGetString(name, 0)) == previewName
					ffi.GVariantUnref(name)
				}
				ffi.GVariantUnref(names)
				ffi.GVariantUnref(reply)
				if found {
					return true
				}
			}
			return false
		}()
	})
	return previewAvailableVal
}

var previewSignalsOnce sync.Once

func previewSignals() {
	previewSignalsOnce.Do(func() {
		bindPreviews()
		if bus := sessionBus(); bus != 0 {
			ffi.GDbusConnectionSignalSubscribe(bus, cstr("org.freedesktop.DBus"), cstr("org.freedesktop.DBus"), cstr("NameOwnerChanged"),
				cstr("/org/freedesktop/DBus"), cstr(previewName), 0, cbPreviewOwner, 0, 0)
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(previewName), cstr(previewV2), cstr("SelectionEvent"),
				cstr(previewPath), nil, 0, cbPreviewSelection, 0, 0)
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(previewName), cstr("org.freedesktop.DBus.Properties"), cstr("PropertiesChanged"),
				cstr(previewPath), nil, 0, cbPreviewProperties, 0, 0)
		}
	})
}

var bindPreviewsOnce sync.Once

func bindPreviews() {
	bindPreviewsOnce.Do(func() {
		bindNotifications()
		bindSym(&ffi.Sym.GVariantGetBoolean, glibLib, "g_variant_get_boolean")
		bindSym(&ffi.Sym.GVariantGetUint16, glibLib, "g_variant_get_uint16")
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
	previewSignals()
	paths, index := slices.Clone(r.Paths), min(max(r.Index, 0), len(r.Paths)-1)
	w.previewRequests++
	request := w.previewRequests
	// Sushi tells our panel's keys and Close apart from another app's by its parent, which Wayland gives once exported.
	w.withPortalParent(func(parent string) {
		if w.previewRequests != request {
			return
		}
		p := &filePreview{owner: w, parent: parent, paths: paths, index: index}
		previews.Lock()
		previews.active = p
		finishPreviewClose()
		previews.revision++
		previews.Unlock()
		wakePreview()
	})
}

// finishPreviewClose releases the pending close. The caller holds previews.
func finishPreviewClose() {
	previews.closingParent = ""
	if previews.closeDone != nil {
		close(previews.closeDone)
		previews.closeDone = nil
	}
}

func (w *window) closeQuickLook() {
	w.previewRequests++ // A preview still waiting for its parent never opens.
	previews.Lock()
	p := previews.active
	if p == nil || p.owner != w {
		previews.Unlock()
		return
	}
	var done chan struct{}
	finishPreviewClose()
	// An old protocol, or an unparented window, supplies no way to tell our preview from one another app has since opened.
	if p.protocol.selection && p.parent != "" {
		previews.closingParent = p.parent
		done = make(chan struct{})
		previews.closeDone = done
	}
	previews.active = nil
	previews.revision++
	previews.Unlock()
	wakePreview()
	if done != nil {
		// Flush the external panel's close before the last GTK loop and process end; the IPC worker needs no callbacks from this thread.
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			// Keep the queued close: a slow ShowFile may still return after this window is gone while other app windows remain.
		}
	}
}

func applyPreview() {
	previews.Lock()
	p, revision := previews.active, previews.revision
	closing := previews.closingParent
	owned := closing != "" && previews.parentKnown && previews.parent == closing && previews.visible
	if p == nil {
		done := previews.closeDone
		if !owned && previews.parentKnown && (previews.parent != closing || !previews.visible) {
			finishPreviewClose()
		}
		previews.Unlock()
		if owned {
			gVariantUnrefNonZero(dbusCall(sessionBus(), previewName, previewPath, previewV2, "Close"))
			previews.Lock()
			if previews.closeDone == done {
				finishPreviewClose()
			}
			previews.Unlock()
		}
		return
	}
	if revision == previews.attempted {
		previews.Unlock()
		return
	}
	path, parent := p.paths[p.index], p.parent
	previews.attempted = revision
	previews.Unlock()

	bus := sessionBus()
	reply, err := previewCall(bus, "org.freedesktop.DBus.Introspectable", "Introspect")
	if err != nil {
		logging.Errorf("nsgo: file preview: %v", err)
		return
	}
	protocol, ok := previewProtocolOf(variantString(reply, 0))
	ffi.GVariantUnref(reply)
	if !ok {
		logging.Errorf("nsgo: the file previewer has no supported ShowFile method")
		return
	}
	previews.Lock()
	if previews.active != p || previews.revision != revision {
		previews.Unlock()
		return
	}
	p.protocol = protocol
	visibility, parentRevision := previews.visibility, previews.parentRevision
	previews.Unlock()
	str := func(s string) uintptr { return ffi.GVariantNewString(cstr(s)) }
	args := []uintptr{str(previewFileURI(path))}
	if protocol.iface == previewName {
		xid, _ := strconv.ParseUint(strings.TrimPrefix(parent, "x11:"), 16, 32)
		args = append(args, ffi.GVariantNewUint32(uint32(xid)))
	} else {
		args = append(args, str(parent))
	}
	args = append(args, ffi.GVariantNewBoolean(0)) // Refresh an already shown file.
	if protocol.signature == "ssbs" {
		args = append(args, str(""))
	}
	reply, err = previewCall(bus, protocol.iface, "ShowFile", args...)
	gVariantUnrefNonZero(reply)
	if err != nil {
		logging.Errorf("nsgo: file preview: %v", err)
		return
	}
	previews.Lock()
	// ShowFile may reuse a window that was already visible when this client subscribed. Respect any explicit visibility signal in flight.
	if previews.visibility == visibility {
		previews.visible = true
	}
	if previews.parentRevision == parentRevision {
		previews.parent, previews.parentKnown = parent, true
	}
	previews.Unlock()
}

func previewSelectionCallback(conn, sender, path, iface, signal, params, data uintptr) {
	if ffi.GVariantNChildren(params) != 1 {
		return
	}
	v := ffi.GVariantGetChildValue(params, 0)
	var direction uint32
	switch goString(ffi.GVariantGetTypeString(v)) {
	case "q":
		direction = uint32(ffi.GVariantGetUint16(v))
	case "u":
		direction = ffi.GVariantGetUint32(v)
	default:
		ffi.GVariantUnref(v)
		return
	}
	ffi.GVariantUnref(v)
	previews.Lock()
	p := previews.active
	if p != nil && p.protocol.selection && p.parent != "" && previews.parentKnown && previews.parent == p.parent && previews.visible {
		if next, changed := previewSelection(p.index, len(p.paths), direction); changed {
			p.index = next
			previews.revision++
		}
	}
	previews.Unlock()
	wakePreview()
}

// Use the service's signals: Sushi 50 advertises readable properties but answers Get with an error. Its PropertiesChanged supplies both values.
func previewPropertiesCallback(conn, sender, path, iface, signal, params, data uintptr) {
	if goString(ffi.GVariantGetTypeString(params)) != "(sa{sv}as)" || variantString(params, 0) != previewV2 {
		return
	}
	changed := ffi.GVariantGetChildValue(params, 1)
	defer ffi.GVariantUnref(changed)
	previews.Lock()
	for i := uintptr(0); i < ffi.GVariantNChildren(changed); i++ {
		entry := ffi.GVariantGetChildValue(changed, i)
		name := variantString(entry, 0)
		box := ffi.GVariantGetChildValue(entry, 1)
		value := ffi.GVariantGetVariant(box)
		switch {
		case name == "ParentHandle" && goString(ffi.GVariantGetTypeString(value)) == "s":
			previews.parent, previews.parentKnown = goString(ffi.GVariantGetString(value, 0)), true
			previews.parentRevision++
		case name == "Visible" && goString(ffi.GVariantGetTypeString(value)) == "b":
			previews.visible = ffi.GVariantGetBoolean(value) != 0
			previews.visibility++
		}
		ffi.GVariantUnref(value)
		ffi.GVariantUnref(box)
		ffi.GVariantUnref(entry)
	}
	invalidated := ffi.GVariantGetChildValue(params, 2)
	for i := uintptr(0); i < ffi.GVariantNChildren(invalidated); i++ {
		switch variantString(invalidated, int(i)) {
		case "ParentHandle":
			previews.parentKnown = false
			previews.parentRevision++
		case "Visible":
			previews.visible = false
			previews.visibility++
		}
	}
	ffi.GVariantUnref(invalidated)
	previews.Unlock()
	wakePreview()
}

// A replacement service has no known parent or visible panel. Never attribute its keys or Close to a window from the old process.
func previewOwnerCallback(conn, sender, path, iface, signal, params, data uintptr) {
	if goString(ffi.GVariantGetTypeString(params)) != "(sss)" || variantString(params, 0) != previewName {
		return
	}
	previews.Lock()
	previews.parent, previews.parentKnown, previews.visible = "", false, false
	previews.parentRevision++
	previews.visibility++
	finishPreviewClose()
	previews.Unlock()
}

// Preview startup and renderer discovery can take longer than the short property queries dbusTry serves. This timeout runs only on the worker.
func previewCall(bus uintptr, iface, method string, args ...uintptr) (uintptr, error) {
	var params uintptr
	if len(args) == 0 {
		params = ffi.GVariantNewTuple(nil, 0)
	} else {
		params = ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	}
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(bus, cstr(previewName), cstr(previewPath), cstr(iface), cstr(method),
		params, 0, 0, 30000, 0, &gerr)
	if gerr != 0 {
		defer ffi.GErrorFree(gerr)
		return 0, errors.New(goString((*gError)(cPointer(gerr)).message))
	}
	return reply, nil
}
