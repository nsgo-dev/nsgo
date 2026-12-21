//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Files dragged out of the app: a mouse drag on a view whose props carry DragFiles becomes an AppKit dragging session, where its pan would activate, with one NSDraggingItem per file, each an NSURL file URL (NSPasteboardTypeFileURL) shown by its Finder icon. The view's native NSView is the session's NSDraggingSource: it offers Copy and Link, and Move and Generic when DragFilesMove, and reports the operation the destination took when the session ends.

// NSDragOperation's bits (nsDragOperationCopy is in permissionguide.go).
const (
	nsDragOperationLink    = 2
	nsDragOperationGeneric = 4
	nsDragOperationMove    = 16
	nsDragOperationDelete  = 32
)

// fileDragIconSize is the side of each file's icon under the pointer, in points.
const fileDragIconSize = 32

// panView returns the nearest view from native up that follows pans or drags files out.
func panView(native objc.ID) *view {
	for n := native; n != 0; n = ffi.GetID(n, selSuperview) {
		if v := views[n]; v != nil && v.native == n && (v.events.Has(driver.EventPan) || v.dragsFiles()) {
			return v
		}
	}
	return nil
}

// dragsFiles reports whether a drag on v carries files out of the app now.
func (v *view) dragsFiles() bool { return driver.DragsFiles(v.events, v.viewProps()) }

// dragFilesOut starts a dragging session carrying v's files from the mouse drag event.
func (v *view) dragFilesOut(event objc.ID) {
	files := v.viewProps().DragFileList()
	at := fromWindow(v.native, eventLocation(event))
	items := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	workspace := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
	for i, path := range files {
		url := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(path))
		item := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSDraggingItem")), selAlloc), sel("initWithPasteboardWriter:"), url)
		icon := ffi.GetIDOfID(workspace, sel("iconForFile:"), apple.NSString(path))
		ffi.SendSize(icon, sel("setSize:"), apple.CGSize{Width: fileDragIconSize, Height: fileDragIconSize})
		// A few points apart, so several files show as a stack the session then gathers.
		off := float64(min(i, 4) * 4)
		ffi.SendRectID(item, sel("setDraggingFrame:contents:"), apple.Rect(at.X-fileDragIconSize/2+off, at.Y-fileDragIconSize/2+off, fileDragIconSize, fileDragIconSize), icon)
		ffi.SendID(items, sel("addObject:"), item)
		ffi.Send(item, selRelease)
	}
	session := ffi.GetIDOfIDIDID(v.native, sel("beginDraggingSessionWithItems:event:source:"), items, event, v.native)
	ffi.SendBool(session, sel("setAnimatesToStartingPositionsOnCancelOrFail:"), true)
}

// fileDragMethods are the NSDraggingSource methods of NSGo's views, for the sessions dragFilesOut starts.
func fileDragMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("draggingSession:sourceOperationMaskForDraggingContext:"), Fn: fileDragMask},
		{Cmd: sel("draggingSession:endedAtPoint:operation:"), Fn: fileDragEnded},
	}
}

func fileDragMask(self objc.ID, _ objc.SEL, _ objc.ID, _ int) uint {
	mask := uint(nsDragOperationCopy | nsDragOperationLink)
	if v := views[self]; v != nil && v.viewProps().DragFilesMove {
		mask |= nsDragOperationMove | nsDragOperationGeneric
	}
	return mask
}

func fileDragEnded(self objc.ID, _ objc.SEL, _ objc.ID, _ apple.CGPoint, op uint) {
	v := views[self]
	if v == nil || v.native != self || v.surface == nil {
		return
	}
	// The session took the mouse's release, which ends the touch the press began.
	const leftMouseUp = 2 // NSEventTypeLeftMouseUp
	nsApp := ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
	if up := ffi.GetID(nsApp, sel("currentEvent")); up != 0 && ffi.GetInt(up, sel("type")) == leftMouseUp {
		v.surface.touch(up, func(s *surface, p driver.Point) (driver.Event, bool) { return s.mouse.Up(p) })
	}
	v.surface.engine.Dispatch(driver.Event{Kind: driver.EventDragFilesEnd, ID: v.id, Index: dragOperation(op)})
}

// dragOperation is the driver's DragOperation for the NSDragOperation a destination took.
func dragOperation(op uint) int {
	switch {
	case op&nsDragOperationCopy != 0:
		return driver.DragOperationCopy
	case op&(nsDragOperationMove|nsDragOperationGeneric|nsDragOperationDelete) != 0:
		return driver.DragOperationMove
	case op&nsDragOperationLink != 0:
		return driver.DragOperationLink
	}
	return driver.DragOperationNone
}
