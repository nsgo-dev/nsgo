//go:build linux && !android

package linux

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// fileDragOut follows files dragged out of the window: the surface's
// GtkDragSource starts a drag where a press on a view offering DragFiles moves
// past GTK's drag threshold, carrying a GdkFileList (Copy, Link, and Move when
// DragFilesMove). Once the drag ends, the view receives EventDragFilesEnd with
// the operation the destination took.
type fileDragOut struct {
	from      *view // the view a press would drag files out of, set as it goes down
	dragging  *view // the view whose files are being dragged
	cancelled bool  // the drag in progress was cancelled
}

// dragsFiles reports whether a drag on v carries files out of the app now.
func (v *view) dragsFiles() bool { return driver.DragsFiles(v.events, v.viewProps()) }

// setupFileDrag adds the surface's drag source, which prepares a drag only from
// a view offering files.
func (w *window) setupFileDrag() {
	source := ffi.GtkDragSourceNew()
	ffi.GtkGestureSingleSetButton(source, 1)
	gSignalConnect(source, "prepare", cbFileDragPrepare, w.handle)
	gSignalConnect(source, "drag-cancel", cbFileDragCancel, w.handle)
	gSignalConnect(source, "drag-end", cbFileDragEnd, w.handle)
	ffi.GtkWidgetAddController(w.surface, source)
}

// prepareFileDrag returns the content a drag from the press's view carries, 0
// when it drags no files: the press then stays a press or a pan.
func (w *window) prepareFileDrag(source uintptr, at driver.Point) uintptr {
	v := w.dragOut.from
	w.dragOut.from = nil
	if v == nil || v.deleted || !v.dragsFiles() {
		return 0
	}
	var files []uintptr
	for _, path := range v.viewProps().DragFileList() {
		files = append(files, ffi.GFileNewForPath(cstr(path)))
	}
	defer func() {
		for _, f := range files {
			gObjectUnref(f)
		}
	}()
	var value gValue
	gValueInit(&value, ffi.GdkFileListGetType())
	gValueTakeBoxed(&value, ffi.GdkFileListNewFromArray(&files[0], uintptr(len(files))))
	content := gdkContentProviderNewForValue(&value)
	gValueUnset(&value)
	actions := uint32(gdkActionCopy | gdkActionLink)
	if v.viewProps().DragFilesMove {
		actions |= gdkActionMove
	}
	ffi.GtkDragSourceSetActions(source, actions)
	w.cancelLongPress()
	if w.pressedDown {
		w.pressedDown = false
		w.pressEdge(driver.EventPressUp, at)
	}
	w.pressConsumed = true
	w.touch(w.fingers.Up(at))
	w.dragOut.dragging = v
	w.dragOut.cancelled = false
	return content
}

// clearDragOut clears file-drag state during window shutdown.
func (w *window) clearDragOut() {
	w.dragOut = fileDragOut{}
}

// endFileDrag tells the view whose files were dragged what the destination did
// with them.
func (w *window) endFileDrag(drag uintptr) {
	v := w.dragOut.dragging
	cancelled := w.dragOut.cancelled
	w.dragOut.dragging = nil
	w.dragOut.cancelled = false
	if v == nil || v.deleted {
		return
	}
	op := driver.DragOperationNone
	if !cancelled && drag != 0 {
		op = gdkActionToDriverOp(ffi.GdkDragGetSelectedAction(drag))
	}
	w.engine.Dispatch(driver.Event{Kind: driver.EventDragFilesEnd, ID: v.id, Index: op})
}

func fileDragPrepareCallback(source uintptr, x, y float64, data uintptr) uintptr {
	w := windowOf(data)
	if w == nil || w.closing.Load() || w.ignoreTestInput() {
		return 0
	}
	return w.prepareFileDrag(source, driver.Point{X: driver.Points(x), Y: driver.Points(y)})
}

func fileDragCancelCallback(source, drag uintptr, reason int32, data uintptr) int32 {
	if w := windowOf(data); w != nil {
		w.dragOut.cancelled = true
	}
	return 0
}

func fileDragEndCallback(source, drag uintptr, deleteData int32, data uintptr) {
	if w := windowOf(data); w != nil {
		w.endFileDrag(drag)
	}
}

// GDK's drag action flags.
const (
	gdkActionMove = 2 // GDK_ACTION_MOVE
	gdkActionLink = 4 // GDK_ACTION_LINK
)

// The bindings of drags out of the app.
var (
	cbFileDragPrepare, cbFileDragCancel uintptr
	cbFileDragEnd                       uintptr
)

// bindFileDrag registers the bindings of drags out of the app; bind calls it.
func bindFileDrag() {
	gtk := func(fn *uintptr, name string) { bindSym(fn, gtkLib, name) }
	gtk(&ffi.Sym.GtkDragSourceNew, "gtk_drag_source_new")
	gtk(&ffi.Sym.GtkDragSourceSetActions, "gtk_drag_source_set_actions")
	gtk(&ffi.Sym.GdkDragGetSelectedAction, "gdk_drag_get_selected_action")
	bindSym(&ffi.Sym.GdkContentProviderNewForValue, gtkLib, "gdk_content_provider_new_for_value")
	cbFileDragPrepare = ffi.FileDragPrepareCallback(fileDragPrepareCallback)
	cbFileDragCancel = ffi.FileDragCancelCallback(fileDragCancelCallback)
	cbFileDragEnd = ffi.FileDragEndCallback(fileDragEndCallback)
}

func gdkContentProviderNewForValue(a0 *gValue) uintptr {
	return ffi.GdkContentProviderNewForValue(unsafe.Pointer(a0))
}
