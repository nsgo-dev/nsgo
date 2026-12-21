//go:build windows

package windows

// Files and values dropped from this app or other apps: while views take
// dropped files or desktop value drags, the window is an OLE drop target,
// an IDropTarget implemented in Go. Entering checks whether the drag carries
// files (CF_HDROP) or an NSGo value drag (in-process session lookup or the
// registered dev.nsgo.drag-value clipboard format); entering and moving
// convert the screen point to the client's and find the destination by the
// window's own hit testing, bounded by the newest modal. The answers come
// from the mounted views at once, never from the engine. OLE needs the thread
// in a single-threaded apartment, which OleInitialize makes, as WebView2
// needs anyway.

import (
	"bytes"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

var (
	iidDropTarget = parseGUID("00000122-0000-0000-c000-000000000046")

	callOleInitialize    = func() uintptr { hr := ffi.OleInitialize(0); return hr }
	callOleUninitialize  = func() { ffi.OleUninitialize() }
	callRegisterDragDrop = func(hwnd, target uintptr) uintptr {
		hr := ffi.RegisterDragDrop(hwnd, target)
		return hr
	}
	callRevokeDragDrop = func(hwnd uintptr) uintptr {
		hr := ffi.RevokeDragDrop(hwnd)
		return hr
	}
)

const (
	cfHDrop          = 15
	dvAspectContent  = 1
	tymedHGlobal     = 1
	dropEffectNone   = 0
	dropEffectCopy   = 1
	dataGetData      = 3 // IDataObject
	dataQueryGetData = 5
)

// formatEtc is FORMATETC.
type formatEtc struct {
	format uint16
	device uintptr
	aspect uint32
	index  int32
	tymed  uint32
}

// stgMedium is STGMEDIUM.
type stgMedium struct {
	tymed   uint32
	handle  uintptr
	release uintptr
}

func hdropFormat() formatEtc {
	return formatEtc{format: cfHDrop, aspect: dvAspectContent, index: -1, tymed: tymedHGlobal}
}

// dropTarget is the window's IDropTarget. OLE calls it on the window's
// thread.
type dropTarget struct {
	vtbl *[7]uintptr
	refs atomic.Int32
	w    *window
	// offered is whether the drag in progress carries files; target is
	// the view it would drop them on.
	offered bool
	target  *view
	// Active value-drag state (mutually exclusive with offered).
	valueDrag      *driver.DragValue
	valueSessionID uint64
	valueActions   driver.DragActions
	valueInProcess bool
	valueTarget    *view
	valueOp        int
	valueLocal     driver.Point
	valuePage      driver.Point
	// helper is an optional Shell IDropTargetHelper for visual drag images.
	helper      *comObject
	helperTried bool
}

var (
	dropTargetsMu sync.Mutex
	dropTargets   = map[*dropTarget]struct{}{}
)

func newDropTarget(w *window) *dropTarget {
	t := &dropTarget{vtbl: &dropVtbl, w: w}
	t.refs.Store(1)
	dropTargetsMu.Lock()
	dropTargets[t] = struct{}{}
	dropTargetsMu.Unlock()
	return t
}

func (t *dropTarget) release() { dropRelease(t) }

// dropVtbl is IDropTarget's.
var dropVtbl = [7]uintptr{
	ffi.DropQueryInterface(func(t, iid unsafe.Pointer, out *unsafe.Pointer) uintptr {
		return dropQueryInterface((*dropTarget)(t), (*guid)(iid), out)
	}),
	ffi.DropAddRef(func(t unsafe.Pointer) uintptr { return dropAddRef((*dropTarget)(t)) }),
	ffi.DropRelease(func(t unsafe.Pointer) uintptr { return dropRelease((*dropTarget)(t)) }),
	ffi.DropDragEnter(func(t, data unsafe.Pointer, _ uint32, pt ffi.Point, effect *uint32) uintptr {
		return (*dropTarget)(t).enter((*comObject)(data), point{pt.X, pt.Y}, effect)
	}),
	ffi.DropDragOver(func(t unsafe.Pointer, _ uint32, pt ffi.Point, effect *uint32) uintptr {
		return (*dropTarget)(t).over(point{pt.X, pt.Y}, effect)
	}),
	ffi.DropLeave(func(t unsafe.Pointer) uintptr { return dropLeave((*dropTarget)(t)) }),
	ffi.DropDrop(func(t, data unsafe.Pointer, _ uint32, pt ffi.Point, effect *uint32) uintptr {
		return (*dropTarget)(t).drop((*comObject)(data), point{pt.X, pt.Y}, effect)
	}),
}

func dropQueryInterface(t *dropTarget, iid *guid, out *unsafe.Pointer) uintptr {
	if out == nil {
		return ePointer
	}
	if iid == nil {
		*out = nil
		return ePointer
	}
	if *iid == iidUnknown || *iid == iidDropTarget {
		*out = unsafe.Pointer(t)
		dropAddRef(t)
		return sOK
	}
	*out = nil
	return eNoInterface
}

func dropAddRef(t *dropTarget) uintptr {
	dropTargetsMu.Lock()
	n := t.refs.Add(1)
	if n == 1 {
		dropTargets[t] = struct{}{}
	}
	dropTargetsMu.Unlock()
	return uintptr(n)
}

// dropRelease counts down and unpins the target once COM holds no references.
func dropRelease(t *dropTarget) uintptr {
	dropTargetsMu.Lock()
	n := t.refs.Add(-1)
	if n <= 0 {
		delete(dropTargets, t)
	}
	dropTargetsMu.Unlock()
	if n <= 0 && t.helper != nil {
		h := t.helper
		t.helper = nil
		h.release()
	}
	return uintptr(n)
}

func (t *dropTarget) ensureHelper() *comObject {
	if t.helper != nil {
		return t.helper
	}
	if t.helperTried || t.w == nil || t.w.hwnd == 0 || !t.w.oleInitialized {
		return nil
	}
	if ok := ffi.IsWindow(t.w.hwnd); ok == 0 {
		return nil
	}
	t.helperTried = true
	var h *comObject
	if hr := ffi.CoCreateInstance(unsafe.Pointer(&clsidDragDropHelper), 0, clsctxInprocServer, unsafe.Pointer(&iidDropTargetHelper), unsafe.Pointer(&h)); !failed(hr) && h != nil {
		t.helper = h
	}
	return t.helper
}

func (t *dropTarget) activeValueType() string {
	if t.valueDrag == nil {
		return ""
	}
	return t.valueDrag.Type
}

func (t *dropTarget) clearValueDrag() {
	t.valueDrag = nil
	t.valueSessionID = 0
	t.valueActions = 0
	t.valueInProcess = false
}

func dropLeave(t *dropTarget) uintptr {
	t.offered = false
	t.setTarget(nil)
	t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
	t.clearValueDrag()
	if t.helper != nil {
		ffi.DropTargetHelperLeave(t.helper.ptr())
	}
	return sOK
}

// enter answers DragEnter: whether the drag carries files or a value drag,
// then where it is.
func (t *dropTarget) enter(data *comObject, at point, effect *uint32) uintptr {
	screenAt := at
	var allowed uint32
	if effect != nil {
		allowed = *effect
	}
	t.setTarget(nil)
	t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
	t.clearValueDrag()

	f := hdropFormat()
	t.offered = data != nil && ffi.DataQueryGetData(data.ptr(), unsafe.Pointer(&f)) == sOK
	if !t.offered && data != nil {
		if sid, val, offered, inProc, ok := resolveWinValueDrag(data, allowed); ok {
			v := val
			t.valueDrag = &v
			t.valueSessionID = sid
			t.valueActions = offered
			t.valueInProcess = inProc
		}
	}
	t.overNoHelper(at, effect)
	if h := t.ensureHelper(); h != nil && data != nil {
		var eff uint32
		if effect != nil {
			eff = *effect
		}
		ffi.DropTargetHelperEnter(h.ptr(), t.w.hwnd, data.ptr(), unsafe.Pointer(&screenAt), uintptr(eff))
	}
	return sOK
}

// over answers DragOver at screen pixel at: the destination there and its
// accepted DROPEFFECT.
func (t *dropTarget) over(at point, effect *uint32) uintptr {
	screenAt := at
	t.overNoHelper(at, effect)
	if t.helper != nil {
		var eff uint32
		if effect != nil {
			eff = *effect
		}
		ffi.DropTargetHelperOver(t.helper.ptr(), unsafe.Pointer(&screenAt), uintptr(eff))
	}
	return sOK
}

func (t *dropTarget) overNoHelper(at point, effect *uint32) {
	if effect == nil {
		t.setTarget(nil)
		t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
		return
	}
	if t.offered {
		var dest *view
		if *effect&dropEffectCopy != 0 && t.w != nil && t.w.drop == t && t.w.hwnd != 0 {
			ffi.ScreenToClient(t.w.hwnd, unsafe.Pointer(&at))
			dest = t.w.dropTargetAt(t.w.point(at.X, at.Y))
		}
		if dest != nil {
			*effect = dropEffectCopy
		} else {
			*effect = dropEffectNone
		}
		t.setTarget(dest)
		return
	}
	if t.valueDrag != nil {
		if t.w == nil || t.w.drop != t || t.w.hwnd == 0 {
			*effect = dropEffectNone
			t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
			return
		}
		if t.valueSessionID != 0 {
			if sess := activeWinDragByID[t.valueSessionID]; sess == nil || sess.cancelledByApp || sess.ended {
				*effect = dropEffectNone
				t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
				return
			}
		}
		offered := t.valueActions
		if !t.valueInProcess {
			offered = driverDragActionsFromOLE(*effect)
		}
		ffi.ScreenToClient(t.w.hwnd, unsafe.Pointer(&at))
		dest, act, local, page := t.w.valueDropDestination(t.w.point(at.X, at.Y), t.valueDrag.Type, offered)
		if dest == nil || act == 0 {
			*effect = dropEffectNone
			t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
			return
		}
		var enterData []byte
		if t.valueInProcess {
			enterData = t.valueDrag.Data
		}
		t.setValueTarget(dest, t.valueSessionID, t.valueDrag.Type, enterData, offered, driver.DragActionOperation(act), local, page)
		*effect = oleDropEffects(act)
		return
	}
	*effect = dropEffectNone
	t.setTarget(nil)
	t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
}

// drop answers Drop: the files or value go to the destination at the point,
// which then has the drag leave.
func (t *dropTarget) drop(data *comObject, at point, effect *uint32) uintptr {
	screenAt := at
	var allowed uint32
	if effect != nil {
		allowed = *effect
	}
	if t.offered {
		t.overNoHelper(at, effect)
		var uris []string
		if dest := t.target; dest != nil && data != nil {
			uris = droppedFiles(data)
			if len(uris) > 0 {
				t.w.engine.Dispatch(driver.Event{Kind: driver.EventFileDrop, ID: dest.id, URIs: uris})
			}
		}
		if len(uris) == 0 && effect != nil {
			*effect = dropEffectNone
		}
		t.offered = false
		t.setTarget(nil)
	} else if t.valueDrag != nil || data != nil {
		var (
			sid     uint64
			val     driver.DragValue
			offered driver.DragActions
			inProc  bool
			ok      bool
		)
		if data != nil {
			sid, val, offered, inProc, ok = resolveWinValueDrag(data, allowed)
		}
		if !ok && t.valueDrag != nil {
			val = *t.valueDrag
			sid = t.valueSessionID
			offered = t.valueActions
			inProc = t.valueInProcess
			if !inProc {
				offered = driverDragActionsFromOLE(allowed)
			}
			ok = val.Type != ""
		}
		if sid != 0 {
			if sess := activeWinDragByID[sid]; sess == nil || sess.cancelledByApp || sess.ended {
				ok = false
			}
		}
		outEffect := uint32(dropEffectNone)
		if ok && offered != 0 && t.w != nil && t.w.drop == t && t.w.hwnd != 0 {
			ffi.ScreenToClient(t.w.hwnd, unsafe.Pointer(&at))
			dest, act, local, page := t.w.valueDropDestination(t.w.point(at.X, at.Y), val.Type, offered)
			if dest != nil && act != 0 {
				op := driver.DragActionOperation(act)
				outEffect = oleDropEffects(act)
				if t.valueTarget != dest {
					var enterData []byte
					if inProc {
						enterData = val.Data
					}
					t.setValueTarget(dest, sid, val.Type, enterData, offered, op, local, page)
				} else {
					t.valueLocal = local
					t.valuePage = page
					t.valueOp = op
				}
				if t.w.engine != nil {
					t.w.engine.Dispatch(driver.Event{
						Kind:  driver.EventValueDrop,
						ID:    dest.id,
						Text:  val.Type,
						Data:  &driver.ValueDragPayload{SessionID: sid, Data: bytes.Clone(val.Data), Actions: offered, Operation: op},
						Point: local,
						Page:  page,
					})
				}
			}
		}
		if effect != nil {
			*effect = outEffect
		}
		t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
		t.clearValueDrag()
	} else if effect != nil {
		*effect = dropEffectNone
	}
	if t.helper != nil && data != nil {
		var eff uint32
		if effect != nil {
			eff = *effect
		}
		ffi.DropTargetHelperDrop(t.helper.ptr(), data.ptr(), unsafe.Pointer(&screenAt), uintptr(eff))
	}
	return sOK
}

// setValueTarget updates the hovered value-drop destination, reporting
// EventValueDragLeave, EventValueDragEnter or EventValueDragMove.
func (t *dropTarget) setValueTarget(v *view, sessionID uint64, valueType string, data []byte, offered driver.DragActions, op int, local, page driver.Point) {
	old := t.valueTarget
	if old == v {
		if v != nil && !v.deleted && t.w != nil && t.w.engine != nil {
			t.valueSessionID = sessionID
			t.valueActions = offered
			t.valueOp = op
			t.valueLocal = local
			t.valuePage = page
			t.w.engine.Dispatch(driver.Event{
				Kind:  driver.EventValueDragMove,
				ID:    v.id,
				Text:  valueType,
				Data:  &driver.ValueDragPayload{SessionID: sessionID, Data: bytes.Clone(data), Actions: offered, Operation: op},
				Point: local,
				Page:  page,
			})
		}
		return
	}
	if old != nil && !old.deleted && t.w != nil && t.w.engine != nil {
		t.w.engine.Dispatch(driver.Event{
			Kind:  driver.EventValueDragLeave,
			ID:    old.id,
			Text:  t.activeValueType(),
			Data:  &driver.ValueDragPayload{SessionID: t.valueSessionID, Actions: t.valueActions, Operation: t.valueOp},
			Point: t.valueLocal,
			Page:  t.valuePage,
		})
	}
	t.valueTarget = v
	if v == nil {
		t.valueOp = driver.DragOperationNone
		t.valueLocal = driver.Point{}
		t.valuePage = driver.Point{}
		return
	}
	t.valueSessionID = sessionID
	t.valueActions = offered
	t.valueOp = op
	t.valueLocal = local
	t.valuePage = page
	if t.w != nil && t.w.engine != nil {
		t.w.engine.Dispatch(driver.Event{
			Kind:  driver.EventValueDragEnter,
			ID:    v.id,
			Text:  valueType,
			Data:  &driver.ValueDragPayload{SessionID: sessionID, Data: bytes.Clone(data), Actions: offered, Operation: op},
			Point: local,
			Page:  page,
		})
	}
}

// setTarget makes next the destination, telling the old one the files
// left and the new one they entered, where they listen.
func (t *dropTarget) setTarget(next *view) {
	prev := t.target
	if prev == next {
		return
	}
	t.target = next
	if prev != nil && !prev.deleted && prev.events.Has(driver.EventFileDragLeave) {
		t.w.engine.Dispatch(driver.Event{Kind: driver.EventFileDragLeave, ID: prev.id})
	}
	if next != nil && next.events.Has(driver.EventFileDragEnter) {
		t.w.engine.Dispatch(driver.Event{Kind: driver.EventFileDragEnter, ID: next.id})
	}
}

// droppedFiles reads the CF_HDROP list of data as file: URLs.
func droppedFiles(data *comObject) []string {
	f := hdropFormat()
	var m stgMedium
	if ffi.DataGetData(data.ptr(), unsafe.Pointer(&f), unsafe.Pointer(&m)) != sOK {
		return nil
	}
	// The medium owns the list: DragFinish would free it twice.
	defer ffi.ReleaseStgMedium(unsafe.Pointer(&m))
	if m.tymed != tymedHGlobal || m.handle == 0 {
		return nil
	}
	return hdropFiles(m.handle)
}

// fileURL returns the file: URL of an absolute Windows path, "" for a
// relative one: file:///C:/dir/a%20b.txt for a drive's, and
// file://server/share/x for a UNC path.
func fileURL(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
	p := filepath.ToSlash(path)
	u := url.URL{Scheme: "file"}
	if rest, ok := strings.CutPrefix(p, "//"); ok {
		host, share, _ := strings.Cut(rest, "/")
		u.Host, u.Path = host, "/"+share
	} else {
		u.Path = "/" + p
	}
	return u.String()
}

// dropTargetAt returns the view files dropped at p (client points) go to:
// the view under p, or its nearest ancestor, that takes them and is
// enabled, within the newest modal.
func (w *window) dropTargetAt(p driver.Point) *view {
	root := w.view(w.root)
	if root == nil {
		return nil
	}
	scope := w.focusScope()
	for v := pick(root, p); v != nil; v = v.parent {
		if v.events.Has(driver.EventFileDrop) {
			if v.viewProps().Disabled {
				return nil
			}
			if isAncestor(scope, v) {
				return v
			}
			return nil
		}
		if v == scope {
			break
		}
	}
	return nil
}

// valueDropDestination returns the innermost enabled view under client point
// at accepting valueType and offered actions, bounded by the newest modal,
// along with its negotiated single action and local/page coordinates.
func (w *window) valueDropDestination(at driver.Point, valueType string, offered driver.DragActions) (dest *view, action driver.DragActions, local, page driver.Point) {
	if valueType == "" || offered == 0 {
		return nil, 0, driver.Point{}, driver.Point{}
	}
	root := w.view(w.root)
	if root == nil {
		return nil, 0, driver.Point{}, driver.Point{}
	}
	scope := w.focusScope()
	if scope == nil {
		return nil, 0, driver.Point{}, driver.Point{}
	}
	hitPt := at
	page = at
	if scope != root {
		if scope.parent != nil {
			hitPt = scope.parent.contentPoint(scope.parent.surfacePoint(at))
		}
		page = scope.surfacePoint(at)
	}
	for v := pick(scope, hitPt); v != nil; v = v.parent {
		if act, ok := driver.MatchesValueDrop(v.viewProps(), valueType, offered); ok {
			if v.viewProps().Disabled {
				return nil, 0, driver.Point{}, driver.Point{}
			}
			return v, act, v.surfacePoint(at), page
		}
		if v == scope {
			break
		}
	}
	return nil, 0, driver.Point{}, driver.Point{}
}

// dropEvents follows v's file-drop events: the window takes drops while a
// view listens for file or value drops.
func (w *window) dropEvents(v *view) {
	if v.events.Has(driver.EventFileDrop) {
		if w.drops == nil {
			w.drops = map[*view]bool{}
		}
		w.drops[v] = true
	} else {
		delete(w.drops, v)
		if t := w.drop; t != nil && t.target == v {
			t.target = nil
		}
	}
}

// valueDropProps tracks views accepting value drops and leaves a hovered
// target if it stopped accepting the active drag or became disabled.
func (w *window) valueDropProps(v *view) {
	if v.viewProps().AcceptsValueDrop {
		if w.valueDrops == nil {
			w.valueDrops = map[*view]bool{}
		}
		w.valueDrops[v] = true
	} else {
		delete(w.valueDrops, v)
	}
	if t := w.drop; t != nil && t.valueTarget == v {
		if _, ok := driver.MatchesValueDrop(v.viewProps(), t.activeValueType(), t.valueActions); !ok || v.viewProps().Disabled {
			t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
		}
	}
}

// dropGone forgets a deleted view as a file- or value-drop destination: it
// hears nothing more.
func (w *window) dropGone(v *view) {
	delete(w.drops, v)
	delete(w.valueDrops, v)
	if t := w.drop; t != nil {
		if t.target == v {
			t.target = nil
		}
		if t.valueTarget == v {
			t.valueTarget = nil
			t.valueOp = driver.DragOperationNone
			t.valueLocal = driver.Point{}
			t.valuePage = driver.Point{}
		}
	}
}

// clearWinValueDropForSession leaves any hovered value-drop target across all
// open windows tracking sessionID (for example when DragSession.Cancel runs).
func clearWinValueDropForSession(sessionID uint64) {
	if sessionID == 0 {
		return
	}
	for _, w := range windows {
		if w == nil || w.destroying || w.destroyed || w.drop == nil {
			continue
		}
		if w.drop.valueTarget != nil && w.drop.valueSessionID == sessionID {
			w.drop.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
		}
	}
}

// ensureOLE initializes OLE on the window's thread once per window lifecycle,
// paired with uninitOLE in wmDestroy.
func (w *window) ensureOLE() bool {
	if w.oleInitialized {
		return true
	}
	const rpcEChangedMode = 0x80010106
	hr := callOleInitialize()
	if uint32(hr) == rpcEChangedMode {
		logging.Errorf("nsgo: drops need a single-threaded COM apartment on the UI thread")
		return false
	}
	if failed(hr) {
		logging.Errorf("%v", hresultError("nsgo: OLE initialization failed", hr))
		return false
	}
	w.oleInitialized = true
	return true
}

// uninitOLE balances ensureOLE once when the window is destroyed.
func (w *window) uninitOLE() {
	if w.oleInitialized {
		w.oleInitialized = false
		callOleUninitialize()
	}
}

// updateDrop registers the window as a drop target while views take file or
// value drops, and revokes it when none does.
func (w *window) updateDrop() {
	needsDrop := len(w.drops) > 0 || len(w.valueDrops) > 0
	switch {
	case needsDrop && w.drop == nil:
		if !w.ensureOLE() {
			return
		}
		t := newDropTarget(w)
		if hr := callRegisterDragDrop(w.hwnd, uintptr(unsafe.Pointer(t))); failed(hr) {
			logging.Errorf("%v", hresultError("nsgo: the window cannot take drops", hr))
			t.release()
			return
		}
		w.drop = t
	case !needsDrop && w.drop != nil:
		w.revokeDrop()
	}
}

// revokeDrop stops taking drops and drops Go's own reference while leaving
// the target pinned until any outstanding COM references are released.
func (w *window) revokeDrop() {
	if t := w.drop; t != nil {
		t.setTarget(nil)
		t.setValueTarget(nil, 0, "", nil, 0, driver.DragOperationNone, driver.Point{}, driver.Point{})
		t.clearValueDrag()
		if t.helper != nil {
			h := t.helper
			t.helper = nil
			h.release()
		}
		if w.hwnd != 0 {
			callRevokeDragDrop(w.hwnd)
		}
		w.drop = nil
		t.release()
	}
}
